package cases

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type heldSyncClient struct {
	localClient
	file *os.File
}

func (c *heldSyncClient) WriteFileSyncOpen(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	f, err := os.OpenFile(filepath.Join(c.dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return executor.OpResult{}, err
	}
	c.file = f
	n, err := f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	return executor.OpResult{Bytes: int64(n)}, err
}
func (c *heldSyncClient) ReleaseFile(context.Context) (executor.OpResult, error) {
	if c.file == nil {
		return executor.OpResult{}, os.ErrClosed
	}
	err := c.file.Close()
	c.file = nil
	return executor.OpResult{}, err
}

type verifyingHeldReader struct {
	Client
	writer       *heldSyncClient
	observedOpen bool
}

func (r *verifyingHeldReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	r.observedOpen = r.writer.file != nil
	return r.Client.ReadFile(ctx, name)
}

func TestFsyncVisibilityReadsWhileWriterDescriptorOpen(t *testing.T) {
	testCase, ok := Lookup("data.fsync_visibility")
	if !ok {
		t.Fatal("fsync case missing")
	}
	w := &heldSyncClient{localClient: localClient{dir: t.TempDir()}}
	r := &verifyingHeldReader{Client: w.localClient, writer: w}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = FsyncVisibility(context.Background(), &CaseContext{Client: w, Reader: r, WriterSync: w, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second})
	if err != nil || ledger.Finish().Status != report.Pass || !r.observedOpen || w.file != nil {
		t.Fatalf("fsync visibility: err=%v status=%s observed_open=%t", err, ledger.Finish().Status, r.observedOpen)
	}
}

func TestFsyncVisibilityRecordsActorBoundaries(t *testing.T) {
	w := &heldSyncClient{localClient: localClient{dir: t.TempDir()}}
	r := &verifyingHeldReader{Client: w.localClient, writer: w}
	testCase, _ := Lookup("data.fsync_visibility")
	ledger, _ := check.New(testCase.Spec)
	var phases []report.PhaseRecord
	var observations []report.VisibilityObservation
	const window = 20 * time.Millisecond
	var synced, dispatched time.Time
	c := &CaseContext{
		Client: w, WriterSync: w, Reader: r, Checks: ledger, Seed: 17,
		parameters:          map[string]string{"filename": "sample", "version_size": "128"},
		ConsistencyContract: "final-consistency", ConsistencyWindow: window, Observations: &observations,
		RecordPhase: func(p report.PhaseRecord) error {
			phases = append(phases, p)
			if p.Phase == "sync-open" && p.State == "succeeded" {
				synced = time.Now()
			}
			if p.Phase == "reader-open" && p.State == "intent" {
				dispatched = time.Now()
			}
			return nil
		},
	}
	if err := FsyncVisibility(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"client1/sync-open/intent/write_sync", "client1/sync-open/succeeded/write_sync",
		"client2/reader-open/intent/read", "client2/reader-open/succeeded/read",
		"client1/release/intent/release_file", "client1/release/succeeded/release_file",
	}
	var got []string
	for _, p := range phases {
		got = append(got, p.ActorID+"/"+p.Phase+"/"+p.State+"/"+p.TaskID)
		if p.Path != "sample" || p.Error != "" {
			t.Fatalf("phase = %+v", p)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("phase order %v, want %v", got, want)
	}
	if len(observations) != 1 || observations[0].RoundStartedElapsed < window || dispatched.Before(synced) ||
		dispatched.UnixNano()-observations[0].PhaseStartedUnixNano < int64(window) ||
		phases[1].Bytes != 128 || phases[3].Bytes != 128 || phases[3].Digest != observations[0].Digest ||
		!r.observedOpen || w.file != nil {
		t.Fatalf("phases=%+v observations=%+v observedOpen=%v held=%v", phases, observations, r.observedOpen, w.file)
	}
	if result := ledger.Finish(); result.Status != report.Pass || len(result.Checks) != 4 || result.VerifiedBytes != 128 {
		t.Fatalf("ledger = %+v", result)
	}
}

type cleanupSyncWriter struct {
	*heldSyncClient
	releaseErr error
	bounded    bool
}

func (w *cleanupSyncWriter) ReleaseFile(ctx context.Context) (executor.OpResult, error) {
	_, w.bounded = ctx.Deadline()
	w.releaseErr = ctx.Err()
	return w.heldSyncClient.ReleaseFile(ctx)
}

func TestFsyncVisibilityCancelDuringWindowHasNoReaderIntent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := &cleanupSyncWriter{heldSyncClient: &heldSyncClient{localClient: localClient{dir: t.TempDir()}}}
	r := &verifyingHeldReader{Client: w.localClient, writer: w.heldSyncClient}
	testCase, _ := Lookup("data.fsync_visibility")
	ledger, _ := check.New(testCase.Spec)
	var phases []string
	c := &CaseContext{Client: w, WriterSync: w, Reader: r, Checks: ledger, ConsistencyContract: "final-consistency",
		RecordPhase: func(p report.PhaseRecord) error {
			phases = append(phases, p.Phase+"/"+p.State)
			if p.Phase == "sync-open" && p.State == "succeeded" {
				cancel()
			}
			return nil
		},
	}
	err := FsyncVisibility(ctx, c)
	if !errors.Is(err, context.Canceled) || r.observedOpen || w.file != nil || w.releaseErr != nil || !w.bounded ||
		!slices.Equal(phases, []string{"sync-open/intent", "sync-open/succeeded", "release/intent", "release/succeeded"}) {
		t.Fatalf("err=%v phases=%v read=%t held=%v releaseErr=%v bounded=%t", err, phases, r.observedOpen, w.file, w.releaseErr, w.bounded)
	}
}

type stagedSyncWriter struct {
	*heldSyncClient
	corrupt bool
	calls   int
}

func (w *stagedSyncWriter) WriteSeededSyncOpen(ctx context.Context, name string, seed uint64, size int) (executor.OpResult, error) {
	w.calls++
	data, err := check.Payload(seed, name, 1, 0, size)
	if err != nil {
		return executor.OpResult{}, err
	}
	if w.corrupt {
		data[len(data)/2] ^= 1
	}
	return w.heldSyncClient.WriteFileSyncOpen(ctx, name, data)
}

type stageFileReader struct {
	*verifyingHeldReader
	calls int
}

func (r *stageFileReader) DigestFirstOpen(ctx context.Context, name string) (string, int64, executor.OpResult, error) {
	r.calls++
	actual, result, err := r.verifyingHeldReader.ReadFile(ctx, name)
	return fmt.Sprintf("%x", sha256.Sum256(actual)), int64(len(actual)), result, err
}

func TestFsyncVisibilityStageReadsOnceWithIndependentOracle(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(fmt.Sprint("corrupt=", corrupt), func(t *testing.T) {
			w := &stagedSyncWriter{heldSyncClient: &heldSyncClient{localClient: localClient{dir: t.TempDir()}}, corrupt: corrupt}
			r := &stageFileReader{verifyingHeldReader: &verifyingHeldReader{Client: w.localClient, writer: w.heldSyncClient}}
			testCase, _ := Lookup("data.fsync_visibility")
			ledger, _ := check.New(testCase.Spec)
			var phases []report.PhaseRecord
			var obs []report.VisibilityObservation
			const window = 10 * time.Millisecond
			c := &CaseContext{
				Client: w, WriterSync: w, Reader: r, ReaderCTO: r, Checks: ledger, Seed: 19,
				ConsistencyContract: "final-consistency", ConsistencyWindow: window, FsyncExecution: "stages",
				parameters: map[string]string{"filename": "example", "version_size": "4096"}, Observations: &obs,
				RecordPhase: func(p report.PhaseRecord) error { phases = append(phases, p); return nil },
			}
			err := FsyncVisibility(context.Background(), c)
			result := ledger.Finish()
			if w.calls != 1 || r.calls != 1 || !r.observedOpen || w.file != nil || len(phases) != 6 ||
				phases[0].TaskID != "write_seeded_sync_open" || phases[2].TaskID != "digest_first_open" ||
				len(obs) != 1 || obs[0].RoundStartedElapsed < window || obs[0].Digest != phases[3].Digest || obs[0].Length != 4096 {
				t.Fatalf("writer=%d reader=%d held=%v phases=%+v obs=%+v", w.calls, r.calls, w.file, phases, obs)
			}
			if !corrupt {
				if err != nil || result.Status != report.Pass || len(result.Checks) != 4 || result.VerifiedBytes != 4096 {
					t.Fatalf("err=%v result=%+v", err, result)
				}
			} else {
				var consistency *ConsistencyError
				if !errors.As(err, &consistency) || result.Status != report.Fail || result.VerifiedBytes != 0 || phases[3].State != "failed" ||
					len(result.Checks) != 4 || result.Checks[1].Key != "reader-converged" || result.Checks[1].Passed {
					t.Fatalf("corrupt read accepted: err=%v result=%+v phase=%+v", err, result, phases[3])
				}
			}
		})
	}
}

