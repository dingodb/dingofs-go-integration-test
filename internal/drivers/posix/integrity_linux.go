package posix

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// IntegrityMutation only operates on fixed names with an extra retained link
// per inode. The owner reconciles its cleanup ledger after both actors finish.
func (r *Root) IntegrityMutation(action string, x, y, t uint64) error {
	if r.unsafeMutation || r.readOnly == r.ownInstance || x == 0 || y == 0 || t == 0 || x == y || x == t || y == t {
		return fmt.Errorf("invalid integrity race")
	}
	match := func(name string, ino uint64) bool {
		st, e := r.root.Lstat(name)
		return e == nil && st.Mode().IsRegular() && st.Sys().(*syscall.Stat_t).Ino == ino
	}
	for name, ino := range map[string]uint64{"x": x, "y": y, "t": t} {
		if !match(name+"0", ino) {
			return fmt.Errorf("retained link changed: %s", name)
		}
		if r.ownInstance {
			old := r.owned[name+"0"]
			if old == nil || old.Sys().(*syscall.Stat_t).Ino != ino {
				return fmt.Errorf("foreign race inode")
			}
		}
	}
	if action == "settle" && r.ownInstance {
		for _, name := range []string{"x", "y", "t"} {
			st, err := r.root.Lstat(name)
			if errors.Is(err, os.ErrNotExist) && name != "t" {
				delete(r.owned, name)
				continue
			}
			if err != nil {
				return err
			}
			if !os.SameFile(st, r.owned["x0"]) && !os.SameFile(st, r.owned["y0"]) && !os.SameFile(st, r.owned["t0"]) {
				return fmt.Errorf("unexpected race winner")
			}
			r.owned[name] = st
		}
		return nil
	}
	if !match("t", t) && !match("t", x) && !match("t", y) {
		return fmt.Errorf("foreign race target")
	}
	if action == "truncate" && !r.ownInstance {
		f, err := r.root.OpenFile("t", os.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return err
		}
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() || (st.Sys().(*syscall.Stat_t).Ino != t && st.Sys().(*syscall.Stat_t).Ino != x) {
			f.Close()
			return fmt.Errorf("unexpected truncate inode")
		}
		return errors.Join(f.Truncate(123), f.Close())
	}
	if !(action == "x" && r.ownInstance && match("x", x) || action == "y" && !r.ownInstance && match("y", y)) {
		return fmt.Errorf("invalid race source")
	}
	dir, err := r.root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	return syscall.Renameat(int(dir.Fd()), action, int(dir.Fd()), "t")
}
