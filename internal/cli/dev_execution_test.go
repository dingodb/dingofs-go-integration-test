package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/config"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
)

func TestDevBlockedReport(t *testing.T) {
	attachedWorkspace(t)
	var log bytes.Buffer
	code := Main(t.Context(), strings.Fields("devtest run --smoke --cache-flag log_v=3"), io.Discard, &log)
	if code != 2 {
		t.Fatal(log.String())
	}
	files, _ := filepath.Glob("results/devtest/*/report.html")
	if len(files) != 1 {
		t.Fatal(files, log.String())
	}
	page, err := os.ReadFile(files[0])
	if err != nil || !bytes.Contains(page, []byte("BLOCKED")) || !bytes.Contains(page, []byte("no isolated cache target")) {
		t.Fatal(err, log.String())
	}
}
func TestDevCheckpointAndFinalStatus(t *testing.T) {
	t.Chdir(t.TempDir())
	x, err := newExecution([]string{"cache", "<script>"})
	if err != nil {
		t.Fatal(err)
	}
	step := steptrace.Record{Status: "START", Identity: steptrace.Identity{InstanceID: "i", CaseID: "case"}, Info: steptrace.Info{ID: "s", Attempt: 1}}
	x.checkpoint(step)
	read := func() devExecution {
		var got devExecution
		b, e := os.ReadFile(filepath.Join(x.dir, "report.json"))
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, &got); e != nil {
			t.Fatal(e)
		}
		return got
	}
	if got := read(); len(got.Pending) != 1 || got.Pending[0].Status != "UNKNOWN" || got.State != "INCOMPLETE" {
		t.Fatal(got)
	}
	step.Status = "PASS"
	x.checkpoint(step)
	if len(read().Pending) != 0 {
		t.Fatal("finished step marked unknown")
	}
	x.problem(io.ErrUnexpectedEOF)
	if code := x.finish(130, io.Discard); code != 130 || read().State != "INTERRUPTED" {
		t.Fatal(code)
	}
	html, _ := os.ReadFile(filepath.Join(x.dir, "report.html"))
	if bytes.Contains(html, []byte("<script>")) {
		t.Fatal("unescaped scope")
	}
}
func TestDevBuildCoverageUsesSessionEvidence(t *testing.T) {
	t.Chdir(t.TempDir())
	x, err := newExecution(nil)
	if err != nil {
		t.Fatal(err)
	}
	h := strings.Repeat("a", 64)
	x.Checks = []buildCheck{{address: "user@worker", Host: "worker", Component: "cache", Binary: "/bin/cache", Actual: h, Expected: h, Requested: map[string]string{"log_v": "3"}}}
	x.required["cache"] = true
	x.Planned = []plannedSelection{{Tasks: 1}, {Tasks: 1, Components: []string{"cache"}}}
	o := runner.Options{Development: &config.Development{}}
	c := report.CaseResult{GroupID: "g", SessionID: "session", Status: report.Pass, ID: "test", StepExecutions: []steptrace.Record{{Status: "PASS"}}}
	// Leave the parent unfinished to exercise only the process linkage here.
	r := report.Report{Cases: []report.CaseResult{c}, Errors: []string{"simulated unrelated batch failure"}}
	if err = x.record(r, o); err != nil || x.Verified["cache"] != 0 {
		t.Fatal(err, x.Verified)
	}
	if x.finish(0, io.Discard) == 0 {
		t.Fatal("borrowed cache counted")
	}
	flags := map[string]string{"log_v": "3"}
	p := executor.LaunchProof{PID: 42, Token: "abc", Binary: "/bin/cache", ActualSHA256: h, ExpectedSHA256: h, Observed: flags}
	n := cachegroup.NodeResource{Node: cachegroup.Node{Host: "user@worker"}, ConfigFile: &configfile.Snapshot{Flags: flags}, Launches: []executor.LaunchProof{p, p}}
	r.Cases[0].CacheSession = &cachegroup.SessionEvidence{Resources: []cachegroup.NodeResource{n}}
	if err = x.record(r, o); err != nil || x.Verified["cache"] != 1 {
		t.Fatal(err, x.Verified)
	}
	r.Cases[0].Status = report.Blocked
	if err = x.record(r, o); err != nil || x.Verified["cache"] != 1 || !strings.Contains(x.Batches[len(x.Batches)-1].Cases[0].CacheUse, "未通过验证") {
		t.Fatal("blocked cache preparation counted as verified coverage", err)
	}
	r.Cases[0].Status = report.Pass
	n.Launches[1].ActualSHA256 = "changed"
	if err = x.record(r, o); err == nil || x.Verified["cache"] != 1 {
		t.Fatal("restart mismatch accepted")
	}
	n.Launches[1] = p
	n.Launches[1].Observed = map[string]string{"log_v": "2"}
	if err = x.record(r, o); err == nil {
		t.Fatal("wrong observed flag accepted")
	}
}

