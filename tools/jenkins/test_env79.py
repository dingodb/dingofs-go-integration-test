"""Offline checks for the Jenkins gate. Never call a runner or an SSH client."""
import json
import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

with patch.dict(os.environ, SRC="."):
    import env79 as job


class CampaignTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        job.E = Path(tmp.name)
        job.OUT = job.E / "fault"
        job.results = {"case": {"case": "case"}}
        job.catalog = {"case": {"HighRisk": False, "ContractDigest": "sha"}}
        self.dirty = False
        self.health = True
        self.probes = 0
        self.members = [dict(id=str(i), endpoint=str(i), weight=100, state=1) for i in range(3)]
        self.journal = dict(Plan=dict(ID="case", Workflow={"Source": "test"}, Steps=[dict(checks=["read"])],
                                     Environment="env_79_dingofs", ContractDigest="sha"),
                            OwnerRunID="id", Status="failed", WorkflowReleased=True,
                            Error="context deadline exceeded", Inspection=dict(Cache=dict(members=self.members)))
        mock = patch.object(job, "run", self.run_fake)
        mock.start()
        self.addCleanup(mock.stop)

    def run_fake(self, action, *args, log=None):
        if action == "status":
            return dict(Environment="env_79_dingofs", Pending=self.dirty, Unresolved=[], Records=1)
        dest = Path(args[args.index("--output") + 1]) / "id"
        dest.mkdir(parents=True)
        if action == "run":
            data = self.journal
        else:
            self.assertEqual(action, "baseline")
            self.probes += 1
            data = dict(Status="passed" if self.health else "failed", Plan=dict(ID="env79-baseline"),
                        Inspection=dict(Cache=dict(members=self.members)))
        (dest / "fault.json").write_text(json.dumps(data))
        return int(data["Status"] != "passed")

    def saved(self):
        return json.loads((job.E / "results.json").read_text())[0]

    def test_case_list(self):
        cases = {"A": {"RunLevel": "smoke"}, "B": {"RunLevel": "nightly"}}
        def choose(target, level="all"):
            return job.select_cases(["A", "B"], cases, level, target)
        self.assertEqual(choose(""), ["A", "B"])
        self.assertEqual(choose("A", "smoke"), ["A"])
        self.assertEqual(choose("B, A"), ["B", "A"])
        for value in ("A,", ",", "A, A", "A,C"):
            with self.assertRaises(SystemExit):
                choose(value)
        with self.assertRaises(SystemExit):
            choose("A,B", "smoke")

    def test_dirty_stop_preserves_failure(self):
        self.dirty = True
        self.journal["WorkflowReleased"] = False
        with self.assertRaises(SystemExit):
            job.execute("case")
        self.assertEqual(self.saved()["result"], "FAIL")
        self.assertEqual(self.saved()["health"], "DIRTY")
        self.assertTrue(self.saved()["timeout"])
        self.assertEqual(self.probes, 0)

    def test_recovered_timeout_stays_failed(self):
        self.assertFalse(job.execute("case"))
        self.assertEqual(self.saved()["health"], "HEALTHY")
        self.assertEqual(self.saved()["result"], "FAIL")
        self.assertEqual(self.probes, 1)

    def test_failed_baseline_stops(self):
        self.health = False
        with self.assertRaises(SystemExit):
            job.execute("case")
        self.assertEqual(self.saved()["health"], "FAILED")

    def test_weight_drift_stops(self):
        self.members = [dict(m, weight=90) for m in self.members]
        with self.assertRaises(SystemExit):
            job.execute("case")

    def test_corruption_stops(self):
        self.journal["Error"] = "silent corruption"
        with self.assertRaises(SystemExit):
            job.execute("case")
        self.assertEqual(self.probes, 0)

    def test_abort_does_not_infer_release(self):
        job.results["case"].update(result="RUNNING", health="")
        job.save()
        job.finish_interrupted()
        self.assertEqual(self.saved()["result"], "FAIL")
        self.assertEqual(self.saved()["health"], "UNKNOWN")
        self.assertEqual(self.probes, 0)

    def test_pass_without_extra_baseline(self):
        self.journal.update(Status="passed", Checks=[dict(Key="read", Passed=True)], FinishedAt="now", Error="")
        self.assertTrue(job.execute("case"))
        self.assertEqual(self.probes, 0)


if __name__ == "__main__":
    unittest.main()
