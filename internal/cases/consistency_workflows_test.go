package cases

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type publicationFixture struct {
	treeLocal
	root  *posix.Root
	fault string
	reads int
}

func (p *publicationFixture) ProbeExclusive(_ context.Context, path string) (executor.OpResult, error) {
	full := filepath.Join(p.dir, path)
	f, e := os.OpenFile(full, os.O_EXCL|os.O_CREATE|os.O_WRONLY, 0600)
	if e == nil {
		return executor.OpResult{}, f.Close()
	}
	if p.fault == "wrong-errno" {
		return executor.OpResult{Errno: int(syscall.EACCES)}, nil
	}
	if p.fault == "truncate" {
		if err := os.Truncate(full, 0); err != nil {
			return executor.OpResult{}, err
		}
	}
	return executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
}

func (p *publicationFixture) WriteSharedAtSync(ctx context.Context, path string, offset int64, b []byte) (executor.OpResult, error) {
	if p.fault == "dropped-write" {
		return executor.OpResult{Bytes: int64(len(b))}, nil
	}
	return (sparseLocal{localMetadata: p.localMetadata}).WriteSharedAtSync(ctx, path, offset, b)
}

func (p *publicationFixture) Stat(ctx context.Context, path string) (executor.FileMetadata, executor.OpResult, error) {
	if p.fault == "stale-root" && path == "staged" {
		return executor.FileMetadata{IsDir: true}, executor.OpResult{}, nil
	}
	return p.treeLocal.Stat(ctx, path)
}

func (p *publicationFixture) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	p.reads++
	if p.fault == "old-tree" && path == "current/files/item-0047.bin" {
		if _, err := os.Stat(filepath.Join(p.dir, "previous")); err == nil {
			path = "previous/files/item-0047.bin"
		}
	}
	b, res, e := p.treeLocal.ReadFile(ctx, path)
	if p.fault == "zero-tail" && len(b) > 0 {
		b[len(b)-1] = 0
	}
	if p.fault == "stale-name" && p.reads == 2 {
		b, _ = check.Payload(11, path, 1, 0, len(b))
	}
	return b, res, e
}

func (p *publicationFixture) BuildManifest(_ context.Context, path string) (executor.ManifestSummary, executor.OpResult, error) {
	if p.fault == "zero-tail" {
		return executor.ManifestSummary{Entries: 3264, Directories: 192, Files: 3072, ContentSHA256: strings.Repeat("0", 64)}, executor.OpResult{}, nil
	}
	summary, err := p.root.BuildManifest(path)
	return summary, executor.OpResult{}, err
}

func (p *publicationFixture) RsyncIncremental(_ context.Context, action, phase string) (string, executor.OpResult, error) {
	if action != "write" || phase != "directory-mtime" {
		return "", executor.OpResult{}, fmt.Errorf("unexpected rsync call")
	}
	if p.fault == "mtime" {
		return "first stat differs", executor.OpResult{}, nil
	}
	dir := filepath.Join(p.dir, "rsync-tree")
	if err := os.Mkdir(dir, 0700); err != nil {
		return "", executor.OpResult{}, err
	}
	for _, name := range []string{"alpha", "beta"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			return "", executor.OpResult{}, err
		}
	}
	return "", executor.OpResult{}, nil
}

func publicationContext(t *testing.T, ledger *check.Ledger) *CaseContext {
	t.Helper()
	mount := t.TempDir()
	root, err := posix.Open(mount, "run", "fixture")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if e := root.Close(false); e != nil {
			t.Error(e)
		}
	})
	client := func() *publicationFixture {
		return &publicationFixture{treeLocal: treeLocal{localMetadata{localClient{filepath.Join(mount, ".dingofs-test", "run", "fixture")}}}, root: root}
	}
	a, b, d := client(), client(), client()
	for _, peer := range []*publicationFixture{b, d} {
		view, e := posix.OpenShared(mount, "run", "fixture")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() {
			if e := view.Close(false); e != nil {
				t.Error(e)
			}
		})
		peer.root = view
	}
	return &CaseContext{Client: a, Reader: b, Clients: map[string]Client{"client1": a, "client2": b, "client3": d}, Seed: 11, Checks: ledger, ConsistencyContract: "final-consistency", ConsistencyWindow: time.Millisecond}
}

