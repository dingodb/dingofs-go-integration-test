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
        job.INITIAL = job.E / "initial"
        job.INITIAL.mkdir()
        (job.INITIAL / "run").mkdir()
        (job.INITIAL / "run/fault.json").write_text(json.dumps(dict(
            Status="passed", Plan=dict(ID="env79-baseline"), Inspection=dict(Cache=dict(members=self.members)))))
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

    def test_full_stop_last(self):
        keys = ["a", job.FULL_STOP, "b"]
        for target in ("", ",".join(keys)):
            self.assertEqual(job.select_cases(keys, {}, "all", target), ["a", "b", job.FULL_STOP])

    def test_dispatch_first_failure(self):
        for stop, count in (("true", 1), ("false", 2)):
            job.results = {"a": dict(result="FAIL"), "b": dict(result="PASS")}
            with patch.dict(os.environ, STOP_ON_FAILURE=stop), patch.object(job, "execute", side_effect=[False, True]) as run:
                with self.assertRaises(SystemExit):
                    job.dispatch(["a", "b"], job.E, job.now()+job.dt.timedelta(hours=1))
                self.assertEqual(run.call_count, count)

    def test_stopped_batch_marks_remainder(self):
        job.results["case"].update(result="PLANNED")
        job.save()
        job.finish_interrupted()
        self.assertEqual(self.saved()["result"], "SKIPPED")

    def test_probe_requires_recovery_and_restart(self):
        reads = [dict(Name=name, Size=n<<20, ExpectedSize=n<<20, SHA256="a"*64, ExpectedSHA256="a"*64)
                 for name,n in [("baseline",4),("probe",16),("probe-after-recovery",16),("probe-after-restart",16)]]
        reads[1]["SHA256"]="b"*64
        data=dict(Status="failed", FinishedAt="now", Plan=dict(ID="TC-FAULT-INTEGRITY-005"), Reads=reads,
                  ProxyHits=1, Error="fault workload: probe: got 16777216 bytes",
                  Events=[dict(Phase=p, Action="result", Error="") for p in ("recover","cleanup")])
        self.assertTrue(job.verified_read_recovery(data))
        for key,val in (("ProxyHits",0),("Reads",reads[:-1]),("HoldReason","unknown")):
            self.assertFalse(job.verified_read_recovery(dict(data, **{key: val})))
        reads[3]["SHA256"]="b"*64
        self.assertFalse(job.verified_read_recovery(data))

    def test_two_readers_must_agree(self):
        self.journal.update(HoldReason="data integrity requires review", ReadRecoveryVerified=True,
                            FinishedAt="now", Actions=[dict(Status="recovered")],
                            Recovery=[dict(Operation="verify_recovered_read", Role=r,
                                           Evidence=dict(inode="1", bytes=100, sha256="a"*64, expected="a"*64))
                                      for r in ("fs1","fs2")])
        self.assertTrue(job.verified_read_recovery(self.journal))
        self.journal["Recovery"][1]["Evidence"]["inode"]="2"
        self.assertFalse(job.verified_read_recovery(self.journal))

    def test_dirty_stop_preserves_failure(self):
        self.dirty = True
        self.journal["WorkflowReleased"] = True
        with self.assertRaises(SystemExit):
            job.execute("case")
        self.assertEqual(self.saved()["result"], "FAIL")
        self.assertEqual(self.saved()["health"], "DIRTY")
        self.assertTrue(self.saved()["timeout"])
        self.assertFalse(self.saved()["released"])
        self.assertEqual(self.saved()["recovery"],"UNCONFIRMED")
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
