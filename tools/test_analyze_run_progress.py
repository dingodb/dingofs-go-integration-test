import hashlib
import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from analyze_run_progress import inspect_run


class ProgressTests(unittest.TestCase):
    def setUp(self):
        temp = TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        run, selection = "a" * 32, "b" * 64
        instance = "c" * 32
        self.case = {"ID": "first", "GroupID": "g", "SessionID": "session",
                     "InstanceID": instance, "Status": "FAIL"}
        self.data = {"run_id": run, "selection_digest": selection, "case": self.case}
        self.result = self.root / (instance + "-result.json")
        self.record = {"case_id": "first", "group_id": "g", "state": "recorded",
                       "session_id": "session", "instance_id": instance, "result": self.result.name,
                       "started_at": "start", "recorded_at": "end", "observed_status": "FAIL"}
        self.running = {"case_id": "next", "group_id": "g", "state": "running",
                        "instance_id": "d" * 32, "session_id": "session", "started_at": "start"}
        self.index = {"version": 1, "report_written": False, "run_id": run, "selection_digest": selection,
                      "tasks": [self.record, self.running]}
        self.report = {"RunID": run, "selection_digest": selection,
                       "Cases": [{"ID": "first", "GroupID": "g"}, {"ID": "next", "GroupID": "g"}]}
        self.save()

    def save(self):
        raw = json.dumps(self.data).encode()
        self.result.write_bytes(raw)
        self.record["sha256"] = hashlib.sha256(raw).hexdigest()
        (self.root / "progress.json").write_text(json.dumps(self.index))
        (self.root / "report.json").write_text(json.dumps(self.report))

    def test_live(self):
        result = inspect_run(self.root)
        self.assertTrue(result["observations_only"])
        self.assertFalse(result["report_written"])
        self.assertEqual(result["states"], {"recorded": 1, "running": 1})
        self.assertEqual(result["observed_statuses"], {"FAIL": 1})
        self.assertNotIn("verdict", result)

    def test_partial_step_journal_is_diagnostic_only(self):
        step = {**self.running, "run_id": self.index["run_id"], "id": "baseline", "status": "START"}
        path = self.root / (self.running["instance_id"] + "-steps.jsonl")
        path.write_text(json.dumps(step) + '\n{"id":')
        detail = inspect_run(self.root)["attention"][1]
        self.assertEqual((detail["last_step"], detail["last_step_status"]), ("baseline", "START"))
        self.assertTrue(detail["partial_last_line"])
        self.assertNotIn("observed_status", detail)
        step["group_id"] = "foreign"
        path.write_text(json.dumps(step) + "\n")
        with self.assertRaisesRegex(ValueError, "step identity"):
            inspect_run(self.root)

    def test_changed_or_missing_evidence(self):
        self.result.write_bytes(b"{}")
        with self.assertRaisesRegex(ValueError, "SHA-256"):
            inspect_run(self.root)
        self.result.unlink()
        with self.assertRaises(OSError):
            inspect_run(self.root)

    def test_wrong_case_even_with_matching_hash(self):
        self.case["SessionID"] = "other"
        self.save()
        with self.assertRaisesRegex(ValueError, "identity"):
            inspect_run(self.root)

    def test_untrusted_file_reference(self):
        self.result.rename(self.root / "other")
        self.result.symlink_to("other")
        with self.assertRaises(OSError):
            inspect_run(self.root)
        self.result.unlink()
        self.record["result"] = "../other"
        self.save()
        with self.assertRaisesRegex(ValueError, "reference"):
            inspect_run(self.root)

    def test_stale_index_and_false_completion(self):
        self.running["observed_status"] = "PASS"
        self.save()
        with self.assertRaises(ValueError):
            inspect_run(self.root)
        del self.running["observed_status"]
        self.index["report_written"] = True
        self.save()
        with self.assertRaises(ValueError):
            inspect_run(self.root)
        self.report["finished_at"] = "2026-12-15T00:00:00Z"
        self.save()
        with self.assertRaises(ValueError):
            inspect_run(self.root)
        self.index["tasks"][1] = {"case_id": "next", "group_id": "g", "state": "not_dispatched"}
        self.save()
        self.assertTrue(inspect_run(self.root)["report_written"])
        self.report["Cases"].reverse()
        self.save()
        with self.assertRaisesRegex(ValueError, "task list"):
            inspect_run(self.root)

