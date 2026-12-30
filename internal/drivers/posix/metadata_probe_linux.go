package posix

import (
	"fmt"
	"os"
	"syscall"
)

// MetadataProbe is confined to fixed names in the current case's pinned
// directory. The caller binds the operation to the creating client's inode.
// Never translate a failed guard into a tested syscall's errno.
func (r *Root) MetadataProbe(op, path, target string, ino uint64) error {
	if r.unsafeMutation || ino == 0 || !SafeName(path) {
		return fmt.Errorf("invalid probe identity")
	}
	peer := r.readOnly && !r.ownInstance
	switch op {
	case "md_times", "md_move_link", "md_stat_child", "md_unlink_missing", "md_unlink_repeat", "md_truncate_negative", "md_truncate_dir":
		return r.singleProbe(op, path, target, ino)
	case "pin_child", "race_child":
		return r.probeChild(op, path, target, ino)
	case "link_exists", "link_missing":
		return r.probeFailedLink(op, path, target, ino)
	case "permission_open":
		if !peer || (path != "source" && path != "target") || target != "" {
			return fmt.Errorf("invalid permission open")
		}
	case "deny_chmod", "deny_write", "deny_unlink", "deny_rename":
		if !peer || path != "protected" || (op == "deny_rename" && target != "moved") || (op != "deny_rename" && target != "") {
			return fmt.Errorf("invalid permission probe")
		}
	case "race_unlink", "race_rename":
		if len(path) != 5 || path[:4] != "src-" || path[4] < '0' || path[4] > '7' ||
			(op == "race_unlink" && (!peer || target != "")) || (op == "race_rename" && (!r.ownInstance || target != "dst-"+path[4:])) {
			return fmt.Errorf("invalid race probe")
		}
	case "rename_conflict":
		valid := path == "plain" && target == "source" ||
			path == "source" && (target == "plain" || target == "source/nested")
		if !r.ownInstance || r.readOnly || !valid {
			return fmt.Errorf("invalid rename conflict")
		}
	case "rename_nonempty":
		if !r.ownInstance || path != "source" || target != "target" {
			return fmt.Errorf("invalid directory replacement")
		}
	default:
		return fmt.Errorf("unknown metadata probe")
	}
	dir, err := r.root.Open(".")
	if err != nil {
		return fmt.Errorf("probe directory: %v", err)
	}
	defer dir.Close()
	fd := int(dir.Fd())
	now, err := r.root.Lstat(path)
	// A peer may have removed the name since both sides verified the same
	// inode. Still issue the syscall so only its real ENOENT can win the test.
	missing := os.IsNotExist(err) && (op == "race_unlink" || op == "race_rename")
	if !missing {
		if err != nil {
			return fmt.Errorf("probe stat: %v", err)
		}
		st, ok := now.Sys().(*syscall.Stat_t)
		if !ok || st.Ino != ino {
			return fmt.Errorf("probe identity changed")
		}
		if op == "rename_conflict" {
			for _, name := range []string{"source", "plain"} {
				if err := r.verifyOwnedTree(name); err != nil {
					return fmt.Errorf("conflict guard: %v", err)
				}
			}
			if r.ownedDirs["source"] == nil || r.owned["plain"] == nil {
				return fmt.Errorf("expected owned directory and file")
			}
			parent, leaf, e := r.openParent(target, true)
			if e != nil {
				return fmt.Errorf("target parent guard: %v", e)
			}
			defer parent.Close()
			if target == "source/nested" {
				if _, e := r.Lstat(target); !os.IsNotExist(e) {
					return fmt.Errorf("nested destination must not exist")
				}
			}
			err = syscall.Renameat(fd, path, int(parent.Fd()), leaf)
			if err == nil {
				r.unsafeMutation = true
			}
			return err
		}
		if op == "rename_nonempty" {
			if !now.IsDir() {
				return fmt.Errorf("expected directory")
			}
			for _, name := range []string{path, target} {
				if err = r.verifyOwnedTree(name); err != nil {
					return fmt.Errorf("directory guard: %v", err)
				}
				names, e := r.ReadDirAt(name)
				if e != nil || len(names) == 0 {
					return fmt.Errorf("expected nonempty owned directory")
				}
			}
			err = syscall.Renameat(fd, path, fd, target)
			if err == nil {
				r.unsafeMutation = true
			}
			return err
		}
		if !now.Mode().IsRegular() || st.Nlink != 1 && !(op == "permission_open" && st.Nlink == 2) {
			return fmt.Errorf("expected a single regular file")
		}
	}
	switch op {
	case "race_rename":
		old, ok := r.owned[path]
		if !ok || old.Sys().(*syscall.Stat_t).Ino != ino || (!missing && !os.SameFile(now, old)) {
			return fmt.Errorf("race source not owned")
		}
		if err = renameNoReplace(fd, path, fd, target); err != nil {
			return err
		}
		delete(r.owned, path)
		r.owned[target] = old
		return nil
	case "deny_chmod":
		f, e := r.root.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if e != nil {
			return fmt.Errorf("open chmod fixture: %v", e)
		}
		defer f.Close()
		info, e := f.Stat()
		if e != nil || !os.SameFile(now, info) {
			return fmt.Errorf("chmod target changed")
		}
		return f.Chmod(0666)
	case "deny_write", "permission_open":
		f, e := r.root.OpenFile(path, os.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if e != nil {
			return e
		}
		info, e := f.Stat()
		if e != nil || !os.SameFile(now, info) {
			f.Close()
			return fmt.Errorf("opened a different file")
		}
		if op == "permission_open" {
			// Only the open itself is tested. Never truncate or write the peer file.
			if err := f.Close(); err != nil {
				return fmt.Errorf("close after open: %v", err)
			}
			return nil
		}
		_, e = f.WriteAt([]byte{0x51}, 0)
		closeErr := f.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return fmt.Errorf("unexpected write succeeded, close: %v", closeErr)
		}
		return nil
	case "deny_rename":
		return renameNoReplace(fd, path, fd, target)
	default:
		return syscall.Unlinkat(fd, path)
	}
}
