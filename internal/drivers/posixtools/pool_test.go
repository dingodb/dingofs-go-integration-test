package posixtools

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPoolRecovery(t *testing.T) {
	c := fixture(t)
	p := newPool(c)
	p.inspect = func(ctx context.Context, m member) error {
		if m.name == "xfscratch" {
			return errors.New("busy")
		}
		return nil
	}
	ready := make(chan struct{})
	attempts := 0
	p.clean = func(ctx context.Context, m member) error {
		<-ready
		attempts++
		if attempts < 3 {
			return errResidue
		}
		return nil
	}
	go p.worker()
	ctx := context.Background()
	first, e := p.selectPair(ctx)
	if e != nil || first.Env.Filesystems["scratch"] != "xfscratch-spare-01" {
		t.Fatal(e, p.Events)
	}
	p.current = "original"
	p.release("test", errResidue)
	p.current = "later"
	p.release("scratch", nil)
	second, e := p.selectPair(ctx)
	close(ready)
	if e != nil || second.Env.Filesystems["test"] != "xftest-spare-01" || first.Env.Filesystems["test"] != "xftest" {
		t.Fatal(e, p.Events)
	}
	p.release("test", context.DeadlineExceeded)
	third, e := p.selectPair(ctx)
	p.close()
	found := false
	for _, ev := range p.Events {
		if ev.Reason == "cleanup verified" {
			found = true
			if ev.Case != "original" {
				t.Fatal(ev)
			}
		}
	}
	if !found {
		t.Fatal("missing cleanup event")
	}
	if e != nil || third.Env.Filesystems["test"] != "xftest" || attempts != 3 || p.States["xftest-spare-01"] != "QUARANTINED" {
		t.Fatal(e, p.Events)
	}
}

func TestPoolExhaustion(t *testing.T) {
	c := fixture(t)
	c.Env.Pool.Test = nil
	p := newPool(c)
	p.inspect = func(context.Context, member) error { return nil }
	p.clean = func(context.Context, member) error { return errResidue }
	go p.worker()
	if _, e := p.selectPair(context.Background()); e != nil {
		t.Fatal(e)
	}
	p.release("test", errResidue)
	if _, e := p.selectPair(context.Background()); e == nil {
		t.Fatal("exhausted pool accepted")
	}
	p.close()
	if p.States["xftest"] != "QUARANTINED" {
		t.Fatal(p.Events)
	}
	c.Env.Pool.Test = []string{"fsx-test"}
	if c.Env.Pool.validate() == nil {
		t.Fatal("shared stress member accepted")
	}
}

func TestProfiles(t *testing.T) {
	c := fixture(t)
	for profile, count := range map[string]int{"regression": 148, "known_issues": 5, "slow_recheck": 1} {
		jobs, e := c.plan(options{tool: "xfstests", profile: profile})
		if e != nil || len(jobs) != count {
			t.Fatal(profile, len(jobs), e)
		}
	}
	for _, id := range []string{"", "generic/001", "generic/488", "generic/471,generic/471", "generic/471,../001"} {
		if _, e := c.plan(options{tool: "xfstests", profile: "probe", id: id}); e == nil {
			t.Fatal(id)
		}
	}
}

func TestQualification(t *testing.T) {
	c := fixture(t)
	o := options{tool: "xfstests", profile: "probe", id: "generic/471"}
	jobs, e := c.plan(o)
	if e != nil {
		t.Fatal(e)
	}
	o.profile = "qualification"
	if _, e = c.plan(o); e == nil {
		t.Fatal("missing probe accepted")
	}
	o.probe = filepath.Join(t.TempDir(), "results.json")
	r := result{job: jobs[0], Status: "PASS", Round: 1, Cleanup: "PASS", Environment: c.Environment}
	for _, change := range []func(*result){func(v *result) { v.Environment = "other" }, func(v *result) { v.Status = "SKIP" }, func(v *result) { v.Version = "old" }, func(v *result) { v.Cleanup = "error" }, nil} {
		v := r
		if change != nil {
			change(&v)
		}
		data, _ := json.Marshal([]result{v})
		if e = os.WriteFile(o.probe, data, 0600); e != nil {
			t.Fatal(e)
		}
		planned, e := c.plan(o)
		if change != nil && e == nil {
			t.Fatal("accepted invalid probe", v)
		}
		if change == nil && (e != nil || len(planned) != 3) {
			t.Fatal(e, planned)
		}
	}
}

