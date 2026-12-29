package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/sshcredentials"
)

const devInventory = "configs/environments/40-dingofs.yaml"

func TestDevelopmentCombinedPlan(t *testing.T) {
	t.Chdir("../..")
	source, err := os.ReadFile(devInventory)
	if err != nil {
		t.Fatal(err)
	}
	// The private projection must work before ordinary work_root validation.
	raw := bytes.Replace(source, []byte("      paths:\n        work_root: /home/dingofs/dingofs-test/work\n"), nil, 1)
	if bytes.Equal(raw, source) {
		t.Fatal("missing fixture work root")
	}
	path := filepath.Join(t.TempDir(), "inventory.yaml")
	copyStorageCatalog(t, devInventory, path)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGOFS_TEST_ENVIRONMENT", path)
	var prior string
	for _, override := range []bool{true, false} {
		args := []string{"devtest", "plan", "--smoke", "--module", "distributed-cache"}
		if override {
			args = append(args, "--client-binary", "node:/opt/test-client", "--cache-binary", "local:/bin/true", "--work-root", "/data/developer", "--client-flag", "log_v=2", "--client-flag", "custom=never-print-this", "--cache-flag=log_v=3")
		}
		var out, log bytes.Buffer
		if code := Main(t.Context(), args, &out, &log); code != 0 {
			t.Fatal(code, log.String())
		}
		if strings.Contains(out.String()+log.String(), "never-print-this") {
			t.Fatal("exposed flag value")
		}
		var result struct {
			ID      string `json:"execution_id"`
			Batches []struct {
				Plan runner.PlanReport `json:"plan"`
			} `json:"batches"`
		}
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.ID == "" || result.ID == prior {
			t.Fatal("execution ID missing or reused")
		}
		prior = result.ID
		clients, caches, items := 0, 0, 0
		for _, b := range result.Batches {
			items += len(b.Plan.Items)
			for _, target := range b.Plan.DevelopmentTargets {
				if !strings.Contains(target.Root, "/"+result.ID+"/") {
					t.Fatal(target)
				}
				if target.Component == "client" {
					clients++
				} else {
					caches++
				}
				if !override {
					if !strings.HasPrefix(target.Root, "/tmp/dingofs-test/") || target.SHA256 != "" || target.Binary == "/opt/test-client" || len(target.Flags) != 0 {
						t.Fatal(target)
					}
					continue
				}
				if !strings.HasPrefix(target.Root, "/data/developer/") {
					t.Fatal(target)
				}
				switch target.Component {
				case "client":
					if target.Binary != "/opt/test-client" || target.Flags["log_v"] != "2" || target.Flags["custom"] != "[REDACTED]" {
						t.Fatal(target)
					}
				case "cache":
					if len(target.SHA256) != 64 || !strings.HasSuffix(target.Binary, "/"+target.SHA256+"/dingo-cache") || target.Flags["log_v"] != "3" || len(target.Flags) != 1 {
						t.Fatal(target)
					}
				default:
					t.Fatal(target)
				}
			}
		}
		if items != 22 || caches == 0 || clients == 0 {
			t.Fatal(items, caches, clients)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, raw) {
		t.Fatal("inventory changed", err)
	}
}

func TestDevelopmentRejectsInvalidInput(t *testing.T) {
	attachedWorkspace(t)
	for _, q := range []struct{ args, reason string }{
		{"plan --smoke --cache-flag log_v=3", "no isolated cache"},
		{"run --smoke --cache-binary /opt/test-cache", "no isolated cache"},
		{"plan --smoke --client-flag enable_cache=false", "profile"},
		{"plan --smoke --client-flag vfs_dummy_server_port=2000", "dummy_server_port"},
		{"plan --module distributed-cache --cache-flag listen_port=2222", "listen_port"},
		{"plan --smoke --client-flag x=0 --client-flag x=false", "duplicate"},
		{"plan --smoke --client-flag missing", "KEY=VALUE"},
		{"plan --smoke --work-root ../unsafe", "absolute"},
		{"plan --smoke --work-root /", "absolute"},
		{"plan --smoke --client-binary=node:relative", "absolute"},
		{"plan --smoke --client-binary ./missing-file", "local build"},
		{"plan --mount /tmp --client-binary /opt/client", "business selection"},
		{"plan --smoke --work-root /tmp/a --work-root /tmp/b", "duplicate"},
		{"plan --smoke --cache-binary=", "non-empty"},
	} {
		var log bytes.Buffer
		if code := Main(t.Context(), strings.Fields(q.args), io.Discard, &log); code != 2 || !strings.Contains(log.String(), q.reason) {
			t.Errorf("%s: %d %s", q.args, code, log.String())
		}
	}
}

func TestDevelopmentRunCarriesOverrides(t *testing.T) {
	t.Chdir("../..")
	steps, err := businessSequence(businessFlags{modules: []string{"distributed-cache"}}, false, "", devInventory, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	d := developmentFlags{cache: componentFlags{binary: "/opt/dingo-cache", flags: []string{"log_v=3", "a=false", "b=0", "c="}}}
	o := runner.Options{CommandArgs: []string{"run", "--cache-flag", "token=private", "--client-flag=api=private"}}
	if err := d.resolve(&o); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(o.CommandArgs, " "), "private") {
		t.Fatal("secret archived")
	}
	calls := 0
	executeSequence(t.Context(), "run", o, steps, io.Discard, io.Discard, false, func(ctx context.Context, b runner.Options) (report.Report, error) {
		calls++
		if b.Development != o.Development || b.ExecutionID != o.ExecutionID || b.ExpectedDigest == "" {
			t.Fatal("unbound batch")
		}
		b.DryRun = true
		if _, err := runner.Plan(ctx, b); err != nil {
			t.Fatal(err)
		}
		for k, v := range map[string]string{"a": "false", "b": "0", "c": ""} {
			if f, ok := b.Development.Cache.Flags[k]; !ok || f.Literal != v {
				t.Fatal(k)
			}
		}
		return report.Report{}, nil
	})
	if calls != len(steps) || calls == 0 {
		t.Fatal(calls, len(steps))
	}
}

// Exercise the complete business preflight and SSH upload protocol locally.
// The execution callback never starts a filesystem or a real DingoFS process.
func TestDevelopmentPublishesOnlySelectedBuildsAfterPreflight(t *testing.T) {
	// The fake ssh command expects key authentication. Never use controller credentials.
	t.Setenv(sshcredentials.FileEnv, "")
	t.Setenv("DINGOFS_CREDENTIALS_DIR", t.TempDir())
	t.Chdir("../..")
	dir := t.TempDir()
	ssh := filepath.Join(dir, "ssh")
	script := "#!/bin/sh\nshift 6\nexec sh -c \"$*\"\n"
	if err := os.WriteFile(ssh, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	steps, err := businessSequence(businessFlags{modules: []string{"distributed-cache"}}, true, "", devInventory, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	var options runner.Options
	d := developmentFlags{root: dir, cache: componentFlags{binary: "local:/bin/true", flags: []string{"log_v=3"}}}
	if err := d.resolve(&options); err != nil {
		t.Fatal(err)
	}
	calls := 0
	run := func(_ context.Context, b runner.Options) (report.Report, error) {
		calls++
		if b.Development.Client.Requested() {
			t.Fatal("unexpected client override")
		}
		data, err := os.ReadFile(b.Development.Cache.Binary)
		if err != nil || len(data) == 0 {
			t.Fatal("missing staged build", err)
		}
		return report.Report{}, nil
	}
	invalid := append([]sequenceStep(nil), steps...)
	invalid[len(invalid)-1].ids = []string{"unregistered.case"}
	if code := executeSequence(t.Context(), "run", options, invalid, io.Discard, io.Discard, false, run); code != 2 || calls != 0 {
		t.Fatal("invalid selection was executed")
	}
	if _, err := os.Stat(options.Development.Root); !os.IsNotExist(err) {
		t.Fatal("staged a build before completing all checks")
	}
	var log bytes.Buffer
	executeSequence(t.Context(), "run", options, steps, io.Discard, &log, false, run)
	if calls != len(steps) {
		t.Fatal(calls, log.String())
	}
}
