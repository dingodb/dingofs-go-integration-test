package posix

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Each case grants one operation to each participant, never to the observer.
// "read" uses the normal read-only path and is not a privileged probe.
var atomicPairs = map[string][2]string{
	"meta.unlink_unlink_race":   {"mc_unlink", "mc_unlink"},
	"meta.rename_rename_race":   {"mc_rename", "mc_alternate"},
	"meta.rmdir_rmdir_race":     {"mc_rmdir", "mc_rmdir"},
	"meta.rename_create_race":   {"mc_rename", "mc_create"},
	"meta.unlink_recreate_race": {"mc_recreate", "mc_unlink"},
	"meta.link_unlink_race":     {"mc_link", "mc_unlink"},
	"meta.chmod_access_race":    {"mc_revoke", "read"},
	"meta.xattr_update_race":    {"mc_set_a", "mc_set_b"},
}

func AtomicPair(id string) [2]string { return atomicPairs[id] }
func IsAtomicRace(id string) bool    { _, ok := atomicPairs[id]; return ok }

type atomicPin struct {
	id       string
	original os.FileInfo
	held     *os.File
	action   string
	done     bool
}

// Race participants establish identity before the barrier. In particular,
// a failed lookup during preparation can never count as the losing syscall.
func (r *Root) AtomicProbe(id, role, op, path string, ino uint64) error {
	pair, ok := atomicPairs[id]
	owner := role == "client1"
	if !ok || (!owner && role != "client2") || r.ownInstance != owner || r.readOnly == owner || r.unsafeMutation ||
		ino == 0 || len(path) != 4 || path[:3] != "mc-" || path[3] < '0' || path[3] > '7' {
		return fmt.Errorf("invalid race actor or fixture")
	}
	action := pair[0]
	if !owner {
		action = pair[1]
	}
	p := r.atomicPins[path]
	if op == "mc_prepare" {
		if p != nil {
			return fmt.Errorf("fixture already prepared")
		}
		info, err := r.root.Lstat(path)
		dir := action == "mc_rmdir"
		if err != nil || info.Sys().(*syscall.Stat_t).Ino != ino || info.IsDir() != dir || (!dir && (!info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1)) {
			return fmt.Errorf("invalid race fixture %s: %v", path, err)
		}
		if owner {
			original := r.owned[path]
			if dir {
				original = r.ownedDirs[path]
			}
			if original == nil || !os.SameFile(original, info) {
				return fmt.Errorf("unowned race fixture")
			}
		}
		for _, prefix := range []string{"to-", "alt-"} {
			if _, err := r.root.Lstat(prefix + path[3:]); !os.IsNotExist(err) {
				return fmt.Errorf("unexpected race destination: %v", err)
			}
		}
		p = &atomicPin{id: id, original: info, action: action}
		// Keep the old inode alive across recreation, and retain an owner fd
		// to restore permissions even when the test file becomes unreadable.
		if action == "mc_recreate" || action == "mc_revoke" || action == "mc_set_a" || action == "mc_set_b" {
			f, e := r.root.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
			if e != nil {
				return fmt.Errorf("pin %s: %v", path, e)
			}
			now, e := f.Stat()
			if e != nil || !os.SameFile(info, now) {
				f.Close()
				return fmt.Errorf("race fixture replaced")
			}
			p.held = f
		}
		if r.atomicPins == nil {
			r.atomicPins = make(map[string]*atomicPin)
		}
		r.atomicPins[path] = p
		return nil
	}
	if p == nil || p.id != id || p.action != action || p.original.Sys().(*syscall.Stat_t).Ino != ino {
		return fmt.Errorf("race fixture not prepared")
	}
	if op == "mc_restore" && action == "mc_revoke" && p.done && p.held != nil {
		err := p.held.Chmod(p.original.Mode().Perm())
		if err == nil {
			p.action = ""
		}
		return err
	}
	if p.done || action != op || action == "read" {
		return fmt.Errorf("unexpected or repeated race operation")
	}
	p.done = true
	d, err := r.root.Open(".")
	if err != nil {
		return fmt.Errorf("pinned parent: %v", err)
	}
	defer d.Close()
	fd := int(d.Fd())
	dst, alt := "to-"+path[3:], "alt-"+path[3:]
	switch action {
	case "mc_unlink":
		return syscall.Unlinkat(fd, path)
	case "mc_rmdir":
		err = syscall.Rmdir(procFDPath(d, path))
		if owner && (err == nil || errors.Is(err, syscall.ENOENT)) {
			delete(r.ownedDirs, path)
		}
		return err
	case "mc_alternate":
		return renameNoReplace(fd, path, fd, alt)
	case "mc_rename":
		if pair[1] == "mc_create" {
			// Plain rename may legally replace a file just created by the peer.
			err = syscall.Renameat(fd, path, fd, dst)
		} else {
			err = renameNoReplace(fd, path, fd, dst)
		}
		if err == nil {
			r.owned[dst] = p.original
			delete(r.owned, path)
		} else if pair[1] == "mc_alternate" && errors.Is(err, syscall.ENOENT) {
			// Cleanup will still require the original inode at the winning name.
			r.owned[alt] = p.original
			delete(r.owned, path)
		}
		return err
	case "mc_link":
		err = os.Link(procFDPath(d, path), procFDPath(d, dst))
		if err == nil {
			r.owned[dst] = p.original
		}
		return err
	case "mc_recreate", "mc_create":
		name := path
		if action == "mc_create" {
			name = dst
		}
		f, e := r.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, r.fileMode)
		if e != nil {
			return e
		}
		if action == "mc_recreate" {
			info, e := f.Stat()
			if e != nil || os.SameFile(info, p.original) {
				f.Close()
				return fmt.Errorf("invalid recreated inode: %v", e)
			}
			r.owned[path] = info
			data := []byte("new-" + path)
			n, e := f.Write(data)
			if e != nil || n != len(data) {
				f.Close()
				return fmt.Errorf("recreated write %d: %v", n, e)
			}
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("close after create: %v", err)
		}
		return nil
	case "mc_revoke":
		return p.held.Chmod(0)
	case "mc_set_a", "mc_set_b":
		value := bytes.Repeat([]byte(action[len(action)-1:]), 256)
		return syscall.Setxattr(procFDPath(p.held, ""), "user.race", value, 2)
	}
	return fmt.Errorf("unknown race probe")
}
