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
`)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
}
