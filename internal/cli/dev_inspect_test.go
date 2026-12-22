package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func devQuery(t *testing.T, args string, want int) string {
	t.Helper()
	var out, log bytes.Buffer
	if code := Main(t.Context(), strings.Fields("devtest "+args), &out, &log); code != want {
		t.Fatalf("%s: got %d, want %d: %s %s", args, code, want, log.String(), out.String())
	}
	if want != 0 && log.Len() == 0 {
		t.Fatalf("no diagnostic for %s", args)
	}
	return out.String()
}

func TestDevInspectAndCompatibleCases(t *testing.T) {
	attachedWorkspace(t)
	var info inspection
	raw := devQuery(t, "environments inspect 16-tikv --offline --format json", 0)
	if err := json.Unmarshal([]byte(raw), &info); err != nil || len(info.Mounts) != 2 || info.Status != "declared" || info.Lock != "unchecked" || strings.Contains(raw, "@") {
		t.Fatal(raw, err)
	}
	devQuery(t, "cases --target 16-tikv --module consistency", 0)
	for _, q := range []struct{ args, mode string }{
		{"--target 16-tikv --attached", "attached"},
		{"--target 40-dingofs-DingoStore --managed", "managed"},
		{"--mount node40:/one --mount node41:/two", "attached"},
	} {
		raw := devQuery(t, "cases list "+q.args+" --module consistency --format json", 0)
		var list compatibilityList
		if err := json.Unmarshal([]byte(raw), &list); err != nil || !list.Offline || list.Mode != q.mode || list.Ready == 0 || len(list.Cases) != list.Ready+list.Blocked {
			t.Fatal(raw, err)
		}
		found := false
		for _, row := range list.Cases {
			if row.Status == "BLOCKED" && row.Reason == "" {
				t.Fatal(row)
			}
			if row.Case == "data.fsync_visibility" && row.Status == "READY" {
				found = true
			}
		}
		if !found || q.mode == "attached" && list.Blocked == 0 {
			t.Fatal(raw)
		}
	}
	devQuery(t, "cases --target 16-tikv --attached --module unknown", 2)
	devQuery(t, "cases --mount /one --managed", 2)
}

func TestDirectBorrowedMounts(t *testing.T) {
	attachedWorkspace(t)
	t.Setenv("DINGOFS_TEST_ENVIRONMENT", "")
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "site")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	t.Setenv("DINGOFS_TEST_MOUNT_SOURCE", "DingoFS:dev")
	t.Setenv("DINGOFS_TEST_MOUNT_ROOT", "/")
	for _, q := range []string{"--mount /one --smoke", "--mount /one --mount /two --case data.fsync_visibility", "--mount node16:/one --mount node17:/one --case data.fsync_visibility"} {
		raw := devQuery(t, "plan --summary "+q, 0)
		if !strings.Contains(raw, "site") || !strings.Contains(raw, "devtest-inline") {
			t.Fatal(raw)
		}
	}
	for _, q := range []string{"--mount /one --mount /one", "--mount node:/one --worker node", "--mount node:/one --mount /two", "--mount node:/one --mount bad", "--mount user@node:/one", "--mount -proxy:/one", "--mount /one/../two"} {
		devQuery(t, "plan --summary --smoke "+q, 2)
	}
	t.Setenv("DINGOFS_TEST_MOUNT_SOURCE", "ext4")
	devQuery(t, "plan --mount /one --smoke", 2)
	t.Setenv("DINGOFS_TEST_MOUNT_SOURCE", "DingoFS:dev")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", "")
	devQuery(t, "plan --mount /one --smoke", 0)
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "")
	devQuery(t, "plan --mount /one --smoke", 2)
}
