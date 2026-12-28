package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDevFlags(t *testing.T) {
	for _, a := range [][]string{
		{}, {"client", "extra"}, {"client", "--target", "../x"}, {"client", "--preflight", "--dry-run"}, {"client", "--dry-run", "--baseline", "x"}, {"client", "--allow-process-fault"}, {"client", "--worker", "a", "--worker", "b"}, {"client", "--suite="}, {"client", "--case="}, {"client", "--worker="}, {"client", "--target="},
	} {
		if _, err := parseDev(a, io.Discard); err == nil {
			t.Errorf("accepted %q", a)
		}
	}
	for _, a := range [][]string{{"client", "--target", "dev-tikv", "--preflight"}, {"--preflight", "--target=dev-tikv", "client"}} {
		o, err := parseDev(a, io.Discard)
		if err != nil || o.client != "client" || o.target != "dev-tikv" || !o.preflight || o.suite != "quick" {
			t.Fatalf("invalid options: %v %v", o, err)
		}
	}
}

func TestDevOfflinePlan(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := copyPublicConfigs(root); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(root, "internal/config/testdata/legacy", "dev-selftest.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(devEnvironmentDir, defaultDevTarget+".yaml"), data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	for _, tc := range []struct {
		suite, one string
		want       int
		text       string
	}{
		{"quick", "", 0, "选中 6 项"}, {"quick", "data.fsync_visibility", 0, "选中 1 项"},
		{"smoke", "", 0, "选中 2 项"}, {"standard", "", 0, "选中 16 项"},
		{"regression", "", 0, "选中 52 项"}, {"extended", "", 0, "选中 57 项"},
		{"regression", "data.remount_persistence", 2, "BLOCKED"},
		{"full", "", 0, "选中 19 项"}, {"recovery", "", 0, "选中 1 项"}, {"quick", "fs.smoke", 2, "BLOCKED"},
		{"unknown", "", 2, "BLOCKED"},
	} {
		var out bytes.Buffer
		args := []string{"devtest", "/bin/true", "--suite", tc.suite, "--dry-run"}
		if tc.one != "" {
			args = append(args, "--case", tc.one)
		}
		code := Main(context.Background(), args, &out, &out)
		if code != tc.want || !strings.Contains(out.String(), tc.text) || strings.Contains(out.String(), "replace-with-") {
			t.Fatalf("args=%q code=%d, output=%s", args, code, out.String())
		}
	}
}

func TestDevCompareOnlyAfterAssertionFailure(t *testing.T) {
	for _, code := range []int{0, 1, 2, 3, 130} {
		o := devOptions{client: "new", baseline: "stable", suite: "quick", target: "development", worker: "testnode", testCases: []string{"data.fsync_visibility"}}
		calls := 0
		ret := o.compare(t.Context(), io.Discard, func(actual devOptions) int {
			calls++
			if calls == 1 {
				if !reflect.DeepEqual(actual, o) {
					t.Fatal("candidate changed")
				}
				return code
			}
			want := o
			want.client, want.baseline = "stable", ""
			if !reflect.DeepEqual(actual, want) {
				t.Fatalf("baseline changed selection: %+v", actual)
			}
			return 0
		})
		if ret != code || code == 1 && calls != 2 || code != 1 && calls != 1 {
			t.Fatalf("candidate=%d result=%d calls=%d", code, ret, calls)
		}
	}
}

