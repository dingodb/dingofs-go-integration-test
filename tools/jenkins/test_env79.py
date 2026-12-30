"""Offline checks for the Jenkins gate. Never call a runner or an SSH client."""
import hashlib
import io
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
        job.ENV_ID = 'env_79_dingofs'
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
            if getattr(self, "archive", False):
                path = dest / "stage.bin"
                with path.open("xb") as stream:
                    stream.truncate(64 << 20)
                    if self.archive == "corrupt":
                        stream.write(b"wrong")
                path.chmod(0o600)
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
            self.assertEqual(job.select_cases(keys, dict.fromkeys(keys), "all", target), ["a", "b", job.FULL_STOP])

    def test_environment_selection(self):
        ids = ['store', 'tikv', 'shared']
        matrix = [dict(ID=k, RunLevel='nightly', Environment=job.ENV_ID,
                       PlanOnly=False, Applicable=k != 'tikv') for k in ids]
        raw = [matrix[0], matrix[2]]
        catalog = job.checked_catalog(raw, matrix[::-1], ids)
        self.assertEqual(job.select_cases(ids, catalog, 'nightly', ''), ['store', 'shared'])
        self.assertEqual(job.select_cases(ids, catalog, 'all', 'tikv,shared'), ['shared'])
        with self.assertRaisesRegex(SystemExit, 'no applicable'):
            job.select_cases(ids, catalog, 'all', 'tikv')
        for bad in (raw[1:], matrix, [dict(raw[0], Blocked='unexpected'), raw[1]],
                    [dict(raw[0], Environment='other'), raw[1]]):
            with self.assertRaises(SystemExit):
                job.checked_catalog(bad, matrix, ids)

    def test_plan_only_environment(self):
        with patch.object(job, 'INVENTORIES', job.E), patch.object(job, 'CFG'), \
                patch.object(job, 'ENV_ID'), patch.object(job, 'PLAN_ONLY'):
            (job.E/'example.yaml').write_text('id: another_cluster\nplan_only: true\n')
            job.configure('example', 'PLAN')
            self.assertEqual(job.ENV_ID, 'another_cluster')
            for action in ('RUN', 'PRECHECK'):
                with self.assertRaisesRegex(SystemExit, 'plan-only'):
                    job.configure('example', action)
            with self.assertRaisesRegex(SystemExit, 'unknown'):
                job.configure('../example', 'PLAN')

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

    def test_finalize_preserves_plan(self):
        (job.E / "action.txt").write_text("PLAN")
        job.results["case"].update(result="PLANNED")
        job.save()
        job.finish_interrupted()
        self.assertEqual(self.saved()["result"], "PLANNED")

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

    def stage_failure(self):
        key = "TC-FAULT-CLIENT-CACHE-003"
        job.catalog[key] = job.catalog.pop("case")
        job.results[key] = dict(job.results.pop("case"), case=key)
        self.journal["Plan"].update(ID=key)
        self.archive = True
        digest = hashlib.sha256()
        for _ in range(64):
            digest.update(bytes(1 << 20))
        sha = digest.hexdigest()
        failure = "fs1 verify_local_disk_cache_status: StageBacklog: stage blocks not drained: [7, 0]"
        events = [dict(StepID=f"s0{i}", Action="result") for i in range(1,5)]
        events[2].update(Observations=dict(writer_sha256=sha))
        events[3].update(Check="s04-verify-local-disk-cache-status", Error=failure)
        records = [dict(Role="fs1", Operation=op, Evidence=dict(ok=True))
                   for op in ("freeze","drain","archive_stage","cleanup")]
        records[0]["Evidence"].update(mount_id="42", workers=[])
        records[1]["Evidence"].update(mounted=True)
        records[2]["Evidence"].update(owner="id", bytes=64 << 20, sha256=sha, mount_id="42",
                                      counts=[7,0], staged=[list(range(10)),[]])
        self.journal.update(FinishedAt="now", Checks=[dict(Key=events[3]["Check"], Passed=False)],
                            Error="s04 verify_local_disk_cache_status: " + failure,
                            HoldReason=job.STAGE_HOLD, StageArchiveSHA256=sha, Events=events,
                            Actions=[dict(Alias="path", ExecutionID="x", Status="recovered",
                                          Scene="client_test_path_hide")], Recovery=records)
        return key

    def test_archived_failure_continues_after_baseline(self):
        key = self.stage_failure()
        real = job.execute
        def execute(k):
            if k == key:
                return real(k)
            self.assertEqual(self.probes, 1)
            self.assertEqual(self.saved()["health"], "HEALTHY")
            return True
        with patch.dict(os.environ, STOP_ON_FAILURE="false"), patch.object(job,"execute",side_effect=execute) as run:
            with self.assertRaisesRegex(SystemExit, "Fault test failures"):
                job.dispatch([key,"next"],job.E,job.now()+job.dt.timedelta(hours=1))
            self.assertEqual(run.call_count, 2)
        row = self.saved()
        self.assertEqual((row["result"],row["recovery"],row["timeout"]), ("FAIL","STAGE_ARCHIVED",True))
        journal = Path(row["journal"])
        j = self.journal
        for fields in (dict(WorkflowReleased=False),dict(Actions=[]),dict(Recovery=j["Recovery"][:-1]),
                       dict(Error=j["Error"]+"\nother error"),dict(Plan=dict(j["Plan"],ID="other")),
                       dict(StageArchiveSHA256="a"*64),dict(HoldReason="other")):
            self.assertFalse(job.verified_stage_recovery(dict(j,**fields),journal))
        evidence = j["Recovery"][2]["Evidence"]
        for change in (dict(mount_id="43"),dict(owner="other"),dict(staged=[[1],[]]),dict(counts=[-1,0])):
            with patch.dict(evidence,change):
                self.assertFalse(job.verified_stage_recovery(j,journal))
        (journal.parent/"stage.bin").unlink()
        self.assertFalse(job.verified_stage_recovery(j,journal))

    def test_corrupted_stage_archive_stops_before_baseline(self):
        key = self.stage_failure()
        self.archive = "corrupt"
        with self.assertRaisesRegex(SystemExit, "review required"):
            job.execute(key)
        self.assertEqual(self.probes, 0)
        self.assertEqual(self.saved()["recovery"], "UNCONFIRMED")

    def test_archive_cannot_bypass_failed_baseline(self):
        key = self.stage_failure()
        self.health = False
        with self.assertRaisesRegex(SystemExit, "Recovery baseline failed"):
            job.execute(key)
        self.assertEqual(self.saved()["health"], "FAILED")

    def rolling_failure(self):
        key = "TC-FAULT-EXTERNAL-CHAOS-042"
        job.catalog[key] = job.catalog.pop("case")
        job.results[key] = dict(job.results.pop("case"), case=key, known_issue="")
        check = "s04-chaos-run-during-dfs"
        self.journal["Plan"].update(ID=key, Steps=[dict(checks=[check])])
        self.journal.update(FinishedAt="now", Checks=[dict(Key=check, Passed=False)],
            Error=("s04 chaos_run_during_dfs: fs1 dfs_small_file_storm: RollingIOError: "
                   "archive round=8 dir=restored stage=open_exclusive errno=17 time_ns=123 name=small-1"),
            Actions=[dict(Scene="metadata_rolling_store_restart", Status="completed")],
            Recovery=[dict(Operation="freeze", Evidence=dict(diagnostics={"log": ["Reached timeout=10000ms"]}))])
        return key

    def test_known_failure_keeps_gate_and_health_check(self):
        key = self.rolling_failure()
        with patch.dict(os.environ, STOP_ON_FAILURE="false"), self.assertRaisesRegex(SystemExit, "Fault test failures"):
            job.dispatch([key], job.E, job.now()+job.dt.timedelta(hours=1))
        row = self.saved()
        self.assertEqual((row["result"],row["known_issue"],row["health"]), ("KNOWN_BUG","YFXM31-45250","HEALTHY"))
        self.assertEqual(self.probes, 1)
        self.assertEqual(row["exit_code"], 1)
        self.assertIn("YFXM31-45250", (job.E/"report.md").read_text())

    def test_known_signature_needs_clean_recovery(self):
        key = self.rolling_failure()
        self.health = False
        with self.assertRaisesRegex(SystemExit, "Recovery baseline failed"):
            job.execute(key)
        self.assertEqual(self.saved()["result"], "FAIL")
        self.assertFalse(self.saved()["known_issue"])

    def test_truncate_zero_tail_requires_exact_payload_and_recovery(self):
        for case, step, length, size in [('002', 's16', 262144, 393216),
                                         ('005', 's14', 131072, 393216),
                                         ('036', 's13', 262144, 1048576)]:
            with self.subTest(case=case):
                check = step + '-dfs-cross-client-cache-invalidation'
                plan = dict(ID='TC-FAULT-EXTERNAL-CHAOS-' + case,
                            Environment='env_79_dingofs', Workflow=True)
                prefix = hashlib.shake_256(b'ownerchanged').digest(length)
                sample = dict(version='unknown', size=size,
                              sha256=hashlib.sha256(prefix.ljust(size, b'\0')).hexdigest())
                obs = dict(rewrite=dict(last_version='expected'), truncate=dict(unexpected=sample))
                event = dict(Check=check, Phase='workload', Action='result', StepID=step, Observations=dict(fs2=obs))
                digest = hashlib.sha256(prefix).hexdigest()
                recovery = [dict(Operation='verify_recovered_read', Role=role,
                                 Evidence=dict(ok=True, bytes=length, sha256=digest, expected=digest, inode=17))
                            for role in ('fs1', 'fs2')]
                error = (f'{step} dfs_cross_client_cache_invalidation: fs2 dfs_cross_client_cache_invalidation: '
                         f'RuntimeError: truncate: truncate mismatch: got {size}, expected {length} bytes, '
                         'version=unknown, elapsed_ms=9')
                event['Error'] = error.partition(': ')[2]
                j = dict(Plan=plan, OwnerRunID='owner', Status='failed', FinishedAt='now',
                         WorkflowReleased=True, ReadRecoveryVerified=True, Error=error, Events=[event],
                         Checks=[dict(Key=check, Passed=False)], Recovery=recovery,
                         Actions=[dict(Status='recovered')])
                self.assertEqual(job.known_issue(j)[0], 'YFXM31-45443')
                for change in [dict(OwnerRunID='other'), dict(Events=[]), dict(Recovery=recovery[:1]),
                               dict(Recovery=None), dict(Recovery=[dict(r, Evidence={'inode': '1'}) for r in recovery]),
                               dict(ReadRecoveryVerified=False), dict(WorkflowReleased=False),
                               dict(Error=error.replace('fs2', 'fs1')), dict(Events=[event, event]),
                               dict(Actions=[dict(Status='active')]), dict(Actions=[{}]),
                               dict(Plan=dict(plan, ID='TC-FAULT-EXTERNAL-CHAOS-010'))]:
                    self.assertIsNone(job.known_issue(dict(j, **change)))
                with patch.dict(recovery[1]['Evidence'], sha256=sample['sha256']):
                    self.assertIsNone(job.known_issue(j))
                sample['sha256'] = hashlib.sha256(prefix.ljust(size, b'x')).hexdigest()
                self.assertIsNone(job.known_issue(j))

    def test_known_issue_requires_matching_observation(self):
        self.rolling_failure()
        j = self.journal
        self.assertIsNotNone(job.known_issue(j))
        for change in (dict(WorkflowReleased=False), dict(Recovery=[]), dict(Status="passed"),
                       dict(Plan=dict(j["Plan"], Environment="tikv")),
                       dict(Error=j["Error"].replace("errno=17", "errno=5")),
                       dict(Error=j["Error"]+"\ncleanup failed"), dict(Actions=[]),
                       dict(Checks=j["Checks"]+[dict(Key="released", Passed=False)])):
            self.assertIsNone(job.known_issue(dict(j, **change)), change)
        j["Plan"].update(ID="TC-FAULT-EXTERNAL-CHAOS-041")
        j["Actions"][0]["Scene"]="metadata_rolling_coordinator_restart"
        j["Checks"][0]["Key"]="s03-chaos-run-during-dfs"
        j["Error"]="s03"+j["Error"][3:]
        self.assertIsNone(job.known_issue(j))
        j["Plan"]["ID"]="TC-FAULT-EXTERNAL-CHAOS-011"
        j["Error"]="s03 chaos_run_during_dfs: fs1 dfs_rename_atomicity: RollingIOError: publish iteration=7 stage=rename errno=2 time_ns=123"
        self.assertEqual(job.known_issue(j)[0], "YFXM31-45250")
        self.assertIsNone(job.known_issue(dict(j, Error=j["Error"].replace("stage=rename", "stage=fsync"))))
        j["Plan"]["ID"]="TC-FAULT-EXTERNAL-CHAOS-010"
        j["Actions"][0]["Scene"]="metadata_rolling_mds_restart"
        j["Error"]="s03 chaos_run_during_dfs: fs2 dfs_rename_atomicity: OSError: [Errno 5] Input/output error"
        self.assertIsNone(job.known_issue(j))
        j["Recovery"][0]["Evidence"]["diagnostics"]["log"].append("lookup Internal (errno:10029)")
        self.assertIsNone(job.known_issue(j))

    def test_coordinator_create_replay_requires_writer_evidence(self):
        self.rolling_failure()
        j = self.journal
        j["Actions"][0]["Scene"] = "metadata_rolling_coordinator_restart"
        j["Checks"][0]["Key"] = "s03-chaos-run-during-dfs"
        timeout = "Reached timeout=10000ms"
        conflict = "create Exist (errno:10004)"
        def freeze(role, *entries):
            return dict(Operation="freeze", Role=role, Evidence=dict(diagnostics={"log": list(entries)}))

        for number, operation in (
            ("011", "dfs_rename_atomicity: RollingIOError: publish iteration=2 stage=open "
                    "errno=17 time_ns=123 name=current.bin.pending"),
            ("041", "dfs_small_file_storm: RollingIOError: archive round=1 dir=restored "
                    "stage=open_exclusive errno=17 time_ns=123 name=small-29"),
        ):
            j["Plan"]["ID"] = "TC-FAULT-EXTERNAL-CHAOS-" + number
            j["Recovery"] = [freeze("fs1", timeout, conflict)]
            j["Error"] = ("s03 chaos_run_during_dfs: fs1 " + operation +
                          " file[inode=32,size=0,nlink=1] parent[inode=5,size=4096,nlink=2]")
            if number == "011":
                j["Error"] += " target[inode=6,size=65536,nlink=1]"
                self.assertIsNone(job.known_issue(dict(j, Error=j["Error"].replace("65536", "0"))))
            self.assertIsNone(job.known_issue(dict(j, Error=j["Error"] + " unexpected")))
            self.assertEqual(job.known_issue(j)[0], "YFXM31-45250")
            for missing in ([freeze("fs1", timeout)], [freeze("fs2", timeout, conflict)],
                            [freeze("fs1", conflict), freeze("fs2", timeout)]):
                self.assertIsNone(job.known_issue(dict(j, Recovery=missing)))
            for old, new in (("size=0", "size=1"), ("nlink=1", "nlink=2"), ("stage=open", "stage=close"),
                             ("errno=17", "errno=5"), ("name=", "name=other"), ("fs1 ", "fs2 ")):
                self.assertIsNone(job.known_issue(dict(j, Error=j["Error"].replace(old, new))))
            self.assertIsNone(job.known_issue(dict(j, Actions=[dict(Scene="metadata_rolling_store_restart",
                                                                   Status="completed")])))

    def test_unverified_race_without_workload_evidence_stays_failed(self):
        key = "TC-FAULT-MDS-002"
        job.catalog[key] = job.catalog.pop("case")
        job.results[key] = dict(job.results.pop("case"), case=key, known_issue="")
        check = "s08-dfs-rename-unlink-race-consistency"
        self.journal["Plan"].update(ID=key, Steps=[dict(checks=[check])])
        self.journal.update(FinishedAt="now", Checks=[dict(Key=check, Passed=False)],
            Error="s08 dfs_rename_unlink_race_consistency: rename-unlink round=65 winners=['fs1', 'fs2'] src=False dest=True",
            Actions=[dict(Scene="targeted_mds_restart", Status="completed")])
        self.assertFalse(job.execute(key))
        row = self.saved()
        self.assertEqual((row["result"], row["known_issue"], row["health"]), ("FAIL", "", "HEALTHY"))

    def test_mds_race_needs_both_winners_and_matching_namespace(self):
        key = 'TC-FAULT-MDS-002'
        op = 'dfs_rename_unlink_race_consistency'
        check = 's08-' + op.replace('_', '-')
        job.catalog[key] = job.catalog.pop('case')
        job.results[key] = dict(job.results.pop('case'), case=key, known_issue='')
        j = self.journal
        j['Plan'].update(ID=key, Steps=[dict(checks=[check])])
        event = dict(Phase='workload', Action='result', StepID='s08', Check=check)
        j.update(FinishedAt='now', Events=[event], Actions=[dict(Scene='targeted_mds_restart', Status='completed')],
                 Checks=[dict(Key='s05-wait-mds-available', Passed=True), dict(Key=check, Passed=False)])
        def race(outcome, role='fs2'):
            event['Error'] = f'{role} {op}: RuntimeError: rename-unlink round=12 {outcome}'
            j['Error'] = f's08 {op}: ' + event['Error']
        for outcome in ("winners=['fs1'] src=False dest=True", "winners=['fs1', 'fs2'] src=True dest=True",
                        "winners=['fs1', 'fs2'] src=False dest=False"):
            race(outcome)
            self.assertIsNone(job.known_issue(j))
        for role in ('fs1', 'fs2'):
            race("winners=['fs1', 'fs2'] src=False dest=True", role)
            self.assertEqual(job.known_issue(j)[0], 'YFXM31-45444')
        self.assertFalse(job.execute(key))
        self.assertEqual(self.saved()['known_issue'], 'YFXM31-45444')

    def test_mds_lookup_requires_correct_step_actor_and_terminal_access_error(self):
        run = 'B' * 26
        rename = 'fault_mds_restart_during_rename_overwrite_atomicity'
        target = f'/tmp/dingofs-{run}/mount/go-auto-fault-{run}/dfs_scenarios/{rename}/rename/target.bin'
        cases = [
            ('CONSISTENCY-012', 's03', 'fault_mds_restart_during_unlink_response_idempotency',
             'fs1', 'RuntimeError: iteration 118 during unlink: errno=5'),
            ('CONSISTENCY-013', 's03', 'fault_mds_restart_during_create_rename_response_idempotency',
             'fs1', 'RuntimeError: iteration 23 during verify create: errno=5'),
            ('EXTERNAL-CHAOS-010', 's03', 'chaos_run_during_dfs',
             'fs1', 'RuntimeError: publish iteration=1613, errno=5, path=current.bin.pending'),
            ('MDS-003', 's04', rename, 'fs2', f"OSError: [Errno 5] Input/output error: '{target}'"),
            ('MDS-004', 's03', 'fault_mds_restart_during_large_dir_readdir_stat',
             'fs2', 'RuntimeError: large directory stat entry=360 errno=5'),
        ]
        for key, step, op, role, detail in cases:
            with self.subTest(key=key):
                scene = 'metadata_rolling_mds_restart' if key.endswith('010') else 'targeted_mds_restart'
                worker = 'dfs_rename_atomicity' if key.endswith('010') else op
                check = step + '-' + op.replace('_', '-')
                terminal = 'lookup Internal (errno:10029)'
                logs = {'access_1.log': ['lookup NotExist', terminal]}
                freeze = dict(Role=role, Operation='freeze', Evidence=dict(diagnostics=logs))
                event = dict(Phase='workload', Action='result', StepID=step, Check=check)
                j = dict(self.journal, OwnerRunID=run, FinishedAt='now', Events=[event],
                         Plan=dict(self.journal['Plan'], ID='TC-FAULT-' + key), Recovery=[freeze],
                         Checks=[dict(Key=check, Passed=False)], Actions=[dict(Scene=scene, Status='completed')])
                def classify(message):
                    event['Error'] = f'{role} {worker}: {message}'
                    j['Error'] = f'{step} {op}: ' + event['Error']
                    return job.known_issue(j)
                self.assertIsNone(classify(detail.replace('5', '6')))
                if key == 'MDS-003':
                    self.assertEqual(classify(detail[:-2])[0], 'YFXM31-45445')
                    self.assertIsNone(classify(detail.replace(run, 'C' * 26)))
                self.assertEqual(classify(detail)[0], 'YFXM31-45445')
                other = 'fs1' if role == 'fs2' else 'fs2'
                for bad in (dict(Recovery=[dict(freeze, Role=other)]), dict(Actions=[]),
                            dict(Events=[event, event]), dict(Checks=[dict(Key='other', Passed=False)]),
                            dict(WorkflowReleased=False), dict(HoldReason='unresolved'),
                            dict(Recovery=[dict(freeze, Error='cleanup failed')])):
                    self.assertIsNone(job.known_issue(dict(j, **bad)))
                for entries in ([], ['flush Internal (errno:10029)'], [terminal, 'lookup NotExist'],
                                ['write Internal (errno:10029)', terminal]):
                    logs['access_1.log'] = entries
                    self.assertIsNone(job.known_issue(j))

    def test_writeslice_needs_matched_writer_sample_and_recovery(self):
        run = 'A' * 26
        directory = job.E/run
        directory.mkdir()
        sample = directory/'sample-client1.json'
        message = 'race 12: input/output error'
        helper = dict(operation_executed=True, operation_started_unix_nano=10000000,
                      operation_completed_unix_nano=20000000)
        failed = dict(Op='write', path='y', final=True, Result=dict(Bytes=4096, Errno=5),
                      Unknown=False, timing=dict(helper=helper))
        event = dict(Phase='workload', Action='result', Check='cross-client', StepID='workload-fault', Error=message)
        j = dict(Plan=dict(ID='TC-FAULT-INTEGRITY-013', Scene='metadata_rolling_mds_restart',
                           Environment=job.ENV_ID), OwnerRunID=run, Status='failed', FinishedAt='now',
                 Group=dict(State='Closed'), Error='fault workload: ' + message,
                 Checks=[dict(Key='cross-client', Passed=False)],
                 Events=[event] + [dict(Phase=p, Action='result', Error='') for p in ('recover', 'cleanup')],
                 Writer=[failed, dict(Op='close', Result=dict(Errno=0))])
        self.assertIsNone(job.known_issue(j, directory))
        proof = dict(run=run, slot=1, write_ms=12, rpc_ms=16, flush_ms=18)
        for bad in (dict(run='other'), dict(slot=0), dict(rpc_ms=19), dict(flush_ms=21)):
            sample.write_text(json.dumps(dict(state='OK', stopped_writeslice=dict(proof, **bad))))
            self.assertIsNone(job.known_issue(j, directory))
        sample.write_text(json.dumps(dict(state='OK', stopped_writeslice=proof)))
        self.assertEqual(job.known_issue(j, directory)[0], 'YFXM31-45445')
        for change in (dict(Unknown=True), dict(path='t'), dict(final=False), dict(Result=dict(Bytes=0, Errno=5))):
            with patch.dict(failed, change):
                self.assertIsNone(job.known_issue(j, directory))
        self.assertIsNone(job.known_issue(dict(j, Events=j['Events'][:-1]), directory))
        self.assertIsNone(job.known_issue(dict(j, Group=dict(State='Dirty')), directory))
        sample.write_text('{broken')
        self.assertIsNone(job.known_issue(j, directory))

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
        self.assertIn('[case](steps/case.log)', (job.E/'report.md').read_text())
        self.assertIn('用例结束 PASS', (job.E/'steps/case.log').read_text())



class PresentationTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.plan = dict(Environment="env", ContractDigest="sha", RunLevel="regression", Steps=[
            dict(id="s01", operation="dfs_read", checks=["size"])])
        self.log = job.FaultProgress("case", self.plan, self.root)
        self.row = dict(case="case", name="测试用例", result="FAIL", start="now", run_id="run-123",
                        recovery="RELEASED", health="HEALTHY", checks=1, passed_checks=0)

    def test_case_boundaries_and_safe_failure(self):
        with patch("sys.stdout", new_callable=io.StringIO) as console:
            self.log.begin(self.row, self.plan, "002/003")
            self.log.update(dict(Events=[
                dict(StepID="s01", Action="result", At=StepLogTest.at(2), Error="EIO SECRET 10.0.0.1")]))
            self.log.finish(dict(self.row, note="SECRET"))
        text = self.log.path.read_text()
        self.assertEqual(console.getvalue(), text)
        self.assertIn("CASE START | 002/003", text)
        self.assertIn("测试用例 | 环境 env | 级别 regression | 计划步骤 1", text)
        self.assertIn("失败摘要 01/01 s01", text)
        self.assertIn("EIO", text)
        self.assertIn("Run ID run-123", text)
        self.assertIn("!!!!!!!!!! CASE END | FAIL | 002/003", text)
        self.assertNotIn("SECRET", text)
        self.assertNotIn("10.0.0.1", text)

    def test_multiple_actions_and_workload(self):
        at = StepLogTest.at
        self.log.begin(self.row, self.plan, "001/001")
        data = dict(Actions=[
            dict(Scene="first", Status="recovered", StartedAt=at(1), ActiveAt=at(2),
                 RecoveryStartedAt=at(4), FinishedAt=at(5)),
            dict(Scene="second", Status="completed", StartedAt=at(6), FinishedAt=at(7))],
            Events=[dict(StepID="s01", Action="intent", At=at(3))])
        self.log.update(data)
        self.log.update(data)
        text = self.log.path.read_text()
        self.assertEqual(text.count("故障注入 · 动作 1"), 1)
        self.assertIn("故障期间业务验证", text)
        self.assertIn("故障恢复 · 动作 1", text)
        self.assertIn("故障任务 · 动作 2", text)
        self.assertNotIn("故障恢复 · 动作 2", text)

    def test_summary_denominator_and_issue(self):
        rows = [dict(case=str(i), result="BLOCKED") for i in range(6)]
        rows += [dict(case=str(i+6), result="PASS" if i < 7 else "PLANNED") for i in range(102)]
        rows.append(dict(self.row, result="KNOWN_BUG", known_issue="YFXM31-45250"))
        with patch("sys.stdout", new_callable=io.StringIO) as console:
            job.campaign_progress(rows, final=True)
        text = console.getvalue()
        self.assertIn("8/103 (7.77%) | 总计 109 | 受限 6 | 待执行 95", text)
        self.assertIn("PASS 7 | FAIL 0 | KNOWN_BUG 1", text)
        self.assertIn("[KNOWN_BUG] case  YFXM31-45250", text)
        self.assertEqual(job.position("6", {r["case"]: r for r in rows}), "001/103")

    def test_runtime_block_and_empty_selection(self):
        blocked = dict(self.row, result="BLOCKED")
        with patch("sys.stdout", new_callable=io.StringIO) as console:
            job.campaign_progress([blocked, dict(case="b", result="SKIPPED")], final=True)
            job.campaign_progress([dict(blocked, start="")])
        self.assertIn("1/2 (50.00%)", console.getvalue())
        self.assertIn("执行受阻 1", console.getvalue())
        self.assertIn("[CAMPAIGN STOPPED] 未启动 1", console.getvalue())
        self.assertIn("0/0 (无可执行项)", console.getvalue())

    def test_finalize_only_missing_footer(self):
        for result in ("PASS", "VERIFYING"):
            with self.subTest(result=result), patch.object(job, "E", self.root):
                self.log.path.unlink(missing_ok=True)
                self.log.begin(self.row, self.plan, "001/002")
                data = [dict(self.row, result=result, note=""), dict(case="b", result="PLANNED")]
                (self.root / "results.json").write_text(json.dumps(data))
                with patch.object(job, "run", side_effect=AssertionError):
                    job.finish_interrupted()
                    job.finish_interrupted()
                text = self.log.path.read_text()
                self.assertEqual(text.count("CASE END"), 1)
                self.assertIn("FINALIZE 补记", text)
                self.assertIn("CASE END | " + ("PASS" if result == "PASS" else "FAIL"), text)
                self.assertFalse((self.root / "steps/b.log").exists())

    def test_dispatch_only_announces_actual_continuation(self):
        rows = {"a": dict(self.row, case="a"), "b": dict(self.row, case="b", result="PASS")}
        for reason in ("policy", "dirty", "pause", "continue"):
            def execute(key):
                if reason == "pause":
                    (self.root / "STOP").touch()
                return key == "b"
            (self.root / "STOP").unlink(missing_ok=True)
            checks = [None, SystemExit("dirty") if reason == "dirty" else None]
            with patch.object(job, "results", rows, create=True), patch.object(job, "E", self.root), \
                    patch.dict(os.environ, STOP_ON_FAILURE=str(reason == "policy").lower()), \
                    patch.object(job, "execute", side_effect=execute), patch.object(job, "clean", side_effect=checks), \
                    patch("sys.stdout", new_callable=io.StringIO) as console, self.assertRaises(SystemExit):
                job.dispatch(list(rows), self.root, job.now()+job.dt.timedelta(hours=1))
            self.assertEqual("[调度] CONTINUE" in console.getvalue(), reason == "continue")
            self.assertEqual("[调度] STOP" in console.getvalue(), reason != "continue")


if __name__ == "__main__":
    unittest.main()
