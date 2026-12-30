package posix

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

func SafeName(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, "/\\\x00\n\r")
}

func ValidTestSubdir(p string) bool {
	if p == "" {
		return true
	}
	if filepath.IsAbs(p) || filepath.Clean(p) != p {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if !SafeName(part) {
			return false
		}
	}
	return true
}

func CheckTestSubdir(mount, subdir string) error {
	if !ValidTestSubdir(subdir) {
		return fmt.Errorf("unsafe test_subdir %q", subdir)
	}
	if subdir == "" {
		return nil
	}
	m, err := os.OpenRoot(mount)
	if err != nil {
		return err
	}
	defer m.Close()
	var prefix string
	for _, part := range strings.Split(subdir, "/") {
		prefix = filepath.Join(prefix, part)
		info, err := m.Lstat(prefix)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("unsafe or missing test_subdir %q: %v", prefix, err)
		}
	}
	return nil
}

func openTestRoot(mount, subdir string) (*os.Root, error) {
	if err := CheckTestSubdir(mount, subdir); err != nil {
		return nil, err
	}
	if subdir == "" {
		return os.OpenRoot(mount)
	}
	m, err := os.OpenRoot(mount)
	if err != nil {
		return nil, err
	}
	defer m.Close()
	return m.OpenRoot(subdir)
}

type handoffEvidence struct {
	marker, payload *os.File
	token, digest   string
	size            int64
}

func (h *handoffEvidence) close() error {
	return errors.Join(h.marker.Close(), h.payload.Close())
}

type Root struct {
	atomicPins            map[string]*atomicPin
	childProbes           map[string]*childProbe
	mapped                *mappedHandle
	handoff               *handoffEvidence
	root, run             *os.Root
	instance              string
	owned                 map[string]os.FileInfo
	readOnly, ownInstance bool
	fileMode              os.FileMode
	dirMode               os.FileMode
	ownedDirs             map[string]os.FileInfo
	ownedLinks            map[string]os.FileInfo
	unsafeMutation        bool
	renameFn              func(int, string, int, string) error
}

func Open(mount, run, instance string) (*Root, error) {
	return OpenAt(mount, "", run, instance)
}

func OpenCrossHost(mount, run, instance string) (*Root, error) {
	return OpenCrossHostAt(mount, "", run, instance)
}
func OpenAt(mount, subdir, run, instance string) (*Root, error) {
	return open(mount, subdir, run, instance, ".dingofs-test", 0700, 0600)
}
func OpenCrossHostAt(mount, subdir, run, instance string) (*Root, error) {
	return OpenCrossHostAtWithPermissions(mount, subdir, run, instance, 0755, 0644)
}
func CrossHostNamespaceName(dirMode, fileMode os.FileMode) string {
	if dirMode == 0 && fileMode == 0 {
		dirMode, fileMode = 0755, 0644
	}
	if dirMode == 0755 && fileMode == 0644 {
		return ".dingofs-test-cross-host"
	}
	return fmt.Sprintf(".dingofs-test-cross-host-%04o-%04o", dirMode, fileMode)
}
func validCrossHostModes(dirMode, fileMode os.FileMode) bool {
	return dirMode&^os.FileMode(0777) == 0 && fileMode&^os.FileMode(0777) == 0 && dirMode&0700 == 0700 && dirMode&0022 == 0 && fileMode&0600 == 0600 && fileMode&0022 == 0
}
func OpenCrossHostAtWithPermissions(mount, subdir, run, instance string, dirMode, fileMode os.FileMode) (*Root, error) {
	if !validCrossHostModes(dirMode, fileMode) {
		return nil, fmt.Errorf("unsafe cross-host permissions")
	}
	return open(mount, subdir, run, instance, CrossHostNamespaceName(dirMode, fileMode), dirMode, fileMode)
}

func chmodRoot(root *os.Root, mode os.FileMode) error {
	d, err := root.Open(".")
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Chmod(mode)
}

