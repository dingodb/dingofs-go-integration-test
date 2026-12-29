package external

import (
	"os/exec"
	"strings"
	"testing"
)

func TestRollingFailureEvidence(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch

def failed(fn, *terms):
    try:
        fn()
    except RollingIOError as exc:
        detail = str(exc)
        assert len(detail) <= 512 and str(root) not in detail, detail
        assert all(term in detail for term in terms), detail
        assert isinstance(exc.__cause__, OSError)
        return
    raise AssertionError("failed operation accepted")

assert metadata_errors("create (42/private): Exist (errno:10004)\nopen (12): OK") == ["create Exist (errno:10004)"]
role = "fs1"
for suffix in ("011", "012"):
    req = dict(run="test", id="TC-FAULT-EXTERNAL-CHAOS-" + suffix)
    with TemporaryDirectory() as tmp:
        root = Path(tmp)
        path = root / "current.bin"
        args = dict(cohort=[role], token=suffix, iterations=1)
        def run_publish():
            multi("dfs_rename_atomicity", args, root, path)
        replace = Path.replace
        def committed(src, dst):
            replace(src, dst)
            if dst.read_bytes() == payload(1,65536):
                raise FileNotFoundError(2, "lost response")
        with patch.object(Path, "replace", autospec=True, side_effect=committed) as rename:
            failed(run_publish, "iteration=1", "stage=rename errno=2", "time_ns=", "file[errno=2]",
                   "parent[inode=", "target[inode=", "size=65536")
            assert rename.call_count == 2
        with patch("os.fsync", side_effect=OSError(5,"failed")):
            failed(run_publish, "iteration=initial", "stage=fsync errno=5", "file[inode=")
        with patch.object(Path, "lstat", side_effect=OSError(5, "failed")):
            failed(lambda: rolling_failure(FileExistsError(17, "exists"), "probe", path),
                   "errno=17", "file[errno=5]")
        try:
            rolling_failure(TimeoutError("watchdog"), "probe", path)
        except TimeoutError:
            pass
        else:
            raise AssertionError("lost watchdog")
        run_publish()

for suffix in ("041", "042"):
    req = dict(run="test", id="TC-FAULT-EXTERNAL-CHAOS-" + suffix)
    with TemporaryDirectory() as tmp:
        root = Path(tmp)
        path = root / "restored" / "small-1"
        original = Path.open
        def duplicate(item, mode="r", *args, **kw):
            if item == path and mode == "xb":
                with original(path, mode) as f:
                    f.write(b"prior")
            return original(item, mode, *args, **kw)
        with patch.object(Path, "open", duplicate):
            failed(lambda: multi("dfs_small_file_storm",
                   dict(cohort=[role], token=suffix, rounds=1, file_count=2, archive_storm=True),
                   root, root / "unused"), "round=1 dir=restored", "name=small-1",
                   "stage=open_exclusive errno=17", "size=5", "parent[inode=")
        assert path.read_bytes() == b"prior"
        (root / "draining").touch()
        try:
            multi("dfs_small_file_storm",
                  dict(cohort=[role], token=suffix, rounds=1, file_count=2, archive_storm=True),
                  root, root / "unused")
        except RuntimeError as exc:
            assert "cancelled by cleanup" in str(exc)
        else:
            raise AssertionError("started another round during cleanup")
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}
