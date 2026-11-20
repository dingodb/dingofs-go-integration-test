package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type treeLocal struct{ localMetadata }

func (m treeLocal) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	b, result, err := m.localClient.ReadFile(ctx, p)
	return b, result, eIfNoErrno(err)
}

func (m treeLocal) Mkdir(_ context.Context, p string) (executor.OpResult, error) {
	e := os.Mkdir(filepath.Join(m.dir, p), 0700)
	return executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
}
func (m treeLocal) Rmdir(_ context.Context, p string) (executor.OpResult, error) {
	e := os.Remove(filepath.Join(m.dir, p))
	return executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
}
func (m treeLocal) ReadDirAt(_ context.Context, p string) ([]string, executor.OpResult, error) {
	entries, e := os.ReadDir(filepath.Join(m.dir, p))
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
}
func eIfNoErrno(e error) error {
	if e != nil && posix.Errno(e) == 0 {
		return e
	}
	return nil
}

type treeReader struct {
	treeLocal
	fault     string
	cached    map[string]executor.FileMetadata
	remaining int
}

func (r *treeReader) renamed() bool {
	i, e := os.Stat(filepath.Join(r.dir, "new-tree"))
	return e == nil && i.IsDir()
}
func (r *treeReader) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	if r.renamed() && (p == "new-tree/root.bin" || p == "old-tree") {
		op := "stat"
		if p == "old-tree" {
			op = "absent-stat"
		}
		if res, err, ok := treeInjectedError(r.fault, op); ok {
			return executor.FileMetadata{}, res, err
		}
	}
	m, res, e := r.localMetadata.Stat(ctx, p)
	if res.Errno == 0 && strings.HasPrefix(p, "old-tree") {
		r.cached[p] = m
	}
	if r.renamed() {
		if (r.fault == "old-directory" && p == "old-tree") || (r.fault == "old-file" && p == "old-tree/left/data.bin") {
			return r.cached[p], executor.OpResult{}, nil
		}
		if r.fault == "missing-new" && p == "new-tree/root.bin" {
			return executor.FileMetadata{}, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
		}
		if r.fault == "directory-type" && p == "new-tree/left" {
			m.IsDir = false
		}
		if r.fault == "directory-mode" && p == "new-tree/right" {
			m.Mode ^= 0111
		}
		if r.fault == "size" && p == "new-tree/root.bin" {
			m.Size++
		}
	}
	return m, res, e
}
func (r *treeReader) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	if r.renamed() && (p == "new-tree/root.bin" || p == "old-tree/root.bin") {
		op := "read"
		if p == "old-tree/root.bin" {
			op = "absent-read"
		}
		if res, err, ok := treeInjectedError(r.fault, op); ok {
			return nil, res, err
		}
	}
	if r.renamed() && r.fault == "old-open" && p == "old-tree/left/data.bin" {
		return r.treeLocal.ReadFile(ctx, "new-tree/left/data.bin")
	}
	if r.renamed() && r.fault == "missing-new" && p == "new-tree/root.bin" {
		return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	b, res, e := r.treeLocal.ReadFile(ctx, p)
	if r.renamed() && r.fault == "content" && p == "new-tree/left/data.bin" && len(b) > 0 {
		b[0] ^= 0xff
	}
	return b, res, e
}
func (r *treeReader) ReadDirAt(ctx context.Context, p string) ([]string, executor.OpResult, error) {
	if r.renamed() && (p == "new-tree" || p == "old-tree") {
		op := "readdir"
		if p == "old-tree" {
			op = "absent-readdir"
		}
		if res, err, ok := treeInjectedError(r.fault, op); ok {
			return nil, res, err
		}
	}
	if r.renamed() && r.fault == "old-list" && p == "old-tree/left" {
		return []string{}, executor.OpResult{}, nil
	}
	names, res, e := r.treeLocal.ReadDirAt(ctx, p)
	if r.renamed() && p == "new-tree" {
		if r.fault == "extra" || (r.fault == "delay" && r.remaining > 0) {
			names = append(names, "unexpected")
			r.remaining--
		}
		if r.fault == "missing-new" {
			names = slices.DeleteFunc(names, func(s string) bool { return s == "root.bin" })
		}
	}
	return names, res, e
}

var treeTransportFailure = errors.New("fixture transport disconnected")

func treeInjectedError(fault, op string) (executor.OpResult, error, bool) {
	if fault == op+"/eio" {
		return executor.OpResult{Errno: int(syscall.EIO)}, nil, true
	}
	if fault == op+"/transport" {
		return executor.OpResult{}, treeTransportFailure, true
	}
	return executor.OpResult{}, nil, false
}

