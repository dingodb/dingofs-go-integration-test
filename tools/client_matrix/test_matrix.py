"""Offline checks for the cluster harness and its concurrency oracle."""

import csv
import errno
import hashlib
from pathlib import Path
import subprocess
import sys
import unittest

sys.path.insert(0, str(Path(__file__).parent))
import scenarios
import worker
import run as matrix


class MatrixTest(unittest.TestCase):
    def test_read_must_be_an_entire_generation(self):
        initial = {"x": b"A" * 8192}
        final = {"x": b"A" * 4096}
        history = [("write", 0, 5, 0), ("short", 1, 7, 0)]
        for suffix, ok in [(b"A", True), (b"B", True), (b"\0", False)]:
            value = b"A" * 4096 + suffix * 4096
            read = ("read", 2, 3, [8192, hashlib.sha256(value).hexdigest()])
            self.assertEqual(scenarios.linear(initial, history + [read], final), ok)

    def test_respect_prior_completion(self):
        before = {"x": b""}
        op = ("unlink", 0, 2, 0)
        self.assertTrue(scenarios.linear(before, [op, ("stat", 1, 4, 0)], {}))
        self.assertFalse(scenarios.linear(before, [op, ("stat", 3, 4, 0)], {}))
        self.assertTrue(scenarios.linear(before, [op, ("stat", 3, 4, errno.ENOENT)], {}))

    def test_one_source_cannot_have_two_winners(self):
        events = [("unlink", 0, 2, 0), ("rename", 0, 3, 0)]
        self.assertFalse(scenarios.linear({"x": b""}, events, {"y": b""}))

    def test_reject_unrelated_directories(self):
        from unittest.mock import patch

        with patch.object(worker, "enter"), patch.object(worker.shutil, "rmtree") as rm:
            for name in ["other", "gap40_a/../target", "gap40_a/b"]:
                with self.assertRaises(AssertionError):
                    worker.remove(name, 0)
            rm.assert_not_called()

    def test_reject_ssh_option(self):
        with self.assertRaises(ValueError):
            matrix.Node("-V")

    def test_dry_run_lists_every_combination(self):
        pairs = {
            (p, level, name)
            for name, (level, profiles, _) in scenarios.cases.items()
            for p in profiles
        }
        result = subprocess.check_output(
            [
                sys.executable,
                str(Path(__file__).with_name("run.py")),
                "--profiles",
                *sorted({p for p, _, _ in pairs}),
            ],
            text=True,
        )
        self.assertEqual({tuple(line.split()) for line in result.splitlines()}, pairs)

    def test_legacy_references(self):
        here = Path(__file__).parent
        with (here / "legacy.csv").open() as f:
            rows = list(csv.DictReader(f))
        self.assertEqual(len({r["source"] for r in rows}), 121)
        self.assertEqual(sum(r["priority"] == "P1" for r in rows), 98)
        with (here.parents[1] / "docs/client-test-migration/cases.csv").open(
            encoding="utf-8-sig"
        ) as f:
            sources = {(r[4], r[-1]) for r in list(csv.reader(f))[1:]}
        for row in rows:
            self.assertIn((row["legacy_id"], row["source"]), sources)
            for name in row["cases"].split():
                if row["profile"] == "isolated":
                    self.assertIn(name, ("offline", "ratio", "expiry"))
                else:
                    self.assertIn(row["profile"], scenarios.cases[name][1])

    def test_unsupported_profile_is_error(self):
        p = subprocess.run(
            [
                sys.executable,
                str(Path(__file__).with_name("run.py")),
                "--cases",
                "sticky",
                "--profiles",
                "none",
            ],
            capture_output=True,
        )
        self.assertNotEqual(p.returncode, 0)


if __name__ == "__main__":
    unittest.main()
