package executor_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/payload"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func fsyncRunnerFixture(t *testing.T) (dir, shared string) {
	t.Helper()
	dir = t.TempDir()
	shared = filepath.Join(dir, "shared")
	if err := os.Mkdir(shared, 0700); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"client1", "client2"} {
		if err := os.Symlink(shared, filepath.Join(dir, role)); err != nil {
			t.Fatal(err)
		}
	}
	c := fmt.Sprintf(`version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1: {mount: %q}
      client2: {mount: %q}
groups:
  fsync:
    clients: {client1: {}, client2: {}}
    cases: [data.fsync_visibility]
run: {output: %q, seed: 7, timeout: 45s}
`, filepath.Join(dir, "client1"), filepath.Join(dir, "client2"), filepath.Join(dir, "out"))
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(c), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "fsync-fixture")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", dir)
	return dir, shared
}

func runFsyncFixture(t *testing.T, dir, mode string) report.Report {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	r, err := (runner.Engine{}).Run(context.Background(), runner.Options{
		ConfigPath: filepath.Join(dir, "config.yaml"), GroupName: "fsync", HelperPath: bin, FsyncExecution: mode,
	})
	if err != nil || len(r.Cases) != 1 || r.Cases[0].ID != "data.fsync_visibility" || r.Cases[0].FsyncExecution != mode {
		t.Fatalf("runner mode=%s cases=%+v errors=%v cleanup=%v err=%v", mode, r.Cases, r.Errors, r.CleanupErrors, err)
	}
	return r
}

func fsyncEvents(t *testing.T, r report.Report, actor string) []executor.Event {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.Environment["output"], r.Cases[0].InstanceID+"-"+actor+"-events.json"))
	if err != nil {
		t.Fatal(err)
	}
	var events []executor.Event
	if err := json.Unmarshal(data, &events); err != nil {
		t.Fatal(err)
	}
	return events
}

func TestFsyncRunnerModes(t *testing.T) {
	for _, mode := range []string{"operations", "stages"} {
		t.Run(mode, func(t *testing.T) {
			dir, _ := fsyncRunnerFixture(t)
			r := runFsyncFixture(t, dir, mode)
			c := r.Cases[0]
			if !r.Passed() || c.VerifiedBytes != 4<<20 || len(c.Observations) != 1 {
				t.Fatalf("mode=%s case=%+v cleanup=%v", mode, c, r.CleanupErrors)
			}
			var checks []string
			for _, check := range c.Checks {
				if check.Passed {
					checks = append(checks, check.Key)
				}
			}
			if !slices.Equal(checks, []string{"fsync-write-complete", "reader-converged", "reader-length", "reader-content"}) {
				t.Fatalf("mode=%s checks=%v", mode, checks)
			}
			steps := c.StepExecutions
			if c.StepJournal == "" || len(steps) != 2 || steps[0].ID != "sync-open" || steps[1].ID != "reader-open" ||
				steps[0].Status != "PASS" || steps[1].Status != "PASS" || len(steps[0].Results) != 1 || len(steps[1].Results) != 3 {
				t.Fatalf("mode=%s journal=%q steps=%+v", mode, c.StepJournal, steps)
			}
			writer, reader := fsyncEvents(t, r, "client1"), fsyncEvents(t, r, "client2")
			if len(writer) < 2 || len(reader) < 2 || writer[1].StepID != steps[0].ID || reader[1].StepID != steps[1].ID {
				t.Fatalf("mode=%s wrong helper step attribution: writer=%+v reader=%+v", mode, writer, reader)
			}
			if mode == "stages" {
				if len(writer) != 4 || writer[1].Op != "write_seeded_sync_open" || writer[2].Op != "release_file" || len(reader) != 3 || reader[1].Op != "digest_first_open" {
					t.Fatalf("stages did not use local tasks: writer=%+v reader=%+v", writer, reader)
				}
			} else if len(writer) <= 4 || writer[1].Op != "write_sync" || len(reader) <= 3 || reader[1].Op != "read" {
				t.Fatalf("missing streamed operations: writer=%d reader=%d", len(writer), len(reader))
			}
			t.Logf("mode=%s verified=%d writer_frames=%d reader_frames=%d", mode, c.VerifiedBytes, len(writer), len(reader))
		})
	}
}

func assertFsyncFixturePayload(t *testing.T, shared, run, instance string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(shared, ".dingofs-test", run, instance, "payload"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := check.Payload(payload.WorkloadSeed(7, "fsync", "data.fsync_visibility"), "payload", 1, 0, 4<<20)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("retained target data: got=%d want=%d err=%v", len(got), len(want), err)
	}
}

