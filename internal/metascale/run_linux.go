package metascale

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"dingofs-test/internal/drivers/posix"
)

type Options struct {
	Offline, Dedicated bool
	Mounts             []string
	ClientPIDs         []int
	MDSPID             int
	RequestTimeout     time.Duration
	MaxFD, MaxRSSKiB   int64
	Output             string
	Progress           func(Snapshot) error
}
type Report struct {
	ID, Status, Error string
	MDSPID            int
	RequestTimeout    time.Duration
	MaxFD, MaxRSSKiB  int64
	Offline           bool
	Started           time.Time
	Elapsed, Active   time.Duration
	Mounts            []posix.Identity
	Roots             []string
	Entries           []int
	Rounds, Overlaps  int
	CleanupConfirmed  bool
	Baseline, Settled []Sample
}
type job struct {
	ctx context.Context
	Plan
	opts        Options
	report      *Report
	roots       []string
	size, batch int
	stats       metrics
}

func (j *job) wait() error {
	if j.opts.Offline {
		return j.ctx.Err()
	}
	select {
	case <-j.ctx.Done():
		return j.ctx.Err()
	case <-time.After(10 * time.Second):
		return nil
	}
}

// ValidateMounts checks the complete selection before the first suite member
// can write, including mounts used only by a later case.
func ValidateMounts(ids []posix.Identity) error {
	devices := map[string]bool{}
	for _, id := range ids {
		if id.FSType != "fuse.dingofs" || id.Source != ids[0].Source || id.Root != ids[0].Root || id.Device == "" || devices[id.Device] {
			return fmt.Errorf("expected independent fuse.dingofs mounts of one volume and root")
		}
		devices[id.Device] = true
	}
	return nil
}

func (j *job) probe() error {
	if j.opts.Offline {
		return nil
	}
	var ids []posix.Identity
	for _, m := range j.opts.Mounts {
		id, err := posix.Probe(m, j.opts.Output)
		if err != nil {
			return err
		}
		if j.report.Mounts != nil && id != j.report.Mounts[len(ids)] {
			return fmt.Errorf("mount changed: %s", m)
		}
		ids = append(ids, id)
	}
	if err := ValidateMounts(ids); err != nil {
		return err
	}
	if j.report.Mounts == nil {
		j.report.Mounts = ids
	}
	return nil
}

