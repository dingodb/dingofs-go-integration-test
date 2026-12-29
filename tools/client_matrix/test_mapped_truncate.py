"""Local signal control and result classification. No mounts or SSH required."""

from pathlib import Path
import signal
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).parent))
import run as matrix
import scenarios
import worker


class MappingProbeTests(unittest.TestCase):
    def test_tail_and_control(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = str(Path(tmp) / "x")
            ino = worker.put(path, "A", 32768)
            worker.map_hold(path, ino)
            self.assertEqual(worker.map_probe(), dict(tail_signal=0, tail_byte=65))
            worker.map_hold(path, ino)
            worker.map_shrink(path, ino)
            self.assertEqual(worker.map_probe(), dict(tail_signal=signal.SIGBUS, tail_byte=None))
            self.assertIsNone(worker.mapping)

    def test_corrupt_prefix_is_not_tail_invalidation(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = str(Path(tmp) / "x")
            ino = worker.put(path, "B", 32768)
            worker.map_hold(path, ino)
            worker.map_shrink(path, ino)
            with self.assertRaises(AssertionError):
                worker.map_probe()
            self.assertIsNone(worker.mapping)

    def test_cross_client_observation_and_errors(self):
        bus = dict(tail_signal=int(signal.SIGBUS), tail_byte=None)
        byte = dict(tail_signal=0, tail_byte=65)
        for control, remote, expected in (
            (bus, bus, True), (bus, byte, False), (byte, bus, None),
            (bus, dict(tail_signal=11, tail_byte=None), None),
            (bus, dict(tail_signal=0, tail_byte=None), None),
        ):
            probes = iter([control, remote])

            def node(op, *args, **kwargs):
                if op == "map_probe":
                    return next(probes)
                return 123

            with patch.object(matrix, "emit") as emit:
                ok = matrix.run_case([node] * 3, "none", "mapped_truncate", "P1",
                                     scenarios.mapped_truncate)
                event = emit.call_args.kwargs
                self.assertEqual(ok, expected is not None)
                self.assertEqual(event["status"], "OBSERVED" if ok else "FAIL")
                if ok:
                    self.assertIs(event["details"]["active_mmap_invalidation_supported"], expected)
