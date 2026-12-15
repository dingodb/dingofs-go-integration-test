package evidence

import (
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/report"
)

func TestReplayRequiresObservedHandoff(t *testing.T) {
	n, z := uint64(1), uint64(0)
	c := report.CaseResult{ID: "data.writeback_restart_recovery", Remount: &report.RemountEvidence{
		CacheBefore: "cache", CacheAfter: "cache", StageBefore: &n, StageAfter: &z, BeforeWriter: report.ClientLifecycleIdentity{PID: 1}, AfterWriter: report.ClientLifecycleIdentity{PID: 2},
	}, StageFiles: []report.StageFileEvidence{
		{Phase: "before-rewrite", PID: 1, CacheDir: "cache", Pending: []string{"old"}},
		{Phase: "before-restart", PID: 1, CacheDir: "cache", Pending: []string{"old", "new"}},
		{Phase: "old-writer-stopped", PID: 1, CacheDir: "cache", Pending: []string{"new"}},
		{Phase: "replacement-writer", PID: 2, CacheDir: "cache", Uploaded: []string{"new"}},
	}}
	if err := recovery(c); err != nil {
		t.Fatal(err)
	}
	c.StageFiles[3].Uploaded = []string{"other"}
	if recovery(c) == nil {
		t.Fatal("unrelated upload accepted")
	}
	c.StageFiles[3].Uploaded = []string{"new"}
	c.StageFiles[2].Pending = []string{"old"}
	if recovery(c) == nil {
		t.Fatal("old cache block treated as a test write")
	}
	c.StageFiles[2].Pending = []string{"new"}
	c.StageFiles[3].PID = 1
	if recovery(c) == nil {
		t.Fatal("old writer accepted as replacement")
	}
}

func TestCrashBoundaryRequiresConfirmedExitAndCacheIdentity(t *testing.T) {
	now := time.Now()
	old := report.ClientLifecycleIdentity{PID: 1, StartToken: "old"}
	cache := report.CacheIdentity{Device: 1, Inode: 7}
	f := &report.ClientCrashEvidence{Signal: "SIGKILL", Target: old, StartedAt: now, ExitedAt: &now, HelpersExited: true, CacheBefore: cache, CacheAfter: &cache}
	c := report.CaseResult{ID: "data.fsync_crash_recovery", Remount: &report.RemountEvidence{BeforeWriter: old, AfterWriter: report.ClientLifecycleIdentity{PID: 2}, Crash: f}}
	if err := recovery(c); err != nil {
		t.Fatal(err)
	}
	f.ExitedAt = nil
	if recovery(c) == nil {
		t.Fatal("missing confirmed exit")
	}
	f.ExitedAt = &now
	cache.Inode++
	if recovery(c) == nil {
		t.Fatal("cache replaced")
	}
}

func TestLifecycleReconciliationDistinguishesRollbackAndLeak(t *testing.T) {
	n := &report.ClientLifecycleCounts{Started: 1, Released: 1, ReleasedMounts: 1}
	r := report.Report{RunID: "a", EnvironmentLock: &envlock.State{EnvironmentID: "env", Owner: envlock.Owner{RunID: "a"}, Status: "ready"}, Groups: []report.GroupResult{{State: "Closed", ClientLifecycle: n}}}
	if !Released(r, "env") {
		t.Fatal("rolled back before becoming ready")
	}
	n.ReadyMounts = 2
	if Released(r, "env") {
		t.Fatal("missing unmount accepted")
	}
	n.ReadyMounts = 1
	n.Released = 0
	if Released(r, "env") {
		t.Fatal("missing client release accepted")
	}
	n.Released = 1
	r.Cases = []report.CaseResult{{CacheSession: &cachegroup.SessionEvidence{Quarantined: true}}}
	if Released(r, "env") {
		t.Fatal("ignored cache quarantine")
	}
	r.Cases = nil
	r.EnvironmentLock.Owner.RunID = "b"
	if Released(r, "env") {
		t.Fatal("foreign lease")
	}
}

func TestFilesystemNeedsAnExplicitFinalState(t *testing.T) {
	for status, safe := range map[string]bool{"existing-verified": true, "deleted": true, "retained": true, "created": false, "checking": false, "unknown": false, "delete-intent": false, "retained-uncertain": false} {
		r := report.Report{Environment: map[string]string{"batch.filesystem": `{"status":"` + status + `"}`}}
		if (Resources(r) == nil) != safe {
			t.Errorf("incorrect release policy for %q", status)
		}
	}
}
