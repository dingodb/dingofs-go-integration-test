package posix

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"syscall"
	"time"
)

func (r *Root) Mkdir(path string) error {
	parent, leaf, err := r.boundPath(path, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	if err = parent.Mkdir(leaf, r.dirMode); err != nil {
		return err
	}
	d, err := parent.OpenFile(leaf, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		r.unsafeMutation = true
		return err
	}
	defer d.Close()
	if err = d.Chmod(r.dirMode); err != nil {
		r.unsafeMutation = true
		return err
	}
	info, err := d.Stat()
	if err != nil {
		r.unsafeMutation = true
		return err
	}
	current, err := parent.Lstat(leaf)
	if err != nil || !os.SameFile(info, current) {
		r.unsafeMutation = true
		return fmt.Errorf("created directory identity changed: %s", path)
	}
	r.ownedDirs[path] = info
	return nil
}

func (r *Root) ReadDirAt(path string) ([]string, error) {
	parent, leaf, err := r.boundPath(path, false)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	d, err := parent.OpenFile(leaf, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	sort.Strings(names)
	return names, err
}

// ReadDirPagesAt keeps the directory FD open across bounded reads so the
// filesystem's readdir offsets are exercised rather than restarting each page.
func (r *Root) ReadDirPagesAt(path string, pageSize int) ([][]string, error) {
	if pageSize < 1 || pageSize > 4096 {
		return nil, fmt.Errorf("invalid directory page size %d", pageSize)
	}
	parent, leaf, err := r.boundPath(path, false)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	d, err := parent.OpenFile(leaf, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	var pages [][]string
	for {
		names, e := d.Readdirnames(pageSize)
		if len(names) > 0 {
			pages = append(pages, names)
		}
		if e == nil {
			continue
		}
		if errors.Is(e, io.EOF) {
			return pages, nil
		}
		return nil, e
	}
}

func (r *Root) Rmdir(path string) error {
	parent, leaf, err := r.boundPath(path, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	old, ok := r.ownedDirs[path]
	if !ok {
		return fmt.Errorf("unowned directory %s", path)
	}
	now, err := parent.Lstat(leaf)
	if err != nil {
		return err
	}
	if !now.IsDir() || !os.SameFile(old, now) {
		return fmt.Errorf("owned directory replaced: %s", path)
	}
	if err = parent.Remove(leaf); err != nil {
		return err
	}
	delete(r.ownedDirs, path)
	return nil
}

func inTree(path, tree string) bool { return path == tree || strings.HasPrefix(path, tree+"/") }

// verifyOwnedTree checks actual contents as well as recorded descendants. It
// never treats everything below a directory as implicitly owned.
func (r *Root) verifyOwnedTree(path string) error {
	seen := map[string]bool{}
	var visit func(string) error
	visit = func(p string) error {
		info, err := r.Stat(p)
		if err != nil {
			return err
		}
		old, ok := r.owned[p]
		if info.IsDir() {
			old, ok = r.ownedDirs[p]
		}
		if !ok || !os.SameFile(old, info) || (!info.IsDir() && !info.Mode().IsRegular()) {
			return fmt.Errorf("foreign or replaced tree entry %s", p)
		}
		seen[p] = true
		if info.IsDir() {
			names, err := r.ReadDirAt(p)
			if err != nil {
				return err
			}
			for _, name := range names {
				if err = visit(p + "/" + name); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := visit(path); err != nil {
		return err
	}
	for _, entries := range []map[string]os.FileInfo{r.owned, r.ownedDirs} {
		for p := range entries {
			if inTree(p, path) && !seen[p] {
				return fmt.Errorf("owned tree entry missing %s", p)
			}
		}
	}
	return nil
}

func (r *Root) renameOwned(oldName, newName string) error {
	if !SafeRelativePath(oldName) || !SafeRelativePath(newName) || oldName == newName || strings.HasPrefix(newName, oldName+"/") {
		return fmt.Errorf("invalid rename")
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
	old, ok := r.owned[oldName]
	dir := false
	if !ok {
		old, ok = r.ownedDirs[oldName]
		dir = ok
	}
	if !ok {
		return fmt.Errorf("refusing to rename unowned source %s", oldName)
	}
	now, err := source.Lstat(oldLeaf)
	if err != nil || !os.SameFile(old, now) || dir != now.IsDir() || (!dir && !now.Mode().IsRegular()) {
		return fmt.Errorf("owned source changed: %s: %v", oldName, err)
	}
	if dir {
		if err = r.verifyOwnedTree(oldName); err != nil {
			return err
		}
	}
	if _, err = target.Lstat(newLeaf); err == nil {
		return fmt.Errorf("rename destination exists: %s", newName)
	} else if !os.IsNotExist(err) {
		return err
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
	rename := r.renameFn
	if rename == nil {
		rename = renameNoReplace
	}
	if err = rename(int(a.Fd()), oldLeaf, int(b.Fd()), newLeaf); err != nil {
		return err
	}
	// Verify all migrated identities before committing the ownership transaction.
	for _, entries := range []map[string]os.FileInfo{r.owned, r.ownedDirs} {
		for p, identity := range entries {
			if !inTree(p, oldName) {
				continue
			}
			next := newName + strings.TrimPrefix(p, oldName)
			current, e := r.Stat(next)
			if e != nil || !os.SameFile(identity, current) {
				r.unsafeMutation = true
				return fmt.Errorf("renamed tree identity changed: %s: %v", next, e)
			}
		}
	}
	for _, entries := range []map[string]os.FileInfo{r.owned, r.ownedDirs} {
		updated := map[string]os.FileInfo{}
		for p, i := range entries {
			if inTree(p, oldName) {
				updated[newName+strings.TrimPrefix(p, oldName)] = i
				delete(entries, p)
			}
		}
		for p, i := range updated {
			entries[p] = i
		}
	}
	return nil
}

func (r *Root) cleanOwnedDirectories() error {
	names := make([]string, 0, len(r.ownedDirs))
	for name := range r.ownedDirs {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := strings.Count(names[i], "/"), strings.Count(names[j], "/")
		if a != b {
			return a > b
		}
		return names[i] < names[j]
	})
	var errs []error
	for _, name := range names {
		var err error
		for attempt := 0; attempt < 200; attempt++ {
			err = r.Rmdir(name)
			if Errno(err) != int(syscall.ENOTEMPTY) {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if err != nil {
			if Errno(err) == int(syscall.ENOTEMPTY) {
				if remaining, listErr := r.ReadDirAt(name); listErr == nil {
					err = fmt.Errorf("owned directory %s remains nonempty after cleanup: %v: %w", name, remaining, err)
				}
			}
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// ProbeExclusive exercises O_EXCL on an existing file owned by this actor.
// Normal OpenFile on an owned name would truncate it instead.
func (r *Root) ProbeExclusive(path string) error {
	parent, leaf, err := r.boundPath(path, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	old, owned := r.owned[path]
	current, err := parent.Lstat(leaf)
	if err != nil || !owned || !current.Mode().IsRegular() || !os.SameFile(old, current) {
		return fmt.Errorf("exclusive probe requires an unchanged owned file: %s", path)
	}
	f, err := parent.OpenFile(leaf, os.O_CREATE|os.O_WRONLY|os.O_EXCL|syscall.O_NOFOLLOW, r.fileMode)
	if err != nil {
		return err
	}
	// Creation succeeded unexpectedly. Preserve the namespace for diagnosis.
	r.unsafeMutation = true
	return f.Close()
}

// NameLimit reads the mounted filesystem's limit in bytes for one component.
func (r *Root) NameLimit() (int64, error) {
	f, err := r.root.Open(".")
	if err != nil {
		return 0, err
	}
	defer f.Close()
	var st syscall.Statfs_t
	if err = syscall.Fstatfs(int(f.Fd()), &st); err != nil {
		return 0, err
	}
	return int64(st.Namelen), nil
}
