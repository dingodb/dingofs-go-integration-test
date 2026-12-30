package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type localMetadata struct{ localClient }

func (m localMetadata) Stat(_ context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	i, err := os.Lstat(filepath.Join(m.dir, name))
	if err != nil {
		return executor.FileMetadata{}, executor.OpResult{Errno: posix.Errno(err)}, nil
	}
	meta := executor.FileMetadata{Size: i.Size(), Mode: uint32(i.Mode().Perm()), IsDir: i.IsDir(), ModTimeUnixNano: i.ModTime().UnixNano()}
	if stat, ok := i.Sys().(*syscall.Stat_t); ok {
		meta.Inode = stat.Ino
		meta.CTimeUnixNano = stat.Ctim.Nano()
		meta.Nlink = uint64(stat.Nlink)
	}
	return meta, executor.OpResult{}, nil
}
func (m localMetadata) ReadDir(context.Context) ([]string, executor.OpResult, error) {
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		return nil, executor.OpResult{Errno: posix.Errno(err)}, nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, executor.OpResult{}, nil
}
func (m localMetadata) Rename(_ context.Context, oldName, newName string) (executor.OpResult, error) {
	err := os.Rename(filepath.Join(m.dir, oldName), filepath.Join(m.dir, newName))
	return executor.OpResult{Errno: posix.Errno(err)}, nil
}
func (m localMetadata) RenameReplace(_ context.Context, oldName, newName string) (executor.OpResult, error) {
	err := os.Rename(filepath.Join(m.dir, oldName), filepath.Join(m.dir, newName))
	return executor.OpResult{Errno: posix.Errno(err)}, nil
}
func (m localMetadata) Truncate(_ context.Context, name string, size int64) (executor.OpResult, error) {
	err := os.Truncate(filepath.Join(m.dir, name), size)
	return executor.OpResult{Errno: posix.Errno(err)}, nil
}

type staleDirectory struct{ localMetadata }

func (m staleDirectory) ReadDir(context.Context) ([]string, executor.OpResult, error) {
	return []string{"old"}, executor.OpResult{}, nil
}

type brieflyStaleDirectory struct {
	localMetadata
	stale int
}

type wrongModeMetadata struct{ localMetadata }

func (m wrongModeMetadata) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := m.localMetadata.Stat(ctx, name)
	if result.Errno == 0 {
		meta.Mode ^= 0111
	}
	return meta, result, err
}

func TestRenameVisibilityRejectsConsistentlyWrongReaderMode(t *testing.T) {
	base := localMetadata{localClient{t.TempDir()}}
	testCase, ok := Lookup("meta.rename_visibility")
	if !ok {
		t.Fatal("metadata case missing")
	}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: base, WriterMetadata: base, ReaderMetadata: wrongModeMetadata{base}, Checks: ledger, Seed: 3, ConsistencyWindow: 500 * time.Millisecond, ConsistencyContract: "close-to-open"})
	if result := ledger.Finish(); result.Status != report.Fail || err == nil {
		t.Fatalf("stable wrong mode accepted: %+v err=%v", result, err)
	}
}

func (m *brieflyStaleDirectory) ReadDir(ctx context.Context) ([]string, executor.OpResult, error) {
	if m.stale > 0 {
		m.stale--
		return nil, executor.OpResult{}, nil
	}
	return m.localMetadata.ReadDir(ctx)
}

func TestRenameVisibilityBaselineMetadataConvergesWithinWindow(t *testing.T) {
	for _, contract := range []string{"bounded-convergence", "close-to-open"} {
		base := localMetadata{localClient{t.TempDir()}}
		reader := &brieflyStaleDirectory{localMetadata: base, stale: 1}
		testCase, ok := Lookup("meta.rename_visibility")
		if !ok {
			t.Fatal("metadata case missing")
		}
		ledger, err := check.New(testCase.Spec)
		if err != nil {
			t.Fatal(err)
		}
		err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: base, WriterMetadata: base, ReaderMetadata: reader, Checks: ledger, Seed: 3, ConsistencyWindow: time.Second, ConsistencyContract: contract})
		want := report.Pass
		if contract == "close-to-open" {
			want = report.Fail
		}
		if result := ledger.Finish(); result.Status != want || (err != nil) != (want == report.Fail) {
			t.Fatalf("contract=%s result=%+v err=%v", contract, result, err)
		}
	}
}

func TestRenameVisibilityChecksDirectoryAndContent(t *testing.T) {
	for _, stale := range []bool{false, true} {
		base := localMetadata{localClient{t.TempDir()}}
		reader := MetadataClient(base)
		if stale {
			reader = staleDirectory{base}
		}
		var testCase Case
		for _, s := range Catalog() {
			if s.ID == "meta.rename_visibility" {
				testCase = s
			}
		}
		if testCase.ID == "" {
			t.Fatal("metadata case missing")
		}
		ledger, err := check.New(testCase.Spec)
		if err != nil {
			t.Fatal(err)
		}
		var observed []report.VisibilityObservation
		err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: base, WriterMetadata: base, ReaderMetadata: reader, Checks: ledger, Seed: 3, ConsistencyWindow: 500 * time.Millisecond, ConsistencyContract: "close-to-open", Observations: &observed})
		want := report.Pass
		if stale {
			want = report.Fail
		}
		if got := ledger.Finish(); got.Status != want || (err != nil) != stale {
			t.Fatalf("stale=%v result=%+v err=%v", stale, got, err)
		}
		if len(observed) == 0 {
			t.Fatalf("metadata observations absent: %+v", observed)
		}
	}
}
