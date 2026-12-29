package external

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const backlogError = "fs1 verify_local_disk_cache_status: StageBacklog: stage blocks not drained: [7, 0]"

func TestStageRecovery(t *testing.T) {
	var workflows map[string]workflow
	if err := json.Unmarshal(workflowJSON, &workflows); err != nil {
		t.Fatal(err)
	}
	hash := sha256.New()
	block := make([]byte, 1<<20)
	for range 64 {
		hash.Write(block)
	}
	digest := fmt.Sprintf("%x", hash.Sum(nil))
	if holdReason(errors.New(stageFailure+backlogError)) != stageHold ||
		holdReason(errors.New(stageFailure+backlogError+"\nother error")) == stageHold ||
		holdReason(errors.New(stageFailure+"fs1 verify_local_disk_cache_status: TimeoutError: condition deadline")) == stageHold {
		t.Fatal("ambiguous failure classification")
	}
	for _, test := range []string{"002", "003", "disabled", "cancelled", "unknown writer", "active fault", "extra host", "wrong environment", "wrong step", "busy", "missing mount", "short", "wrong checksum", "changed mount", "missing blocks", "wrong owner", "pending", "cleanup failed"} {
		t.Run(test, func(t *testing.T) {
			t.Setenv("DINGOFS_FAULT_VERIFY_RECOVERY", "1")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			dir := t.TempDir()
			run := filepath.Base(dir)
			id := "TC-FAULT-CLIENT-CACHE-003"
			if test == "002" {
				id = "TC-FAULT-CLIENT-CACHE-002"
			}
			w := workflows[id]
			key := w.Steps[2].Parameter.str("checksum_key")
			j := &journal{dir: dir, OwnerRunID: run, HoldReason: stageHold,
				Actions: []faultAction{{Status: "recovered", Scene: "client_test_path_hide", Alias: "path", ExecutionID: "fault"}},
				Events: []event{{}, {Action: "result", StepID: "s03", Observations: attributes{"writer_sha256": digest}}, {},
					{Action: "result", StepID: "s04", Check: "s04-verify-local-disk-cache-status", Error: backlogError}}}
			j.Plan.ID = id
			j.Plan.Environment = "env_79_dingofs"
			j.Plan.workflow = &w
			c := &client{root: dir, run: run}
			c.env.ID = j.Plan.Environment
			c.env.Chaos.State = "state"
			c.env.Chaos.Lock = "lock"
			c.invoke = func(_ context.Context, args ...string) ([]byte, error) {
				if args[0] != "list-executions" {
					t.Fatal(args)
				}
				if test == "pending" {
					return []byte(`CHAOS_RESULT={"status":"ok","count":1,"executions":[{"status":"active"}]}`), nil
				}
				return []byte(`CHAOS_RESULT={"status":"ok","count":0,"executions":[]}`), nil
			}
			f := flow{j: j, c: c, opened: map[string]bool{"fs1": true}, restoring: true, checks: map[string]string{key: digest}}
			marker := dir
			switch test {
			case "disabled":
				t.Setenv("DINGOFS_FAULT_VERIFY_RECOVERY", "0")
			case "cancelled":
				cancel()
			case "unknown writer":
				delete(f.checks, key)
			case "active fault":
				j.Actions[0].Status = "active"
			case "extra host":
				f.opened["fs2"] = true
			case "wrong environment":
				j.Plan.Environment = "other"
			case "wrong step":
				j.Events[3].StepID = "s05"
			case "wrong owner":
				marker = filepath.Join(dir, "other")
			}
			if err := os.WriteFile(c.marker(), []byte(marker), 0600); err != nil {
				t.Fatal(err)
			}
			cleaned := false
			f.remote = func(ctx context.Context, r, op string, a, v attributes) (attributes, error) {
				switch op {
				case "freeze":
					return attributes{"ok": true, "mount_id": "42", "workers": []any{}}, nil
				case "drain":
					if test == "busy" {
						return nil, errors.New("uncertain writer")
					}
					return attributes{"ok": true, "mounted": test != "missing mount"}, nil
				case "archive_stage":
					if a["expected"] != digest {
						t.Fatal("missing writer digest")
					}
					cmd := exec.CommandContext(ctx, "python3", "-B", "-c", `
import sys,json
test,owner,digest=sys.argv[1:]
for i in range(63 if test=="short" else 64):
    sys.stdout.buffer.write((b"x" if test=="wrong checksum" else b"\0")*(1<<20))
print(json.dumps(dict(ok=True,owner=owner,sha256=digest,bytes=64<<20,
    mount_id="99" if test=="changed mount" else "42",counts=[7,0],
    staged=[list(range(6 if test=="missing blocks" else 7)),[]])))
`, test, run, digest)
					return f.receiveStage(cmd, digest)
				case "cleanup":
					cleaned = true
					info, err := os.Stat(filepath.Join(dir, "stage.bin"))
					if err != nil || info.Size() != stageSize || info.Mode().Perm() != 0600 || j.StageArchiveSHA256 != digest ||
						a["stage_sha256"] != digest || a["remove_data"] != true || a["explicit"] != false {
						t.Fatal("unsafe cleanup", err, a)
					}
					if test == "cleanup failed" {
						return nil, errors.New("cleanup failed")
					}
					return attributes{"ok": true}, nil
				}
				t.Fatal(op)
				return nil, nil
			}
			if err := f.freeze(ctx); err != nil {
				t.Fatal(err)
			}
			err := f.drain(ctx, false)
			success := test == "002" || test == "003"
			if (err == nil) != success || cleaned != (success || test == "cleanup failed") {
				t.Fatalf("cleanup=%v error=%v", cleaned, err)
			}
			if leftover, _ := filepath.Glob(filepath.Join(dir, ".stage-*")); len(leftover) != 0 {
				t.Fatal(leftover)
			}
		})
	}
}

