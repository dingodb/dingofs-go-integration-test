"""Offline checks for the Jenkins gate. Never call a runner or an SSH client."""
import json
import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

with patch.dict(os.environ, SRC="."):
    import env79 as job


class StepLogTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.journal_path = self.root / 'case' / 'owner' / 'fault.json'
        self.journal_path.parent.mkdir(parents=True)
        plan = dict(ID="case", ContractDigest="sha", Environment="env", Steps=[
            dict(id='s01', operation='chaos_inject', description='注入异常 10.1.2.3'),
            dict(id='s02', operation='dfs_small_file_storm', description='执行读写', checks=['s02-storm']),
        ])
        self.progress = job.FaultProgress('case', plan, self.root)
        self.data = dict(Plan=plan, OwnerRunID='owner', Events=[], Actions=[], Recovery=[])

    @staticmethod
    def at(s):
        return f'2026-12-28T07:55:{s:02d}.187759186Z'

    def save(self):
        tmp = self.journal_path.with_suffix('.tmp')
        tmp.write_text(json.dumps(self.data))
        tmp.replace(self.journal_path)

    def test_live_and_fast_steps(self):
        import threading
        started = threading.Event()
        def observe(line, **kwargs):
            if '注入异常' in line and 'file' not in kwargs:
                self.assertTrue(kwargs['flush'])
                started.set()
        self.data['Events'].append(dict(StepID='s01', Action='intent', At=self.at(1)))
        self.save()
        with patch('fault_progress.print', side_effect=observe):
            with self.progress.follow(self.root / 'case'):
                self.assertTrue(started.wait(4), 'no live event before runner exit')
                self.data['Events'].append(dict(StepID='s01', Action='result', At=self.at(3)))
                self.save()
            messages = len(self.progress.seen)
            self.progress.poll(self.root / 'case')
            self.assertEqual(len(self.progress.seen), messages)
            self.assertEqual(messages, 2)

    def test_merge_dedupe_failure_and_cleanup(self):
        self.data['Events'] = [dict(StepID='s01', Action='intent', At=self.at(1)),
                               dict(StepID='s01', Action='result', At=self.at(4)),
                               dict(StepID='s02', Action='intent', At=self.at(5)),
                               dict(StepID='s02', Action='result', At=self.at(6),
                                    Error='SECRET', Observations=dict(payload="SECRET"))]
        action = dict(Scene='test_loss', Status='injecting', StartedAt=self.at(2))
        self.data['Actions'] = [action]
        self.progress.update(dict(self.data, Events=self.data['Events'][:1]))
        action.update(Status='recovered', ActiveAt=self.at(3), RecoveryStartedAt=self.at(7),
                      FinishedAt=self.at(8))
        self.data['Recovery'] = [dict(At=self.at(9), Role='fs1', Operation='cleanup',
                                      Error='SECRET', Evidence=dict(log='SECRET'))]
        self.progress.update(self.data)
        self.progress.update(self.data)
        text = self.progress.path.read_text()
        self.assertNotIn('SECRET', text)
        self.assertNotIn('10.1.2.3', text)
        self.assertIn('15:55:01.187+08:00', text)
        self.assertIn('通过 3.000s', text)
        self.assertIn('失败 1.000s', text)
        self.assertIn('检查项 s02-storm', text)
        self.assertIn('回收 fs1 回收客户端 失败', text)
        self.assertEqual(len(text.splitlines()), 9)
        self.assertEqual([int(line[17:19]) for line in text.splitlines()], list(range(1,10)))

    def test_stage_recovery_progress(self):
        error = 'fs1 verify_local_disk_cache_status: StageBacklog: stage blocks not drained: [7, 0]'
        self.data['Events'] = [dict(StepID='s02', Action='result', At=self.at(1), Error=error)]
        self.data['Recovery'] = [dict(At=self.at(2), Role='fs1', Operation='archive_stage',
                                      Evidence=dict(sha256='SECRET'))]
        self.progress.update(self.data)
        text = self.progress.path.read_text()
        self.assertIn('暂存块未清零  data0=7  data1=0', text)
        self.assertIn('归档并校验暂存数据 完成', text)
        self.assertNotIn('SECRET', text)

    def test_only_observed_events_and_correct_owner(self):
        self.data['Events'] = [dict(StepID='s02', Action='intent', At=self.at(1))]
        self.data['Actions'] = [dict(Scene='rolling', Status='running', StartedAt=self.at(2))]
        self.data['OwnerRunID'] = 'different'
        self.save()
        self.progress.poll(self.root / 'case')
        self.assertFalse(self.progress.path.exists())
        self.data['OwnerRunID'] = 'owner'
        self.save()
        self.progress.poll(self.root / 'case')
        self.progress.last -= 61
        self.progress.poll(self.root / 'case')
        text = self.progress.path.read_text()
        self.assertIn('仍在运行', text)
        self.assertIn('启动故障任务', text)
        self.assertNotIn('通过', text)
        self.assertNotIn('恢复', text)
        self.assertNotIn('完成', text)

    def test_tool_updates_without_new_journal_and_partial_write(self):
        self.data['Events'] = [dict(StepID='s01', Action='intent', At=self.at(1))]
        self.save()
        tool = self.journal_path.with_name('chaos-events.jsonl')
        event = dict(operation='instance_stop', scene='mds_restart', target='mds-1',
                     task='stop', state='start', at=self.at(2), stdout='SECRET')
        tool.write_text(json.dumps(event) + '\n')
        dest = self.root / 'case'
        self.progress.poll(dest)
        self.assertIn('[CHAOS] mds_restart stop mds-1 停止实例命令 开始',
                      self.progress.path.read_text())
        line = json.dumps(dict(event, state='failed', at=self.at(3), elapsed_ms=1200))
        with tool.open('a') as stream:
            stream.write(line[:32])
        self.progress.poll(dest)
        self.assertNotIn('失败', self.progress.path.read_text())
        with tool.open('a') as stream:
            stream.write(line[32:] + '\n')
        self.progress.poll(dest)
        self.assertIn('失败 1.200s', self.progress.path.read_text())
        self.data['Events'].append(dict(StepID='s01', Action='result', At=self.at(5), Error='SECRET'))
        self.save()
        with tool.open('a') as stream:
            stream.write('invalid SECRET\n')
            stream.write(json.dumps(dict(event, target='SECRET\ninvalid')) + '\n')
            stream.write(json.dumps(dict(event, operation='instance_start', at=self.at(4))) + '\n')
        self.progress.poll(dest)
        self.progress.poll(dest)
        text = self.progress.path.read_text()
        self.assertNotIn('SECRET', text)
        self.assertEqual(text.count('[CHAOS]'), 3)
        self.assertEqual([int(line[17:19]) for line in text.splitlines()], [1,2,3,4,5])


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
