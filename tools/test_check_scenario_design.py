import unittest

from check_scenario_design import check_tiers


class TierTests(unittest.TestCase):
    def test_same_case_different_profile_is_not_coverage(self):
        pairs = {"a": ("read", "local"), "b": ("read", "remote")}
        check_tiers({"a"}, {"a", "b"}, {"a", "b"}, pairs)
        for smoke, regular, release in [({"a"}, {"b"}, {"a", "b"}),
                                         ({"a"}, {"a", "b"}, {"a"}),
                                         (set(), {"a"}, {"a"})]:
            with self.assertRaises(ValueError):
                check_tiers(smoke, regular, release, pairs)
