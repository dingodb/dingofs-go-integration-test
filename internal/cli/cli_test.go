package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidArguments(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, args := range [][]string{{"run"}, {"run", "--mount", "/tmp", "extra"}, {"run", "--unknown"}, {"run", "--mount", "/tmp", "--timeout", "0s"}, {"run", "--mount", "/tmp", "--group", "remote-cache-read"}} {
		var b bytes.Buffer
		if Main(context.Background(), args, &b, &b) != 2 {
			t.Fatal(args, b.String())
		}
	}
}
func TestExplicitEmptyGroupIsRejectedBeforeLoadingConfig(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var b bytes.Buffer
	code := Main(context.Background(), []string{"plan", "--config", "/tmp/nonexistent-dingofs-test.yaml", "--group", ""}, &b, &b)
	if code != 2 || !strings.Contains(b.String(), "nonempty --group") {
		t.Fatalf("code=%d output=%q", code, b.String())
	}
}
func TestHelp(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var b bytes.Buffer
	if Main(context.Background(), []string{"help"}, &b, &b) != 0 || !bytes.Contains(b.Bytes(), []byte("DingoFS Test Runner")) || bytes.Contains(b.Bytes(), []byte("Usage: dingofs-test ")) {
		t.Fatal(b.String())
	}
}

func TestDescribeIsPlanOnlyAndNotRepeatable(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, args := range [][]string{
		{"run", "--mount", "/tmp", "--describe"},
		{"plan", "--mount", "/tmp", "--describe", "--describe"},
	} {
		var b bytes.Buffer
		if code := Main(context.Background(), args, &b, &b); code != 2 {
			t.Fatalf("args=%v code=%d output=%q", args, code, b.String())
		}
	}
}

func TestDualGroupFlagSelectsAcceptance(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var out, errOut bytes.Buffer
	code := Main(context.Background(), []string{"plan", "--config", "../../configs/suites/managed/cross-client-consistency.yaml", "--environment", "../../configs/environments/40-dingostore.yaml", "--group", "writer-reader-baseline"}, &out, &errOut)
	if code == 2 && strings.Contains(errOut.String(), "flag provided but not defined") {
		t.Fatalf("--group not parsed: %s", errOut.String())
	}
	if !strings.Contains(out.String(), "\"selected_group\":\"writer-reader-baseline\"") || !strings.Contains(out.String(), "\"selection_scope\":\"group\"") || strings.Contains(out.String(), "\"suite_name\"") {
		t.Fatalf("scenario absent from plan: %s %s", out.String(), errOut.String())
	}
}

func TestGroupFlagSelectsOneGroup(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var out, errOut bytes.Buffer
	code := Main(context.Background(), []string{"plan", "--config", "../../configs/suites/managed/single-client-cache-modes.yaml", "--environment", "../../configs/environments/40-dingostore.yaml", "--group", "cache-mode-local-disk-cache-cto"}, &out, &errOut)
	if code == 2 && strings.Contains(errOut.String(), "flag provided but not defined") {
		t.Fatalf("--group not parsed: %s", errOut.String())
	}
	if !strings.Contains(out.String(), "\"selected_group\":\"cache-mode-local-disk-cache-cto\"") || !strings.Contains(out.String(), "\"selection_scope\":\"group\"") || strings.Contains(out.String(), "\"suite_name\"") {
		t.Fatalf("scenario metadata missing: %s %s", out.String(), errOut.String())
	}
	for _, id := range []string{"fs.smoke", "data.overwrite", "cache.local_disk_read"} {
		if !strings.Contains(out.String(), "\"CaseID\":\""+id+"\"") {
			t.Fatalf("scenario case %s absent from plan: %s", id, out.String())
		}
	}
	for _, flags := range [][]string{
		{"--group", "cache-mode-no-cache", "--suite", "cache-mode-all"},
		{"--group", "cache-mode-no-cache", "--suite", ""},
		{"--group", "cache-mode-no-cache", "--group", "cache-mode-no-cache"},
		{"--group", ""},
		{"--group", "cache-mode-no-cache", "--group", "cache-mode-no-cache"},
	} {
		args := append([]string{"plan", "--config", "../../configs/suites/managed/single-client-cache-modes.yaml"}, flags...)
		out.Reset()
		errOut.Reset()
		if code := Main(context.Background(), args, &out, &errOut); code != 2 {
			t.Fatalf("accepted %v: code=%d, output=%s", flags, code, out.String())
		}
	}
}

func TestRemovedScenarioFlagAndMissingSelectionAreRejected(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, flags := range [][]string{{"--scenario", "baseline"}, {}, {"--group", "baseline", "--suite", "regular"}} {
		args := append([]string{"run", "--config", "/nonexistent/config.yaml"}, flags...)
		var out bytes.Buffer
		if code := Main(context.Background(), args, &out, &out); code != 2 || strings.Contains(out.String(), "no such file") {
			t.Fatalf("selection reached config loading: code=%d %s", code, out.String())
		}
	}
}

func TestFilesystemControlAuthorizationCLI(t *testing.T) {
	base := []string{"plan", "--config", "../../configs/suites/managed/filesystem-features.yaml", "--environment", "../../configs/environments/40-dingostore-same-host.yaml", "--group", "quota-control"}
	var out bytes.Buffer
	if code := Main(context.Background(), base, &out, &out); code != 2 || !strings.Contains(out.String(), "requires --allow-filesystem-control") {
		t.Fatalf("missing gate: %d %s", code, out.String())
	}
	out.Reset()
	args := append(append([]string{}, base...), "--allow-filesystem-control", "--allow-filesystem-control")
	if code := Main(context.Background(), args, &out, &out); code != 2 || !strings.Contains(out.String(), "duplicate target option") {
		t.Fatalf("duplicate accepted: %d %s", code, out.String())
	}
	out.Reset()
	if code := Main(context.Background(), []string{"plan", "--mount", "/tmp", "--allow-filesystem-control"}, &out, &out); code != 2 || !strings.Contains(out.String(), "require --config") {
		t.Fatalf("mount flag accepted: %d %s", code, out.String())
	}
}

// The opt-in changes how fsync is executed on a real run. Unknown modes must
// fail before loading any configuration or contacting the targets.
func TestFsyncExecutionOption(t *testing.T) {
	for _, command := range []string{"plan", "run"} {
		for _, mode := range []string{"operations", "stages", "invalid"} {
			t.Run(command+"/"+mode, func(t *testing.T) {
				var out, errOut bytes.Buffer
				path := filepath.Join(t.TempDir(), "missing.yaml")
				code := Main(context.Background(), []string{command, "--config", path, "--group", "probe", "--fsync-execution", mode}, &out, &errOut)
				if mode == "invalid" {
					if code != 2 || !strings.Contains(errOut.String(), "operations") || !strings.Contains(errOut.String(), "stages") || strings.Contains(errOut.String(), path) {
						t.Fatalf("expected an invalid mode error before config loading, got %d %s", code, errOut.String())
					}
				} else if code != 2 || !strings.Contains(errOut.String(), path) {
					t.Fatalf("valid mode did not reach config loading: %d %s", code, errOut.String())
				}
			})
		}
	}
}
