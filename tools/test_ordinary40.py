import unittest
from ordinary40 import permitted, phase_for


class OrdinaryScope(unittest.TestCase):
    def setUp(self):
        self.task = dict(disposition="required", isolation={"effects": "namespace-io", "group_access": "resource"})
        self.batch = dict(route="main", config="suites/filesystem/file.yaml",
                          suite="integration", jobs=2, tasks=[self.task])

    def test_restricted_batch_never_partially_runs(self):
        self.assertTrue(permitted(self.batch))
        for field in ("requires_process_fault", "requires_filesystem_control",
                      "privileged_disk_fixture", "controller"):
            self.assertFalse(permitted(dict(self.batch, **{field: True})))
        for effect in ("process-fault", "filesystem-control", "disk-pressure"):
            bad = dict(self.task, isolation={"effects": "namespace-io," + effect})
            self.assertFalse(permitted(dict(self.batch, tasks=[self.task, bad])))
        for disposition in ("unsupported", "observation"):
            bad = dict(self.task, disposition=disposition)
            self.assertFalse(permitted(dict(self.batch, tasks=[self.task, bad])))

    def test_queues_keep_filtered_and_exclusive_work_distinct(self):
        self.assertEqual("clients", phase_for(self.batch))
        self.assertEqual("special", phase_for(dict(self.batch, profile="constrained")))
        self.assertEqual("special", phase_for(dict(self.batch, route="same-host")))
        self.assertEqual("cto", phase_for(dict(self.batch, config="suites/consistency/close-to-open.yaml")))
        self.assertEqual("special", phase_for(dict(self.batch, config="suites/consistency/cto-matrix.yaml")))
        self.task["isolation"]["group_access"] = "exclusive"
        self.assertEqual("barriers", phase_for(self.batch))


class ReaderControls(unittest.TestCase):
    def test_reject_parallel_or_privileged_control(self):
        import ordinary40_diagnostics as diag
        from unittest.mock import patch
        plan = dict(Errors=None, jobs=1, group_jobs=1, filesystem_control_requested=False,
                    Items=[dict(CaseID=k, Applicability="PENDING_PROBE", isolation={"effects":"namespace-io"})
                           for k in (sorted(diag.CASES)*4)[:18]])
        with patch.object(diag.fast, "source_key", lambda i, _: i["CaseID"]):
            self.assertEqual(diag.verify(plan).total(), 18)
            for flag in ("uses_disk_fixture", "process_fault_cases", "filesystem_control_requested", "group_jobs", "jobs"):
                with self.assertRaises(ValueError):
                    diag.verify(dict(plan, **{flag: 2}))
            plan["Items"][0]["isolation"]["effects"] = "process-fault"
            with self.assertRaises(ValueError):
                diag.verify(plan)

    def test_path_summary_no_filenames(self):
        from ordinary40_report import check_summary
        s = check_summary({"observations":[{"elapsed":10000000000, "path_mismatches":
                                           ["abc:still-present", "def:still-present"]}]})
        self.assertIn("still-present × 2", s)
        self.assertNotIn("abc", s)


class BalancedLayout(unittest.TestCase):
    def test_moves_intact_groups_only(self):
        from ordinary40 import balanced_phase
        batch = dict(config="suites/data/concurrent-io.yaml", suite="data-transitions",
                     tasks=[dict(isolation=dict(effects="namespace-io", group_access="exclusive"))], route="main")
        self.assertEqual("clients", balanced_phase(batch))
        self.assertEqual("barriers", balanced_phase(dict(batch, suite="other")))
        self.assertEqual("publication", balanced_phase(dict(batch, config="suites/filesystem/publication.yaml")))

    def test_ignores_copy_path_but_checks_resources_and_order(self):
        from ordinary40 import session_layout
        def session(key, cases, claim):
            return session_layout([dict(
                group_sources={key:dict(source={"sha256":"abc"}, suite="s", group="g")},
                group_resources=[dict(group_id=key, scheduling=claim)],
                Items=[dict(GroupID=key, Applicability="PENDING_PROBE", suite="s", CaseID=c, scenario_id="id",
                            environment_profile="p", isolation={}, case_concurrency={}) for c in cases])])
        a = session("round1", "AB", "exclusive")
        self.assertEqual(a, session("round2", "AB", "exclusive"))
        self.assertNotEqual(a, session("round2", "BA", "exclusive"))
        self.assertNotEqual(a, session("round2", "AB", "shared"))


