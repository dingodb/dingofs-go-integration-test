package metascale

import (
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"syscall"
	"time"
)

func (j *job) recreate(p manifest, base, count int) (err error) {
	var held []*os.File
	defer func() {
		for _, f := range held {
			err = errors.Join(err, f.Close())
		}
	}()
	for i := 0; i < count; i++ {
		f, e := os.Open(j.roots[1] + "/wide/" + l6Name("f", base+i))
		if e != nil {
			return e
		}
		held = append(held, f)
	}
	writer := j.roots[0] + "/wide"
	old := make([]entry, count)
	for i := range held {
		f := l6Name("f", base+i)
		old[i] = p[f]
		if err = j.timed("unlink", func() error { return syscall.Unlink(writer + "/" + f) }); err != nil {
			return err
		}
		if err = j.timed("create", func() error { return p.add(writer, f, fmt.Sprintf("%s-%d", f, j.report.Rounds+1)) }); err != nil {
			return err
		}
	}
	if err = j.wait(); err != nil {
		return err
	}
	for i, f := range held {
		name := l6Name("f", base+i)
		if err = p[name].check(j.roots[1] + "/wide/" + name); err != nil {
			return err
		}
		b, e := io.ReadAll(f)
		if e != nil {
			return e
		}
		info, e := f.Stat()
		if e != nil {
			return e
		}
		if string(b) != old[i].value || inode(info) != old[i].ino || inode(info) == p[name].ino {
			return fmt.Errorf("generation mismatch %s", name)
		}
	}
	return nil
}

func (job *job) mutate(p manifest, round int) (result error) {
	dir := job.roots[0] + "/wide"
	k, op := job.batch, job.Operation
	// Signal after the first page. Keep reopening until the writer stops.
	first := make(chan struct{})
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		signal := func() { close(first) }
		for {
			if err := job.timed("readdir", func() error { return l6Scan(job.roots[1]+"/wide", signal, nil) }); err != nil {
				done <- err
				return
			}
			signal = nil
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
		}
	}()
	select {
	case err := <-done:
		return err
	case <-first:
	}
	defer func() {
		close(stop)
		if err := <-done; err != nil {
			result = errors.Join(result, err)
		}
	}()
	for j := 0; j < k; j++ {
		if err := job.ctx.Err(); err != nil {
			return err
		}
		slot := (round*k + j) % job.size
		if op == "readdir_mutation" {
			slot = 2 * j
			f, r := l6Name("f", slot), l6Name("r", slot)
			if e := os.Rename(dir+"/"+f, dir+"/"+r); e != nil {
				return e
			}
			p[r] = p[f]
			delete(p, f)
			slot++
		}
		f, c := l6Name("f", slot), l6Name("c", slot)
		if op == "large_directory" {
			gen := round * k / job.size
			if gen > 0 {
				f = l6Name(fmt.Sprintf("g%d-", gen), slot)
			}
			c = l6Name(fmt.Sprintf("g%d-", gen+1), slot)
		}
		if err := job.timed("unlink", func() error { return syscall.Unlink(dir + "/" + f) }); err != nil {
			return err
		}
		delete(p, f)
		if e := job.timed("create", func() error { return p.add(dir, c, "new-"+c) }); e != nil {
			return e
		}
	}
	return nil
}

type l6Result struct {
	start, end time.Time
	err        error
}

