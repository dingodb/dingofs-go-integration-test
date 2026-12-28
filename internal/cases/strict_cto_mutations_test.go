package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type ctoMutationFixture struct {
	localMetadata
	phase     int
	reads     map[int]int
	seen      map[int][]byte
	mode      string
	mutations []executor.FileMutation
	calls     []string
}

func (f *ctoMutationFixture) PublishMutation(_ context.Context, name string, m executor.FileMutation) (executor.OpResult, error) {
	if f.reads[f.phase] == 0 {
		return executor.OpResult{}, errors.New("mutation before reader warm")
	}
	f.mutations = append(f.mutations, m)
	if f.mode == "publish-error" {
		return executor.OpResult{}, io.ErrClosedPipe
	}
	file, e := os.OpenFile(filepath.Join(f.dir, name), os.O_RDWR, 0)
	if e != nil {
		return executor.OpResult{}, e
	}
	defer file.Close()
	var n int
	switch m.Kind {
	case "truncate":
		e = file.Truncate(m.Size)
	case "append":
		_, e = file.Seek(0, io.SeekEnd)
		if e == nil {
			n, e = file.Write(m.Data)
		}
	case "pwrite":
		n, e = file.WriteAt(m.Data, m.Offset)
	}
	if e == nil && m.Sync {
		e = file.Sync()
	}
	f.phase++
	return executor.OpResult{Bytes: int64(n)}, e
}
func (f *ctoMutationFixture) WriteFile(ctx context.Context, name string, data []byte) (executor.OpResult, error) {
	f.phase = 1
	return f.localMetadata.WriteFile(ctx, name, data)
}
func (f *ctoMutationFixture) DigestFirstOpen(_ context.Context, name string) (string, int64, executor.OpResult, error) {
	f.calls = append(f.calls, "digest")
	f.reads[f.phase]++
	if f.phase == 2 && f.mode == "missing" {
		return "", 0, executor.OpResult{Errno: 2}, nil
	}
	data, e := os.ReadFile(filepath.Join(f.dir, name))
	if e != nil {
		return "", 0, executor.OpResult{}, e
	}
	target := 2
	mode := f.mode
	if strings.HasSuffix(mode, "-sync") {
		target = 3
		mode = strings.TrimSuffix(mode, "-sync")
	}
	if f.phase == target {
		switch mode {
		case "stale":
			data = bytes.Clone(f.seen[target-1])
		case "corrupt":
			data = bytes.Clone(data)
			data[len(data)-1] ^= 1
		case "regress":
			if f.reads[2] > 1 {
				data = bytes.Clone(f.seen[target-1])
			}
		}
	}
	f.seen[f.phase] = bytes.Clone(data)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:]), int64(len(data)), executor.OpResult{Bytes: int64(len(data))}, nil
}
func (f *ctoMutationFixture) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	f.calls = append(f.calls, "stat")
	m, r, e := f.localMetadata.Stat(ctx, name)
	if f.phase == 2 && f.mode == "stale-meta" {
		m.Size++
	}
	if f.phase == 2 && f.mode == "stale-mtime" {
		m.ModTimeUnixNano++
	}
	return m, r, e
}
func (f *ctoMutationFixture) ReadAt(_ context.Context, name string, offset int64, size int) ([]byte, executor.OpResult, error) {
	f.calls = append(f.calls, "eof")
	if f.phase == 2 && f.mode == "missing" {
		return nil, executor.OpResult{}, errors.New("missing target safety wrapper")
	}
	if f.phase == 2 && f.mode == "extra-eof" {
		return []byte("x"), executor.OpResult{Bytes: 1}, nil
	}
	file, e := os.Open(filepath.Join(f.dir, name))
	if e != nil {
		return nil, executor.OpResult{}, e
	}
	defer file.Close()
	b := make([]byte, size)
	n, e := file.ReadAt(b, offset)
	if e == io.EOF {
		e = nil
	}
	return b[:n], executor.OpResult{Bytes: int64(n)}, e
}
func (f *ctoMutationFixture) WriteAtSync(context.Context, string, int64, []byte) (executor.OpResult, error) {
	panic("unused")
}
func (f *ctoMutationFixture) TruncateSync(_ context.Context, name string, size int64) (executor.OpResult, error) {
	file, err := os.OpenFile(filepath.Join(f.dir, name), os.O_RDWR, 0)
	if err != nil {
		return executor.OpResult{}, err
	}
	err = file.Truncate(size)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		f.phase++
	}
	return executor.OpResult{}, err
}