type rejectedFsyncWriter struct {
	*heldSyncClient
	reason   error
	errno    int
	attempts int
}

func (w *rejectedFsyncWriter) WriteFileSyncOpen(context.Context, string, []byte) (executor.OpResult, error) {
	w.attempts++
	return executor.OpResult{Errno: w.errno}, w.reason
}

func (w *rejectedFsyncWriter) WriteSeededSyncOpen(context.Context, string, uint64, int) (executor.OpResult, error) {
	w.attempts++
	return executor.OpResult{Errno: w.errno}, w.reason
}

func TestFsyncVisibilityFailedWriterNeverDispatchesReaderOrReplays(t *testing.T) {
	for _, mode := range []string{"operations", "stages"} {
		for _, tt := range []struct {
			name   string
			reason error
			errno  int
			state  string
		}{
			{"lost-response", errors.Join(io.ErrUnexpectedEOF, executor.ErrMutationUnknown), 0, "unknown"},
			{"before-send", context.Canceled, 0, "failed"},
			{"target-error", nil, int(syscall.EIO), "failed"},
		} {
			t.Run(mode+"/"+tt.name, func(t *testing.T) {
				w := &rejectedFsyncWriter{heldSyncClient: &heldSyncClient{localClient: localClient{dir: t.TempDir()}}, reason: tt.reason, errno: tt.errno}
				r := &stageFileReader{verifyingHeldReader: &verifyingHeldReader{Client: w.localClient, writer: w.heldSyncClient}}
				testCase, _ := Lookup("data.fsync_visibility")
				ledger, _ := check.New(testCase.Spec)
				var phases []report.PhaseRecord
				c := &CaseContext{Client: w, WriterSync: w, Reader: r, ReaderCTO: r, Checks: ledger, FsyncExecution: mode,
					ConsistencyContract: "final-consistency", parameters: map[string]string{"version_size": "64"},
					RecordPhase: func(p report.PhaseRecord) error { phases = append(phases, p); return nil },
				}
				err := FsyncVisibility(context.Background(), c)
				if err == nil || (tt.reason != nil && !errors.Is(err, tt.reason)) || w.attempts != 1 || len(phases) != 2 ||
					phases[1].Phase != "sync-open" || phases[1].State != tt.state || phases[1].Errno != tt.errno || phases[1].Error == "" {
					t.Fatalf("err=%v attempts=%d phases=%+v", err, w.attempts, phases)
				}
			})
		}
	}
}

func TestFsyncVisibilityStopsOnJournalError(t *testing.T) {
	for _, state := range []string{"intent", "succeeded"} {
		t.Run(state, func(t *testing.T) {
			w := &heldSyncClient{localClient: localClient{dir: t.TempDir()}}
			r := &verifyingHeldReader{Client: w.localClient, writer: w}
			testCase, _ := Lookup("data.fsync_visibility")
			ledger, _ := check.New(testCase.Spec)
			journalErr := errors.New("journal unavailable")
			c := &CaseContext{Client: w, WriterSync: w, Reader: r, Checks: ledger,
				parameters: map[string]string{"version_size": "64"},
				RecordPhase: func(p report.PhaseRecord) error {
					if p.Phase == "sync-open" && p.State == state {
						return journalErr
					}
					return nil
				},
			}
			err := FsyncVisibility(context.Background(), c)
			_, statErr := os.Stat(filepath.Join(w.dir, "payload"))
			if !errors.Is(err, journalErr) || r.observedOpen || w.file != nil || (state == "intent") != errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("err=%v reader=%t held=%v fileErr=%v", err, r.observedOpen, w.file, statErr)
			}
		})
	}
}
