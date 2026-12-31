package metascale

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"syscall"
	"time"
)

func (j *job) exercise() error {
	sub := j.Parameters["directory"]
	dir := j.roots[0] + "/" + sub
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	p := make(manifest, j.size)
	for i := 0; i < j.size; i++ {
		if e := j.ctx.Err(); e != nil {
			return e
		}
		f := l6Name("f", i)
		if e := p.add(dir, f, f); e != nil {
			return e
		}
	}
	// A third observer stays cold until the final check.
	if e := j.verifyRoots(p, sub, j.roots[:2], false); e != nil {
		return e
	}
	checkpoint := time.Hour
	for round := 0; ; round++ {
		if e := j.ctx.Err(); e != nil {
			return e
		}
		if e := j.probe(); e != nil {
			return e
		}
		start := time.Now()
		count, err := j.round(p, round)
		if err != nil {
			return fmt.Errorf("round %d: %w", round+1, err)
		}
		elapsed := time.Since(start)
		j.report.Active += elapsed
		j.report.Rounds++
		j.stats.add(elapsed, count)
		if j.Duration == "" {
			return nil
		}
		if len(p) != j.size {
			return fmt.Errorf("unexpected stable size %d", len(p))
		}
		final := j.report.Active >= 24*time.Hour || j.opts.Offline && round >= 1
		if final || j.opts.Offline || j.report.Active >= checkpoint {
			if e := j.verify(p, "wide"); e != nil {
				return e
			}
			checkpoint = (j.report.Active/time.Hour + 1) * time.Hour
		}
		if final {
			return nil
		}
	}
}

