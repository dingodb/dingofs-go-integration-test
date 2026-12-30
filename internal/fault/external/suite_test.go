package external

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/fault"
	"dingofs-test/internal/report"
)

const (
	suiteDir  = "../../../configs/specials/fault/suites/"
	suitePath = suiteDir + "native.yaml"
)

func TestFaultDedicatedSuites(t *testing.T) {
	allName, all, err := (Selection{Suite: suiteDir + "all.yaml"}).Select()
	if err != nil || allName != "env79-fault-all" || len(all) != len(AllCases()) {
		t.Fatalf("invalid full inventory %q (%d cases): %v", allName, len(all), err)
	}
	for name, count := range map[string]int{
		"smoke": 1, "regression": 28, "cache": 23, "mds": 28, "metadata": 20,
		"network": 19, "store": 5, "coordinator": 3, "s3": 32,
	} {
		t.Run(name, func(t *testing.T) {
			got, selected, err := (Selection{Suite: suiteDir + name + ".yaml"}).Select()
			if err != nil || got != "env79-fault-"+name || len(selected) != count {
				t.Fatalf("%s: got %d cases, want %d: %v", got, len(selected), count, err)
			}
			for _, c := range selected {
				if c.machineRestart() || slices.Contains(c.Tags, "metadata-tikv") || c.Reference != nil && c.Reference.Mode != "reference" {
					t.Errorf("excluded env79 case %s", c.ID)
				}
			}
			if name == "smoke" || name == "regression" {
				_, want, err := (Selection{Suite: suiteDir + "all.yaml", RunLevel: name}).Select()
				if err != nil || !slices.EqualFunc(selected, want, func(a, b Case) bool { return a.ID == b.ID }) {
					t.Fatalf("suite differs from run_level %s: %v", name, err)
				}
			}
		})
	}
}

func TestDingoStoreIgnoresTiKVFaults(t *testing.T) {
	e := testEnvironment(t)
	s := Selection{Suite: suiteDir + "all.yaml"}
	_, selected, err := s.selectForEnvironment(e)
	if err != nil || len(selected) != 108 {
		t.Fatalf("DingoStore plan: %d cases, %v", len(selected), err)
	}
	for _, c := range selected {
		if slices.Contains(c.Tags, "metadata-tikv") {
			t.Fatalf("TiKV case in DingoStore plan: %s", c.ID)
		}
	}
	s.IDs = []string{"TC-FAULT-TIKV-FAULT-01", "TC-FAULT-TIKV-FAULT-02", "TC-FAULT-TIKV-FAULT-03", "TC-FAULT-TIKV-FAULT-05"}
	if _, err := s.Preview(t.Context(), inventoryPath, ""); err == nil || !strings.Contains(err.Error(), "not applicable") {
		t.Fatalf("expected TiKV-only selection to stop before tool validation, got %v", err)
	}
	s.IDs = append(s.IDs, "TC-FAULT-DUR-NODE-01", "TC-FAULT-BACKEND-FAULT-03")
	_, selected, err = s.selectForEnvironment(e)
	if err != nil || len(selected) != 2 || selected[0].ID != "TC-FAULT-BACKEND-FAULT-03" || selected[1].ID != "TC-FAULT-DUR-NODE-01" {
		t.Fatalf("expected both restricted DingoStore cases, got %d, %v", len(selected), err)
	}
}

func TestTiKVSelectionExcludesDingoStore(t *testing.T) {
	e, err := readEnvironment(tikvInventory)
	if err != nil {
		t.Fatal(err)
	}
	s := Selection{Suite: suiteDir + "all.yaml"}
	_, selected, err := s.selectForEnvironment(e)
	if err != nil || len(selected) != 4 {
		t.Fatalf("TiKV selection: %d cases, %v", len(selected), err)
	}
	var disabled int
	for _, c := range selected {
		if !slices.Contains(c.Tags, "metadata-tikv") || c.Reference == nil || c.Reference.ChaosProfile != "tikv_fault" {
			t.Fatalf("unexpected TiKV case: %s", c.ID)
		}
		if c.Reference.Mode == "validation" {
			disabled++
		}
	}
	if disabled != 2 {
		t.Fatalf("expected two validation-only cases, got %d", disabled)
	}
	s.IDs = []string{"TC-FAULT-EXTERNAL-CHAOS-039"}
	if _, _, err := s.selectForEnvironment(e); err == nil || !strings.Contains(err.Error(), "not applicable") {
		t.Fatalf("expected DingoStore-only selection to be rejected, got %v", err)
	}
}