func TestArtifacts(t *testing.T) {
	c := fixture(t)
	p := newPool(c)
	dir := t.TempDir()
	results := []result{{job: job{Tool: "xfstests", Profile: "qualification", ID: "generic/471"}, Round: 1, Status: "PASS", Cleanup: "PASS", Duration: "5s", Replay: "posix run --case generic/471"}}
	if err := writeReports(dir, time.Now(), results, p, nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"report.html", "report.json", "pool.json", "summary.json", "qualification.txt", "junit.xml"} {
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		if name == "report.html" && !strings.Contains(string(b), "generic/471") {
			t.Fatal("missing case")
		}
	}
}

func TestRegressionVMIsolation(t *testing.T) {
	c := fixture(t)
	o := options{tool: "xfstests", profile: "regression"}
	jobs, err := c.plan(o)
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]bool{"generic/086": true, "generic/391": true, "generic/460": true}
	for _, j := range jobs {
		if (j.BlockedReason != "") != expected[j.ID] {
			t.Fatalf("unexpected host policy %+v", j)
		}
	}
	c.AllowHostVM = true
	jobs, err = c.plan(o)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		if j.BlockedReason != "" {
			t.Fatal(j)
		}
	}
}

func TestExternalRunnerAndArchive(t *testing.T) {
	c := fixture(t)
	root := t.TempDir()
	c.Env.Root = root
	c.Versions.Results = root
	c.Versions.Xfstests.Root = root
	for _, name := range []string{"xftest", "xftest-spare-01", "xfscratch"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, script string) string {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\nset -eu\n"+script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("findmnt", `echo "$(basename "$3") fuse"`)
	write("sudo", `shift
 if test "$1" = fuser; then exit 1;fi
 exec "$@"`)
	c.Versions.Xfstests.Check = write("check", `. "$HOST_OPTIONS"
 test "$TEST_DEV" = xftest-spare-01
 touch "$TEST_DIR/file"
 echo "Ran: $1"
 echo "Passed all 1 tests"`)
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	sentinel := filepath.Join(root, "xftest", "unowned")
	if err := os.WriteFile(sentinel, nil, 0600); err != nil {
		t.Fatal(err)
	}
	jobs, err := c.plan(options{tool: "xfstests", profile: "regression", id: "generic/028,generic/086"})
	if err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	if e := c.runJobs(context.Background(), jobs, &log); e == nil {
		t.Fatal("blocked case ignored")
	}
	dir := strings.Split(log.String(), "\n")[0]
	if _, e := os.Stat(sentinel); e != nil {
		t.Fatal(e)
	}
	check := func(path string) {
		b, e := os.ReadFile(filepath.Join(path, "summary.json"))
		if e != nil {
			t.Fatal(e, log.String())
		}
		var summary struct {
			Scenarios struct {
				Executions int
				Statuses   map[string]int
			} `json:"scenario_summary"`
		}
		if e = json.Unmarshal(b, &summary); e != nil || summary.Scenarios.Executions != 1 || summary.Scenarios.Statuses["BLOCKED"] != 1 || summary.Scenarios.Statuses["PASS"] != 1 {
			t.Fatal(string(b), e)
		}
	}
	check(dir)
	if err = rebuildArchive(dir, dir+"-rebuilt"); err != nil {
		t.Fatal(err)
	}
	check(dir + "-rebuilt")
	if _, e := os.Stat(filepath.Join(dir, "xfstests", "generic-086")); !os.IsNotExist(e) {
		t.Fatal("blocked case dispatched")
	}
	b, e := os.ReadFile(filepath.Join(dir, "pool.json"))
	if e != nil || !strings.Contains(string(b), "QUARANTINED") {
		t.Fatal(string(b), e)
	}
}
