package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/report"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilesystemMissingBlocksClientLaunch(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	dir := t.TempDir()
	binary := filepath.Join(dir, "dingo")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nprintf '[]'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	g := environment.GroupSpec{ID: "g", Mode: "managed", Filesystem: "missing", MDS: []string{"mds:1"}, Clients: []environment.ClientSpec{{Role: "client1"}}, Cases: []string{"fs.smoke"}, FilesystemLifecycle: &filesystem.Spec{Mode: "existing", Name: "missing", DingoBinary: binary}}
	engine := Engine{DriverFactory: func(environment.GroupSpec) environment.Driver {
		t.Fatal("launched client before filesystem verification")
		return nil
	}}
	r := engine.executeGroup(context.Background(), environment.Config{}, g, Options{}, dir, "run", []report.CaseResult{pendingCaseResult("fs.smoke", "g", "")}, environment.NewManager(), nil)
	if len(r.Groups) != 1 || r.Groups[0].State != "Blocked" || !strings.Contains(strings.Join(r.Cases[0].Errors, " "), "not found") {
		t.Fatalf("%+v", r)
	}
	if r.Environment["g.filesystem"] == "" {
		t.Fatal("missing filesystem evidence")
	}
}

type filesystemFailDriver struct{ name string }

func (d *filesystemFailDriver) Start(_ context.Context, g environment.GroupSpec, _ environment.ClientSpec) (environment.Resource, error) {
	d.name = g.Filesystem
	return environment.Resource{}, fmt.Errorf("intentional start failure")
}
func (*filesystemFailDriver) Ready(context.Context, environment.Resource) (environment.Resource, error) {
	return environment.Resource{}, nil
}
func (*filesystemFailDriver) Stop(context.Context, environment.Resource) error { return nil }

func TestFilesystemCreatePropagatesNameAndRetainsAfterClientFailure(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	dir := t.TempDir()
	binary := filepath.Join(dir, "dingo")
	state := filepath.Join(dir, "state")
	script := `#!/bin/sh
case "$2" in
 list) if [ -f '` + state + `' ]; then cat '` + state + `'; else printf '[]'; fi;;
 create) printf '{"fs_name":"%s"}' "$3" > '` + state + `'; cat '` + state + `';;
 delete) exit 99;;
esac
`
	if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	g := environment.GroupSpec{ID: "g", Mode: "managed", MDS: []string{"mds:1"}, WorkRoot: dir, Clients: []environment.ClientSpec{{Role: "client1"}}, Cases: []string{"fs.smoke"}, FilesystemLifecycle: &filesystem.Spec{Mode: "create", NamePrefix: "ci", DingoBinary: binary, S3: &filesystem.S3{Endpoint: "store", Bucket: "b", AccessKey: "ak", SecretKey: "sk"}}}
	driver := &filesystemFailDriver{}
	engine := Engine{DriverFactory: func(environment.GroupSpec) environment.Driver { return driver }}
	r := engine.executeGroup(context.Background(), environment.Config{}, g, Options{}, dir, "run", []report.CaseResult{pendingCaseResult("fs.smoke", "g", "")}, environment.NewManager(), nil)
	if !strings.HasPrefix(driver.name, "ci-") || len(driver.name) <= 3 {
		t.Fatalf("name not propagated: %q", driver.name)
	}
	var evidence filesystem.Evidence
	if err := json.Unmarshal([]byte(r.Environment["g.filesystem"]), &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.Name != driver.name || evidence.Status != "retained" || !evidence.Owned {
		t.Fatal(evidence)
	}
	effectiveRaw := r.EffectiveGroups["g"]
	if strings.Contains(string(effectiveRaw), `"ak"`) || strings.Contains(string(effectiveRaw), `"sk"`) {
		t.Fatalf("effective group leaked inline credentials: %s", effectiveRaw)
	}
	var effective environment.GroupSpec
	if err := json.Unmarshal(effectiveRaw, &effective); err != nil || effective.Filesystem != driver.name {
		t.Fatalf("effective name: %+v %v", effective, err)
	}
}
