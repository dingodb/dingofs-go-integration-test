package posixtools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type result struct {
	ArchivedLease              bool `json:"-"`
	StartedAt                  time.Time
	ToolDuration               time.Duration
	Environment, Test, Scratch string
	Round                      int
	roleErrors                 map[string]error
	job
	Status, Detail, Cleanup, Replay, Directory string
	Args                                       []string
	Duration                                   string
	ProcessGroup                               int
	Work                                       string
	Logs                                       []string
}

func (c config) execute(ctx context.Context, jobs []job, run bool, out io.Writer) (outcome error) {
	root := c.Versions.Results
	locked := map[string]bool{}
	for _, j := range jobs {
		if locked[j.Tool] {
			continue
		}
		locked[j.Tool] = true
		key := c.Environment + "-" + j.Tool
		if j.Tool == "xfstests" {
			key = j.Tool
		} // check shares one git tree across environments
		lock, err := os.OpenFile(filepath.Join(root, ".go-posix-"+key+".lock"), os.O_RDWR|os.O_CREATE, 0600)
		if err != nil {
			return err
		}
		defer lock.Close()
		if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			return fmt.Errorf("POSIX environment lock: %w", err)
		}
	}
	pre, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	if err := c.precheck(pre, jobs); err != nil {
		return err
	}
	fmt.Fprintln(out, "precheck PASS")
	for _, j := range jobs {
		if j.BlockedReason != "" {
			fmt.Fprintln(out, "ISOLATED", j.ID, j.BlockedReason)
		}
	}
	if !run {
		return nil
	}
	return c.runJobs(ctx, jobs, out)
}

func (c config) runJobs(ctx context.Context, jobs []job, out io.Writer) (outcome error) {
	dir, err := os.MkdirTemp(c.Versions.Results, "go-posix-")
	if err != nil {
		return err
	}
	fmt.Fprintln(out, dir)
	startTime := time.Now().UTC()
	rounds := map[string]int{}
	results := make([]result, len(jobs))
	for i, j := range jobs {
		replay := "posix run --environment " + c.Environment + " --config-dir " + "'" + strings.ReplaceAll(c.Dir, "'", "'\\''") + "'" + " --tool " + j.Tool + " --profile " + j.Profile
		if c.AllowHostVM && hostVMReason(j.ID) != "" {
			replay += " --allow-host-vm-changes"
		}
		if j.Seed != 0 {
			replay += " --seed " + strconv.Itoa(j.Seed)
		} else {
			replay += " --case " + j.ID
		}
		rounds[j.Tool+j.ID]++
		round := rounds[j.Tool+j.ID]
		path := filepath.Join(dir, j.Tool, strings.ReplaceAll(j.ID, "/", "-"))
		if j.Profile == "qualification" {
			path = filepath.Join(path, fmt.Sprintf("round-%d", round))
			replay += " --probe-results '" + strings.ReplaceAll(c.Probe, "'", "'\\''") + "'"
		}
		results[i] = result{job: j, Round: round, Environment: c.Environment, Status: "NOT_RUN", Replay: replay, Directory: path}
		if j.BlockedReason != "" {
			results[i].Status = "BLOCKED"
			results[i].Detail = j.BlockedReason
		}
	}
	p := newPool(c)
	save := func() error {
		if e := writePool(dir, p); e != nil {
			return e
		}
		b, e := json.MarshalIndent(results, "", "  ")
		if e != nil {
			return e
		}
		tmp := filepath.Join(dir, "results.tmp")
		if e = os.WriteFile(tmp, b, 0600); e != nil {
			return e
		}
		return os.Rename(tmp, filepath.Join(dir, "results.json"))
	}
	if err = save(); err != nil {
		return err
	}
	snapshot, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, "config.json"), snapshot, 0600); err != nil {
		return err
	}
	go p.worker()
	defer func() {
		p.close()
		outcome = errors.Join(outcome, save(), writeReports(dir, startTime, results, p, ctx.Err(), outcome))
	}()
	var failure error
	for i := range results {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r := &results[i]
		if r.Status == "BLOCKED" {
			fmt.Fprintln(out, "BLOCKED", r.ID, r.Detail)
			failure = fmt.Errorf("host VM changes blocked; see %s/results.json", dir)
			continue
		}
		start := time.Now()
		target := c
		if r.Tool == "xfstests" {
			p.current = fmt.Sprintf("%s#%d", r.ID, r.Round)
			target, err = p.selectPair(ctx)
			if err != nil {
				r.Detail = err.Error()
				r.Status = "BLOCKED"
				return err
			}
			r.Test, r.Scratch = p.active["test"], p.active["scratch"]
		}
		r.Status = "RUNNING"
		if err = save(); err != nil {
			return err
		}
		fmt.Fprintln(out, "RUN", r.Tool, r.ID)
		if e := target.runOne(ctx, r); e != nil {
			r.Status = "ERROR"
			r.Detail = e.Error()
		}
		r.Duration = time.Since(start).String()
		for _, role := range []string{"test", "scratch"} {
			if e, ok := r.roleErrors[role]; ok {
				p.release(role, e)
			}
		}
		fmt.Fprintln(out, r.Status, r.ID, r.Duration, r.Detail, r.Cleanup)
		if err = save(); err != nil {
			return err
		}
		if r.Status != "PASS" || r.Cleanup != "PASS" {
			failure = fmt.Errorf("POSIX run failed, see %s/results.json", dir)
		}
		if (r.Cleanup != "PASS" && len(r.roleErrors) == 0) || (r.Status == "ERROR" && r.Tool != "xfstests") {
			break
		}
	}
	return failure
}

