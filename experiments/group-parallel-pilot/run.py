#!/usr/bin/env python3
"""Run the six-round pilot on the configured host; --dry-run is static only."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import statistics
import subprocess
import time


def replace_setting(text, key, value):
    result, count = re.subn(rf"(?m)^  {re.escape(key)}:.*$", lambda _: f"  {key}: {value}", text)
    if count != 1:
        raise ValueError(f"expected exactly one run.{key}")
    return result


def check_report(report, jobs):
    groups, cases = report.get("Groups", []), report.get("Cases", [])
    if (not report.get("suite_complete") or len(groups) != 2 or len(cases) != 6
            or report.get("Errors") or report.get("CleanupErrors")
            or any(c.get("Status") != "PASS" for c in cases)
            or any(g.get("State") != "Closed" or g.get("Errors") for g in groups)
            or report.get("peak_group_jobs") != jobs):
        raise RuntimeError("pilot did not pass, clean up, or reach expected concurrency; inspect report")
    if [g.get("slot_id") for g in groups] != ["pilot-a", "pilot-b"]:
        raise RuntimeError("unexpected slot assignment")


def check_resources(environment):
    ports = set(re.findall(r"dummy_server_port: (\d+)", environment))
    roots = re.findall(r"work_root: (\S+)", environment)
    sockets = subprocess.run(["ss", "-H", "-ltn"], check=True, capture_output=True, text=True).stdout
    busy = [line for line in sockets.splitlines()
            if len(line.split()) > 3 and line.split()[3].rsplit(":", 1)[-1] in ports]
    mounts = Path("/proc/self/mountinfo").read_text().splitlines()
    mounted = [line for line in mounts if len(line.split()) > 4
               and any(line.split()[4] == root or line.split()[4].startswith(root + "/") for root in roots)]
    processes = []
    for path in Path("/proc").glob("[0-9]*/cmdline"):
        try:
            argv = path.read_bytes().replace(b"\0", b" ").decode(errors="replace")
        except (FileNotFoundError, PermissionError, ProcessLookupError):
            continue
        if any(root in argv for root in roots):
            processes.append(path.parent.name)
    evidence = {"busy_ports": busy, "mounts": mounted, "process_ids": processes}
    if busy or mounted or processes:
        raise RuntimeError(f"pilot resources not idle: {evidence}")
    return evidence


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", required=True)
    p.add_argument("--output", required=True, help="new directory for configs, logs and reports")
    p.add_argument("--dry-run", action="store_true", help="validate configurations without probing or running clients")
    args = p.parse_args()
    binary = str(Path(args.binary).resolve(strict=True))
    source = Path(__file__).resolve().parent
    output = Path(args.output).resolve()
    output.mkdir(parents=True, exist_ok=False)
    environment = (source / "environment.yaml").read_text()
    (output / "environment.yaml").write_text(environment)
    template = (source / "suite.yaml").read_text()
    rows = []
    for round_number in range(1, 4):
        # Alternate order to reduce systematic warm-up/order bias.
        for jobs in ((1, 2) if round_number % 2 else (2, 1)):
            label = f"round-{round_number}-groups-{jobs}"
            configuration = replace_setting(template, "group_jobs", jobs)
            configuration = replace_setting(configuration, "output", json.dumps(str(output / label)))
            path = output / f"{label}.yaml"
            path.write_text(configuration)
            subprocess.run([binary, "validate", "--config", str(path), "--environment", str(output / "environment.yaml")], check=True)
            if args.dry_run:
                continue
            pre = check_resources(environment)
            plan = subprocess.run([binary, "plan", "--config", str(path), "--environment", str(output / "environment.yaml"), "--suite", "pilot"], capture_output=True, text=True)
            (output / f"{label}-plan.json").write_text(plan.stdout)
            (output / f"{label}-plan.stderr").write_text(plan.stderr)
            plan.check_returncode()
            start = time.perf_counter()
            result = subprocess.run([binary, "run", "--config", str(path), "--environment", str(output / "environment.yaml"), "--suite", "pilot"], capture_output=True, text=True)
            elapsed = time.perf_counter() - start
            (output / f"{label}.stdout").write_text(result.stdout)
            (output / f"{label}.stderr").write_text(result.stderr)
            # Run post-check even if the test process failed. Never kill residual resources here.
            post = check_resources(environment)
            reports = list((output / label).glob("*/report.json"))
            if len(reports) != 1:
                raise RuntimeError(f"expected one report for {label}")
            report = json.loads(reports[0].read_text())
            row = {"round": round_number, "group_jobs": jobs, "wall_seconds": elapsed,
                   "exit_code": result.returncode, "report": str(reports[0]),
                   "peak_group_jobs": report.get("peak_group_jobs"), "before": pre, "after": post}
            rows.append(row)
            (output / "runs.json").write_text(json.dumps(rows, indent=2))
            result.check_returncode()
            check_report(report, jobs)
    summary = {"status": "STATIC_VALIDATION_ONLY" if args.dry_run else "COMPLETE",
               "binary_sha256": hashlib.sha256(Path(binary).read_bytes()).hexdigest(), "runs": rows}
    if rows:
        serial = statistics.median(r["wall_seconds"] for r in rows if r["group_jobs"] == 1)
        parallel = statistics.median(r["wall_seconds"] for r in rows if r["group_jobs"] == 2)
        summary.update(serial_median_seconds=serial, parallel_median_seconds=parallel,
                       speedup=serial / parallel, reduction_percent=100 * (1 - parallel / serial))
    (output / "summary.json").write_text(json.dumps(summary, indent=2))
    print(json.dumps(summary, indent=2))


if __name__ == "__main__":
    main()
