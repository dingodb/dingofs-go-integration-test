package executor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/configfile"
)

func TestRetentionLifetimeAndPreview(t *testing.T) {
	root := t.TempDir()
	now := time.Now().UTC()
	w := configfile.NewWorkspace(now, strings.Repeat("a", 32), strings.Repeat("b", 32), "writeback--disk")
	role, err := w.RoleDir("client1")
	if err != nil {
		t.Fatal(err)
	}
	var records []ClosedArtifact
	add := func(rel string, failed bool) string {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		records = append(records, ClosedArtifact{Relative: rel, Failed: failed})
		return path
	}
	log := add(filepath.Join(role, "start-01", "log"), false)
	cache := add(filepath.Join(role, "start-01", "cache"), false)
	failed := add(filepath.Join(role, "start-02", "log"), true)
	remote := add(filepath.Join("artifacts", w.Session, "member1", "log"), false)
	legacy := filepath.Join(root, "runtime-"+w.Run, "log")
	if err := os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	q := RetentionRequest{Policy: configfile.Retention{SuccessDays: 3, FailureDays: 7, ClearCache: true, Automatic: true}, Apply: true, Roots: map[string][]ClosedArtifact{root: records}}
	sweep := func(days int, want int) {
		t.Helper()
		result, err := retainLocal(t.Context(), q, now.Add(time.Duration(days)*24*time.Hour))
		if err != nil || len(result.Warnings) > 0 || result.Eligible != want || q.Apply && result.Removed != want || !q.Apply && result.Removed != 0 {
			t.Fatal(result, err)
		}
	}
	sweep(0, 1)
	if _, err = os.Stat(cache); !os.IsNotExist(err) {
		t.Fatal("cache not released")
	}
	q.Roots[root] = nil
	q.Apply = false
	sweep(3, 2)
	if _, err = os.Stat(log); err != nil {
		t.Fatal("preview modified data")
	}
	q.Apply = true
	sweep(3, 2)
	for _, p := range []string{log, remote} {
		if _, err = os.Stat(p); !os.IsNotExist(err) {
			t.Fatal("expired log retained")
		}
	}
	if _, err = os.Stat(failed); err != nil {
		t.Fatal("failed log removed early")
	}
	sweep(7, 1)
	sweep(8, 0)
	if _, err = os.Stat(legacy); err != nil {
		t.Fatal("legacy tree removed")
	}
}

func TestRetentionProtectsStageAndRedirects(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	w := configfile.NewWorkspace(now, strings.Repeat("a", 32), strings.Repeat("c", 32), "fs")
	role, _ := w.RoleDir("client1")
	rel := filepath.Join(role, "start-01")
	stage := filepath.Join(root, rel, "cache", "0", "stage")
	if err := os.MkdirAll(stage, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(stage, "pending")
	if err := os.WriteFile(file, []byte("pending"), 0600); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(root, rel, "log")
	if err := os.Mkdir(log, 0700); err != nil {
		t.Fatal(err)
	}
	q := RetentionRequest{Policy: configfile.Retention{SuccessDays: 1, FailureDays: 2, ClearCache: true, Automatic: true}, Apply: true, Roots: map[string][]ClosedArtifact{root: {
		{Relative: filepath.Join(rel, "cache")}, {Relative: filepath.Join(rel, "log")}, {Relative: "../outside/log"}, {Relative: filepath.Join(rel, "cache"), Failed: true},
	}}}
	result, err := retainLocal(t.Context(), q, now)
	if err != nil || result.Removed != 0 || len(result.Warnings) != 3 {
		t.Fatal(result, err)
	}
	if err = os.Remove(log); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(stage, log); err != nil {
		t.Fatal(err)
	}
	q.Roots[root] = nil
	result, err = retainLocal(t.Context(), q, now.Add(48*time.Hour))
	if err != nil || result.Removed != 0 || len(result.Warnings) != 2 {
		t.Fatal(result, err)
	}
	if _, err = os.Stat(file); err != nil {
		t.Fatal("stage data lost")
	}
}
func TestDynamicLaunchLayout(t *testing.T) {
	root := t.TempDir()
	w := configfile.NewWorkspace(time.Date(2026, 12, 18, 8, 12, 4, 0, time.UTC), strings.Repeat("a", 32), strings.Repeat("b", 32), "writeback-limited--triple")
	rel, err := w.RoleDir("client2")
	if err != nil {
		t.Fatal(err)
	}
	if rel != "runs/20261218-161204-"+w.Run+"/sessions/writeback-limited-"+w.Session+"/client2" {
		t.Fatal(rel)
	}
	r := LocalPreparation{WorkRoot: filepath.Join(root, rel), Workspace: w, Role: "client2", SessionID: w.Session}
	first, err := prepareLocal(r)
	if err != nil {
		t.Fatal(err)
	}
	r.SessionID += "-r1"
	second, err := prepareLocal(r)
	if err != nil {
		t.Fatal(err)
	}
	if first.ConfigPath != filepath.Join(root, rel, "start-01", "client.conf") || second.LogDir != filepath.Join(root, rel, "start-02", "log") {
		t.Fatal(first, second)
	}
	if _, err = prepareLocal(r); err == nil {
		t.Fatal("occupied generation reused")
	}
}
