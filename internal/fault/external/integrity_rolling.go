package external

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"dingofs-test/internal/executor"
	"dingofs-test/internal/fault"
)

// Use a private output tree because chaos-tool run stores its summary next to
// the tool. Recovery of rolling service instances belongs to the tool.
func (c *client) startRolling(ctx context.Context) (func() error, error) {
	if c.scenario.ID != "TC-FAULT-INTEGRITY-013" || !(Plan{Case: c.scenario}).rolling() {
		return nil, fmt.Errorf("unregistered rolling command")
	}
	return c.startOneShot(ctx, 3, 900)
}

func (c *client) startOneShot(ctx context.Context, steps, seconds int) (func() error, error) {
	dir, err := os.MkdirTemp("", "fault-rolling-*")
	if err != nil {
		return nil, err
	}
	inventory, err := c.env.identityInventory(c.root, false, false, c.scenario.ID)
	cleanup := func() { os.Remove(inventory); os.RemoveAll(dir) }
	if err != nil {
		cleanup()
		return nil, err
	}
	for _, part := range []string{"chaos_clients", "chaos_scripts", "common", "config"} {
		if err = os.CopyFS(filepath.Join(dir, part), os.DirFS(filepath.Join(c.root, part))); err != nil {
			cleanup()
			return nil, err
		}
	}
	// Once dispatched, don't interrupt the tool between service stop and start.
	bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Duration(seconds+60)*time.Second)
	cmd := exec.CommandContext(bounded, "python3", "-B", "-m", "chaos_clients.chaos_tool", "run", "--plan-file", c.scenario.Plan, "--environment-file", inventory, "--catalog-path", c.env.Chaos.Catalog, "--select-mode", "name", "--scene-names", c.scenario.Scene, "--startup-wait", "0", "--chaos_intervals", "0", "--scene-intervals", "0", "--task-timeout", strconv.Itoa(int(c.env.Chaos.Timeout/time.Second)), "--total-timeout", strconv.Itoa(seconds), "--allow-high-risk")
	if c.variables != "" {
		cmd.Args = append(cmd.Args, "--vars", c.variables)
	}
	cmd.Dir = dir
	c.progressEnv(cmd)
	if err = ctx.Err(); err == nil {
		err = cmd.Start()
	}
	if err != nil {
		cancel()
		cleanup()
		return nil, err
	}
	return func() error {
		defer cleanup()
		defer cancel()
		if err := cmd.Wait(); err != nil {
			return fmt.Errorf("rolling command: %w", err)
		}
		files, err := filepath.Glob(filepath.Join(dir, "runs", "*", "summary.json"))
		if err != nil || len(files) != 1 {
			return fmt.Errorf("missing unique rolling summary")
		}
		b, err := os.ReadFile(files[0])
		if err != nil {
			return err
		}
		return validateOneShot(b, c.scenario.Scene, steps)
	}, nil
}

func validateRolling(raw []byte, scene string) error {
	return validateOneShot(raw, scene, 3)
}
func validateOneShot(raw []byte, scene string, steps int) error {
	var s struct {
		Status   string
		Scenes   []string `json:"selected_scenes"`
		Steps    int      `json:"total_steps"`
		Failed   *int     `json:"failed_steps"`
		Recovery *int     `json:"recovery_failed_steps"`
	}
	if json.Unmarshal(raw, &s) != nil || s.Status != "finished" || len(s.Scenes) != 1 || s.Scenes[0] != scene || s.Steps != steps || s.Failed == nil || *s.Failed != 0 || s.Recovery == nil || *s.Recovery != 0 {
		return fmt.Errorf("incomplete rolling restart evidence")
	}
	return nil
}

func (j *journal) runRolling(ctx context.Context, c *client, w *workload) error {
	var wait func() error
	var runErr error
	done := make(chan struct{})
	s := fault.Scenario{
		Record: j.record, RecoveryTimeout: 18 * time.Minute,
		Precheck: func(ctx context.Context) error { return w.publish(ctx, "baseline", baselineSize) },
		Inject: func(ctx context.Context) error {
			var err error
			wait, err = c.startRolling(ctx)
			if err != nil {
				return err
			}
			go func() { runErr = wait(); close(done) }()
			return nil
		},
		Active: func(ctx context.Context) error {
			if !j.afterWorkload {
				select {
				case <-done:
					return errors.Join(fmt.Errorf("rolling ended before workload"), runErr)
				default:
					return nil
				}
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-done:
				return runErr
			}
		},
		Workload: func(ctx context.Context) error {
			for i := 0; i < 500; i++ {
				if err := w.race(ctx, i%2 == 1); err != nil {
					return fmt.Errorf("race %d: %w", i, err)
				}
			}
			return nil
		},
		Recover: func(ctx context.Context) error {
			if wait != nil {
				<-done
			}
			if err := errors.Join(runErr, c.env.checkMetadataRoles(ctx)); err != nil {
				return err
			}
			return w.reconcileRace(ctx)
		},
		Verify: func(ctx context.Context) error {
			if err := w.verify(ctx, "baseline", "baseline", baselineSize); err != nil {
				return err
			}
			return w.publish(ctx, "recovered", activeSize)
		},
	}
	return s.Run(ctx)
}

