"""Opt-in cluster40 full-matrix experiment. Never modifies default configurations."""
import argparse
import csv
import fcntl
import hashlib
import json
import os
import re
import shutil
import subprocess
from collections import Counter
from datetime import datetime
from pathlib import Path

from module_catalog import read_yaml
from resource_audit import resource_audit

ROOT = Path(__file__).resolve().parents[1]
# Reviewed complete suites, in dispatch order. New cases inherit eligibility
# only after checking the runner's actual resource policy for the whole suite.
BASIC = "filesystem/file.yaml"
CONSISTENCY = "consistency/namespace.yaml"
PUBLICATION = "filesystem/publication.yaml"
JOINT = "cache/fill-policy.yaml"
MEMBERS = "cache/member.yaml"
CAPACITY = "cache/capacity.yaml"
JOINT_SOURCES = (JOINT, "cache/fill-policy.yaml")
QUEUES = {
    "client": [(CONSISTENCY, "integration"), ("consistency/visibility.yaml", "cache-consistency"), ("consistency/metadata.yaml", "metadata-single")]
              + [("cache/read-path.yaml", "cache-read-path")]
              + [("consistency/multi-reader.yaml", "multi-reader"), (CONSISTENCY, "smoke"), ("consistency/visibility.yaml", "cache-smoke")],
    "file": [(BASIC, "integration"), (MEMBERS, "integration"), (CAPACITY, "integration")]
            + [("data/concurrent-io.yaml", "data-transitions"), ("consistency/metadata.yaml", "metadata-cache")]
            + [("filesystem/namespace.yaml", "namespace-parallel"), ("filesystem/namespace.yaml", "namespace-races"),
               ("filesystem/permission.yaml", "metadata-p0"), ("filesystem/namespace.yaml", "namespace-integrity"),
               ("filesystem/attribute.yaml", "metadata-boundaries")],
    "publish": [(PUBLICATION, "integration"), ("consistency/publication.yaml", "joint-publication")],
    "joint": [(JOINT, "integration"), ("cache/fill-policy.yaml", "isolated-clients"), (JOINT, "smoke")],
}
FLAGS = ["--allow-process-fault", "--allow-filesystem-control", "--allow-disk-fixture"]


def require(condition, message):
    if not condition:
        raise ValueError(message)


def now():
    return datetime.now().astimezone().isoformat(timespec="seconds")


def write(path, data):
    Path(path).write_text(json.dumps(data, indent=2) + "\n")


def load(path):
    return json.loads(Path(path).read_text())


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def args_for(name):
    env = "ordinary" if name in ("file", "publish", "client") else "worker"
    return ["--run-file", f"configs/runs/{name}.yaml",
            "--environment", f"configs/environments/{env}.yaml"]


def plan(name):
    raw = subprocess.check_output(["./runner", "plan", "--dry-run", *args_for(name)])
    Path(name + ".json").write_bytes(raw)
    return json.loads(raw)


def identity(batch, task):
    return (source_path(batch["config"]), batch["suite"], task["group"],
            task["profile"], task["case"], task["scenario_id"])


def source_key(item, case_field):
    source, = item["selection_sources"]
    return (source_path(source["source"]["path"]), source["suite"], source["group"],
            item["environment_profile"], item[case_field], item["scenario_id"])


def source_path(config):
    """Keep subdirectories even when two suites have the same basename."""
    path = Path(config)
    if path.is_absolute():
        return path.resolve().relative_to(Path("configs").resolve()).as_posix()
    return path.as_posix()


def suite_key(batch):
    return source_path(batch["config"]), batch["suite"]


