package external

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestRemountControlPlan(t *testing.T) {
	for _, sel := range []Selection{
		{RemountControl: true, IDs: []string{directoryRestartID}},
		{WorkflowGo: true, RemountControl: true, IDs: []string{"TC-FAULT-DUR-DIR-01-EXT"}},
		{WorkflowGo: true, RemountControl: true, Suite: suiteDir + "all.yaml"},
		{WorkflowGo: true, RemountControl: true, IDs: []string{directoryRestartID, "TC-FAULT-CONSISTENCY-009"}},
	} {
		if _, _, err := sel.Select(); err == nil {
			t.Fatal("accepted invalid control", sel)
		}
	}
	sel := Selection{RemountControl: true, WorkflowGo: true, IDs: []string{directoryRestartID}}
	_, items, err := sel.Select()
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	plans := []Plan{{Case: items[0], env: testEnvironment(t)}}
	if err := prepareWorkflowPlans(plans, t.TempDir(), sel); err != nil {
		t.Fatal(err)
	}
	p := plans[0]
	if p.Scene != "directory-remount-control" || len(p.Workflow.Bindings) != 0 || p.ContractDigest == items[0].ContractDigest || items[0].Steps[3].Operation != "restart_mds" {
		t.Fatalf("incorrect control plan %+v", p)
	}
	var calls []string
	f := flow{fixtures: map[string]attributes{}, opened: map[string]bool{}}
	f.remote = func(_ context.Context, r, op string, a, v attributes) (attributes, error) {
		calls = append(calls, r+"/"+op)
		if op == "stop_and_umount_clients" && (a["require_live"] != true || a["remove_data"] != nil) {
			t.Error("unsafe control unmount", a)
		}
		return attributes{}, nil
	}
	for i := 3; i <= 4; i++ {
		s := p.workflow.Steps[i]
		if p.Steps[i].Operation != s.Operation {
			t.Fatal("ledger differs from workflow")
		}
		if err := f.step(t.Context(), s); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(calls, []string{"fs1/stop_and_umount_clients", "fs2/stop_and_umount_clients", "fs1/mount_clients", "fs2/mount_clients"}) {
		t.Fatal(calls)
	}
}

func TestNamespaceRecoveryBoundary(t *testing.T) {
	f := flow{opened: map[string]bool{}, checks: map[string]string{}}
	var calls []string
	digest := strings.Repeat("a", 64)
	f.remote = func(_ context.Context, r, op string, a, v attributes) (attributes, error) {
		calls = append(calls, r+"/"+op+"/"+a.str("action"))
		if op == "dfs_kill9_namespace_recovery" {
			return attributes{}, nil
		}
		if a.str("scenario_root") != "ns/durability" {
			t.Errorf("wrong probe root %v", a)
		}
		return attributes{"directory_digest": digest, "zero_tail": true,
			"directory_attributes": map[string]any{"final": map[string]any{"inode": "1152921504606846977"}}}, nil
	}
	run := func(r, phase string) error {
		return f.step(t.Context(), instruction{Operation: "dfs_kill9_namespace_recovery", Parameter: attributes{"phase": phase, "client": r, "scenario_root": "ns"}})
	}
	if err := run("fs1", "prepare"); err != nil {
		t.Fatal(err)
	}
	if err := run("fs2", "verify"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(calls, []string{"fs1/dfs_kill9_namespace_recovery/", "fs1/dur_dir_fsync_boundary/prepare", "fs2/dfs_kill9_namespace_recovery/", "fs2/dur_dir_fsync_boundary/verify", "fs2/dur_dir_fsync_boundary/reextend"}) {
		t.Fatal(calls)
	}
	if f.observations["fs2"].(attributes)["zero_tail"] != true {
		t.Fatal("missing zero-tail evidence")
	}
	digest = strings.Repeat("b", 64)
	if run("fs2", "verify") == nil || len(calls) != 7 {
		t.Fatal("changed baseline accepted or extension attempted", calls)
	}
	evidence := f.observations["fs2"].(attributes)
	details := evidence["directory_attributes"].(attributes)
	if details.obj("final").str("inode") != "1152921504606846977" || evidence["zero_tail"] != nil {
		t.Fatal("missing or invalid mismatch diagnostics", evidence)
	}
}

func TestRecoveryXattrsAndRenameIdentity(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch
from unittest import TestCase
case = TestCase()
req = {"run":"offline"}
with TemporaryDirectory() as tmp:
    a = {"action":"prepare", "seed":42, "payload_size":256}
    def copy_replace(src, dst):
        dst.write_bytes(src.read_bytes())
        src.unlink()
    with patch.object(Path, "rename", copy_replace):
        with case.assertRaisesRegex(RuntimeError, "rename changed source identity"):
            directory_boundary(a, Path(tmp)/"bad")
    folder = Path(tmp)/"good"
    before = directory_boundary(a, folder)
    a["action"] = "verify"
    path = folder/"retained"
    details = before["directory_attributes"]["retained"]
    assert details["inode"] == str(path.stat().st_ino)
    assert details["mtime_ns"] == str(path.stat().st_mtime_ns)
    with patch.object(os, "setxattr", side_effect=AssertionError("repair during verify")), patch.object(os, "removexattr", side_effect=AssertionError("repair during verify")):
        assert directory_boundary(a, folder) == before
    for key, value in [("user.dur_keep", None), ("user.dur_update", b"old"),
                       ("user.dur_added", None), ("user.dur_removed", b"obsolete"),
                       ("user.dur_extra", b"x")]:
        old = os.getxattr(path,key) if key in os.listxattr(path) else None
        if value is None: os.removexattr(path,key)
        else: os.setxattr(path,key,value)
        with case.assertRaises(RuntimeError): directory_boundary(a,folder)
        if old is None: os.removexattr(path,key)
        else: os.setxattr(path,key,old)
    get = os.getxattr
    def bad_get(path,key):
        if key == "user.dur_removed": raise OSError(errno.EIO,"injected")
        return get(path,key)
    with patch.object(os, "getxattr",bad_get):
        with case.assertRaises(OSError) as result: directory_boundary(a,folder)
        assert result.exception.errno==errno.EIO
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
