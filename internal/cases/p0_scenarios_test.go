package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type pagedLocal struct {
	treeLocal
	duplicate bool
}

func (p pagedLocal) ReadDirPagesAt(ctx context.Context, path string, size int) ([][]string, executor.OpResult, error) {
	names, res, err := p.ReadDirAt(ctx, path)
	if p.duplicate && len(names) > 0 {
		names = append(names, names[0])
	}
	var pages [][]string
	for len(names) > 0 {
		n := min(size, len(names))
		pages = append(pages, append([]string(nil), names[:n]...))
		names = names[n:]
	}
	return pages, res, err
}

func TestReaddirPaginationManifest(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		want      report.Status
	}{{"complete", false, report.Pass}, {"duplicate", true, report.Fail}} {
		t.Run(tc.name, func(t *testing.T) {
			base := localClient{t.TempDir()}
			tree := treeLocal{localMetadata{base}}
			reader := pagedLocal{treeLocal: tree, duplicate: tc.duplicate}
			ledger, _ := check.New(check.Spec{Required: []string{"writer-count", "writer-pages-valid", "reader-pages-valid", "writer-manifest", "reader-manifest", "sample-stat"}})
			err := readdirPagination(context.Background(), &CaseContext{Client: base, Reader: reader, WriterDirectory: pagedLocal{treeLocal: tree}, ReaderDirectory: reader, ReaderMetadata: reader, Checks: ledger, ConsistencyWindow: time.Second}, 17, 5)
			got := ledger.Finish()
			if got.Status != tc.want || (tc.want == report.Pass && err != nil) || (tc.want == report.Fail && err == nil) {
				t.Fatalf("status=%s err=%v", got.Status, err)
			}
		})
	}
}

type heldLocal struct {
	localClient
	file               *os.File
	corrupt, stalePath bool
	staleReads         int
	stalePayload       []byte
	heldSnapshot       []byte
	snapshotReads      bool
}

func (h *heldLocal) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if h.staleReads > 0 {
		h.staleReads--
		return append([]byte(nil), h.stalePayload...), executor.OpResult{Bytes: int64(len(h.stalePayload))}, nil
	}
	if h.stalePath {
		return []byte("stale"), executor.OpResult{Bytes: 5}, nil
	}
	b, r, e := h.localClient.ReadFile(ctx, path)
	if e != nil && os.IsNotExist(e) {
		return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	return b, r, e
}
func (h *heldLocal) OpenReadHeld(_ context.Context, path string) (executor.OpResult, error) {
	f, e := os.Open(filepath.Join(h.dir, path))
	h.file = f
	if e == nil {
		h.stalePayload, _ = io.ReadAll(f)
		_, _ = f.Seek(0, 0)
	}
	return executor.OpResult{Errno: errnoFor(e)}, nil
}
func (h *heldLocal) ReadHeld(_ context.Context) ([]byte, executor.OpResult, error) {
	if h.file == nil {
		return nil, executor.OpResult{}, os.ErrClosed
	}
	b, e := io.ReadAll(h.file)
	if h.corrupt && len(b) > 0 {
		b[0] ^= 0xff
	}
	return b, executor.OpResult{Bytes: int64(len(b)), Errno: errnoFor(e)}, nil
}
func (h *heldLocal) CloseReadHeld(_ context.Context) (executor.OpResult, error) {
	if h.file == nil {
		return executor.OpResult{}, nil
	}
	e := h.file.Close()
	h.file = nil
	return executor.OpResult{Errno: errnoFor(e)}, nil
}
func (h *heldLocal) OpenHeld(_ context.Context, path string, writable bool) (executor.OpResult, error) {
	flags := os.O_RDONLY
	if writable {
		flags = os.O_RDWR
	}
	f, e := os.OpenFile(filepath.Join(h.dir, path), flags, 0)
	h.file = f
	if e == nil && h.snapshotReads {
		h.heldSnapshot, _ = os.ReadFile(filepath.Join(h.dir, path))
	}
	return executor.OpResult{Errno: errnoFor(e)}, nil
}
func (h *heldLocal) ReadHeldAt(_ context.Context, off int64, size int) ([]byte, executor.OpResult, error) {
	if h.snapshotReads {
		if off >= int64(len(h.heldSnapshot)) {
			return nil, executor.OpResult{}, nil
		}
		end := min(len(h.heldSnapshot), int(off)+size)
		b := append([]byte(nil), h.heldSnapshot[int(off):end]...)
		return b, executor.OpResult{Bytes: int64(len(b))}, nil
	}
	b := make([]byte, size)
	n, e := h.file.ReadAt(b, off)
	if e == io.EOF {
		e = nil
	}
	return b[:n], executor.OpResult{Bytes: int64(n), Errno: errnoFor(e)}, e
}
func (h *heldLocal) WriteHeldAt(_ context.Context, off int64, data []byte) (executor.OpResult, error) {
	n, e := h.file.WriteAt(data, off)
	return executor.OpResult{Bytes: int64(n), Errno: errnoFor(e)}, e
}
func (h *heldLocal) StatHeld(_ context.Context) (executor.FileMetadata, executor.OpResult, error) {
	i, e := h.file.Stat()
	m := executor.FileMetadata{}
	if e == nil {
		m.Size = i.Size()
		if s, ok := i.Sys().(*syscall.Stat_t); ok {
			m.Inode = s.Ino
			m.Nlink = uint64(s.Nlink)
		}
	}
	return m, executor.OpResult{Errno: errnoFor(e)}, e
}
func (h *heldLocal) CloseHeld(ctx context.Context) (executor.OpResult, error) {
	return h.CloseReadHeld(ctx)
}
func (h *heldLocal) Rename(ctx context.Context, a, b string) (executor.OpResult, error) {
	return localMetadata{h.localClient}.Rename(ctx, a, b)
}
func (h *heldLocal) RenameReplace(ctx context.Context, a, b string) (executor.OpResult, error) {
	return localMetadata{h.localClient}.RenameReplace(ctx, a, b)
}
func (h *heldLocal) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	return localMetadata{h.localClient}.Stat(ctx, p)
}
func (h *heldLocal) ReadDir(ctx context.Context) ([]string, executor.OpResult, error) {
	return localMetadata{h.localClient}.ReadDir(ctx)
}
func (h *heldLocal) Truncate(_ context.Context, p string, n int64) (executor.OpResult, error) {
	e := os.Truncate(filepath.Join(h.dir, p), n)
	return executor.OpResult{Errno: errnoFor(e)}, e
}
func (h *heldLocal) Link(_ context.Context, a, b string) (executor.OpResult, error) {
	e := os.Link(filepath.Join(h.dir, a), filepath.Join(h.dir, b))
	return executor.OpResult{Errno: errnoFor(e)}, e
}
func (h *heldLocal) Chmod(_ context.Context, p string, mode os.FileMode) (executor.OpResult, error) {
	e := os.Chmod(filepath.Join(h.dir, p), mode)
	return executor.OpResult{Errno: errnoFor(e)}, e
}
func (h *heldLocal) Mkdir(ctx context.Context, p string) (executor.OpResult, error) {
	return treeLocal{localMetadata{h.localClient}}.Mkdir(ctx, p)
}
func (h *heldLocal) Rmdir(ctx context.Context, p string) (executor.OpResult, error) {
	return treeLocal{localMetadata{h.localClient}}.Rmdir(ctx, p)
}
func (h *heldLocal) ReadDirAt(ctx context.Context, p string) ([]string, executor.OpResult, error) {
	return treeLocal{localMetadata{h.localClient}}.ReadDirAt(ctx, p)
}
func (h *heldLocal) BuildManifest(_ context.Context, p string) (executor.ManifestSummary, executor.OpResult, error) {
	entries, e := os.ReadDir(filepath.Join(h.dir, p))
	n := int64(len(entries))
	return executor.ManifestSummary{Entries: n, Files: n, SHA256: strings.Repeat("a", 64)}, executor.OpResult{Bytes: n, Errno: errnoFor(e)}, e
}
func errnoFor(e error) int {
	if e == nil {
		return 0
	}
	if os.IsNotExist(e) {
		return int(syscall.ENOENT)
	}
	return int(syscall.EIO)
}

