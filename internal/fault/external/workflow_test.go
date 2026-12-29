package external

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEmbeddedWorkflowCatalog(t *testing.T) {
	_, cases, err := (Selection{Suite: suiteDir + "all.yaml"}).Select()
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]workflow
	if err = json.Unmarshal(workflowJSON, &data); err != nil || len(data) != 84 {
		t.Fatal(err, len(data))
	}
	root := t.TempDir()
	env := testEnvironment(t)
	var plans []Plan
	files := map[string]string{}
	seen := map[string]bool{}
	for _, c := range cases {
		if c.Reference == nil {
			continue
		}
		plans = append(plans, Plan{Case: c, env: env})
		w := data[c.ID]
		for _, b := range workflowBindings(&w) {
			if seen[b] {
				continue
			}
			seen[b] = true
			path, scene, _ := strings.Cut(b, "#")
			if files[path] == "" {
				files[path] = "plan:\n"
			}
			files[path] += "- scene: {name: " + scene + "}\n"
		}
	}
	for path, body := range files {
		full := filepath.Join(root, path)
		if err = os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(full, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err = prepareWorkflows(plans, root); err != nil {
		t.Fatal(err)
	}
	blocked, bound, steps, runnable := 0, 0, 0, 0
	for _, p := range plans {
		steps += len(p.workflow.Steps)
		if p.Blocked != "" {
			blocked++
			if (&journal{Plan: p}).runWorkflow(context.Background(), nil, "") == nil {
				t.Fatal(p.ID)
			}
			continue
		}
		runnable += len(p.workflow.Steps)
		if len(p.Workflow.Bindings) > 0 {
			bound++
		}
		if strings.HasSuffix(p.ID, "ALIAS-06") || strings.HasSuffix(p.ID, "ALIAS-07") {
			if !slices.Contains(p.Workflow.Bindings, dingofsPlans+"disconnect_alias.yaml#disconnect_alias") {
				t.Fatal(p.ID)
			}
		}
	}
	if len(plans) != 84 || blocked != 6 || bound != 75 || steps != 1118 || runnable != 1001 {
		t.Fatal(len(plans), blocked, bound, steps, runnable)
	}
	ref := *plans[0].Reference
	ref.SHA256 = "stale"
	plans[0].Reference = &ref
	if prepareWorkflows(plans, root) == nil {
		t.Fatal("accepted drift")
	}
}

func TestWorkflowEvidence(t *testing.T) {
	ctx := context.Background()
	f := flow{j: &journal{}, opened: map[string]bool{}, checks: map[string]string{}}
	response := attributes{}
	f.remote = func(context.Context, string, string, attributes, attributes) (attributes, error) {
		return response, nil
	}
	a := attributes{"filename": "sample"}
	if f.io(ctx, "fs1", "dd_write_with_verify", a, nil) == nil {
		t.Fatal("accepted missing digest")
	}
	response = attributes{"sha256": strings.Repeat("a", 64), "size": float64(8)}
	if err := f.io(ctx, "fs1", "dd_write_with_verify", a, nil); err != nil {
		t.Fatal(err)
	}
	response["sha256"] = strings.Repeat("b", 64)
	if f.io(ctx, "fs2", "dd_read_with_verify", a, nil) == nil {
		t.Fatal("accepted corruption")
	}
	response["size"] = float64(7)
	if err := f.io(ctx, "fs2", "s3_io_verify_error_or_valid_data", a, nil); err == nil || holdReason(err) == "" {
		t.Fatal("missing S3 integrity hold")
	}
	got := f.j.Reads[len(f.j.Reads)-1]
	if got.ExpectedSize != 8 || got.Size != 7 || got.ExpectedSHA256 == got.SHA256 {
		t.Fatal(got)
	}
	response = attributes{}
	if f.io(ctx, "fs2", "s3_io_verify_error_or_valid_data", a, nil) == nil {
		t.Fatal("accepted missing S3 evidence")
	}
	f.j.Actions = []faultAction{{Status: "running"}}
	f.remote = func(context.Context, string, string, attributes, attributes) (attributes, error) {
		t.Fatal("cleaned unresolved resources")
		return nil, nil
	}
	if f.cleanup(ctx) == nil {
		t.Fatal("accepted unresolved restart")
	}
}

func TestWorkflowLocalPOSIX(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from concurrent.futures import ThreadPoolExecutor
from tempfile import TemporaryDirectory
with TemporaryDirectory() as tmp:
    root = base = Path(tmp)
    req = {"run":"offline"}
    p = base / "data"
    out = data_io("dd_write_with_verify", p, {"bs":"4K","count":3}, {})
    assert out["size"] == 12288
    args = {"expected":out["sha256"]}
    assert data_io("dd_read_with_verify",p,args,{}) == out
    p.write_bytes(p.read_bytes()[:-1])
    try:
        data_io("dd_read_with_verify",p,args,{})
    except RuntimeError:
        pass
    else:
        raise AssertionError("truncation accepted")
    args = dict(cohort=["fs1","fs2"], token="race", attempts_per_client=3, timeout=10)
    import types
    def actor(name):
        fn = types.FunctionType(multi.__code__,dict(globals(),role=name))
        fn("dfs_exclusive_create_mkdir_atomicity",args,base,p)
    with ThreadPoolExecutor(2) as pool:
        list(pool.map(actor,args["cohort"]))
    from unittest.mock import patch
    pending = base / "data.pending"
    pending.touch()
    with patch.object(Path, "open", side_effect=FileExistsError()) as opening:
        try:
            publish(p, b"strict")
        except FileExistsError:
            pass
        else:
            raise AssertionError("unexpected retry")
        publish(p, b"recovered", 1)
        assert opening.call_count == 2
    assert p.read_bytes() == b"recovered"
    pending.write_bytes(b"unexpected")
    with patch.object(Path, "open", side_effect=FileExistsError()):
        try:
            publish(p, b"bad", 1)
        except RuntimeError as e:
            assert "unexpected pending" in str(e)
        else:
            raise AssertionError("nonempty staging file overwritten")
    assert pending.read_bytes() == b"unexpected"
    assert p.read_bytes() == b"recovered"
    def start_draining(*args):
        (root/"draining").touch()
    (base/".sync-rename").mkdir()
    (base/".sync-rename"/"readyfs1").touch()
    fn = types.FunctionType(multi.__code__,dict(globals(),role="fs2",marker=start_draining))
    try:
        fn("dfs_rename_atomicity",dict(args,token="rename"),base,p)
    except RuntimeError as e:
        assert "reader cancelled" in str(e)
    else:
        raise AssertionError("reader continued after cleanup")
    (root/"draining").touch()
    args["token"] = "stopped"
    try:
        actor("fs1")
    except RuntimeError as e:
        assert "barrier cancelled" in str(e)
    else:
        raise AssertionError("waiting for a failed peer")
`)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
}

func TestRestartGatesDoNotPollFuse(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
import types
from tempfile import TemporaryDirectory
from concurrent.futures import ThreadPoolExecutor
from unittest.mock import patch

with TemporaryDirectory() as tmp:
    req = dict(run="test")
    assert metadata_errors("lookup (12/private): IOError: payload\ngetattr (12): OK") == ["lookup IOError"]
    assert metadata_errors("lookup (123/secret): Internal (errno:10029)") == ["lookup Internal (errno:10029)"]
    work = Path(tmp)
    args = dict(cohort=["fs1","fs2"], leader="fs1", local_restart_gate=True,
                barrier="1234", token="token", timeout=8, iterations=2,
                payload_size="4K", reader_seconds=0, file_count=4)
    for op in ("dfs_rename_atomicity",
               "fault_mds_restart_during_rename_overwrite_atomicity",
               "fault_mds_restart_during_large_dir_readdir_stat",
               "fault_mds_restart_during_negative_dentry_rename_publish"):
        directory = work / op
        directory.mkdir()
        params = dict(args)
        publications = []
        if op.endswith("negative_dentry_rename_publish"):
            params["publish_gate"] = "1234-publish"
        def counted_publish(path, data):
            publications.append(data)
            publish(path, data)
        def run_worker(name):
            local = directory / name
            local.mkdir()
            env = dict(globals(), role=name, root=local, req=dict(run="test"))
            if "publish_gate" in params:
                env["publish"] = counted_publish
            env["marker"] = types.FunctionType(marker.__code__, env)
            fn = types.FunctionType(multi.__code__, env)
            fn(op,params,directory,directory/"data")
        original = Path.exists
        def checked(path):
            if path.name in ("complete","released"):
                raise OSError(5,"FUSE unavailable for coordination")
            return original(path)
        with patch.object(Path,"exists",checked), ThreadPoolExecutor(2) as pool:
            jobs = [pool.submit(run_worker,name) for name in args["cohort"]]
            wait(lambda: all((directory/name/"1234").exists() for name in args["cohort"]), 4)
            assert not any(job.done() for job in jobs)
            if "publish_gate" in params:
                assert not publications and not (directory/"data").exists()
                (directory/"fs1"/"1234-publish.release").touch()
                wait(lambda: (directory/"data").exists(), 4)
                assert not any(job.done() for job in jobs)
            for name in args["cohort"]:
                (directory/name/"1234.release").touch()
            for job in jobs:
                job.result()
            if "publish_gate" in params:
                assert publications == [b"v2"]
`)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
}
