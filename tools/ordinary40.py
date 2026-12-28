"""Plan and run the non-privileged subset of a frozen 40-dingofs Full.

Work in a private copy. Keep source groups intact, compare every task, and
leave exclusivity, lease acquisition and teardown to the existing scheduler.
"""
import argparse
import csv
import fcntl
import json
import os
import re
import shutil
import subprocess
import tempfile
import time
from collections import Counter, defaultdict
from pathlib import Path

import cluster40_fast as fast
from cluster40_fast import require, digest, identity, source_key, write, load, now

ENV = "configs/environments/40-dingofs.yaml"
CLIENT_ENV = "configs/environments/40-ordinary-clients.yaml"
CLIENT_PHASES = ("clients", "files", "cto", "publication", "barriers")
CACHE_ONLY = {("suites/cache/capacity.yaml", "integration"): "files",
              ("suites/cache/node-startup.yaml", "node-startup"): "cto"}
DENY = ("requires_process_fault", "requires_filesystem_control", "privileged_disk_fixture")
FORBIDDEN = {"process-fault", "filesystem-control", "disk-pressure"}


def permitted(batch):
    return (not any(batch.get(k) for k in DENY)
            and batch["route"] in ("main", "same-host") and not batch.get("controller")
            and all(t["disposition"] == "required" and not t.get("unsupported")
                    and not FORBIDDEN.intersection(t["isolation"]["effects"].split(","))
                    for t in batch["tasks"]))


def args(name, rotate=False):
    env = CLIENT_ENV if rotate and name in CLIENT_PHASES else ENV
    return ["--run-file", f"configs/runs/{name}.yaml", "--environment", env]


def plan(name, rotate=False):
    p = json.loads(subprocess.check_output(["./runner", "plan", "--dry-run", *args(name, rotate)]))
    write(name + ".json", p)
    return p


def phase_for(b):
    path, suite = fast.suite_key(b)
    if path == "suites/consistency/cto-matrix.yaml":
        # Preserve the strict CTO matrix as a single serial regression batch.
        return "special"
    if path == "suites/consistency/close-to-open.yaml":
        return "cto"
    if b.get("profile") or b["route"] != "main":
        return "special"
    if path in ("suites/consistency/publication.yaml", "suites/filesystem/publication.yaml"):
        return "publication"
    if path == "suites/cache/fill-policy.yaml" and suite in ("integration", "isolated-clients", "smoke"):
        return "joint"
    if any("cache-lifecycle" in t["isolation"]["effects"] for t in b["tasks"]):
        return "special"
    if any(t["isolation"]["group_access"] == "exclusive" for t in b["tasks"]):
        return "barriers"
    return "clients" if b["jobs"] > 1 else "files"


def balanced_phase(b):
    # Fill the borrowed-cache tail with intact filesystem sessions. Keep
    # temporary cache slots isolated from all mixed-client selections.
    name = phase_for(b)
    if fast.suite_key(b) in (("suites/filesystem/file.yaml", "integration"),
                             ("suites/data/concurrent-io.yaml", "data-transitions")):
        require(name in ("files", "barriers"), "unexpected session assignment")
        return "clients"
    return name


def session_layout(plans):
    sessions = {}
    for plan_data in plans:
        for g in plan_data["group_resources"]:
            # Synthetic Group IDs include the private copy's absolute path.
            source = plan_data["group_sources"][g["group_id"]]
            key = source["source"]["sha256"], source["suite"], source["group"], g.get("slot_id")
            require(key not in sessions, "duplicate session")
            resources = {k: v for k, v in g.items() if k != "group_id"}
            items = [(t["suite"], t["CaseID"], t["scenario_id"], t["environment_profile"],
                      t["isolation"], t["case_concurrency"]) for t in plan_data["Items"]
                     if t["GroupID"] == g["group_id"] and t["Applicability"] != "SKIP"]
            sessions[key] = resources, items
    return sessions


def rotated_layout(baseline, phases):
    # Compare the whole resource description, allowing only the expected SSH
    # target substitution for client roles. Cache hosts and claims stay fixed.
    for name in phases:
        if name == "special":
            continue
        data = load(baseline / (name + ".json"))
        if name in CLIENT_PHASES:
            for group in data["group_resources"]:
                for policy in group["resource_policies"]:
                    if policy["kind"] != "客户端":
                        continue
                    role = policy["name"]
                    before, after = {"client1": (40, 41), "client2": (41, 42), "client3": (42, 40)}[role]
                    prefix = f"dingofs@10.220.32.{before}:"
                    require(policy["target"].startswith(prefix), "unexpected client host")
                    policy["target"] = f"dingofs@10.220.32.{after}:" + policy["target"][len(prefix):]
        yield data