func TestPublicationRejectsFalsePasses(t *testing.T) {
	for _, tt := range []struct{ id, role, fault, key string }{
		{"fs.failed_operations_preserve_state", "client1", "wrong-errno", "exclusive/errno"},
		{"fs.failed_operations_preserve_state", "client1", "truncate", "exclusive/size"},
		{"metadata.rsync_directory_mtime", "client1", "mtime", "mtime-first-stat"},
		{"meta.directory_publish_participant", "client2", "dropped-write", "published/bytes"},
		{"meta.directory_publish_cold", "client3", "stale-root", "old-root"},
		{"meta.warm_tree_replacement", "client2", "old-tree", "current/files"},
		{"data.unlink_recreate_immediate", "client2", "stale-name", "reader-content/v2"},
	} {
		t.Run(tt.id+"/"+tt.fault, func(t *testing.T) {
			tc, _ := Lookup(tt.id)
			l, _ := check.New(tc.Spec)
			c := publicationContext(t, l)
			c.Clients[tt.role].(*publicationFixture).fault = tt.fault
			err := tc.Run(t.Context(), c)
			if err == nil || !strings.Contains(err.Error(), tt.key) || l.Finish().Status != report.Fail {
				t.Fatalf("expected %s: %v", tt.key, err)
			}
		})
	}
}

func TestFirstManifestShapeAndSize(t *testing.T) {
	entries, want, err := deepManifestPlan(11)
	if err != nil {
		t.Fatal(err)
	}
	dirs, files, spine := 0, 0, 0
	for i, e := range entries {
		if i > 0 && entries[i-1].path >= e.path {
			t.Fatalf("out of order or duplicate path %q", e.path)
		}
		if e.data == nil {
			dirs++
			if !strings.Contains(e.path, "branch_") {
				spine++
			}
		} else {
			files++
			if len(e.data) != 256 {
				t.Fatalf("unexpected file length for %s", e.path)
			}
		}
	}
	if dirs != 192 || files != 3072 || spine != 48 || len(want) != 1270752 {
		t.Fatalf("dirs=%d files=%d spine=%d bytes=%d", dirs, files, spine, len(want))
	}
}

func TestMatchingCorruptManifestsFailIndependently(t *testing.T) {
	tc, _ := Lookup("data.manifest_first_read")
	l, _ := check.New(tc.Spec)
	c := publicationContext(t, l)
	for _, role := range []string{"client2", "client3"} {
		c.Clients[role].(*publicationFixture).fault = "zero-tail"
	}
	want := []byte("known-tail")
	if err := writeTestFile(t.Context(), c.Client, "expected.manifest", want); err != nil {
		t.Fatal(err)
	}
	err := compareFirstReads(t.Context(), c, want)
	if err == nil {
		t.Fatal("accepted two matching corrupt copies")
	}
	for _, role := range []string{"client2", "client3"} {
		if !strings.Contains(err.Error(), role+"/first") || !strings.Contains(err.Error(), role+"/tree") || c.Clients[role].(*publicationFixture).reads != 1 {
			t.Fatalf("missing first-read evidence for %s: %v", role, err)
		}
	}
}

type immediateOrder struct {
	*publicationFixture
	events *[]string
}

func (p immediateOrder) Remove(ctx context.Context, path string) (executor.OpResult, error) {
	*p.events = append(*p.events, "remove")
	return p.publicationFixture.Remove(ctx, path)
}
func (p immediateOrder) WriteFile(ctx context.Context, path string, data []byte) (executor.OpResult, error) {
	*p.events = append(*p.events, "write")
	return p.publicationFixture.WriteFile(ctx, path, data)
}
func (p immediateOrder) Exists(ctx context.Context, path string) (bool, executor.OpResult, error) {
	*p.events = append(*p.events, "exists")
	return p.publicationFixture.Exists(ctx, path)
}
func (p immediateOrder) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	*p.events = append(*p.events, "read")
	return p.publicationFixture.ReadFile(ctx, path)
}
func TestImmediateRecreateHasNoReaderProbeBetweenMutations(t *testing.T) {
	tc, _ := Lookup("data.unlink_recreate_immediate")
	l, _ := check.New(tc.Spec)
	c := publicationContext(t, l)
	var events []string
	c.Client = immediateOrder{c.Client.(*publicationFixture), &events}
	c.Reader = immediateOrder{c.Reader.(*publicationFixture), &events}
	if err := tc.Run(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	if strings.Join(events, ",") != "write,read,remove,write,read,remove,exists" {
		t.Fatal(events)
	}
}
