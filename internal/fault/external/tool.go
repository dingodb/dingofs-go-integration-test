package external

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const owner = "go-auto-fault"

type execution struct {
	ID                   string `json:"execution_id"`
	OwnerRun             string `json:"owner_run_id"`
	Observed             string `json:"observed_status"`
	Owner, Scene, Status string
}
type response struct {
	Tasks []struct {
		State struct {
			Hits    int `json:"hit_count"`
			Retries int `json:"retry_count"`
		}
	}
	execution
	Count      *int `json:"count"`
	Protocol   int  `json:"protocol_version"`
	Commands   []string
	Summary    map[string]int
	Executions []execution
}

type client struct {
	root, run, id string
	progressFile  string
	inventory     string
	variables     string
	scenario      Case
	env           environment
	invoke        func(context.Context, ...string) ([]byte, error)
}

// Both lifecycle commands and one-shot tasks append to this run's private
// event stream. Never trust an inherited file name or reuse an earlier run.
func (c *client) initProgress(dir string) {
	path := filepath.Join(dir, "chaos-events.jsonl")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		file.Close()
		c.progressFile = path
	}
}

func (c *client) progressEnv(cmd *exec.Cmd) {
	cmd.Env = append(cmd.Environ(), "DINGOFS_CHAOS_PROGRESS_FILE="+c.progressFile,
		"DINGOFS_CHAOS_PROGRESS_SCENE="+c.scenario.Scene)
}

func (c *client) call(ctx context.Context, action string, extra ...string) (response, error) {
	if c.scenario.machineRestart() && (action == "inject" || action == "precheck") {
		return response{}, fmt.Errorf("%s", noReboot)
	}
	cfg := c.env.Chaos
	args := []string{action}
	network := c.scenario.Scene == "host1_to_host2_one_way_partition" || c.scenario.Scene == "host1_to_host2_one_way_delay" || c.scenario.Scene == "host1_to_host2_one_way_loss"
	weight := c.scenario.Plan == dingofsPlans+"fixed_cache_weight.yaml" && strings.HasPrefix(c.scenario.Scene, "fixed_cache_weight_")
	block := action == "recover" && c.scenario.Scene == "truncate_cache_block" && c.scenario.ID == "TC-FAULT-CACHE-FAULT-01"
	if c.invoke == nil && (block || weight || network || c.scenario.Scene == "remote_cache_shrink_1" || c.scenario.Scene == "remote_cache_shrink_2") {
		switch action {
		case "validate", "dry-run", "precheck", "inject", "recover", "status":
			dir, err := os.MkdirTemp("", "go-auto-chaos-catalog-*")
			if err != nil {
				return response{}, err
			}
			defer os.RemoveAll(dir)
			catalog := c.cacheCatalog
			if network {
				catalog = c.networkCatalog
			} else if weight {
				catalog = c.weightCatalog
			} else if block {
				catalog = c.blockCatalog
			}
			if err = catalog(dir); err != nil {
				return response{}, err
			}
			cfg.Catalog = dir
		}
	}
	switch action {
	case "validate", "dry-run", "precheck", "inject":
		storage := strings.HasPrefix(c.scenario.Plan, "config/plans/dingofs/s3_")
		if c.inventory != "" {
			cfg.Environment = c.inventory
		} else if c.env.identity != "" || network || storage {
			path, err := c.env.identityInventory(c.root, network, storage, c.scenario.ID)
			if err != nil {
				return response{}, err
			}
			defer os.Remove(path)
			cfg.Environment = path
		}
		if c.variables != "" {
			args = append(args, "--vars", c.variables)
		}
		args = append(args, "--environment-file", cfg.Environment, "--plan-file", c.scenario.Plan)
		if action == "validate" || action == "dry-run" {
			args = append(args, "--select-mode", "name", "--scene-names", c.scenario.Scene)
		} else {
			args = append(args, "--scene-name", c.scenario.Scene)
		}
		if c.scenario.HighRisk {
			args = append(args, "--allow-high-risk")
		}
	case "status", "heartbeat", "recover":
		args = append(args, "--execution-id", c.id)
	}
	if action != "capabilities" && action != "list-executions" && action != "heartbeat" {
		args = append(args, "--catalog-path", cfg.Catalog, "--task-timeout", strconv.Itoa(int(cfg.Timeout/time.Second)))
	}
	if action == "inject" || action == "status" || action == "recover" || action == "heartbeat" || action == "list-executions" {
		args = append(args, "--state-dir", c.env.executionState())
	}
	if action == "inject" || action == "recover" || action == "heartbeat" {
		args = append(args, "--owner-run-id", c.run)
	}
	if action == "inject" || action == "heartbeat" {
		args = append(args, "--lease-seconds", strconv.Itoa(int(cfg.Lease/time.Second)))
	}
	if action == "inject" {
		args = append(args, "--owner", owner, "--owner-pid", strconv.Itoa(os.Getpid()))
	}
	args = append(args, extra...)
	timeout := cfg.Timeout + 30*time.Second
	if action == "heartbeat" {
		timeout = cfg.Heartbeat
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	invoke := c.invoke
	if invoke == nil {
		invoke = func(ctx context.Context, args ...string) ([]byte, error) {
			cmd := exec.CommandContext(ctx, "python3", append([]string{"-B", "-m", "chaos_clients.chaos_tool"}, args...)...)
			cmd.Dir = c.root
			c.progressEnv(cmd)
			cmd.WaitDelay = 2 * time.Second
			return cmd.Output()
		}
	}
	raw, err := invoke(ctx, args...)
	var res response
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return res, fmt.Errorf("chaos-tool %s: %w", action, err)
	}
	// validate and dry-run use exit codes. Their text can include private params.
	if action == "dry-run" && !bytes.Contains(raw, []byte("\nScene: "+c.scenario.Scene+"\n")) {
		return res, fmt.Errorf("scene %s missing in %s", c.scenario.Scene, c.scenario.Plan)
	}
	if action == "validate" || action == "dry-run" {
		return res, nil
	}
	for _, line := range bytes.Split(raw, []byte("\n")) {
		if data, ok := bytes.CutPrefix(bytes.TrimSpace(line), []byte("CHAOS_RESULT=")); ok {
			if json.Unmarshal(data, &res) != nil || res.Status == "" {
				break
			}
			return res, nil
		}
	}
	return res, fmt.Errorf("chaos-tool %s: invalid or missing CHAOS_RESULT", action)
}