class Comparison(unittest.TestCase):
    def test_retain_failure_across_rounds_and_refuse_different_sources(self):
        import tempfile
        from pathlib import Path
        from ordinary40_report import compare
        with tempfile.TemporaryDirectory() as d:
            rounds = [Path(d) / name for name in ("round-1", "round-2")]
            for folder, status in zip(rounds, ("FAIL", "PASS")):
                folder.mkdir()
                (folder / "dispatch.json").write_text('{"phases":{"clients":[0]}}')
                (folder / "finished.json").write_text('{"seconds":7300}')
                (folder / "clients.csv").write_text(
                    "source,suite,group,profile,case,scenario,status,executed\n"
                    f"a,b,c,d,e,f,{status},True\n")
            self.assertIn("|FAIL|PASS|", "\n".join(compare(rounds)))
            second = rounds[1] / "clients.csv"
            second.write_text(second.read_text().replace("a,b,c", "a,b,x"))
            self.assertIn("来源不同", compare(rounds)[0])


class ClientPlacement(unittest.TestCase):
    def test_rotated_inventory_only_for_ordinary_clients(self):
        from ordinary40 import args, ENV, CLIENT_ENV
        for phase in ("special", "joint", "full"):
            self.assertEqual(ENV, args(phase, True)[-1])
        self.assertEqual(CLIENT_ENV, args("clients", True)[-1])
        self.assertEqual(ENV, args("clients")[-1])

    def test_rotation_preserves_cache_and_checks_host(self):
        from unittest.mock import patch
        from pathlib import Path
        from ordinary40 import rotated_layout
        client = dict(kind="客户端", name="client1", target="dingofs@10.220.32.40:/work")
        cache = dict(kind="缓存", name="cache", target=client["target"])
        data = dict(group_resources=[dict(resource_policies=[client, cache])])
        with patch("ordinary40.load", return_value=data):
            list(rotated_layout(Path("."), ["clients"]))
            self.assertEqual(client["target"], "dingofs@10.220.32.41:/work")
            self.assertEqual(cache["target"], "dingofs@10.220.32.40:/work")
            with self.assertRaises(ValueError):
                list(rotated_layout(Path("."), ["clients"]))


class CacheOverlap(unittest.TestCase):
    def test_require_exact_owned_member_and_claims(self):
        from ordinary40 import verify_cache_overlap
        member = dict(endpoint="10.220.32.40:51241", work_root="/test/slot")
        binding = dict(mode="cache", groups=["g"], cache_members=[member])
        task = dict(disposition="required", isolation=dict(
            client="none", effects="cache-lifecycle", group_access="resource",
            cache="isolated", cache_access="exclusive", preconditions="owned-members"))
        batch = dict(config="suites/cache/capacity.yaml", suite="integration", route="main",
                     resource_preview=dict(bindings=[binding]), tasks=[task])
        claims = ["port:51241", "cache-member:10.220.32.40:51241", "work-root:/test/slot"]
        plan = dict(jobs=1, group_sources={"id":{"group":"g"}},
                    group_resources=[dict(group_id="id", scheduling=dict(resource_claims=claims))],
                    resource_preview=dict(bindings=[dict(binding, groups=["id"])]))
        verify_cache_overlap(plan, [batch])
        with self.assertRaises(ValueError):
            verify_cache_overlap(plan, [dict(batch, privileged_disk_fixture=True)])
        claims.pop()
        with self.assertRaises(ValueError):
            verify_cache_overlap(plan, [batch])
