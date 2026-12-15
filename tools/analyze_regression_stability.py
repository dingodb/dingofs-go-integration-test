#!/usr/bin/env python3
"""Compare independent strict managed runs with one frozen dry-run plan."""

import argparse
from collections import Counter
from datetime import datetime
import hashlib
import json
from pathlib import Path
import subprocess
import sys


def read(path):
    with path.open(encoding="utf-8") as f:
        return json.load(f)


def selected(plan):
    """Keep distinct suites even when both select the same case and profile."""
    items = [i for i in plan["Items"] if i["Applicability"] == "PENDING_PROBE"]
    tasks = {(i["GroupID"], i["CaseID"], i["environment_profile"]): i["selection_sources"]
             for i in items}
    dry = plan["dry_run"]
    if (not plan.get("strict_coverage") or plan.get("Errors") or dry["unmet_required_selections"]
            or not tasks or len(tasks) != dry["selected_tasks"] or len(tasks) != len(items)):
        raise ValueError("expected a strict plan with unique selected tasks and no coverage gaps")
    return tasks


def audited(paths, runner):
    # Never use a command, runner path, or sidecar provided by a report.
    runner = runner.resolve(strict=True)
    digest = hashlib.sha256(runner.read_bytes()).hexdigest()
    for path in paths:
        path = path.resolve(strict=True)
        report = read(path)
        if report["runner_sha256"] != digest:
            raise ValueError(f"{path}: different runner binary")
        job = subprocess.run([runner, "audit", "--report", path], stdout=subprocess.PIPE,
                             check=False, timeout=120)
        audit = json.loads(job.stdout)
        if job.returncode != audit["exit_code"]:
            raise ValueError(f"{path}: audit exit code mismatch")
        yield report, audit


def lifecycle(report):
    counts = Counter()
    gap = False
    for group in report["Groups"] or []:
        values = group.get("client_lifecycle") or {}
        # A rollback can release more than it started. Never offset another group's deficit.
        for used, released in (("started_processes", "released_clients"),
                               ("ready_mounts", "released_mounts")):
            counts[used] += values.get(used, 0)
            counts[released] += values.get(released, 0)
            gap |= values.get(used, 0) > values.get(released, 0)
    return dict(counts), gap


def inputs(report):
    return (report["runner_sha256"], report["selection_digest"], report["Seed"],
            report["run_environment"], report["environment_source"]["sha256"],
            report["effective_profiles_sha256"])