func l6Winner(a, b l6Result, loser syscall.Errno) (int, error) {
	if a.err == nil && errors.Is(b.err, loser) {
		return 0, nil
	}
	if b.err == nil && errors.Is(a.err, loser) {
		return 1, nil
	}
	return -1, fmt.Errorf("want one success and %s, got A=%v B=%v", loser, a.err, b.err)
}
func (job *job) hot(p manifest, round int) error {
	op, k, workers := job.Operation, job.batch, job.Workers
	dir := job.roots[0] + "/wide"
	path := func(side int, prefix string, i int) string { return job.roots[side] + "/wide/" + l6Name(prefix, i) }
	base := 2 * k
	if op == "hotspot" {
		base = round * k % job.size
	}
	target := func(side, i int) string {
		if op == "hot_rename" {
			return l6Name([]string{"a", "b"}[side], i)
		}
		if op == "hot_mixed" {
			return l6Name("r", i)
		}
		return l6Name(fmt.Sprintf("r%d-", round), i)
	}
	private := func(side, j int) error {
		i := side*k + j
		prefix := []string{"a", "b"}[side]
		switch op {
		case "hot_create":
			return l6Create(path(side, prefix, j), l6Name(prefix, j))
		case "hot_unlink":
			return syscall.Unlink(path(side, "f", i))
		case "hot_rename":
			return os.Rename(path(side, "f", i), path(side, prefix, i))
		case "hot_mixed":
			if side == 0 {
				if err := l6Create(path(side, "a", j), l6Name("a", j)); err != nil {
					return err
				}
				return syscall.Unlink(path(side, "f", j))
			}
			if err := os.Rename(path(side, "f", i), path(side, "b", j)); err != nil {
				return err
			}
			return l6Create(path(side, "c", j), l6Name("c", j))
		}
		return nil
	}
	results := make([][2]l6Result, k)
	ready := make([]sync.WaitGroup, k)
	for j := range ready {
		ready[j].Add(2)
	}
	var wg sync.WaitGroup
	for side := range 2 {
		for worker := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := worker; j < k; j += workers {
					err := job.ctx.Err()
					if err == nil {
						err = private(side, j)
					}
					src, dst := path(side, "f", base+j), job.roots[side]+"/wide/"+target(side, base+j)
					common := path(side, "c", j)
					ready[j].Done()
					ready[j].Wait()
					r := &results[j][side]
					if err != nil {
						r.err = fmt.Errorf("private operation: %v", err)
						continue
					}
					r.start = time.Now()
					switch {
					case op == "hot_create":
						f, e := os.OpenFile(common, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
						r.end = time.Now()
						r.err = e
						if e == nil {
							_, e = f.WriteString(l6Name(strconv.Itoa(side)+"-", j))
							if e = errors.Join(e, f.Close()); e != nil {
								r.err = fmt.Errorf("publish: %v", e)
							}
						}
					case op == "hot_unlink" || (side == 1 && op != "hot_rename"):
						r.err = syscall.Unlink(src)
						r.end = time.Now()
					default:
						r.err = os.Rename(src, dst)
						r.end = time.Now()
					}
				}
			}()
		}
	}
	wg.Wait()
	loser := syscall.ENOENT
	if op == "hot_create" {
		loser = syscall.EEXIST
	}
	if e := job.wait(); e != nil {
		return e
	}
	overlaps := 0
	for j, pair := range results {
		a, b := pair[0], pair[1]
		if op == "hotspot" {
			for side, r := range pair {
				elapsed := r.end.Sub(r.start)
				name := []string{"rename", "unlink"}[side]
				job.stats.record(name, elapsed)
				if job.opts.RequestTimeout > 0 && elapsed > job.opts.RequestTimeout {
					return fmt.Errorf("%s slot %d exceeded timeout in %s", name, j, elapsed)
				}
			}
		}
		winner, err := l6Winner(a, b, loser)
		if err != nil {
			return fmt.Errorf("pair %d: %w", j, err)
		}
		if a.start.Before(b.end) && b.start.Before(a.end) {
			overlaps++
		}
		f, g, h := l6Name("f", j), l6Name("f", k+j), l6Name("f", base+j)
		switch op {
		case "hot_create":
			for _, prefix := range []string{"a", "b"} {
				name := l6Name(prefix, j)
				if e := p.record(dir, name, name); e != nil {
					return e
				}
			}
			if e := p.record(dir, l6Name("c", j), l6Name(strconv.Itoa(winner)+"-", j)); e != nil {
				return e
			}
			continue
		case "hot_rename":
			p[l6Name("a", j)] = p[f]
			p[l6Name("b", k+j)] = p[g]
		case "hot_mixed":
			p[l6Name("b", j)] = p[g]
			for _, prefix := range []string{"a", "c"} {
				name := l6Name(prefix, j)
				if e := p.record(dir, name, name); e != nil {
					return e
				}
			}
		}
		if op != "hotspot" {
			delete(p, f)
			delete(p, g)
		}
		if op == "hot_rename" || (op != "hot_unlink" && winner == 0) {
			p[target(winner, base+j)] = p[h]
		}
		delete(p, h)
	}
	job.report.Overlaps += overlaps
	if overlaps == 0 && !job.opts.Offline {
		return errors.New("no overlapping calls, concurrency unconfirmed")
	}
	if op == "hotspot" {
		if e := job.verify(p, "wide"); e != nil {
			return e
		}
		for i := base; i < base+k; i++ {
			f, r := l6Name("f", i), target(0, i)
			if e, ok := p[r]; ok {
				if e := job.timed("rename", func() error { return os.Rename(dir+"/"+r, dir+"/"+f) }); e != nil {
					return e
				}
				p[f] = e
				delete(p, r)
			} else {
				if e := job.timed("create", func() error { return p.add(dir, f, fmt.Sprintf("%s-%d", f, round)) }); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

// Use disjoint fixed slots for each writer. Apply expected changes to the
// shared plan only after both writers finish.
func (j *job) mixed(p manifest, round int) error {
	var intervals [2]l6Result
	var local [2]manifest
	var errs [2]error
	var wg sync.WaitGroup
	start := make(chan struct{})
	for side := range 2 {
		local[side] = manifest{}
		for i := 0; i < 45; i++ {
			prefix := "f"
			if round%2 == 1 && i < 10 {
				prefix = "r"
			}
			name := l6Name(prefix, side*j.size/2+i)
			local[side][name] = p[name]
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			intervals[side].start = time.Now()
			errs[side] = local[side].mixedRound(j, j.roots[side]+"/wide", side, round, j.size)
			intervals[side].end = time.Now()
		}()
	}
	close(start)
	wg.Wait()
	for side := range 2 {
		if errs[side] != nil {
			return errs[side]
		}
		for i := 0; i < 10; i++ {
			for _, prefix := range []string{"f", "r"} {
				delete(p, l6Name(prefix, side*j.size/2+i))
			}
		}
		for name, e := range local[side] {
			p[name] = e
		}
	}
	if !j.opts.Offline && (!intervals[0].start.Before(intervals[1].end) || !intervals[1].start.Before(intervals[0].end)) {
		return errors.New("writers did not overlap")
	}
	return nil
}

func (p manifest) mixedRound(j *job, dir string, side, round, l6Size int) error {
	base := side * l6Size / 2
	value := strconv.Itoa(round + 1)
	// Each create/delete pair stays ordered even after shuffling.
	type action func() error
	timed := func(name string, fn action) action { return func() error { return j.timed(name, fn) } }
	var ops []action
	for i := 0; i < 30; i++ {
		name := l6Name("f", base+10+i)
		ops = append(ops, timed("lookup", func() error {
			b, err := os.ReadFile(dir + "/" + name)
			if err != nil {
				return err
			}
			if string(b) != p[name].value {
				return fmt.Errorf("lookup %s", name)
			}
			return nil
		}))
	}
	for i := 0; i < 10; i++ {
		f, r := l6Name("f", base+i), l6Name("r", base+i)
		if round%2 == 1 {
			f, r = r, f
		}
		ops = append(ops, timed("rename", func() error {
			if err := os.Rename(dir+"/"+f, dir+"/"+r); err != nil {
				return err
			}
			p[r] = p[f]
			delete(p, f)
			return nil
		}), timed("readdir", func() error { return l6Scan(dir, nil, nil) }))
	}
	for i := 0; i < 22; i++ {
		path := dir + "/" + l6Name("temp", base+i)
		if i < 20 {
			ops = append(ops, func() error {
				if err := j.timed("create", func() error { return l6Create(path, value) }); err != nil {
					return err
				}
				return j.timed("unlink", func() error { return syscall.Unlink(path) })
			})
		} else {
			ops = append(ops, func() error {
				if err := j.timed("mkdir", func() error { return os.Mkdir(path, 0700) }); err != nil {
					return err
				}
				return j.timed("rmdir", func() error { return syscall.Rmdir(path) })
			})
		}
	}
	for i := 40; i < 45; i++ {
		name := l6Name("f", base+i)
		ops = append(ops, func() error {
			e := p[name]
			if i < 43 {
				e.mode ^= 0040
				p[name] = e
				return j.timed("chmod", func() error { return os.Chmod(dir+"/"+name, e.mode) })
			}
			e.attr = value
			p[name] = e
			return j.timed("setxattr", func() error { return syscall.Setxattr(dir+"/"+name, "user.round", []byte(value), 0) })
		})
	}
	rng := rand.New(rand.NewSource(int64(20261230 + round*2 + side)))
	for _, idx := range rng.Perm(len(ops)) {
		if err := ops[idx](); err != nil {
			return fmt.Errorf("writer %d round %d action %d: %w", side, round, idx, err)
		}
	}
	return nil
}
