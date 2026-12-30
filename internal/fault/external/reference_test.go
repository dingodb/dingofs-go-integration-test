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

	"go.yaml.in/yaml/v3"
)

func TestFaultExtendedSuite(t *testing.T) {
	_, all, err := (Selection{Suite: suiteDir + "all.yaml"}).Select()
	if err != nil || len(all) != 114 {
		t.Fatal(len(all), err)
	}
	native := Cases()
	env := testEnvironment(t)
	external, disabled := 0, 0
	for i, c := range all {
		if slices.Contains(c.Tags, "external-chaos") {
			external++
		}
		if i < len(native) {
			if c.ID != native[i].ID || c.Reference != nil {
				t.Fatal(c.ID)
			}
			continue
		}
		if (c.integrity() || c.crashManifest()) && c.HighRisk && c.Reference == nil {
			continue
		}
		if !c.HighRisk || c.Reference == nil {
			t.Fatal(c.ID)
		}
		p := Plan{Case: c, referenceRoot: "test", env: env}
		if c.Reference.Mode == "validation" {
			disabled++
			if p.checkReference() == nil {
				t.Fatalf("enabled %s", c.ID)
			}
		}
		p.Blocked = "incompatible"
		if p.checkReference() == nil {
			t.Fatalf("allowed blocked %s", c.ID)
		}
	}
	if external != 83 || disabled != 3 {
		t.Fatal(external, disabled)
	}
}

