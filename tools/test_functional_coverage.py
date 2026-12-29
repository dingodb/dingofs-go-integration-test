import unittest

import functional_coverage as audit


class CoverageTests(unittest.TestCase):
    def test_check_mapping_preserves_text_and_rejects_missing_ids(self):
        doc = {"id": "a", "steps": [{"checks": ["first", "second"]}]}
        self.assertEqual(("文本预期", "first | second"), audit.check_expectations(doc, ["a"]))
        doc["steps"][0]["checks"] = [{"id": "a", "expect": "content"}]
        self.assertEqual(("逐项核对", "a content"), audit.check_expectations(doc, ["a"]))
        for checks in (["b"], ["a", "a"], []):
            with self.assertRaises(ValueError):
                audit.check_expectations(doc, checks)

    def test_distinct_verdicts_do_not_become_pass(self):
        for verdict in ("FAIL", "INCONCLUSIVE", "OBSERVED", "BLOCKED"):
            self.assertNotEqual(audit.evidence([verdict] * 6), "六轮通过")
            self.assertEqual(audit.evidence(["PASS"] * 5 + [verdict]), "结果波动")

    def test_matrix_drift_disables_history_only(self):
        self.assertEqual({}, audit.history({"matrix_sha256": "new"}))

    def test_rejects_cross_case_interference(self):
        row = {"Case": "x", "设计编号": "F01"}
        case = {"concurrency": {"mode": "Exclusive"}}
        isolation = {"observations": "client-counters", "cache_access": "exclusive",
                     "client": "group-exclusive", "preconditions": "quiet-window"}
        for change in ({"client": "group"}, {"preconditions": ""}, {"cache_access": "shared"}):
            tasks = [{"case": "x", "isolation": x} for x in (isolation, isolation | change)]
            with self.assertRaisesRegex(ValueError, "计数器"):
                audit.audit_rows([row], {"x": case}, {"batches": [{"tasks": tasks}]}, {})
        case["concurrency"]["mode"] = "Parallel"
        task = {"case": "x", "isolation": isolation | {"observations": "filesystem"}}
        with self.assertRaisesRegex(ValueError, "组内并行"):
            audit.audit_rows([row], {"x": case}, {"batches": [{"tasks": [task]}]}, {})