def fallback_reason(batch, name):
    if any(t["disposition"] != "required" or t.get("unsupported") for t in batch["tasks"]):
        return "包含诊断或能力缺口"
    if batch["route"] != "main" or batch.get("controller") or batch.get("profile"):
        return "专用路由或指定 Profile"
    if batch.get("requires_filesystem_control") or batch.get("privileged_disk_fixture"):
        return "文件系统控制或磁盘夹具"
    if batch.get("requires_process_fault") and name != MEMBERS:
        return "故障注入"
    if not batch["tasks"]:
        return "无执行项"
    for t in batch["tasks"]:
        iso = t["isolation"]
        observed = set(iso["observations"].split(","))
        allowed = {"filesystem", "client-counters"}
        if name in JOINT_SOURCES:
            allowed |= {"member", "member-used-bytes"}
        elif name in (MEMBERS, CAPACITY):
            allowed = {"member", "directory-usage"}
        if observed - allowed:
            return "观测范围超出已审查边界"
        effects = set(iso["effects"].split(","))
        if effects - {"namespace-io", "cache-traffic", "client-lifecycle", "stage",
                      "local-cache", "metadata-load", "process-fault", "cache-lifecycle"}:
            return "需要额外资源或控制能力"
        if "process-fault" in effects and name != MEMBERS:
            return "故障注入"
        if iso["group_access"] != "resource" and not (
                name == PUBLICATION and iso["group_access"] == "exclusive"):
            return "需要独占组"
        if name in (MEMBERS, CAPACITY, *JOINT_SOURCES):
            if (iso["cache"] != "isolated" or iso["cache_access"] != "exclusive"
                    or iso["case_policy"] not in ({"CacheLifecycle", "SharedObservation"}
                                                  if name in JOINT_SOURCES else {"CacheLifecycle"})
                    or "owned-members" not in iso["preconditions"].split(",")
                    or "cache-lifecycle" not in effects):
                return "缓存生命周期或归属不符"
            if name in JOINT_SOURCES:
                if (iso["client"] != "group-exclusive" or batch["group_jobs"] < 2
                        or "private-namespace" not in iso["preconditions"].split(",")):
                    return "不满足联合双槽位条件"
            elif iso["client"] != "none" or effects - {"cache-lifecycle", "process-fault"}:
                return "非独立成员或目录配置"
        elif (iso["client"] not in ("group", "group-exclusive", "fresh")
              or iso["cache"] not in ("none", "borrowed")
              or "cache-lifecycle" in effects
              or "private-namespace" not in iso["preconditions"].split(",")):
            return "非普通私有客户端"
    return ""


def partition(batches):
    """Only whole, unfiltered suites can be expressed by the global scheduler."""
    policy = {}
    for queue, sources in QUEUES.items():
        for rank, (path, suite) in enumerate(sources):
            key = ("suites/" + path, suite)
            require(key not in policy, f"duplicate policy {key}")
            policy[key] = (queue, rank, path)
    counts = Counter(map(suite_key, batches))
    chosen = {name: [] for name in QUEUES}
    reasons = {}
    for i, b in enumerate(batches):
        key = suite_key(b)
        queue, rank, path = policy.get(key, (None, None, ""))
        reason = fallback_reason(b, path)
        if not reason and not queue:
            reason = "未纳入已审查队列"
        if not reason and counts[key] > 1:
            reason = "同一 Suite 拆成多个批次"
        if reason:
            reasons[i] = reason
        else:
            chosen[queue].append((rank, i))

    phases = {}
    for queue, entries in chosen.items():
        # Preserve the reviewed job count. Do not move a suite onto another
        # seed or widen a single suite just to keep a queue non-empty.
        indices = [i for _, i in sorted(entries)]
        seeds = Counter(batches[i]["seed"] for i in indices)
        if not seeds:
            continue
        seed = seeds.most_common(1)[0][0]
        compatible = []
        for i in indices:
            b = batches[i]
            if b["jobs"] != (2 if queue == "client" else 1) or b["seed"] != seed:
                reasons[i] = "jobs 或 seed 不兼容"
            else:
                compatible.append(i)
        if len(compatible) < 2:
            for i in compatible:
                reasons[i] = "无兼容 Suite 配对"
        else:
            phases[queue] = compatible
    if reasons:
        phases["special"] = sorted(reasons)
    require(sorted(i for ids in phases.values() for i in ids) == list(range(len(batches))),
            "batch partition mismatch")
    return phases, reasons


def special_plan(full, tail):
    keep = set(map(suite_key, tail))
    selections = []
    for selection in full["selections"]:
        path = source_path((Path("configs/runs") / selection["config"]).resolve())
        suites = [s for s in selection["suites"] if (path, s) in keep]
        if suites:
            selections.append(dict(selection, suites=suites))
    write("configs/runs/special.yaml", dict(full, require_all_cases=False, selections=selections))
    special = plan("special")
    for actual, expected in zip(special["batches"], tail, strict=True):
        require(actual == expected, f"special batch drift in {suite_key(expected)}")
    print("special", special["tasks"], "unsupported", special["unsupported"])


