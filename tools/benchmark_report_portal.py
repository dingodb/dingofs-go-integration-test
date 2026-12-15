#!/usr/bin/env python3
"""Exercise report history on synthetic snapshots using local Chromium and the Go server."""

import argparse
import hashlib
import json
import re
import subprocess
import tempfile
from contextlib import contextmanager
from datetime import datetime, timedelta, timezone
from pathlib import Path
from statistics import median

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]


def digest(key):
    return hashlib.sha256(key.encode()).hexdigest()


def populate(root, count, tasks):
    """One failure per run, one recurring check every tenth run, two steps per item."""
    end = datetime.now(timezone.utc).replace(microsecond=0)
    for i in range(count):
        run = digest(str(i))[:32]
        folder = root / run
        folder.mkdir()
        finish = end - timedelta(minutes=count - i)
        data = {
            "RunID": run, "run_name": f"perf-{i:04d}", "run_type": "integration",
            "started_at": (finish - timedelta(seconds=30)).isoformat(),
            "finished_at": finish.isoformat(), "suite_name": "integration",
            "selection_scope": "suite", "selection_digest": digest(str(tasks)),
            "environment_lock": {"environment_id": "benchmark", "status": "ready"},
            "Cases": [],
        }
        for n in range(tasks):
            ok = n > 0
            check = "archive-manifest" if i % 10 == 0 and not ok else "content"
            verdict = "PASS" if ok else "FAIL"
            data["Cases"].append({
                "ID": f"bench.case{n}", "GroupID": f"group{n % 3}", "Status": verdict,
                "case_name": f"跨客户端读写校验 {n}", "InstanceID": digest(f"{run}/{n}"),
                "environment_profile": "dual.no-cache.stage-off", "suite": "integration",
                "case_contract_sha256": digest("read"), "case_definition_sha256": digest(str(n)),
                "step_executions": [
                    {"id": "publish", "actor": "client1", "status": "PASS"},
                    {"id": "verify", "actor": "client2", "status": verdict,
                     "results": [{"key": check, "passed": ok, "expected": "v2",
                                  "actual": "v2" if ok else "v1"}]},
                ],
            })
        (folder / "report.json").write_text(json.dumps(data), encoding="utf-8")


@contextmanager
def serve(binary, root):
    # The server prints the OS-selected loopback port once its index is ready.
    with subprocess.Popen([str(binary), "--history", str(root), "--serve", "127.0.0.1:0"],
                          stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True) as proc:
        try:
            for line in proc.stdout:
                match = re.search(r"http://127[.]0[.]0[.]1:[0-9]+/", line)
                if match:
                    yield match.group()
                    return
            raise RuntimeError("report server failed to start")
        finally:
            proc.terminate()
            proc.wait(timeout=10)


def measure(browser, url, count, tasks):
    page = browser.new_page(viewport={"width": 1366, "height": 768})
    try:
        errors, packets = [], []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("request", lambda req: packets.append(req.url) if "/portal/" in req.url else None)
        page.goto(url)
        page.locator("#portal h1").wait_for()
        nav = page.evaluate("""async () => {
          const entry = performance.getEntriesByType('navigation')[0];
          await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
          const paint = performance.getEntriesByName('first-contentful-paint')[0];
          const data = JSON.parse(document.querySelector('#portal-data').textContent);
          return [entry.encodedBodySize, entry.decodedBodySize, paint?.startTime,
            data.Runs.length, data.Runs[0].Tasks.length, data.Runs[0].Tasks[0].Steps];
        }""")
        if nav[2] is None or nav[3:] != [count, tasks, None] or packets:
            raise AssertionError("history totals, first paint or lazy loading are incorrect")
        page.evaluate("location.hash = 'history'")
        search = page.locator("#portal input[type=search]")
        search.wait_for()
        elapsed = search.evaluate("""async field => {
          const start = performance.now();
          field.value = 'archive-manifest';
          field.dispatchEvent(new Event('input', {bubbles:true}));
          await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)));
          return performance.now() - start;
        }""")
        rows = page.locator("#portal main a.caseid")
        if rows.count() != min(50, (count + 9) // 10) or packets:
            raise AssertionError("search missed checks or fetched full evidence")
        rows.first.click()
        page.locator("#portal .finding").first.click()
        page.locator("#portal .detail .steps").wait_for()
        if len(packets) != 1 or "archive-manifest" not in page.locator("#portal .detail").inner_text() or errors:
            raise AssertionError(f"incorrect task evidence or browser errors: {errors}")
        return nav[0], nav[1], nav[2], elapsed
    finally:
        page.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, default=ROOT / "bin/dingofs-test-runner-report")
    parser.add_argument("--runs", nargs="+", type=int, default=[100, 500, 1000])
    parser.add_argument("--tasks", type=int, default=15)
    parser.add_argument("--repeat", type=int, default=3)
    args = parser.parse_args()
    if min(*args.runs, args.repeat, args.tasks) <= 0:
        parser.error("counts must be positive")
    with sync_playwright() as pw:
        browser = pw.chromium.launch(args=["--no-proxy-server"])
        for count in args.runs:
            with tempfile.TemporaryDirectory(prefix="report-portal-") as tmp:
                populate(Path(tmp), count, args.tasks)
                with serve(args.binary.resolve(), tmp) as url:
                    samples = [measure(browser, url, count, args.tasks) for _ in range(args.repeat)]
                result = dict(zip(["encoded_bytes", "html_bytes", "fcp_ms", "search_ms"],
                                  [round(median(values), 1) for values in zip(*samples)]))
                print(json.dumps(dict(runs=count, tasks_per_run=args.tasks, repeats=args.repeat, **result)),
                      flush=True)
        browser.close()


if __name__ == "__main__":
    main()
