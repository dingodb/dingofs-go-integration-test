import unittest
from check_cache_coverage import validate_targets


class CacheTargetsTest(unittest.TestCase):
    def setUp(self):
        self.plans = {
            name: {"matrix_run": {"targets": [{"scenario_id": v} for v in ids]}}
            for name, ids in dict(pr="a", daily="ab", full="abc", release="abc", all="abc").items()
        }

    def test_independent_baselines(self):
        self.plans["release"]["matrix_run"]["covered"] = 1
        self.plans["full"]["matrix_run"]["covered"] = 2
        validate_targets(self.plans)

    def test_require_nested_tiers(self):
        self.plans["daily"]["matrix_run"]["targets"].pop(0)
        with self.assertRaisesRegex(ValueError, "PR"):
            validate_targets(self.plans)

    def test_require_same_complete_targets(self):
        self.plans["release"]["matrix_run"]["targets"].pop()
        with self.assertRaisesRegex(ValueError, "发布前"):
            validate_targets(self.plans)
