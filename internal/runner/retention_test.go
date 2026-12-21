package runner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

func TestRetentionAfterVerifiedShutdown(t *testing.T) {
	now := time.Now().UTC()
	paths := configfile.Paths{CacheRoot: t.TempDir(), LogRoot: t.TempDir()}
	g := environment.GroupSpec{Mode: "managed", ID: "group", WorkRoot: t.TempDir(), Clients: []environment.ClientSpec{{Role: "client1", PortRange: []int{34000, 34100}, Paths: paths}}}
	w := configfile.NewWorkspace(now, ID(), ID(), g.ID)
	role, err := w.RoleDir("client1")
	if err != nil {
		t.Fatal(err)
	}
	path := func(kind string) string { return filepath.Join(paths.Root(g.WorkRoot, kind), role, "start-01", kind) }
	for _, kind := range []string{"cache", "mount", "log"} {
		if err := os.MkdirAll(path(kind), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path("client.conf"), []byte("--cache_dir="+path("cache")+"\n--log_dir="+path("log")+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	snap, err := configfile.Inspect(path("client.conf"))
	if err != nil {
		t.Fatal(err)
	}
	e := report.ClientConfigEvidence{GroupID: g.ID, SessionID: w.Session, Role: "client1", Status: "generated", ResourceID: w.Session + "-client1", StoppedAt: now, Snapshot: &snap, Mount: path("mount")}
	r := report.Report{RunID: w.Run, StartedAt: now, Groups: []report.GroupResult{{GroupID: g.ID, SessionID: w.Session, State: "Closed"}}, ClientConfigs: []report.ClientConfigEvidence{e}, Environment: map[string]string{}}
	size := func(failed bool) int {
		b := artifactBatch{}
		b.collect(r, g, now, failed)
		n := 0
		for _, roots := range b {
			for _, items := range roots {
				n += len(items)
			}
		}
		return n
	}
	if size(true) != 3 || size(false) != 4 {
		t.Fatal("wrong artifact set")
	}
	r.Groups[0].State = "Quarantined"
	if size(false) != 0 {
		t.Fatal("unverified resources")
	}
	r.Groups[0].State = "Closed"
	r.ClientConfigs[0].StoppedAt = time.Time{}
	if size(false) != 0 {
		t.Fatal("live client")
	}
	r.ClientConfigs[0] = e
	retainRun(t.Context(), &r, []groupOutcome{{Started: true, Report: r, Candidate: groupCandidate{Spec: g}}}, configfile.Retention{SuccessDays: 3, FailureDays: 7, Automatic: true, ClearCache: true}, nil)
	if _, err := os.Stat(path("cache")); !os.IsNotExist(err) {
		t.Fatal(r.Environment)
	}
	for _, kind := range []string{"log", "mount", "client.conf"} {
		if _, err := os.Stat(path(kind)); err != nil {
			t.Fatal(err)
		}
	}
}