func TestDirectoryTreeRenameRetainsFailedRoundEvidence(t *testing.T) {
	for _, op := range []string{"stat", "read", "readdir", "absent-stat", "absent-read", "absent-readdir"} {
		for _, kind := range []string{"eio", "transport"} {
			t.Run(op+"/"+kind, func(t *testing.T) {
				s, _ := Lookup("meta.directory_tree_rename_visibility")
				w := treeLocal{localMetadata{localClient{t.TempDir()}}}
				r := &treeReader{treeLocal: w, fault: op + "/" + kind, cached: map[string]executor.FileMetadata{}}
				ledger, _ := check.New(s.Spec)
				var observations []report.VisibilityObservation
				err := s.Run(context.Background(), &CaseContext{Client: w, Reader: r, WriterMetadata: w, ReaderMetadata: r, WriterDirectory: w, ReaderDirectory: r, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: "bounded-convergence", Observations: &observations})
				var target *TargetError
				if kind == "eio" {
					if !errors.As(err, &target) || target.Errno != int(syscall.EIO) {
						t.Fatalf("errno classification: %v", err)
					}
				} else if !errors.Is(err, treeTransportFailure) {
					t.Fatalf("transport classification: %v", err)
				}
				failedRounds := 0
				for _, observation := range observations {
					if observation.Phase == "rename" {
						failedRounds++
					}
				}
				if failedRounds != 1 {
					t.Fatalf("failed round missing/duplicated: %+v", observations)
				}
				last := observations[len(observations)-1]
				if last.Phase != "rename" || last.Attempt != 1 || last.Elapsed <= 0 || len(last.PathMismatches) == 0 {
					t.Fatalf("partial round lost: %+v", last)
				}
				if kind == "eio" && last.Errno != int(syscall.EIO) {
					t.Fatalf("errno evidence lost: %+v", last)
				}
				if op == "readdir" {
					if last.Length != 24576 || !slices.Equal(last.DirectoryEntries[""], []string{"new-tree"}) {
						t.Fatalf("already gathered evidence lost: %+v", last)
					}
					if _, ok := last.DirectoryEntries["new-tree"]; ok {
						t.Fatal("unobserved list fabricated")
					}
				}
				if _, err := os.Stat(filepath.Join(w.dir, "new-tree/root.bin")); err != nil {
					t.Fatal("cleanup executed despite failed observation", err)
				}
			})
		}
	}
}

func TestDirectoryTreeRenameVisibility(t *testing.T) {
	for _, tc := range []struct {
		fault, contract string
		pass            bool
	}{{"", "close-to-open", true}, {"old-directory", "close-to-open", false}, {"old-file", "close-to-open", false}, {"old-open", "close-to-open", false}, {"missing-new", "close-to-open", false}, {"extra", "close-to-open", false}, {"directory-type", "close-to-open", false}, {"directory-mode", "close-to-open", false}, {"size", "close-to-open", false}, {"content", "close-to-open", false}, {"old-list", "close-to-open", false}, {"delay", "bounded-convergence", true}, {"delay", "close-to-open", false}} {
		t.Run(tc.fault+"/"+tc.contract, func(t *testing.T) {
			s, ok := Lookup("meta.directory_tree_rename_visibility")
			if !ok {
				t.Fatal("directory tree case missing")
			}
			w := treeLocal{localMetadata{localClient{t.TempDir()}}}
			r := &treeReader{treeLocal: w, fault: tc.fault, cached: map[string]executor.FileMetadata{}, remaining: 1}
			ledger, e := check.New(s.Spec)
			if e != nil {
				t.Fatal(e)
			}
			var observations []report.VisibilityObservation
			e = s.Run(context.Background(), &CaseContext{Client: w, Reader: r, WriterMetadata: w, ReaderMetadata: r, WriterDirectory: w, ReaderDirectory: r, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: tc.contract, Observations: &observations})
			result := ledger.Finish()
			if (result.Status == report.Pass) != tc.pass || (e == nil) != tc.pass {
				t.Fatalf("result=%+v error=%v", result, e)
			}
			if tc.pass {
				if result.VerifiedBytes != 49152 || len(result.Checks) != 31 {
					t.Fatalf("contract %+v", result)
				}
				if len(observations) < 3 || observations[0].Phase != "baseline" || observations[len(observations)-1].Phase != "cleanup" {
					t.Fatalf("phases %+v", observations)
				}
				entries, e := os.ReadDir(w.dir)
				if e != nil || len(entries) != 0 {
					t.Fatalf("cleanup %v %v", entries, e)
				}
			} else if len(observations) == 0 || len(observations[len(observations)-1].PathMismatches) == 0 {
				t.Fatalf("missing fault evidence %+v", observations)
			}
		})
	}
}
