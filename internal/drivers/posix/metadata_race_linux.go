package posix

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Pin an empty, identified directory before racing openat(O_EXCL) against
// rmdir. A failed parent lookup must never count as the expected ENOENT.
type childProbe struct {
	dir       *os.File
	ino       uint64
	created   os.FileInfo
	attempted bool
}

func (r *Root) probeChild(op, path, target string, ino uint64) error {
	if r.ownInstance || !r.readOnly || len(path) != 5 || path[:4] != "dir-" || path[4] < '0' || path[4] > '7' || target != "item" {
		return fmt.Errorf("invalid child probe")
	}
	p := r.childProbes[path]
	if op == "pin_child" {
		if p != nil {
			return fmt.Errorf("directory already pinned")
		}
		d, err := r.root.OpenFile(path, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
		if err != nil {
			return fmt.Errorf("pin directory: %v", err)
		}
		info, err := d.Stat()
		if err != nil || info.Sys().(*syscall.Stat_t).Ino != ino {
			d.Close()
			return fmt.Errorf("pin identity mismatch: %v", err)
		}
		if r.childProbes == nil {
			r.childProbes = make(map[string]*childProbe)
		}
		r.childProbes[path] = &childProbe{dir: d, ino: ino}
		return nil
	}
	if p == nil || p.ino != ino || p.attempted {
		return fmt.Errorf("invalid or repeated child creation")
	}
	p.attempted = true
	fd, err := syscall.Openat(int(p.dir.Fd()), "item", syscall.O_CREAT|syscall.O_EXCL|syscall.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, uint32(r.fileMode))
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), "item")
	p.created, err = f.Stat()
	if err == nil && p.created.Mode().Perm() != r.fileMode {
		err = f.Chmod(r.fileMode)
	}
	if err == nil {
		_, err = f.WriteString(path)
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("create succeeded but writing child failed: %v", err)
	}
	return nil
}

func (p *childProbe) close(clean bool) error {
	var err error
	if clean && p.created != nil {
		now, e := os.Lstat(procFDPath(p.dir, "item"))
		if e != nil || !os.SameFile(p.created, now) || !now.Mode().IsRegular() {
			err = fmt.Errorf("refuse to remove changed child: %v", e)
		} else {
			err = syscall.Unlinkat(int(p.dir.Fd()), "item")
		}
	}
	return errors.Join(err, p.dir.Close())
}

// Only test the two fixed link failures inside the owner's private instance.
// Link's normal guards would reject them before the filesystem sees a call.
func (r *Root) probeFailedLink(op, path, target string, ino uint64) error {
	if !r.ownInstance || r.readOnly || path != "source" || target != "" {
		return fmt.Errorf("invalid link probe")
	}
	for _, name := range []string{"source", "target"} {
		old := r.owned[name]
		now, e := r.root.Lstat(name)
		if e != nil || old == nil || !os.SameFile(old, now) || !now.Mode().IsRegular() || now.Sys().(*syscall.Stat_t).Nlink != 1 {
			return fmt.Errorf("link probe: invalid fixture %s", name)
		}
	}
	if r.owned["source"].Sys().(*syscall.Stat_t).Ino != ino || os.SameFile(r.owned["source"], r.owned["target"]) {
		return fmt.Errorf("invalid source identity")
	}
	src, dst := "source", "target"
	if op == "link_missing" {
		src, dst = "missing", "new"
		for _, name := range []string{src, dst} {
			if _, e := r.root.Lstat(name); !os.IsNotExist(e) {
				return fmt.Errorf("unexpected link probe name %s", name)
			}
		}
	}
	d, e := r.root.Open(".")
	if e != nil {
		return fmt.Errorf("link directory: %v", e)
	}
	defer d.Close()
	e = os.Link(procFDPath(d, src), procFDPath(d, dst))
	if e == nil {
		r.unsafeMutation = true
	}
	return e
}
