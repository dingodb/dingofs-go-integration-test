import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from rsync_incremental import compare, manifest, run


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


if __name__ == "__main__":
    unittest.main()
