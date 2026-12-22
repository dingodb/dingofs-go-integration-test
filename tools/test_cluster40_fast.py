import copy
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

import cluster40_fast as fast


class FastPlanTests(unittest.TestCase):
    def setUp(self):
        source = {"source": {"path": "client/cache.yaml"}, "group": "cold", "suite": "read"}
        self.item = {"selection_sources": [source], "environment_profile": "no-cache",
                     "CaseID": "read", "scenario_id": "v1", "Applicability": "PENDING_PROBE",
                     "isolation": {"cache_access": "exclusive"}}
        self.batch = {"route": "main", "config": str(fast.Path("configs/client/cache.yaml").resolve()),
                      "suite": "read", "jobs": 1, "seed": 1, "tasks": [{
                          "profile": "no-cache", "group": "cold", "case": "read",
                          "scenario_id": "v1", "disposition": "required",
                          "isolation": {"cache_access": "exclusive"}}]}

    def validate(self, *items):
        plan = {"Items": items, "group_jobs": 4, "jobs": 1}
        with patch.object(fast, "write"), patch.object(fast, "plan", return_value=plan):
            fast.queue_plan("file", [self.batch])

    def test_exact_source_and_isolation_required(self):
        self.validate(self.item)
        for items in ([], [self.item, self.item], [dict(self.item, isolation={})],
                      [dict(self.item, scenario_id="v2")], [dict(self.item, Applicability="SKIP")]):
            with self.subTest(items=items), self.assertRaises((ValueError, KeyError)):
                self.validate(*items)

    def test_mixed_seeds_and_local_routes_rejected(self):
        other = dict(self.batch, suite="other", seed=2)
        for changed in (other, dict(self.batch, route="local-disk")):
            with self.assertRaises(ValueError):
                fast.queue_plan("file", [self.batch, changed])

    def test_quarantine_and_cleanup_errors_stop_following_phases(self):
        data = {"environment_lock": {"status": "ready"}, "Groups": [], "Cases": []}
        for report in (dict(data, Groups=[{"State": "Quarantined"}]),
                       dict(data, CleanupErrors=["failed"])):
            with self.assertRaises(ValueError):
                list(fast.collect("file", report, {}))
        with self.assertRaises(ValueError):
            list(fast.collect("special", {"unverified_cleanups": 1}, {}))

    def test_contract_change_is_not_counted(self):
        item = dict(self.item, ID="read", Status="PASS", case_definition_sha256="same",
                    case_contract_sha256="different")
        expected = {fast.source_key(item, "ID"): (1, dict(definition_sha256="same",
                                                         contract_sha256="original"))}
        data = {"environment_lock": {"status": "ready"}, "Groups": [], "Cases": [item]}
        with self.assertRaises(ValueError):
            list(fast.collect("file", data, expected))

    def test_cache_pools_cannot_share_ports_or_nested_roots(self):
        def group(name, ports, root):
            return {"resource_policies": [{"scope": "case", "target": name}],
                    "scheduling": {"resource_claims": [
                        f"{key}:{root}/{p}" if key == "work-root" else f"{key}:{p}"
                        for p in ports for key in ("cache-member", "cache-slot", "port", "work-root")]}}
        a = group("member-tests", [1, 2, 3], "/members")
        b = group("capacity-tests", [4], "/dirs")
        pools = {"member-tests", "capacity-tests"}
        fast.check_cache_claims({"group_resources": [a, b, b]}, pools)
        fast.check_cache_claims({"group_resources": [b]}, {"capacity-tests"})
        with self.assertRaises(ValueError):
            fast.check_cache_claims({"group_resources": [b]}, pools)
        for conflict in (group("capacity-tests", [3], "/dirs"),
                         group("capacity-tests", [4], "/members/1")):
            with self.assertRaises(ValueError):
                fast.check_cache_claims({"group_resources": [a, conflict, conflict]}, pools)

    def ordinary(self, suite):
        task = dict(self.batch["tasks"][0], isolation={
            "effects": "namespace-io", "client": "group", "group_access": "resource",
            "cache": "none", "observations": "filesystem", "preconditions": "private-namespace"})
        return dict(self.batch, config="suites/" + ("filesystem/namespace.yaml" if suite.startswith("namespace-") else fast.BASIC), suite=suite, tasks=[task])

    def test_reorder_and_new_sources(self):
        a, b, c = map(self.ordinary, ("namespace-integrity", "integration", "new"))
        a["tasks"].append(dict(a["tasks"][0], case="future"))
        other = dict(b, config="suites/other/basic-operations.yaml")
        for batches in ([a, b, c, other], [c, a, other, b]):
            phases, reasons = fast.partition(batches)
            self.assertEqual([b, a], [batches[i] for i in phases["file"]])
            self.assertEqual([c, other], [batches[i] for i in phases["special"]])
            self.assertEqual(2, len(reasons))
            self.assertEqual({"file": 3, "special": 2}, fast.phases_summary(batches, phases))

    def test_partial_or_unsafe_suite_preserves_original_batch(self):
        a, b, c = map(self.ordinary, ("integration", "namespace-integrity", "namespace-races"))
        for change in (dict(route="local-disk"), dict(profile="only"), dict(seed=5), dict(jobs=2),
                       dict(requires_process_fault=True), dict(requires_filesystem_control=True),
                       dict(privileged_disk_fixture=True),
                       dict(tasks=[dict(c["tasks"][0], disposition="observation")])):
            with self.subTest(change=change):
                phases, reasons = fast.partition([a, b, dict(c, **change)])
                self.assertEqual({"file": [0, 1], "special": [2]}, phases)
                self.assertTrue(reasons[2])
        self.assertEqual({"special": [0]}, fast.partition([b])[0])
        self.assertEqual({"special": [0, 1, 2]}, fast.partition([a, b, b])[0])

    def test_member_metrics_do_not_enter_shared_queue(self):
        batch = self.ordinary("integration")
        batch["tasks"][0]["isolation"].update(
            cache="borrowed", observations="filesystem,member-used-bytes")
        self.assertIn("观测", fast.fallback_reason(batch, fast.BASIC))

    def test_slot_claims_must_be_stable_and_exclusive(self):
        def group(slot, port):
            return dict(slot_id=slot, client_profiles=["client"], scheduling=dict(
                resource_claims=["slot:" + slot, "cache-member:" + slot, "port:" + port,
                                 "work-root:/" + slot, "cache-slot:" + slot]))
        a, b = group("a", "1"), group("b", "2")
        fast.check_joint_slots(dict(group_resources=[a, b, a]))
        for groups in ([a], [a, group("b", "1")], [a, b, group("b", "3")]):
            with self.assertRaises(ValueError):
                fast.check_joint_slots(dict(group_resources=groups))

    def test_drift_and_duplicate_tasks_rejected_before_planning(self):
        with self.assertRaisesRegex(ValueError, "duplicate or missing"):
            fast.dispatch({}, {"batches": [self.batch, self.batch], "tasks": 2})
        with patch.object(fast, "write"), patch.object(fast, "plan", return_value={"batches": []}):
            with self.assertRaises(ValueError):
                fast.special_plan({"selections": []}, [self.batch])


