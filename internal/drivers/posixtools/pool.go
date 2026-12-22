package posixtools

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"syscall"
	"time"
)

type poolConfig struct {
	Test, Scratch []string
	Wait          int `yaml:"wait_seconds"`
	Attempts      int `yaml:"cleanup_attempts"`
}

func (p poolConfig) validate() error {
	if p.Wait < 1 || p.Wait > 3600 || p.Attempts < 1 || p.Attempts > 10 {
		return fmt.Errorf("invalid pool limits")
	}
	seen := map[string]bool{}
	for role, list := range map[string][]string{"test": p.Test, "scratch": p.Scratch} {
		for _, name := range list {
			if seen[name] || !(role == "test" && name == "xftest-spare-01" || role == "scratch" && slices.Contains([]string{"xfscratch-spare-01", "xfscratch-spare-02"}, name)) {
				return fmt.Errorf("invalid %s spare %s", role, name)
			}
			seen[name] = true
		}
	}
	return nil
}

func (p poolConfig) suffix(s string) {
	for _, names := range [][]string{p.Test, p.Scratch} {
		for i := range names {
			names[i] += s
		}
	}
}

type poolEvent struct {
	At                        time.Time
	Case                      string
	Role, Name, State, Reason string
}

type member struct{ role, name, owner string }

type completion struct {
	member
	err error
}

type pool struct {
	cfg     config
	States  map[string]string
	Events  []poolEvent
	active  map[string]string
	queue   chan member
	done    chan completion
	pending int
	current string
	inspect func(context.Context, member) error
	clean   func(context.Context, member) error
}

func (c config) withMounts(m map[string]string) config {
	c.Env.Filesystems = maps.Clone(c.Env.Filesystems)
	maps.Copy(c.Env.Filesystems, m)
	return c
}

func newPool(c config) *pool {
	p := &pool{cfg: c, States: map[string]string{}, active: map[string]string{}, queue: make(chan member, 5), done: make(chan completion, 5)}
	p.inspect = func(ctx context.Context, m member) error {
		target := c.withMounts(map[string]string{m.role: m.name})
		if err := target.idle(ctx, m.role); err != nil {
			return err
		}
		return target.empty(ctx, m.role)
	}
	p.clean = func(ctx context.Context, m member) error {
		return c.withMounts(map[string]string{m.role: m.name}).cleanRole(ctx, m.role)
	}
	return p
}

func (p *pool) mark(m member, state, reason string) {
	p.States[m.name] = state
	p.Events = append(p.Events, poolEvent{time.Now().UTC(), m.owner, m.role, m.name, state, reason})
}

func (p *pool) candidates(role string) []string {
	names := []string{p.cfg.Env.Filesystems[role]}
	if role == "test" {
		names = append(names, p.cfg.Env.Pool.Test...)
	} else {
		names = append(names, p.cfg.Env.Pool.Scratch...)
	}
	if active := p.active[role]; active != "" {
		i := slices.Index(names, active)
		names[0], names[i] = names[i], names[0]
	}
	return names
}

func (p *pool) finishOne(v completion) {
	p.pending--
	if v.err != nil {
		p.mark(v.member, "QUARANTINED", v.err.Error())
	} else {
		p.mark(v.member, "READY", "cleanup verified")
	}
}

func (p *pool) acquire(ctx context.Context, role string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(p.cfg.Env.Pool.Wait)*time.Second)
	defer cancel()
	for {
		for len(p.done) > 0 {
			p.finishOne(<-p.done)
		}
		for _, name := range p.candidates(role) {
			m := member{role, name, p.current}
			switch p.States[name] {
			case "QUARANTINED", "CLEANING":
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			probe, stop := context.WithTimeout(ctx, 30*time.Second)
			err := p.inspect(probe, m)
			stop()
			if err != nil {
				p.mark(m, "QUARANTINED", err.Error())
				continue
			}
			p.active[role] = name
			p.mark(m, "IN_USE", "idle and empty")
			return nil
		}
		waiting := false
		for _, name := range p.candidates(role) {
			waiting = waiting || p.States[name] == "CLEANING"
		}
		if !waiting {
			return fmt.Errorf("no clean %s member: %v", role, p.Events)
		}
		select {
		case v := <-p.done:
			p.finishOne(v)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (p *pool) selectPair(ctx context.Context) (config, error) {
	for _, role := range []string{"test", "scratch"} {
		if err := p.acquire(ctx, role); err != nil {
			return config{}, err
		}
	}
	return p.cfg.withMounts(p.active), nil
}

// One worker. Only retry deletion known to have returned, on roots empty at case start.
func (p *pool) worker() {
	for m := range p.queue {
		var err error
		for i := 0; i < p.cfg.Env.Pool.Attempts; i++ {
			ctx, cancel := context.WithTimeout(context.Background(), cleanupBudget)
			err = p.clean(ctx, m)
			if err == nil {
				err = p.inspect(ctx, m)
			}
			cancel()
			if !errors.Is(err, errResidue) {
				break
			}
		}
		p.done <- completion{m, err}
	}
}

func (p *pool) release(role string, err error) {
	m := member{role, p.active[role], p.current}
	if err == nil {
		p.mark(m, "READY", "verified")
		return
	}
	delete(p.active, role)
	if !errors.Is(err, errResidue) {
		p.mark(m, "QUARANTINED", err.Error())
		return
	}
	p.mark(m, "CLEANING", err.Error())
	p.pending++
	p.queue <- m
}

func (p *pool) close() {
	close(p.queue)
	for p.pending > 0 {
		p.finishOne(<-p.done)
	}
}

// Include time for mount restoration, the privileged timeout and final probes.
const cleanupBudget = 8 * time.Minute

var errResidue = errors.New("cleanup returned with residue")

func (c config) cleanRole(ctx context.Context, role string) error {
	if err := c.restoreXF(ctx, role); err != nil {
		return err
	}
	path := c.mount(role)
	// Apply the deadline inside sudo so it covers the actual deletion process.
	cmd := command(ctx, "sudo", "-n", "timeout", "-k", "10s", "300s", "find", path, "-xdev", "-mindepth", "1", "!", "-path", path+"/.stats", "-delete")
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	output, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("clean %s: %w %s", path, err, output)
		var exit *exec.ExitError
		if ctx.Err() == nil && errors.As(err, &exit) && exit.ExitCode() == 1 && c.idle(ctx, role) == nil {
			if e := c.empty(ctx, role); errors.Is(e, errNotEmpty) {
				return fmt.Errorf("%w: %v: %v", errResidue, err, e)
			}
		}
		return err
	}
	if err := c.empty(ctx, role); err != nil {
		if errors.Is(err, errNotEmpty) {
			return errors.Join(errResidue, err)
		}
		return err
	}
	return nil
}

var errNotEmpty = errors.New("unexpected residue")