func TestDevMountFlags(t *testing.T) {
	for _, args := range [][]string{
		{"client", "--mount", "/m"}, {"--mount", "/m", "client"},
		{"--mount="}, {"--mount", "/m", "--mount="}, {"--mount", "/m", "--worker="},
		{"--mount", "/m", "--baseline", "old"}, {"--mount", "/m", "--suite", "quick"},
		{"--mount", "/m", "--mount", "/n", "--suite", "smoke"},
		{"--mount=/m", "--worker=a", "--worker=b"},
		{"--mount=/m", "--mount=/n", "--mount=/o"},
		{"--mount=/m", "--mount=/n", "--worker=a", "--worker=b", "--worker=c"},
		{"--mount=/m", "--target=a", "--target=b"},
		{"--mount=/m", "--suite=full"}, {"--mount=/m", "--suite=recovery"},
		{"--mount=/m", "--preflight", "--dry-run"},
	} {
		if _, err := parseDev(args, io.Discard); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestDevMountOfflinePlan(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := copyPublicConfigs(root); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(root, "internal/config/testdata/legacy", "dev-selftest-attached.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	private := filepath.Join(devEnvironmentDir, "lab.yaml")
	if err := os.WriteFile(private, data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	for _, tc := range []struct {
		args string
		code int
		want []string
	}{
		{"--mount /x", 0, []string{"mode=attached suite=smoke", "worker=local mount=/x", "选中 2 项"}},
		{"--worker node16 --mount /x --suite integration", 0, []string{"worker=node16 mount=/x", "选中 6 项"}},
		{"--mount /x --mount /y", 0, []string{"suite=quick", "client2 worker=local mount=/y", "选中 6 项"}},
		{"--mount=/x --mount=/y --worker=node16", 0, []string{"client1 worker=node16", "client2 worker=node16"}},
		{"--worker=node16 --mount=/x --worker=node17 --mount=/x --suite integration", 0, []string{"client2 worker=node17 mount=/x", "选中 52 项"}},
		{"--mount /x --case xattr.lifecycle_matrix", 0, []string{"选中 1 项"}},
		{"--mount /x --mount /y --case data.append_visibility", 0, []string{"选中 1 项"}},
		{"--mount /x --case data.fsync_visibility", 2, []string{"BLOCKED"}},
		{"--mount /x --mount /y --case fs.smoke", 2, []string{"BLOCKED"}},
		{"--mount /x --mount /y --suite quick --case data.append_visibility", 2, []string{"BLOCKED"}},
		{"--mount /x --mount /y --case data.remount_persistence", 2, []string{"BLOCKED"}},
		{"--mount /x --worker other", 2, []string{"not registered"}},
		{"--mount /x --mount /x", 2, []string{"distinct"}},
	} {
		var out bytes.Buffer
		args := append([]string{"devtest", "--target=lab", "--dry-run"}, strings.Fields(tc.args)...)
		code := Main(t.Context(), args, &out, &out)
		if code != tc.code || strings.Contains(out.String(), "client_sha256") || strings.Contains(out.String(), "tester@") {
			t.Fatalf("%s exit %d: %s", tc.args, code, out.String())
		}
		for _, want := range tc.want {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%s missing %q: %s", tc.args, want, out.String())
			}
		}
	}
	if _, err := os.Stat("output"); !os.IsNotExist(err) {
		t.Fatal("offline plan created output")
	}

}

func TestDevPublicBinarySelections(t *testing.T) {
	attachedWorkspace(t)
	dir := t.TempDir()
	t.Setenv("DINGOFS_CREDENTIALS_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "minio.yaml"), []byte("s3_ak: fake-access\ns3_sk: fake-secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args     string
		code     int
		expected string
	}{
		{"--target 40-dingofs-DingoStore --worker node41 --module consistency", 0, "mds_environment=16-tikv"},
		{"--target 16-tikv --worker node17 --mds-target 40-dingofs-DingoStore", 0, "mds_environment=40-dingofs"},
		{"--mds-target missing", 2, "mds-target"},
		{"--case io.block_size_integrity_matrix", 0, "选中 1 项"},
		{"--module consistency --case fs.smoke", 2, "does not belong"},
		{"--mds-target 16-tikv --mds-target 40-dingofs-DingoStore", 2, "duplicate"},
		{"--module consistency --suite recovery", 2, "BLOCKED"},
	} {
		var out bytes.Buffer
		code := Main(t.Context(), strings.Fields("devtest /bin/true --dry-run "+tc.args), &out, &out)
		if code != tc.code || !strings.Contains(out.String(), tc.expected) || strings.Contains(out.String(), "fake-secret") {
			t.Fatalf("%s: exit %d: %s", tc.args, code, out.String())
		}
	}
}

func TestScenarioEntrypointsOffline(t *testing.T) {
	attachedWorkspace(t)
	dir := t.TempDir()
	t.Setenv("DINGOFS_CREDENTIALS_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "minio.yaml"), []byte("s3_ak: fixture\ns3_sk: fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for args, want := range map[string]string{
		"dev /bin/true": "mds_environment=16-tikv",
		"plan --dev --client-binary /bin/true --module io --summary":        "mds_environment=16-tikv",
		"plan --integration --module io --summary":                          "integration_mds=[10.220.32.42:26900]",
		"plan --attached --module io --summary":                             "mode=attached",
		"dev /bin/true --cache-binary /bin/true --module distributed-cache": "cache=isolated worker=node40 mds=10.220.32.16:6910",
		"integration --summary":                                             "integration_mds=[10.220.32.42:26900]",
		"attached --summary":                                                "mode=attached",
	} {
		var out bytes.Buffer
		code := Main(t.Context(), strings.Fields("devtest "+args+" --target 40-dingofs-DingoStore --dry-run"), &out, &out)
		if code != 0 || !strings.Contains(out.String(), want) {
			t.Errorf("%s code %d: %.600s", args, code, out.String())
		}
	}
}

func TestExplicitModeConflicts(t *testing.T) {
	for _, flags := range []string{"--dev", "--dev --client-binary /bin/true --attached", "--dev --client-binary /bin/true --integration", "--dev --client-binary /bin/true --managed", "--integration --attached", "--integration --managed"} {
		var log bytes.Buffer
		if code := Main(t.Context(), strings.Fields("devtest plan --smoke "+flags), io.Discard, &log); code != 2 || !strings.Contains(log.String(), "--") {
			t.Errorf("%s: %d %s", flags, code, log.String())
		}
	}
}
