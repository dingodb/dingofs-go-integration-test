"""Exercise local_hot with real local files and synthetic cache counters."""
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).parent))
import scenarios
import worker


class LocalHotTests(unittest.TestCase):
    def exercise(self, fault=None):
        with tempfile.TemporaryDirectory() as tmp:
            paths = {key: str(Path(tmp) / key) for key in
                     ("move", "saved", "append", "overwrite", "truncate", "unlink")}
            loads = 0
            seen = []
            retained = []

            def node(role):
                def call(op, *args):
                    nonlocal loads
                    if op == "metrics":
                        return {"disk_cache_group_load_total_bytes": loads}
                    if op == "read":
                        loads += 4096
                        if args[0] == "saved":
                            seen.append(role)
                    # Keep the unlinked inode allocated so local reuse cannot
                    # accidentally change the fixture's expected identities.
                    if op == "action" and args[0] == "unlink":
                        retained.append(open(paths[args[1]], "rb"))
                    values = list(args)
                    indices = [0]
                    if op == "action":
                        indices = [1, 2] if args[0] == "rename" else [1]
                    for i in indices:
                        values[i] = paths[values[i]]
                    result = worker.ops[op](*values)
                    if op == "put" and args[0] == "move" and args[1] == "B":
                        saved = Path(paths["saved"])
                        if fault == "bytes":
                            saved.write_bytes(b"Z" * args[2])
                        elif fault == "inode":
                            saved.rename(saved.with_suffix(".original"))
                            saved.write_bytes(b"A" * args[2])
                    return result
                return call

            try:
                with patch.object(scenarios.time, "sleep"), patch.object(scenarios, "MiB", 2048):
                    result = scenarios.local_hot(node("A"), node("B"), node("C"))
            finally:
                for f in retained:
                    f.close()
            return result, seen

    def test_both_names(self):
        result, seen = self.exercise()
        self.assertEqual(seen, ["A", "B", "A"])
        ids = result["rename_inodes"]
        self.assertNotEqual(ids["saved"], ids["move"])

    def test_saved_file_integrity(self):
        for fault in ("bytes", "inode"):
            with self.subTest(fault=fault), self.assertRaises(AssertionError):
                self.exercise(fault)
