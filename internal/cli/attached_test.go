package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/runner"
)

func attachedWorkspace(t *testing.T) {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err = copyPublicConfigs(root); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGOFS_TEST_ENVIRONMENT", devInventory)
	t.Setenv("PATH", t.TempDir()) // Offline plans must never require SSH.
}

func TestUnifiedAttachedPlans(t *testing.T) {
	attachedWorkspace(t)
	for _, q := range []struct {
		args  string
		tasks int
		hosts string
		ids   string
	}{
		{"devtest plan --attached --environment configs/environments/16-tikv.yaml --smoke", 6, "node16 node17", "data.fsync_visibility"},
		{"plan --attached --environment configs/environments/16-tikv.yaml --module consistency --case data.fsync_visibility --case data.append_visibility", 2, "node16 node17", "data.fsync_visibility data.append_visibility"},
		{"devtest plan --mount /m", 2, "local", "fs.smoke data.overwrite"},
		{"devtest plan --mount /m --worker node40 --smoke", 2, "node40", "fs.smoke"},
		{"devtest plan --mount /m --module attr --case xattr.lifecycle_matrix --case xattr.large_value_boundary", 2, "local", "xattr.lifecycle_matrix xattr.large_value_boundary"},
		{"devtest plan --mount /m --mount /n --smoke", 6, "local local", "data.fsync_visibility"},
		{"devtest plan --mount /m --mount /n --module consistency --case data.fsync_visibility", 1, "local local", "data.fsync_visibility"},
		{"plan --mount /m --mount /n --worker node40 --module consistency --case data.fsync_visibility --case data.append_visibility --case data.fsync_visibility --smoke", 7, "node40 node40", "data.append_visibility data.fsync_visibility"},
		{"devtest plan --mount /m --mount /m --worker node40 --worker node41 --module consistency --case data.fsync_visibility", 1, "node40 node41", "data.fsync_visibility"},
		{"devtest plan --mount /m --mount /n --suite regression", 52, "local local", "io.block_size_integrity_matrix"},
		{"devtest plan --attached --target 16-tikv --suite regression", 52, "node16 node17", "data.append_visibility"},
		{"devtest plan --mount /m --mount /n --run smoke", 8, "local local", "data.fsync_visibility"},
		{"devtest plan --mount /m --mount /n --suite integration", 52, "local local", "data.append_visibility"},
		{"devtest plan --mount /m --module attr", 4, "local", "xattr.lifecycle_matrix"},
	} {
		t.Run(q.args, func(t *testing.T) {
			var out, log bytes.Buffer
			if code := Main(t.Context(), strings.Fields(q.args), &out, &log); code != 0 {
				t.Fatal(code, log.String())
			}
			var data struct {
				Batches []struct {
					Plan runner.PlanReport `json:"plan"`
				} `json:"batches"`
			}
			if err := json.Unmarshal(out.Bytes(), &data); err != nil || len(data.Batches) != 1 {
				t.Fatal(err, out.String())
			}
			p := data.Batches[0].Plan
			if p.DryRun == nil || p.DryRun.SelectedTasks != q.tasks || p.DryRun.EstimatedInitialMounts != 0 || p.DryRun.EstimatedFinalUnmounts != 0 || len(p.DevelopmentTargets) > 0 || len(p.ProcessFaultCases) > 0 || p.UsesDiskFixture || p.FilesystemControlRequested {
				t.Fatal(p.DryRun)
			}
			if p.ResourcePreview == nil || len(p.ResourcePreview.Bindings) != 1 {
				t.Fatal("missing attached preview")
			}
			r := p.ResourcePreview.Bindings[0]
			hosts := strings.Fields(q.hosts)
			if r.Mode != "attached" || len(r.Clients) != len(hosts) || len(r.Pools) != 0 {
				t.Fatal(r)
			}
			for i, c := range r.Clients {
				if c.Host != hosts[i] || c.WorkRoot != "" || c.Mount == "" {
					t.Fatal(c)
				}
			}
			if len(hosts) == 2 {
				if p.MountPair == nil || p.MountPair.Writer.Host != hosts[0] || p.MountPair.Reader.Host != hosts[1] || p.MountPair.Writer.Mount != r.Clients[0].Mount || p.MountPair.Reader.Mount != r.Clients[1].Mount {
					t.Fatal(p.MountPair)
				}
			}
			ids := map[string]bool{}
			for _, item := range p.Items {
				ids[item.CaseID] = true
			}
			for _, id := range strings.Fields(q.ids) {
				if !ids[id] {
					t.Fatal(id, ids)
				}
			}
			if strings.Contains(out.String(), "dingofs@") || !strings.Contains(log.String(), "mode=attached") {
				t.Fatal(log.String())
			}
		})
	}
	if _, err := os.Stat("output"); !os.IsNotExist(err) {
		t.Fatal("offline plan created output")
	}
}

