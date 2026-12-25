package external

import (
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
