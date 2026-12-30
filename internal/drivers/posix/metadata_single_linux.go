package posix

import (
	"fmt"
	"os"
	"syscall"
)

// Only the leaf syscall may expose an errno to the negative-test oracle.
// All names are constants inside the helper's private instance.
func (r *Root) singleProbe(op, name, target string, ino uint64) error {
	if !r.ownInstance || r.readOnly || target != "" || r.unsafeMutation || ino == 0 {
		return fmt.Errorf("invalid single-mount probe")
	}
	if op == "md_move_link" {
		if name != "ref" {
			return fmt.Errorf("unexpected link")
		}
		return r.moveRelativeLink(ino)
	}
	want := "file"
	if op == "md_truncate_dir" {
		want = "dir"
	}
	if name != want {
		return fmt.Errorf("unexpected fixture %q", name)
	}
	old := r.owned[name]
	if name == "dir" {
		old = r.ownedDirs[name]
	}
	f, err := r.root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open fixture: %v", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || old == nil || !os.SameFile(old, info) || info.Sys().(*syscall.Stat_t).Ino != ino ||
		(name == "file" && (!info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1)) ||
		(name == "dir" && !info.IsDir()) {
		return fmt.Errorf("fixture identity changed")
	}
	switch op {
	case "md_stat_child":
		// Stat a child directly. Walking the path with openat would test openat instead.
		_, err = os.Stat(procFDPath(f, "child"))
		return err
	case "md_truncate_negative":
		return syscall.Truncate(procFDPath(f, ""), -1)
	case "md_truncate_dir":
		return syscall.Truncate(procFDPath(f, ""), 0)
	case "md_unlink_missing", "md_unlink_repeat":
		leaf := "absent"
		if op == "md_unlink_repeat" {
			leaf = "removed"
		}
		if _, e := r.root.Lstat(leaf); !os.IsNotExist(e) || r.owned[leaf] != nil {
			return fmt.Errorf("unexpected unlink target %q", leaf)
		}
		d, e := r.root.Open(".")
		if e != nil {
			return fmt.Errorf("open unlink parent: %v", e)
		}
		defer d.Close()
		return syscall.Unlinkat(int(d.Fd()), leaf)
	case "md_times":
		return verifyExplicitTimes(f)
	}
	return fmt.Errorf("unsupported metadata probe")
}

// Both targets are named item. Moving only the link changes its resolution.
func (r *Root) moveRelativeLink(ino uint64) error {
	a, src, err := r.openParent("left/ref", true)
	if err != nil {
		return fmt.Errorf("source parent: %v", err)
	}
	defer a.Close()
	b, dst, err := r.openParent("right/ref", true)
	if err != nil {
		return fmt.Errorf("target parent: %v", err)
	}
	defer b.Close()
	old := r.ownedLinks["left/ref"]
	info, err := os.Lstat(procFDPath(a, src))
	if err != nil || old == nil || !os.SameFile(old, info) || info.Mode()&os.ModeSymlink == 0 || info.Sys().(*syscall.Stat_t).Ino != ino {
		return fmt.Errorf("wrong link identity")
	}
	if err = renameNoReplace(int(a.Fd()), src, int(b.Fd()), dst); err != nil {
		return err
	}
	now, err := os.Lstat(procFDPath(b, dst))
	if err != nil || !os.SameFile(old, now) {
		r.unsafeMutation = true
		return fmt.Errorf("link identity changed after rename")
	}
	delete(r.ownedLinks, "left/ref")
	r.ownedLinks["right/ref"] = old
	return nil
}

// This profile checks explicit timestamps at nanosecond precision. No file
// reads occur between updates, so relatime/noatime cannot change the oracle.
func verifyExplicitTimes(f *os.File) error {
	const omit = (1 << 30) - 2 // Linux UTIME_OMIT
	a := syscall.Timespec{Sec: 1700000000, Nsec: 123456789}
	m := syscall.Timespec{Sec: 1700000001, Nsec: 987654321}
	for i := 0; i < 3; i++ {
		pair := []syscall.Timespec{a, m}
		if i == 1 {
			pair[0].Nsec = omit
			m.Nsec = 111222333
			pair[1] = m
		}
		if i == 2 {
			pair[1].Nsec = omit
			a.Nsec = 999888777
			pair[0] = a
		}
		if err := syscall.UtimesNano(procFDPath(f, ""), pair); err != nil {
			return err
		}
		var st syscall.Stat_t
		if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
			return err
		}
		if st.Atim != a || st.Mtim != m {
			return fmt.Errorf("utimensat step %d: atime=%v mtime=%v, want %v %v", i, st.Atim, st.Mtim, a, m)
		}
	}
	return nil
}
