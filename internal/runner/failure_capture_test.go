package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func TestFailureLogsKeepCompletedPeersOnTimeout(t *testing.T) {
	group := environment.GroupSpec{ID: "batch", SessionID: "session", Clients: []environment.ClientSpec{
		{Role: "reader", Host: "fast"}, {Role: "writer", Host: "slow"},
	}}
	client := func(role, host, session string) report.ClientConfigEvidence {
		return report.ClientConfigEvidence{GroupID: group.ID, SessionID: session,
			Role: role, Host: host, Status: "generated", Snapshot: &configfile.Snapshot{
				Kind: "generated_config", SHA256: role, Flags: map[string]string{"log_dir": "/" + role},
			}}
	}
	configs := []report.ClientConfigEvidence{
		client("reader", "fast", "another-session"),
		client("reader", "fast", group.SessionID),
		client("writer", "slow", group.SessionID),
	}
	var calls atomic.Int32
	read := func(ctx context.Context, host executor.RemoteEndpoint, s configfile.Snapshot) (string, string) {
		calls.Add(1)
		if host.Host == "slow" {
			<-ctx.Done()
			return "", "too late"
		}
		return "reader detail", "captured"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	logs := captureLogs(ctx, group, configs, read)
	if len(logs) != 3 || calls.Load() != 2 || logs[0].Directory != "/writer" || logs[0].ConfigSHA256 != "writer" ||
		!strings.Contains(logs[0].Note, "超时") || logs[1].Text != "reader detail" || logs[1].Host != "fast" ||
		logs[2].Text != "" || !strings.Contains(logs[2].Note, "未确认") {
		t.Fatalf("logs = %+v, remote reads = %d", logs, calls.Load())
	}
}

func TestFailureLogsBoundedOwnedOnly(t *testing.T) {
	root := t.TempDir()
	log := filepath.Join(root, "log")
	if err := os.Mkdir(log, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(log, "console.log")
	write := func(v string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("too-old\n" + strings.Repeat("logline\n", 1100) + "token=private-data\nhttps://private-url\nclient timed out\n")
	local := report.ClientConfigEvidence{Status: "generated", Role: "reader", Snapshot: &configfile.Snapshot{Kind: "generated_config", Path: filepath.Join(root, "client.conf"), Flags: map[string]string{"log_dir": log}}}
	remote, attached := local, local
	remote.Host = "remote"
	attached.Status = "attached"
	logs := collectFailureLogs(environment.GroupSpec{}, []report.ClientConfigEvidence{attached, remote, local})
	if len(logs) != 2 || logs[1].Text != "" || logs[1].Host != "remote" || !strings.Contains(logs[0].Text, "client timed out") || strings.Contains(logs[0].Text, "private") || strings.Contains(logs[0].Text, "too-old") || strings.Count(logs[0].Text, "\n") >= 40 {
		t.Fatal(logs)
	}
	if text, _ := configfile.ConsoleTail(local.Snapshot.Path, filepath.Join(root, "elsewhere")); text != "" {
		t.Fatal("read a different directory")
	}
	write("token=" + strings.Repeat("x", configfile.MaxConsoleTail+100))
	if text, _ := configfile.ConsoleTail(local.Snapshot.Path, log); text != "" {
		t.Fatal("leaked partial sensitive line")
	}
	if err := os.Rename(file, filepath.Join(log, "target")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(log, "target"), []byte("unrelated"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("target", file); err != nil {
		t.Fatal(err)
	}
	if text, _ := configfile.ConsoleTail(local.Snapshot.Path, log); text != "" {
		t.Fatal("followed link")
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(log, "target"), file); err != nil {
		t.Fatal(err)
	}
	if text, _ := configfile.ConsoleTail(local.Snapshot.Path, log); text != "" {
		t.Fatal("read hard link")
	}
	if err := os.Remove(filepath.Join(log, "target")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(log, filepath.Join(root, "other")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other", log); err != nil {
		t.Fatal(err)
	}
	if text, _ := configfile.ConsoleTail(local.Snapshot.Path, log); text != "" {
		t.Fatal("followed log directory link")
	}
}
