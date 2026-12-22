import copy
import unittest

from analyze_scenarios import coverage, duplicates, trend


def fixture():
    def batch(name):
        tasks = [{"case": case, "profile": "local", "group": name + "--local",
                  "scenario_id": case + "-id", "definition_sha256": "d" * 64,
                  "contract_sha256": "c" * 64, "disposition": "required",
                  "requires_isolation": False} for case in ["a", "b"]]
        return {"suite": name, "jobs": 2, "group_jobs": 1, "timeout_ns": 1000, "seed": 1,
                "route": "main", "environment_sha256": "e" * 64, "initial_mounts": 2, "tasks": tasks}
    return {"environment_id": "test", "environment": "/env.yaml",
            "input_sha256": {"/env.yaml": "e" * 64}, "startup_retries": 1, "tasks": 4, "unique_scenarios": 2,
            "batches": [batch("integration"), batch("smoke")]}


def sample(number, status="PASS", first=None, last=None):
    plan = fixture()
    rows = []
    for i, batch in enumerate(plan["batches"], 1):
        for t in batch["tasks"]:
            rows.append({**t, "batch": i, "first": first or status, "verdict": status,
                         "last": last or status})
    return {"plan": plan, "runner_sha256": "f" * 64, "run_id": f"run-{number}",
            "started_at": f"2026-10-{number:02d}T00:00:00Z",
            "finished_at": f"2026-10-{number:02d}T01:00:00Z",
            "tasks": rows, "unverified_cleanups": 0,
            "attempts": [{"run_id": f"child-{number}"}],
            "scenario_summary": {"items": [{**rows[i], "indices": [i, i+2]} for i in range(2)]}}


def suite_plan():
    def item(case, sid, state="PENDING_PROBE"):
        return {"suite": "example", "CaseID": case, "scenario_id": sid,
                "environment_profile": "local", "Applicability": state}
    return {"suite_name": "example", "resource_preview": {"environment_id": "test"},
            "dry_run": {"candidate_tasks": 4, "selected_tasks": 3, "inapplicable_tasks": 1,
                        "unique_scenarios": 3, "unmet_required_selections": 0},
            "Items": [item("a", "a-id"), item("b", "b-id"), item("a", "other-id"), item("c", "", "SKIP")]}


class CoverageTest(unittest.TestCase):
    def test_matches_scenario_only_and_keeps_all_sources(self):
        plan = fixture()
        for batch in plan["batches"]:
            batch["config"] = "sample.yaml"
        result = coverage(suite_plan(), plan)
        self.assertEqual(result["counts"], {"required": 2, "absent": 1})
        self.assertEqual(result["skipped"], 1)
        self.assertEqual(result["scenarios"][0]["sources"], ["sample.yaml#integration", "sample.yaml#smoke"])
        self.assertEqual(result["scenarios"][2]["sources"], [])
        for batch in plan["batches"]:
            batch["tasks"][0]["disposition"] = "observation"
            batch["tasks"][1]["disposition"] = "unsupported"
        self.assertEqual(coverage(suite_plan(), plan)["counts"], {"observation": 1, "unsupported": 1, "absent": 1})

    def test_rejects_wrong_environment_incomplete_or_ambiguous_input(self):
        plan = fixture()
        for batch in plan["batches"]:
            batch["config"] = "sample.yaml"
        for change in [
            lambda s: s["resource_preview"].update(environment_id="other"),
            lambda s: s["Items"].pop(),
            lambda s: s["Items"][1].update(scenario_id="a-id"),
            lambda s: s["Items"][0].update(CaseID="other"),
            lambda s: s["Items"][0].update(Applicability="BLOCKED"),
            lambda s: s["Items"][0].update(suite="another"),
            lambda s: s["dry_run"].update(selected_tasks=7),
            lambda s: s.update(Errors=["failed"]),
        ]:
            suite = suite_plan()
            change(suite)
            with self.assertRaises(ValueError):
                coverage(suite, plan)


