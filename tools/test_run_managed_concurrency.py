import copy
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from run_managed_concurrency import PAGINATION, cache_signature, check_sources, compare, selection, sha256, verify


def fixture(jobs):
    plan = {"group_jobs": jobs, "dry_run": {"selected_tasks": 3}, "Items": [],
            "batch_plans": [], "group_resources": []}
    report = {"RunID": f"run-{jobs}", "suite_complete": True, "strict_coverage": True, "Seed": 1,
              "Environment": {"timeout": "2h"}, "environment_lock": {"status": "ready"},
              "group_jobs": jobs, "peak_group_jobs": jobs, "Groups": [], "Cases": [], "client_configs": [],
              "effective_groups": {}, "effective_profiles": {}, "required": {}, "environment_source": {},
              "runner_sha256": "runner", "profile_sources": [{"sha256": "source"}]}
    for key, ids in (("a", (PAGINATION, "fs.smoke")), ("b", ("cache.no_cache_read",))):
        sid, port = key + "-session", 12000 + jobs
        start = 1 if key == "a" else (51 if jobs == 2 else 101)
        plan["batch_plans"].append({"group_id": key, "jobs": 2, "initial_managed_mounts": 1})
        plan["group_resources"].append({"group_id": key, "scheduling": {}})
        report["Groups"].append({
            "GroupID": key, "SessionID": sid, "State": "Closed", "Jobs": 2,
            "PrepareCount": 1, "CloseCount": 1, "RestartCount": 0, "scheduling": {},
            "client_hosts": {"client1": "host-" + key}, "client_ports": {"client1": port},
            "execution_start_offset": start, "execution_end_offset": start + 100,
            "client_lifecycle": {"started_processes": 1, "released_clients": 1,
                                 "ready_mounts": 1, "released_mounts": 1}})
        report["client_configs"].append({"group_id": key, "role": "client1", "version": "v1",
                                         "base_config": {"sha256": "base"}})
        report["effective_groups"][key] = {"RunID": report["RunID"], "SessionID": sid,
            "Clients": [{"Role": "client1", "port_range": [12000, 12003], "DummyServerPort": port,
                         "WorkRoot": f"/work/runtime-{report['RunID']}/{sid}-client1"}]}
        for i, case in enumerate(ids):
            reason = {PAGINATION: "MetadataLoad", "cache.no_cache_read": "SharedObservation"}.get(case)
            mode = "RunAlone" if reason else "Parallel"
            plan["Items"].append({"GroupID": key, "CaseID": case, "Applicability": "PENDING_PROBE",
                                  "selection_sources": [key], "case_concurrency": {"mode": mode, "reason": reason}})
            result = {"GroupID": key, "ID": case, "SessionID": sid, "InstanceID": f"{key}-{i}",
                      "Status": "PASS", "environment_profile": key, "selection_sources": [key],
                      "case_definition_sha256": "definition", "case_contract_sha256": "contract",
                      "case_definition_version": 2, "concurrency_mode": mode, "isolation_reason": reason,
                      "queue_duration": i * 11, "run_duration": 10, "VerifiedBytes": 7,
                      "Required": ["ok"], "Checks": [{"Key": "ok", "Passed": True}]}
            if key == "b":
                result["cache_path"] = {"status": "PASS", "hits": jobs}
            report["Cases"].append(result)
    plan["Items"].append({"GroupID": "a", "CaseID": "cache.no_cache_read",
                          "Applicability": "SKIP", "Missing": ["inapplicable"]})
    report["profile_exclusions"] = {"a": [{"case_id": "cache.no_cache_read", "reason": "inapplicable"}]}
    return report, plan


