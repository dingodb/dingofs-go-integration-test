package metascale

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"syscall"
)

func inode(i os.FileInfo) uint64         { return i.Sys().(*syscall.Stat_t).Ino }
func l6Name(prefix string, i int) string { return fmt.Sprintf("%s%06d", prefix, i) }
func absent(path string) error {
	if _, e := os.Lstat(path); !errors.Is(e, syscall.ENOENT) {
		return fmt.Errorf("%s expected ENOENT, got %v", path, e)
	}
	return nil
}

type entry struct {
	ino         uint64
	value, attr string
	mode        os.FileMode
}
type manifest map[string]entry

func (p manifest) record(dir, name, value string) error {
	info, e := os.Lstat(dir + "/" + name)
	if e != nil {
		return e
	}
	p[name] = entry{inode(info), value, "", 0600}
	return nil
}
func (p manifest) add(dir, name, value string) error {
	if e := l6Create(dir+"/"+name, value); e != nil {
		return e
	}
	return p.record(dir, name, value)
}
func (x entry) check(path string) error {
	info, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() || inode(info) != x.ino || info.Mode().Perm() != x.mode {
		return fmt.Errorf("unexpected inode or mode %s", path)
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	if string(b) != x.value {
		return fmt.Errorf("wrong contents %s", path)
	}
	if x.attr != "" {
		var buf [64]byte
		n, e := syscall.Getxattr(path, "user.round", buf[:])
		if e != nil {
			return e
		}
		if string(buf[:n]) != x.attr {
			return fmt.Errorf("wrong user.round %s", path)
		}
	}
	return nil
}
func (j *job) verify(p manifest, sub string) error {
	return j.verifyRoots(p, sub, j.roots, true)
}
func (j *job) verifyRoots(p manifest, sub string, roots []string, final bool) error {
	if e := j.wait(); e != nil {
		return e
	}
	for _, root := range roots {
		dir := root + "/" + sub
		if final && sub == "wide" {
			if e := j.checkRemoved(dir, p); e != nil {
				return e
			}
		}
		if final && j.Operation == "move_tree" {
			if e := j.checkOldTree(root); e != nil {
				return e
			}
			names, e := os.ReadDir(root + "/right")
			if e != nil {
				return e
			}
			if len(names) != 1 || names[0].Name() != "wide" || !names[0].IsDir() {
				return fmt.Errorf("unexpected new parent contents on %s", root)
			}
		}
		seen := make(map[string]bool, len(p))
		err := l6Scan(dir, nil, func(name string) error {
			if err := j.ctx.Err(); err != nil {
				return err
			}
			x, ok := p[name]
			if !ok || seen[name] {
				return fmt.Errorf("unexpected or duplicate %s/%s", dir, name)
			}
			seen[name] = true
			return x.check(dir + "/" + name)
		})
		if err != nil {
			return err
		}
		if len(seen) != len(p) {
			for name := range p {
				if !seen[name] {
					return fmt.Errorf("missing %s/%s", dir, name)
				}
			}
		}
	}
	return nil
}
func (j *job) large() error {
	dir := j.roots[0] + "/wide"
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	for i := 0; i < j.size; i++ {
		if err := j.ctx.Err(); err != nil {
			return err
		}
		if err := l6Create(dir+"/"+l6Name("f", i), ""); err != nil {
			return err
		}
	}
	var inodes [33]uint64
	for role, root := range j.roots {
		if role == 1 {
			if err := j.wait(); err != nil {
				return err
			}
		}
		d := root + "/wide"
		for pass := 0; pass < 2; pass++ {
			seen := make([]bool, j.size)
			total := 0
			err := l6Scan(d, nil, func(name string) error {
				if len(name) != 7 || name[0] != 'f' || name[1] < '0' || name[1] > '9' {
					return fmt.Errorf("unexpected %q", name)
				}
				n, e := strconv.Atoi(name[1:])
				if e != nil || n < 0 || n >= j.size || seen[n] {
					return fmt.Errorf("unexpected or duplicate %q", name)
				}
				seen[n] = true
				total++
				return j.ctx.Err()
			})
			if err != nil {
				return err
			}
			if total != j.size {
				return fmt.Errorf("found %d of %d entries", total, j.size)
			}
		}
		for i := range inodes {
			path := d + "/" + l6Name("f", i*(j.size-1)/32)
			info, e := os.Lstat(path)
			if e != nil {
				return e
			}
			if role == 0 {
				inodes[i] = inode(info)
			}
			if !info.Mode().IsRegular() || info.Size() != 0 || inode(info) != inodes[i] {
				return fmt.Errorf("wrong sample %s", path)
			}
		}
		if err := absent(d + "/" + l6Name("f", j.size)); err != nil {
			return err
		}
	}
	j.report.Rounds++
	return nil
}
func l6Create(path, value string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(value)
	return errors.Join(err, f.Close())
}

// Keep one descriptor until EOF. During mutation only check progress and I/O.
func l6Scan(dir string, first func(), visit func(string) error) (err error) {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	for page := 0; page < 2_000_000; page++ {
		names, err := f.Readdirnames(257)
		if err == io.EOF {
			if first != nil {
				return errors.New("missing first page")
			}
			return nil
		}
		if err != nil {
			return err
		}
		if len(names) == 0 || len(names) > 257 {
			return fmt.Errorf("invalid page length %d", len(names))
		}
		if first != nil {
			first()
			first = nil
		}
		if visit != nil {
			for _, name := range names {
				if err := visit(name); err != nil {
					return err
				}
			}
		}
	}
	return errors.New("directory scan exceeded bound")
}

// A directory listing cannot rule out a stale positive lookup. Probe old
// names before readdir has a chance to refresh the client's dentry cache.
func (j *job) checkRemoved(dir string, p manifest) error {
	check := func(prefix string, i int) error {
		if err := j.ctx.Err(); err != nil {
			return err
		}
		return absent(dir + "/" + l6Name(prefix, i))
	}
	k := j.batch
	var count int
	switch j.Operation {
	case "rename", "cross_parent_rename":
		count = k
	case "readdir_mutation":
		count = 2 * k
	case "hot_unlink", "hot_rename", "hot_mixed":
		count = 3 * k
	case "bulk_unlink":
		for i := 0; i <= 32; i++ {
			if e := check("f", i*(j.size-1)/32); e != nil {
				return e
			}
		}
	}
	for i := 0; i < count; i++ {
		if err := check("f", i); err != nil {
			return err
		}
		if i < 2*k {
			continue
		}
		if j.Operation == "hot_rename" {
			loser := "a"
			if _, won := p[l6Name("a", i)]; won {
				loser = "b"
			}
			if err := check(loser, i); err != nil {
				return err
			}
		}
		if j.Operation == "hot_mixed" {
			if _, won := p[l6Name("r", i)]; !won {
				if err := check("r", i); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (j *job) checkOldTree(root string) error {
	old := root + "/left/wide"
	if err := absent(old); err != nil {
		return err
	}
	for i := 0; i <= 32; i++ {
		if err := absent(old + "/" + l6Name("f", i*(j.size-1)/32)); err != nil {
			return err
		}
	}
	return nil
}