func open(mount, subdir, run, instance, namespace string, dirMode, fileMode os.FileMode) (*Root, error) {
	if !SafeName(run) || !SafeName(instance) {
		return nil, fmt.Errorf("invalid namespace")
	}
	m, err := openTestRoot(mount, subdir)
	if err != nil {
		return nil, err
	}
	defer m.Close()
	mkdirErr := m.Mkdir(namespace, dirMode)
	createdNamespace := mkdirErr == nil
	if mkdirErr != nil && !os.IsExist(mkdirErr) {
		return nil, mkdirErr
	}
	i, err := m.Lstat(namespace)
	if err != nil || !i.IsDir() || i.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("unsafe namespace root: %v", err)
	}
	ns, err := m.OpenRoot(namespace)
	if err != nil {
		return nil, err
	}
	defer ns.Close()
	if createdNamespace {
		if err = chmodRoot(ns, dirMode); err != nil {
			return nil, err
		}
	}
	i, err = m.Lstat(namespace)
	if err != nil || i.Mode().Perm() != dirMode {
		return nil, fmt.Errorf("unsafe namespace root: %v", err)
	}
	mkdirErr = ns.Mkdir(run, dirMode)
	createdRun := mkdirErr == nil
	if mkdirErr != nil && !os.IsExist(mkdirErr) {
		return nil, mkdirErr
	}
	i, err = ns.Lstat(run)
	if err != nil || !i.IsDir() || i.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("unsafe run root: %v", err)
	}
	r, err := ns.OpenRoot(run)
	if err != nil {
		return nil, err
	}
	if createdRun {
		if err = chmodRoot(r, dirMode); err != nil {
			r.Close()
			return nil, err
		}
	}
	i, err = ns.Lstat(run)
	if err != nil || i.Mode().Perm() != dirMode {
		r.Close()
		return nil, fmt.Errorf("unsafe run root: %v", err)
	}
	if err = r.Mkdir(instance, dirMode); err != nil {
		r.Close()
		return nil, fmt.Errorf("exclusive instance: %w", err)
	}
	d, err := r.OpenRoot(instance)
	if err != nil {
		r.Close()
		return nil, err
	}
	if err = chmodRoot(d, dirMode); err != nil {
		d.Close()
		r.Close()
		return nil, err
	}
	return &Root{root: d, run: r, instance: instance, owned: map[string]os.FileInfo{}, ownedDirs: map[string]os.FileInfo{}, ownedLinks: map[string]os.FileInfo{}, ownInstance: true, fileMode: fileMode, dirMode: dirMode}, nil
}

func OpenShared(mount, run, instance string) (*Root, error) {
	return OpenSharedAt(mount, "", run, instance)
}

func OpenSharedCrossHost(mount, run, instance string) (*Root, error) {
	return OpenSharedCrossHostAt(mount, "", run, instance)
}
func OpenSharedAt(mount, subdir, run, instance string) (*Root, error) {
	return openShared(mount, subdir, run, instance, ".dingofs-test", 0700, 0600)
}
func OpenSharedCrossHostAt(mount, subdir, run, instance string) (*Root, error) {
	return OpenSharedCrossHostAtWithPermissions(mount, subdir, run, instance, 0755, 0644)
}

func OpenSharedCrossHostAtWithPermissions(mount, subdir, run, instance string, dirMode, fileMode os.FileMode) (*Root, error) {
	if !validCrossHostModes(dirMode, fileMode) {
		return nil, fmt.Errorf("unsafe cross-host permissions")
	}
	return openShared(mount, subdir, run, instance, CrossHostNamespaceName(dirMode, fileMode), dirMode, fileMode)
}

// OpenMutableSharedCrossHostAtWithPermissions joins an existing isolated
// namespace without taking ownership of it, while allowing the caller to
// create and remove only paths recorded as its own by Root.
func OpenMutableSharedCrossHostAtWithPermissions(mount, subdir, run, instance string, dirMode, fileMode os.FileMode) (*Root, error) {
	root, err := OpenSharedCrossHostAtWithPermissions(mount, subdir, run, instance, dirMode, fileMode)
	if err != nil {
		return nil, err
	}
	root.readOnly = false
	root.dirMode = dirMode
	return root, nil
}

