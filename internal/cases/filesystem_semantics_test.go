package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/control"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"path"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type semanticsClient struct {
	Client
	dirs                                         map[string]bool
	data                                         map[string][]byte
	manifest                                     executor.ManifestSummary
	links                                        map[string]executor.FileMetadata
	targets                                      map[string]string
	xattrs                                       map[string]map[string][]byte
	badRead                                      bool
	byteLimit, inodeLimit, usedBytes, usedInodes int64
}
type semanticsControl struct {
	client   *semanticsClient
	quotas   map[string]control.Quota
	restored bool
}

func (s *semanticsControl) GetQuota(_ context.Context, p string) (control.Quota, error) {
	q := s.quotas[p]
	q.Path = p
	q.UsedBytes, q.UsedInodes = s.client.usedBytes, s.client.usedInodes
	return q, nil
}
func (s *semanticsControl) SetFilesystemQuota(_ context.Context, b, i int64) (control.Quota, error) {
	s.client.byteLimit, s.client.inodeLimit = b, i
	q := control.Quota{Path: "/", CapacityLimit: b, InodeLimit: i}
	s.quotas["/"] = q
	return q, nil
}
func (s *semanticsControl) SetDirectoryQuota(_ context.Context, p string, b, i int64) (control.Quota, error) {
	q := control.Quota{Path: p, CapacityLimit: b, InodeLimit: i}
	s.quotas[p] = q
	return q, nil
}
func (s *semanticsControl) ClearQuota(_ context.Context, p string) (control.Quota, error) {
	s.client.byteLimit, s.client.inodeLimit = 0, 0
	delete(s.quotas, p)
	return control.Quota{Path: p}, nil
}
func (s *semanticsControl) DirInfo(_ context.Context, name string) (control.DirStat, error) {
	return s.count(name, false), nil
}
func (s *semanticsControl) DirInfoRecursive(_ context.Context, name string) (control.DirStat, error) {
	return s.count(name, true), nil
}
func (s *semanticsControl) DirSync(ctx context.Context, name string) (control.DirStat, error) {
	return s.DirInfo(ctx, name)
}

func (s *semanticsControl) count(name string, recursive bool) control.DirStat {
	stat := control.DirStat{Path: name}
	inScope := func(entry string) bool {
		if recursive {
			return entry == name || strings.HasPrefix(entry, name+"/")
		}
		return path.Dir(entry) == name
	}
	for file, data := range s.client.data {
		if inScope(file) {
			stat.Files++
			stat.Length += int64(len(data))
		}
	}
	for dir := range s.client.dirs {
		if inScope(dir) {
			stat.Directories++
		}
	}
	stat.Inodes = stat.Files + stat.Directories
	return stat
}
func (*semanticsControl) WarmupDirectory(context.Context, string) (control.WarmupResult, error) {
	return control.WarmupResult{RequestID: "d", Files: 2}, nil
}
func (*semanticsControl) WarmupFileList(context.Context, []string) (control.WarmupResult, error) {
	return control.WarmupResult{RequestID: "f", Files: 2}, nil
}
func (s *semanticsControl) TrashList(context.Context, string) ([]control.TrashEntry, error) {
	if s.restored {
		return nil, nil
	}
	return []control.TrashEntry{{Filesystem: "fixture", Bucket: "b", Name: "victim", Inode: 1}}, nil
}
func (s *semanticsControl) TrashRestore(context.Context, control.TrashEntry) (control.TrashEntry, error) {
	s.client.data["victim"] = []byte("trash-integrity")
	s.restored = true
	return control.TrashEntry{Filesystem: "fixture", Bucket: "b", Name: "victim", Inode: 1}, nil
}