def check_compiled_plan(binary):
    """Exercise the real scheduler without contacting the cluster or copying credentials."""
    from functional_coverage import WEEKEND_MATRIX
    root = fast.ROOT
    credentials = str(root / "configs/environments/credentials/40-dingofs")
    with tempfile.TemporaryDirectory(dir=root) as tmp, patch.dict(
            os.environ, DINGOFS_CREDENTIALS_DIR=credentials):
        previous = Path.cwd()
        try:
            os.chdir(tmp)
            fast.prepare(binary)
            diag = fast.load("dispatch.json")
            if diag["matrix_sha256"] == WEEKEND_MATRIX:
                expected = dict(client=129, file=108, publish=24, joint=21, special=53)
                fast.require(diag["phases"] == expected, "historical queue drift")
            # Mutate only the disposable snapshot. Preserve profiles, add a
            # new unreviewed suite and reorder the original source selection.
            config = Path("configs/suites") / "filesystem/namespace.yaml"
            doc = fast.read_yaml(config)
            suites = doc["suites"]
            suites["new-suite"] = copy.deepcopy(suites["namespace-races"])
            fast.write(config, doc)
            full = fast.load("configs/runs/full.yaml")
            selection = next(s for s in full["selections"] if s["config"].endswith("filesystem/namespace.yaml"))
            selection["suites"].reverse()
            selection["suites"].append("new-suite")
            fast.write("configs/runs/full.yaml", full)
            expanded = fast.plan("full")
            fast.dispatch(full, expanded)
            changed = fast.load("dispatch.json")
            added = [b for b in changed["batches"] if b["suite"] == "new-suite"]
            fast.require(added and all(b["queue"] == "special" for b in added),
                         "unreviewed suite promoted")
            fast.require(changed["tasks"] == diag["tasks"] + sum(b["tasks"] for b in added),
                         "expansion lost or duplicated tasks")
        finally:
            os.chdir(previous)


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "--runner":
        check_compiled_plan(Path(sys.argv[2]).resolve())
        del sys.argv[1:]
    unittest.main()