func openShared(mount, subdir, run, instance, namespace string, dirMode, fileMode os.FileMode) (*Root, error) {
	if !SafeName(run) || !SafeName(instance) {
		return nil, fmt.Errorf("invalid namespace")
	}
	m, err := openTestRoot(mount, subdir)
	if err != nil {
		return nil, err
	}
	defer m.Close()
	for _, name := range []string{namespace, filepath.Join(namespace, run), filepath.Join(namespace, run, instance)} {
		info, e := m.Lstat(name)
		if e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != dirMode {
			return nil, fmt.Errorf("unsafe or missing shared namespace %s: %v", name, e)
		}
	}
	r, err := m.OpenRoot(filepath.Join(namespace, run))
	if err != nil {
		return nil, err
	}
	d, err := r.OpenRoot(instance)
	if err != nil {
		r.Close()
		return nil, err
	}
	return &Root{root: d, run: r, instance: instance, owned: map[string]os.FileInfo{}, ownedDirs: map[string]os.FileInfo{}, ownedLinks: map[string]os.FileInfo{}, readOnly: true, fileMode: fileMode}, nil
}

// OpenReclaimedAt takes ownership of one retained test instance only when its
// marker and complete payload still match the caller's expected data.
func OpenReclaimedAt(mount, subdir, run, instance, token, expectedDigest string, expectedSize int64) (*Root, error) {
	return openReclaimedAt(mount, subdir, run, instance, token, expectedDigest, expectedSize, false, 0700, 0600)
}

func OpenReclaimedCrossHostAt(mount, subdir, run, instance, token, expectedDigest string, expectedSize int64, dirMode, fileMode os.FileMode) (*Root, error) {
	return openReclaimedAt(mount, subdir, run, instance, token, expectedDigest, expectedSize, true, dirMode, fileMode)
}

func openReclaimedAt(mount, subdir, run, instance, token, expectedDigest string, expectedSize int64, crossHost bool, dirMode, fileMode os.FileMode) (*Root, error) {
	var r *Root
	var err error
	if crossHost {
		r, err = OpenSharedCrossHostAtWithPermissions(mount, subdir, run, instance, dirMode, fileMode)
	} else {
		r, err = OpenSharedAt(mount, subdir, run, instance)
	}
	if err != nil {
		return nil, err
	}
	if err = r.PrepareWriterHandoff(token, expectedDigest, expectedSize); err == nil {
		err = r.ActivateWriterHandoff(token, expectedDigest, expectedSize, dirMode, fileMode)
	}
	if err != nil {
		return nil, errors.Join(err, r.Close(false))
	}
	return r, nil
}

// PrepareWriterHandoff verifies V1 while it is independently readable. Keep
// both descriptors open so their inodes cannot be recycled before activation.
func (r *Root) PrepareWriterHandoff(token, digest string, size int64) error {
	if !r.readOnly || r.handoff != nil || token == "" || len(token) > 128 || size <= 0 || size > 16<<20 || len(digest) != 64 {
		return fmt.Errorf("invalid reclaim evidence")
	}
	marker, err := r.OpenFile(".owner", false)
	if err != nil {
		return err
	}
	payload, err := r.OpenFile("payload", false)
	if err != nil {
		return errors.Join(err, marker.Close())
	}
	h := &handoffEvidence{marker: marker, payload: payload, token: token, digest: digest, size: size}
	if _, err = r.verifyHandoffIdentity(h); err != nil {
		return errors.Join(err, h.close())
	}
	hash := sha256.New()
	n, err := io.Copy(hash, io.LimitReader(payload, size+1))
	if err != nil || n != size || hex.EncodeToString(hash.Sum(nil)) != digest {
		return errors.Join(fmt.Errorf("retained payload mismatch: read %d of %d", n, size), err, h.close())
	}
	r.handoff = h
	return nil
}

