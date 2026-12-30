package external

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
)

func TestCrashManifestContracts(t *testing.T) {
	for _, tc := range []struct{ name, id string }{
		{"data-integrity", cases.CrashFilesID}, {"data-integrity", cases.CrashWritebackID}, {"data-integrity", cases.CrashReplayID}, {"metadata", cases.CrashMetadataID},
	} {
		_, items, err := (Selection{Suite: suiteDir + tc.name + ".yaml", IDs: []string{tc.id}}).Select()
		if err != nil || len(items) != 1 {
			t.Fatal(tc.id, err)
		}
		p := Plan{Case: items[0], root: t.TempDir()}
		file := filepath.Join(p.root, p.Plan)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("plan: [{scene: {name: managed_client_sigkill}}]"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := p.prepareCrashManifest(); err != nil {
			t.Fatal(err)
		}
		if !p.runtimeTarget() || !p.HighRisk || !slices.Equal(p.Workflow.Bindings, []string{cases.CrashManifestPlan + "#managed_client_sigkill"}) {
			t.Fatal(p)
		}
		steps := p.workflow.Steps
		if tc.id == cases.CrashReplayID {
			if len(steps) != 17 || steps[2].Operation != "kill_client" || steps[8].Operation != "kill_client" || steps[7].Operation != "wait_writeback_progress" || steps[10].Operation != "capture_replay_remainder" {
				t.Fatal("invalid second fault gate")
			}
		}
		if tc.id == cases.CrashWritebackID {
			writer := steps[0].Parameter.obj("override_args")
			cold := steps[6].Parameter.obj("override_args")
			if len(steps) != 11 || writer["--enable_stage"] != true || writer["--vfs_data_writeback"] != true ||
				cold["--enable_cache"] != false || cold["--cache_store"] != "none" || steps[6].Parameter["cleanup_cache_dirs"] != nil {
				t.Fatal("incorrect writer cache or reader configuration")
			}
		}
		if roles(steps[len(steps)-3].Parameter)[0] != "fs2" || roles(steps[len(steps)-2].Parameter)[0] != "fs1" {
			t.Fatal("wrong reader order")
		}
		p.HighRisk = false
		if p.prepareCrashManifest() == nil || p.runtimeTarget() {
			t.Fatal("unsafe target")
		}
	}
}

func TestCrashEvidenceRequiresBothReaders(t *testing.T) {
	j := &journal{Plan: Plan{Case: Case{ID: cases.CrashFilesID}}, dir: t.TempDir()}
	f := flow{j: j, c: &client{run: "owner"}, checks: map[string]string{}, opened: map[string]bool{}}
	if f.saveCrashManifest(attributes{}) == nil {
		t.Fatal("accepted empty response")
	}
	m := map[string]any{"case": j.Plan.ID, "run": "owner", "confirmed": float64(16)}
	if err := f.saveCrashManifest(attributes{"manifest": m}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(j.dir, "crash-manifest.json")); err != nil {
		t.Fatal(err)
	}
	f.remote = func(_ context.Context, role, op string, a, v attributes) (attributes, error) {
		if op != "verify_crash_manifest" || a["manifest"].(attributes).str("run") != "owner" {
			t.Fatal(a)
		}
		return attributes{"digest": strings.Repeat(role[2:], 64), "confirmed": float64(16)}, nil
	}
	if err := f.verifyCrashManifest(t.Context(), "fs2"); err != nil {
		t.Fatal(err)
	}
	if err := f.verifyCrashManifest(t.Context(), "fs1"); err == nil {
		t.Fatal("disagreement accepted")
	}
}

func TestCrashManifestRecovery(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + string(crashDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

test = TestCase()
role = "fs1"
original = crash_mutate

def fixture(metadata, stop, applied, *, err=errno.ENOTCONN, alive=False, drop_record=False):
    global req, base, root
    tmp = TemporaryDirectory()
    root = Path(tmp.name)
    base = root / "mount"
    base.mkdir()
    req = dict(run="fixture", id="TC-FAULT-DUR-META-01" if metadata else "TC-FAULT-CONSISTENCY-015")
    def mutation(folder, i, mode):
        if i != stop or applied:
            original(folder, i, mode)
        if i == stop:
            if drop_record:
                journal = root / "confirmed.jsonl"
                journal.write_bytes(b"".join(journal.read_bytes().splitlines(keepends=True)[:-1]))
            raise OSError(err, "simulated interruption")
    with patch.dict(globals(), crash_mutate=mutation, running=lambda _: alive,
                    load=lambda _: {}, check_mount=lambda: None), patch("time.sleep"):
        m = workload("kill_client_during_write", dict(barrier="hit",leader=role), {})["manifest"]
        assert (root / "hit").exists()
        lines = (root / "confirmed.jsonl").read_text().splitlines()
        assert [json.loads(line) for line in lines[1:]] == m["records"]
        assert m["confirmed"] == stop and len(lines) == stop + 1
        res = workload("verify_crash_manifest", {"manifest":m}, {})
        outcomes = ("not_applied", "applied") if metadata else ("absent", "visible")
        assert res["pending_result"] == outcomes[applied]
    return tmp, m, base / "stream"

for stop in range(16, 24):
    for applied in (False, True):
        tmp,m,folder=fixture(True,stop,applied)
        with tmp:
            (folder / "temp-0").touch()
            with test.assertRaises(RuntimeError): verify_crash(m)
            (folder / "temp-0").unlink()
            target=folder / "target-0"
            target.unlink()
            os.link(folder / "old", target)
            with test.assertRaises(RuntimeError): verify_crash(m)

for applied in (False,True):
    tmp,m,folder=fixture(False,16,applied)
    with tmp:
        with test.assertRaises(RuntimeError): verify_crash(dict(m,run="wrong"))
        with test.assertRaises(RuntimeError): verify_crash(dict(m,records=m["records"][:-1]))
        path=folder / "file-1"
        for bad in (b"x"*4096, b"x"*4000):
            path.write_bytes(bad)
            with test.assertRaises(RuntimeError): verify_crash(m)
        path.unlink()
        with test.assertRaises(RuntimeError): verify_crash(m)

with test.assertRaises(OSError): fixture(False, 3, False)
with test.assertRaises(OSError): fixture(False, 16, False, err=errno.EIO, alive=True)
with test.assertRaisesRegex(RuntimeError, "incomplete crash journal"):
    fixture(True, 16, False, drop_record=True)
with patch.dict(globals(), CRASH_LIMIT=16):
    with test.assertRaisesRegex(RuntimeError, "completed before"): fixture(False, 17, False)
with TemporaryDirectory() as tmp:
    req = dict(run="mds", id="TC-FAULT-DUR-META-02")
    root = Path(tmp)
    base = root / "mount"
    base.mkdir()
    role = "fs2"
    check_mount = lambda: None
    running = lambda _: True
    load = lambda _: {}
    def signal_active(folder, i, mode):
        original(folder, i, mode)
        if i == 16:
            assert (root / "gate").exists()
            (root / "gate.release").touch()
    crash_mutate = signal_active
    with patch("time.sleep"):
        m = workload("kill_mds_during_metadata", dict(barrier="gate", leader=role), {})["manifest"]
    assert m["active_from"] == 17 and m["confirmed"] == 25 and m["pending"] is None
    assert verify_crash(m)["pending_result"] == "none"
    with test.assertRaises(RuntimeError): verify_crash(dict(m, active_from=18))
    # No unconfirmed mutation is permitted, even when it would be the next legal operation.
    original(base / "stream", 25, True)
    with test.assertRaises(RuntimeError): verify_crash(m)

`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

func TestMDSCrashContract(t *testing.T) {
	_, items, err := (Selection{Suite: suiteDir + "metadata.yaml", IDs: []string{cases.CrashMDSID}}).Select()
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	p := Plan{Case: items[0], root: t.TempDir()}
	path := filepath.Join(p.root, p.Plan)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("plan: [{scene: {name: "+cases.CrashMDSScene+"}}]"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := p.prepareCrashManifest(); err != nil {
		t.Fatal(err)
	}
	if p.runtimeTarget() || !p.HighRisk || !slices.Equal(p.Workflow.Bindings, []string{cases.MetadataFaultPlan + "#" + cases.CrashMDSScene}) {
		t.Fatal("wrong MDS target")
	}
	steps := p.workflow.Steps
	if len(steps) != 10 || roles(steps[1].Parameter)[0] != "fs2" || roles(steps[7].Parameter)[0] != "fs3" || steps[2].Operation != "chaos_status" || steps[3].Operation != "chaos_recover" || steps[4].Parameter.number("consecutive_successes", 0) != 3 {
		t.Fatal("invalid MDS recovery or reader order")
	}
	p.Scene = "metadata_host40_single_store_sigkill"
	if p.prepareCrashManifest() == nil {
		t.Fatal("accepted wrong MDS target")
	}
}
