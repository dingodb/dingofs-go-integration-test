package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportContextIsOptionalAndValidated(t *testing.T) {
	args := []string{"plan", "--dry-run", "--mount", "/tmp", "--suite", "smoke", "--report-context"}
	var buf bytes.Buffer
	path := filepath.Join(t.TempDir(), "report-context.yaml")
	if err := os.WriteFile(path, []byte("version: 1\nbranch: test\ntrigger: manual\ncomponents: {client: test-build}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := Main(context.Background(), append(args, path), &buf, &buf); code != 0 {
		t.Fatal(code, buf.String())
	}
	buf.Reset()
	if code := Main(context.Background(), append(args, "absent.yaml"), &buf, &buf); code != 2 || !strings.Contains(buf.String(), "absent.yaml") {
		t.Fatal(code, buf.String())
	}
}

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
func TestAutoRecoveryRequiresOrdinaryRun(t *testing.T) {
	for _, args := range [][]string{
		{"plan", "--mount", "/tmp", "--auto-recover"},
		{"run", "--mount", "/tmp", "--auto-recover"},
		{"run", "--config", "x", "--suite", "s", "--allow-process-fault", "--auto-recover"},
		{"run", "--config", "x", "--suite", "s", "--auto-recover", "--auto-recover"},
	} {
		var b bytes.Buffer
		want := "auto-recover"
		if args[len(args)-2] == "--auto-recover" {
			want = "duplicate target option"
		}
		if Main(t.Context(), args, &b, &b) != 2 || !strings.Contains(b.String(), want) {
			t.Fatal(args, b.String())
		}
	}
}

func TestExplicitEmptyGroupIsRejectedBeforeLoadingConfig(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var b bytes.Buffer
	code := Main(context.Background(), []string{"plan", "--config", "/tmp/nonexistent-dingofs-test.yaml", "--group", ""}, &b, &b)
	if code != 2 || !strings.Contains(b.String(), "flag provided but not defined") {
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

func TestRemovedGroupFlag(t *testing.T) {
	for _, cmd := range []string{"plan", "run"} {
		var out bytes.Buffer
		if code := Main(context.Background(), []string{cmd, "--config", "unused", "--group", "baseline"}, &out, &out); code != 2 || !strings.Contains(out.String(), "flag provided but not defined") {
			t.Fatal(code, out.String())
		}
	}
}

func TestRemovedScenarioFlagAndExplicitEmptySuiteAreRejected(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, flags := range [][]string{{"--scenario", "baseline"}, {"--suite", ""}, {"--group", "baseline", "--suite", "regular"}} {
		args := append([]string{"run", "--config", "/nonexistent/config.yaml"}, flags...)
		var out bytes.Buffer
		if code := Main(context.Background(), args, &out, &out); code != 2 || strings.Contains(out.String(), "no such file") {
			t.Fatalf("selection reached config loading: code=%d %s", code, out.String())
		}
	}
}

func TestFilesystemControlAuthorizationCLI(t *testing.T) {
	base := []string{"plan", "--config", "../../configs/suites/management/trash.yaml", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml", "--suite", "integration"}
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
				code := Main(context.Background(), []string{command, "--config", path, "--suite", "probe", "--fsync-execution", mode}, &out, &errOut)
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
