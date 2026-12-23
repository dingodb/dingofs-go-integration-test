#!/usr/bin/env python3
"""Run paired local-resource pilots under the existing environment lock.

This is an acceptance helper, not a scheduler. Inputs are self-contained YAML;
execute it on the resource host. It never upgrades or clears borrowed caches.
"""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import shutil
import signal
import statistics
import subprocess
import time

import yaml

_cancel_signal = 0


class PilotCancelled(Exception):
    def __init__(self, signum):
        super().__init__(f"cancelled by signal {signum}; child cleanup awaited")
        self.signum = signum


def request_cancel(signum, _frame):
    # Record, do not throw inside Popen/file handling. Repeated signals cannot
    # interrupt the wait for the runner's cleanup.
    global _cancel_signal
    if not _cancel_signal:
        _cancel_signal = signum


def check_cancelled():
    if _cancel_signal:
        raise PilotCancelled(_cancel_signal)


def execution_peak(report):
    events = []
    for group in report.get("Groups", []):
        start, end = group.get("execution_start_offset"), group.get("execution_end_offset")
        if not isinstance(start, int) or not isinstance(end, int) or start <= 0 or end <= start:
            raise ValueError("actual monotonic execution interval missing or invalid")
        events.extend(((start, 1), (end, -1)))
    active = peak = 0
    for _, delta in sorted(events):  # Ends precede starts at an equal instant.
        active += delta
        peak = max(peak, active)
    return peak

def validate_inputs(config, environment, suite):
    for doc in (config, environment):
        if not isinstance(doc, dict) or any(k in doc for k in ("profile_files", "environment_file", "environment_profiles_file", "environment_profiles_files")):
            raise ValueError("pilot requires self-contained YAML without file imports")
    if environment.get("hosts") or environment.get("preparation"):
        raise ValueError("pilot requires local resources without an upgrade adapter")
    def check_hosts(value):
        if isinstance(value, dict):
            if value.get("host"):
                raise ValueError("run the pilot on the resource host; SSH inventory is unsupported")
            for child in value.values(): check_hosts(child)
        elif isinstance(value, list):
            for child in value: check_hosts(child)
    check_hosts(environment)
    check_hosts(config)
    if config.get("version") != 4 or suite not in config.get("suites", {}):
        raise ValueError("pilot requires a named version 4 Suite")
    if len(config.get("environment_profiles", {})) < 2:
        raise ValueError("pilot requires at least two independent environment profiles")


def report_signature(report):
    if (not report.get("suite_complete") or report.get("Cancelled") or report.get("Errors")
            or report.get("CleanupErrors") or report.get("environment_lock", {}).get("status") != "ready"):
        raise ValueError("run incomplete, failed, cancelled or environment not safely released")
    groups, cases = report.get("Groups", []), report.get("Cases", [])
    if len(groups) < 2 or not cases:
        raise ValueError("missing pilot groups/cases")
    ids = [g["GroupID"] for g in groups]
    if len(set(ids)) != len(ids): raise ValueError("duplicate Group results")
    for g in groups:
        if (g.get("State") != "Closed" or g.get("Errors") or g.get("Jobs") != 1
                or g.get("PrepareCount") != g.get("CloseCount")):
            raise ValueError("group lifecycle incomplete or inner concurrency enabled")
    coverage = []
    for c in cases:
        checks = c.get("Checks") or []
        keys = [x["Key"] for x in checks]
        if (c.get("Status") != "PASS" or c.get("Errors") or not c.get("case_definition_sha256")
                or not checks or not all(x.get("Passed") for x in checks)
                or not set(c.get("Required") or []).issubset(keys) or len(set(keys)) != len(keys)):
            raise ValueError("case failed/skipped or required checks missing")
        coverage.append((c["GroupID"], c["ID"], c["case_definition_sha256"], c.get("case_definition_version"),
                         c.get("case_contract_sha256"), sorted(c.get("Required") or []), sorted(keys), c.get("VerifiedBytes")))
    identities = [(c[0], c[1]) for c in coverage]
    if len(set(identities)) != len(identities) or set(c[0] for c in coverage) != set(ids):
        raise ValueError("case/group coverage mismatch")
    effective = copy.deepcopy(report.get("effective_groups", {}))
    if not effective: raise ValueError("effective Group evidence missing")
    for g in effective.values():
        for key in ("RunID", "SessionID", "OutputDir"):
            g.pop(key, None)
    return {"cases": sorted(coverage), "seed": report["Seed"], "suite": report.get("suite_name"),
            "required": report.get("required"), "timeout": report.get("Environment", {}).get("timeout"),
            "profiles": report.get("effective_profiles"), "groups": effective}


