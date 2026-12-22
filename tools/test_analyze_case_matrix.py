import csv
import unittest

from case_matrix import ASYMMETRIC, CORE_CASES, CORE_PROFILES, case_matrix


class CaseMatrixTest(unittest.TestCase):
    def setUp(self):
        pairs = [(case, profile) for case in CORE_CASES for profile in CORE_PROFILES]
        pairs.append(("data.overwrite_visibility", ASYMMETRIC))
        self.items = [{"CaseID": c, "environment_profile": p, "Applicability": "PENDING_PROBE"}
                      for c, p in pairs]

    def test_missing_duplicate_and_skip(self):
        for items in [self.items[:-1], self.items[1:], self.items + self.items[:1],
                      [dict(self.items[0], Applicability="SKIP"), *self.items[1:]]]:
            with self.assertRaises(ValueError):
                case_matrix({"batches": []}, {"Items": items})

    def test_sources_and_duplicate_full_selections(self):
        task = {"case": CORE_CASES[0], "profile": CORE_PROFILES[0], "disposition": "required"}
        full = {"batches": [{"tasks": [task, task]}]}
        data = case_matrix(full, {"Items": self.items})
        rows = list(csv.DictReader(data.decode("utf-8-sig").splitlines()))
        self.assertEqual(len(rows), len(CORE_CASES))
        row = next(r for r in rows if r["Case"] == CORE_CASES[0])
        self.assertEqual(row[CORE_PROFILES[0]], "cross-client-visibility + full/required")
        self.assertEqual(row[ASYMMETRIC], "cross-client-visibility")
