import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from rsync_incremental import compare, manifest, received_files, run, transfer_dataset


class RsyncIncrementalTest(unittest.TestCase):
    def test_sync_and_report_path_specific_mismatch(self):
        with tempfile.TemporaryDirectory() as directory:
            parent = Path(directory)
            with patch("rsync_incremental.sleep") as wait:
                run(parent, parent)
            self.assertEqual([call.args for call in wait.call_args_list], [(10,), (10,)])
            self.assertEqual(list(parent.iterdir()), [])

            (parent / "payload").write_bytes(b"old")
            expected = manifest(parent)
            (parent / "payload").write_bytes(b"new")
            with self.assertRaisesRegex(AssertionError, r"payload: sha256"):
                compare("incremental", expected, manifest(parent))


class DatasetTimeoutTest(unittest.TestCase):
    def test_receiver_tracks_only_final_files(self):
        with tempfile.TemporaryDirectory() as temp:
            target = Path(temp)
            samples = target / "group-00" / "samples"
            samples.mkdir(parents=True)
            (samples / ".sample-000.bin.tmp").touch()
            self.assertEqual(received_files(target), 0)
            (samples / "sample-000.bin").touch()
            self.assertEqual(received_files(target), 1)

    def test_idle_and_total_limits(self):
        with tempfile.TemporaryDirectory() as temp:
            command = [sys.executable, "-c", "import time; time.sleep(10)"]
            for idle, budget in [(0.1, 1), (1, 0.1)]:
                with self.assertRaises(subprocess.TimeoutExpired) as caught:
                    transfer_dataset(command, Path(temp), idle, budget, 0.02)
                self.assertEqual(caught.exception.timeout, min(idle, budget))

    def test_progress_extends_idle_limit(self):
        with tempfile.TemporaryDirectory() as temp:
            target = Path(temp)
            samples = target / "group-00" / "samples"
            samples.mkdir(parents=True)
            command = [sys.executable, "-c", """
import sys, time
from pathlib import Path
for i in range(6):
    time.sleep(.1)
    (Path(sys.argv[1]) / f"sample-{i:03d}.bin").touch()
""", str(samples)]
            transfer_dataset(command, target, idle=.4, budget=3, interval=.02)
            self.assertEqual(received_files(target), 6)


if __name__ == "__main__":
    unittest.main()


class DatasetImportTest(unittest.TestCase):
    def test_disjoint_groups_and_parallel_digests(self):
        from concurrent.futures import ThreadPoolExecutor
        from rsync_incremental import dataset_fixture, sync

        with tempfile.TemporaryDirectory() as src, tempfile.TemporaryDirectory() as dst:
            source, target = Path(src), Path(dst)
            dataset_fixture(source)
            sync(source, target, scoped=True, dataset=True)
            self.assertEqual(received_files(target), 1024)
            self.assertEqual(received_files(target, (3,)), 128)
            expected = manifest(source)
            with ThreadPoolExecutor(max_workers=8) as pool:
                compare("dataset", expected, manifest(target, pool))
                leaf = target / "group-03/samples/sample-016.bin"
                leaf.write_bytes(b"wrong")
                with self.assertRaisesRegex(AssertionError, "group-03/samples/sample-016.bin"):
                    compare("dataset", expected, manifest(target, pool))