def compare_reports(serial, parallel):
    if serial.get("group_jobs") != 1 or serial.get("peak_group_jobs") != 1:
        raise ValueError("serial baseline did not run at group_jobs=1")
    if parallel.get("group_jobs") != 2 or parallel.get("peak_group_jobs") != 2:
        raise ValueError("parallel pilot did not demonstrate two overlapping Groups")
    if execution_peak(serial) != 1 or execution_peak(parallel) != 2:
        raise ValueError("callback execution intervals do not prove actual concurrency")
    if report_signature(serial) != report_signature(parallel):
        raise ValueError("coverage, assertions, Profile, seed, contract or timeout changed")


def summarize(trials):
    rounds = sorted(set(t["round"] for t in trials))
    if len(rounds) < 3 or rounds != list(range(1, len(rounds)+1)):
        raise ValueError("at least three complete paired rounds required")
    for n in rounds:
        if sorted(t["group_jobs"] for t in trials if t["round"] == n) != [1, 2]:
            raise ValueError("incomplete or duplicate paired round")
    durations = {j: [t["wall_seconds"] for t in trials if t["group_jobs"] == j] for j in (1, 2)}
    if any(not (0 < d < float("inf")) for values in durations.values() for d in values):
        raise ValueError("invalid timing evidence")
    serial, parallel = statistics.median(durations[1]), statistics.median(durations[2])
    return {"serial_median_seconds": serial, "parallel_median_seconds": parallel,
            "serial_range_seconds": [min(durations[1]), max(durations[1])],
            "parallel_range_seconds": [min(durations[2]), max(durations[2])],
            "reduction_percent": 100 * (1 - parallel / serial), "median_improved": parallel < serial}


def sha256(path):
    # Resource hosts can use Python older than hashlib.file_digest (3.11).
    digest = hashlib.sha256()
    with open(path, "rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def dependency_hashes(doc):
    found = {}
    def visit(value):
        if isinstance(value, dict):
            for key, child in value.items():
                if key in {"client_binary", "binary", "dingo_binary", "base_config", "client_base_config", "config_file"} and child:
                    found[str(child)] = sha256(child)
                else: visit(child)
        elif isinstance(value, list):
            for child in value: visit(child)
    visit(doc)
    return found


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2, ensure_ascii=False) + "\n")


def check_resources(environment, dest):
    """Record residuals in a dedicated local inventory without saving process arguments."""
    env = environment["environment"]
    clients = env.get("clients", {})
    settings = clients.get("settings", {})
    resources = [settings, *clients.get("instances", {}).values()]
    pools = env.get("remote_cache", {}).get("isolated_pools", {})
    for pool in pools.values():
        resources.extend(pool["nodes"].values())
    roots, ports = set(), set()
    for resource in resources:
        if resource.get("work_root"):
            roots.add(os.path.normpath(resource["work_root"]))
        if resource.get("listen_port"):
            ports.add(resource["listen_port"])
        span = resource.get("runtime", {}).get("ports", {}).get("range")
        if span:
            ports.update(range(span[0], span[1] + 1))
    if not roots or not ports or any(not os.path.isabs(r) or r == "/" for r in roots):
        raise ValueError("resource checks require dedicated absolute work roots and a port range or cache ports")

    def owned(path):
        return any(path == root or path.startswith(root + "/") for root in roots)

    sockets = subprocess.run(["ss", "-H", "-ltn"], check=True, capture_output=True, text=True)
    listening = {int(line.split()[3].rsplit(":", 1)[1]) for line in sockets.stdout.splitlines()}
    mounted = [line.split()[4].replace(r"\040", " ") for line in Path("/proc/self/mountinfo").read_text().splitlines()]
    pids = []
    for path in Path("/proc").glob("[0-9]*/cmdline"):
        try:
            argv = path.read_bytes().split(b"\0")
        except (FileNotFoundError, ProcessLookupError, PermissionError):
            continue
        if any(owned(os.fsdecode(arg).split("=", 1)[-1]) for arg in argv):
            pids.append(int(path.parent.name))
    result = {"busy_ports": sorted(ports & listening), "mounts": list(filter(owned, mounted)),
              "process_ids": sorted(pids)}
    write_json(dest, result)
    if any(result.values()):
        raise ValueError(f"pilot resources not idle; see {dest}")