func TestUnlinkOpenFD(t *testing.T) {
	for _, tc := range []struct {
		name               string
		corrupt, stalePath bool
		want               report.Status
	}{{"valid", false, false, report.Pass}, {"corrupt held FD", true, false, report.Fail}, {"stale new open", false, true, report.Fail}} {
		t.Run(tc.name, func(t *testing.T) {
			base := localClient{t.TempDir()}
			reader := &heldLocal{localClient: base, corrupt: tc.corrupt, stalePath: tc.stalePath}
			ledger, _ := check.New(check.Spec{Required: []string{"write-complete", "held-content", "path-enoent", "path-converged"}})
			err := unlinkOpenFD(context.Background(), &CaseContext{Client: base, Reader: reader, Checks: ledger, Seed: 7, ConsistencyContract: "bounded-convergence", ConsistencyWindow: 250 * time.Millisecond})
			if got := ledger.Finish().Status; got != tc.want || (tc.want == report.Pass && err != nil) || (tc.want == report.Fail && err == nil) {
				t.Fatalf("status=%s err=%v", got, err)
			}
		})
	}
}

func TestUnlinkOpenFDBoundedPathConvergence(t *testing.T) {
	base := localClient{t.TempDir()}
	reader := &heldLocal{localClient: base, staleReads: 2}
	ledger, _ := check.New(check.Spec{Required: []string{"write-complete", "held-content", "path-enoent", "path-converged"}})
	err := unlinkOpenFD(context.Background(), &CaseContext{Client: base, Reader: reader, Checks: ledger, Seed: 7, ConsistencyContract: "bounded-convergence", ConsistencyWindow: time.Second})
	if err != nil || ledger.Finish().Status != report.Pass {
		t.Fatalf("result=%+v err=%v", ledger.Finish(), err)
	}
}

type pathVisibleUntilClose struct{ *heldLocal }

func (r pathVisibleUntilClose) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if r.file != nil {
		return r.stalePayload, executor.OpResult{Bytes: int64(len(r.stalePayload))}, nil
	}
	return r.heldLocal.ReadFile(ctx, path)
}

func TestUnlinkOpenFDRejectsPathVisibleUntilClose(t *testing.T) {
	base := localClient{t.TempDir()}
	reader := pathVisibleUntilClose{&heldLocal{localClient: base}}
	tc, _ := Lookup("data.unlink_open_fd")
	ledger, _ := check.New(tc.Spec)
	err := tc.Run(context.Background(), &CaseContext{
		Client: base, Reader: reader, Checks: ledger, Seed: 7,
		ConsistencyContract: "final-consistency", ConsistencyWindow: 10 * time.Millisecond,
	})
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("expected failure when unlink only becomes visible after close, got %v", err)
	}
	if reader.file != nil {
		t.Fatal("held descriptor was not closed after the failed path check")
	}
}
