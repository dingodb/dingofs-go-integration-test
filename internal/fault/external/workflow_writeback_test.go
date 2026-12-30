package external

import (
	"context"
	"maps"
	"os/exec"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
)

func TestWritebackCrashProof(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + string(writebackDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

test = TestCase()
req = dict(run="fixture", id="TC-FAULT-CONSISTENCY-016")
role = "fs1"
old = dict(pid=123, start_ticks=1234)
new = dict(pid=321, start_ticks=1235)
WB_BLOCK = 4096
WB_SIZE = 4 * WB_BLOCK
key = "blocks/1/2/777_0_4096"
other = "blocks/1/2/777_1_4096"

def run_probe(op, m=None):
    return workload(op, {"manifest":m, "timeout":0}, {})["manifest"]

def stage_write(path, data, mode):
    write_file(path, data, mode)
    for i, name in enumerate([key, other]):
        block = directory / "42" / name
        block.parent.mkdir(parents=True, exist_ok=True)
        block.write_bytes(data[i*WB_BLOCK:(i+1)*WB_BLOCK])

with TemporaryDirectory() as temp:
    root = Path(temp)
    base = root / "mount"
    base.mkdir()
    directory = root / "client-data/uuid/stage"
    directory.mkdir(parents=True)
    logs = root / "logs"
    logs.mkdir()
    write_file = write
    check_mount = lambda: None
    running = lambda _: False
    save("client", old)
    with test.assertRaisesRegex(RuntimeError, "no staged"):
        run_probe("prepare_writeback")
    (base / "writeback").unlink()
    write = stage_write
    before = run_probe("prepare_writeback")
    write = write_file
    with patch.dict(globals(), running=lambda _: True):
        with test.assertRaisesRegex(RuntimeError, "exit unverified"):
            run_probe("capture_writeback", before)
    block = directory / "42" / key
    chunk = block.read_bytes()
    block.write_bytes(b"x"*WB_BLOCK)
    with test.assertRaisesRegex(RuntimeError, "unexpected retained"):
        run_probe("capture_writeback", before)
    block.write_bytes(chunk)
    held = run_probe("capture_writeback", before)
    with test.assertRaisesRegex(RuntimeError, "not replaced"):
        run_probe("verify_writeback_replay", held)
    save("client", new)
    line = "async_put_block (fs/%s, 4096) : OK <0.1>\n"
    success = (line % key) + (line % other)
    (logs / "block_access_123_date.log").write_text(success)
    log = logs / "block_access_321_date.log"
    log.write_text(success)
    with test.assertRaisesRegex(RuntimeError, "pending="):
        run_probe("verify_writeback_replay", held)
    block.unlink()
    (directory / "42" / other).unlink()
    save("client", old)
    with test.assertRaisesRegex(RuntimeError, "no matching retained"):
        run_probe("capture_writeback", before)
    save("client", new)
    with test.assertRaisesRegex(RuntimeError, "stage directory changed"):
        run_probe("verify_writeback_replay", dict(held,stage=["other"]))
    for bad in ("", line % key, success.replace("OK", "FAILED"), success.replace(", 4096)", ", 512)")):
        log.write_text(bad)
        with test.assertRaisesRegex(RuntimeError, "missing_PUT"):
            run_probe("verify_writeback_replay", held)
    log.write_text(success)
    proof = run_probe("verify_writeback_replay", held)
    assert proof["pending"] == 0 and proof["uploaded"] == [key, other]
    run_probe("verify_writeback_file", proof)
    role = "fs2"
    conf = root / "client.conf"
    conf.write_text("--enable_cache=true\n")
    with test.assertRaisesRegex(RuntimeError, "reader cache enabled"):
        run_probe("verify_writeback_file", proof)
    conf.write_text("--enable_cache=false\n--enable_stage=false\n--cache_store=none\n--cache_group=\n--fuse_enable_direct_io=true\n")
    run_probe("verify_writeback_file", proof)
    for bad in (b"x"*WB_SIZE, b"x"*(WB_SIZE-1)):
        (base / "writeback").write_bytes(bad)
        with test.assertRaisesRegex(RuntimeError, "wrong recovered"):
            run_probe("verify_writeback_file", proof)
    # Two different replacement processes must account for disjoint parts
    # of the original stage. A stale log cannot discharge a later obligation.
    req["id"] = "TC-FAULT-CONSISTENCY-017"
    role = "fs1"
    held = dict(held, case=req["id"])
    log.write_text("")
    stage_write_copy = payload("writeback", WB_SIZE)
    second = directory / "42" / other
    second.write_bytes(stage_write_copy[WB_BLOCK:2*WB_BLOCK])
    with test.assertRaisesRegex(RuntimeError, "no verified partial"):
        run_probe("wait_writeback_progress", held)
    log.write_text(line % key)
    progress = run_probe("wait_writeback_progress", held)
    assert progress["progress_pending"] == [other] and progress["progress_uploaded"] == [key]
    second.unlink()
    with test.assertRaisesRegex(RuntimeError, "no matching second"):
        run_probe("capture_replay_remainder", progress)
    second.write_bytes(b"x"*WB_BLOCK)
    with test.assertRaisesRegex(RuntimeError, "changed second"):
        run_probe("capture_replay_remainder", progress)
    second.write_bytes(stage_write_copy[WB_BLOCK:2*WB_BLOCK])
    log.write_text(success)
    with test.assertRaisesRegex(RuntimeError, "no unfinished PUT"):
        run_probe("capture_replay_remainder", progress)
    log.write_text(line % key)
    remainder = run_probe("capture_replay_remainder", progress)
    assert remainder["first_completed"] == [key] and list(remainder["second_retained"]) == [other]
    with test.assertRaisesRegex(RuntimeError, "second replay writer"):
        run_probe("verify_writeback_replay", remainder)
    save("client", dict(pid=456, start_ticks=1236))
    second.unlink()
    with test.assertRaisesRegex(RuntimeError, "missing_PUT"):
        run_probe("verify_writeback_replay", remainder)
    (logs / "block_access_456_date.log").write_text(line % other)
    final = run_probe("verify_writeback_replay", remainder)
    assert final["uploaded"] == [other] and final["pending"] == 0
    (base / "writeback").write_bytes(stage_write_copy)
    run_probe("verify_writeback_file", final)
    role = "fs2"
    run_probe("verify_writeback_file", final)

`)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(output))
	}
}

func TestWritebackControllerRequiresHandoff(t *testing.T) {
	c := Case{ID: cases.CrashWritebackID, Plan: cases.CrashManifestPlan, Scene: "managed_client_sigkill", HighRisk: true}
	f := flow{j: &journal{Plan: Plan{Case: c}, dir: t.TempDir()}, c: &client{run: "owner"}, opened: map[string]bool{}}
	m := map[string]any{"case": c.ID, "run": "owner", "sha256": strings.Repeat("a", 64), "length": float64(16 << 20), "writer_pid": float64(123)}
	f.remote = func(_ context.Context, role, op string, a, v attributes) (attributes, error) {
		return attributes{"manifest": maps.Clone(m), "client": role, "digest": m["sha256"]}, nil
	}
	probe := func(op string, ok bool) {
		t.Helper()
		err := f.writebackProbe(t.Context(), "fs1", op, attributes{})
		if (err == nil) != ok {
			t.Fatalf("%s expected success=%t, got %v", op, ok, err)
		}
	}
	probe("prepare_writeback", false)
	if !f.writebackStarted || f.crashEvidence != nil {
		t.Fatal("writeback fence not set before prepare")
	}
	m["before"] = []any{"block"}
	probe("prepare_writeback", true)
	probe("capture_writeback", false)
	m["retained"] = map[string]any{"block": "digest"}
	probe("capture_writeback", true)
	m["uploaded"] = []any{"other"}
	m["pending"] = float64(0)
	probe("verify_writeback_replay", false)
	m["uploaded"] = []any{"block"}
	probe("verify_writeback_replay", true)
	probe("verify_writeback_file", true)
	m["sha256"] = strings.Repeat("b", 64)
	probe("verify_writeback_file", false)
}
