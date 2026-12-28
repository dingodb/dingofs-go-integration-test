package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func readPhaseJournal(t *testing.T, dir string) []report.PhaseRecord {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "instance-phases.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Fatalf("incomplete phase journal: %q", data)
	}
	var records []report.PhaseRecord
	for _, line := range bytes.Split(data[:len(data)-1], []byte{'\n'}) {
		var rec report.PhaseRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			t.Fatal(err)
		}
		if rec.At.IsZero() || rec.RunID != "run" || rec.SessionID != "session" || rec.InstanceID != "instance" || rec.CaseID != "data.fsync_visibility" || rec.ActorID == "" || rec.TaskID == "" {
			t.Fatalf("missing journal identity: %+v", rec)
		}
		records = append(records, rec)
	}
	return records
}

func phaseSpec(dir string) executor.StartSpec {
	return executor.StartSpec{OutputDir: dir, RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client1", RequestTimeout: time.Second}
}

func TestFsyncPhaseJournalSurvivesControllerExit(t *testing.T) {
	const childDir = "DINGOFS_PHASE_JOURNAL_CHILD_DIR"
	if dir := os.Getenv(childDir); dir != "" {
		j, err := newPhaseJournal(phaseSpec(dir), "data.fsync_visibility")
		if err != nil {
			t.Fatal(err)
		}
		for _, state := range []string{"intent", "succeeded"} {
			if err := j.record(report.PhaseRecord{Phase: "sync-open", State: state, ActorID: "client1", TaskID: "write_sync"}); err != nil {
				t.Fatal(err)
			}
		}
		if err := j.record(report.PhaseRecord{Phase: "reader-open", State: "intent", ActorID: "client2", TaskID: "read"}); err != nil {
			t.Fatal(err)
		}
		// A hard kill bypasses final reports and deferred file closes.
		if err := syscall.Kill(os.Getpid(), syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestFsyncPhaseJournalSurvivesControllerExit$")
	cmd.Env = append(os.Environ(), childDir+"="+dir)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("unexpected controller exit: %v\n%s", err, out)
	}
	records := readPhaseJournal(t, dir)
	if len(records) != 3 || records[0].State != "intent" || records[1].State != "succeeded" || records[2].Phase != "reader-open" || records[2].State != "intent" {
		t.Fatalf("lost or invented progress after exit: %+v", records)
	}
}

func TestFsyncJournalPersistsStartupFailure(t *testing.T) {
	dir := t.TempDir()
	spec := phaseSpec(dir)
	c, _ := cases.Lookup("data.fsync_visibility")
	result, _, cleanup := runDualCase(context.Background(), filepath.Join(dir, "missing-helper"), executor.RemoteEndpoint{}, executor.RemoteEndpoint{}, spec, spec, c, 1, time.Second, "final-consistency", nil, time.Second, "stages")
	if result.Status != report.Error || result.PhaseJournal != "instance-phases.jsonl" || result.FsyncExecution != "stages" || cleanup != nil {
		t.Fatalf("startup failure: %+v, cleanup=%v", result, cleanup)
	}
	records := readPhaseJournal(t, dir)
	if len(records) != 2 || records[0].Phase != "startup" || records[0].State != "intent" || records[1].State != "failed" || records[1].Error == "" {
		t.Fatalf("incorrect startup or spurious cleanup: %+v", records)
	}
}

func TestFsyncJournalExistingInstanceRetainsEarlierEvidence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "instance-phases.jsonl")
	if err := os.WriteFile(path, []byte("previous run\n"), 0600); err != nil {
		t.Fatal(err)
	}
	spec := phaseSpec(dir)
	c, _ := cases.Lookup("data.fsync_visibility")
	result, events, cleanup := runDualCase(context.Background(), "missing-helper", executor.RemoteEndpoint{}, executor.RemoteEndpoint{}, spec, spec, c, 1, time.Second, "final-consistency", nil, time.Second, "")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "previous run\n" || result.Status != report.Error || result.PhaseJournal != "" || events != nil || cleanup != nil {
		t.Fatalf("journal collision: %q err=%v result=%+v cleanup=%v", data, err, result, cleanup)
	}
}

func TestFsyncJournalWritesCleanupFailureAndRetainsActorError(t *testing.T) {
	dir := t.TempDir()
	j, err := newPhaseJournal(phaseSpec(dir), "data.fsync_visibility")
	if err != nil {
		t.Fatal(err)
	}
	defer j.file.Close()
	closeErr := errors.New("close rejected")
	err = j.closeActor("client2", time.Second, func(context.Context) error { return closeErr })
	if !errors.Is(err, closeErr) {
		t.Fatalf("lost actor close error: %v", err)
	}
	records := readPhaseJournal(t, dir)
	if len(records) != 2 || records[0].Phase != "cleanup" || records[0].State != "intent" || records[1].State != "failed" || records[1].Error != closeErr.Error() {
		t.Fatalf("incorrect cleanup evidence: %+v", records)
	}
}

func TestFsyncJournalFailureStillClosesActor(t *testing.T) {
	j, err := newPhaseJournal(phaseSpec(t.TempDir()), "data.fsync_visibility")
	if err != nil {
		t.Fatal(err)
	}
	if err := j.file.Close(); err != nil {
		t.Fatal(err)
	}
	called := false
	err = j.closeActor("client1", time.Second, func(ctx context.Context) error {
		called = ctx.Err() == nil
		return nil
	})
	r := report.CaseResult{Status: report.Pass}
	j.finish(&r, nil)
	if !called || err != nil || j.err == nil || r.Status != report.Error || len(r.Errors) == 0 {
		t.Fatalf("close called=%t, actor error=%v, journal error=%v", called, err, j.err)
	}
}

func TestFsyncJournalCancelledBeforeHandshakeDispatch(t *testing.T) {
	dir := t.TempDir()
	spec := phaseSpec(dir)
	c, _ := cases.Lookup("data.fsync_visibility")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// /bin/true exits immediately; the cancelled handshake cannot send a frame.
	r, _, cleanup := runDualCase(ctx, "/bin/true", executor.RemoteEndpoint{}, executor.RemoteEndpoint{}, spec, spec, c, 1, time.Second, "final-consistency", nil, time.Second, "stages")
	records := readPhaseJournal(t, dir)
	if r.Status != report.CancelledStatus || cleanup != nil || len(records) != 2 || records[1].State != "failed" || records[1].Error == "" {
		t.Fatalf("confirmed pre-dispatch cancellation: %+v cleanup=%v records=%+v", r, cleanup, records)
	}
}

func TestFsyncJournalClassifiesLifecycleEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, state string
		err         error
		errno       int
	}{
		{"timed out before dispatch", "failed", context.DeadlineExceeded, 0},
		{"acknowledgement lost", "unknown", errors.Join(executor.ErrMutationUnknown, errors.New("wrong response identity")), 0},
		{"unconfirmed helper exit", "unknown", &executor.ResidualError{}, 0},
		{"target errno returned", "failed", syscall.EACCES, int(syscall.EACCES)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			j, err := newPhaseJournal(phaseSpec(dir), "data.fsync_visibility")
			if err != nil {
				t.Fatal(err)
			}
			defer j.file.Close()
			err = j.closeActor("client2", time.Second, func(context.Context) error { return tc.err })
			records := readPhaseJournal(t, dir)
			if !errors.Is(err, tc.err) || len(records) != 2 || records[1].State != tc.state || records[1].Errno != tc.errno {
				t.Fatalf("cleanup error=%v records=%+v", err, records)
			}
		})
	}
}