def dispatch(full, base):
    batches = base["batches"]
    expected = [identity(b, t) for b in batches for t in b["tasks"]]
    require(len(set(expected)) == len(expected) == base["tasks"] > 0, "duplicate or missing tasks")
    phases, reasons = partition(batches)
    rows = []
    for name, indices in phases.items():
        selected = [batches[i] for i in indices]
        if name == "special":
            special_plan(full, selected)
        else:
            queue_plan(name, selected)
            if name == "file":
                mapping = {MEMBERS: "member-tests", CAPACITY: "capacity-tests"}
                expected_pools = {pool for path, pool in mapping.items()
                                  if any(source_path(b["config"]) == "suites/" + path
                                         for b in selected)}
                check_cache_claims(load("file.json"), expected_pools)
            elif name == "joint":
                check_joint_slots(load("joint.json"))
        for i in indices:
            b = batches[i]
            rows.append(dict(batch=i + 1, config=source_path(b["config"]), suite=b["suite"],
                             profile=b.get("profile"), route=b["route"], jobs=b["jobs"],
                             seed=b["seed"], tasks=len(b["tasks"]), queue=name,
                             reason=reasons.get(i, "完整 Suite 通过资源检查")))
    write("dispatch.json", dict(matrix_sha256=base["matrix_sha256"], tasks=base["tasks"],
                               phases=phases_summary(batches, phases), batches=rows))
    return phases


def phases_summary(batches, phases):
    return {name: sum(len(batches[i]["tasks"]) for i in indices)
            for name, indices in phases.items()}


def queue_plan(name, batches):
    selections = []
    expected = {}
    for batch in batches:
        require(batch["route"] == "main", "worker or local route in global queue")
        path = Path(batch["config"]).relative_to(Path("configs").resolve())
        selections.append(dict(config="../" + str(path), suite=batch["suite"]))
        for task in batch["tasks"]:
            key = identity(batch, task)
            require(key not in expected and task["disposition"] == "required", key)
            expected[key] = task["isolation"]
    jobs, = {b["jobs"] for b in batches}
    seed, = {b["seed"] for b in batches}
    width = 2 if name == "joint" else 4
    run = dict(schedule="global", group_jobs=width, timeout="180m", seed=seed)
    write(f"configs/runs/{name}.yaml", dict(version=1, run=run, selections=selections))
    data = plan(name)
    require(data["jobs"] == jobs and data["group_jobs"] == width, "job count drift")
    remaining = expected.copy()
    for item in data["Items"]:
        if item["Applicability"] != "SKIP":
            key = source_key(item, "CaseID")
            require(item["Applicability"] == "PENDING_PROBE" and
                    remaining.pop(key, None) == item["isolation"], key)
    require(not remaining, "missing tasks in " + name)
    print(name, len(expected))


def check_independent_claims(pools):
    used = set()
    for pool, groups in pools.items():
        claims = groups[0]
        require(all(keys == claims for keys in groups), "claims changed in " + pool)
        require(used.isdisjoint(claims), "cache pools overlap")
        used.update(claims)
        count = 3 if pool == "member-tests" else 1
        for prefix in ("cache-member:", "cache-slot:", "port:", "work-root:"):
            require(sum(k.startswith(prefix) for k in claims) == count, "missing " + prefix)
    roots = [Path(k.removeprefix("work-root:")) for k in used if k.startswith("work-root:")]
    require(not any(a in b.parents for a in roots for b in roots),
            "nested cache work directories")


def check_joint_slots(plan_data):
    slots = {}
    for group in plan_data["group_resources"]:
        slot = group["slot_id"]
        require(slot and group.get("client_profiles"), "missing isolated client slot")
        claims = set(group["scheduling"]["resource_claims"])
        require("slot:" + slot in claims, "slot binding changed")
        slots.setdefault(slot, []).append(claims)
    require(len(slots) == 2, "expected two independent joint cache slots")
    check_independent_claims(slots)


def check_cache_claims(plan_data, expected_pools):
    pools = {}
    for group in plan_data["group_resources"]:
        if group.get("client_profiles"):
            continue
        policy, = group["resource_policies"]
        require(policy["scope"] == "case", "cache lifetime changed")
        pools.setdefault(policy["target"], []).append(set(group["scheduling"]["resource_claims"]))
    require(pools.keys() == expected_pools, "missing or unexpected isolated pool")
    check_independent_claims(pools)


