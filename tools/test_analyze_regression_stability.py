import copy
import unittest

from analyze_regression_stability import summarize


def plan():
    return {"strict_coverage": True, "group_jobs": 2,
            "dry_run": {"selected_tasks": 2, "unmet_required_selections": 0},
            "Items": [{"GroupID": g, "CaseID": "case", "environment_profile": "profile",
                       "selection_sources": [g], "Applicability": "PENDING_PROBE"} for g in ("a", "b")]}


def sample(index, state="PASS"):
    rid = str(index)
    resources = {"started_processes": 1, "ready_mounts": 1, "released_clients": 1, "released_mounts": 1}
    r = {"RunID": rid, "started_at": f"2026-12-15T02:0{index}:00Z",
         "finished_at": f"2026-12-15T02:0{index}:15Z", "Seed": 1, "group_jobs": 2,
         "runner_sha256": "runner", "selection_digest": "digest", "run_environment": "test",
         "strict_coverage": True, "selection_scope": "run-file",
         "environment_source": {"sha256": "env"}, "environment_lock": {"status": "ready"},
         "effective_profiles_sha256": {"a": "first", "b": "second"},
         "client_configs": [{"host": "node", "version": "v1", "status": "generated", "role": "writer",
                             "group_id": g, "session_id": rid+g, "base_config": {"sha256": "base"}}
                            for g in ("a", "b")],
         "Groups": [{"GroupID": g, "SessionID": rid+g, "State": "Closed", "client_lifecycle": resources.copy()}
                    for g in ("a", "b")],
         "Cases": [{"GroupID": group, "ID": "case", "environment_profile": "profile",
                    "InstanceID": rid + group, "Status": status, "selection_sources": [group],
                    "step_executions": [{"id": "read", "status": status, "started_at": "t"}]}
                   for group, status in (("a", "PASS"), ("b", state))]}
    a = {"run_id": rid, "environment_id": "test", "cleanup_confirmed": True,
         "exit_code": int(state != "PASS"), "verified_pass": 1 + int(state == "PASS"),
         "verified_fail": int(state == "FAIL")}
    return r, a


class StabilityTest(unittest.TestCase):
    def test_clean_and_reproducible_failures(self):
        self.assertEqual(summarize(plan(), [sample(1), sample(2)])["exit_code"], 0)
        result = summarize(plan(), [sample(1, "FAIL"), sample(2, "FAIL")])
        self.assertEqual(result["exit_code"], 1)
        self.assertEqual(result["metrics"]["classifications"], {"always_pass": 1, "always_fail": 1})
        self.assertEqual(result["tasks"][1]["rounds"][0]["failure_step"], "read")

    def test_switching_status_even_if_last_passes(self):
        result = summarize(plan(), [sample(1, "FAIL"), sample(2), sample(3)])
        self.assertEqual(result["exit_code"], 1)
        self.assertEqual(result["metrics"]["mixed_rate"], 0.5)
        self.assertEqual(result["metrics"]["first_round_pass_rate"], 0.5)
        self.assertAlmostEqual(result["metrics"]["attempt_pass_rate"], 5/6)

    def test_missing_or_blocked_stays_in_denominator(self):
        for status in ("MISSING", "BLOCKED", "TIMEOUT"):
            r, a = sample(2, status)
            r["Cases"][1]["step_executions"] = []
            if status == "MISSING":
                r["Cases"].pop()
            result = summarize(plan(), [sample(1), (r, a)])
            self.assertEqual(result["metrics"]["started"], 3)
            self.assertEqual(result["metrics"]["attempt_pass_rate"], 0.75)
            self.assertIsNone(result["metrics"]["mixed_rate"])
            self.assertEqual(result["exit_code"], 2)

    def test_interrupted_controller_does_not_erase_a_round_or_grant_passes(self):
        r, a = sample(2)
        del r["finished_at"]
        r.update(group_jobs=0, Groups=None, client_configs=None, Cases=None)
        a.update(exit_code=2, verified_pass=0, cleanup_confirmed=False)
        result = summarize(plan(), [sample(1), (r, a), sample(3)])
        self.assertEqual(result["exit_code"], 2)
        self.assertEqual(result["metrics"]["unfinished_runs"], 1)
        self.assertEqual(result["metrics"]["planned"], 6)
        self.assertEqual(result["metrics"]["attempt_pass_rate"], 4/6)
        self.assertIsNone(result["metrics"]["mixed_rate"])
        self.assertIsNone(result["metrics"]["isolated_rate"])
        self.assertIsNone(result["metrics"]["resource_gap_rate"])
        self.assertEqual(result["metrics"]["unconfirmed_cleanup_rate"], 1/3)

    def test_quarantine_and_gap_never_cancel_each_other(self):
        r, a = sample(2)
        r["Groups"][0]["client_lifecycle"]["released_clients"] = 0
        r["Groups"][1]["client_lifecycle"]["released_clients"] = 2
        r["environment_lock"]["status"] = "quarantined"
        a["cleanup_confirmed"] = False
        result = summarize(plan(), [sample(1), (r, a)])
        self.assertEqual(result["exit_code"], 2)
        for metric in ("isolated_rate", "resource_gap_rate", "unconfirmed_cleanup_rate"):
            self.assertEqual(result["metrics"][metric], 0.5)
        self.assertEqual(result["metrics"]["verified_pass"], 2)

    def test_no_credit_on_unverified_verdict(self):
        for change in ({"verified_pass": 1}, {"evidence_problems": ["missing step"]}):
            r, a = sample(2)
            a.update(change)
            result = summarize(plan(), [sample(1), (r, a)])
            self.assertEqual(result["exit_code"], 2)
            self.assertEqual(result["tasks"][0]["rounds"][1]["status"], "UNVERIFIED")

    def test_launches_must_belong_to_the_group_and_session(self):
        r, a = sample(2)
        r["client_configs"][0]["session_id"] = "other"
        result = summarize(plan(), [sample(1), (r, a)])
        self.assertEqual(result["exit_code"], 2)
        self.assertFalse(result["rounds"][1]["launches_confirmed"])

    def test_plan_selection_sources_cannot_drift(self):
        r, a = sample(2)
        r["Cases"][0]["selection_sources"] = ["different"]
        with self.assertRaises(ValueError):
            summarize(plan(), [sample(1), (r, a)])

    def test_reject_incompatible_inputs_and_replays(self):
        for change in ({"Seed": 2}, {"selection_digest": "new"}, {"RunID": "1"},
                       {"runner_sha256": "new"}, {"parent_run": "1"}, {"strict_coverage": False},
                       {"group_jobs": 1}, {"run_environment": "other"}):
            r, a = sample(2)
            r.update(change)
            with self.assertRaises(ValueError):
                summarize(plan(), [sample(1), (r, a)])
        with self.assertRaises(ValueError):
            summarize(plan(), [sample(2), sample(1)])
        r, a = sample(2)
        r["client_configs"][0]["base_config"]["sha256"] = "different"
        with self.assertRaises(ValueError):
            summarize(plan(), [sample(1), (r, a)])

    def test_reject_ambiguous_matrix(self):
        p = plan()
        p["Items"][1] = p["Items"][0]
        with self.assertRaises(ValueError):
            summarize(p, [sample(1), sample(2)])
        r, a = sample(2)
        r["Cases"][0] = copy.deepcopy(r["Cases"][1])
        with self.assertRaises(ValueError):
            summarize(plan(), [sample(1), (r, a)])


if __name__ == "__main__":
    unittest.main()