func TestFsyncRunnerLostWriteResponse(t *testing.T) {
	for _, mode := range []string{"operations", "stages"} {
		t.Run(mode, func(t *testing.T) {
			dir, shared := fsyncRunnerFixture(t)
			t.Setenv("DINGOFS_TEST_TRUNCATE_FSYNC_REPLY", "1")
			r := runFsyncFixture(t, dir, mode)
			c := r.Cases[0]
			if r.ExitCode() != 2 || c.Status != report.Error || c.VerifiedBytes != 0 || len(c.Observations) != 0 {
				t.Fatalf("lost response reported as known: %+v", c)
			}
			assertFsyncFixturePayload(t, shared, r.RunID, c.InstanceID)
			progress := phaseProgress(t, r)
			want := []string{"startup/client1/intent", "startup/client1/succeeded",
				"startup/client2/intent", "startup/client2/succeeded", "sync-open/client1/intent", "sync-open/client1/unknown",
				"cleanup/client2/intent", "cleanup/client2/succeeded", "cleanup/client1/intent", "cleanup/client1/failed"}
			if !slices.Equal(progress, want) {
				t.Fatalf("unexpected case progress: %v", progress)
			}
			events := fsyncEvents(t, r, "client1")
			op, dispatched := "write_sync", 64
			if mode == "stages" {
				op, dispatched = "write_seeded_sync_open", 1
			}
			if len(events) != 1+dispatched || events[0].Op != "hello" {
				t.Fatalf("retried or missing mutation: mode=%s events=%d", mode, len(events))
			}
			for i, e := range events[1:] {
				if e.Op != op || e.Unknown != (i == dispatched-1) {
					t.Fatalf("mode=%s frame %d: %+v", mode, i, e)
				}
			}
		})
	}
}

// Only complete LF-terminated records can be used while the runner is writing.
func fsyncJournalSnapshot(t *testing.T, path string) []report.PhaseRecord {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var records []report.PhaseRecord
	for {
		line, rest, complete := bytes.Cut(data, []byte{'\n'})
		if !complete {
			break
		}
		data = rest
		var r report.PhaseRecord
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatal(err)
		}
		records = append(records, r)
	}
	return records
}

func waitForFsyncBarrier(t *testing.T, dir string) (string, []report.PhaseRecord) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		files, err := filepath.Glob(filepath.Join(dir, "out", "*", "*-phases.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 1 {
			records := fsyncJournalSnapshot(t, files[0])
			for _, r := range records {
				if r.Phase == "sync-open" && r.State == "succeeded" {
					return files[0], records
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("controller did not reach the fsync barrier")
	return "", nil
}

// Parse the pid, state and start tick, accounting for spaces in comm.
func helperProcStat(t *testing.T, data []byte) (pid, state, startTick string) {
	t.Helper()
	head, _, ok := strings.Cut(string(data), " (")
	end := bytes.LastIndexByte(data, ')')
	if !ok || end < 0 {
		t.Fatalf("invalid process stat: %q", data)
	}
	fields := strings.Fields(string(data[end+1:]))
	if len(fields) < 20 {
		t.Fatalf("invalid process stat fields: %q", data)
	}
	return head, fields[0], fields[19]
}

func assertFsyncHelpersExited(t *testing.T, dir, instance string) {
	t.Helper()
	for _, role := range []string{"client1", "client2"} {
		raw, err := os.ReadFile(filepath.Join(dir, instance+"-"+role+".stat"))
		if err != nil {
			t.Fatal(err)
		}
		pid, _, originalStart := helperProcStat(t, raw)
		path := filepath.Join("/proc", pid, "stat")
		deadline := time.Now().Add(5 * time.Second)
		for {
			data, err := os.ReadFile(path)
			if os.IsNotExist(err) {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			_, state, currentStart := helperProcStat(t, data)
			// A zombie has exited and closed its files; the new parent reaps it.
			if currentStart != originalStart || state == "Z" || state == "X" {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("helper %s pid=%s still running after controller termination", role, pid)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
}

func TestFsyncRunnerControllerSIGKILL(t *testing.T) {
	const childDir = "DINGOFS_TEST_FSYNC_RUNNER_DIR"
	if dir := os.Getenv(childDir); dir != "" {
		runFsyncFixture(t, dir, os.Getenv("DINGOFS_TEST_FSYNC_RUNNER_MODE"))
		return
	}
	for _, mode := range []string{"operations", "stages"} {
		t.Run(mode, func(t *testing.T) {
			dir, shared := fsyncRunnerFixture(t)
			bin, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(bin, "-test.run=^TestFsyncRunnerControllerSIGKILL$")
			cmd.Env = append(os.Environ(), childDir+"="+dir, "DINGOFS_TEST_FSYNC_RUNNER_MODE="+mode)
			var log bytes.Buffer
			cmd.Stdout, cmd.Stderr = &log, &log
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
				if t.Failed() {
					t.Log(log.String())
				}
			})
			path, before := waitForFsyncBarrier(t, dir)
			if err := cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			var killed *exec.ExitError
			if err := cmd.Wait(); !errors.As(err, &killed) || killed.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("controller exit: %v", err)
			}
			after := fsyncJournalSnapshot(t, path)
			if !slices.Equal(before, after) || len(after) != 6 {
				t.Fatalf("incorrect journal after kill: %+v", after)
			}
			want := []string{"startup/client1/intent", "startup/client1/succeeded", "startup/client2/intent",
				"startup/client2/succeeded", "sync-open/client1/intent", "sync-open/client1/succeeded"}
			for i, r := range after {
				if got := r.Phase + "/" + r.ActorID + "/" + r.State; got != want[i] {
					t.Fatalf("journal entry %d after controller termination: %s, want %s", i, got, want[i])
				}
			}
			last := after[len(after)-1]
			if last.Bytes != 4<<20 {
				t.Fatalf("expected confirmed fsync in quiet window: %+v", last)
			}
			assertFsyncHelpersExited(t, dir, last.InstanceID)
			assertFsyncFixturePayload(t, shared, last.RunID, last.InstanceID)
		})
	}
}