func (j *job) round(p manifest, round int) (int, error) {
	root := j.roots[0]
	sub := j.Parameters["directory"]
	dir := root + "/" + sub
	reader := j.roots[1] + "/" + sub
	k, n := j.batch, j.size
	count := k
	switch j.Operation {
	case "random_lookup":
		ids := rand.New(rand.NewSource(20261230)).Perm(n)[:k]
		for pass, d := range []string{reader, dir} {
			for i := range ids {
				if err := j.ctx.Err(); err != nil {
					return 0, err
				}
				if pass == 1 {
					i = k - 1 - i
				}
				f := l6Name("f", ids[i])
				if err := p[f].check(d + "/" + f); err != nil {
					return 0, err
				}
				if err := absent(d + "/" + l6Name("z", ids[i])); err != nil {
					return 0, err
				}
			}
		}
		count = 4 * k
	case "rename", "cross_parent_rename":
		dst, other, prefix := sub, p, "r"
		if j.Operation == "cross_parent_rename" {
			dst = "peer"
			other = manifest{}
			prefix = "f"
			if err := os.Mkdir(root+"/peer", 0700); err != nil {
				return 0, err
			}
			if err := j.wait(); err != nil {
				return 0, err
			}
		}
		for i := 0; i < k; i++ {
			if err := j.ctx.Err(); err != nil {
				return 0, err
			}
			f := l6Name("f", i)
			if err := p[f].check(reader + "/" + f); err != nil {
				return 0, err
			}
			if err := absent(j.roots[1] + "/" + dst + "/" + l6Name(prefix, i)); err != nil {
				return 0, err
			}
		}
		for i := 0; i < k; i++ {
			if err := j.ctx.Err(); err != nil {
				return 0, err
			}
			f, r := l6Name("f", i), l6Name(prefix, i)
			if err := os.Rename(dir+"/"+f, root+"/"+dst+"/"+r); err != nil {
				return 0, err
			}
			if err := absent(dir + "/" + f); err != nil {
				return 0, err
			}
			if err := p[f].check(root + "/" + dst + "/" + r); err != nil {
				return 0, err
			}
			other[r] = p[f]
			delete(p, f)
		}
		if dst != sub {
			if err := j.verify(other, dst); err != nil {
				return 0, err
			}
		}
	case "bulk_unlink":
		count = n
		for i := 0; i < n; i++ {
			if err := j.ctx.Err(); err != nil {
				return 0, err
			}
			f := l6Name("f", i)
			if err := syscall.Unlink(dir + "/" + f); err != nil {
				return 0, err
			}
			delete(p, f)
		}
		for i := 0; i <= 32; i++ {
			if err := syscall.Unlink(dir + "/" + l6Name("f", i*(n-1)/32)); !errors.Is(err, syscall.ENOENT) {
				return 0, fmt.Errorf("repeat unlink: %v", err)
			}
		}
	case "move_tree":
		info, e := os.Stat(dir)
		if e != nil {
			return 0, e
		}
		if e = os.Mkdir(root+"/right", 0700); e != nil {
			return 0, e
		}
		if e = j.wait(); e != nil {
			return 0, e
		}
		warm, e := os.Stat(reader)
		if e != nil {
			return 0, e
		}
		if inode(warm) != inode(info) {
			return 0, errors.New("old directory identity mismatch")
		}
		for i := 0; i <= 32; i++ {
			f := l6Name("f", i*(n-1)/32)
			if e = p[f].check(reader + "/" + f); e != nil {
				return 0, e
			}
		}
		sub = "right/wide"
		if e = os.Rename(dir, root+"/"+sub); e != nil {
			return 0, e
		}
		if e = absent(dir); e != nil {
			return 0, e
		}
		if e = j.verify(p, sub); e != nil {
			return 0, e
		}
		for _, r := range j.roots {
			if e = j.checkOldTree(r); e != nil {
				return 0, e
			}
			after, e := os.Stat(r + "/" + sub)
			if e != nil {
				return 0, e
			}
			if inode(info) != inode(after) {
				return 0, errors.New("directory identity changed")
			}
		}
		return 1, nil
	case "recursive_delete":
		if e := os.Mkdir(root+"/tree/sub", 0700); e != nil {
			return 0, e
		}
		if e := l6Create(root+"/tree/sub/leaf", "leaf"); e != nil {
			return 0, e
		}
		guard := manifest{}
		if e := guard.add(root, "guard", "guard"); e != nil {
			return 0, e
		}
		if e := j.wait(); e != nil {
			return 0, e
		}
		if data, e := os.ReadFile(j.roots[1] + "/tree/sub/leaf"); e != nil || string(data) != "leaf" {
			return 0, fmt.Errorf("warm tree/sub/leaf: %q %v", data, e)
		}
		if e := j.probe(); e != nil {
			return 0, e
		}
		if e := os.RemoveAll(root + "/tree"); e != nil {
			return 0, e
		}
		if e := j.verify(guard, "."); e != nil {
			return 0, e
		}
		for _, r := range j.roots {
			for _, path := range []string{"tree", "tree/sub/leaf", "tree/wide", "tree/wide/f000000", "tree/wide/" + l6Name("f", n-1)} {
				if e := absent(r + "/" + path); e != nil {
					return 0, e
				}
			}
		}
		return n, nil
	case "recreate":
		base := 0
		if j.Duration != "" {
			base = round * k % n
			k = min(k, n-base)
		}
		for i := 0; i < k; i += 16 {
			if e := j.recreate(p, base+i, min(16, k-i)); e != nil {
				return 0, e
			}
		}
		count = 2 * k
		if j.Duration != "" {
			return count, nil
		}
	case "readdir_mutation", "large_directory":
		if e := j.mutate(p, round); e != nil {
			return 0, e
		}
		count = 2 * k
		if j.Operation == "readdir_mutation" {
			count += k
		}
	case "hot_create", "hot_rename", "hot_unlink", "hot_mixed", "hotspot":
		if e := j.hot(p, round); e != nil {
			return 0, e
		}
		count = 4 * k
		if j.Operation == "hot_mixed" {
			count = 6 * k
		}
		if j.Operation == "hotspot" {
			count = 3 * k
		}
	case "mixed":
		return 200, j.mixed(p, round)
	default:
		return 0, fmt.Errorf("unknown operation %q", j.Operation)
	}
	return count, j.verify(p, sub)
}
