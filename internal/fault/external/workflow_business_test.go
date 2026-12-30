package external

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestBusinessFaultChecks(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch
import types
from concurrent.futures import ThreadPoolExecutor

with TemporaryDirectory() as tmp:
    root = base = Path(tmp)
    req = {"run":"offline"}
    role = "fs1"
    path = root / "trial"
    def actors(op, **kwargs):
        args = dict(cohort=["fs1","fs2"], token=op, timeout=10, **kwargs)
        def actor(name):
            fn = types.FunctionType(multi.__code__, dict(globals(), role=name))
            fn(op, args, root, path)
        with ThreadPoolExecutor(2) as pool:
            list(pool.map(actor, args["cohort"]))
    actors("dfs_cross_client_cache_invalidation", size="8K", truncate_size="4K",
           truncate_convergence_seconds=1)
    assert path.read_bytes() == payload("changed",8192)[:4096]
    actors("dfs_rename_unlink_race_consistency", iterations=5)

    # Recover the entire published namespace and reject extra or temporary entries.
    args = dict(cohort=[role], token="manifest", file_count=5)
    def namespace(phase):
        multi("dfs_kill9_namespace_recovery",dict(args, phase=phase),root,path)
    namespace("prepare")
    namespace("verify")
    for residue in (root / ".publishing.tmp", root / "stable/extra"):
        residue.touch()
        try:
            namespace("verify")
        except RuntimeError:
            pass
        else:
            raise AssertionError("unexpected directory residue accepted")
        residue.unlink()
    # Overwriting the old cache key must preserve the inode even if it is still open.
    def stale(phase):
        multi("dfs_remote_cache_recover_stale_pollution",
              dict(cohort=[role],token=phase,size="4K",phase=phase),root,root/"stale")
    stale("warm_v1")
    with (root/"stale").open("rb") as old:
        stale("offline_update_v2")
        assert old.read()==payload(2,4096)
    stale("post_recover_verify")

    # Interrupted writes must reach a successful fsync before the kill marker.
    args = dict(block_size=4096, total_blocks=3, trigger_blocks=2)
    sync = os.fsync
    def inject(a, hold):
        assert not hold and synced.call_count == 1
        assert path.stat().st_size == 8192
    with patch("os.fsync", wraps=sync) as synced, patch.dict(globals(), marker=inject):
        try:
            interrupted("kill_client_during_write", path, args)
        except RuntimeError as exc:
            assert "missed trigger" in str(exc)
        else:
            raise AssertionError("uninterrupted writer accepted")

    # A write failure, a successful fsync, and an unrelated close error must all fail.
    class Stream:
        def write(self, data):
            if write_err:
                raise OSError(write_err, "write")
            return len(data)
        def fileno(self): return -1
        def close(self):
            if close_err:
                raise OSError(close_err, "close")
    for write_err,sync_err,close_err,ok in [(0,5,5,True),(0,5,0,True),(5,0,0,False),
                                            (0,0,5,False),(0,5,9,False),(0,9,5,False)]:
        def fsync(fd):
            if sync_err: raise OSError(sync_err, "sync")
        with patch.object(Path,"open",return_value=Stream()), patch("os.fsync",fsync):
            try:
                multi("s3_fsync_failure_visibility_before_close",
                      dict(cohort=[role], token="sync", size="4K"),root,path)
            except (OSError,RuntimeError):
                assert not ok
            else:
                assert ok
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

func TestInterruptedWriteReadback(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from io import BytesIO
from types import SimpleNamespace
from unittest import TestCase
from unittest.mock import patch

req = {"run": "consistency-014"}
base = Path("/offline")
block = 1 << 20
args = dict(min_size=8*block, max_size=256*block)
data = b"".join(payload(i, block) for i in range(8))
test = TestCase()

class ShortReader(BytesIO):
    def read(self, n=-1):
        return super().read(min(n, 65535))

def verify(stream, declared=len(data)):
    with patch.dict(globals(), check_mount=lambda: None), \
         patch.object(Path, "stat", return_value=SimpleNamespace(st_size=declared)), \
         patch.object(Path, "open", return_value=stream):
        workload("verify_interrupted_write", args, {})

verify(BytesIO(data))
for actual in (data[:-512], b""):
    with test.assertRaisesRegex(RuntimeError, f"early EOF.*{len(actual)}.*{len(data)}"):
        verify(BytesIO(actual))
with test.assertRaisesRegex(RuntimeError, "beyond"):
    verify(BytesIO(data + b"x"))
with test.assertRaisesRegex(RuntimeError, "torn prefix"):
    verify(BytesIO(data[:-1] + bytes([data[-1] ^ 1])))
for declared in (args["min_size"]-1, args["max_size"]+1):
    with test.assertRaisesRegex(RuntimeError, "interrupted size"):
        verify(BytesIO(data), declared)

# A short read can make progress without changing the writer's block boundaries.
partial = data + payload(8, 513)
verify(ShortReader(partial), len(partial))
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

func TestDirectoryBoundaryRejectsIncompleteRecovery(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch

req = {"run": "offline"}
with TemporaryDirectory() as tmp:
    folder = Path(tmp) / "directory"
    args = {"seed": 42, "payload_size": 256, "action": "prepare"}
    events = []
    def record(fd):
        path = Path(f"/proc/self/fd/{fd}").resolve()
        events.append((str(path.relative_to(folder.resolve())), sorted(p.name for p in path.iterdir()) if path.is_dir() else None))
    with patch.object(os, "fsync", record), patch.object(os, "fdatasync") as sync:
        before = directory_boundary(args, folder)
        assert sync.call_count == 3
        assert events == [("survivor", []), ("obsolete-dir", []),
                          (".", ["obsolete-dir", "removed", "source", "survivor"]),
                          ("new-dir", []), (".", ["final", "new-dir", "retained", "survivor"]),
                          ("left/move", None), ("right/live", None), ("left/cut", None),
                          ("left/move", None), ("right/live", None),
                          ("left", ["alias", "cut", "move"]), ("right", ["live", "previous"]),
                          (".", ["final", "left", "new-dir", "retained", "right", "survivor"]),
                          ("left/cut", None), ("right/live", None), ("right/previous", None),
                          ("left", ["alias", "cut"]), ("right", ["live", "previous"]),
                          (".", ["final", "left", "new-dir", "retained", "right", "survivor"]),
                          ("retained", None), ("retained", None)], events
    args["action"] = "verify"
    base = Path(tmp)
    args["scenario_root"] = folder.name
    check_mount = lambda: None
    with patch.object(os, "fsync", side_effect=AssertionError("verify must be read-only")):
        assert before == workload("dur_dir_fsync_boundary", args, {})
    def rejected():
        try:
            directory_boundary(args, folder)
        except RuntimeError:
            return
        raise AssertionError("accepted invalid recovery")
    old, new = folder / "obsolete-dir", folder / "new-dir"
    old.mkdir()
    rejected()
    old.rmdir()
    moved = folder.parent / "moved"
    new.rename(moved)
    rejected()
    new.mkdir()
    new.chmod(0o750)
    assert directory_boundary(args, folder) != before
    new.rmdir()
    moved.rename(new)
    new.chmod(0o700)
    rejected()
    new.chmod(0o750)
    (new / "item").touch()
    rejected()
    (new / "item").unlink()
    # Force a detectable timestamp change even on a coarse local filesystem.
    os.utime(folder / "retained", ns=(1000000000, 1000000000))
    assert before != directory_boundary(args, folder)
    extra = folder / "unexpected"
    extra.touch()
    rejected()
    extra.unlink()
    keep = folder / "retained"
    saved = keep.read_bytes()
    keep.unlink()
    rejected()
    keep.write_bytes(saved[::-1])
    rejected()
    keep.write_bytes(saved)
    recovery_xattrs(keep, True)
    original = Path.lstat
    def io_error(path):
        if path.name == "removed":
            raise OSError(errno.EIO, "injected error")
        return original(path)
    with patch.object(Path, "lstat", io_error):
        try:
            directory_boundary(args, folder)
        except OSError as ex:
            assert ex.errno == errno.EIO
        else:
            raise AssertionError("EIO mistaken for ENOENT")
    directory_boundary(args, folder)
    alias, live = folder / "left/alias", folder / "right/live"
    alias.unlink()
    alias.write_bytes(live.read_bytes())
    rejected()
    alias.unlink()
    os.link(live, alias)
    cut = folder / "left/cut"
    prefix = cut.read_bytes()
    cut.write_bytes(prefix + b"obsolete")
    rejected()
    cut.write_bytes(prefix)
    move = folder / "left/move"
    os.link(live, move)
    rejected()
    move.unlink()
    baseline = directory_boundary(args, folder)["directory_digest"]
    try:
        workload("dur_dir_fsync_boundary", dict(args, action="reextend", baseline="bad"), {})
    except RuntimeError:
        assert cut.read_bytes() == prefix
    else:
        raise AssertionError("extended before validating the original manifest")
    result = workload("dur_dir_fsync_boundary", dict(args, action="reextend", baseline=baseline), {})
    assert result["zero_tail"] and cut.read_bytes() == prefix + bytes(len(prefix))
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestDirectoryEvidenceRequiresOriginalIdentity(t *testing.T) {
	f := flow{opened: map[string]bool{}, checks: map[string]string{}}
	res := attributes{"directory_digest": strings.Repeat("a", 64)}
	extensions := 0
	f.remote = func(_ context.Context, role, op string, a, _ attributes) (attributes, error) {
		if op != "dur_dir_fsync_boundary" || (role == "fs1") != (a.str("action") == "prepare") {
			t.Fatalf("wrong directory step %s %s %v", role, op, a)
		}
		if a.str("action") == "reextend" {
			extensions++
			if a.str("baseline") != strings.Repeat("a", 64) {
				t.Fatal("missing baseline")
			}
			return attributes{"zero_tail": true}, nil
		}
		return res, nil
	}
	step := func(action, role string) error {
		return f.step(t.Context(), instruction{Operation: "dur_dir_fsync_boundary", Parameter: attributes{"action": action, "scenario_root": "dir", "client": role}})
	}
	if step("verify", "fs2") == nil {
		t.Fatal("accepted missing baseline")
	}
	if err := step("prepare", "fs1"); err != nil {
		t.Fatal(err)
	}
	if err := step("verify", "fs2"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []attributes{{}, {"directory_digest": strings.Repeat("b", 64)}} {
		res = bad
		if step("verify", "fs2") == nil {
			t.Fatal("accepted missing or changed inode evidence")
		}
	}
	if extensions != 1 {
		t.Fatalf("extension count %d", extensions)
	}
}