func (s *semanticsClient) WriteFile(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	if s.data == nil {
		s.data = map[string][]byte{}
	}
	old, exists := s.data[name]
	nextBytes, nextInodes := s.usedBytes-int64(len(old))+int64(len(data)), s.usedInodes
	if !exists {
		nextInodes++
	}
	if s.byteLimit > 0 && nextBytes > s.byteLimit || s.inodeLimit > 0 && nextInodes > s.inodeLimit {
		return executor.OpResult{Errno: int(syscall.EDQUOT)}, nil
	}
	s.usedBytes, s.usedInodes = nextBytes, nextInodes
	s.data[name] = append([]byte(nil), data...)
	if s.links == nil {
		s.links = map[string]executor.FileMetadata{}
	}
	if s.links[name].Inode == 0 {
		s.links[name] = executor.FileMetadata{Inode: uint64(len(s.links) + 1), Nlink: 1, Size: int64(len(data))}
	}
	return executor.OpResult{Bytes: int64(len(data))}, nil
}
func (s *semanticsClient) ReadFile(_ context.Context, name string) ([]byte, executor.OpResult, error) {
	if target, ok := s.targets[name]; ok {
		name = target
	}
	data, ok := s.data[name]
	if !ok {
		return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	return append([]byte(nil), data...), executor.OpResult{Bytes: int64(len(data))}, nil
}
func (s *semanticsClient) Remove(_ context.Context, name string) (executor.OpResult, error) {
	if old, ok := s.data[name]; ok {
		s.usedBytes -= int64(len(old))
		s.usedInodes--
	}
	delete(s.data, name)
	removed := s.links[name]
	delete(s.links, name)
	if removed.Nlink > 1 {
		for path, m := range s.links {
			if m.Inode == removed.Inode {
				m.Nlink--
				s.links[path] = m
			}
		}
	}
	delete(s.xattrs, name)
	return executor.OpResult{}, nil
}
func (s *semanticsClient) Rename(_ context.Context, oldName, newName string) (executor.OpResult, error) {
	data, ok := s.data[oldName]
	if !ok {
		return executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	s.data[newName] = data
	delete(s.data, oldName)
	s.links[newName] = s.links[oldName]
	delete(s.links, oldName)
	if s.xattrs != nil {
		s.xattrs[newName] = s.xattrs[oldName]
		delete(s.xattrs, oldName)
	}
	return executor.OpResult{}, nil
}
func (s *semanticsClient) RenameReplace(ctx context.Context, source, target string) (executor.OpResult, error) {
	if s.links[source].Inode != 0 && s.links[source].Inode == s.links[target].Inode {
		return executor.OpResult{}, nil
	}
	return s.Rename(ctx, source, target)
}
func (s *semanticsClient) Exists(_ context.Context, name string) (bool, executor.OpResult, error) {
	_, ok := s.data[name]
	return ok, executor.OpResult{}, nil
}
func (s *semanticsClient) Mkdir(_ context.Context, name string) (executor.OpResult, error) {
	if s.dirs == nil {
		s.dirs = make(map[string]bool)
	}
	s.dirs[name] = true
	return executor.OpResult{}, nil
}
func (s *semanticsClient) ReadDirAt(context.Context, string) ([]string, executor.OpResult, error) {
	return nil, executor.OpResult{}, nil
}
func (s *semanticsClient) Rmdir(context.Context, string) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}

func (s *semanticsClient) BuildManifest(context.Context, string) (executor.ManifestSummary, executor.OpResult, error) {
	return s.manifest, executor.OpResult{Bytes: s.manifest.Entries}, nil
}
func (s *semanticsClient) Link(_ context.Context, oldName, newName string) (executor.OpResult, error) {
	meta, ok := s.links[oldName]
	if !ok {
		return executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	meta.Nlink++
	s.links[oldName], s.links[newName] = meta, meta
	s.data[newName] = s.data[oldName]
	if s.xattrs != nil {
		s.xattrs[newName] = s.xattrs[oldName]
	}
	return executor.OpResult{}, nil
}
func (s *semanticsClient) Truncate(_ context.Context, name string, size int64) (executor.OpResult, error) {
	b := s.data[name]
	if int64(len(b)) >= size {
		s.data[name] = append([]byte(nil), b[:size]...)
	} else {
		s.data[name] = append(b, make([]byte, int(size)-len(b))...)
	}
	m := s.links[name]
	m.Size = size
	s.links[name] = m
	return executor.OpResult{}, nil
}
func (s *semanticsClient) Lstat(_ context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, ok := s.links[name]
	if !ok {
		return executor.FileMetadata{}, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	return meta, executor.OpResult{}, nil
}
func (s *semanticsClient) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	return s.Lstat(ctx, name)
}
func (s *semanticsClient) ReadDir(context.Context) ([]string, executor.OpResult, error) {
	return nil, executor.OpResult{}, nil
}
func (s *semanticsClient) StatFollow(_ context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	target, ok := s.targets[name]
	if !ok {
		return s.Lstat(context.Background(), name)
	}
	return s.Lstat(context.Background(), target)
}
func (s *semanticsClient) Symlink(_ context.Context, target, name string) (executor.OpResult, error) {
	s.targets[name] = target
	s.links[name] = executor.FileMetadata{Inode: uint64(len(s.links) + 100), Nlink: 1, IsSymlink: true}
	return executor.OpResult{}, nil
}
func (s *semanticsClient) Readlink(_ context.Context, name string) (string, executor.OpResult, error) {
	target, ok := s.targets[name]
	if !ok {
		return "", executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	return target, executor.OpResult{}, nil
}
func (s *semanticsClient) SetXattr(_ context.Context, name, key string, value []byte, flags int) (executor.OpResult, error) {
	_, exists := s.xattrs[name][key]
	if flags == xattrCreate && exists {
		return executor.OpResult{Errno: int(syscall.EEXIST)}, nil
	}
	if flags == xattrReplace && !exists {
		return executor.OpResult{Errno: int(syscall.ENODATA)}, nil
	}
	if s.xattrs[name] == nil {
		s.xattrs[name] = map[string][]byte{}
	}
	s.xattrs[name][key] = append([]byte(nil), value...)
	return executor.OpResult{Bytes: int64(len(value))}, nil
}
func (s *semanticsClient) GetXattr(_ context.Context, name, key string) ([]byte, executor.OpResult, error) {
	value, ok := s.xattrs[name][key]
	if !ok {
		return nil, executor.OpResult{Errno: int(syscall.ENODATA)}, nil
	}
	if s.badRead && len(value) > 0 {
		value = append([]byte(nil), value...)
		value[0] ^= 1
	}
	return append([]byte(nil), value...), executor.OpResult{Bytes: int64(len(value))}, nil
}
func (s *semanticsClient) ListXattr(_ context.Context, name string) ([]string, executor.OpResult, error) {
	var names []string
	for key := range s.xattrs[name] {
		names = append(names, key)
	}
	slices.Sort(names)
	return names, executor.OpResult{}, nil
}
func (s *semanticsClient) RemoveXattr(_ context.Context, name, key string) (executor.OpResult, error) {
	delete(s.xattrs[name], key)
	return executor.OpResult{}, nil
}

func semanticsLedger(t *testing.T, keys ...string) *check.Ledger {
	t.Helper()
	ledger, err := check.New(check.Spec{Required: keys})
	if err != nil {
		t.Fatal(err)
	}
	return ledger
}

func TestMetadataCrossClientManifestRejectsMissingEntry(t *testing.T) {
	want := executor.ManifestSummary{Entries: 10000, Files: 9990, Directories: 10, SHA256: strings.Repeat("a", 64)}
	writer := &semanticsClient{manifest: want, data: map[string][]byte{}, links: map[string]executor.FileMetadata{}}
	reader := &semanticsClient{manifest: want, data: writer.data, links: writer.links}
	reader.manifest.Entries--
	ledger := semanticsLedger(t, "writer-created", "writer-manifest", "reader-manifest", "metadata-match")
	err := MetadataCrossClientManifest(context.Background(), &CaseContext{Client: writer, Reader: reader, Checks: ledger, parameters: map[string]string{"entry_count": "10000"}})
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("missing manifest entry accepted: err=%v result=%+v", err, ledger.Finish())
	}
}

func TestHardlinkInodeCoherenceRejectsWrongReaderInode(t *testing.T) {
	data := map[string][]byte{}
	writer := &semanticsClient{data: data, links: map[string]executor.FileMetadata{"source": {Inode: 11, Nlink: 1}}}
	reader := &semanticsClient{data: data, links: map[string]executor.FileMetadata{"source": {Inode: 11, Nlink: 2}, "alias": {Inode: 12, Nlink: 2}}}
	ledger := semanticsLedger(t, "source-published", "link-created", "same-inode", "nlink-two", "alias-content", "preserved/source", "preserved/alias", "source-absent", "remaining-inode", "remaining-nlink", "remaining-link")
	err := HardlinkInodeCoherence(context.Background(), &CaseContext{Client: writer, Reader: reader, Checks: ledger, Seed: 1, ConsistencyWindow: time.Second})
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("wrong hardlink inode accepted: err=%v result=%+v", err, ledger.Finish())
	}
}

func TestXattrCrossClientVisibilityRejectsStaleValue(t *testing.T) {
	writer := &semanticsClient{data: map[string][]byte{}, links: map[string]executor.FileMetadata{}, xattrs: map[string]map[string][]byte{}}
	reader := &semanticsClient{data: writer.data, links: writer.links, xattrs: writer.xattrs, badRead: true}
	ledger := semanticsLedger(t, "file-created", "xattr-set", "reader-value", "xattr-updated", "reader-updated", "xattr-removed", "reader-removed")
	err := XattrCrossClientVisibility(context.Background(), &CaseContext{Client: writer, Reader: reader, Checks: ledger})
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatalf("stale xattr accepted: err=%v result=%+v", err, ledger.Finish())
	}
}