func (r *Root) verifyHandoffIdentity(h *handoffEvidence) (map[string]os.FileInfo, error) {
	dir, err := r.root.Stat(".")
	if err != nil {
		return nil, err
	}
	current, err := r.run.Lstat(r.instance)
	if err != nil || !os.SameFile(dir, current) {
		return nil, fmt.Errorf("instance identity changed: %v", err)
	}
	names, err := r.ReadDir()
	if err != nil || len(names) != 2 || names[0] != ".owner" || names[1] != "payload" {
		return nil, fmt.Errorf("retained instance has unexpected entries: %v: %v", names, err)
	}
	owned := make(map[string]os.FileInfo, 2)
	for name, f := range map[string]*os.File{".owner": h.marker, "payload": h.payload} {
		pinned, err := f.Stat()
		if err != nil {
			return nil, err
		}
		now, err := r.Stat(name)
		if err != nil || !now.Mode().IsRegular() || !os.SameFile(pinned, now) {
			return nil, fmt.Errorf("retained %s identity changed: %v", name, err)
		}
		owned[name] = now
	}
	if owned["payload"].Size() != h.size {
		return nil, fmt.Errorf("retained payload size mismatch")
	}
	markerBytes, err := io.ReadAll(io.NewSectionReader(h.marker, 0, int64(len(h.token))+1))
	if err != nil || string(markerBytes) != h.token {
		return nil, fmt.Errorf("retained owner marker mismatch: %v", err)
	}
	return owned, nil
}

// ActivateWriterHandoff authorizes the same files after the old helper closes.
// The case rewrites the same V1 inode between phases. Reading its bytes here
// would wait for its staged upload and invalidate the ordering under test.
func (r *Root) ActivateWriterHandoff(token, digest string, size int64, dirMode, fileMode os.FileMode) error {
	h := r.handoff
	if h == nil || h.token != token || h.digest != digest || h.size != size {
		return fmt.Errorf("unprepared writer handoff")
	}
	owned, err := r.verifyHandoffIdentity(h)
	r.handoff = nil
	if err = errors.Join(err, h.close()); err != nil {
		return err
	}
	r.readOnly = false
	r.ownInstance = true
	r.owned = owned
	r.fileMode = fileMode
	r.dirMode = dirMode
	return nil
}

func (r *Root) OpenFile(name string, write bool) (*os.File, error) {
	return r.OpenFileWithFlags(name, write, nil)
}

// OpenFileWithFlags records the actual flags only if the open was attempted.
func (r *Root) OpenFileWithFlags(name string, write bool, used *int) (*os.File, error) {
	parent, leaf, err := r.boundPath(name, write)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	flags := os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if write {
		if old, ok := r.owned[name]; ok {
			now, err := parent.Lstat(leaf)
			if err != nil || !os.SameFile(old, now) {
				return nil, fmt.Errorf("owned file replaced: %s", name)
			}
			flags = os.O_WRONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
		} else {
			flags = os.O_CREATE | os.O_EXCL | os.O_WRONLY | syscall.O_NOFOLLOW
		}
	}
	if used != nil {
		*used = flags
	}
	f, err := parent.OpenFile(leaf, flags, r.fileMode)
	if err != nil {
		return nil, err
	}
	i, err := f.Stat()
	if err != nil || !i.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("not a regular file: %v", err)
	}
	if write {
		// O_EXCL proves this actor created the leaf. Record that identity before
		// applying the requested mode so a chmod/truncate failure can still be
		// cleaned safely by Remove or Close.
		if flags&os.O_CREATE != 0 {
			r.owned[name] = i
		}
		if flags&os.O_CREATE != 0 && i.Mode().Perm() != r.fileMode {
			if err = f.Chmod(r.fileMode); err != nil {
				f.Close()
				return nil, err
			}
		}
		if old, ok := r.owned[name]; ok && !os.SameFile(old, i) {
			f.Close()
			return nil, fmt.Errorf("file identity changed")
		}
		r.owned[name] = i
		if err = f.Truncate(0); err != nil {
			f.Close()
			return nil, err
		}
	}
	return f, nil
}