type raceRecovery struct {
	Inodes   [3]uint64
	Truncate bool
	Verified bool
}

// A failed settlement can leave the writer tracking the old target of
// rename. Only recheck the retained links after MDS recovery. Never replay
// either mutation or turn a failed workload into a pass.
func (w *workload) reconcileRace(ctx context.Context) error {
	r := w.record.RaceRecovery
	if r == nil || r.Verified {
		return nil
	}
	err := op(w.writer.IntegrityMutation(ctx, "settle", r.Inodes[0], r.Inodes[1], r.Inodes[2]))
	if err != nil {
		return err
	}
	if err = w.verifyRace(ctx, r.Inodes, r.Truncate); err != nil {
		return err
	}
	r.Verified = true
	return nil
}

func (w *workload) race(ctx context.Context, truncate bool) error {
	inos, mutationErr := w.mutateRace(ctx, truncate)
	if inos == [3]uint64{} {
		return mutationErr
	}
	result, transportErr := w.writer.IntegrityMutation(ctx, "settle", inos[0], inos[1], inos[2])
	if mutationErr == nil && transportErr == nil && result.Errno == int(syscall.EIO) {
		w.record.RaceRecovery = &raceRecovery{Inodes: inos, Truncate: truncate}
	}
	if err := errors.Join(mutationErr, op(result, transportErr)); err != nil {
		return err
	}
	return w.verifyRace(ctx, inos, truncate)
}

func (w *workload) mutateRace(ctx context.Context, truncate bool) ([3]uint64, error) {
	var inos [3]uint64
	names := []string{"x", "y", "t"}
	for i, k := range names {
		if err := op(w.writer.WriteFile(ctx, k, bytes.Repeat([]byte(k), 4096))); err != nil {
			return [3]uint64{}, err
		}
		if err := op(w.writer.Link(ctx, k, k+"0")); err != nil {
			return [3]uint64{}, err
		}
		st, r, e := w.writer.Stat(ctx, k)
		if err := op(r, e); err != nil {
			return [3]uint64{}, err
		}
		inos[i] = st.Inode
	}
	act := func(actor *executor.Supervisor, action string) error {
		return op(actor.IntegrityMutation(ctx, action, inos[0], inos[1], inos[2]))
	}
	second := "y"
	if truncate {
		second = "truncate"
	}
	peer := make(chan error, 1)
	go func() { peer <- act(w.reader, second) }()
	return inos, errors.Join(act(w.writer, "x"), <-peer)
}

func (w *workload) verifyRace(ctx context.Context, inos [3]uint64, truncate bool) error {
	names := []string{"x", "y", "t"}
	for _, actor := range []*executor.Supervisor{w.writer, w.reader} {
		target, r, e := actor.Stat(ctx, "t")
		if err := op(r, e); err != nil {
			return err
		}
		if target.Inode != inos[0] && (truncate || target.Inode != inos[1]) {
			return fmt.Errorf("invalid winning inode")
		}
		for _, path := range []string{"x", "y"} {
			exists, r, e := actor.Exists(ctx, path)
			if err := op(r, e); err != nil {
				return err
			}
			if exists != (truncate && path == "y") {
				return fmt.Errorf("unexpected source %s", path)
			}
		}
		winner := "x"
		if target.Inode == inos[1] {
			winner = "y"
		}
		short := 0
		for i, k := range names {
			st, r, e := actor.Stat(ctx, k+"0")
			if err := op(r, e); err != nil {
				return err
			}
			links := uint64(1)
			if k == winner || truncate && k == "y" {
				links = 2
			}
			if st.Inode != inos[i] || st.Nlink != links {
				return fmt.Errorf("unexpected link state %s", k)
			}
			size := 4096
			if truncate && k != "y" && st.Size == 123 {
				size = 123
				short++
			}
			if st.Size != int64(size) {
				return fmt.Errorf("invalid retained size")
			}
			data, r, e := actor.ReadFile(ctx, k+"0")
			if err := op(r, e); err != nil {
				return err
			}
			if !bytes.Equal(data, bytes.Repeat([]byte(k), size)) {
				return fmt.Errorf("retained content changed")
			}
			if k == winner {
				dst, r, e := actor.ReadFile(ctx, "t")
				if err := op(r, e); err != nil {
					return err
				}
				if !bytes.Equal(dst, data) {
					return fmt.Errorf("target content differs")
				}
			}
		}
		if truncate && short != 1 {
			return fmt.Errorf("nonserial truncate outcome")
		}
	}
	for _, k := range []string{"x0", "y0", "t0", "t"} {
		if err := op(w.writer.Remove(ctx, k)); err != nil {
			return err
		}
	}
	if truncate {
		return op(w.writer.Remove(ctx, "y"))
	}
	return nil
}
