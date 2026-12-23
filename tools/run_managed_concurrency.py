#!/usr/bin/env python3
"""Compare group_jobs=1 and 2 on the managed consistency or regular selection."""
import argparse
from collections import Counter
import copy
import itertools
import json
import os
from pathlib import Path
import signal
import sys

import yaml

from run_resource_concurrency import (PilotCancelled, command, execution_peak, request_cancel,
                                      sha256, write_json)

ROOT = Path(__file__).resolve().parents[1]
PAGINATION = "meta.readdir_pagination_large_dir"


def selection(target, output):
    # Both halves must resolve to the same absolute suite path: that path is
    # part of the runner's batch ID. Never copy the SSH environment inventory.
    config_root = ROOT / "configs"
    inputs = output / "inputs"
    sources = {}

    def snapshot(path, category):
        path = path.resolve(strict=True)
        path.relative_to(config_root / category)
        if path.suffix != ".yaml":
            raise ValueError(f"expected YAML input: {path}")
        dest = inputs / path.relative_to(config_root)
        if path not in sources:
            dest.parent.mkdir(parents=True, exist_ok=True)
            dest.write_bytes(path.read_bytes())
            sources[path] = sha256(dest)
        return dest

    if target == "regular":
        path = snapshot(config_root / "runs/regular.yaml", "runs")
        manifest = yaml.safe_load(path.read_text())
    else:
        path = snapshot(config_root / "suites/consistency/namespace.yaml", "suites")
        run = yaml.safe_load(path.read_text())["run"]
        manifest = {"version": 1, "selections": [{"config": "../suites/consistency/namespace.yaml", "suite": "integration"}],
                    "run": {"type": "integration", "seed": run["seed"], "timeout": run["timeout"]}}
    for item in manifest["selections"]:
        source = (config_root / "runs" / item["config"]).resolve(strict=True)
        frozen = snapshot(source, "suites")
        item["config"] = str(frozen)
        suite = yaml.safe_load(frozen.read_text())
        refs = list(suite.get("profile_files", []))
        for block in [suite, *suite.get("suites", {}).values()]:
            refs.extend(block.get("environment_profiles_files", []))
            if "environment_profiles_file" in block:
                refs.append(block["environment_profiles_file"])
        for ref in refs:
            if Path(ref).is_absolute():
                raise ValueError("managed comparisons require relative profile references")
            snapshot(source.parent / ref, "profiles")
    if any(sha256(path) != digest for path, digest in sources.items()):
        raise ValueError("configuration changed while capturing inputs")
    return manifest


def prepare(args, output):
    manifest = selection(args.target, output)
    plans = []
    for jobs in (1, 2):
        trial = output / f"groups-{jobs}"
        trial.mkdir()
        manifest["run"].update(group_jobs=jobs, output=str(trial / "output" / "runs"))
        path = trial / "run.yaml"
        path.write_text(yaml.safe_dump(manifest, sort_keys=False))
        common = ["--strict-coverage", "--run-file", str(path), "--environment", str(args.environment),
                  "--lock-wait", "0s", "--task-id", f"managed-{args.target}-{output.name}-{jobs}"]
        command([str(args.binary), "plan", "--dry-run", *common], trial / "plan")
        plan = json.loads((trial / "plan.stdout").read_text())
        if not plan.get("batch_plans"):
            raise ValueError("missing batch_plans, rebuild dingofs-test-runner with lifecycle preview support")
        if (plan.get("Errors") or plan.get("process_fault_cases") or plan["filesystem_control_requested"]
                or plan["jobs"] != 2 or plan["group_jobs"] != jobs or not plan["strict_coverage"]
                or plan["dry_run"]["unmet_required_selections"] or plan["dry_run"]["batches"] < 2
                or any(b["mode"] != "managed" or b.get("new_filesystem") or b.get("joint_cache")
                       for b in plan["batch_plans"])):
            raise ValueError("expected an ordinary managed regression with jobs=2 and at least two batches")
        target = [i for i in plan["Items"] if i["CaseID"] == PAGINATION and i["Applicability"] == "PENDING_PROBE"]
        if len(target) != 1 or target[0]["case_concurrency"] != {"mode": "RunAlone", "reason": "MetadataLoad"}:
            raise ValueError("expected exactly one reviewed pagination task")
        if any(r["scheduling"].get("exclusive_reasons") for r in plan["group_resources"]
               if r["group_id"] == target[0]["GroupID"]):
            raise ValueError("pagination batch is still globally exclusive")
        plans.append((trial, common, plan))
    if dict(plans[0][2], group_jobs=2) != plans[1][2]:
        raise ValueError("paired plans differ beyond group_jobs")
    return plans