class ScenarioTest(unittest.TestCase):
    def test_only_whole_matching_sessions(self):
        p = fixture()
        data = duplicates(p)
        self.assertEqual((data["extra_sources"], data["review_tasks"], len(data["review_groups"])),
                         (2, 2, 1))
        changes = [{"timeout_ns": 50}, {"seed": 2}, {"jobs": 1}, {"group_jobs": 2},
                   {"route": "other"}, {"requires_process_fault": True},
                   {"tasks": p["batches"][1]["tasks"][::-1]}]
        for change in changes:
            with self.subTest(change=change):
                other = copy.deepcopy(p)
                other["batches"][1].update(change)
                self.assertEqual(len(duplicates(other)["retain"]), 2)
        p["batches"][0]["tasks"].pop()
        p["tasks"] -= 1
        self.assertEqual(len(duplicates(p)["retain"]), 1)

    def test_isolation_guard_covers_whole_session(self):
        p = fixture()
        for batch in p["batches"]:
            batch["tasks"][1]["requires_isolation"] = True
        self.assertEqual(duplicates(p)["review_tasks"], 0)

    def test_same_suite_or_unreviewed_version_does_not_share(self):
        p = fixture()
        p["batches"][1]["suite"] = "integration"
        self.assertEqual(duplicates(p)["review_tasks"], 0)
        del p["batches"][1]["tasks"][0]["requires_isolation"]
        with self.assertRaises(KeyError):
            duplicates(p)

    def test_multiple_sources_and_retry_are_one_sample(self):
        first = sample(1, first="BLOCKED")
        first["attempts"].append({"kind": "retry", "run_id": "retried"})
        analysis = trend([first, sample(2, "FAIL", last="PASS")])
        self.assertEqual(analysis["runs"][0]["counts"]["first"], {"BLOCKED": 2})
        self.assertEqual(analysis["runs"][1]["counts"]["verdict"], {"FAIL": 2})
        scenario = analysis["scenarios"][0]
        self.assertEqual(len(scenario["samples"]), 2)
        self.assertEqual(scenario["mixed_runners"], ["f" * 64])

    def test_changed_runner_comparison_without_labeling_as_mixed(self):
        second = sample(2, "FAIL")
        second["runner_sha256"] = "b" * 64
        second["plan"].update(environment="/new/path.yaml", input_sha256={"/new/path.yaml": "e" * 64})
        result = trend([sample(1), second, sample(3)])
        self.assertTrue(result["runs"][1]["runner_changed"])
        self.assertFalse(result["scenarios"][0]["mixed_runners"])

    def test_reject_incompatible_plans(self):
        for change in ({"environment_id": "unrelated"}, {"release": {"excluded": []}},
                       {"input_sha256": {"/env.yaml": "d" * 64}}, {"startup_retries": 2}):
            report = sample(2)
            report["plan"].update(change)
            with self.assertRaises(ValueError):
                trend([sample(1), report])
        for change in ({"environment_sha256": "a" * 64}, {"jobs": 3}, {"seed": 9}):
            report = sample(2)
            report["plan"]["batches"][0].update(change)
            with self.assertRaises(ValueError):
                trend([sample(1), report])
        for field in ("contract_sha256", "definition_sha256"):
            report = sample(2)
            for b in report["plan"]["batches"]:
                b["tasks"][0][field] = "a" * 64
            with self.assertRaises(ValueError):
                trend([sample(1), report])

    def test_reject_pass_hiding_blocked_source(self):
        for field in ("first", "last", "verdict"):
            report = sample(2)
            report["tasks"][2][field] = "BLOCKED"
            with self.assertRaises(ValueError):
                trend([sample(1), report])

    def test_reject_incomplete_or_duplicate_evidence(self):
        for change in ({"run_id": "run-1"}, {"attempts": [{"run_id": "child-1"}]},
                       {"finished_at": ""}, {"started_at": "2026-10-01T00:00:00Z"},
                       {"unverified_cleanups": 1}, {"tasks": []}, {"scenario_summary": {"items": []}}):
            with self.assertRaises(ValueError):
                trend([sample(1), {**sample(2), **change}])
        report = sample(2)
        report["scenario_summary"]["items"][0]["indices"] = [0, 1]
        with self.assertRaises(ValueError):
            trend([sample(1), report])
        with self.assertRaises(ValueError):
            trend([sample(1)])


if __name__ == "__main__":
    unittest.main()
