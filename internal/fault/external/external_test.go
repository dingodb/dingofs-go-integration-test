package external

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/fault"
	"dingofs-test/internal/report"
)

const inventoryPath = "../../../configs/environments/dedicated/79-dingostore.yaml"

func testClient(t *testing.T) *client {
	t.Helper()
	t.Setenv("DINGOFS_SSH_IDENTITY_FILE", "")
	e, err := load(inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	// Default to the original combined layout. Split-layout tests supply
	// their own directory instead of touching the workspace runtime.
	e.Chaos.Runtime = ""
	return &client{root: t.TempDir(), run: "run79", scenario: Cases()[3], env: e}
}

func TestRegisteredCasesMatchInventory(t *testing.T) {
	f, err := os.Open("../../../docs/generated/external-chaos-inventory.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	index := map[string]map[string]string{}
	for _, row := range rows[1:] {
		entry := map[string]string{}
		for i, name := range rows[0] {
			entry[name] = row[i]
		}
		index[entry["Case"]] = entry
	}
	c := testClient(t)
	for _, item := range AllCases() {
		if !slices.Contains(item.Tags, "external-chaos") {
			continue
		}
		entry := index[item.ID]
		if ref := item.Reference; ref != nil {
			if entry["来源"] != "testcases/fault_test_cases/"+ref.Source || entry["Plan及Scene"] != ref.Bindings || entry["环境契约"] != item.EnvironmentContract || entry["文件系统配置"] != ref.FilesystemProfile || entry["故障配置"] != ref.ChaosProfile || (entry["原用例允许真实执行"] == "False") != (ref.Mode == "validation") {
				t.Fatalf("source drift %s", item.ID)
			}
			delete(index, item.ID)
			continue
		}
		if entry["Plan及Scene"] != item.Plan+"#"+item.Scene || entry["环境契约"] != c.env.Contract || entry["原用例仅手工"] == "True" || entry["原用例允许真实执行"] == "False" {
			t.Fatalf("unreviewed, duplicate or disabled fault: %s", item.ID)
		}
		for _, field := range []string{"指定环境", "兼容环境"} {
			if entry[field] != "" && !slices.Contains(strings.Fields(entry[field]), c.env.ID) {
				t.Fatalf("%s does not support %s", item.ID, c.env.ID)
			}
		}
		delete(index, item.ID)
	}
	if len(index) != 0 {
		t.Fatalf("missing %d external workflows", len(index))
	}
}

func TestFaultEnvironment(t *testing.T) {
	want, err := filepath.Abs("../../../.runtime/fault/cluster_10_220_70_79/executions")
	if err != nil {
		t.Fatal(err)
	}
	if got := testEnvironment(t).executionState(); got != want {
		t.Fatalf("dedicated inventory moved recovery state: got %s, want %s", got, want)
	}
	c := testClient(t)
	if _, err := load("../../../configs/environments/40-dingofs-DingoStore.yaml"); err == nil {
		t.Fatal("accepted ordinary inventory")
	}
	if _, err := Preview(t.Context(), inventoryPath, "", "fs.smoke"); err == nil {
		t.Fatal("accepted ordinary case")
	}
	p := Plan{Case: c.scenario, root: c.root, env: c.env, Writer: "10.220.70.98", Reader: "10.220.70.36"}
	if _, err := p.Run(t.Context(), t.TempDir(), true, false); err == nil {
		t.Fatal("missing high risk gate")
	}
	g := p.group(c.run, t.TempDir())
	if len(g.Clients) != 2 || g.Clients[0].Host != "rocky@10.220.70.98" || g.Clients[1].DummyServerPort != 11036 || g.Profiles["fault"].CacheGroup != "" {
		t.Fatal(g)
	}
	var members []cachegroup.Member
	for _, n := range c.env.Nodes {
		members = append(members, cachegroup.Member{ID: n.Member, Endpoint: n.Host + ":29000", State: 1, Weight: 100})
	}
	if !c.env.membersReady(members, false) || c.env.membersReady(members, true) || !c.env.membersReady(members[1:], true) {
		t.Fatal("invalid cache membership check")
	}
	if c.env.membersReady([]cachegroup.Member{members[1], members[1]}, true) || c.env.membersReady([]cachegroup.Member{members[1], members[1], members[2]}, false) {
		t.Fatal("duplicate cache member counted twice")
	}
	members[0].State = 0
	if !c.env.membersReady(members, true) || c.env.membersReady(members, false) {
		t.Fatal("offline member")
	}
	members[1].ID = "other"
	if c.env.membersReady(members, true) {
		t.Fatal("accepted foreign member")
	}
}

func TestExclusionAndDirtyProfile(t *testing.T) {
	c := testClient(t)
	f, err := c.lock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.lock(); err == nil {
		t.Fatal("concurrent lock acquired")
	}
	f.Close()
	marker := filepath.Join(c.root, c.env.Chaos.Lock+".pending")
	if err = os.WriteFile(marker, []byte("prior"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = (&journal{}).execute(t.Context(), c); err == nil || !strings.Contains(err.Error(), "unverified earlier fault") {
		t.Fatal(err)
	}
	if err = os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Join(c.root, c.env.Chaos.State, "mds_fault"), 0700); err != nil {
		t.Fatal(err)
	}
	c.invoke = func(ctx context.Context, args ...string) ([]byte, error) {
		if args[0] != "check-executions" {
			t.Fatalf("unexpected %v", args)
		}
		if strings.HasSuffix(args[len(args)-1], "mds_fault") {
			return []byte(`CHAOS_RESULT={"status":"ok","summary":{"total":1,"clean":0,"running":1},"executions":[{}]}`), nil
		}
		return []byte(`CHAOS_RESULT={"status":"ok","summary":{"total":0,"clean":0},"executions":[]}`), nil
	}
	if err = c.clean(t.Context()); err == nil || !strings.Contains(err.Error(), "mds_fault") {
		t.Fatal(err)
	}
}

func TestIdentityOverrideIsPrivateAndTemporary(t *testing.T) {
	c := testClient(t)
	path := filepath.Join(c.root, c.env.Chaos.Environment)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("global: {ssh_identity_file: old}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c.env.identity = "/tmp/test-identity"
	var temp string
	c.invoke = func(ctx context.Context, args ...string) ([]byte, error) {
		temp = args[slices.Index(args, "--environment-file")+1]
		b, err := os.ReadFile(temp)
		if err != nil || !strings.Contains(string(b), c.env.identity) || temp == path {
			t.Fatal(temp, err)
		}
		info, err := os.Stat(temp)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal(info, err)
		}
		return []byte("malformed"), nil
	}
	if err := c.precheck(t.Context()); err == nil {
		t.Fatal("malformed response accepted")
	}
	if _, err := os.Stat(temp); !os.IsNotExist(err) {
		t.Fatal("temporary inventory retained")
	}
}

func TestRenewalFailure(t *testing.T) {
	c := testClient(t)
	c.id = "one"
	c.env.Chaos.Heartbeat = time.Millisecond
	c.invoke = func(_ context.Context, args ...string) ([]byte, error) {
		return nil, fmt.Errorf("lease rejected")
	}
	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)
	stop := c.renew(cancel)
	defer stop()
	select {
	case <-ctx.Done():
		if !strings.Contains(context.Cause(ctx).Error(), "lease rejected") {
			t.Fatal(context.Cause(ctx))
		}
	case <-time.After(time.Second):
		t.Fatal("workload not cancelled")
	}
}

// Use the existing executor fixture for the mount identity only. The two
// helper processes execute the real fsync, truncate, rename and digest calls.
func TestLifecycleWithLocalHelpers(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the executor fixture")
	}
	helper := filepath.Join(t.TempDir(), "helper")
	if b, err := exec.CommandContext(t.Context(), filepath.Join(runtime.GOROOT(), "bin", "go"), "test", "-c", "-o", helper, "dingofs-test/internal/executor").CombinedOutput(); err != nil {
		t.Fatalf("build helper: %v %s", err, b)
	}
	for _, mode := range []string{"success", "cache", "lost", "foreign", "inactive", "corrupt", "recovery-failed", "business-failed"} {
		t.Run(mode, func(t *testing.T) {
			c := testClient(t)
			if mode == "cache" {
				c.scenario = Cases()[0]
				t.Setenv("PATH", c.root)
				if err := os.WriteFile(filepath.Join(c.root, "ssh"), []byte("#!/bin/sh\nprintf '%s' \"$MEMBERS\"\n"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			setMembers := func(nodes []node) {
				var members []map[string]any
				for _, n := range nodes {
					members = append(members, map[string]any{"member_id": n.Member, "group_name": c.env.CacheGroup, "ip": n.Host, "port": n.CachePort, "state": 1, "weight": 100})
				}
				b, _ := json.Marshal(members)
				t.Setenv("MEMBERS", fmt.Sprintf(`{"error":{"code":0},"result":{"members":%s}}`, b))
			}
			if mode == "cache" {
				setMembers(c.env.Nodes)
			}
			p := Plan{Case: c.scenario, env: c.env, Reader: "10.220.70.98"}
			j, initErr := p.newJournal(c.run, t.TempDir())
			if initErr != nil {
				t.Fatal(initErr)
			}
			mount := t.TempDir()
			spec := executor.StartSpec{RunID: c.run, SessionID: c.run, InstanceID: "fault", ActorID: "client1", Mount: mount, CrossHost: true, RequestTimeout: 5 * time.Second}
			w := &workload{}
			var err error
			w.writer, err = executor.Start(t.Context(), helper, spec)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := w.close(); err != nil {
					t.Error(err)
				}
			}()
			spec.ActorID = "client2"
			spec.JoinExisting = true
			w.reader, err = executor.Start(t.Context(), helper, spec)
			if err != nil {
				t.Fatal(err)
			}
			var actions []string
			path := filepath.Join(mount, posix.CrossHostNamespaceName(0755, 0644), c.run, "fault")
			c.invoke = func(ctx context.Context, args ...string) ([]byte, error) {
				action := args[0]
				actions = append(actions, action)
				data := map[string]any{"execution_id": "one", "owner": owner, "owner_run_id": c.run, "scene": c.scenario.Scene, "status": "active", "observed_status": "active"}
				switch action {
				case "inject":
					if mode == "cache" {
						setMembers(c.env.Nodes[1:])
					}
					if slices.Contains(args, "--allow-high-risk") != c.scenario.HighRisk || !slices.Contains(args, c.run) {
						t.Fatal(args)
					}
					if mode == "lost" || mode == "foreign" {
						return nil, errors.New("lost response")
					}
				case "list-executions":
					if mode == "foreign" {
						data["owner_run_id"] = "different"
					}
					data = map[string]any{"status": "ok", "executions": []any{data}}
				case "status":
					if mode == "inactive" {
						data["observed_status"] = "inactive"
					}
					if mode == "business-failed" {
						if err := os.WriteFile(filepath.Join(path, "active"), nil, 0600); err != nil {
							t.Fatal(err)
						}
					}
				case "recover":
					if mode == "cache" {
						setMembers(c.env.Nodes)
					}
					if !slices.Contains(args, "one") || !slices.Contains(args, c.run) {
						t.Fatal(args)
					}
					if mode == "recovery-failed" {
						return nil, errors.New("recovery failed")
					}
					if mode == "business-failed" {
						if err := os.Remove(filepath.Join(path, "active")); err != nil {
							t.Fatal(err)
						}
					}
					if mode == "corrupt" {
						if err := os.WriteFile(filepath.Join(path, "baseline"), make([]byte, baselineSize), 0600); err != nil {
							t.Fatal(err)
						}
					}
					data["status"], data["observed_status"] = "recovered", "recovered"
				case "precheck":
					data["status"] = "ok"
				default:
					t.Fatal(args)
				}
				b, _ := json.Marshal(data)
				return append([]byte("progress\nCHAOS_RESULT="), b...), nil
			}
			err = j.scenario(t.Context(), c, w)
			cleanup := w.close()
			err = j.finish(errors.Join(err, cleanup, j.record("cleanup", "result", cleanup)))
			if mode == "success" {
				if len(j.Checks) != len(p.Steps) || j.Status != "passed" {
					t.Fatal(j.Checks, err)
				}
				for i, check := range j.Checks {
					if !check.Passed || check.Key != p.Steps[i].Checks[0] {
						t.Fatal(check)
					}
				}
			}
			if mode == "cache" && (len(j.Cache) != 4 || len(j.Reads) != 7) {
				t.Fatalf("cache evidence %v reads=%d err=%v", j.Cache, len(j.Reads), err)
			}
			if mode == "cache" {
				var r report.Report
				j.appendReport(&r, true)
				steps := r.Cases[0].StepExecutions
				for i, n := range map[int]int{0: 3, 2: 2, 4: 2, 5: 3} {
					got := steps[i].Results[0].Actual
					if !strings.Contains(got, fmt.Sprintf("在线 %d 台", n)) || strings.Contains(got, c.env.Nodes[0].Host) != (n == 3) {
						t.Fatal(steps[i].ID, got)
					}
				}
			}
			if (err == nil) != (mode == "success" || mode == "cache") || errors.Is(err, fault.ErrRecovery) != (mode == "foreign" || mode == "recovery-failed") {
				t.Fatalf("actions=%v err=%v", actions, err)
			}
			if slices.Contains(actions, "recover") != (mode != "foreign") {
				t.Fatalf("wrong recovery %v: %v", actions, err)
			}
			if mode == "success" && !slices.Equal(actions, []string{"inject", "status", "status", "recover", "precheck"}) {
				t.Fatal(actions)
			}
			if mode == "lost" && j.ExecutionID != "one" {
				t.Fatal(j.Events)
			}
			if mode == "corrupt" && !strings.Contains(err.Error(), "sha256") {
				t.Fatal(err)
			}
		})
	}
}