def prepare(binary, expected_matrix=None):
    shutil.copy2(binary, "runner")
    for subdir in ("profiles", "suites", "ci"):
        shutil.copytree(ROOT / "configs" / subdir, Path("configs", subdir))
    Path("configs/runs").mkdir()
    Path("configs/environments/templates").mkdir(parents=True)
    for src in (ROOT / "configs/environments/templates").glob("*.conf"):
        shutil.copy2(src, "configs/environments/templates")
    shutil.copy2(ROOT / "configs/modules.yaml", "configs")
    shutil.copy2(ROOT / "configs/environments/storage.yaml", "configs/environments")
    Path("configs/deployments").mkdir(exist_ok=True)
    for preset in ("40-dingofs", "16-tikv"):
        shutil.copy2(ROOT / f"configs/deployments/{preset}.yaml", "configs/deployments")
    env_file = ROOT / "configs/environments/40-dingofs.yaml"
    config = read_yaml(env_file)
    env = config["environment"]
    require(env.pop("ssh_credentials_dir") == "credentials/40-dingofs", "credential path drift")
    integration = env["integration"]
    require(integration["client"]["hosts"] == ["node40", "node41", "node42"], "host drift")
    integration["retention"]["automatic"] = False
    integration["client"]["lifecycle"]["health_timeout"] = "3m"
    # Allow ordinary FUSE shutdown to drain pending reads on the 40 site.
    # This changes neither case timeouts nor visibility deadlines.
    integration["client"]["lifecycle"]["stop_timeout"] = "3m"
    env["cleanup_timeout"] = "10m"
    env["workers"]["node42"] = dict(work_root="/home/dingofs/dingofs-test",
                                    dingo_binary="/usr/local/bin/dingo")
    write("configs/environments/worker.yaml", config)
    integration["client"]["hosts"] = ["node41", "node42", "node40"]
    write("configs/environments/ordinary.yaml", config)
    full = read_yaml(ROOT / "configs/runs/full.yaml")
    require(full.get("require_all_cases") is True, "full.yaml must require all cases")
    # Compare against today's full selection, not a prior run's batch ordinals.
    write("configs/runs/full.yaml", full)
    original = plan("full")
    if expected_matrix:
        require(original["matrix_sha256"] == expected_matrix, "unexpected full matrix")
    route = full.get("routes", {}).get("local-clients")
    if route and route.get("worker") == "client-control":
        require(env["worker_bindings"]["client-control"] == "node40", "worker binding drift")
        # The alternate execution overrides only this route in the scratch manifest.
        del route["worker"]
        route["controller"] = "node42"
    elif route and route.get("controller") == "node40":
        route["controller"] = "node42"
    write("configs/runs/all.yaml", full)
    base = plan("all")
    require(base["matrix_sha256"] == original["matrix_sha256"], "worker changed full matrix")
    policy = ROOT / "configs/runs/release.yaml"
    if policy.exists() and read_yaml(policy).get("release", {}).get("matrix_sha256") == base["matrix_sha256"]:
        shutil.copy2(policy, "configs/runs/release.yaml")
    resource_audit(base)
    phases = dispatch(full, base)
    print("full", base["tasks"], "matrix", base["matrix_sha256"])
    paths = [Path("runner"), *Path(".").glob("*.json"),
             *Path("configs").rglob("*")]
    write("inputs.json", {str(p): digest(p) for p in paths if p.is_file()})
    return phases


def results(name):
    if name == "special":
        kind, tag = "regressions", "regression_id"
    else:
        kind, tag = "runs", "run_id"
    log = Path(name + ".log").read_text()
    run_id = re.search(r"\b" + tag + r"=([a-f0-9]{32})\b", log)
    require(run_id, "missing id in " + name)
    return load(Path("output", kind, run_id[1], "report.json"))


def collect(name, data, expected):
    if name == "special":
        require(not data["unverified_cleanups"] and not data.get("controller_error"),
                "regression stopped or cleanup unverified")
        for task in data["tasks"]:
            batch = data["plan"]["batches"][task["batch"] - 1]
            key = identity(batch, task)
            _, original = expected[key]
            require(original in batch["tasks"], f"special task drift {key}")
            yield key, (name, task["verdict"], task["executed"], task.get("reason", ""))
    else:
        require(not data.get("CleanupErrors") and data["environment_lock"]["status"] == "ready"
                and all(g["State"] != "Quarantined" for g in data["Groups"]),
                "cleanup not verified in " + name)
        for item in data["Cases"]:
            if item["Status"] == "SKIP":
                continue
            key = source_key(item, "ID")
            _, original = expected[key]
            for field in ("definition_sha256", "contract_sha256"):
                require(original[field] == item["case_" + field], key)
            status = item["Status"]
            executed = status not in {"BLOCKED", "CANCELLED", "PENDING"}
            yield key, (name, status, executed, " ".join(item.get("Errors") or []))