func TestStageHostGuard(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch
def rejects(fn, message):
    try: fn()
    except RuntimeError as e: assert message in str(e), str(e)
    else: raise AssertionError("expected " + message)

with TemporaryDirectory() as tmp:
    root=Path(tmp)
    req=dict(id=STAGE_CASES[1],run="A"*26,restoring=False)
    node=dict(Host="local",ClientPort=1)
    role="fs1"
    disk=root/"mount"
    disk.mkdir()
    mount_id="42"
    mounted=lambda:mount_id
    (root/"logs").mkdir()
    warning=root/"logs/dingo-client.warn.log.1"
    warning.write_text("private Fail to upload stage BlockHandle{fs_id=1 id=100 index=9 size=4194304} that is already gone: NotFound: block not cached")
    assert snapshot()["diagnostics"][warning.name]==["stage block already gone index=9"]
    check_mount=lambda:None
    sudo=lambda *a:str(root/"disk.img")
    run=lambda *a:"/dev/loop9"
    save("disk",dict(dm="",mount=str(disk),image=str(root/"disk.img"),loop="/dev/loop9"))
    assert not read_only("verify_local_disk_cache_status",{})
    with patch.dict(req,id="TC-FAULT-CLIENT-CACHE-001"):
        assert not read_only("verify_local_disk_cache_status",{})
        (root/"client.conf").write_text("--enable_stage=false\n--vfs_data_writeback=false\n")
        assert read_only("verify_local_disk_cache_status",{})
        assert read_only("verify_client_endpoint_connection",{})
        assert not read_only("fault_path_loss_during_write",{})
        def probe_timeout(*_):
            raise TimeoutError("condition deadline")
        with patch.dict(globals(), dispatch=probe_timeout):
            try: guarded_dispatch("verify_local_disk_cache_status",{}, {})
            except TimeoutError: pass
            else: raise AssertionError("lost original failure")
            assert not list(root.glob("uncertain-*"))
        (root/"client.conf").write_text("--enable_stage=true\n--vfs_data_writeback=false\n")
        assert not read_only("verify_cache_member",{})
    workload=lambda *args:{}
    guarded_dispatch("fault_path_loss_during_write",{}, {})
    assert (root/"stage-hold").exists()
    # The live /vars endpoint returns prefixed names and CRLF, including
    # the final line. Exercise both clients' common stage parser.
    zero="dingofs_disk_cache_0_stage_blocks : 0"
    one="dingofs_disk_cache_1_stage_blocks : 0"
    def parse(text):
        with patch.dict(globals(),metrics=lambda *_:text):
            return stage_counts()
    for end in ("\r\n","\n"):
        assert parse(zero+end+one+end)==[0,0]
        assert parse(one+end+"dingofs_disk_cache_0_stage_blocks : 7"+end)==[7,0]
        assert parse(one+end+zero)==[0,0]
        for bad in (zero, zero+end+one+end+one, zero+end+one+"x", zero+end+one.replace("1_", "2_")):
            rejects(lambda:parse(bad+end),"missing or ambiguous stage counters")
    counters=[7,0]
    def metrics(host,port,pattern):
        if pattern=="*stage_blocks*":
            return "".join(f"dingofs_disk_cache_{i}_stage_blocks : {v}\r\n" for i,v in enumerate(counters))
        return "\n".join(f'disk_cache_{i}_running_status : "UP"' for i in range(2))
    args=dict(expected_count=2,up_indexes=[0,1],timeout=0)
    try: guarded_dispatch("verify_local_disk_cache_status",args,{})
    except StageBacklog: pass
    else: raise AssertionError("backlog missed")
    assert load("stage-hold")["counts"]==[7,0] and not list(root.glob("uncertain-*"))
    req["restoring"]=True
    (root/"draining").touch()
    cleanup=lambda remove:None
    clean=lambda:guarded_dispatch("cleanup",dict(remove_data=True),{})
    rejects(clean,"stage evidence required")
    with patch("os.path.ismount",return_value=True):
        assert stage_identity()==[7,0]
        mount_id="43"
        rejects(stage_identity,"stage mount changed")
        mount_id="42"
        counters=[8,0]
        rejects(stage_identity,"new stage writes")
        counters=[7]
        rejects(stage_identity,"missing or ambiguous")
        counters=[7,0]
        ns=str(uuid.uuid4())
        for i in range(2):
            path=disk/f"data{i}"/ns
            path.mkdir(parents=True)
            (path/".lock").write_text(str(uuid.uuid4()))
        cache=disk/"data0"/ns/"cache/blocks/1/11"
        stage=disk/"data0"/ns/"stage/123/blocks/1/11"
        cache.mkdir(parents=True)
        stage.mkdir(parents=True)
        digest=hashlib.sha256()
        for i in range(16):
            block=b"".join(payload(i*4+k,1<<20) for k in range(4))
            digest.update(block)
            path=cache/f"111_{i}_4194304"
            path.write_bytes(block)
            if i<10: os.link(path,stage/path.name)
        verify=lambda:guarded_dispatch("cleanup",dict(remove_data=True,stage_sha256=digest.hexdigest()),{})
        verify()
        with path.open("r+b") as stream: stream.write(b"bad")
        rejects(verify,"content mismatch")
        path.unlink()
        rejects(verify,"incomplete")
        path.symlink_to(root)
        rejects(verify,"unsafe cache path")
    (root/"uncertain-123").touch()
    rejects(clean,"completion unknown")
    guarded_dispatch("cleanup",dict(remove_data=True,explicit=True),{})
    (root/"uncertain-123").unlink()
    (root/"draining").unlink()
    req["restoring"]=False
    counters=[0,0]
    guarded_dispatch("verify_local_disk_cache_status",args,{})
    assert not (root/"stage-hold").exists()
    guarded_dispatch("fault_path_loss_during_write",{}, {})
    with patch.dict(globals(), stage_counts=probe_timeout):
        try: guarded_dispatch("verify_local_disk_cache_status",args,{})
        except StageBacklog: raise AssertionError("HTTP timeout mistaken for backlog")
        except TimeoutError: pass
        else: raise AssertionError("missed HTTP timeout")
        assert (root/"stage-hold").exists() and list(root.glob("uncertain-*"))
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}