def check_sources(plan):
    # Group IDs are path-based and survive edits to the selected suite.
    sources = {src["source"]["path"]: src["source"]["sha256"]
               for item in plan["Items"] for src in item.get("selection_sources", [])}
    for path, expected in sources.items():
        if sha256(path) != expected:
            raise ValueError(f"suite changed since planning: {path}")


def normalized_groups(report, groups):
    # Compare all launch settings except the identities allocated by the runner.
    effective = copy.deepcopy(report["effective_groups"])
    if effective.keys() != groups.keys():
        raise ValueError("effective batch set changed")
    for key, group in effective.items():
        session = groups[key]["SessionID"]
        endpoints = set()
        for client in group["Clients"]:
            if not client.get("port_range"):
                continue
            role = client["Role"]
            low, high = client["port_range"]
            port = client.pop("DummyServerPort")
            endpoint = (groups[key]["client_hosts"][role], port)
            if endpoint in endpoints:
                raise ValueError(f"duplicate port on one host for {key}")
            endpoints.add(endpoint)
            root = Path(client["WorkRoot"])
            if (groups[key]["client_ports"][role] != port or not low <= port <= high
                    or root.parts[-2:] != ("runtime-" + report["RunID"], session + "-" + role)):
                raise ValueError(f"invalid dynamic port or working directory for {key} {role}")
            client["WorkRoot"] = str(root.parents[1])
        for field in ("RunID", "SessionID", "OutputDir"):
            group.pop(field, None)
    return effective


def overlap_seconds(groups, target):
    overlap = 0
    for left, right in itertools.combinations(groups.values(), 2):
        duration = (min(left["execution_end_offset"], right["execution_end_offset"])
                    - max(left["execution_start_offset"], right["execution_start_offset"]))
        if duration <= 0:
            continue
        a, b = left["scheduling"], right["scheduling"]
        a_keys, b_keys = set(a.get("resource_claims", ())), set(b.get("resource_claims", ()))
        if (a.get("exclusive_reasons") or b.get("exclusive_reasons")
                or a_keys & b_keys
                or a_keys.intersection(b.get("shared_resource_claims", ()))
                or b_keys.intersection(a.get("shared_resource_claims", ()))):
            raise ValueError("overlap with an exclusive or shared resource")
        if target in (left["GroupID"], right["GroupID"]):
            overlap += duration
    return overlap / 1e9


def cache_signature(case, group):
    # Counters and ports can change on each launch. The measured paths, verdicts
    # and restoration of temporary flags must not change between healthy runs.
    paths = sorted(k for k in case if k.endswith(("_path", "_path_baseline")))
    if case.get("isolation_reason") != "SharedObservation" or case["Status"] != "PASS":
        return paths
    if (not {"cache_path", "local_cache_path", "local_cache_path_baseline"}.intersection(paths)
            or any(case[k].get("status") != "PASS" for k in paths)):
        raise ValueError(f"missing or unsuccessful cache path for {case['ID']}")
    if case["ID"] in ("cache.local_stage_remote_fill_true_writeback_read",
                      "cache.local_stage_remote_fill_false_writeback_read"):
        clear = case.get("cache_clear", {})
        port = group.get("client_ports", {}).get("client1")
        if not clear.get("flags_restored") or not clear.get("port") or (port and clear["port"] != port):
            raise ValueError(f"cache clearing was not verified for {case['ID']}")
    return paths