def verify_cache_overlap(data, batches):
    expected = {}
    for b in batches:
        if fast.suite_key(b) not in CACHE_ONLY:
            continue
        for t in b["tasks"]:
            iso = t["isolation"]
            require(permitted(b) and iso["client"] == "none" and iso["effects"] == "cache-lifecycle"
                    and iso["group_access"] == "resource" and iso["cache"] == "isolated"
                    and iso["cache_access"] == "exclusive" and iso["preconditions"] == "owned-members",
                    "unexpected cache-only policy")
        for binding in b["resource_preview"]["bindings"]:
            require(binding["mode"] == "cache" and binding["cache_members"], "missing dedicated cache members")
            for group in binding["groups"]:
                expected[group] = binding["cache_members"]
    groups = {g["group_id"]:g for g in data["group_resources"] if not g.get("client_profiles")}
    require(data["jobs"] == 1, "cache-only sessions must stay serial")
    for binding in data["resource_preview"]["bindings"]:
        if binding["mode"] != "cache":
            continue
        for group in binding["groups"]:
            resources = groups.pop(group)
            members = expected.pop(data["group_sources"][group]["group"])
            require(members == binding["cache_members"], "cache placement changed")
            claims = set(resources["scheduling"]["resource_claims"])
            for member in members:
                require({"cache-member:"+member["endpoint"], "work-root:"+member["work_root"],
                         "port:"+member["endpoint"].split(":")[-1]} <= claims, "missing exclusive cache lease")
    require(not groups and not expected, "cache coverage mismatch")


def prepare(seed_dir, width, balanced=False, rotate=False, overlap=False):
    shutil.copy2(seed_dir / "runner", "runner")
    shutil.copytree(seed_dir / "configs", "configs", ignore=shutil.ignore_patterns("credentials", "*.password", ".adapted"))
    full = plan("full")
    reference = load(seed_dir / "full.json")
    require(full["environment_id"] == "40-dingofs" and full["matrix_sha256"] == reference["matrix_sha256"],
            "unexpected inventory or matrix")
    require([b["tasks"] for b in full["batches"]] == [b["tasks"] for b in reference["batches"]],
            "task or safety policy changed")
    if rotate:
        require(balanced, "rotated clients require session layout validation")
        inventory = fast.read_yaml(Path(ENV))
        client = inventory["environment"]["integration"]["client"]
        require(client["hosts"] == ["node40", "node41", "node42"], "client order drift")
        client["hosts"] = ["node41", "node42", "node40"]
        write(CLIENT_ENV, inventory)
    manifest = fast.read_yaml(Path("configs/runs/full.yaml"))
    queues = defaultdict(list)
    excluded = []
    for i, b in enumerate(full["batches"]):
        if permitted(b):
            phase = balanced_phase(b) if balanced else phase_for(b)
            if overlap:
                require(balanced, "cache overlap requires balanced mode")
                phase = CACHE_ONLY.get(fast.suite_key(b), phase)
            queues[phase].append(i)
        else:
            excluded.append(i)
    audit = {"excluded": excluded, "matrix": full["matrix_sha256"], "phases": {}}
    # Exercise the complete owned-member lifecycle first, before longer
    # phases can hide a controller CLI or cleanup failure.
    for name in ("joint", "clients", "files", "cto", "publication", "barriers", "special"):
        indices = queues[name]
        if not indices:
            continue
        batches = [full["batches"][i] for i in indices]
        expected = {identity(b, t): t for b in batches for t in b["tasks"]}
        require(len(expected) == sum(len(b["tasks"]) for b in batches), "duplicate task source")
        selected = []
        for entry in manifest["selections"]:
            path = fast.source_path((Path("configs/runs") / entry["config"]).resolve())
            suites = [s for s in entry["suites"] if (path, s) in {fast.suite_key(b) for b in batches}]
            if suites:
                selected.append(dict(entry, suites=suites))
        if name == "special":
            run = dict(manifest, selections=selected, require_all_cases=False)
        else:
            seed, = {b["seed"] for b in batches}
            sel = [dict(config=v["config"], suite=s, **({"profiles": v["profiles"]} if "profiles" in v else {}))
                   for v in selected for s in v["suites"]]
            if rotate and name == "clients":
                # Keep the two exclusive writeback groups together at the
                # end so both 50-generation matrices can be dispatched early.
                sel.sort(key=lambda v: v["suite"] == "data-transitions")
            if overlap and name == "cto":
                # The two startup groups share one cache pool. Reserve an
                # initial slot for this serial chain alongside three clients.
                sel.sort(key=lambda v: v["suite"] != "node-startup")
            limit = min(width, 2) if name == "joint" else width
            settings = dict(timeout="240m", seed=seed, group_jobs=limit)
            if name != "cto":
                settings["schedule"] = "global"
            run = dict(version=1, selections=sel, run=settings)
        write(f"configs/runs/{name}.yaml", run)
        p = plan(name, rotate)
        if name == "special":
            require(p["batches"] == batches and all(map(permitted, p["batches"])), "special batch drift")
        else:
            require(not p.get("process_fault_cases") and not p.get("filesystem_control_requested")
                    and not p.get("uses_disk_fixture"), "forbidden resource")
            remaining = expected.copy()
            for item in p["Items"]:
                if item["Applicability"] == "SKIP":
                    continue
                key = source_key(item, "CaseID")
                require(item["Applicability"] == "PENDING_PROBE" and remaining.pop(key)["isolation"] == item["isolation"], key)
            require(not remaining, "missing tasks")
            if name == "joint":
                fast.check_joint_slots(p)
            if overlap and name in CACHE_ONLY.values():
                verify_cache_overlap(p, batches)
        audit["phases"][name] = indices
        print(name, len(expected), flush=True)
    if balanced:
        baseline = seed_dir / "round-1"
        reference_dispatch = load(baseline / "dispatch.json")
        require(audit["excluded"] == reference_dispatch["excluded"] and
                audit["matrix"] == reference_dispatch["matrix"], "ordinary scope changed")
        def layout(root, dispatch):
            if rotate and root == baseline:
                return session_layout(rotated_layout(root, dispatch["phases"]))
            return session_layout(load(root / (k + ".json")) for k in dispatch["phases"] if k != "special")
        current = layout(Path.cwd(), audit)
        if overlap:
            # Cache-only groups came from the v3 route and were checked
            # directly against its original member bindings above.
            current = {k:v for k,v in current.items() if v[0].get("client_profiles")}
            audit["overlap_isolated"] = True
        require(layout(baseline, reference_dispatch) == current,
                "group resources, slots or case order changed")
        audit["layout"] = "balanced"
        if rotate:
            audit["rotated_clients"] = True
    write("dispatch.json", audit)
    write("inputs.json", {str(p): digest(p) for p in [Path("runner"), Path("dispatch.json"), Path("full.json"),
                         *Path("configs").rglob("*")] if p.is_file()})
    print("excluded", sum(len(full["batches"][i]["tasks"]) for i in excluded))