def command(args, prefix, *, accepted_codes=(0,)):
    check_cancelled()
    started = time.monotonic()
    with prefix.with_suffix(".stdout").open("wb") as stdout, prefix.with_suffix(".stderr").open("wb") as stderr:
        proc = subprocess.Popen(args, stdout=stdout, stderr=stderr)
        try:
            while True:
                if _cancel_signal:
                    if proc.poll() is None:
                        proc.send_signal(_cancel_signal)
                    proc.wait()
                    check_cancelled()
                try:
                    code = proc.wait(timeout=0.1)
                    break
                except subprocess.TimeoutExpired:
                    pass
        except KeyboardInterrupt:
            # Let the runner stop dispatch and perform its independent cleanup.
            proc.send_signal(signal.SIGINT)
            proc.wait()
            raise
        finally:
            write_json(prefix.with_suffix(".command.json"), {"argv": args, "exit_code": proc.returncode,
                                                           "wall_seconds": time.monotonic()-started})
    if code not in accepted_codes:
        raise ValueError(f"command failed ({code}); see {prefix}.stderr")
    check_cancelled()
    return time.monotonic()-started


def run(args, output, state):
    source = Path(args.binary).resolve(strict=True)
    binary = output / "dingofs-test-runner"
    shutil.copyfile(source, binary)
    binary.chmod(0o500)
    config_path, environment_path = output / "suite.input.yaml", output / "environment.yaml"
    shutil.copyfile(Path(args.config).resolve(strict=True), config_path)
    shutil.copyfile(Path(args.environment).resolve(strict=True), environment_path)
    # Validate before a YAML library can discard duplicate keys or normalize input.
    command([str(binary), "validate", "--config", str(config_path), "--environment", str(environment_path)], output / "validate-input")
    config, environment = yaml.safe_load(config_path.read_text()), yaml.safe_load(environment_path.read_text())
    validate_inputs(config, environment, args.suite)
    dry_run = getattr(args, "dry_run", False)
    inspect = getattr(args, "check_resources", False) and not dry_run
    dependencies = None if dry_run else dependency_hashes({"suite": config, "inventory": environment})
    state["inputs"] = {"binary_sha256": sha256(binary), "suite_sha256": sha256(config_path),
                       "environment_sha256": sha256(environment_path), "dependencies": dependencies}
    canonical = None
    reports = {}
    for n in range(1, args.rounds+1):
        for jobs in ((1, 2) if n % 2 else (2, 1)):
            trial = output / f"round-{n}-jobs-{jobs}"
            trial.mkdir()
            if not dry_run and dependency_hashes({"suite": config, "inventory": environment}) != dependencies:
                raise ValueError("component binary or base configuration changed")
            selected = copy.deepcopy(config)
            selected.setdefault("run", {}).update(group_jobs=jobs, jobs=1, output=str(trial / "output" / "runs"))
            path = trial / "suite.yaml"
            path.write_text(yaml.safe_dump(selected, sort_keys=False))
            common = ["--config", str(path), "--environment", str(environment_path), "--suite", args.suite,
                      "--lock-wait", "0s", "--task-id", f"resource-concurrency-{output.name}-{n}-{jobs}"]
            if inspect:
                check_resources(environment, trial / "before.json")
            plan_args = ["--dry-run"] if dry_run else []
            command([str(binary), "plan", *plan_args, *common], trial / "plan")
            planned = json.loads((trial / "plan.stdout").read_text())
            allowed = {"READY", "PENDING_PROBE"} if dry_run else {"READY"}
            if planned.get("Errors") or not planned.get("Items") or any(x.get("Applicability") not in allowed for x in planned["Items"]):
                raise ValueError("pilot plan has non-READY cases")
            if len({row["GroupID"] for row in planned["Items"]}) < 2:
                raise ValueError("pilot plan must select at least two independent batches")
            expected = sorted((x["GroupID"], x["CaseID"]) for x in planned["Items"])
            if dry_run:
                summary = planned["dry_run"]
                if (summary["unmet_required_selections"] or summary["inapplicable_tasks"]
                        or summary["selected_tasks"] != len(expected) or planned["group_jobs"] != jobs
                        or planned["jobs"] != 1 or (canonical is not None and canonical != expected)):
                    raise ValueError("incomplete or inconsistent pilot dry-run")
                canonical = expected
                state["trials"].append({"round": n, "group_jobs": jobs, "dry_run": summary})
                continue
            print(f"round {n}/{args.rounds}, group_jobs={jobs}: running", flush=True)
            permissions = ["--allow-process-fault"] if getattr(args, "allow_process_fault", False) else []
            try:
                elapsed = command([str(binary), "run", *permissions, *common], trial / "run")
            except BaseException:
                if inspect:
                    try:
                        check_resources(environment, trial / "after.json")
                    except Exception as exc:
                        state["resource_error"] = str(exc)
                raise
            if inspect:
                check_resources(environment, trial / "after.json")
            paths = list((trial / "output" / "runs").glob("*/report.json"))
            if len(paths) != 1: raise ValueError("expected exactly one run report")
            report = json.loads(paths[0].read_text())
            signature = report_signature(report)
            if sorted((c["GroupID"], c["ID"]) for c in report["Cases"]) != expected:
                raise ValueError("executed coverage differs from plan")
            if canonical is not None and signature != canonical:
                raise ValueError("semantic inputs or coverage changed across trials")
            canonical = signature
            if dependency_hashes({"suite": config, "inventory": environment}) != dependencies:
                raise ValueError("component changed during trial")
            if report.get("group_jobs") != jobs or report.get("peak_group_jobs") != jobs:
                raise ValueError("requested group concurrency not observed")
            actual_peak = execution_peak(report)
            if actual_peak != jobs:
                raise ValueError("no actual execution overlap at requested concurrency")
            reports[n, jobs] = report
            state["trials"].append({"round": n, "group_jobs": jobs, "wall_seconds": elapsed,
                                    "report": str(paths[0].relative_to(output)),
                                    "peak_group_jobs": report["peak_group_jobs"],
                                    "actual_peak_group_jobs": actual_peak,
                                    "group_queue_seconds_sum": sum(g.get("queue_duration", 0) for g in report["Groups"])/1e9,
                                    "group_wall_seconds_sum": sum(g.get("wall_duration", 0) for g in report["Groups"])/1e9})
            write_json(output / "summary.json", state)
        if not dry_run:
            compare_reports(reports[n, 1], reports[n, 2])
    if dry_run:
        state["status"] = "static_validation_only"
        return
    state.update(summarize(state["trials"]))
    state["status"] = "complete"