class ManagedConcurrencyTest(unittest.TestCase):
    def test_pair_uses_the_same_frozen_suite_and_profile_files(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            config = root / "configs"
            out = root / "trial"
            files = {
                "runs/regular.yaml": "version: 1\nselections: [{config: ../suites/managed/client/consistency.yaml, suite: integration}]",
                "suites/managed/client/consistency.yaml": (
                    "profile_files: [../../../profiles/clients/sample.yaml]\n"
                    "suites: {integration: {environment_profiles_file: ../../../profiles/topologies/pair.yaml}}\n"
                    "run: {seed: 1, timeout: 10m}"),
                "profiles/clients/sample.yaml": "profiles: {}",
                "profiles/topologies/pair.yaml": "environment_profiles: {}",
                "environments/shared.yaml": "do not copy",
            }
            for name, contents in files.items():
                (config / name).parent.mkdir(parents=True, exist_ok=True)
                (config / name).write_text(contents)
            with patch("run_managed_concurrency.ROOT", root):
                manifest = selection("regular", out)
            (config / "suites/managed/client/consistency.yaml").write_text("changed")
            self.assertEqual(Path(manifest["selections"][0]["config"]).read_text(),
                             files["suites/managed/client/consistency.yaml"])
            for name in files:
                self.assertEqual((out / "inputs" / name).exists(), not name.startswith("environments/"))

    def test_edited_suite_is_rejected_before_next_launch(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "suite.yaml"
            path.write_text("version: 4\n")
            source = {"path": str(path), "sha256": sha256(path)}
            plan = {"Items": [{"selection_sources": [{"source": source}]}]}
            check_sources(plan)
            path.write_text("version: 4\n# modified\n")
            with self.assertRaisesRegex(ValueError, "suite changed"):
                check_sources(plan)

    def test_equivalent_despite_dynamic_identity_and_counters(self):
        serial, first = verify(*fixture(1))
        parallel, second = verify(*fixture(2))
        self.assertEqual(serial, parallel)
        self.assertGreater(second["pagination_batch_overlap_seconds"], 0)
        state = {"trials": [dict(first, wall_seconds=4), dict(second, wall_seconds=3)]}
        compare(state, serial, parallel)
        self.assertEqual(state["status"], "complete")
        self.assertEqual(state["reduction_percent"], 25)
        drift, plan = fixture(2)
        drift["client_configs"][0]["version"] = "v2"
        with self.assertRaises(ValueError):
            compare(state, serial, verify(drift, plan)[0])

    def test_failures_are_diagnosed_but_never_accepted(self):
        pairs = []
        for jobs in (1, 2):
            report, plan = fixture(jobs)
            report["suite_complete"] = False
            report["Cases"][1].update(Status="FAIL", Checks=[])
            pairs.append(verify(report, plan))
        state = {"trials": [m for _, m in pairs]}
        compare(state, pairs[0][0], pairs[1][0])
        self.assertEqual(state["status"], "failed")
        self.assertNotIn("reduction_percent", state)

    def test_missing_or_conflicting_evidence_is_rejected(self):
        def conflict(report, plan):
            for row in report["Groups"] + plan["group_resources"]:
                row["scheduling"] = {"resource_claims": ["cache-group:shared"]}
        for change in (
                conflict,
                lambda r, p: r["Groups"][1].update(execution_start_offset=101),
                lambda r, p: r["Cases"][1].update(queue_duration=0),
                lambda r, p: r["Cases"][1].update(InstanceID="a-0"),
                lambda r, p: r["Cases"][1].update(Status="SKIP"),
                lambda r, p: r["Cases"][1].update(Checks=[]),
                lambda r, p: r["Cases"][2].pop("cache_path"),
                lambda r, p: r["Cases"][2]["cache_path"].update(status="FAIL"),
                lambda r, p: r["Groups"][0]["client_lifecycle"].update(released_clients=0),
                lambda r, p: r["Groups"][0].update(PrepareCount=2),
                lambda r, p: r["effective_groups"]["a"]["Clients"][0].update(WorkRoot="/wrong"),
                lambda r, p: r["environment_lock"].update(status="quarantined"),
                lambda r, p: r.pop("profile_exclusions"),
                lambda r, p: r.update(CleanupErrors=["unsafe"])):
            with self.subTest(line=change.__code__.co_firstlineno):
                report, plan = fixture(2)
                change(report, plan)
                with self.assertRaises(ValueError):
                    verify(report, plan)

    def test_cache_traffic_overlaps_only_with_other_shared_users(self):
        key = "cache-member:10.0.0.1:50020"
        for exclusive in (None, 0, 1):
            report, plan = fixture(2)
            for rows in (report["Groups"], plan["group_resources"]):
                for index, row in enumerate(rows):
                    field = "resource_claims" if index == exclusive else "shared_resource_claims"
                    row["scheduling"] = {field: [key]}
            if exclusive is None:
                verify(report, plan)
                report["Groups"][0]["scheduling"] = {}
                with self.assertRaisesRegex(ValueError, "scheduling changed"):
                    verify(report, plan)
            else:
                with self.assertRaisesRegex(ValueError, "overlap with"):
                    verify(report, plan)

    def test_requires_target_overlap_even_if_peak_is_two(self):
        report, plan = fixture(2)
        other = copy.deepcopy(report["Groups"][1])
        other.update(GroupID="c", SessionID="c-session", execution_start_offset=152, execution_end_offset=240)
        report["Groups"][1].update(execution_start_offset=101, execution_end_offset=201)
        report["Groups"].append(other)
        plan["batch_plans"].append(dict(plan["batch_plans"][1], group_id="c"))
        plan["group_resources"].append({"group_id": "c", "scheduling": {}})
        with self.assertRaisesRegex(ValueError, "pagination batch did not overlap"):
            verify(report, plan)

    def test_cache_clear_must_restore_flags_and_use_owned_port(self):
        case = {"ID": "cache.local_stage_remote_fill_true_writeback_read", "Status": "PASS",
                "isolation_reason": "SharedObservation", "cache_path": {"status": "PASS"},
                "cache_clear": {"port": 12000, "flags_restored": True}}
        group = {"client_ports": {"client1": 12000}}
        self.assertEqual(cache_signature(case, group), ["cache_path"])
        for bad in ({"port": 12001}, {"flags_restored": False}):
            with self.assertRaises(ValueError):
                cache_signature(dict(case, cache_clear=dict(case["cache_clear"], **bad)), group)
