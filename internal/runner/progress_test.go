package runner

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"dingofs-test/internal/envlock"
	"dingofs-test/internal/report"
)

func readProgress(t *testing.T, dir string) progressIndex {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index progressIndex
	if err = json.Unmarshal(raw, &index); err != nil {
		t.Fatal(err)
	}
	for _, task := range index.Tasks {
		if task.State != "recorded" {
			continue
		}
		if task.Result != task.Instance+"-result.json" {
			t.Fatal("result path")
		}
		raw, err = os.ReadFile(filepath.Join(dir, task.Result))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != task.SHA {
			t.Fatal("invalid result digest", err)
		}
		var item struct {
			Run       string `json:"run_id"`
			Selection string `json:"selection_digest"`
			Case      report.CaseResult
		}
		if err = json.Unmarshal(raw, &item); err != nil {
			t.Fatal(err)
		}
		c := item.Case
		if item.Run != index.Run || item.Selection != index.Selection || c.SessionID != task.Session || c.GroupID != task.Group ||
			c.ID != task.Case || c.InstanceID != task.Instance || c.Status != task.Observed {
			t.Fatal("mismatched task", task)
		}
	}
	return index
}

func TestProgressSurvivesControllerKill(t *testing.T) {
	const key = "DINGOFS_PROGRESS_TEST_DIR"
	spec := envlock.Spec{ID: "crash"}
	ctx := context.Background()
	if dir := os.Getenv(key); dir != "" {
		spec.Directory = dir
		r := report.Report{RunID: ID(), SelectionDigest: strings.Repeat("a", 64)}
		for _, name := range []string{"first", "second", "last"} {
			r.Cases = append(r.Cases, report.CaseResult{GroupID: "group", ID: name, SessionID: ID(), InstanceID: ID(), Status: report.Inconclusive})
		}
		lease, err := envlock.Acquire(ctx, spec, envlock.Owner{RunID: r.RunID, Action: "run"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer lease.Close(true, "")
		if err = lease.SetInventory(map[string]string{"run_id": r.RunID}); err != nil {
			t.Fatal(err)
		}
		if err = report.WriteJSON(dir, r); err != nil {
			t.Fatal(err)
		}
		p, err := newProgress(dir, r, func() {})
		if err != nil {
			t.Fatal(err)
		}
		if err = p.record(r.Cases[0], false); err != nil {
			t.Fatal(err)
		}
		r.Cases[0].Status = report.Fail
		if err = p.record(r.Cases[0], true); err != nil {
			t.Fatal(err)
		}
		if err = p.record(r.Cases[1], false); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "started"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(30 * time.Second)
		return
	}
	dir := t.TempDir()
	spec.Directory = dir
	cmd := exec.Command(os.Args[0], "-test.run=^TestProgressSurvivesControllerKill$")
	cmd.Env = append(os.Environ(), key+"="+dir)
	cmd.Stderr, cmd.Stdout = os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "started")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not publish progress")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child exited normally")
	}
	index := readProgress(t, dir)
	if index.Final || index.Tasks[0].Observed != report.Fail || index.Tasks[1].State != "running" ||
		index.Tasks[1].Observed != "" || index.Tasks[2].State != "pending" {
		t.Fatal(index)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "report.json"))
	var r report.Report
	if err != nil || json.Unmarshal(raw, &r) != nil || r.Cases[0].Status != report.Inconclusive || !r.FinishedAt.IsZero() {
		t.Fatal("partial report promoted")
	}
	s, err := envlock.Status(spec)
	if err != nil || s.Status != "running" || s.Held || s.Owner.RunID != index.Run || s.Recovery == nil {
		t.Fatal("lost lock state", err)
	}
	l, err := envlock.AcquireWithRecovery(ctx, spec, envlock.Owner{RunID: ID(), Action: "run"}, nil, func(_ context.Context, prev envlock.Owner, data json.RawMessage) error {
		if prev.RunID != index.Run || !strings.Contains(string(data), index.Run) {
			return fmt.Errorf("owner mismatch")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = l.Close(true, ""); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentProgressAndPersistenceFailure(t *testing.T) {
	r := report.Report{RunID: ID(), SelectionDigest: strings.Repeat("b", 64)}
	for i := range 12 {
		r.Cases = append(r.Cases, report.CaseResult{GroupID: fmt.Sprint(i), ID: "case", SessionID: ID(), InstanceID: ID(), Status: report.Pass})
	}
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p, err := newProgress(dir, r, cancel)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, c := range r.Cases {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := p.record(c, false); err != nil {
				t.Error(err)
				return
			}
			if err := p.record(c, true); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if readProgress(t, dir).Final {
		t.Fatal("marked final too early")
	}
	if err = p.finalize(r); err != nil {
		t.Fatal(err)
	}
	final := readProgress(t, dir)
	if !final.Final || len(final.Tasks) != 12 {
		t.Fatal("lost concurrent updates")
	}
	for _, task := range final.Tasks {
		if task.State != "recorded" {
			t.Fatal(task)
		}
	}

	p, err = newProgress(t.TempDir(), r, cancel)
	if err != nil {
		t.Fatal(err)
	}
	if err = p.record(r.Cases[0], false); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(filepath.Join(p.output, r.Cases[0].InstanceID+"-result.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if p.record(r.Cases[0], true) == nil || ctx.Err() == nil || p.finalize(r) == nil {
		t.Fatal("unwritable result ignored")
	}
	if index := readProgress(t, p.output); index.Final || index.Tasks[0].State != "running" {
		t.Fatal("published missing result")
	}
}

func TestFinalProgressFailureInvalidatesReport(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	r := report.Report{RunID: ID(), SchemaVersion: 3, StartedAt: now, FinishedAt: now.Add(time.Second), SuiteComplete: true,
		Cases: []report.CaseResult{{ID: "case", GroupID: "g", InstanceID: ID(), SessionID: ID(), Status: report.Pass}}}
	p, err := newProgress(dir, r, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if err = p.record(r.Cases[0], false); err != nil {
		t.Fatal(err)
	}
	if err = p.record(r.Cases[0], true); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "progress.json")
	if err = os.Rename(path, path+".previous"); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err = writeRunFinal(dir, &r, p); err == nil || !strings.Contains(err.Error(), "finalize case progress") || r.ExitCode() != 2 || r.SuiteComplete {
		t.Fatalf("misreported finalization failure: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "report.json"))
	var final report.Report
	if err != nil || json.Unmarshal(raw, &final) != nil || final.ExitCode() != 2 || final.SuiteComplete {
		t.Fatal("on-disk report still successful")
	}
}
