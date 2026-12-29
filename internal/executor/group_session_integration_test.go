package executor_test

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/portlease"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type matrixDriver struct {
	root          string
	starts, stops []environment.Resource
	flags         []map[string]string
	fail          bool
	changeMount   bool
	invalidMount  bool
	cacheStats    bool
	readFixture   string
}

type remountDriver struct {
	random        bool
	ports         map[string][]int
	base          string
	starts, stops int
	failAt        int
}

func (d *remountDriver) Start(_ context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	d.starts++
	if d.ports == nil {
		d.ports = map[string][]int{}
	}
	d.ports[c.Role] = append(d.ports[c.Role], c.DummyServerPort)
	id := uint64(99)
	if c.Role == "client2" {
		id = 100
	}
	identity := environment.Resource{Kind: "fixture-client", CacheGroup: g.Profiles[c.Profile].CacheGroup, ID: g.SessionID + "-" + c.Role, Role: c.Role, Path: filepath.Join(d.base, c.Role), HostID: "fixture-host", MountID: id, PID: 1000 + d.starts, StartToken: fmt.Sprintf("fixture-%d", d.starts), Executable: "/fixture/client", Owned: true}
	// The local fixture has no metadata cache. Supply the same process-bound
	// TTL evidence as a managed client, including after a restart.
	identity.Launch = &executor.LaunchProof{PID: identity.PID, Token: identity.StartToken, Observed: map[string]string{
		cases.InodeTTLFlag: "0", cases.DentryTTLFlag: "0", cases.ChunkTTLFlag: "0",
	}}
	identity.Identity = executor.Identity{MountID: id, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: fmt.Sprintf("0:%d", id), HostID: "fixture-host"}
	if d.random {
		root := filepath.Join(d.base, fmt.Sprintf("session-%d", d.starts))
		name := "mount"
		if c.Role == "client2" {
			name = c.Role
		}
		identity.Path = filepath.Join(root, name)
		identity.CacheDir = filepath.Join(root, "cache")
		if err := os.MkdirAll(filepath.Join(identity.CacheDir, "uuid", "stage"), 0700); err != nil {
			return identity, err
		}
		if err := os.MkdirAll(filepath.Join(root, "log"), 0700); err != nil {
			return identity, err
		}
		if err := os.Symlink(filepath.Join(d.base, "shared-fs"), identity.Path); err != nil {
			return identity, err
		}
	}
	if c.SubdirSource != nil {
		// Expose the case-owned subtree as the deferred helper's mount view.
		if err := os.Remove(identity.Path); err != nil {
			return identity, err
		}
		if err := os.Symlink(filepath.Join(c.SubdirSource.Path, c.Subdir), identity.Path); err != nil {
			return identity, err
		}
	}
	if d.starts == d.failAt {
		return identity, errors.New("injected remount start failure")
	}
	return identity, nil
}
func (d *remountDriver) Ready(_ context.Context, r environment.Resource) (environment.Resource, error) {
	return r, nil
}
func (d *remountDriver) Stop(_ context.Context, _ environment.Resource) error { d.stops++; return nil }

func runRemountFixture(t *testing.T, failAt int) (report.Report, *remountDriver, string, error) {
	return runRemountFixtureRuntime(t, failAt, false)
}
func runRemountFixtureRuntime(t *testing.T, failAt int, dynamic bool) (report.Report, *remountDriver, string, error) {
	return runMountFixture(t, failAt, dynamic, false)
}

func runMountFixture(t *testing.T, failAt int, dynamic, subdir bool) (report.Report, *remountDriver, string, error) {
	return runMountScenario(t, failAt, dynamic, subdir, "")
}