def main():
    global _cancel_signal
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("binary", "config", "environment", "output"):
        parser.add_argument("--"+name, required=True)
    parser.add_argument("--suite", default="pilot")
    parser.add_argument("--rounds", type=int, default=3)
    parser.add_argument("--dry-run", action="store_true", help="validate paired plans offline, without probing or running clients")
    parser.add_argument("--check-resources", action="store_true", help="check dedicated local ports, mounts and processes before and after execution")
    parser.add_argument("--allow-process-fault", action="store_true", help="authorize fault cases on owned processes during execution")
    args = parser.parse_args()
    if args.rounds < 3: parser.error("--rounds must be at least 3")
    os.umask(0o077)
    output = Path(args.output).absolute()
    output.mkdir(parents=True, exist_ok=False)
    state = {"status": "running", "trials": [], "note": "Timing sums can overlap; use wall_seconds for total runtime."}
    code = 0
    _cancel_signal = 0
    previous = {sig: signal.signal(sig, request_cancel) for sig in (signal.SIGINT, signal.SIGTERM)}
    try:
        run(args, output, state)
        if not args.dry_run and not state["median_improved"]: code = 1
    except (Exception, KeyboardInterrupt) as exc:
        state.update(status="blocked", error=str(exc) or "interrupted")
        code = 128 + exc.signum if isinstance(exc, PilotCancelled) else (130 if isinstance(exc, KeyboardInterrupt) else 2)
    finally:
        write_json(output / "summary.json", state)
        print(json.dumps(state, ensure_ascii=False, indent=2), flush=True)
        for sig, handler in previous.items(): signal.signal(sig, handler)
    return code


if __name__ == "__main__":
    raise SystemExit(main())