func TestFaultSuiteSelection(t *testing.T) {
	all := Cases()
	name, items, err := (Selection{Suite: suitePath}).Select()
	if err != nil || name != "env79-external-chaos" || len(items) != len(all) {
		t.Fatal(items, err)
	}
	_, items, err = (Selection{Suite: suitePath, Category: "network", RunLevel: "regression", IDs: []string{all[2].ID, all[1].ID}}).Select()
	if err != nil || len(items) != 2 || items[0].ID != all[1].ID || items[1].ID != all[2].ID {
		t.Fatal(items, err)
	}
	for _, sel := range []Selection{{Category: "unknown"}, {Suite: suitePath, RunLevel: "smoke"}, {IDs: []string{all[0].ID, all[0].ID}}, {IDs: []string{"unknown"}}, {Category: "network", IDs: []string{all[0].ID}}} {
		if _, _, err := sel.Select(); err == nil {
			t.Fatal("accepted invalid selection", sel)
		}
	}
	file := filepath.Join(t.TempDir(), "suite.yaml")
	raw, err := os.ReadFile(suitePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{"  - unknown\n", "  - " + all[0].ID + "\n", "allow_high_risk: true\n", "---\nname: next\n"} {
		if err = os.WriteFile(file, append(raw, change...), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err = (Selection{Suite: file, Category: "network"}).Select(); err == nil {
			t.Fatal("accepted invalid suite", change)
		}
	}
	c := testClient(t)
	out := t.TempDir()
	if _, err = Run(t.Context(), []Plan{{Case: all[0], root: c.root}, {Case: all[3], root: c.root}}, out, true, false); err == nil {
		t.Fatal("missing batch risk gate")
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Fatal("started before authorizing entire batch")
	}
}

func TestFaultResumeOnlyOriginalExecution(t *testing.T) {
	for _, mode := range []string{"ok", "foreign", "different-id", "ambiguous", "missing-cleanup", "missing-count", "wrong-plan", "lost-id"} {
		t.Run(mode, func(t *testing.T) {
			c := testClient(t)
			p := Plan{Case: c.scenario, Environment: c.env.ID, State: c.env.Chaos.State, Revision: revision, PlanSHA256: "plan", env: c.env, root: c.root}
			dir := filepath.Join(t.TempDir(), c.run)
			for _, path := range []string{dir, filepath.Dir(c.marker())} {
				if err := os.MkdirAll(path, 0700); err != nil {
					t.Fatal(err)
				}
			}
			j, err := p.newJournal(c.run, dir)
			if err != nil {
				t.Fatal(err)
			}
			j.ExecutionID = "owned"
			if mode == "lost-id" {
				j.ExecutionID = ""
			}
			if mode == "wrong-plan" {
				j.Plan.PlanSHA256 = "other"
			}
			if mode != "missing-cleanup" {
				if err = j.record("cleanup", "result", nil); err != nil {
					t.Fatal(err)
				}
			}
			if err = j.save(); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(c.marker(), []byte(dir+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			var actions []string
			c.invoke = func(ctx context.Context, args ...string) ([]byte, error) {
				actions = append(actions, args[0])
				item := execution{ID: "owned", Owner: owner, OwnerRun: c.run, Status: "active", Observed: "active", Scene: c.scenario.Scene}
				var reply any
				switch args[0] {
				case "list-executions":
					if mode == "different-id" {
						item.ID = "other"
					}
					if mode == "foreign" {
						item.Owner = "other"
					}
					items := []execution{item}
					if mode == "ambiguous" {
						items = append(items, item)
					}
					r := map[string]any{"status": "ok", "count": len(items), "executions": items}
					if mode == "missing-count" {
						delete(r, "count")
					}
					reply = r
				case "recover":
					if !slices.Contains(args, "owned") || !slices.Contains(args, c.run) {
						t.Fatal(args)
					}
					item.Status, item.Observed = "recovered", "recovered"
					reply = item
				case "precheck":
					reply = map[string]string{"status": "ok", "scene": c.scenario.Scene}
				default:
					t.Fatal(args)
				}
				b, _ := json.Marshal(reply)
				return append([]byte("CHAOS_RESULT="), b...), nil
			}
			state, err := c.status(t.Context())
			if (err != nil) != (mode == "missing-count") || state.Pending != dir || !slices.Equal(actions, []string{"list-executions"}) {
				t.Fatal(state, err, actions)
			}
			err = c.resume(t.Context(), p)
			success := mode == "ok" || mode == "lost-id"
			if (err == nil) != success || slices.Contains(actions, "recover") != (success || mode == "missing-cleanup") {
				t.Fatal(actions, err)
			}
			if _, err = os.Stat(c.marker()); os.IsNotExist(err) != success {
				t.Fatal("marker", err)
			}
		})
	}
}

func TestFaultReportStepsAndFailedCleanup(t *testing.T) {
	c := testClient(t)
	p := Plan{Case: c.scenario, env: c.env}
	j, err := p.newJournal(c.run, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	j.ExecutionID = "ex-1"
	for _, phase := range []string{"precheck", "inject", "active", "workload", "active", "recover", "verify", "cleanup"} {
		for _, action := range []string{"intent", "result"} {
			var failure error
			if phase == "cleanup" && action == "result" {
				failure = context.Canceled
			}
			if err = j.record(fault.Phase(phase), action, failure); err != nil {
				t.Fatal(err)
			}
		}
	}
	if j.finish(context.Canceled) == nil {
		t.Fatal("reported a pass")
	}
	r := report.Report{RunID: c.run, SchemaVersion: 3}
	j.appendReport(&r, true)
	if r.ExitCode() == 0 || len(r.Cases[0].StepExecutions) != 8 || r.Cases[0].StepExecutions[7].Status != "FAIL" {
		t.Fatal(r)
	}
	html, err := report.RenderHTML(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"ex-1", "校验故障前基线", "恢复外部故障", "active-after", "清理独立客户端", "context canceled"} {
		if !strings.Contains(string(html), word) {
			t.Fatal(word)
		}
	}
}

func TestFaultPrecheckSSHAndInventory(t *testing.T) {
	c := testClient(t)
	file := filepath.Join(c.root, c.env.Chaos.Environment)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("global: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c.env.identity = "/tmp/scoped-key"
	c.env.knownHosts = "/tmp/scoped-hosts"
	t.Setenv("PATH", c.root)
	var members, mds []map[string]any
	for _, n := range c.env.Nodes {
		members = append(members, map[string]any{"member_id": n.Member, "ip": n.Host, "port": n.CachePort, "weight": 100, "state": 1, "group_name": c.env.CacheGroup})
		mds = append(mds, map[string]any{"is_online": true, "location": map[string]any{"host": strings.Split(n.MDS, ":")[0], "port": 6900}})
	}
	raw, _ := json.Marshal(map[string]any{"error": map[string]int{"code": 0}, "result": map[string]any{"members": members, "mdses": mds, "fs_info": map[string]any{"fs_id": 10016, "fs_name": c.env.Filesystem, "extra": map[string]any{"s3_info": map[string]any{"endpoint": c.env.Minio.S3.Endpoint, "bucketname": c.env.Minio.S3.Bucket}}}}})
	t.Setenv("RESPONSE", string(raw))
	if err := os.WriteFile(filepath.Join(c.root, "ssh"), []byte(`#!/bin/sh
case "$*" in
 *"/tmp/scoped-key"*"UserKnownHostsFile=/tmp/scoped-hosts"*"StrictHostKeyChecking=yes"*) ;;
 *) exit 255;;
esac
case "$*" in
 *"test -x "*"curl "*) exit "${STORAGE_RC:-0}";;
 *"mds status"*|*"fs query"*|*"cache member list"*) printf '%s' "$RESPONSE";;
 *) exit 1;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	c.invoke = func(ctx context.Context, args ...string) ([]byte, error) {
		switch args[0] {
		case "list-executions":
			return []byte(`CHAOS_RESULT={"status":"ok","count":0,"executions":[]}`), nil
		case "precheck":
			return []byte(`CHAOS_RESULT={"status":"ok","scene":"` + c.scenario.Scene + `"}`), nil
		default:
			t.Fatal(args)
			return nil, nil
		}
	}
	result, err := c.inspectPlans(t.Context(), []Plan{{Case: Cases()[0]}})
	if err != nil || len(result.Clients) != 3 || len(result.MDS) != 3 || len(result.ChaosReady) != 1 || result.FilesystemID != 10016 || len(result.Cache.Members) != 3 {
		t.Fatal(result, err)
	}
	t.Setenv("STORAGE_RC", "20")
	result, err = c.inspectPlans(t.Context(), []Plan{{Case: Cases()[0]}})
	if err == nil || len(result.StorageReachable) != 0 || len(result.ChaosReady) != 1 {
		t.Fatal(result, err)
	}
	c.env.ClientConfig = "/tmp/conf;exit"
	if err = c.env.probeClient(t.Context(), c.env.Nodes[0]); err == nil {
		t.Fatal("unsafe client path")
	}
}

func TestFaultStorageBinding(t *testing.T) {
	raw, err := os.ReadFile(inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "environment.yaml")
	e, err := load(inventoryPath)
	if err != nil || e.Filesystem != "dingofs-minio-bj-79-auto" || e.Minio.S3.Endpoint != "http://10.220.32.18:9198" || e.Minio.S3.Bucket != "dingofs" {
		t.Fatal("unexpected default MinIO inventory", err)
	}
	for _, test := range []struct {
		fs, endpoint, bucket string
		ok                   bool
	}{
		{"dingofs-main-auto", e.Minio.S3.Endpoint, "dingofs", false},
		{e.Filesystem, "http://other.invalid:9198", "dingofs", false},
		{e.Filesystem, e.Minio.S3.Endpoint, "other", false},
		{e.Filesystem, "http://example.invalid/; exit", "dingofs", false},
	} {
		env := strings.NewReplacer(e.Filesystem, test.fs, e.Minio.S3.Endpoint, test.endpoint, "'dingofs'", "'"+test.bucket+"'").Replace(string(raw))
		if err = os.WriteFile(file, []byte(env), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = load(file); (err == nil) != test.ok {
			t.Fatal(test, err)
		}
	}
}

func TestFaultBatchStopsOnPrecheckFailure(t *testing.T) {
	c := testClient(t)
	var plans []Plan
	for _, item := range Cases()[:2] {
		plans = append(plans, Plan{Case: item, root: c.root, env: c.env, Suite: "test", Environment: c.env.ID})
	}
	if err := os.MkdirAll(filepath.Dir(c.marker()), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c.marker(), []byte("/prior\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", c.root)
	dir, err := Run(t.Context(), plans, t.TempDir(), true, false)
	if err == nil {
		t.Fatal("executed a blocked suite")
	}
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r report.Report
	if err = json.Unmarshal(data, &r); err != nil || len(r.Cases) != 2 || r.Cases[0].Status != report.Fail || r.Cases[1].Status != report.Blocked || r.ExitCode() == 0 {
		t.Fatal(err, r.Cases)
	}
	html, err := os.ReadFile(filepath.Join(dir, "report.html"))
	if err != nil || !strings.Contains(string(html), r.Cases[0].SessionID+"/fault.json") {
		t.Fatal("missing linked fault journal", err)
	}
	if _, err = os.Stat(c.marker()); err != nil {
		t.Fatal(err)
	}
}