func newSemanticsClient() *semanticsClient {
	return &semanticsClient{data: map[string][]byte{}, links: map[string]executor.FileMetadata{}, targets: map[string]string{}, xattrs: map[string]map[string][]byte{}}
}

func TestSymlinkSemantics(t *testing.T) {
	client := newSemanticsClient()
	ledger := semanticsLedger(t, "target-created", "link-created", "readlink-target", "lstat-link", "stat-target", "content-through-link")
	if err := SymlinkSemantics(context.Background(), &CaseContext{Client: client, Reader: client, Checks: ledger}); err != nil || ledger.Finish().Status != report.Pass {
		t.Fatalf("symlink semantics failed: err=%v result=%+v", err, ledger.Finish())
	}
}

func TestXattrLifecycleMatrix(t *testing.T) {
	client := newSemanticsClient()
	ledger := semanticsLedger(t, "file-created", "create", "create-visible", "replace", "replace-visible", "listed", "removed")
	if err := XattrLifecycleMatrix(context.Background(), &CaseContext{Client: client, Checks: ledger}); err != nil || ledger.Finish().Status != report.Pass {
		t.Fatalf("xattr lifecycle failed: err=%v result=%+v", err, ledger.Finish())
	}
}

func TestXattrNamespaceMutationMatrix(t *testing.T) {
	client := newSemanticsClient()
	ledger := semanticsLedger(t, "file-created", "keys-created", "keys-listed", "middle-updated", "alpha-unchanged", "omega-unchanged", "edge-removed", "final-list", "final-middle", "final-omega", "duplicate/errno", "duplicate/keys", "duplicate/user.alpha", "duplicate/user.middle", "duplicate/user.omega", "missing/errno", "missing/keys", "missing/user.alpha", "missing/user.middle", "missing/user.omega")
	if err := XattrNamespaceMutationMatrix(context.Background(), &CaseContext{Client: client, Checks: ledger}); err != nil || ledger.Finish().Status != report.Pass {
		t.Fatalf("xattr namespace matrix failed: err=%v result=%+v", err, ledger.Finish())
	}
}

func TestXattrUnlinkRecreateIsolation(t *testing.T) {
	client := newSemanticsClient()
	ledger := semanticsLedger(t, "old-created", "old-value", "unlinked", "recreated", "old-xattr-absent", "new-value")
	if err := XattrUnlinkRecreateIsolation(context.Background(), &CaseContext{Client: client, Checks: ledger}); err != nil || ledger.Finish().Status != report.Pass {
		t.Fatalf("xattr recreate isolation failed: err=%v result=%+v", err, ledger.Finish())
	}
}

func TestXattrLargeValueBoundary(t *testing.T) {
	client := newSemanticsClient()
	ledger := semanticsLedger(t, "file-created", "large-set", "large-content")
	if err := XattrLargeValueBoundary(context.Background(), &CaseContext{Client: client, Checks: ledger, Seed: 9, parameters: map[string]string{"value_size": "65535"}}); err != nil || ledger.Finish().Status != report.Pass {
		t.Fatalf("large xattr failed: err=%v result=%+v", err, ledger.Finish())
	}
}