func TestStrictCTOMutationsFirstReadAndBoundaries(t *testing.T) {
	for _, kind := range []string{"shrink", "extend", "append", "chunk"} {
		for _, mode := range []string{"ok", "stale", "stale-sync", "missing", "corrupt", "stale-meta", "extra-eof", "regress", "publish-error"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				testCase, ok := Lookup("data.close_to_open_" + kind + "_visibility")
				if !ok {
					t.Fatal("strict mutation case missing")
				}
				f := &ctoMutationFixture{localMetadata: localMetadata{localClient{t.TempDir()}}, reads: map[int]int{}, seen: map[int][]byte{}, mode: mode}
				ledger, _ := check.New(testCase.Spec)
				var obs []report.VisibilityObservation
				// Separate writer metadata avoids confusing writer Stat with reader ordering.
				recorder := &steptrace.Recorder{Checks: ledger.StepChecks}
				ctx := steptrace.WithRecorder(context.Background(), recorder)
				err := testCase.Run(ctx, &CaseContext{Client: f, Reader: f, WriterMetadata: f.localMetadata, ReaderMetadata: f, WriterCTOMutation: f, ReaderBoundary: f, ReaderCTO: f, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", ConsistencyWindow: 10 * time.Second, Observations: &obs})
				result := ledger.Finish()
				if mode == "publish-error" || mode == "corrupt" || mode == "stale-sync" {
					records := recorder.Snapshot()
					failAt := 1
					if mode == "stale-sync" {
						failAt = 2
					}
					if len(records) != 3 || records[0].Status != "PASS" || records[failAt].ID != testCase.Definition.Steps[failAt].ID || records[failAt].Status == "PASS" || (failAt == 1 && records[2].Status != "NOT_RUN") {
						t.Fatalf("unexpected step trace: %+v", records)
					}
				}
				if mode == "ok" || mode == "regress" {
					if f.reads[1] != 1 || f.reads[2] != 1 || f.reads[3] != 1 {
						t.Fatalf("unexpected repeated opens: %v", f.reads)
					}
					if err != nil || result.Status != report.Pass || len(f.mutations) != 2 || f.mutations[0].Sync || !f.mutations[1].Sync {
						t.Fatalf("boundaries/checks %+v err=%v", result, err)
					}
					for i := 0; i < len(f.calls); i += 3 {
						if strings.Join(f.calls[i:i+3], ",") != "digest,stat,eof" {
							t.Fatalf("stat prewarms first read: %v", f.calls)
						}
					}
				} else {
					if err == nil {
						t.Fatal("invalid first observation accepted")
					}
					if mode != "publish-error" && result.Status != report.Fail {
						t.Fatalf("invariant not FAIL: %+v %v", result, err)
					}
					if mode != "regress" && mode != "publish-error" && f.reads[map[bool]int{false: 2, true: 3}[mode == "stale-sync"]] != 1 {
						t.Fatalf("first mismatch retried: %v", f.reads)
					}
					if mode == "publish-error" && !errors.Is(err, io.ErrClosedPipe) {
						t.Fatalf("publication error swallowed: %v", err)
					}
				}
			})
		}
	}
}

func (f *ctoMutationFixture) DigestFile(context.Context, string) (string, int64, executor.OpResult, error) {
	panic("strict CTO must use first-open digest")
}

func TestSameMountCTOMutationStatCannotPrewarmDigest(t *testing.T) {
	c, _ := Lookup("data.close_to_open_append_visibility")
	for _, mode := range []string{"ok", "stale"} {
		f := &ctoMutationFixture{localMetadata: localMetadata{localClient{t.TempDir()}}, reads: map[int]int{}, seen: map[int][]byte{}, mode: mode}
		ledger, _ := check.New(c.Spec)
		err := c.Run(context.Background(), &CaseContext{SameMountCTO: true, Client: f, Reader: f, WriterMetadata: f, ReaderMetadata: f, WriterCTOMutation: f, ReaderBoundary: f, ReaderCTO: f, Checks: ledger, Seed: 7, ConsistencyContract: CloseToOpen})
		// Both actors use the same recorder, so a stat by either actor before
		// digest_first_open would be visible in this trace.
		const round = "digest,stat,stat,eof"
		got := strings.Join(f.calls, ",")
		if mode == "ok" {
			if err != nil || ledger.Finish().Status != report.Pass || got != round+","+round+","+round {
				t.Fatalf("operations %s, error %v", got, err)
			}
		} else if err == nil || ledger.Finish().Status != report.Fail || got != round+",digest" {
			t.Fatalf("stale first open must stop the case, got %s, error %v", got, err)
		}
	}
}
