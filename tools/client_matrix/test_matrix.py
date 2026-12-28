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


class RaceTest(unittest.TestCase):
    def setUp(self):
        self.events = {
            "A": [dict(seq=0, unlink=[1, 2, errno.ENOENT], open=[3, 4, 0], ino=10, bytes=4096)],
            "B": [dict(seq=0, unlink=[5, 6, 0], open=[7, 8, 0], ino=11, bytes=4096)],
        }
        self.views = [[11, "B", 0]] * 3

    def judge(self, samples=None, final=None):
        if samples is None:
            samples = [None, [10, "empty"], [10, "A", 0]]
        return scenarios.judge_race(self.events, samples, self.views if final is None else final, 1)

    def test_empty_before_write_and_enoent_during_race_are_legal(self):
        self.assertEqual(self.judge()["violations"], [])

    def test_double_success_is_not_content_corruption(self):
        self.events["A"][0]["unlink"][2] = 0
        evidence = self.judge()
        self.assertTrue(evidence["integrity_ok"])
        self.assertFalse(evidence["accounting_ok"])
        self.assertTrue(evidence["violations"])

    def test_exclusive_conflict_is_not_a_successful_create(self):
        self.events["B"] = [dict(seq=0, unlink=[1, 2, errno.ENOENT], open=[3, 4, errno.EEXIST])]
        evidence = self.judge(final=[[10, "A", 0]] * 3)
        self.assertEqual(evidence["violations"], [])
        self.assertEqual(evidence["created"], 1)

    def test_io_failure_is_not_an_open_conflict(self):
        self.events["A"][0]["io_errno"] = errno.EEXIST
        evidence = self.judge()
        self.assertEqual(evidence["created"], 2)
        self.assertFalse(evidence["integrity_ok"])

    def test_invalid_payload_seq_inode_and_final_views(self):
        for sample in ([10, "A", 1], [11, "A", 0], [10, "invalid", 4096, "hash"]):
            self.assertFalse(self.judge(samples=[sample])["integrity_ok"])
        for last in ([None] * 3, [[11, "empty"]] * 3, self.views[:2] + [[10, "A", 0]]):
            self.assertFalse(self.judge(final=last)["integrity_ok"])

    def test_reader_detects_mixed_generation_and_oversize(self):
        import os
        import tempfile
        from unittest.mock import patch

        with tempfile.TemporaryFile() as f:

            def view(payload):
                f.seek(0)
                f.truncate()
                f.write(payload)
                f.flush()
                with patch.object(worker.os, "open", return_value=os.dup(f.fileno())):
                    return worker.race_view()[1:]

            first = worker.race_payload("B", 1)
            second = worker.race_payload("B", 2)
            self.assertEqual(view(first), ["B", 1])
            for data in (first[:2048] + second[2048:], first + b"!", first[:-1]):
                self.assertEqual(view(data)[0], "invalid")

    def test_single_winner_requires_one_success_and_missing_path_control(self):
        def probe(a_rc, b_rc, control):
            def node(*codes):
                unlinks = iter(codes)

                def call(op, *args):
                    if op == "race_unlink":
                        return [1, 2, next(unlinks)]
                    return {"put": 11, "meta": [11], "event": errno.ENOENT}[op]

                return call

            return scenarios.unlink_single_winner(node(a_rc, control), node(b_rc), node())

        missing = errno.ENOENT
        for a, b in [(0, missing), (missing, 0)]:
            self.assertEqual(probe(a, b, missing)["violations"], [])
        for args in [(0, 0, missing), (missing, missing, missing), (0, missing, 0)]:
            with self.assertRaises(scenarios.RaceFailure) as caught:
                probe(*args)
            self.assertEqual(caught.exception.evidence["control"][2], args[2])

    def test_repeat_does_not_connect_in_preview(self):
        plan = subprocess.check_output(
            [
                sys.executable,
                str(Path(__file__).with_name("run.py")),
                "--cases",
                "same_name_race",
                "unlink_single_winner",
                "--repeat",
                "3",
            ],
            text=True,
        )
        self.assertEqual(
            plan.splitlines(), ["none P1 same_name_race", "none P1 unlink_single_winner"] * 3
        )


if __name__ == "__main__":
    unittest.main()