func runMountScenario(t *testing.T, failAt int, dynamic, subdir bool, scenario string) (report.Report, *remountDriver, string, error) {
	base, output := t.TempDir(), t.TempDir()
	fsroot := filepath.Join(base, "shared-fs")
	if err := os.Mkdir(fsroot, 0700); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"client1", "client2"} {
		if err := os.Symlink(fsroot, filepath.Join(base, role)); err != nil {
			t.Fatal(err)
		}
	}
	cases := "data.remount_persistence"
	if scenario != "" {
		cases = scenario
		if err := os.WriteFile(filepath.Join(fsroot, ".stats"), []byte("dingofs_disk_cache_0_stage_blocks: 0\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if subdir {
		cases = "mount_subdir.bidirectional_visibility"
	}
	if failAt != 0 {
		cases += ", data.overwrite_visibility"
	}
	conf := fmt.Sprintf(`version: 3
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: `+fixtureDingo(t)+`
  mds: ["127.0.0.1:6700"]
  clients:
    instances: {client1: {}, client2: {}, client3: {}}
    settings:
      binary: /fixture/client
      work_root: %s
profiles:
  baseline: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: "", vfs_data_writeback: false}
groups:
  remount:
    clients:
      client1: {profile: baseline, dummy_server_port: 11101}
      client2: {profile: baseline, dummy_server_port: 11102}
    cases: [%s]
run:
  output: %s
  timeout: 60s
  seed: 1
  jobs: 1
  group_jobs: 1
`, filepath.Join(base, "work"), cases, output)
	if scenario == "data.random_overwrite_drained" {
		conf = strings.Replace(conf, "enable_cache: false, enable_stage: false, cache_group: \"\", vfs_data_writeback: false", "enable_cache: true, enable_stage: true, cache_group: \"\", fill_group_cache: false, vfs_data_writeback: true, vfs_data_writeback_suffix: ''", 1)
	}
	if subdir {
		conf = strings.Replace(conf, "dummy_server_port: 11102}", "dummy_server_port: 11102, subdir_source_role: client1, subdir: scope}", 1)
	}
	if dynamic {
		l, e := net.Listen("tcp4", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		p := l.Addr().(*net.TCPAddr).Port
		l.Close()
		if p > 65520 {
			p = 65000
		}
		conf = strings.Replace(conf, "    settings:\n", fmt.Sprintf("    settings:\n      runtime: {ports: {range: [%d, %d]}}\n", p, p+10), 1)
		conf = strings.ReplaceAll(conf, ", dummy_server_port: 11101", "")
		conf = strings.ReplaceAll(conf, ", dummy_server_port: 11102", "")
	}
	path := filepath.Join(base, "config.yaml")
	if err := os.WriteFile(path, []byte(conf), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	d := &remountDriver{base: base, failAt: failAt, random: scenario != ""}
	engine := runner.Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return d }}
	result, err := engine.Run(context.Background(), runner.Options{ConfigPath: path, GroupName: "remount", HelperPath: bin})
	return result, d, fsroot, err
}

func TestManagedRemountPersistenceRestartsClientsAndCleansRetainedData(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	report, d, fsroot, err := runRemountFixture(t, 0)
	if err != nil || len(report.Cases) != 1 || report.Cases[0].Status != "PASS" || d.starts != 4 || d.stops != 4 {
		t.Fatalf("remount run: err=%v case=%+v starts=%d stops=%d cleanup=%v", err, report.Cases, d.starts, d.stops, report.CleanupErrors)
	}
	requireHelperStep(t, report.Cases[0], "publish", "client1", "write_sync")
	requireHelperStep(t, report.Cases[0], "baseline", "client2", "read")
	requireHelperStep(t, report.Cases[0], "remount", "client1", "close")
	requireHelperStep(t, report.Cases[0], "remount", "client2", "hello")
	requireHelperStep(t, report.Cases[0], "verify-new-mount", "client2", "read")
	if report.Cases[0].Remount == nil || report.Cases[0].Remount.BeforeWriter.PID == report.Cases[0].Remount.AfterWriter.PID || report.Groups[0].RestartCount != 1 {
		t.Fatalf("remount identity evidence missing: case=%+v group=%+v", report.Cases[0].Remount, report.Groups[0])
	}
	for _, caseResult := range report.Cases {
		instance := filepath.Join(fsroot, ".dingofs-test", report.RunID, caseResult.InstanceID)
		if _, err := os.Stat(instance); !os.IsNotExist(err) {
			t.Fatalf("retained instance not cleaned: %s: %v", instance, err)
		}
	}
}

func TestManagedSubdirStepsWithRealHelper(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _, _, err := runMountFixture(t, 0, false, true)
	if err != nil || !r.Passed() || len(r.Cases) != 1 {
		t.Fatalf("subdir execution err=%v cases=%+v groups=%+v", err, r.Cases, r.Groups)
	}
	c := r.Cases[0]
	requireHelperStep(t, c, "forward", "client1", "write")
	requireHelperStep(t, c, "forward", "client2", "read")
	requireHelperStep(t, c, "reverse", "client2", "write")
	requireHelperStep(t, c, "reverse", "client1", "read")
	requireHelperStep(t, c, "overwrite", "client1", "write")
	requireHelperStep(t, c, "remove", "client2", "remove")
}

func TestManagedRemountFailureQuarantinesAndRetainsData(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	report, d, fsroot, err := runRemountFixture(t, 3)
	if err != nil || len(report.Cases) != 2 || report.Cases[0].Status != "ERROR" || report.Cases[1].Status != "BLOCKED" || d.starts != 3 || d.stops != 2 || report.Groups[0].State != "Quarantined" {
		t.Fatalf("unsafe remount failure: err=%v cases=%+v starts=%d stops=%d groups=%+v", err, report.Cases, d.starts, d.stops, report.Groups)
	}
	instance := filepath.Join(fsroot, ".dingofs-test", report.RunID, report.Cases[0].InstanceID)
	if _, err := os.Stat(instance); err != nil {
		t.Fatalf("failed remount lost evidence: %v", err)
	}
}

func (d *matrixDriver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	root := filepath.Join(d.root, g.SessionID)
	if err := os.Mkdir(root, 0700); err != nil {
		return environment.Resource{}, err
	}
	if d.changeMount {
		_ = os.WriteFile(filepath.Join(root, ".fixture-change-on-close"), []byte("change"), 0600)
	}
	if d.cacheStats {
		stats := "dingo_version : \"fixture-version\"\n" +
			"dingofs_remote_cache_cluster_range_total_bytes : 100\n" +
			"dingofs_remote_cache_hit_count : 1\n" +
			"dingofs_remote_cache_miss_count : 0\n" +
			"dingofs_disk_cache_group_load_total_bytes : 0\n"
		if d.readFixture != "" {
			stats = normalStats
			if err := os.WriteFile(filepath.Join(root, ".fixture-joint-normal"), []byte(d.readFixture), 0600); err != nil {
				return environment.Resource{}, err
			}
			if err := os.WriteFile(filepath.Join(root, ".fixture-neighbour"), make([]byte, 65536), 0600); err != nil {
				return environment.Resource{}, err
			}
		}
		if err := os.WriteFile(filepath.Join(root, ".stats"), []byte(stats), 0600); err != nil {
			return environment.Resource{}, err
		}
	}
	rendered, err := dingofs.Render(g, c, dingofs.RuntimePaths{Mount: root, CacheDir: root + "-cache", LogDir: root + "-log", ConfigPath: root + "-conf"}, "fixture-version")
	if err != nil {
		return environment.Resource{}, err
	}
	d.flags = append(d.flags, rendered.Flags)
	r := environment.Resource{Kind: "fixture-client", CacheGroup: g.Profiles[c.Profile].CacheGroup, ID: g.SessionID, Role: "client1", Path: root, StartToken: g.SessionID, Owned: true}
	d.starts = append(d.starts, r)
	if d.fail {
		return r, errors.New("injected post-start failure")
	}
	return r, nil
}
func (d *matrixDriver) Ready(ctx context.Context, r environment.Resource) (environment.Resource, error) {
	r.MountID = 99
	if d.invalidMount {
		r.MountID = 98
	}
	r.HostID = "fixture-host"
	r.Identity = executor.Identity{MountID: r.MountID, Root: r.Path, FSType: "fixture", Source: "temporary-directory", HostID: r.HostID}
	return r, nil
}
func (d *matrixDriver) Stop(ctx context.Context, r environment.Resource) error {
	d.stops = append(d.stops, r)
	return nil
}
func runMatrix(t *testing.T, fail bool, change ...bool) (report.Report, *matrixDriver) {
	return runMatrixWithYAML(t, fail, nil, change...)
}
func runMatrixWithYAML(t *testing.T, fail bool, transform func(string) string, change ...bool) (report.Report, *matrixDriver) {
	t.Helper()
	work, output := t.TempDir(), t.TempDir()
	yaml := fmt.Sprintf(`version: 3
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: `+fixtureDingo(t)+`
  mds: ["127.0.0.1:6700"]
  clients:
    instances: {client1: {}, client2: {}, client3: {}}
    settings:
      binary: /fixture/client
      work_root: %s
      lifecycle: {health_timeout: 20s, unmount_timeout: 4s, stop_timeout: 12s, cleanup_timeout: 20s}
profiles:
  test:local-read-off:
    cache_store: disk
    enable_cache: false
    enable_stage: false
    cache_group: ""
    vfs_data_writeback: false
  test:local-read-on:
    cache_store: disk
    enable_cache: true
    enable_stage: false
    cache_group: ""
    vfs_data_writeback: false
groups:
  off:
    clients:
      client1: {profile: "test:local-read-off"}
    cases: [fs.smoke, data.overwrite]
  on:
    clients:
      client1: {profile: "test:local-read-on"}
    cases: [fs.smoke, data.overwrite]
suites:
  matrix: {groups: [off, on]}
run:
  output: %s
`, work, output)
	if transform != nil {
		yaml = transform(yaml)
	}
	path := filepath.Join(t.TempDir(), "matrix.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0600); err != nil {
		t.Fatal(err)
	}
	bin, _ := os.Executable()
	driver := &matrixDriver{root: work, fail: fail}
	if len(change) > 0 {
		driver.changeMount = change[0]
	}
	if len(change) > 1 {
		driver.invalidMount = change[1]
	}
	engine := runner.Engine{Kind: "fixture", DriverFactory: func(environment.GroupSpec) environment.Driver { return driver }}
	r, err := engine.Run(context.Background(), runner.Options{ConfigPath: path, SuiteName: "matrix", HelperPath: bin, Timeout: 20 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return r, driver
}
func TestMountReplacementBetweenCasesCannotPass(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _ := runMatrix(t, false, true)
	if r.Passed() || r.Cases[0].Status != report.Pass || r.Cases[1].Status != report.Error {
		t.Fatalf("replacement accepted: %+v", r)
	}
}

func assertReportDefinitionMetadata(t *testing.T, results []report.CaseResult) {
	t.Helper()
	for _, result := range results {
		testCase, ok := cases.Lookup(result.ID)
		if !ok || result.CaseName != testCase.Definition.Name || result.CaseDefinitionVersion != testCase.Definition.Version || result.CaseDefinitionSHA256 != testCase.DefinitionDigest {
			t.Fatalf("missing definition metadata: %+v", result)
		}
	}
}

func TestDefinitionMetadataSurvivesGroupPreparationFailure(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, _ := runMatrix(t, true)
	assertReportDefinitionMetadata(t, r.Cases)
	for _, result := range r.Cases {
		if result.Status != report.Blocked || !strings.Contains(strings.Join(result.Errors, " "), "group preparation failed") {
			t.Fatalf("expected preparation failure: %+v", result)
		}
	}
}

func TestDefinitionMetadataSurvivesQuarantine(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, driver := runMatrix(t, false, false, true)
	if len(driver.starts) != 1 || len(r.Groups) != 2 || r.Groups[1].State != "Blocked" {
		t.Fatalf("started a later group after quarantine: starts=%d groups=%+v", len(driver.starts), r.Groups)
	}
	assertReportDefinitionMetadata(t, r.Cases)
	for _, index := range []int{1, 3} {
		if r.Cases[index].Status != report.Blocked || !strings.Contains(strings.Join(r.Cases[index].Errors, " "), "quarantined") {
			t.Fatalf("expected skipped quarantined case: %+v", r.Cases[index])
		}
	}
}
func TestTwoProfilesReuseOneSessionPerGroup(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, d := runMatrix(t, false)
	if !r.Passed() || !r.SuiteComplete || r.SelectionScope != "suite" || r.SchemaVersion != 3 || len(r.Groups) != 2 || len(r.Cases) != 4 {
		t.Fatalf("report: %+v", r)
	}
	if r.Environment["kind"] != "fixture" || len(d.starts) != 2 || len(d.stops) != 2 {
		t.Fatal("incorrect provenance or lifecycle", d)
	}
	if r.Environment["off.lifecycle"] != "health=20s unmount=4s stop=12s cleanup=20s" || r.Environment["on.lifecycle"] != "health=20s unmount=4s stop=12s cleanup=20s" {
		t.Fatalf("effective managed lifecycle missing from report: %+v", r.Environment)
	}
	if d.flags[0]["enable_cache"] != "false" || d.flags[1]["enable_cache"] != "true" {
		t.Fatal("profiles differ only by label")
	}
	for _, g := range r.Groups {
		if g.PrepareCount != 1 || g.CloseCount != 1 || g.State != "Closed" {
			t.Fatal(g)
		}
		b, err := os.ReadFile(g.ResourceJournal)
		if err != nil {
			t.Fatal(err)
		}
		var journal []struct {
			Action   string
			Resource environment.Resource
		}
		if err = json.Unmarshal(b, &journal); err != nil {
			t.Fatal(err)
		}
		starts, stops := 0, 0
		for _, e := range journal {
			if e.Action == "started" {
				starts++
			}
			if e.Action == "stopped" {
				stops++
			}
		}
		if starts != 1 || stops != 1 {
			t.Fatal("journal lifecycle", journal)
		}
	}
}

func TestProfileRunsStartAndCloseSeparateSessions(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "profile-runs")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, driver := runMatrixWithYAML(t, false, func(source string) string {
		prefix, groups, _ := strings.Cut(source, "groups:\n")
		_, settings, _ := strings.Cut(groups, "\nrun:\n")
		return prefix + `suites:
  matrix:
    common_cases: [fs.smoke]
    runs:
      - {profile: "test:local-read-off", cases: [data.overwrite]}
      - {profile: "test:local-read-on"}
      - {profile: "test:local-read-off"}
run:
` + settings
	})
	if !r.Passed() || !r.SuiteComplete || len(r.Cases) != 4 || len(r.Groups) != 3 ||
		len(driver.starts) != 3 || len(driver.stops) != 3 {
		t.Fatalf("unexpected run lifecycle: groups=%+v starts=%v stops=%v", r.Groups, driver.starts, driver.stops)
	}
	sessions := map[string]bool{}
	for i, group := range r.Groups {
		if group.State != "Closed" || group.PrepareCount != 1 || group.CloseCount != 1 ||
			group.SessionID == "" || sessions[group.SessionID] || driver.starts[i].ID != group.SessionID ||
			driver.stops[i].ID != group.SessionID {
			t.Fatalf("unexpected session: %+v", group)
		}
		sessions[group.SessionID] = true
	}
	if r.Cases[0].SessionID != r.Groups[0].SessionID || r.Cases[1].SessionID != r.Groups[0].SessionID ||
		r.Cases[2].SessionID != r.Groups[1].SessionID || r.Cases[3].SessionID != r.Groups[2].SessionID {
		t.Fatalf("cases used unexpected sessions: %+v", r.Cases)
	}
}

func TestManagedGroupRunsAuditedCasesWithJobsTwo(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, d := runMatrixWithYAML(t, false, func(text string) string {
		return strings.Replace(text, "run:\n", "run:\n  jobs: 2\n", 1)
	})
	if !r.Passed() || !r.SuiteComplete || r.SelectionScope != "suite" || r.SchemaVersion != 3 || len(r.Groups) != 2 || len(r.Cases) != 4 || len(d.starts) != 2 || len(d.stops) != 2 {
		t.Fatalf("run=%+v starts=%d stops=%d", r, len(d.starts), len(d.stops))
	}
	seen := make(map[uint64]bool)
	for _, c := range r.Cases {
		if seen[c.WorkloadSeed] || c.WorkloadSeed == 0 {
			t.Fatalf("missing or duplicate workload seed for %s/%s", c.GroupID, c.ID)
		}
		seen[c.WorkloadSeed] = true
		if err := evidence.Verdict(r, c); err != nil {
			t.Fatal(err)
		}
	}
	foreign := r.Cases[0]
	foreign.WorkloadSeed = r.Cases[1].WorkloadSeed
	if evidence.Verdict(r, foreign) == nil {
		t.Fatal("accepted workload seed from sibling case")
	}
	foreign = r.Cases[0]
	foreign.ClientWindowStart = foreign.ClientWindowEnd.Add(-time.Nanosecond)
	if evidence.Verdict(r, foreign) == nil {
		t.Fatal("accepted client window excluding actual steps")
	}
	for i, g := range r.Groups {
		if g.Jobs != 2 || g.PeakJobs != 2 || g.PrepareCount != 1 || g.CloseCount != 1 {
			t.Fatalf("group %d: %+v", i, g)
		}
		if r.Cases[i*2].ID != "fs.smoke" || r.Cases[i*2+1].ID != "data.overwrite" || r.Cases[i*2].InstanceID == r.Cases[i*2+1].InstanceID {
			t.Fatalf("group %d cases: %+v", i, r.Cases[i*2:i*2+2])
		}
	}
}
func TestPrepareFailureRetainsAllSelectedCases(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	r, d := runMatrix(t, true)
	if r.Passed() || len(r.Cases) != 4 || len(d.stops) != 2 {
		t.Fatal(r, d)
	}
	for _, c := range r.Cases {
		if c.Status != report.Blocked || len(c.Errors) == 0 {
			t.Fatal(c)
		}
	}
}

func TestRemoteCacheReportKeepsDataPassAndPathInconclusive(t *testing.T) {
	r := runRemoteReadFixture(t, "")
	c := r.Cases[0]
	if c.Status != report.Inconclusive || c.CachePath == nil || c.CachePath.Status != "INCONCLUSIVE" || c.CachePath.Reason != "no attributable remote cache read" || len(r.CacheGroups) != 1 || r.CacheGroups[0].Status != "READY" || r.ExitCode() != 3 {
		t.Fatalf("cache path not separated: %+v", c)
	}
	for _, check := range c.Checks {
		if !check.Passed {
			t.Fatalf("data check failed: %+v", c.Checks)
		}
	}
	stored, err := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
	if err != nil || !strings.Contains(string(stored), `"cache_path"`) || !strings.Contains(string(stored), `"cache_groups"`) {
		t.Fatalf("cache evidence missing from report.json: %s %v", stored, err)
	}
}

func TestCacheReadAttributionWithRealHelper(t *testing.T) {
	for _, mode := range []string{"isolated", "neighbour-hit", "missing-vfs", "object-fallback"} {
		t.Run(mode, func(t *testing.T) {
			r := runRemoteReadFixture(t, mode)
			c := r.Cases[0]
			if c.CachePath == nil || c.CachePath.RemoteBytes != 65536 || c.CachePath.Hits != 1 {
				t.Fatalf("need exactly one plausible hit for the entire payload: %+v", c.CachePath)
			}
			for _, ch := range c.Checks {
				if !ch.Passed {
					t.Fatal(ch)
				}
			}
			if mode == "isolated" {
				// Release and replay import serialized evidence, not the live struct.
				raw, err := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
				if err != nil {
					t.Fatal(err)
				}
				var imported report.Report
				if err = json.Unmarshal(raw, &imported); err != nil {
					t.Fatal(err)
				}
				if err = evidence.Verdict(imported, imported.Cases[0]); err != nil {
					t.Fatal(err)
				}
				imported.Cases[0].CachePath.After.Meter.VFSBytes += 65536
				if err = evidence.Verdict(imported, imported.Cases[0]); err == nil {
					t.Fatal("accepted unrelated VFS traffic on import")
				}
				if !r.Passed() || c.Status != report.Pass {
					t.Fatalf("isolated read: %s %v", c.Status, c.Errors)
				}
				return
			}
			if c.Status != report.Inconclusive || r.ExitCode() != 3 || r.Passed() {
				t.Fatalf("foreign activity was accepted: %s %v", c.Status, c.Errors)
			}
			if mode == "neighbour-hit" && c.CachePath.After.Meter.VFSBytes-c.CachePath.Before.Meter.VFSBytes != 131072 {
				t.Fatal("fixture failed to inject same-sized second read")
			}
			if mode == "object-fallback" && c.CachePath.After.Meter.ObjectBytes-c.CachePath.Before.Meter.ObjectBytes != 65536 {
				t.Fatal("missing fallback evidence")
			}
		})
	}
}

func runRemoteReadFixture(t *testing.T, mode string) report.Report {
	t.Helper()
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	work, output := t.TempDir(), t.TempDir()
	dingo := filepath.Join(t.TempDir(), "dingo")
	memberJSON := `{"error":{"code":0},"result":{"members":[{"member_id":"fixture-member","group_name":"fixture-cache-group","ip":"127.0.0.1","port":50020,"state":1,"weight":100}]}}`
	if err := os.WriteFile(dingo, []byte("#!/bin/sh\nprintf '%s\\n' '"+memberJSON+"'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(t.TempDir(), "cache.yaml")
	content := fmt.Sprintf(`version: 3
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: `+fixtureDingo(t)+`
  mds: ["127.0.0.1:6700"]
  clients:
    settings:
      binary: /fixture/client
      work_root: %s
    instances: {client1: {}, client2: {}, client3: {}}
  remote_cache:
    borrowed_groups:
      fixture-cache-group:
        ownership: borrowed
        dingo_binary: %s
        expected_members: ["127.0.0.1:50020"]
profiles:
  remote:
    cache_store: none
    enable_cache: false
    enable_stage: true
    cache_group: fixture-cache-group
    fill_group_cache: true
    vfs_data_writeback: false
groups:
  remote:
    clients:
      client1: {profile: remote}
    cases: [cache.remote_read]
run:
  output: %s
`, work, dingo, output)
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	driver := &matrixDriver{root: work, cacheStats: true, readFixture: mode}
	engine := runner.Engine{Kind: "fixture", DriverFactory: func(environment.GroupSpec) environment.Driver { return driver }}
	r, err := engine.Run(context.Background(), runner.Options{ConfigPath: configPath, GroupName: "remote", HelperPath: bin, Timeout: 15 * time.Second})
	if err != nil || len(r.Cases) != 1 {
		t.Fatalf("report=%+v err=%v", r, err)
	}
	return r
}

func TestCacheGroupMismatchStopsBeforeClientStart(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	work, output := t.TempDir(), t.TempDir()
	dingo := filepath.Join(t.TempDir(), "dingo")
	memberJSON := `{"error":{"code":0},"result":{"members":[{"member_id":"fixture-member","group_name":"fixture-cache-group","ip":"127.0.0.1","port":50020,"state":0,"weight":100}]}}`
	if err := os.WriteFile(dingo, []byte("#!/bin/sh\nprintf '%s\\n' '"+memberJSON+"'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(t.TempDir(), "cache.yaml")
	content := fmt.Sprintf(`version: 3
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: `+fixtureDingo(t)+`
  mds: ["127.0.0.1:6700"]
  clients:
    instances: {client1: {}, client2: {}, client3: {}}
    settings:
      binary: /fixture/client
      work_root: %s
  remote_cache:
    borrowed_groups:
      fixture-cache-group:
        ownership: borrowed
        dingo_binary: %s
        expected_members: ["127.0.0.1:50020"]
profiles:
  remote:
    cache_store: none
    enable_cache: false
    enable_stage: true
    cache_group: fixture-cache-group
    fill_group_cache: true
    vfs_data_writeback: false
groups:
  remote:
    clients:
      client1: {profile: remote}
    cases: [cache.remote_read]
run:
  output: %s
`, work, dingo, output)
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	driver := &matrixDriver{root: work}
	engine := runner.Engine{Kind: "fixture", DriverFactory: func(environment.GroupSpec) environment.Driver { return driver }}
	r, err := engine.Run(context.Background(), runner.Options{ConfigPath: configPath, GroupName: "remote", HelperPath: bin, Timeout: 15 * time.Second})
	if err != nil || len(driver.starts) != 0 || len(r.Cases) != 1 || r.Cases[0].Status != report.Blocked || len(r.CacheGroups) != 1 || r.CacheGroups[0].Status != "BLOCKED" || r.ExitCode() != 2 {
		t.Fatalf("unsafe cache group accepted: report=%+v starts=%+v err=%v", r, driver.starts, err)
	}
	assertReportDefinitionMetadata(t, r.Cases)
}

func TestTwoAttachedClientsObserveDataAndNamespaceMutationsThroughSeparateActors(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	shared := t.TempDir()
	paths := t.TempDir()
	writerMount, readerMount := filepath.Join(paths, "client1"), filepath.Join(paths, "client2")
	for _, mount := range []string{writerMount, readerMount} {
		if err := os.Symlink(shared, mount); err != nil {
			t.Fatal(err)
		}
	}
	output := t.TempDir()
	configPath := filepath.Join(t.TempDir(), "writer-reader.yaml")
	content := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: %s}
      client2: {mount: %s, cache_metrics_port: %d}
groups:
  visibility:
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility, meta.negative_dentry_rename_publish, meta.rename_recreate_old_visibility, meta.batch_namespace_visibility, meta.directory_tree_rename_visibility]
run:
  output: %s
`, writerMount, readerMount, fixtureReaderPort(t, readerMount), output)
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	r, err := runner.Run(context.Background(), runner.Options{ConfigPath: configPath, GroupName: "visibility", HelperPath: bin, Timeout: 5 * time.Minute})
	if err != nil || !r.Passed() || len(r.Cases) != 5 || r.Cases[0].Status != report.Pass || r.Cases[1].Status != report.Pass || r.Cases[2].Status != report.Pass || r.Cases[3].Status != report.Pass || r.Cases[4].Status != report.Pass {
		t.Fatalf("writer-reader report=%+v err=%v", r, err)
	}
	assertReportDefinitionMetadata(t, r.Cases)
	for _, result := range r.Cases {
		for _, role := range []string{"client1", "client2"} {
			path := filepath.Join(r.Environment["output"], result.InstanceID+"-"+role+"-events.json")
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("missing %s events: %v", role, err)
			}
		}
		if _, err := os.Stat(filepath.Join(shared, ".dingofs-test", r.RunID, result.InstanceID)); !os.IsNotExist(err) {
			t.Fatalf("owned instance remained after success: %v", err)
		}
	}
	if r.Cases[1].VerifiedBytes != 65536 || len(r.Cases[1].Observations) != 3 || r.Cases[1].Observations[0].Phase != "negative-prime" || r.Cases[1].Observations[1].Phase != "rename-publish" || r.Cases[1].Observations[2].Phase != "delete" {
		t.Fatalf("negative publication evidence missing: %+v", r.Cases[1])
	}
	rename, ok := cases.Lookup("meta.rename_recreate_old_visibility")
	result := r.Cases[2]
	if !ok || result.ID != rename.ID || result.VerifiedBytes != 294912 || len(result.Checks) != len(rename.Spec.Required) {
		t.Fatalf("rename/recreate verification missing: %d verified bytes, %d checks", result.VerifiedBytes, len(result.Checks))
	}
	verified := make(map[string]bool)
	for _, check := range result.Checks {
		verified[check.Key] = check.Passed
	}
	for _, key := range rename.Spec.Required {
		if !verified[key] {
			t.Errorf("missing rename/recreate check %q", key)
		}
	}
	assertVisibilityPhases(t, result.Observations, []string{"baseline/old", "rename/new", "rename/old", "recreate/new", "recreate/old", "cleanup/new", "cleanup/old"})
	if r.Cases[3].VerifiedBytes != 196608 || len(r.Cases[3].Checks) != 24 {
		t.Fatalf("batch namespace verification missing: %+v", r.Cases[3])
	}
	assertVisibilityPhases(t, r.Cases[3].Observations, []string{"baseline", "mutate", "cleanup"})
	if r.Cases[4].VerifiedBytes != 49152 || len(r.Cases[4].Checks) != 31 {
		t.Fatalf("tree rename verification missing: %+v", r.Cases[4])
	}
	assertVisibilityPhases(t, r.Cases[4].Observations, []string{"baseline", "rename", "cleanup"})
	for _, observation := range r.Cases[4].Observations {
		if observation.Phase == "rename" && len(observation.DirectoryEntries) != 4 {
			t.Fatalf("renamed tree listings missing: %+v", observation)
		}
	}
}

func assertVisibilityPhases(t *testing.T, observations []report.VisibilityObservation, phases []string) {
	t.Helper()
	if len(observations) != len(phases) {
		t.Fatalf("expected phases %v, got %+v", phases, observations)
	}
	for i, phase := range phases {
		o := observations[i]
		if o.Phase != phase || o.Attempt != 1 || len(o.PathMismatches) != 0 {
			t.Fatalf("expected successful first sample for phase %s, got %+v", phase, o)
		}
	}
}

func TestTwoAttachedClientsAppendVisibility(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	shared, mounts := t.TempDir(), t.TempDir()
	writerMount, readerMount := filepath.Join(mounts, "client1"), filepath.Join(mounts, "client2")
	for _, mount := range []string{writerMount, readerMount} {
		if err := os.Symlink(shared, mount); err != nil {
			t.Fatal(err)
		}
	}
	configPath := filepath.Join(t.TempDir(), "append.yaml")
	content := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: %s}
      client2: {mount: %s}
groups:
  append:
    consistency_contract: final-consistency
    clients:
      client1: {}
      client2: {}
    cases: [data.append_visibility]
run:
  output: %s
`, writerMount, readerMount, t.TempDir())
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	r, err := runner.Run(context.Background(), runner.Options{ConfigPath: configPath, GroupName: "append", HelperPath: bin, Timeout: 2 * time.Minute})
	if err != nil || !r.Passed() || len(r.Cases) != 1 {
		t.Fatalf("append report=%+v err=%v", r, err)
	}
	c := r.Cases[0]
	if c.Status != report.Pass || len(c.Checks) != 15 || c.VerifiedBytes != 229376 {
		t.Fatalf("append evidence=%+v", c)
	}
	assertVisibilityPhases(t, c.Observations, []string{"baseline", "append", "cleanup"})
	for _, observation := range c.Observations {
		if observation.Phase == "append" && (observation.Length != 163840 || observation.MetadataSize != 163840) {
			t.Fatalf("append content or metadata evidence missing: %+v", observation)
		}
	}
	for _, role := range []string{"client1", "client2"} {
		path := filepath.Join(r.Environment["output"], c.InstanceID+"-"+role+"-events.json")
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s event log: %v", role, err)
		}
	}
	if _, err := os.Stat(filepath.Join(shared, ".dingofs-test", r.RunID, c.InstanceID)); !os.IsNotExist(err) {
		t.Fatalf("instance remained: %v", err)
	}
}

func TestAttachedPairRoutesEachActorToConfiguredHost(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	shared, paths := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(shared, "qa"), 0755); err != nil {
		t.Fatal(err)
	}
	writerMount, readerMount := filepath.Join(paths, "client1"), filepath.Join(paths, "client2")
	for _, mount := range []string{writerMount, readerMount} {
		if err := os.Symlink(shared, mount); err != nil {
			t.Fatal(err)
		}
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sshDir := t.TempDir()
	log := filepath.Join(sshDir, "hosts")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >> \"$SSH_TEST_LOG\"\nfor arg in \"$@\"; do case \"$arg\" in tester@node16) export DINGOFS_TEST_FIXTURE_HOST_ID=fixture-node16;; tester@node17) export DINGOFS_TEST_FIXTURE_HOST_ID=fixture-node17;; esac; done\nwhile [ \"$#\" -gt 2 ]; do shift; done\nexec \"$@\"\n"
	if err := os.WriteFile(filepath.Join(sshDir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", sshDir+":"+os.Getenv("PATH"))
	t.Setenv("SSH_TEST_LOG", log)
	configPath := filepath.Join(t.TempDir(), "remote.yaml")
	content := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {host: tester@node16, mount: %s, remote_helper: %s, ssh_port: 2222, ssh_connect_timeout: 12s}
      client2: {host: tester@node17, mount: %s, remote_helper: %s, ssh_port: 2200, ssh_connect_timeout: 9s}
groups:
  visibility:
    test_subdir: qa
    cross_host_permissions: {directory_mode: "0750", file_mode: "0640"}
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
run:
  output: %s
`, writerMount, bin, readerMount, bin, t.TempDir())
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := runner.Run(context.Background(), runner.Options{ConfigPath: configPath, GroupName: "visibility", HelperPath: bin, Timeout: 2 * time.Minute})
	if err != nil || !r.Passed() {
		t.Fatalf("remote pair report=%+v err=%v", r, err)
	}
	if got := r.Environment["visibility.test_subdir"]; got != "qa" {
		t.Fatalf("test subdir was not reported: %q", got)
	}
	for key, want := range map[string]string{
		"visibility.cross_host_permissions":      "0750/0640",
		"visibility.client1.host_id":             "fixture-node16",
		"visibility.client2.host_id":             "fixture-node17",
		"visibility.client1.ssh_port":            "2222",
		"visibility.client1.ssh_connect_timeout": "12s",
		"visibility.client1.remote_helper":       bin,
		"visibility.client2.ssh_port":            "2200",
		"visibility.client2.ssh_connect_timeout": "9s",
		"visibility.client2.remote_helper":       bin,
	} {
		if got := r.Environment[key]; got != want {
			t.Fatalf("report %s=%q, want %q", key, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(shared, "qa", ".dingofs-test-cross-host-0750-0640")); err != nil {
		t.Fatalf("namespace was not created under test_subdir: %v", err)
	}
	if info, err := os.Stat(filepath.Join(shared, "qa", ".dingofs-test-cross-host-0750-0640")); err != nil || info.Mode().Perm() != 0750 {
		t.Fatalf("configured namespace mode was not applied: %v %v", info, err)
	}
	if _, err := os.Stat(filepath.Join(shared, ".dingofs-test-cross-host")); !os.IsNotExist(err) {
		t.Fatalf("namespace unexpectedly created at mount root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(shared, "qa", ".dingofs-test-cross-host-0750-0640", r.RunID, r.Cases[0].InstanceID)); !os.IsNotExist(err) {
		t.Fatalf("test instance remained outside cleanup: %v", err)
	}
	b, err := os.ReadFile(log)
	if err != nil || !strings.Contains(string(b), "tester@node16\n") || !strings.Contains(string(b), "tester@node17\n") || !strings.Contains(string(b), "ConnectTimeout=12\n-p\n2222\n") || !strings.Contains(string(b), "ConnectTimeout=9\n-p\n2200\n") {
		t.Fatalf("configured hosts were not used: %q %v", b, err)
	}
}

func TestAttachedRemotePrimaryRunsCaseOnConfiguredHost(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	t.Setenv("DINGOFS_TEST_FIXTURE_DINGOFS", "1")
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "hosts")
	script := "#!/bin/sh\nwhile [ \"$#\" -gt 2 ]; do if [ \"$1\" = \"tester@node17\" ]; then printf 'remote\\n' >> \"$SSH_TEST_LOG\"; fi; shift; done\nexec \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("SSH_TEST_LOG", log)
	configPath := filepath.Join(t.TempDir(), "remote-client.yaml")
	content := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {host: tester@node17, mount: %s, remote_helper: %s, ssh_port: 2222, ssh_connect_timeout: 12s}
groups:
  remote-client:
    clients:
      client1: {}
    cases: [fs.smoke]
run:
  output: %s
`, t.TempDir(), bin, t.TempDir())
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := runner.Run(context.Background(), runner.Options{ConfigPath: configPath, GroupName: "remote-client", HelperPath: bin, Timeout: 15 * time.Second})
	if err != nil || !r.Passed() {
		t.Fatalf("remote client report=%+v err=%v", r, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(b), "remote\n"); got != 4 {
		t.Fatalf("remote helper used %d times, want resource probe, leased identity recheck, prepare and case; log=%q", got, b)
	}
}

func TestCrossHostPermissionsRejectTwoAliasesForOneHost(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	shared, paths := t.TempDir(), t.TempDir()
	writerMount, readerMount := filepath.Join(paths, "client1"), filepath.Join(paths, "client2")
	for _, mount := range []string{writerMount, readerMount} {
		if err := os.Symlink(shared, mount); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nwhile [ \"$#\" -gt 2 ]; do shift; done\nexec \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	configPath := filepath.Join(t.TempDir(), "same-host-aliases.yaml")
	content := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    settings: {remote_helper: %s}
    instances:
      client1: {host: tester@alias-a, mount: %s}
      client2: {host: tester@alias-b, mount: %s}
groups:
  visibility:
    cross_host_permissions: {directory_mode: "0755", file_mode: "0644"}
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
run:
  output: %s
`, bin, writerMount, readerMount, t.TempDir())
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := runner.Plan(context.Background(), runner.Options{ConfigPath: configPath, GroupName: "visibility", HelperPath: bin, Timeout: 10 * time.Second})
	if err == nil || len(plan.Items) != 1 || plan.Items[0].Applicability != "BLOCKED" {
		t.Fatalf("same physical host accepted as cross-host: %+v %v", plan, err)
	}
}

func TestDynamicManagedRemountPortsSurviveRestartAndUnsafeCleanup(t *testing.T) {
	for _, failAt := range []int{0, 3} {
		t.Run(fmt.Sprint(failAt), func(t *testing.T) {
			t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
			t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
			r, d, _, e := runRemountFixtureRuntime(t, failAt, true)
			if e != nil || len(r.Groups) != 1 {
				t.Fatalf("run: %v %+v", e, r)
			}
			for role, ports := range d.ports {
				for _, p := range ports {
					if p == 0 || p != r.Groups[0].ClientPorts[role] {
						t.Fatalf("port changed across restart: %s %v", role, ports)
					}
				}
			}
			if failAt == 0 && !r.Passed() {
				t.Fatalf("remount failed: %+v", r)
			}
			if failAt != 0 && r.Groups[0].State != "Quarantined" {
				t.Fatal("unsafe group was not quarantined")
			}
			for _, p := range r.Groups[0].ClientPorts {
				path := filepath.Join(portlease.DefaultDirectory(), fmt.Sprintf("%d.json", p))
				b, e := os.ReadFile(path)
				if failAt == 0 {
					if !os.IsNotExist(e) {
						t.Fatalf("normal cleanup retained lease: %v", e)
					}
					continue
				}
				if e != nil {
					t.Fatalf("unsafe cleanup released lease: %v", e)
				}
				var record struct {
					Owner string `json:"owner"`
				}
				if e = json.Unmarshal(b, &record); e != nil || record.Owner != r.Groups[0].SessionID {
					t.Fatalf("unexpected retained lease: %s", b)
				}
				// Fixture driver creates no actual client process. Remove only its verified record.
				if e = os.Remove(path); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestRandomMutationManagedRemount(t *testing.T) {
	for _, id := range []string{cases.RandomOverwriteRemount, cases.RandomOverwriteDrained} {
		t.Run(id, func(t *testing.T) {
			t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
			t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
			t.Setenv("DINGOFS_TEST_FIXTURE_DINGOFS", "1")
			if id == cases.RandomOverwriteDrained {
				t.Setenv("DINGOFS_TEST_RANDOM_PUT", "1")
			}
			r, d, root, err := runMountScenario(t, 0, false, false, id)
			if err != nil || len(r.Cases) != 1 {
				t.Fatalf("run err=%v cases=%d cleanup=%v", err, len(r.Cases), r.CleanupErrors)
			}
			c := r.Cases[0]
			if c.Status != report.Pass || d.starts != 4 || d.stops != 4 || r.Groups[0].RestartCount != 1 {
				t.Fatalf("status=%s starts=%d stops=%d err=%v cleanup=%v", c.Status, d.starts, d.stops, c.Errors, r.CleanupErrors)
			}
			requireHelperStep(t, c, "write", "client1", "publish_mutation")
			requireHelperStep(t, c, "remount", "client2", "hello")
			requireHelperStep(t, c, "verify", "client2", "read_at")
			requireHelperStep(t, c, "verify", "client2", "digest_first_open")
			if err = evidence.Verdict(r, c); err != nil {
				t.Fatal(err)
			}
			// Replaying the same data with missing or foreign lifecycle evidence
			// must not certify the remount.
			rejected := func(change func(*report.RemountEvidence)) {
				m := *c.Remount
				change(&m)
				other := c
				other.Remount = &m
				if evidence.Verdict(r, other) == nil {
					t.Fatal("accepted invalid lifecycle evidence")
				}
			}
			rejected(func(m *report.RemountEvidence) { m.ReaderCacheAfter = m.CacheBefore })
			rejected(func(m *report.RemountEvidence) { m.AfterReader = m.BeforeReader })
			rejected(func(m *report.RemountEvidence) { m.AfterWriter.MountPath = m.BeforeWriter.MountPath })
			if id == cases.RandomOverwriteDrained {
				rejected(func(m *report.RemountEvidence) { m.StageAfter = nil })
				c.StageFiles[1].Uploaded = c.StageFiles[0].Uploaded
				if evidence.Verdict(r, c) == nil {
					t.Fatal("accepted empty stage without a new upload")
				}
			}
			if _, err = os.Stat(filepath.Join(root, ".dingofs-test", r.RunID, c.InstanceID)); !os.IsNotExist(err) {
				t.Fatalf("retained data not reclaimed: %v", err)
			}
		})
	}
}

func TestRandomMutationMissingUpload(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	t.Setenv("DINGOFS_TEST_FIXTURE_DINGOFS", "1")
	t.Setenv("DINGOFS_TEST_RANDOM_PUT", "0")
	r, _, _, err := runMountScenario(t, 0, false, false, cases.RandomOverwriteDrained)
	if len(r.Cases) != 1 {
		t.Fatalf("expected a remount result: %v", err)
	}
	c := r.Cases[0]
	if c.Status != report.Inconclusive || !strings.Contains(strings.Join(c.Errors, " "), "no confirmed new writer PUT") {
		t.Fatalf("empty stage without upload: %s %v", c.Status, c.Errors)
	}
}