// AppendFile opens only an unchanged file created by this actor. The kernel
// chooses the end offset for each write through O_APPEND.
func (r *Root) AppendFile(name string) (*os.File, error) {
	return r.AppendFileWithFlags(name, nil)
}
func (r *Root) AppendFileWithFlags(name string, used *int) (*os.File, error) {
	parent, leaf, err := r.boundPath(name, true)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	old, ok := r.owned[name]
	if !ok {
		return nil, fmt.Errorf("refusing to append unowned file %s", name)
	}
	before, err := parent.Lstat(leaf)
	if err != nil || !before.Mode().IsRegular() || !os.SameFile(old, before) {
		return nil, fmt.Errorf("owned file replaced: %s: %v", name, err)
	}
	flags := os.O_WRONLY | os.O_APPEND | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if used != nil {
		*used = flags
	}
	f, err := parent.OpenFile(leaf, flags, 0)
	if err != nil {
		return nil, err
	}
	after, err := f.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(old, after) {
		f.Close()
		return nil, fmt.Errorf("owned file changed during append open: %s: %v", name, err)
	}
	return f, nil
}

// OpenFileDirect reads a file owned by this actor or, for a joined read-only
// instance, a file created by the writer in that isolated namespace. The
// caller uses page-aligned buffers and aligned request sizes for O_DIRECT.
func (r *Root) OpenFileDirect(name string) (*os.File, error) {
	return r.OpenFileDirectWithFlags(name, nil)
}
func (r *Root) OpenFileDirectWithFlags(name string, used *int) (*os.File, error) {
	parent, leaf, err := r.boundPath(name, false)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	old, ok := r.owned[name]
	if !ok && !r.readOnly {
		return nil, fmt.Errorf("direct read requires owned file %s", name)
	}
	before, err := parent.Lstat(leaf)
	if err != nil || !before.Mode().IsRegular() || ok && !os.SameFile(old, before) {
		return nil, fmt.Errorf("direct read file is not a regular owned or joined file: %s", name)
	}
	flags := os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_DIRECT
	if used != nil {
		*used = flags
	}
	f, err := parent.OpenFile(leaf, flags, 0)
	if err != nil {
		return nil, err
	}
	now, err := f.Stat()
	if err != nil || !now.Mode().IsRegular() || !os.SameFile(before, now) {
		f.Close()
		return nil, fmt.Errorf("direct read file is not a regular owned or joined file: %s", name)
	}
	return f, nil
}

