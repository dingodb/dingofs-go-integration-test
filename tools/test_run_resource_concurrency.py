import copy
import contextlib
import io
import json
from pathlib import Path
import sys
import os
import signal
import subprocess
import tempfile
import time
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import yaml

from run_resource_concurrency import check_resources, compare_reports, run, summarize, validate_inputs


def report(jobs):
    return {
        "suite_complete": True, "Cancelled": False, "Errors": [], "CleanupErrors": [],
        "Seed": 7, "suite_name": "pilot", "selection_scope": "suite",
        "group_jobs": jobs, "peak_group_jobs": jobs,
        "environment_lock": {"status": "ready"}, "Environment": {"timeout": "10m"},
        "effective_profiles": {"a": {"local": {"EnableCache": False}}},
        "effective_groups": {"a": {"ConsistencyContract": "bounded-convergence", "SessionID": "random"}},
        "required": {"a": ["fs.smoke"], "b": ["fs.smoke"]},
        "Groups": [{"GroupID": g, "State": "Closed", "Errors": [], "Jobs": 1,
                    "PrepareCount": 1, "CloseCount": 1,
                    "execution_start_offset": 1 if g == "a" else (101 if jobs == 1 else 51),
                    "execution_end_offset": 101 if g == "a" else (201 if jobs == 1 else 151)} for g in ("a", "b")],
        "Cases": [{"GroupID": g, "ID": "fs.smoke", "Status": "PASS", "Errors": [],
                   "case_definition_sha256": "definition", "case_definition_version": 1,
                   "Required": ["data"], "Checks": [{"Key": "data", "Passed": True}],
                   "VerifiedBytes": 65536} for g in ("a", "b")],
    }