func Run(ctx context.Context, id string, o Options) (r Report, err error) {
	r = Report{ID: id, MDSPID: o.MDSPID, RequestTimeout: o.RequestTimeout, MaxFD: o.MaxFD, MaxRSSKiB: o.MaxRSSKiB, Offline: o.Offline, Status: "FAIL", Started: time.Now()}
	defer func() {
		r.Elapsed = time.Since(r.Started)
		if err != nil {
			r.Error = err.Error()
			return
		}
		r.Status = "PASS"
		if o.Offline {
			r.Status = "OFFLINE_OK"
		}
	}()
	p, err := Lookup(id)
	if err != nil {
		return r, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	j := job{ctx: ctx, Plan: p, opts: o, report: &r}
	if err = ctx.Err(); err != nil {
		return r, err
	}
	if o.Offline {
		if o.Dedicated || len(o.Mounts) > 0 || len(o.ClientPIDs) > 0 || o.MDSPID != 0 {
			return r, errors.New("offline rejects mount and PID inputs")
		}
	} else {
		if !o.Dedicated || len(o.Mounts) != p.Clients {
			return r, fmt.Errorf("dedicated volume and %d explicit mounts required", p.Clients)
		}
		if p.Duration != "" && (len(o.ClientPIDs) != p.Clients || o.MaxFD < 0 || o.MaxRSSKiB < 0 || o.Progress == nil || o.RequestTimeout <= 0) {
			return r, errors.New("stability requires distinct client PIDs, FD/RSS budgets, positive request timeout and progress log")
		}
		if err = j.probe(); err != nil {
			return r, err
		}
	}
	pids := append([]int{os.Getpid()}, o.ClientPIDs...)
	if o.MDSPID != 0 {
		pids = append(pids, o.MDSPID)
	}
	if r.Baseline, err = samples(pids, nil); err != nil {
		return r, err
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		e := j.monitor(pids, stop)
		if e != nil {
			cancel()
		}
		done <- e
	}()
	defer func() {
		close(stop)
		err = errors.Join(err, <-done)
		var e error
		r.Settled, e = samples(pids, r.Baseline)
		err = errors.Join(err, e)
		if e == nil && p.Duration != "" && !o.Offline {
			for i := 1; i <= len(o.ClientPIDs); i++ {
				err = errors.Join(err, r.Settled[i].compare(r.Baseline[i], o.MaxFD, o.MaxRSSKiB))
			}
		}
	}()
	for _, n := range p.Counts {
		j.size = n
		j.batch = p.Batch
		if o.Offline && n > 520 {
			j.size = 520
			if j.batch > 16 {
				j.batch = 52
			}
		}
		r.Entries = append(r.Entries, j.size)
		if err = j.instance(); err != nil {
			return r, err
		}
	}
	return r, ctx.Err()
}

func (j *job) instance() (err error) {
	if err = j.ctx.Err(); err != nil {
		return err
	}
	if err = j.probe(); err != nil {
		return err
	}
	parent := "/tmp"
	if !j.opts.Offline {
		parent = j.opts.Mounts[0]
		var st syscall.Statfs_t
		if err = syscall.Statfs(parent, &st); err != nil {
			return err
		}
		need := uint64(j.size + 3*j.batch + 16)
		if st.Ffree < need || st.Bavail < need {
			return fmt.Errorf("need %d spare inodes and blocks", need)
		}
	}
	path, err := os.MkdirTemp(parent, ".dingofs-meta-l6-")
	if err != nil {
		return err
	}
	j.report.Roots = append(j.report.Roots, path)
	j.report.CleanupConfirmed = false
	owner, err := os.Lstat(path)
	if err != nil {
		return err
	}
	paths := []string{path}
	for i := 1; i < j.Clients; i++ {
		other := path
		if !j.opts.Offline {
			other = filepath.Join(j.opts.Mounts[i], filepath.Base(path))
		}
		paths = append(paths, other)
	}

	// Pin the exclusive directory on each mount. All workload paths are relative
	// to these descriptors, even if a mount disappears during a syscall.
	j.roots = nil
	var handles []*os.File
	defer func() {
		for _, f := range handles {
			err = errors.Join(err, f.Close())
		}
	}()
	defer func() { err = errors.Join(err, j.cleanup(paths, owner)) }()
	if err = j.wait(); err != nil {
		return err
	}
	for _, s := range paths {
		f, e := os.Open(s)
		if e != nil {
			return e
		}
		handles = append(handles, f)
		info, e := f.Stat()
		if e != nil {
			return e
		}
		if !info.IsDir() || inode(info) != inode(owner) {
			return fmt.Errorf("different root on %s", s)
		}
		j.roots = append(j.roots, fmt.Sprintf("/proc/self/fd/%d", f.Fd()))
	}
	if err = j.probe(); err != nil {
		return err
	}
	if j.Operation == "page_boundary" || j.Operation == "count_boundary" || j.Operation == "large_directory" && j.Duration == "" {
		start := time.Now()
		if e := j.large(); e != nil {
			return e
		}
		elapsed := time.Since(start)
		j.report.Active += elapsed
		j.stats.add(elapsed, j.size)
		return nil
	}
	return j.exercise()
}

func (j *job) cleanup(paths []string, owner os.FileInfo) error {
	if err := j.probe(); err != nil {
		return fmt.Errorf("cleanup withheld: %w", err)
	}
	info, err := os.Lstat(paths[0])
	if err != nil {
		return err
	}
	if !info.IsDir() || !os.SameFile(info, owner) {
		return fmt.Errorf("cleanup withheld: root replaced %s", paths[0])
	}
	for _, s := range paths[1:] {
		peer, e := os.Lstat(s)
		if e != nil || !peer.IsDir() || inode(peer) != inode(owner) {
			return fmt.Errorf("cleanup withheld: peer root not confirmed %s (%v)", s, e)
		}
	}
	// Traverse only the pinned original, never a replacement at the same name.
	// No handle means setup stopped before creating any children.
	if len(j.roots) > 0 {
		pinned := j.roots[0]
		original, e := os.Stat(pinned)
		if e != nil || !os.SameFile(original, owner) {
			return fmt.Errorf("cleanup withheld: original handle changed (%v)", e)
		}
		children, e := os.ReadDir(pinned)
		if e != nil {
			return e
		}
		for _, child := range children {
			if e = os.RemoveAll(filepath.Join(pinned, child.Name())); e != nil {
				return e
			}
		}
	}
	if err = j.probe(); err != nil {
		return err
	}
	info, err = os.Lstat(paths[0])
	if err != nil || !os.SameFile(info, owner) {
		return fmt.Errorf("cleanup withheld: root changed %s (%v)", paths[0], err)
	}
	if err = syscall.Rmdir(paths[0]); err != nil {
		return err
	}
	if !j.opts.Offline {
		time.Sleep(10 * time.Second)
	}
	if err = j.probe(); err != nil {
		return err
	}
	for _, s := range paths {
		if err = absent(s); err != nil {
			return err
		}
	}
	j.report.CleanupConfirmed = true
	return nil
}