// ReadCacheStats reads only the DingoFS virtual stats file at the bound mount
// root. It returns a small allowlist, excluding unrelated process metrics.
func ReadCacheStats(mount string) ([]byte, error) {
	root, err := os.OpenRoot(mount)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.OpenFile(".stats", os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > 1<<20 {
		return nil, fmt.Errorf("cache stats exceed 1 MiB")
	}
	wanted := map[string]bool{
		"dingo_version": true,
		"dingofs_remote_cache_cluster_range_total_bytes": true,
		"dingofs_remote_cache_cluster_cache_total_bytes": true,
		"dingofs_remote_cache_cluster_put_total_bytes":   true,
		"dingofs_remote_cache_hit_count":                 true,
		"dingofs_remote_cache_miss_count":                true,
		"dingofs_disk_cache_group_load_total_bytes":      true,
		"dingofs_disk_cache_group_cache_total_bytes":     true,
		"dingofs_disk_cache_group_stage_total_bytes":     true,
		"dingofs_vfs_read_bps_total_count":               true,
		"dingofs_block_read_block_bps_total_count":       true,
		"dingofs_block_read_block_qps_total_count":       true,
		"dingofs_block_write_block_bps_total_count":      true,
	}
	var filtered strings.Builder
	for _, line := range strings.Split(string(raw), "\n") {
		key, _, ok := strings.Cut(line, ":")
		key = strings.TrimSpace(key)
		stageMetric := false
		if strings.HasPrefix(key, "dingofs_disk_cache_") && strings.HasSuffix(key, "_stage_blocks") {
			index := strings.TrimSuffix(strings.TrimPrefix(key, "dingofs_disk_cache_"), "_stage_blocks")
			_, parseErr := strconv.ParseUint(index, 10, 32)
			stageMetric = parseErr == nil
		}
		if ok && (wanted[key] || stageMetric) {
			filtered.WriteString(strings.TrimSpace(line))
			filtered.WriteByte('\n')
		}
	}
	return []byte(filtered.String()), nil
}
func (r *Root) Remove(name string) error {
	parent, leaf, err := r.boundPath(name, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	old, ok := r.owned[name]
	if !ok {
		return fmt.Errorf("refusing to remove unowned file %s", name)
	}
	now, err := parent.Lstat(leaf)
	if os.IsNotExist(err) {
		delete(r.owned, name)
		return nil
	}
	if err != nil {
		return err
	}
	if !os.SameFile(old, now) || now.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("owned file replaced: %s", name)
	}
	if err = parent.Remove(leaf); err != nil {
		return err
	}
	delete(r.owned, name)
	return nil
}
func (r *Root) Exists(name string) (bool, error) {
	parent, leaf, err := r.boundPath(name, false)
	if err != nil {
		return false, err
	}
	defer parent.Close()
	i, err := parent.Lstat(leaf)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !i.Mode().IsRegular() {
		return false, fmt.Errorf("unexpected file type")
	}
	return true, nil
}
func (r *Root) Stat(name string) (os.FileInfo, error) {
	parent, leaf, err := r.boundPath(name, false)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	return parent.Lstat(leaf)
}
func (r *Root) ReadDir() ([]string, error) {
	d, err := r.root.Open(".")
	if err != nil {
		return nil, err
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	return names, nil
}
func (r *Root) Rename(oldName, newName string) error {
	return r.renameOwned(oldName, newName)
}

// RenameReplace atomically replaces one owned regular file with another.
// Unlike Rename, the destination must already be owned by this root.
func (r *Root) RenameReplace(oldName, newName string) error {
	if r.readOnly || !SafeRelativePath(oldName) || !SafeRelativePath(newName) || oldName == newName {
		return fmt.Errorf("invalid rename replacement")
	}
	old, ok := r.owned[oldName]
	if !ok {
		return fmt.Errorf("refusing to replace from unowned source %s", oldName)
	}
	destination, ok := r.owned[newName]
	if !ok {
		return fmt.Errorf("refusing to replace unowned destination %s", newName)
	}
	source, oldLeaf, err := r.boundPath(oldName, true)
	if err != nil {
		return err
	}
	defer source.Close()
	target, newLeaf, err := r.boundPath(newName, true)
	if err != nil {
		return err
	}
	defer target.Close()
	oldNow, err := source.Lstat(oldLeaf)
	if err != nil || !oldNow.Mode().IsRegular() || !os.SameFile(old, oldNow) {
		return fmt.Errorf("owned source changed: %s: %v", oldName, err)
	}
	destNow, err := target.Lstat(newLeaf)
	if err != nil || !destNow.Mode().IsRegular() || !os.SameFile(destination, destNow) {
		return fmt.Errorf("owned destination changed: %s: %v", newName, err)
	}
	a, err := source.Open(".")
	if err != nil {
		return err
	}
	defer a.Close()
	b, err := target.Open(".")
	if err != nil {
		return err
	}
	defer b.Close()
	if err = syscall.Renameat(int(a.Fd()), oldLeaf, int(b.Fd()), newLeaf); err != nil {
		return err
	}
	now, err := target.Lstat(newLeaf)
	if err != nil || !os.SameFile(old, now) {
		r.unsafeMutation = true
		return fmt.Errorf("replaced destination identity changed: %s: %v", newName, err)
	}
	// A successful rename between hard links to the same inode is a no-op.
	if os.SameFile(old, destination) {
		remaining, err := source.Lstat(oldLeaf)
		if err != nil || !os.SameFile(old, remaining) {
			r.unsafeMutation = true
			return fmt.Errorf("same-inode rename lost source %s: %v", oldName, err)
		}
		return nil
	}
	delete(r.owned, oldName)
	r.owned[newName] = old
	return nil
}
func (r *Root) Truncate(name string, size int64) error {
	if size < 0 {
		return fmt.Errorf("invalid truncate")
	}
	parent, leaf, err := r.boundPath(name, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	old, owned := r.owned[name]
	if !owned {
		return fmt.Errorf("refusing to truncate unowned file %s", name)
	}
	now, err := parent.Lstat(leaf)
	if err != nil || !os.SameFile(old, now) || !now.Mode().IsRegular() {
		return fmt.Errorf("owned file changed: %s: %v", name, err)
	}
	f, err := parent.OpenFile(leaf, os.O_WRONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	now, err = f.Stat()
	if err != nil || !os.SameFile(old, now) {
		return fmt.Errorf("opened file identity changed: %s: %v", name, err)
	}
	return f.Truncate(size)
}
func (r *Root) Close(clean bool) error {
	var errs []error
	for _, pin := range r.atomicPins {
		if pin.held != nil {
			errs = append(errs, pin.held.Close())
		}
	}
	r.atomicPins = nil
	for _, p := range r.childProbes {
		errs = append(errs, p.close(clean && !r.unsafeMutation))
	}
	r.childProbes = nil
	if r.mapped != nil {
		errs = append(errs, r.mapped.close())
		r.mapped = nil
	}
	if r.handoff != nil {
		errs = append(errs, r.handoff.close())
		r.handoff = nil
	}
	if clean && r.unsafeMutation {
		errs = append(errs, fmt.Errorf("unsafe identity: namespace retained"))
		clean = false
	}
	if clean {
		for name := range r.ownedLinks {
			if err := r.removeOwnedLink(name); err != nil {
				errs = append(errs, err)
			}
		}
		for name := range r.owned {
			if err := r.Remove(name); err != nil {
				errs = append(errs, err)
			}
		}
		if err := r.cleanOwnedDirectories(); err != nil {
			errs = append(errs, err)
		}
	}
	info, err := r.root.Stat(".")
	if err != nil {
		errs = append(errs, err)
	}
	if err = r.root.Close(); err != nil {
		errs = append(errs, err)
	}
	if clean && r.ownInstance && info != nil {
		current, e := r.run.Lstat(r.instance)
		if e != nil || !os.SameFile(info, current) {
			errs = append(errs, fmt.Errorf("instance identity changed"))
		} else if e = r.run.Remove(r.instance); e != nil {
			if Errno(e) == int(syscall.ENOTEMPTY) {
				if retained, openErr := r.run.OpenRoot(r.instance); openErr == nil {
					if directory, dirErr := retained.Open("."); dirErr == nil {
						if names, readErr := directory.Readdirnames(-1); readErr == nil {
							e = fmt.Errorf("instance root remains nonempty after cleanup: %v: %w", names, e)
						}
						_ = directory.Close()
					}
					_ = retained.Close()
				}
			}
			errs = append(errs, e)
		}
	}
	if err = r.run.Close(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
func Errno(err error) int {
	var e syscall.Errno
	if errors.As(err, &e) {
		return int(e)
	}
	return 0
}
func FullWrite(w io.Writer, b []byte) (int64, error) {
	var total int64
	for len(b) > 0 {
		n, err := w.Write(b)
		if n < 0 || n > len(b) {
			return total, fmt.Errorf("invalid write count")
		}
		total += int64(n)
		b = b[n:]
		if err != nil {
			return total, err
		}
		if n == 0 {
			return total, io.ErrNoProgress
		}
	}
	return total, nil
}
func Namespace(mount, run, instance string) string {
	return filepath.Join(mount, ".dingofs-test", run, instance)
}

// SyncInstanceDir flushes the owned parent of top-level publication files.
func (r *Root) SyncInstanceDir() error {
	if r.readOnly || !r.ownInstance {
		return fmt.Errorf("cannot sync unowned instance")
	}
	d, e := r.root.Open(".")
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