def case_signature(report, plan, groups):
    expected = {(i["GroupID"], i["CaseID"]): i for i in plan["Items"] if i["Applicability"] == "PENDING_PROBE"}
    exclusions = sorted((group, x["case_id"], x["reason"])
                        for group, rows in report.get("profile_exclusions", {}).items() for x in rows)
    skipped = sorted((i["GroupID"], i["CaseID"], reason)
                     for i in plan["Items"] if i["Applicability"] == "SKIP" for reason in i["Missing"])
    if exclusions != skipped or len(expected) != plan["dry_run"]["selected_tasks"]:
        raise ValueError("profile exclusions or selected task count changed")
    cases, instances, intervals, remounts = {}, set(), {}, {}
    for c in report["Cases"]:
        group, case = c["GroupID"], c["ID"]
        key = (group, case)
        if key not in expected or key in cases or c["Status"] not in ("PASS", "FAIL"):
            raise ValueError(f"unexpected, repeated or unsuccessful task {key}")
        item = expected[key]
        policy = item["case_concurrency"]
        if c.get("selection_sources") != item["selection_sources"]:
            raise ValueError(f"selection source or suite digest changed since planning for {case}")
        if (c["SessionID"] != groups[group]["SessionID"] or not c["InstanceID"] or c["InstanceID"] in instances
                or c["concurrency_mode"] != policy["mode"] or c.get("isolation_reason") != policy.get("reason")):
            raise ValueError(f"task identity or scheduling changed for {key}")
        instances.add(c["InstanceID"])
        checks = c["Checks"] or []
        keys = sorted(check["Key"] for check in checks)
        if not c["case_definition_sha256"] or not c["case_contract_sha256"]:
            raise ValueError(f"missing definition or contract digest for {case}")
        if c["Status"] == "PASS" and (not checks or c.get("Errors") or not all(check["Passed"] for check in checks)
                or len(set(keys)) != len(keys) or not set(c["Required"] or []).issubset(keys)):
            raise ValueError(f"missing or failed checks for {case}")
        start, duration = c["queue_duration"], c["run_duration"]
        if start < 0 or duration <= 0:
            raise ValueError(f"missing execution interval for {case}")
        events = intervals.setdefault(group, [])
        alone = policy["mode"] == "RunAlone"
        if any((alone or exclusive) and start < end and begin < start + duration for begin, end, exclusive in events):
            raise ValueError(f"batch-local isolation violated for {case}")
        events.append((start, start + duration, alone))
        if c.get("isolation_reason") == "ClientLifecycle" and c["Status"] == "PASS":
            evidence = c["remount"]
            before = (evidence["before_writer"], evidence["before_reader"])
            after = (evidence["after_writer"], evidence["after_reader"])
            if remounts.get(group, before) != before or any(x == y for x, y in zip(before, after)):
                raise ValueError(f"broken remount identity chain for {case}")
            remounts[group] = after
        cases[key] = (c["case_definition_sha256"], c["case_contract_sha256"], c["case_definition_version"],
                      sorted(c["Required"] or []), keys, c["VerifiedBytes"], c.get("consistency_contract"),
                      cache_signature(c, groups[group]), c["Status"])
    if cases.keys() != expected.keys():
        raise ValueError("executed coverage differs from plan")
    return cases


def verify(report, plan):
    jobs = plan["group_jobs"]
    failed = [f"{c['environment_profile']} / {c['ID']}" for c in report["Cases"] if c["Status"] == "FAIL"]
    if (report.get("suite_complete") != (not failed) or not report.get("strict_coverage") or report.get("Cancelled")
            or report.get("Errors") or report.get("CleanupErrors") or report["environment_lock"]["status"] != "ready"
            or report["environment_lock"].get("held")):
        raise ValueError("incomplete execution or environment not released")
    if report["group_jobs"] != jobs or report["peak_group_jobs"] != jobs or execution_peak(report) != jobs:
        raise ValueError("actual overlap does not match group_jobs")
    batches = {b["group_id"]: b for b in plan["batch_plans"]}
    resources = {r["group_id"]: r["scheduling"] for r in plan["group_resources"]}
    groups = {g["GroupID"]: g for g in report["Groups"]}
    if (groups.keys() != batches.keys() or groups.keys() != resources.keys() or len(groups) != len(report["Groups"])
            or len({g["SessionID"] for g in groups.values()}) != len(groups)):
        raise ValueError("missing, duplicated or reused batch session")
    lifecycle = {}
    restarts = Counter(c["GroupID"] for c in report["Cases"]
                       if c.get("isolation_reason") == "ClientLifecycle" and c["Status"] == "PASS")
    for key, g in groups.items():
        counts = g["client_lifecycle"]
        # In these two suites each lifecycle task restarts both clients once.
        mounts = batches[key]["initial_managed_mounts"] * (1 + g["RestartCount"])
        if (not g["SessionID"] or g["State"] != "Closed" or g.get("Errors") or g["Jobs"] != batches[key]["jobs"]
                or g["PrepareCount"] != 1 or g["CloseCount"] != 1
                or counts["started_processes"] != counts["released_clients"]
                or counts["ready_mounts"] != counts["released_mounts"]
                or counts["ready_mounts"] != mounts or counts["started_processes"] != mounts
                or restarts[key] > g["RestartCount"] or (not failed and restarts[key] != g["RestartCount"])):
            raise ValueError(f"unbalanced client lifecycle for {key}")
        for field in ("resource_claims", "shared_resource_claims", "exclusive_reasons"):
            if sorted(g["scheduling"].get(field, [])) != sorted(resources[key].get(field, [])):
                raise ValueError(f"scheduling changed for {key}")
        lifecycle[key] = (g["RestartCount"], counts)
    cases = case_signature(report, plan, groups)
    target = next(g for g, case in cases if case == PAGINATION)
    overlap = overlap_seconds(groups, target)
    if jobs == 2 and not overlap:
        raise ValueError("pagination batch did not overlap another batch")
    launches = sorted((c["group_id"], c["role"], c.get("host"), c.get("version"),
                       c.get("base_config", {}).get("sha256")) for c in report["client_configs"])
    if len(launches) != sum(v[1]["ready_mounts"] for v in lifecycle.values()):
        raise ValueError("missing client launch evidence")
    signature = (cases, lifecycle, normalized_groups(report, groups), launches, report["effective_profiles"],
                 report["required"], report["Seed"], report["Environment"]["timeout"], report["environment_source"],
                 report["runner_sha256"], report["profile_sources"])
    return signature, {"group_jobs": jobs, "actual_peak_group_jobs": jobs, "pagination_batch_overlap_seconds": overlap,
                       "passed": len(cases)-len(failed), "failed": failed,
                       "checks": sum(len(c[4]) for c in cases.values()), "batches": len(groups),
                       "ready_mounts": sum(v[1]["ready_mounts"] for v in lifecycle.values()),
                       "released_mounts": sum(v[1]["released_mounts"] for v in lifecycle.values())}