func (c config) args(j job, dir, work string) ([]string, error) {
	p := c.bin(j.Tool).Profiles[j.Profile]
	n := strconv.Itoa
	switch j.Tool {
	case "fsx":
		return []string{c.bin(j.Tool).Binary, "-u", "-S", n(j.Seed), "-l", n(p.MaxFile), "-o", n(p.MaxOp), "-N", n(p.Ops), "-P", dir, filepath.Join(work, "data")}, nil
	case "fsstress":
		ops, err := c.ops()
		if err != nil {
			return nil, err
		}
		args := append([]string{c.bin(j.Tool).Binary, "-z"}, ops...)
		return append(args, "-d", work, "-p", n(p.Processes), "-s", n(j.Seed), "--duration="+n(j.Seconds), "-V", "-o", filepath.Join(dir, "operations.log")), nil
	default:
		file := filepath.Join(dir, "host-options.conf")
		options := fmt.Sprintf("export FSTYP=fuse\nexport FUSE_SUBTYP=.dingofs\nexport TEST_DEV=%s\nexport TEST_DIR=%s\nexport SCRATCH_DEV=%s\nexport SCRATCH_MNT=%s\n", c.Env.Filesystems["test"], c.mount("test"), c.Env.Filesystems["scratch"], c.mount("scratch"))
		if err := os.WriteFile(file, []byte(options), 0600); err != nil {
			return nil, err
		}
		return []string{"env", "HOST_OPTIONS=" + file, "RESULT_BASE=" + dir, c.Versions.Xfstests.Check, j.ID}, nil
	}
}

func (c config) runOne(ctx context.Context, r *result) error {
	dir := r.Directory
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	work := ""
	pre, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	// xfstests members were checked immediately before dispatch by selectPair.
	if r.Tool != "xfstests" {
		if err := c.idle(pre, r.Tool); err != nil {
			return err
		}
		var err error
		work, err = os.MkdirTemp(c.mount(r.Tool), "go-posix-")
		if err != nil {
			return err
		}
	}
	r.Work = work
	defer func() {
		c.clientLogs(r)
		// A killed timeout parent can leave uninterruptible FUSE children behind.
		if r.ProcessGroup > 0 && !errors.Is(syscall.Kill(-r.ProcessGroup, 0), syscall.ESRCH) {
			r.Cleanup = fmt.Sprintf("process group %d still present, cleanup deferred: %s", r.ProcessGroup, work)
			return
		}
		var cleanupErr error
		if r.Tool == "xfstests" {
			r.roleErrors = map[string]error{}
			for _, role := range []string{"test", "scratch"} {
				clean, cancel := context.WithTimeout(context.Background(), cleanupBudget)
				e := c.cleanRole(clean, role)
				if e == nil {
					e = c.idle(clean, role)
				}
				cancel()
				r.roleErrors[role] = e
				cleanupErr = errors.Join(cleanupErr, e)
			}
		} else {
			cleanupErr = c.cleanup(r.job, work)
		}
		if err := cleanupErr; err != nil {
			r.Cleanup = err.Error()
		} else {
			r.Cleanup = "PASS"
		}
	}()
	args, err := c.args(r.job, dir, work)
	if err != nil {
		return err
	}
	seconds := r.Seconds
	if r.Tool == "fsstress" {
		seconds += 30
	}
	wrap := []string{"timeout", "-k", "10s", strconv.Itoa(seconds) + "s"}
	if r.Tool == "xfstests" {
		wrap = append([]string{"sudo", "-n"}, wrap...)
	}
	r.Args = append(wrap, args...)
	log := filepath.Join(dir, "console.log")
	f, err := os.Create(log)
	if err != nil {
		return err
	}
	run, stop := context.WithTimeout(ctx, time.Duration(seconds+30)*time.Second)
	defer stop()
	cmd := command(run, r.Args[0], r.Args[1:]...)
	cmd.Stdout = f
	cmd.Stderr = f
	cmd.Dir = dir
	if r.Tool == "xfstests" {
		cmd.Dir = c.Versions.Xfstests.Root
	}
	start := time.Now()
	if r.Tool == "xfstests" {
		// sudo forwards TERM to the privileged timeout process.
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	}
	err = cmd.Run()
	if cmd.Process != nil {
		r.StartedAt = start.UTC()
		r.ToolDuration = time.Since(start)
		r.ProcessGroup = cmd.Process.Pid
	}
	elapsed := time.Since(start)
	if e := f.Close(); e != nil {
		return e
	}
	if run.Err() != nil {
		return run.Err()
	}
	if cmd.ProcessState == nil {
		return err
	}
	data, e := os.ReadFile(log)
	if e != nil {
		return e
	}
	r.Status = classify(r.job, cmd.ProcessState.ExitCode(), string(data), elapsed)
	if r.Status != "PASS" {
		r.Detail = fmt.Sprintf("exit %d, see %s", cmd.ProcessState.ExitCode(), log)
	}
	return nil
}

