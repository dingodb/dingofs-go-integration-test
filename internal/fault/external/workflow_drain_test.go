package external

import (
	"context"
	"dingofs-test/internal/cases"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestDrainBarrier(t *testing.T) {
	for _, fault := range []string{"", "fs1", "fs2", "integrity"} {
		t.Run("failure-"+fault, func(t *testing.T) {
			j := &journal{dir: t.TempDir()}
			if fault == "integrity" {
				j.HoldReason = holdReason(errors.New("silent corruption"))
			}
			f := flow{j: j, opened: map[string]bool{"fs1": true, "fs2": true}}
			var frozen, drained, removed, cleaned int
			f.remote = func(ctx context.Context, role, op string, a, v attributes) (attributes, error) {
				switch op {
				case "freeze":
					frozen++
				case "drain":
					if frozen != 2 {
						t.Fatal("not all frozen")
					}
					drained++
					if fault == role {
						return nil, errors.New("busy")
					}
					return attributes{"mounted": true}, nil
				case "cleanup":
					if drained != 2 || fault != "" {
						t.Fatal("unsafe cleanup")
					}
					cleaned++
					if a["remove_data"] == true {
						removed++
					}
				}
				return nil, nil
			}
			if err := f.freeze(context.Background()); err != nil {
				t.Fatal(err)
			}
			err := f.drain(context.Background(), false)
			if (err == nil) != (fault == "") || (err == nil && (cleaned != 2 || removed != 1)) || drained != 2 {
				t.Fatal(err, j.Recovery)
			}
		})
	}
}

func TestLocalWorkerFence(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch
with TemporaryDirectory() as tmp:
    root=Path(tmp)
    mount=root/"mount"
    req={"fs":"test"}
    def rejects(fn, *args):
        try: fn(*args)
        except (RuntimeError,TimeoutError): return
        raise AssertionError("expected refusal")
    # A real child retains its lease after its parent closes the descriptor.
    fd=os.open(root,os.O_RDONLY)
    fcntl.flock(fd,fcntl.LOCK_SH)
    child=subprocess.Popen(["sleep","10"],pass_fds=(fd,))
    os.close(fd)
    try:
        guarded_dispatch("freeze",{},None)
        rejects(guarded_dispatch,"drain",{"timeout":0},None)
        rejects(guarded_dispatch,"verify_mount",{},None)
    finally:
        child.terminate()
        child.wait()
    assert guarded_dispatch("drain",{},None)=={"mounted":False}
    (root/"uncertain-1").touch()
    rejects(guarded_dispatch,"drain",{},None)
    busy=subprocess.CompletedProcess([],1,stderr=b"Device or resource busy")
    ok=subprocess.CompletedProcess([],0)
    with patch.dict(globals(),mounted=lambda:"7",wait=lambda *a:None), patch("time.sleep"), patch("subprocess.run",side_effect=[busy,ok]) as call:
        unmount_owned({"mount_id":"7"})
        assert call.call_count==2
        rejects(unmount_owned,{"mount_id":"8"})
        assert call.call_count==2
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

// Run the same Python entry point used over SSH. The worker is not a child
// of the freezing process and must stop without a signal to a guessed PID.
func TestWorkflowRemoteReaderCancellation(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory
from contextlib import redirect_stdout
from io import StringIO
import multiprocessing

with TemporaryDirectory() as tmp:
    os.chdir(tmp)
    original_path=Path
    def Path(name):
        return original_path(tmp, str(name)[5:]) if str(name).startswith("/tmp/") else original_path(name)
    message=dict(run="B"*26,role="fs1",nodes=[{}],cache_group="group",verify={},fs="fake",
                 params=dict(timeout=10,phase="mark_shrunk"))
    def call(op):
        out=StringIO()
        with redirect_stdout(out):
            entry(json.dumps(dict(message,op=op)))
        signal.setitimer(signal.ITIMER_REAL,0)
        return json.loads(out.getvalue())
    def dispatch(op, args, verify):
        args["_observations"]["rewrite"] = {"reads":2}
        require(op == "success", "probe failed")
    message["params"]["cohort"] = ["fs1"]
    for op in ("success", "failure"):
        result = call(op)
        assert result["ok"] == (op == "success"), result
        assert result["observations"] == {"rewrite":{"reads":2}}, result
    del message["params"]["cohort"]
    def dispatch(*_):
        original_path("ready").touch()
        time.sleep(30)
    def reader():
        result=call("dfs_cache_rebalance_update_consistency")
        assert not result["ok"] and "reader cancelled" in result["error"],result
    child=multiprocessing.get_context("fork").Process(target=reader)
    child.start()
    try:
        wait(original_path("ready").exists,4)
        frozen=call("freeze")
        assert frozen["workers"][0]["pid"]==child.pid,frozen
        child.join(4)
        assert child.exitcode==0
        assert call("drain")["ok"]
        assert not call("dd_read_with_verify")["ok"]
    finally:
        if child.is_alive(): child.terminate()
        child.join()
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

func TestReadHoldNeedsTwoMatchingProofs(t *testing.T) {
	t.Setenv("DINGOFS_FAULT_VERIFY_RECOVERY", "1")
	for _, failure := range []string{"", "different", "unrecovered", "unknown", "bad digest"} {
		t.Run(failure, func(t *testing.T) {
			j := &journal{dir: t.TempDir(), HoldReason: "data integrity requires review", Actions: []faultAction{{Status: "recovered"}}, Events: []event{{StepID: "s01", Action: "result", Error: "rewrite: stale_base=True, size=1"}}}
			j.Plan.ID = "TC-FAULT-EXTERNAL-CHAOS-002"
			j.Plan.Steps = []cases.StepDefinition{{ID: "s01"}}
			j.Plan.workflow = &workflow{Steps: []instruction{{Operation: "dfs_cross_client_cache_invalidation", Parameter: attributes{"writer_client": "fs1", "reader_client": "fs2", "size": "1M"}}}}
			if failure == "unknown" {
				j.Events[0].Error = "unexpected data"
			}
			if failure == "unrecovered" {
				j.Actions[0].Status = "active"
			}
			f := flow{j: j, opened: map[string]bool{"fs1": true, "fs2": true}}
			cleaned := 0
			f.remote = func(ctx context.Context, role, op string, a, v attributes) (attributes, error) {
				switch op {
				case "drain":
					return attributes{"mounted": true}, nil
				case "verify_recovered_read":
					digest := strings.Repeat("a", 64)
					r := attributes{"inode": "42", "bytes": float64(1 << 20), "sha256": digest, "expected": digest}
					if role == "fs2" && failure == "different" {
						r["inode"] = "43"
					}
					if failure == "bad digest" {
						r["expected"] = strings.Repeat("b", 64)
					}
					return r, nil
				case "cleanup":
					cleaned++
				}
				return nil, nil
			}
			err := f.drain(context.Background(), false)
			if (err == nil) != (failure == "") || j.ReadRecoveryVerified != (failure == "") || cleaned != map[bool]int{true: 2}[failure == ""] || j.HoldReason == "" {
				t.Fatalf("unexpected release %v %d", err, cleaned)
			}
		})
	}
}

func TestRejectedCreateIdentity(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(probeCleanup + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch
from contextlib import redirect_stdout
import io
with TemporaryDirectory() as tmp:
    token="A"*26
    root=Path(tmp)/".dingofs-test-cross-host"/token/"fault"
    root.mkdir(parents=True)
    b=b"a"*4194304
    (root/"baseline").write_bytes(b)
    def probe(phase, ids):
        out=io.StringIO()
        with patch.object(Path,"read_text",return_value="5 1 2 3 "+tmp), redirect_stdout(out):
            inspect(tmp,5,token,hashlib.sha256(b).hexdigest(),phase,ids)
        return json.loads(out.getvalue())
    before=probe("before",[])
    path=root/"active"
    path.touch()
    current=probe("inspect",before)
    for data,ids in [(b"",before+[0]),(b"x",current)]:
        path.write_bytes(data)
        try: probe("remove",ids)
        except RuntimeError: pass
        else: raise AssertionError("unsafe cleanup")
        assert path.exists()
    path.write_bytes(b"")
    probe("remove",current)
    assert probe("absent",before)==before
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
}