def check_environment(name, suffix):
    raw = subprocess.check_output(["./runner", "environment", "status", *args_for(name)[2:]])
    Path(name + "." + suffix).write_bytes(raw)
    state = json.loads(raw)
    require(state["status"] == "ready" and not state["held"], "environment not ready")


def execute(phases):
    require(not Path("full.start").exists(), "use a fresh directory for another run")
    expected = {}
    batches = load("all.json")["batches"]
    for index, batch in enumerate(batches, 1):
        for task in batch["tasks"]:
            key = identity(batch, task)
            require(key not in expected, key)
            expected[key] = index, task
    collected = {}
    Path("full.start").write_text(now())
    for name in phases:
        for path, sha in load("inputs.json").items():
            require(digest(path) == sha, "changed input " + path)
        check_environment(name, "pre")
        cmd = ["./runner", "run", *args_for(name), "--keep-report", "--lock-wait", "5m"]
        if name == "file" and any(batches[i].get("requires_process_fault") for i in phases[name]):
            cmd.append("--allow-process-fault")
        if name == "special":
            cmd.extend(FLAGS)
        Path(name + ".start").write_text(now())
        print(name, now(), flush=True)
        with open(name + ".log", "wb") as err, open(name + ".out", "wb") as out:
            result = subprocess.run(cmd, stdout=out, stderr=err)
        Path(name + ".end").write_text(now())
        Path(name + ".exit").write_text(str(result.returncode))
        check_environment(name, "final")
        require(result.returncode in (0, 1, 2, 3), "unexpected runner exit")
        data = results(name)
        phase = list(collect(name, data, expected))
        planned = Counter(identity(batches[i], t) for i in phases[name] for t in batches[i]["tasks"])
        require(Counter(key for key, _ in phase) == planned, "phase drift in " + name)
        for key, value in phase:
            require(key in expected and key not in collected, key)
            collected[key] = value
        print(name, Counter(v[1] for _, v in phase), flush=True)
    require(expected.keys() == collected.keys(), "incomplete coverage")
    with open("comparison.csv", "w", encoding="utf-8-sig", newline="") as out:
        writer = csv.writer(out)
        writer.writerow(["batch", "source", "suite", "group", "profile", "case",
                         "scenario_id", "phase", "status", "executed", "reason"])
        for key, (index, _) in expected.items():
            name, status, executed, reason = collected[key]
            writer.writerow([index, *key, name, status, executed, reason.partition("\n")[0][:250]])
    Path("full.end").write_text(now())
    print(Counter(v[1] for v in collected.values()), now())
    return int(any(int(Path(p + ".exit").read_text()) for p in phases))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path, help="new directory under output/full-matrix/")
    parser.add_argument("--runner", type=Path, required=True)
    parser.add_argument("--expect-matrix", help="require the reviewed full matrix SHA256")
    parser.add_argument("--execute", action="store_true", help="default is dry-run only")
    for flag in FLAGS:
        parser.add_argument(flag, action="store_true")
    opts = parser.parse_args()
    if opts.execute and not all(getattr(opts, f[2:].replace("-", "_")) for f in FLAGS):
        parser.error("execution requires " + " ".join(FLAGS))
    path = opts.directory.resolve()
    require(ROOT / "output/full-matrix" == path.parent and not opts.directory.is_symlink(), "choose a new path under output/full-matrix/")
    binary = opts.runner.resolve(strict=True)
    os.umask(0o077)
    # Keep SSH logins on the controller when changing to the run directory.
    catalog = ROOT / "configs/credentials/ssh.yaml"
    if not os.environ.get("DINGOFS_CREDENTIALS_DIR"):
        if catalog.exists() or catalog.is_symlink():
            os.environ.setdefault("DINGOFS_SSH_CREDENTIALS_FILE", str(catalog))
        os.environ["DINGOFS_CREDENTIALS_DIR"] = str(ROOT / "configs/environments/credentials/40-dingofs")
    path.mkdir(parents=True)
    os.chdir(path)
    phases = prepare(binary, opts.expect_matrix)
    if opts.execute:
        with open(ROOT / "output/.cluster40-fast.lock", "w") as lock:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            return execute(phases)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