func classify(j job, rc int, log string, elapsed time.Duration) string {
	if j.Tool == "fsx" && regexp.MustCompile(`(?i)miscompare|read data mismatch|bad data|corrupt|error on`).MatchString(log) {
		return "FAIL"
	}
	if (rc == -1 || rc == 137) && elapsed >= time.Duration(j.Seconds)*time.Second {
		return "TIMEOUT"
	}
	if rc == 124 {
		if j.Tool == "fsx" && elapsed >= time.Duration(j.Seconds)*time.Second {
			return "PASS"
		}
		return "TIMEOUT"
	}
	if j.Tool == "xfstests" {
		if regexp.MustCompile(`(?im)^Failures?:`).MatchString(log) {
			return "FAIL"
		}
		if regexp.MustCompile(`(?im)^Not run:|\[not run\]`).MatchString(log) {
			return "SKIP"
		}
		if regexp.MustCompile(`(?i)\bXPASS(ed)?\b`).MatchString(log) {
			return "XPASS"
		}
		if rc == 0 && (!strings.Contains(log, j.ID) || !strings.Contains(log, "Passed all 1 tests")) {
			return "ERROR"
		}
	}
	if rc != 0 {
		return "FAIL"
	}
	return "PASS"
}

func (c config) cleanup(j job, work string) error {
	if filepath.Dir(work) != c.mount(j.Tool) || !strings.HasPrefix(filepath.Base(work), "go-posix-") {
		return fmt.Errorf("unsafe work path %s", work)
	}
	p := c.bin(j.Tool).Profiles[j.Profile]
	if j.Tool == "fsx" {
		p.Total = 180
		p.Round = 180
		p.Stalled = 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(p.Total)*time.Second)
	defer cancel()
	last, stalled := -1, 0
	for ctx.Err() == nil {
		if err := c.idle(ctx, j.Tool); err != nil {
			return err
		}
		round, stop := context.WithTimeout(ctx, time.Duration(p.Round)*time.Second)
		err := command(round, "find", work, "-xdev", "-depth", "-delete").Run()
		stop()
		if e := c.identity(ctx, j.Tool); e != nil {
			return e
		}
		if _, e := os.Lstat(work); errors.Is(e, os.ErrNotExist) {
			return nil
		}
		count, e := capture(ctx, "find", work, "-xdev", "-printf", ".")
		if e != nil {
			return e
		}
		if last >= 0 && len(count) >= last {
			stalled++
		} else {
			stalled = 0
		}
		last = len(count)
		if stalled >= p.Stalled {
			return fmt.Errorf("cleanup stalled at %s (%d remaining): %v", work, last, err)
		}
	}
	return ctx.Err()
}

// Capture a bounded tail without requiring read access to the entire log tree.
func (c config) clientLogs(r *result) {
	roles := []string{r.Tool}
	base := "client-logs"
	if r.Tool == "xfstests" {
		roles = []string{"test", "scratch"}
		base = "client-runtime"
	}
	for _, role := range roles {
		path := filepath.Join(c.Versions.Results, base, c.Env.Filesystems[role])
		if base == "client-runtime" {
			path = filepath.Join(path, "log")
		}
		path = filepath.Join(path, "dingo-client.INFO")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		tail, err := capture(ctx, "tail", "-c", "65536", path)
		cancel()
		dest := filepath.Join(r.Directory, role+"-client.log")
		if err == nil {
			err = os.WriteFile(dest, []byte(tail), 0600)
		}
		if err != nil {
			r.Logs = append(r.Logs, err.Error())
		} else {
			r.Logs = append(r.Logs, dest)
		}
	}
}