class ComparisonTest(unittest.TestCase):
    fixtures = Path(__file__).resolve().parents[1] / "internal/runner/testdata/resource-concurrency"

    def test_dry_run_checks_all_plans_without_resource_access(self):
        def offline(args, prefix):
            if args[1] == "validate":
                return
            self.assertEqual(args[1:3], ["plan", "--dry-run"])
            settings = yaml.safe_load((prefix.parent / "suite.yaml").read_text())["run"]
            items = [{"GroupID": g, "CaseID": c, "Applicability": "PENDING_PROBE"}
                     for g, c in [("data", "data.append_visibility"), ("metadata", "meta.rename_visibility")]]
            summary = {"selected_tasks": 2, "inapplicable_tasks": 0, "unmet_required_selections": 0}
            prefix.with_suffix(".stdout").write_text(json.dumps(
                dict(settings, dry_run=summary, Items=items)))

        with tempfile.TemporaryDirectory() as directory, patch("run_resource_concurrency.command", offline), \
                patch("run_resource_concurrency.dependency_hashes") as hashes, \
                patch("run_resource_concurrency.check_resources") as probe:
            args = SimpleNamespace(binary=sys.executable, config=self.fixtures / "data-metadata.yaml",
                                   environment=self.fixtures / "environment.yaml", suite="pilot",
                                   rounds=3, dry_run=True, check_resources=True)
            state = {"trials": []}
            run(args, Path(directory), state)
            hashes.assert_not_called()
            probe.assert_not_called()
            self.assertEqual(state["status"], "static_validation_only")
            self.assertNotIn("median_improved", state)
            self.assertEqual([t["group_jobs"] for t in state["trials"]], [1, 2, 2, 1, 1, 2])

    def test_residual_check_limits_evidence_to_dedicated_resources(self):
        env = yaml.safe_load((self.fixtures / "environment.yaml").read_text())
        root = env["environment"]["clients"]["settings"]["work_root"]
        sockets = "\n".join(f"LISTEN 0 128 [::]:{port} [::]:*" for port in (11251, 51352, 51353))
        with tempfile.TemporaryDirectory() as directory, \
                patch("run_resource_concurrency.subprocess.run", return_value=SimpleNamespace(stdout=sockets)), \
                patch.object(Path, "glob", return_value=[Path("/proc/7/cmdline")]), \
                patch.object(Path, "read_bytes", return_value=f"test\0--dir={root}/a\0secret".encode()), \
                patch.object(Path, "read_text", return_value=f"1 2 3 / {root}/mnt\n4 5 6 / {root}-other"):
            path = Path(directory) / "before.json"
            with self.assertRaisesRegex(ValueError, "not idle"):
                check_resources(env, path)
            with path.open() as f:
                self.assertEqual(json.load(f), {"busy_ports": [11251, 51352], "mounts": [root + "/mnt"],
                                                "process_ids": [7]})

    def test_failed_run_keeps_original_error_and_checks_residuals(self):
        def fake(args, prefix):
            if args[1] == "run":
                self.assertIn("--allow-process-fault", args)
                raise ValueError("runner failed")
            self.assertNotIn("--allow-process-fault", args)
            if args[1] == "plan":
                items = [{"GroupID": g, "CaseID": "cache_node.start_conf", "Applicability": "READY"}
                         for g in ("a", "b")]
                prefix.with_suffix(".stdout").write_text(json.dumps({"Items": items}))

        with tempfile.TemporaryDirectory() as directory, patch("run_resource_concurrency.command", fake), \
                patch("run_resource_concurrency.dependency_hashes", return_value={}), \
                patch("run_resource_concurrency.check_resources", side_effect=[None, ValueError("port busy")]) as check:
            args = SimpleNamespace(binary=sys.executable, config=self.fixtures / "cache.yaml",
                                   environment=self.fixtures / "environment.yaml", suite="pilot",
                                   rounds=3, check_resources=True, allow_process_fault=True)
            state = {"trials": []}
            with self.assertRaisesRegex(ValueError, "runner failed"), contextlib.redirect_stdout(io.StringIO()):
                run(args, Path(directory), state)
            self.assertEqual([call[0][1].name for call in check.call_args_list], ["before.json", "after.json"])
            self.assertEqual(state["resource_error"], "port busy")

    def test_equal_coverage_with_distinct_runtime_identity(self):
        a, b = report(1), report(2)
        b["effective_groups"]["a"]["SessionID"] = "different"
        compare_reports(a, b)

    def test_rejects_false_speedups(self):
        mutations = {
            "skip": lambda r: r["Cases"][0].update(Status="SKIP"),
            "failure": lambda r: r["Cases"][0].update(Status="FAIL"),
            "lost-case": lambda r: r["Cases"].pop(),
            "lost-check": lambda r: r["Cases"][0].update(Checks=[]),
            "lost-required-check": lambda r: r["Cases"][0].update(Required=[]),
            "less-data": lambda r: r["Cases"][0].update(VerifiedBytes=1),
            "different-seed": lambda r: r.update(Seed=8),
            "longer-timeout": lambda r: r["Environment"].update(timeout="1h"),
            "profile": lambda r: r["effective_profiles"]["a"]["local"].update(EnableCache=True),
            "contract": lambda r: r["effective_groups"]["a"].update(ConsistencyContract="close-to-open"),
            "case-contract": lambda r: r["Cases"][0].update(case_contract_sha256="changed-behavior"),
            "no-overlap": lambda r: r.update(peak_group_jobs=1),
            "dispatch-only-overlap": lambda r: r["Groups"][1].update(execution_start_offset=101, execution_end_offset=201),
            "residue": lambda r: r.update(CleanupErrors=["residual member"]),
            "quarantine": lambda r: r["environment_lock"].update(status="quarantined"),
            "unclosed": lambda r: r["Groups"][0].update(CloseCount=0),
            "inner-parallel": lambda r: r["Groups"][0].update(Jobs=2),
        }
        for name, mutate in mutations.items():
            with self.subTest(name=name):
                parallel = report(2)
                mutate(parallel)
                with self.assertRaises(ValueError):
                    compare_reports(report(1), parallel)

    def test_requires_three_pairs_and_reports_measured_gain(self):
        trials = [{"round": n, "group_jobs": j, "wall_seconds": seconds}
                  for n in range(1, 4) for j, seconds in ((1, 10), (2, 6))]
        result = summarize(trials)
        self.assertEqual(result["serial_median_seconds"], 10)
        self.assertEqual(result["parallel_median_seconds"], 6)
        self.assertAlmostEqual(result["reduction_percent"], 40)
        self.assertTrue(result["median_improved"])
        with self.assertRaises(ValueError):
            summarize(trials[:-1])
        self.assertFalse(summarize([dict(t, wall_seconds=10) for t in trials])["median_improved"])

    def test_rejects_imports_remote_resources_and_incomplete_selection(self):
        config = {"version": 4, "environment_profiles": {"a": {}, "b": {}}, "suites": {"pilot": {"run_on_profiles": "all", "cases": ["fs.smoke"]}}}
        env = {"environment": {"id": "test", "mode": "managed"}}
        validate_inputs(config, env, "pilot")
        for key, value in (("profile_files", ["../p.yaml"]), ("environment_file", "old.yaml"), ("environment_profiles_file", "../external.yaml")):
            with self.assertRaises(ValueError): validate_inputs(dict(config, **{key: value}), env, "pilot")
        with self.assertRaises(ValueError): validate_inputs(config, dict(env, hosts={"node": {"address": "remote"}}), "pilot")
        bad = copy.deepcopy(config)
        del bad["environment_profiles"]["b"]
        with self.assertRaises(ValueError): validate_inputs(bad, env, "pilot")

    def test_requires_selected_suite(self):
        config = {"version": 4, "environment_profiles": {"a": {}, "b": {}}, "suites": {}}
        with self.assertRaises(ValueError):
            validate_inputs(config, {}, "missing")

    def test_orchestration_pins_inputs_alternates_and_stops_on_nonready(self):
        # Synthetic CLI exercises subprocess/file handling only, not performance.
        for ready in (True, False):
            with self.subTest(ready=ready), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                fake = root / "fake-cli"
                fixture = json.dumps(report(1))
                fake.write_text(f'''#!{sys.executable}
import json, sys, yaml
from pathlib import Path
args = sys.argv[1:]
if args[0] == "validate": sys.exit(0)
config = yaml.safe_load(Path(args[args.index("--config")+1]).read_text())
if args[0] == "plan":
    print(json.dumps({{"Items": [{{"GroupID": g, "CaseID": "fs.smoke", "Applicability": {"'READY'" if ready else "'BLOCKED'"}}} for g in ("a", "b")]}}))
else:
    result = json.loads({fixture!r})
    result["group_jobs"] = result["peak_group_jobs"] = config["run"]["group_jobs"]
    if result["group_jobs"] == 2:
        result["Groups"][1].update(execution_start_offset=51, execution_end_offset=151)
    path = Path(config["run"]["output"]) / "run"
    path.mkdir(parents=True)
    (path / "report.json").write_text(json.dumps(result))
''')
                fake.chmod(0o700)
                config = root / "input.yaml"
                config.write_text(yaml.safe_dump({"version": 4, "environment_profiles": {"a": {}, "b": {}}, "suites": {"pilot": {"run_on_profiles": "all", "cases": ["fs.smoke"]}}}))
                original = config.read_bytes()
                env = root / "env.yaml"
                env.write_text("environment: {id: test, mode: managed}\n")
                output = root / "evidence"
                output.mkdir()
                args = SimpleNamespace(binary=str(fake), config=str(config), environment=str(env), suite="pilot", rounds=3)
                state = {"trials": []}
                with contextlib.redirect_stdout(io.StringIO()):
                    if ready:
                        run(args, output, state)
                        self.assertEqual([(t["round"], t["group_jobs"]) for t in state["trials"]], [(1,1),(1,2),(2,2),(2,1),(3,1),(3,2)])
                        self.assertEqual(state["status"], "complete")
                        self.assertEqual(len(state["inputs"]["binary_sha256"]), 64)
                    else:
                        with self.assertRaisesRegex(ValueError, "non-READY"):
                            run(args, output, state)
                        self.assertEqual(state["trials"], [])
                        self.assertFalse(list(output.glob("*/output/runs")))
                self.assertEqual(config.read_bytes(), original)

    def test_sigterm_waits_for_child_cleanup_and_saves_evidence(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            fake = root / "fake-cli"
            marker, cleaned = root / "started", root / "cleaned"
            fake.write_text(f'''#!{sys.executable}
import os, signal, time
from pathlib import Path
def stop(signum, frame):
    signal.signal(signal.SIGTERM, signal.SIG_IGN)
    signal.signal(signal.SIGINT, signal.SIG_IGN)
    time.sleep(.2)
    Path({str(cleaned)!r}).write_text("cleaned")
    raise SystemExit(128 + signum)
signal.signal(signal.SIGTERM, stop)
signal.signal(signal.SIGINT, stop)
Path({str(marker)!r}).write_text(str(os.getpid()))
while True: time.sleep(.1)
''')
            fake.chmod(0o700)
            config, env = root / "suite.yaml", root / "env.yaml"
            config.write_text("version: 3\n")
            env.write_text("environment: {id: test}\n")
            output = root / "evidence"
            child = None
            with (root / "log").open("wb") as log:
                proc = subprocess.Popen([sys.executable, str(Path(__file__).with_name("run_resource_concurrency.py")),
                    "--binary", str(fake), "--config", str(config), "--environment", str(env), "--output", str(output)], stdout=log, stderr=log)
                try:
                    deadline = time.monotonic() + 5
                    while not marker.exists() and time.monotonic() < deadline: time.sleep(.01)
                    self.assertTrue(marker.exists(), (root / "log").read_text())
                    child = int(marker.read_text())
                    proc.send_signal(signal.SIGTERM)
                    time.sleep(.05)
                    if proc.poll() is None: proc.send_signal(signal.SIGTERM)
                    self.assertEqual(proc.wait(timeout=5), 143)
                    self.assertTrue(cleaned.exists())
                    self.assertEqual(json.loads((output / "summary.json").read_text())["status"], "blocked")
                    self.assertEqual(json.loads((output / "validate-input.command.json").read_text())["exit_code"], 143)
                    with self.assertRaises(ProcessLookupError): os.kill(child, 0)
                finally:
                    if proc.poll() is None: proc.kill(); proc.wait()
                    if child:
                        try: os.kill(child, signal.SIGKILL)
                        except ProcessLookupError: pass


if __name__ == "__main__":
    unittest.main()