func testEnvironment(t *testing.T) environment {
	t.Helper()
	e, err := load(inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func dualCache(t *testing.T) Plan {
	t.Helper()
	_, items, err := (Selection{IDs: []string{"TC-FAULT-EXTERNAL-CHAOS-002"}}).Select()
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	return Plan{Case: items[0]}
}

func TestFaultReferenceLedger(t *testing.T) {
	p := dualCache(t)
	for _, mode := range []string{"full", "missing", "unexpected", "failure"} {
		j, err := p.newJournal("test", t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		var results []referenceStep
		for i, s := range p.Steps {
			results = append(results, referenceStep{Index: i + 1, Name: s.Operation, Passed: true})
		}
		switch mode {
		case "missing":
			results = results[:len(results)-1]
		case "unexpected":
			results[2].Index++
		case "failure":
			results[3].Passed = false
		}
		err = j.finish(j.referenceResults(results))
		if (err == nil) != (mode == "full") {
			t.Fatal(mode, err)
		}
	}
}

func TestFaultReferenceRecovery(t *testing.T) {
	c := testClient(t)
	p := dualCache(t)
	var items []execution
	for _, scene := range p.scenes() {
		items = append(items, execution{Scene: scene.Scene, ID: "id-" + scene.Scene, Owner: owner, OwnerRun: c.run})
	}
	if len(items) != 2 {
		t.Fatal(items)
	}
	var order []string
	c.invoke = func(_ context.Context, args ...string) ([]byte, error) {
		var reply any
		switch args[0] {
		case "recover":
			id := args[slices.Index(args, "--execution-id")+1]
			order = append(order, id)
			reply = execution{ID: id, Scene: strings.TrimPrefix(id, "id-"), Owner: owner, OwnerRun: c.run, Status: "recovered", Observed: "recovered"}
		case "precheck":
			reply = map[string]string{"status": "ok", "scene": args[slices.Index(args, "--scene-name")+1]}
		default:
			t.Fatal(args)
		}
		data, _ := json.Marshal(reply)
		return append([]byte("CHAOS_RESULT="), data...), nil
	}
	for _, extra := range []execution{items[0], {ID: "stray", Scene: "stray", Owner: owner, OwnerRun: c.run}} {
		if c.recoverReference(t.Context(), p, append(items, extra)) == nil || len(order) > 0 {
			t.Fatal(order)
		}
	}
	foreign := items[1]
	foreign.OwnerRun = "other"
	if err := c.recoverReference(t.Context(), p, append(items, foreign)); err != nil || !slices.Equal(order, []string{"id-remote_cache_shrink_2", "id-remote_cache_shrink_1"}) {
		t.Fatal(err, order)
	}
}

func TestFaultNetworkUnits(t *testing.T) {
	c := testClient(t)
	path := filepath.Join(c.root, c.env.Chaos.Environment)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	raw := "global: {}\ntargets:\n  chaos_agent_1: {host_address: '" + c.env.Nodes[0].Host + ":31767', chaosd_netem_time_scale: 1000}\n  chaos_agent_2: {chaosd_netem_time_scale: 1000}\n"
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	for _, network := range []bool{true, false} {
		name, err := c.env.identityInventory(c.root, network, false, "")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(name)
		data, err := os.ReadFile(name)
		var config struct {
			Targets map[string]struct {
				Scale int `yaml:"chaosd_netem_time_scale"`
			}
		}
		if err != nil || yaml.Unmarshal(data, &config) != nil {
			t.Fatal(err)
		}
		want := 1000
		if network {
			want = 1
		}
		if config.Targets["chaos_agent_1"].Scale != want || config.Targets["chaos_agent_2"].Scale != 1000 {
			t.Fatal(config)
		}
	}
	c.env.Nodes[0].Host = "unexpected"
	if _, err := c.env.identityInventory(c.root, true, false, ""); err == nil {
		t.Fatal("foreign target accepted")
	}
}

func TestFaultNetworkMissingUID(t *testing.T) {
	const uid = "11111111-2222-3333-4444-555555555555"
	for _, record := range []string{uid + " network delay destroyed", uid + " network delay success", uid + " network loss destroyed", "other network delay destroyed", uid + " network delay failed", ""} {
		cmd := exec.Command("bash", "-eu", "-c", `
lifecycle_state_uid=null
lifecycle_execution_id=$1
record_input=$2
action=delay
uuid=null
ssh_user=test
agent_host=test
chaos_recovered=false
run_observer_ssh(){ echo "$record_input"; }
`+networkRecovery+`echo "$uid $chaos_recovered"`, "test", uid, record)
		out, err := cmd.Output()
		valid := record == uid+" network delay destroyed" || record == uid+" network delay success"
		if valid != (err == nil) || valid && strings.TrimSpace(string(out)) != uid+" "+map[bool]string{true: "true", false: "false"}[strings.HasSuffix(record, "destroyed")] {
			t.Fatal(record, err, string(out))
		}
	}
}

func TestFaultPausePrecheckRequiresIsolatedMember(t *testing.T) {
	_, items, err := (Selection{IDs: []string{"TC-FAULT-EXTERNAL-CHAOS-034"}}).Select()
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	p := Plan{Case: items[0]}
	c := testClient(t)
	c.invoke = func(_ context.Context, args ...string) ([]byte, error) {
		t.Fatalf("attempted to use a shared target before creating the isolated member: %s", args[0])
		return nil, nil
	}
	if !p.isolatedPause() || len(p.scenes()) != 1 || p.Steps[0].Operation != "start_isolated_cache" || p.Steps[1].Operation != "chaos_precheck" || p.Steps[4].Operation != "chaos_inject" {
		t.Fatal("invalid isolated target lifecycle")
	}
	if err := c.precheckPlan(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	p.ID = "another-case"
	if p.isolatedPause() {
		t.Fatal("deferred unrelated precheck")
	}
	if dualCache(t).isolatedPause() {
		t.Fatal("shared cache precheck must run before the workload")
	}
}

func TestFaultPauseRecoveryUsesSavedExecution(t *testing.T) {
	_, items, err := (Selection{IDs: []string{"TC-FAULT-EXTERNAL-CHAOS-034"}}).Select()
	if err != nil {
		t.Fatal(err)
	}
	p := Plan{Case: items[0]}
	c := testClient(t)
	saved := execution{ID: "isolated-pause", Owner: owner, OwnerRun: c.run, Scene: "remote_cache_member_pause", Status: "active", Observed: "active"}
	called := false
	c.invoke = func(_ context.Context, args ...string) ([]byte, error) {
		if called || args[0] != "recover" || !slices.Contains(args, saved.ID) || !slices.Contains(args, c.run) {
			t.Fatal(args)
		}
		called = true
		saved.Status, saved.Observed = "recovered", "recovered"
		data, _ := json.Marshal(saved)
		return append([]byte("CHAOS_RESULT="), data...), nil
	}
	if err := c.recoverReference(t.Context(), p, []execution{saved}); err != nil || !called {
		t.Fatal(err)
	}
}

func TestFaultNoHostReboot(t *testing.T) {
	var blocked int
	for _, c := range AllCases() {
		if c.machineRestart() {
			blocked++
			if c.ID != "TC-FAULT-DUR-NODE-01" {
				t.Fatal(c.ID)
			}
			p := Plan{Case: c, referenceRoot: "test", env: testEnvironment(t)}
			if err := p.checkReference(); err == nil || !strings.Contains(err.Error(), noReboot) {
				t.Fatal(err)
			}
			probe := testClient(t)
			probe.scenario = p.scenes()[0]
			probe.invoke = func(context.Context, ...string) ([]byte, error) { t.Fatal("host plan invoked"); return nil, nil }
			for _, action := range []string{"precheck", "inject"} {
				if _, err := probe.call(t.Context(), action); err == nil {
					t.Fatal("host plan permitted")
				}
			}
		}
	}
	if blocked != 1 {
		t.Fatalf("blocked %d host plans", blocked)
	}
}

func TestFaultRuntimeTargets(t *testing.T) {
	want := []string{"TC-FAULT-CONSISTENCY-015", "TC-FAULT-CONSISTENCY-016", "TC-FAULT-CONSISTENCY-017", "TC-FAULT-DUR-DISK-01", "TC-FAULT-DUR-DISK-01-EIO", "TC-FAULT-DUR-DISK-01-RO", "TC-FAULT-DUR-META-01", "TC-FAULT-EXTERNAL-CHAOS-034"}
	var found []string
	for _, item := range AllCases() {
		p := Plan{Case: item}
		if p.runtimeTarget() {
			found = append(found, p.ID)
			p.ID = "unrecognized"
			if p.runtimeTarget() {
				t.Fatal("deferred unrecognized target")
			}
		}
	}
	slices.Sort(found)
	if !slices.Equal(found, want) {
		t.Fatal(found)
	}
}

func TestFaultStorageProfiles(t *testing.T) {
	e := testEnvironment(t)
	var allowed int
	for _, item := range AllCases() {
		p := Plan{Case: item, env: e}
		profile, ok := p.storage()
		if !ok || item.Reference != nil && item.Reference.Mode == "validation" {
			continue
		}
		allowed++
		if profile.ID == 0 || profile.Name == e.Filesystem || !strings.HasPrefix(profile.Name, "dingofs-minio-bj-79-") {
			t.Fatal(item.ID)
		}
		if (item.s3Integrity() || item.Reference.FilesystemProfile == "s3_fault") && (profile.Endpoint != "http://10.225.10.248:18084" || profile.Bucket != "dingofs") {
			t.Fatal("unexpected S3 proxy")
		}
	}
	if allowed != 32 {
		t.Fatal(allowed)
	}
	e.Minio.S3.Endpoint = "http://other.invalid:9198"
	if len(e.profiles()) != 0 {
		t.Fatal("MinIO override on domain configuration")
	}
}

func TestFaultReferenceAdapters(t *testing.T) {
	before, _, ok := strings.Cut(referenceScript, "def verify(")
	if !ok {
		t.Fatal("missing adapter definitions")
	}
	cmd := exec.Command("python3", "-B", "-c", before+`
sample = '0 0 10.225.10.124:12345 10.225.10.249:6900 users:(("dingo-client",pid=123,fd=9))'
foreign = sample.replace('pid=123', 'pid=1234').replace('12345 ', '12346 ')
assert alias_ports(sample + '\n' + foreign, '123', '10.225.10.124') == {12345}
assert not alias_ports(foreign, '123', '10.225.10.124')
assert not alias_ports(sample, '123', '10.225.10.170')
assert not alias_ports(sample.replace('fd=9', 'fd=9,pid=120'), '123', '10.225.10.124')
for old, new in [('upload','put'),('download','get')]:
    args = {'--storage_'+old+'_max_tries': 3, '--storage_'+old+'_retry_backoff_base_ms':100}
    assert storage_options(args,set(args))==(args,[])
    target='--storage_'+new+'_max_tries'
    assert storage_options(args,{target})[0]=={target:3}
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
}

func TestFaultInventoryScope(t *testing.T) {
	c := testClient(t)
	c.env.Minio.S3.Endpoint = minio79
	path := filepath.Join(c.root, c.env.Chaos.Environment)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	raw := `global: {}
targets:
  mds_alias_249: {host: 10.220.70.79, allowed_host: 10.220.70.79, address: 10.225.10.249, prefix: 24, interface: eth0, recovery_seconds: 300}
  s3_fault_proxy: {endpoint_url: original, admin_url: unchanged}
  s3_fault_proxy_endpoint: {destination_ip: 10.225.10.248, destination_port: 18082}
  s3_name_resolution_client_2: {host: 10.220.70.98, hostname: old}
`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	const long = "FAULT-EXTERNAL-CHAOS-ALIAS-07"
	for _, id := range []string{"FAULT-EXTERNAL-CHAOS-ALIAS-06", long, "TC-FAULT-EXTERNAL-CHAOS-017"} {
		storage := strings.HasSuffix(id, "017")
		name, err := c.env.identityInventory(c.root, false, storage, id)
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(name)
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		var cfg struct{ Targets map[string]map[string]any }
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			t.Fatal(err)
		}
		timeout, admin, port := 300, "unchanged", 18082
		if id == long {
			timeout = 420
		}
		if storage {
			admin, port = proxyControl, 18084
		}
		if cfg.Targets["mds_alias_249"]["recovery_seconds"] != timeout ||
			cfg.Targets["s3_fault_proxy"]["admin_url"] != admin ||
			cfg.Targets["s3_fault_proxy_endpoint"]["destination_port"] != port {
			t.Fatal(id)
		}
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != raw {
		t.Fatal("modified shared inventory")
	}
	if err := os.WriteFile(path, []byte(strings.Replace(raw, "10.225.10.249", "10.225.10.248", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := c.env.identityInventory(c.root, false, false, long); err == nil {
		t.Fatal("accepted primary IP as alias")
	}
}
