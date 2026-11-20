package runner

import (
	"context"
	"dingofs-test/internal/report"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func preparationConfig(t *testing.T) (Options, string) {
	t.Helper()
	d := t.TempDir()
	adapter := filepath.Join(d, "adapter")
	actions := filepath.Join(d, "actions")
	script := fmt.Sprintf(`#!/bin/sh
read req
printf '%%s\n' "$req" >> '%s'
case "$req" in
 *'"action":"upgrade"'*) exit 7;;
esac
printf '%%s\n' '{"version":1,"cluster_id":"qa","components":[{"id":"client","version":"old","healthy":true,"state":"running","runtime_id":"pid-1","mount":"/missing-mount"}]}'
`, actions)
	if err := os.WriteFile(adapter, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	env := fmt.Sprintf("version: 1\nenvironment:\n  mode: attached\n  driver: dingofs\n  clients: {instances: {client1: {mount: /missing-mount, component_id: client}}}\n  preparation:\n    cluster_id: qa\n    adapter: [%q]\n    timeout: 1s\n    components: [{id: client, kind: client, target_version: new, client_state: running, mount: /missing-mount}]\n", adapter)
	ep := filepath.Join(d, "env.yaml")
	os.WriteFile(ep, []byte(env), 0600)
	cp := filepath.Join(d, "suite.yaml")
	os.WriteFile(cp, []byte(fmt.Sprintf("version: 3\ngroups:\n  dev:\n    clients: {client1: {}}\n    cases: [fs.smoke]\nrun:\n  output: %q\n", filepath.Join(d, "out"))), 0600)
	return Options{ConfigPath: cp, EnvironmentPath: ep, GroupName: "dev", HelperPath: "/missing-helper"}, actions
}
func TestUpgradeFailurePersistsEvidenceBeforeClientAccess(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	o, actions := preparationConfig(t)
	o.Upgrade = true
	r, err := Run(context.Background(), o)
	if err == nil || r.ExitCode() != 2 || r.Preparation == nil || r.Preparation.After == nil {
		t.Fatalf("%+v %v", r, err)
	}
	if strings.Contains(err.Error(), "helper") {
		t.Fatalf("accessed helper before preparation: %v", err)
	}
	b, e := os.ReadFile(filepath.Join(r.Environment["output"], "report.json"))
	if e != nil {
		t.Fatal(e)
	}
	var saved report.Report
	if e = json.Unmarshal(b, &saved); e != nil || saved.Preparation == nil || saved.Preparation.Status != "ERROR" {
		t.Fatalf("%s %v", b, e)
	}
	b, _ = os.ReadFile(actions)
	if strings.Count(string(b), "\n") != 3 {
		t.Fatal(string(b))
	}
}
func TestPlanNeverUpgradesAndMarksPostUpgradeChecksPending(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	o, actions := preparationConfig(t)
	o.Upgrade = true
	p, err := Plan(context.Background(), o)
	if err != nil || p.Preparation == nil || len(p.Items) != 1 || p.Items[0].Applicability != "PENDING_UPGRADE" {
		t.Fatalf("%+v %v", p, err)
	}
	b, _ := os.ReadFile(actions)
	if strings.Count(string(b), "\n") != 1 || strings.Contains(string(b), `"action":"upgrade"`) {
		t.Fatal(string(b))
	}
}
func TestMountCaseSelectionAndUpgradeGuard(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	c, e := configuration(Options{Mount: "/tmp", CaseName: "data.overwrite"})
	if e != nil || c.Groups[0].Cases[0] != "data.overwrite" {
		t.Fatalf("%+v %v", c, e)
	}
	for _, id := range []string{"missing", "data.overwrite_visibility", "data.fsync_crash_recovery"} {
		if _, e := configuration(Options{Mount: "/tmp", CaseName: id}); e == nil {
			t.Fatal(id)
		}
	}
	_, e = configuration(Options{Mount: "/tmp", Upgrade: true})
	if e == nil {
		t.Fatal("upgrade without inventory accepted")
	}
}

func TestAttachedEffectiveBindingIsRecorded(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	o, _ := preparationConfig(t)
	c, err := configuration(o)
	if err != nil {
		t.Fatal(err)
	}
	r := report.Report{}
	recordEffectiveProfiles(&r, c)
	if !strings.Contains(string(r.EffectiveGroups["dev"]), `"ComponentID":"client"`) {
		t.Fatalf("binding missing: %+v", r.EffectiveGroups)
	}
}
