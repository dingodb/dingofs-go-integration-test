import csv
import io
import unittest

from check_scenario_design import IO_FIELDS, check_basic_io, check_tiers


class TierTests(unittest.TestCase):
    def test_same_case_different_profile_is_not_coverage(self):
        pairs = {"a": ("read", "local"), "b": ("read", "remote")}
        check_tiers({"a"}, {"a", "b"}, {"a", "b"}, pairs)
        for smoke, regular, release in [({"a"}, {"b"}, {"a", "b"}),
                                         ({"a"}, {"a", "b"}, {"a"}),
                                         (set(), {"a"}, {"a"})]:
            with self.assertRaises(ValueError):
                check_tiers(smoke, regular, release, pairs)


class BasicIOTests(unittest.TestCase):
    def check(self, *rows):
        stream = io.StringIO()
        writer = csv.DictWriter(stream, IO_FIELDS)
        writer.writeheader()
        base = dict.fromkeys(IO_FIELDS, "内容")
        base.update(编号="IO01", 优先级="P0", 建议="复用", 目标缓存="N L", 建议范围="full",
                    Go参照="io.matrix", 旧来源="SC")
        for row in rows:
            writer.writerow({**base, **row})
        stream.seek(0)
        return check_basic_io(csv.DictReader(stream), {"io.matrix", "fs.smoke"}, {"io.matrix"},
                              {"SC": "client_io/single.yaml", "other": "smoke/example.yaml"})

    def test_shared_reference_and_new_design_do_not_inflate_counts(self):
        self.assertEqual(self.check({}, {"编号": "IO02", "建议": "新增", "Go参照": ""}), (2, 1, 1))

    def test_rejects_missing_coverage_and_invalid_rows(self):
        for change in ({"Go参照": "fs.smoke"}, {"旧来源": "other"}, {"旧来源": "SC unknown"},
                       {"Go参照": "io.matrix unknown"}, {"验收判据": ""}, {"目标缓存": "N BAD"},
                       {"Go参照": "io.matrix io.matrix"}, {"建议": "通过"}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.check(change)
        with self.assertRaisesRegex(ValueError, "重复"):
            self.check({}, {})
        with self.assertRaisesRegex(ValueError, "未指定"):
            self.check({}, {"编号": "IO02", "Go参照": ""})