def ready(path):
    state = json.loads(subprocess.check_output(["./runner", "environment", "status", "--environment", ENV]))
    write(path, state)
    require(state["status"] == "ready" and not state["held"], "environment not ready")


def execute():
    require(not Path("start").exists(), "new round requires a fresh directory")
    audit = load("dispatch.json")
    batches = load("full.json")["batches"]
    expected = {identity(b, t): (i + 1, t) for i, b in enumerate(batches) if permitted(b) for t in b["tasks"]}
    started = time.monotonic()
    Path("start").write_text(now())
    seen = set()
    verdicts = Counter()
    executed = 0
    for name, indices in audit["phases"].items():
        for path, sha in load("inputs.json").items():
            require(digest(path) == sha, "changed input " + path)
        planned = Counter(identity(batches[i], t) for i in indices for t in batches[i]["tasks"])
        require(all(permitted(batches[i]) for i in indices), "privileged task in ordinary run")
        ready(name + ".pre")
        Path(name + ".start").write_text(now())
        print(name, now(), flush=True)
        with open(name + ".log", "wb") as log:
            rc = subprocess.call(["./runner", "run", *args(name, audit.get("rotated_clients")), "--lock-wait", "5m"], stdout=log, stderr=subprocess.STDOUT)
        Path(name + ".end").write_text(now())
        ready(name + ".final")
        require(rc in (0, 1, 2, 3), f"abnormal return {rc}")
        data = fast.results(name)
        phase = list(fast.collect(name, data, expected))
        require(Counter(k for k, _ in phase) == planned and not seen.intersection(planned), "source drift")
        with open(name + ".csv", "w", encoding="utf-8-sig", newline="") as f:
            writer = csv.writer(f)
            writer.writerow(["batch","source","suite","group","profile","case","scenario","phase","status","executed","reason"])
            for k, value in phase:
                writer.writerow([expected[k][0], *k, *value[:3], value[3][:350]])
        seen.update(planned)
        counts = Counter(v[1] for _, v in phase)
        verdicts.update(counts)
        executed += sum(bool(v[2]) for _, v in phase)
        print(name, now(), counts, flush=True)
        del data
    require(seen == set(expected), "coverage gap")
    seconds = time.monotonic() - started
    write("finished.json", dict(end=now(), seconds=seconds, accounted=len(seen), executed=executed, results=verdicts))
    print(f"elapsed={seconds/60:.2f} min  executed={executed}/{len(seen)}  results={dict(verdicts)}")
    return executed == len(seen) == verdicts["PASS"]