func TestDevCheckpointSurvivesKilledProcess(t *testing.T) {
	if os.Getenv("DINGO_TEST_CHECKPOINT_CHILD") == "yes" {
		x, err := newExecution(nil)
		if err != nil {
			t.Fatal(err)
		}
		s := steptrace.Record{Identity: steptrace.Identity{RunID: "batch", CaseID: "case", InstanceID: "inst"}, Info: steptrace.Info{ID: "read", Attempt: 1}, Status: "START"}
		x.checkpoint(s)
		s.Status = "FAIL"
		s.HelperEvents = []steptrace.HelperEvent{{Op: "read", ResponseKnown: true, Calls: []steptrace.FileCall{{API: "File.Read", FD: 3}}}}
		x.checkpoint(s)
		s.Attempt = 2
		s.HelperEvents = nil
		s.Status = "START"
		x.checkpoint(s)
		if x.saveErr != nil {
			t.Fatal(x.saveErr)
		}
		_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
		t.Fatal("expected termination")
	}
	t.Chdir(t.TempDir())
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.CommandContext(t.Context(), bin, "-test.run=^TestDevCheckpointSurvivesKilledProcess$")
	child.Env = append(os.Environ(), "DINGO_TEST_CHECKPOINT_CHILD=yes")
	if out, err := child.CombinedOutput(); err == nil || child.ProcessState == nil || child.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("%v %s", err, out)
	}
	files, _ := filepath.Glob("results/devtest/*/report.json")
	if len(files) != 1 {
		t.Fatal(files)
	}
	var x devExecution
	b, err := os.ReadFile(files[0])
	if err != nil || json.Unmarshal(b, &x) != nil || x.State != "INCOMPLETE" || len(x.Completed) != 1 || x.Completed[0].Step.Status != "FAIL" || len(x.Pending) != 1 || x.Pending[0].Attempt != 2 || x.Pending[0].Status != "UNKNOWN" {
		t.Fatal(err, string(b))
	}
	dir := filepath.Dir(files[0])
	page, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	detail, _ := os.ReadFile(filepath.Join(dir, x.Completed[0].File))
	if !bytes.Contains(page, []byte(x.Completed[0].File)) || !bytes.Contains(detail, []byte("File.Read")) {
		t.Fatal("missing operation evidence")
	}
}

func TestDevOutputAttachment(t *testing.T) {
	t.Chdir(t.TempDir())
	x, err := newExecution(nil)
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(t.TempDir(), "command")
	if err = os.WriteFile(script, []byte("#!/bin/sh\ncat <<'END'\npassword=hidden-example\n"+strings.Repeat("ordinary\n", 80)+"END\necho warning >&2\nexit 7\n"), 0700); err != nil {
		t.Fatal(err)
	}
	var c executor.CommandProof
	if _, err = executor.ObservedCommand(t.Context(), script, nil, &c); err == nil || c.Exit == nil || *c.Exit != 7 || c.Stderr != "warning\n" {
		t.Fatal(err, c)
	}
	p := executor.LaunchProof{Commands: []executor.CommandProof{c}}
	if err = x.attachOutput(&p); err != nil {
		t.Fatal(err)
	}
	c = p.Commands[0]
	x.Batches = []devBatch{{Cases: []devCase{{Launches: []devLaunch{{Proof: p}}}}}}
	if err = x.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(x.dir, c.StdoutFile))
	page, _ := os.ReadFile(filepath.Join(x.dir, "report.html"))
	if err != nil || c.StdoutBody != "" || bytes.Count(data, []byte("ordinary")) != 80 || !bytes.Contains(page, []byte(c.StdoutFile)) || bytes.Contains(append(page, data...), []byte("hidden-example")) {
		t.Fatal("invalid attachment", err)
	}
}
