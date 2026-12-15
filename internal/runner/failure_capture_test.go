package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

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