def new_snapshot():
    """Freeze local inputs without copying credentials or changing the tracked inventory."""
    binary = shutil.which("dingo")
    require(binary and os.path.isabs(binary), "controller dingo not available on PATH")
    base = fast.ROOT / "output"
    base.mkdir(exist_ok=True)
    root = Path(tempfile.mkdtemp(prefix="ordinary40-", dir=base))
    print("snapshot", root, flush=True)
    shutil.copy2(fast.ROOT / "bin/dingofs-test-runner", root / "runner")
    shutil.copytree(fast.ROOT / "configs", root / "configs",
                    ignore=shutil.ignore_patterns("credentials", "*.password", ".adapted"))
    config = fast.read_yaml(root / ENV)
    env = config["environment"]
    integration = env["integration"]
    require("dingo_query_host" not in integration, "review the controller and query host paths")
    for host in integration["client"]["hosts"]:
        env["hosts"][host].setdefault("dingo_binary", integration["dingo_binary"])
    env["workers"]["node40"].setdefault("dingo_binary", integration["dingo_binary"])
    integration["dingo_binary"] = binary
    integration["retention"]["automatic"] = False
    write(root / ENV, config)
    os.chdir(root)
    full = plan("full")
    require(full["matrix_sha256"] == "2bb06a03f28126280d85fb3a4fe6ea672457a831c70a45595b2939a3bdb64ef8",
            "Full matrix has changed; review resource and coverage assumptions before reusing this layout")
    baseline = root / "round-1"
    baseline.mkdir()
    os.chdir(baseline)
    prepare(root, 4)
    return root


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("snapshot", type=Path, nargs="?")
    parser.add_argument("round_name", nargs="?")
    parser.add_argument("--optimized", action="store_true", help="freeze the local 40 inventory and plan 361 ordinary tasks")
    parser.add_argument("--execute", action="store_true")
    parser.add_argument("--balanced", action="store_true", help="overlap independent groups, verify against round-1")
    parser.add_argument("--rotate-clients", action="store_true", help="prefer node41 and node42 for ordinary client groups")
    parser.add_argument("--overlap-isolated", action="store_true", help="schedule independent cache-only groups alongside clients")
    parser.add_argument("--width", type=int, choices=[2, 3, 4], default=4)
    opt = parser.parse_args()
    if opt.optimized:
        if opt.snapshot or opt.round_name or opt.width != 4:
            parser.error("--optimized chooses its own private output and concurrency limits")
        opt.round_name = "round-2"
        opt.balanced = opt.rotate_clients = opt.overlap_isolated = True
    elif not opt.snapshot or not opt.round_name:
        parser.error("use --optimized or specify a snapshot and round name")
    os.umask(0o077)
    (fast.ROOT / "output").mkdir(exist_ok=True)
    with open(fast.ROOT / "output/.cluster40-fast.lock", "a") as lock:
        if opt.execute:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        root = new_snapshot() if opt.optimized else opt.snapshot.resolve(strict=True)
        require(root.is_relative_to((fast.ROOT / "output").resolve()) and re.fullmatch(r"[a-z0-9-]+", opt.round_name), "invalid output")
        dest = root / opt.round_name
        dest.mkdir()
        os.chdir(dest)
        prepare(root, opt.width, opt.balanced, opt.rotate_clients, opt.overlap_isolated)
        if opt.execute:
            if opt.optimized:
                # Keep the control channel independent of client SSH masters.
                wrapper = root / "bin"
                wrapper.mkdir()
                shutil.copyfile(fast.ROOT / "tools/ordinary40_ssh.sh", wrapper / "ssh")
                (wrapper / "ssh").chmod(0o700)
                os.environ["PATH"] = str(wrapper) + os.pathsep + os.environ["PATH"]
                os.environ["DINGOFS_MUX"] = tempfile.mkdtemp(prefix="ordinary40-")
            passed = execute()
            if opt.optimized and not passed:
                raise SystemExit(1)


if __name__ == "__main__":
    main()
