package external

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestWorkerObservationsSurviveFailure(t *testing.T) {
	for _, fail := range []bool{false, true} {
		f := flow{}
		f.remote = func(_ context.Context, role, op string, args, verify attributes) (attributes, error) {
			if role == "fs1" {
				return nil, nil
			}
			var err error
			if fail {
				err = errors.New("read failure")
			}
			return attributes{"observations": map[string]any{"phase": "rewrite"}}, err
		}
		err := f.multi(t.Context(), "dfs_cross_client_cache_invalidation",
			attributes{"writer_client": "fs1", "reader_client": "fs2"}, nil)
		if (err != nil) != fail || len(f.observations) != 1 || f.observations["fs2"].(attributes).str("phase") != "rewrite" {
			t.Fatal(err, f.observations)
		}
	}
}

func TestWorkflowObservationWindows(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch
from contextlib import contextmanager

@contextmanager
def fails(reason, kind=RuntimeError):
    try:
        yield
    except kind as exc:
        assert reason in str(exc), str(exc)
    else:
        raise AssertionError("expected " + reason)

class Clock:
    now = 0
    def sleep(self, seconds):
        assert seconds > 0
        self.now += seconds

req = dict(run="offline")
with TemporaryDirectory() as tmp:
    root = Path(tmp)
    path = root / "data"
    draining = root / "draining"
    role = "fs2"
    clock = Clock()
    args = dict(cohort=["fs1", "fs2"],token="reader", size=8, truncate_size=4,
                truncate_convergence_seconds=10, _observations={})
    first, changed = payload("base", 8), payload("changed", 8)
    def cache():
        multi("dfs_cross_client_cache_invalidation", args, root, path)
    with patch("time.monotonic", lambda: clock.now), patch("time.sleep", clock.sleep), patch.dict(globals(), wait=lambda *_:None):
        with patch.object(Path, "read_bytes", side_effect=[first,first,changed,first,changed,changed[:4]]):
            cache()
        observed = args["_observations"]
        assert observed["rewrite"]["first"]["version"] == "base"
        assert observed["rewrite"]["last_version"] == "expected"
        assert observed["truncate"]["reads"] == 3
        assert observed["truncate"]["first"]["sha256"] == hashlib.sha256(first).hexdigest()
        assert observed["rewrite"]["elapsed_ms"] == 50
        for invalid in (b"x"*8, changed[:6], b"", changed[:3], changed[:4]+bytes(4),
                        changed[:4]+bytes([0,0,1,0]), b"bad!"+bytes(4)):
            with patch.object(Path, "read_bytes", side_effect=[first,changed,invalid,changed[:4]]) as read:
                with fails("truncate: truncate mismatch"):
                    cache()
                assert read.call_count == 3
                sample = observed["truncate"]["unexpected"]
                assert sample["version"] == "unknown"
                if len(invalid) > 4:
                    assert sample["expected_size"] == 4 and sample["tail_bytes"] == len(invalid)-4
                    assert sample["prefix_matches"] == (invalid[:4] == changed[:4])
                    assert sample["tail_all_zero"] == (invalid[4:] == bytes(len(invalid)-4))
                else:
                    assert "tail_all_zero" not in sample
        with patch.object(Path, "read_bytes", side_effect=[first,b"X"*8,changed]) as read:
            with fails("rewrite: stale_base=False"):
                cache()
            assert read.call_count == 2
        args["convergence_seconds"] = .12
        with patch.object(Path, "read_bytes", return_value=first):
            with fails("rewrite: stale_base=True"):
                cache()
            assert observed["rewrite"]["elapsed_ms"] == 120
            assert observed["rewrite"]["reads"] == 3
        with patch.object(Path, "read_bytes", side_effect=[first,first,changed]) as read:
            with fails("rewrite: stale_base=True"):
                multi("dfs_cross_client_cache_invalidation",dict(args,convergence_seconds=0),root,path)
            assert read.call_count == 2
        def slow_read():
            clock.sleep(.2)
            return changed
        with patch.object(Path, "read_bytes", side_effect=slow_read):
            with fails("version=late"):
                verify_version(path, changed, {"base":first}, "rewrite", .1, 100, draining, observed)
        # The independent strict metadata check does not inherit the cache grace period.
        with patch.object(Path, "read_bytes", side_effect=[first, first, changed]) as read:
            with fails("rewrite: stale_base=True"):
                multi("dfs_metadata_convergence",args,root,path)
            assert read.call_count == 2

        def rename_reader(**options):
            multi("dfs_rename_atomicity",dict(args, payload_size=8, **options),root,path)
        def read_then_done():
            (root / ".sync-reader" / "complete").touch()
            return payload(0,8)
        outcomes = [OSError(errno.EIO,"busy"),OSError(errno.ETIMEDOUT,"slow"),read_then_done,lambda:payload(1,8)]
        def read():
            item=outcomes.pop(0)
            if isinstance(item,Exception):
                raise item
            return item()
        with patch.object(Path,"read_bytes",side_effect=read):
            rename_reader(read_retry_timeout=60,read_retry_interval=.05)
        assert not outcomes and observed["rename_read"]["retries"] == 2
        assert observed["rename_read"]["first_errno"] == errno.EIO
        assert observed["rename_read"]["last_errno"] == errno.ETIMEDOUT
        (root / ".sync-reader" / "complete").unlink()
        with patch.object(Path,"read_bytes",side_effect=[OSError(5,"busy"),b"mixed"]) as read:
            with fails("torn rename content"):
                rename_reader(read_enoent_timeout=1)
            assert read.call_count == 2
        for problem in (PermissionError(13,"denied"), TimeoutError("watchdog"), InterruptedError("cancel")):
            with patch.object(Path,"read_bytes",side_effect=problem) as read:
                with fails(str(problem),type(problem)):
                    rename_reader(read_retry_timeout=60)
                assert read.call_count == 1
        with patch.object(Path,"read_bytes",side_effect=OSError(5,"busy")) as read:
            with fails("busy",OSError):
                rename_reader()
            assert read.call_count == 1
            with fails("exhausted errno=5"):
                rename_reader(read_retry_timeout=.2,read_retry_interval=.05)
        with fails("exhausted"):
            retry_probe(lambda:None,"pending",30,1,clock.now+.05,draining,observed)
        assert observed["pending"]["elapsed_ms"] == 50
        assert retry_probe(slow_read,"slow",.1,.05,100,draining,{}) == changed
        with fails("completed after deadline"):
            retry_probe(slow_read,"slow",.1,.05,clock.now+.1,draining,{})
        with fails("deadline"):
            retry_probe(lambda:1/0,"expired",60,.05,clock.now,draining,{})
        draining.touch()
        with fails("cancelled"):
            retry_probe(lambda:b"new","read",60,.05,100,draining,{})
        draining.unlink()

    role = "fs1"
    unlink_op = "fault_mds_restart_during_unlink_response_idempotency"
    single = dict(cohort=[role],token="unlink",iterations=1,settle_timeout=1,_observations={})
    with patch.object(Path,"unlink",autospec=True,side_effect=Path.unlink) as remove, \
         patch.object(Path,"lstat",side_effect=[OSError(5,"slow"),object(),FileNotFoundError()]) as stat:
        multi(unlink_op,single,root,path)
        assert remove.call_count == 1 and stat.call_count == 3
        assert single["_observations"]["unlink_settle"]["retries"] == 2
        assert single["_observations"]["unlink_settle"]["present_reads"] == 1
        assert single["_observations"]["unlink_settle"]["last_errno"] == errno.EIO
    with patch.object(Path,"unlink",side_effect=FileNotFoundError(2,"missing")) as remove:
        with fails("during unlink: errno=2"):
            multi(unlink_op,single,root,path)
        assert remove.call_count == 1
    (root/"data.1").unlink()
    with patch.object(Path,"lstat",side_effect=OSError(5,"busy")):
        with fails("unlink_settle exhausted errno=5"):
            multi(unlink_op,dict(single,settle_timeout=.01),root,path)

    create_op = "fault_mds_restart_during_create_rename_response_idempotency"
    events = []
    original_rename, original_read = Path.rename, Path.read_bytes
    def rename(src, dest):
        events.append(("rename", src.name))
        return original_rename(src, dest)
    def read_dest(dest):
        events.append(("read", dest.name))
        return original_read(dest)
    with patch.object(Path,"rename",rename), patch.object(Path,"read_bytes",read_dest):
        multi(create_op,dict(single,iterations=3),root,path)
    assert events == [event for i in range(1,4) for event in
                      [("rename", f"source.dat.{i}"), ("read", f"target.dat.{i}")]]
    assert (root/"create/object.dat.1").read_bytes() == b"create-payload-1\n"
    with patch.object(os,"listdir",return_value=["a","a"]):
        with fails("during verify create: duplicate directory entry"):
            multi(create_op,single,root/"duplicates",path)
    with fails("during exclusive create/open_exclusive: errno=17"):
        multi(create_op,single,root,path)
    with patch.object(Path,"rename",side_effect=OSError(5,"busy")) as move:
        with fails("iteration 1 during rename: errno=5"):
            multi(create_op,single,root/"move-error",path)
        assert move.call_count == 1

    # Only fs2 scans. Directory verification must catch equal-length content changes.
    large = "fault_mds_restart_during_large_dir_readdir_stat"
    params = dict(args,reader_seconds=0,file_count=3)
    with patch.dict(globals(),wait=lambda *_:None):
        with patch.object(Path,"iterdir",side_effect=AssertionError("writer scanned")):
            multi(large,params,root,path)
        role="fs2"
        multi(large,params,root,path)
        (root/"large"/"1").write_bytes((root/"large"/"2").read_bytes())
        with fails("wrong content"):
            multi(large,params,root,path)
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}