func (c *client) lock() (*os.File, error) {
	path := filepath.Join(c.root, c.env.Chaos.Lock)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	// flock on an existing file also works in a read-only checkout for
	// preflight and the no-injection baseline. Injection still requires a
	// durable pending marker and a writable execution directory.
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		f, err = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	}
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("env79 fault lock: %w", err)
	}
	return f, nil
}

// Runtime is stable across batches and independent of --output. The lock
// always stays in the original checkout, including for a read-only checkout.
func (e environment) executionState() string {
	if e.Chaos.Runtime != "" {
		return filepath.Join(e.Chaos.Runtime, "executions")
	}
	return e.Chaos.State
}

// check-executions only examines one directory. Include legacy profile directories.
func (c *client) statePaths() ([]string, error) {
	state := c.env.Chaos.State
	dirs, err := os.ReadDir(filepath.Join(c.root, state))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	paths := []string{state}
	for _, dir := range dirs {
		if dir.IsDir() {
			paths = append(paths, filepath.Join(state, dir.Name()))
		}
	}
	if c.env.Chaos.Runtime != "" {
		paths = append(paths, c.env.executionState())
	}
	return paths, nil
}
func (c *client) clean(ctx context.Context) error {
	var paths []string
	if c.env.Chaos.Runtime != "" {
		// check-executions opens every record lock for writing and may archive
		// records. Require terminal states in the shared read-only history first.
		if err := c.idle(ctx); err != nil {
			return err
		}
		dir := c.env.executionState()
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		probe, err := os.CreateTemp(dir, ".write-test-*")
		if err != nil {
			return err
		}
		if err = probe.Close(); err != nil {
			return err
		}
		if err = os.Remove(probe.Name()); err != nil {
			return err
		}
		paths = []string{dir}
	} else {
		var err error
		paths, err = c.statePaths()
		if err != nil {
			return err
		}
	}
	for _, path := range paths {
		r, err := c.call(ctx, "check-executions", "--state-dir", path)
		if err != nil {
			return err
		}
		total, ok := r.Summary["total"]
		clean, present := r.Summary["clean"]
		if r.Status != "ok" || !ok || !present || clean != total || len(r.Executions) != total {
			return fmt.Errorf("unverified chaos executions in %s: %v", path, r.Summary)
		}
	}
	return nil
}

func (c *client) precheckPlan(ctx context.Context, p Plan) error {
	if err := p.verifyStorage(ctx); err != nil {
		return err
	}
	if p.runtimeTarget() {
		return nil
	}
	probe := *c
	if p.rolling() {
		probe.scenario = p.scenes()[0]
		for _, action := range []string{"validate", "dry-run"} {
			if _, err := probe.call(ctx, action); err != nil {
				return err
			}
		}
		return c.env.checkMetadataRoles(ctx)
	}
	for _, scene := range p.scenes() {
		probe.scenario = scene
		if err := probe.precheck(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (c *client) precheck(ctx context.Context) error {
	r, err := c.call(ctx, "precheck")
	if err != nil {
		return err
	}
	if r.Status != "ok" || r.Scene != c.scenario.Scene {
		return fmt.Errorf("precheck did not confirm %s", c.scenario.Scene)
	}
	return nil
}

func (c *client) owns(e execution) bool {
	return e.ID != "" && e.Owner == owner && e.OwnerRun == c.run && e.Scene == c.scenario.Scene
}

func (c *client) transition(ctx context.Context, action, want string) error {
	r, err := c.call(ctx, action)
	if err != nil {
		return err
	}
	if action == "inject" && c.owns(r.execution) {
		c.id = r.ID
	}
	if !c.owns(r.execution) || r.ID != c.id || r.Status != want || r.Observed != want {
		return fmt.Errorf("%s: expected owned %s execution, got status=%q observed=%q", action, want, r.Status, r.Observed)
	}
	return nil
}

func (c *client) recover(ctx context.Context) error {
	if c.id == "" {
		// A lost response may hide a successful injection. Never inject twice or
		// recover a different owner's execution.
		r, err := c.call(ctx, "list-executions")
		if err != nil {
			return err
		}
		if r.Status != "ok" {
			return fmt.Errorf("cannot reconcile injection")
		}
		var ids []string
		for _, e := range r.Executions {
			if c.owns(e) {
				ids = append(ids, e.ID)
			}
		}
		if len(ids) != 1 {
			return fmt.Errorf("found %d matching executions for owner run %s", len(ids), c.run)
		}
		c.id = ids[0]
	}
	if err := c.transition(ctx, "recover", "recovered"); err != nil {
		return err
	}
	return c.precheck(ctx)
}

// Stop and join before recovery, including when the workload was interrupted.
func (c *client) renew(cancel context.CancelCauseFunc) func() {
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(c.env.Chaos.Heartbeat)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := c.transition(ctx, "heartbeat", "active"); err != nil {
					if ctx.Err() == nil {
						cancel(err)
					}
					return
				}
			}
		}
	}()
	return func() { stop(); <-done }
}