def summarize(plan, runs):
    tasks = selected(plan)
    series = {task: [] for task in tasks}
    rounds = []
    run_ids = set()
    baseline = previous_end = None
    hosts = {}
    for report, audit in runs:
        rid = report["RunID"]
        if (not rid or rid in run_ids or report.get("parent_run") or not report.get("strict_coverage")
                or report["selection_scope"] != "run-file" or audit["run_id"] != rid
                or audit["environment_id"] != report["run_environment"]):
            raise ValueError(f"{rid}: duplicate, replay, non-strict or mismatched run")
        run_ids.add(rid)
        # The initial checkpoint survives a killed controller. Its job count
        # is zero and it has no end time. Keep its entire planned denominator.
        unfinished = not report.get("finished_at")
        start = datetime.fromisoformat(report["started_at"].replace("Z", "+00:00"))
        end = None if unfinished else datetime.fromisoformat(report["finished_at"].replace("Z", "+00:00"))
        if (end and start > end) or (previous_end and start < previous_end):
            raise ValueError(f"{rid}: supply non-overlapping runs in chronological order")
        previous_end = end or start
        current = inputs(report)
        if baseline is None:
            baseline = current
        if current != baseline or (report["group_jobs"] != plan["group_jobs"]
                                   and not (unfinished and report["group_jobs"] == 0)):
            raise ValueError(f"{rid}: runner, seed, environment, concurrency or selection changed")
        launches = Counter()
        for config in report.get("client_configs") or []:
            if config.get("status") != "generated":
                continue
            launches[config["group_id"], config["session_id"]] += 1
            client = config["group_id"], config["role"]
            version = (config.get("host", "local"), config["version"], config["base_config"]["sha256"])
            if not all(version) or hosts.setdefault(client, version) != version:
                raise ValueError(f"{rid}: client host, build or base configuration changed")
        expected = Counter({(g["GroupID"], g["SessionID"]): g["client_lifecycle"].get("started_processes", 0)
                            for g in report["Groups"] or [] if g.get("client_lifecycle")})
        launches_confirmed = not unfinished and +expected == launches

        cases = {}
        for case in report["Cases"] or []:
            key = case["GroupID"], case["ID"], case["environment_profile"]
            if key not in series or key in cases or case.get("selection_sources") != tasks[key]:
                raise ValueError(f"{rid}: unexpected, changed or duplicate task {key}")
            cases[key] = case
        counts = Counter(c["Status"] for c in cases.values())
        counts["MISSING"] += len(tasks) - len(cases)
        resources, gap = lifecycle(report)
        lock = report.get("environment_lock") or {}
        isolated = (lock.get("status") == "quarantined" or
                    any(g["State"] == "Quarantined" for g in report["Groups"] or []))
        if unfinished:
            isolated, gap = None, None
        clean = not unfinished and audit["cleanup_confirmed"] and not isolated and not gap
        verified = (clean and launches_confirmed and not audit.get("evidence_problems")
                    and counts["PASS"] == audit["verified_pass"]
                    and counts["FAIL"] == audit["verified_fail"])
        started = 0
        for key in tasks:
            c = cases.get(key, {})
            steps = c.get("step_executions") or []
            started += any(s.get("started_at") and not s.get("parent_id") for s in steps)
            status = c.get("Status", "MISSING")
            if not verified and status in ("PASS", "FAIL"):
                status = "UNVERIFIED"
            point = {"status": status, "instance_id": c.get("InstanceID", "")}
            if status == "FAIL":
                point["failure_step"] = next((s["id"] for s in steps if s.get("status") == "FAIL"
                                              and not s.get("parent_id")), "")
            series[key].append(point)
        rounds.append({"run_id": rid, "started_at": report["started_at"], "finished_at": report.get("finished_at"),
                       "reported": dict(+counts), "started": started,
                       "verified_pass": counts["PASS"] if verified else 0,
                       "verified_fail": counts["FAIL"] if verified else 0,
                       "audit_exit": audit["exit_code"], "verified": verified, "isolated": isolated,
                       "launches_confirmed": launches_confirmed, "cleanup_confirmed": clean,
                       "resource_gap": gap, "lifecycle": resources})

    n = len(rounds)
    if n < 2:
        raise ValueError("at least two independent runs are required")
    task_rows, classes = [], Counter()
    for (group, case, profile), points in series.items():
        states = [p["status"] for p in points]
        kind = {frozenset(["PASS"]): "always_pass", frozenset(["FAIL"]): "always_fail",
                frozenset(["PASS", "FAIL"]): "mixed"}.get(frozenset(states), "incomplete")
        classes[kind] += 1
        task_rows.append({"group": group, "case": case, "profile": profile, "classification": kind,
                          "rounds": points})
    size = len(tasks)
    unfinished_runs = sum(not r["finished_at"] for r in rounds)
    metrics = {
        "planned_per_round": size, "planned": size * n,
        "unfinished_runs": unfinished_runs,
        "started": sum(r["started"] for r in rounds),
        "verified_pass": sum(r["verified_pass"] for r in rounds),
        "verified_fail": sum(r["verified_fail"] for r in rounds),
        "first_round_pass_rate": rounds[0]["verified_pass"] / size,
        "attempt_pass_rate": sum(r["verified_pass"] for r in rounds) / (n * size),
        "mixed_rate": None if classes["incomplete"] else classes["mixed"] / size,
        "isolated_rate": None if unfinished_runs else sum(r["isolated"] for r in rounds) / n,
        "resource_gap_rate": None if unfinished_runs else sum(r["resource_gap"] for r in rounds) / n,
        "unconfirmed_cleanup_rate": sum(not r["cleanup_confirmed"] for r in rounds) / n,
        "classifications": dict(classes),
    }
    if classes["incomplete"] or any(r["audit_exit"] not in (0, 1) or not r["verified"] for r in rounds):
        code = 2
    elif metrics["verified_fail"] or any(r["audit_exit"] for r in rounds):
        code = 1
    else:
        code = 0
    return {"exit_code": code, "runner_sha256": baseline[0], "selection_digest": baseline[1],
            "seed": baseline[2], "environment": baseline[3], "metrics": metrics,
            "rounds": rounds, "tasks": task_rows}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--runner", type=Path, required=True, help="original trusted runner binary")
    parser.add_argument("--plan", type=Path, required=True, help="strict plan --dry-run JSON")
    parser.add_argument("--output", type=Path, help="new JSON file, default stdout")
    parser.add_argument("reports", nargs="+", type=Path, help="chronological report.json files")
    args = parser.parse_args()
    try:
        result = summarize(read(args.plan), audited(args.reports, args.runner))
        payload = json.dumps(result, ensure_ascii=False, indent=2)
        if args.output:
            with args.output.open("x", encoding="utf-8") as f:
                print(payload, file=f)
            print(json.dumps(result["metrics"], ensure_ascii=False))
        else:
            print(payload)
        return result["exit_code"]
    except (OSError, ValueError, TypeError, KeyError, AttributeError, subprocess.SubprocessError) as exc:
        print(f"stability analysis: {exc}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
