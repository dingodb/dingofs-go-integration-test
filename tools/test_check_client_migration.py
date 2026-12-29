import copy
import hashlib
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

import check_client_migration as review


class MigrationReviewTest(unittest.TestCase):
    def setUp(self):
        self.originals = review.index(review.rows(review.REVIEW / "cases.csv"), "旧用例 ID")
        self.items = review.index(review.rows(review.REVIEW / "review.csv"), "旧用例 ID")
        self.cases = {r["Case"] for r in review.rows(review.ROOT / "docs/scenario-design/coverage.csv")}

    def test_review_is_complete(self):
        review.check_reviews(self.originals, self.items, self.cases)
        self.assertEqual(len(self.items), 232)
        self.assertEqual(len(review.historical(self.items)), 121)

    def test_reject_missing_unknown_and_unverified(self):
        key = next(iter(self.items))
        for change in ({"当前 Go Case": "unknown.missing"}, {"当前 Go Case": ""},
                       {"复审状态": "确认废弃"}, {"复审状态": "已完整迁移"}, {"旧路径": "wrong"}):
            items = copy.deepcopy(self.items)
            items[key].update(change)
            with self.assertRaises(ValueError):
                review.check_reviews(self.originals, items, self.cases)
        self.items.pop(key)
        with self.assertRaises(ValueError):
            review.check_reviews(self.originals, self.items, self.cases)

    def test_reference_drift(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp)
            source = root / "example.yaml"
            source.write_text("case_id: example\n")
            expected = {"example": {"旧路径": source.name, "旧用例 ID": "example",
                                    "旧文件 SHA256": hashlib.sha256(source.read_bytes()).hexdigest()}}
            review.check_files(root, expected)
            source.write_text("case_id: example\nsteps: []\n")
            with self.assertRaises(ValueError):
                review.check_files(root, expected)


if __name__ == "__main__":
    unittest.main()