def verify_trial(trial, plan):
    reports = list((trial / "output" / "runs").glob("*/report.json"))
    if len(reports) != 1:
        raise ValueError(f"expected one report under {trial}")
    result = json.loads(reports[0].read_text())
    signature, metrics = verify(result, plan)
    invocation = json.loads((trial / "run.command.json").read_text())
    if invocation["exit_code"] != int(bool(metrics["failed"])) or invocation["wall_seconds"] <= 0:
        raise ValueError(f"run was unsuccessful under {trial}")
    metrics.update(wall_seconds=invocation["wall_seconds"], report=str(reports[0].relative_to(trial.parent)))
    return signature, metrics


def compare(state, baseline, signature):
    state["same_inputs"] = baseline[1:] == signature[1:]
    state["same_case_results"] = baseline[0] == signature[0]
    serial, parallel = state["trials"]
    if serial["failed"] or parallel["failed"]:
        state["status"] = "failed"
        return
    if not state["same_inputs"] or not state["same_case_results"]:
        raise ValueError("coverage, assertions, lifecycle or execution settings differ between runs")
    state.update(status="complete", reduction_percent=100 * (1 - parallel["wall_seconds"] / serial["wall_seconds"]))


def run(args, state):
    env_digest = sha256(args.environment)
    plans = prepare(args, args.output)
    state["plan"] = {k: v for k, v in plans[0][2]["dry_run"].items() if k != "inapplicable_reasons"}
    if args.dry_run:
        state["status"] = "static_validation_only"
        return
    signatures = []
    for trial, common, plan in plans:
        if sha256(args.binary) != state["runner_sha256"]:
            raise ValueError("runner changed during the comparison")
        if sha256(args.environment) != env_digest:
            raise ValueError("environment changed during the comparison")
        check_sources(plan)
        print(f'{trial.name}: launching {state["plan"]["selected_tasks"]} tasks', flush=True)
        # A clean assertion failure permits a diagnostic second run. Errors,
        # unknown cleanup or incomplete coverage always stop the pair.
        command([str(args.binary), "run", *common], trial / "run", accepted_codes=(0, 1))
        signature, metrics = verify_trial(trial, plan)
        signatures.append(signature)
        state["trials"].append(metrics)
        write_json(args.output / "summary.json", state)
    compare(state, *signatures)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--target", choices=("consistency", "regular"), default="consistency")
    parser.add_argument("--binary", type=Path, default=ROOT / "bin/dingofs-test-runner")
    parser.add_argument("--environment", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True, help="new directory for both plans and reports")
    parser.add_argument("--dry-run", action="store_true", help="compare the two plans offline without acquiring a lock")
    args = parser.parse_args()
    args.binary = args.binary.resolve(strict=True)
    args.environment = args.environment.resolve(strict=True)
    args.output = args.output.absolute()
    os.umask(0o077)
    args.output.mkdir(parents=True, exist_ok=False)
    state = {"target": args.target, "status": "running", "trials": [], "runner_sha256": sha256(args.binary)}
    for sig in (signal.SIGINT, signal.SIGTERM):
        signal.signal(sig, request_cancel)
    code = 0
    try:
        run(args, state)
        if state["status"] == "failed":
            code = 1
    except (Exception, KeyboardInterrupt) as exc:
        state.update(status="blocked", error=str(exc) or "interrupted")
        code = 128 + exc.signum if isinstance(exc, PilotCancelled) else 2
    finally:
        write_json(args.output / "summary.json", state)
        print(json.dumps(state, ensure_ascii=False, indent=2))
    return code


if __name__ == "__main__":
    sys.exit(main())