func TestUnifiedAttachedRejectsConflicts(t *testing.T) {
	attachedWorkspace(t)
	for _, q := range []struct{ args, want string }{

		{"--attached --worker node40", "--worker"},
		{"--attached --mount /m", "--mount"},
		{"--attached --client-binary /opt/client", "--client-binary"},
		{"--attached --cache-flag log_v=1", "--cache-flag"},
		{"--attached --work-root /tmp/dev", "--work-root"},
		{"--mount /m --suite regression", "support --suite"},
		{"--mount /m --module consistency --case data.fsync_visibility", "requires 2"},
		{"--mount /m --mount /n --smoke --case data.append_visibility --case data.remount_persistence", "data.remount_persistence"},
		{"--mount /m --smoke --module distributed-cache", "no compatible cases"},
		{"--mount /m --module attr --case fs.smoke", "outside the selected scope"},
		{"--mount /m --module io --case unknown", "unknown case"},
		{"--mount /m --mount /m --smoke", "distinct"},
		{"--mount /m --worker wrong --smoke", "not registered"},
		{"--mount /m --worker node40 --worker node41", "two workers"},
		{"--mount /m --mount /n --mount /o", "at most two"},
		{"--mount relative --smoke", "absolute"},
		{"--mount /m --environment x --target site", "mutually exclusive"},
		{"--mount /m --target ../invalid", "invalid target"},
		{"--mount /m --module io --client-binary /opt/client", "--client-binary"},
		{"--mount /m --smoke --cache-binary ./missing", "--cache-binary"},
		{"--mount /m --smoke --client-flag log_v=1", "--client-flag"},
		{"--mount /m --cache-flag log_v=2", "--cache-flag"},
		{"--mount /m --work-root /tmp/dev", "--work-root"},
		{"--mount /m --smoke --config x", "config"},
		{"--worker node40 --module io", "require --mount"},
	} {
		for _, cmd := range []string{"plan", "run"} {
			var log bytes.Buffer
			if code := Main(t.Context(), strings.Fields("devtest "+cmd+" "+q.args), io.Discard, &log); code != 2 || !strings.Contains(log.String(), q.want) || strings.Contains(log.String(), "running selection") {
				t.Errorf("%s %s: %d %s", cmd, q.args, code, log.String())
			}
		}
	}
}

func TestUnifiedAttachedPrivateInventory(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	attachedWorkspace(t)
	data, err := os.ReadFile(filepath.Join(root, "internal/config/testdata/legacy/dev-selftest-attached.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	env := filepath.Join(devEnvironmentDir, "lab.yaml")
	if err = os.WriteFile(env, data, 0600); err != nil {
		t.Fatal(err)
	}
	args := strings.Fields("devtest plan --target lab --mount /m --worker node16 --smoke --summary")
	var out bytes.Buffer
	if code := Main(t.Context(), args, &out, &out); code != 0 || !strings.Contains(out.String(), "node16") || !strings.Contains(out.String(), "保留已有挂载") {
		t.Fatal(code, out.String())
	}
	args = strings.Fields("devtest plan --target lab --attached --summary")
	out.Reset()
	if code := Main(t.Context(), args, &out, &out); code != 0 || !strings.Contains(out.String(), "跨机双客户端 · 写端 node16 /mnt/dingofs → 读端 node17 /mnt/dingofs") {
		t.Fatal(code, out.String())
	}

}

func TestAttachedDirectCTOPlan(t *testing.T) {
	attachedWorkspace(t)
	const args = "devtest plan --target 16-tikv --attached --case data.close_to_open_overwrite_visibility"
	var scenario string
	for _, direct := range []bool{false, true} {
		argv := strings.Fields(args)
		if direct {
			argv = append(argv, "--cto-require-direct")
		}
		var out, log bytes.Buffer
		if code := Main(t.Context(), argv, &out, &log); code != 0 {
			t.Fatal(code, log.String())
		}
		var data struct {
			Batches []struct {
				Plan runner.PlanReport `json:"plan"`
			} `json:"batches"`
		}
		if err := json.Unmarshal(out.Bytes(), &data); err != nil || len(data.Batches) != 1 {
			t.Fatal(err)
		}
		p := data.Batches[0].Plan
		if p.RequireDirectCTO != direct || len(p.Items) != 1 || p.Items[0].ScenarioID == scenario {
			t.Fatal("attached CTO plan lost baseline identity")
		}
		scenario = p.Items[0].ScenarioID
	}
	for _, bad := range []string{
		"devtest plan --target 16-tikv --attached --case data.fsync_visibility --cto-require-direct",
		"devtest plan --target 16-tikv --case data.close_to_open_visibility --profile dual.cto.cached --cto-require-direct",
		args + " --cto-require-direct --cto-require-direct",
	} {
		if code := Main(t.Context(), strings.Fields(bad), io.Discard, io.Discard); code != 2 {
			t.Fatal(code, bad)
		}
	}
}
