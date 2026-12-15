package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProfileRunsSelectIndependentSessions(t *testing.T) {
	base := strings.Replace(valid, "      work_root:", "      runtime: {ports: {range: [12000, 12100]}}\n      work_root:", 1)
	body := strings.Replace(base, "profiles:\n", `profiles:
  reader-off:
    cache_store: none
    enable_cache: false
    enable_stage: false
    cache_group: ""
    vfs_data_writeback: false
`, 1) + `suites:
  matrix:
    common_cases: [fs.smoke]
    runs:
      - {profile: "test:local-read-on", cases: [data.overwrite]}
      - {profile: "test:local-read-on"}
  pair:
    runs:
      - clients:
          client1: {profile: "test:local-read-on"}
          client2: {profile: reader-off}
        cases: [data.append_visibility]
`
	path := filepath.Join(t.TempDir(), "suite.yaml")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadSuiteFile(path, "matrix")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 2 || cfg.Groups[0].ID == cfg.Groups[1].ID ||
		!reflect.DeepEqual(cfg.Groups[0].Cases, []string{"fs.smoke", "data.overwrite"}) ||
		!reflect.DeepEqual(cfg.Groups[1].Cases, []string{"fs.smoke"}) {
		t.Fatalf("unexpected matrix groups: %+v", cfg.Groups)
	}
	pair, err := LoadSuiteFile(path, "pair")
	if err != nil {
		t.Fatal(err)
	}
	if len(pair.Groups) != 1 || len(pair.Groups[0].Clients) != 2 || pair.Groups[0].Clients[0].Profile != "test:local-read-on" || pair.Groups[0].Clients[1].Profile != "reader-off" {
		t.Fatalf("unexpected pair: %+v", pair.Groups)
	}
	listing, err := ListFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(listing.Suites["matrix"], []string{cfg.Groups[0].ID, cfg.Groups[1].ID}) ||
		!reflect.DeepEqual(listing.Groups[cfg.Groups[0].ID], cfg.Groups[0].Cases) {
		t.Fatalf("listing disagrees with selection: %+v", listing)
	}
}

func TestRejectInvalidProfileRuns(t *testing.T) {
	for _, tc := range []struct{ suite, want string }{
		{"{groups: [local], runs: []}", "groups"},
		{"{groups: [local], common_cases: [fs.smoke]}", "common_cases"},
		{"{runs: []}", "runs"},
		{"{runs: [{cases: [fs.smoke]}]}", "profile"},
		{"{runs: [{profile: x, clients: {}}]}", "clients"},
		{"{runs: [{clients: {client1: {}}}]}", "profile"},
		{"{runs: [{name: local, profile: x}]}", "local"},
		{"{common_cases: [fs.smoke], runs: [{profile: 'test:local-read-on', cases: [fs.smoke]}]}", "duplicate case"},
		{"{runs: [{profile: 'test:local-read-on', cases: [cache.remote_read]}]}", `client1 profile "test:local-read-on" does not provide cache path "remote-fill"`},
		{"{runs: [{profile: 'test:local-read-on', cases: [cache.local_stage_remote_fill_true_cto_read]}]}", "local-stage-remote-fill-cto"},
		{"{runs: [{profile: 'test:local-read-on', cases: [fs.smoke], typo: 1}]}", "typo"},
	} {
		_, err := Load(strings.NewReader(valid + "suites:\n  matrix: " + tc.suite + "\n"))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %s", tc.suite, err, tc.want)
		}
	}
}
