package external

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"
	"syscall"
	"time"
)

// The create observation window is shorter than the partition in scene 005.
// Lifecycle injection returns immediately, unlike the standalone chaos script.
func partitionDeadline(scene string, active time.Time) time.Time {
	if scene == "host1_to_host2_one_way_partition" {
		return active.Add(time.Minute)
	}
	return time.Time{}
}

func (f *flow) pending(ctx context.Context, s instruction) error {
	a := s.Parameter
	alias := a.str("alias")
	if a.str("operation") == "stat" && a.str("relative_path") != "" {
		// Seed the requested directory from a peer so the probe is a cold lookup.
		if _, err := f.rpc(ctx, "fs1", "prepare_stat_probe", a, nil); err != nil {
			return err
		}
	}
	if a["inject"] != false {
		if err := f.inject(ctx, alias, injectionSteps(s)[0], "", "", nil); err != nil {
			return err
		}
	}
	if err := f.status(ctx, alias, 0); err != nil {
		return err
	}
	until := partitionDeadline(f.j.Actions[f.active[alias].index].Scene, time.Now())
	role := roles(a)[0]
	f.opened[role] = true
	done := make(chan error, 1)
	opctx, stop := context.WithCancel(ctx)
	exited := make(chan struct{})
	defer func() { stop(); <-exited }()
	go func() { defer close(exited); _, err := f.remote(opctx, role, "metadata_probe", a, nil); done <- err }()
	var result error
	finished := false
	select {
	case <-ctx.Done():
		return ctx.Err()
	case result = <-done:
		finished = true
	case <-time.After(time.Duration(a.number("pending_seconds", 60)) * time.Second):
	}
	if !until.IsZero() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Until(until)):
		}
		if err := f.status(ctx, alias, 1); err != nil {
			return fmt.Errorf("partition end evidence: %w", err)
		}
	}
	if err := f.recover(ctx, alias); err != nil {
		return err
	}
	if finished && result == nil && a["allow_success_during_fault"] != true {
		return fmt.Errorf("metadata operation unexpectedly completed during fault")
	}
	recovery, end := context.WithTimeout(ctx, time.Duration(a.number("recovery_timeout", 180))*time.Second)
	defer end()
	if !finished {
		select {
		case result = <-done:
		case <-recovery.Done():
			return recovery.Err()
		}
	}
	if result != nil && a["allow_retry_after_recovery"] == true {
		_, result = f.remote(recovery, role, "metadata_retry", a, nil)
	}
	return result
}

func actors(a attributes) []string {
	list := roles(a)
	if a.str("writer_client") != "" {
		list = []string{a.str("writer_client")}
	}
	if a.str("reader_client") != "" {
		list = append(list, a.str("reader_client"))
	}
	if a.str("verifier_client") != "" {
		list = append(list, a.str("verifier_client"))
	}
	if rs, ok := a["reader_clients"].([]any); ok {
		for _, r := range rs {
			list = append(list, fmt.Sprint(r))
		}
	}
	return list
}

// A rolling command can continue for minutes after a worker fails. Record
// the response when it reaches the controller, before waiting for recovery.
func (f *flow) concurrentWorker(ctx context.Context, role, op string, a, v attributes) (attributes, error) {
	if f.c == nil || f.c.progressFile == "" || a["barrier"] == nil {
		return f.remote(ctx, role, op, a, v)
	}
	start := time.Now()
	emit := func(state string, errno int) {
		now := time.Now()
		entry := attributes{"at": now.UTC(), "operation": "workload", "task": op,
			"target": role, "state": state, "elapsed_ms": now.Sub(start).Milliseconds()}
		if errno > 0 {
			entry["errno"] = errno
		}
		file, err := os.OpenFile(f.c.progressFile, os.O_APPEND|os.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err == nil {
			defer file.Close()
			_ = json.NewEncoder(file).Encode(entry)
		}
	}
	emit("start", 0)
	reply, err := f.remote(ctx, role, op, a, v)
	switch {
	case err == nil:
		emit("ok", 0)
	case errors.Is(err, context.Canceled):
		emit("cancelled", 0)
	default:
		emit("failed", reply.number("errno", 0))
	}
	return reply, err
}

func (f *flow) multi(ctx context.Context, op string, a, v attributes) error {
	list := actors(a)
	if len(list) == 0 {
		return fmt.Errorf("no actors for %s", op)
	}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	type response struct {
		role         string
		observations attributes
		err          error
	}
	done := make(chan response, len(list))
	seen := map[string]bool{}
	token := fmt.Sprint(time.Now().UnixNano())
	for _, r := range list {
		if seen[r] {
			continue
		}
		seen[r] = true
		args := maps.Clone(a)
		args["cohort"] = list
		args["token"] = token
		go func() {
			reply, err := f.concurrentWorker(child, r, op, args, v)
			done <- response{r, reply.obj("observations"), err}
		}()
	}
	var err error
	for range seen {
		res := <-done
		if len(res.observations) > 0 {
			if f.observations == nil {
				f.observations = attributes{}
			}
			f.observations[res.role] = res.observations
		}
		if res.err != nil {
			err = errors.Join(err, res.err)
			cancel()
		}
	}
	return err
}

func injectionDelay(a attributes) time.Duration {
	seconds, ok := a["restart_delay_s"].(float64)
	if !ok {
		seconds, _ = a["chaos_delay_s"].(float64)
	}
	return time.Duration(seconds * float64(time.Second))
}

// A local marker on the actor host proves that the workload reached its
// boundary (e.g. the eighth MiB) before the controller submits the fault.
func (f *flow) concurrent(ctx context.Context, s instruction) error {
	op, a := s.Operation, s.Parameter
	links := injectionSteps(s)
	workload, args := op, maps.Clone(a)
	restart := a.obj("restart")
	if op == "chaos_run_during_dfs" || op == "chaos_inject_during_dfs" {
		workload, args = a.str("workload_step"), maps.Clone(a.obj("workload"))
		if op == "chaos_run_during_dfs" && workload == "dfs_small_file_storm" {
			// Basic rolling availability deliberately excludes atomic rename.
			args["archive_storm"] = true
		}
	} else if strings.HasPrefix(op, "fault_mds_restart_during_") {
		for _, k := range []string{"rename", "readdir", "negative_dentry", "unlink", "workload"} {
			if sub := a.obj(k); sub != nil {
				args = maps.Clone(sub)
				break
			}
		}
	} else if op == "dur_mds_single_file_history" {
		restart = a
	}
	role := roles(args)[0]
	if args.str("writer_client") != "" {
		role = args.str("writer_client")
	}
	token := fmt.Sprint(time.Now().UnixNano())
	args["barrier"] = token
	args["leader"] = role
	var afterStart func() error
	if op == "fault_mds_restart_during_negative_dentry_rename_publish" {
		// Publish once, after the restart command starts. Keep the end gate separate.
		publishGate := token + "-publish"
		args["publish_gate"] = publishGate
		afterStart = func() error {
			_, err := f.remote(ctx, role, "release_boundary", attributes{"barrier": publishGate, "timeout": float64(15)}, nil)
			return err
		}
	}
	gateActors := []string{role}
	switch {
	case op == "dur_mds_single_file_history":
		gateActors = append(roles(args), args.str("verifier_client"))
	case strings.HasPrefix(op, "fault_mds_restart_during_"), op == "chaos_run_during_dfs" && workload == "dfs_rename_atomicity":
		// Each participant has an independent, owner-scoped gate outside FUSE.
		gateActors = actors(args)
		args["local_restart_gate"] = true
	}
	args["min_fault_seconds"] = a.number("min_fault_seconds", 0)
	for _, r := range actors(args) {
		f.opened[r] = true
	}
	child, cancel := context.WithCancel(ctx)
	exited := make(chan struct{})
	defer func() { cancel(); <-exited }()
	done := make(chan error, 1)
	var reply attributes
	go func() {
		defer close(exited)
		var err error
		if op == "kill_mds_during_metadata" || op == "kill_client_during_write" || op == "kill_isolated_cache_during_eviction_write" || op == "fault_path_loss_during_write" {
			reply, err = f.concurrentWorker(child, role, op, args, nil)
		} else {
			err = f.multi(child, workload, args, nil)
		}
		done <- err
	}()
	gateTimeout := 90
	if op == "fault_mds_restart_during_unlink_response_idempotency" {
		// The historical case prepares all victims before starting the restart timer.
		gateTimeout = args.number("timeout", 300)
	}
	gate := attributes{"barrier": token, "timeout": float64(gateTimeout)}
	for _, actor := range gateActors {
		if _, err := f.remote(child, actor, "wait_boundary", gate, nil); err != nil {
			return err
		}
	}
	delay := injectionDelay(a)
	select {
	case err := <-done:
		return errors.Join(err, fmt.Errorf("workload ended before injection"))
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
	}
	var err error
	start := time.Now()
	switch op {
	case "chaos_run_during_dfs":
		err = f.once(ctx, links[0], "", 3, a.number("timeout", 900), nil)
	case "chaos_inject_during_dfs":
		nested := a.obj("inject")
		err = f.inject(ctx, nested.str("alias"), links[0], "", "", nil)
		if err == nil {
			err = f.process(ctx, role, links[1])
		}
	case "kill_mds_during_metadata":
		if !f.j.Plan.mdsCrash() || role != "fs2" || len(links) != 1 || links[0] != f.j.Plan.Plan+"#"+f.j.Plan.Scene {
			return fmt.Errorf("invalid MDS stream target")
		}
		err = f.inject(ctx, "stream-mds", links[0], "", "", nil)
		if err == nil {
			err = f.status(ctx, "stream-mds", 0)
		}
	case "kill_client_during_write":
		err = f.process(ctx, role, links[0])
	case "kill_isolated_cache_during_eviction_write":
		err = f.process(ctx, "cache", links[0])
	case "fault_path_loss_during_write":
		info := f.fixtures["disk"]
		if a.str("target_kind") == "remote" {
			info = f.fixtures["cache"]
		}
		vars := "FAULT_ROOT=" + info.str("path_root") + ",FAULT_PATH=" + info.str("path")
		err = f.inject(ctx, "path", links[0], vars, "", nil)
		if err == nil {
			err = f.status(ctx, "path", 0)
		}
		if err == nil && stagePathLoss(a) {
			// Observe the hidden disk while the writer is still at its fsync
			// boundary. A fast release can otherwise pass without a DOWN sample.
			_, err = f.rpc(ctx, role, "verify_local_disk_cache_status", attributes{
				"expected_count": 2, "down_indexes": []int{a.number("cache_index", 0)},
				"timeout": a.number("fault_down_timeout", 15),
			}, nil)
		}
	default:
		err = f.restart(ctx, restart, links[0], afterStart)
	}
	if err != nil {
		return err
	}
	for _, actor := range gateActors {
		if _, err = f.remote(child, actor, "release_boundary", gate, nil); err != nil {
			return err
		}
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err = <-done:
			if err != nil {
				return err
			}
			if time.Since(start) < time.Duration(a.number("min_fault_seconds", 0))*time.Second {
				return fmt.Errorf("insufficient fault overlap")
			}
			if (op == "kill_client_during_write" || op == "kill_mds_during_metadata") && f.j.Plan.crashManifest() {
				return f.saveCrashManifest(reply)
			}
			if sha := reply.str("sha256"); sha != "" {
				f.checks[a.str("checksum_key")] = sha
				if op == "fault_path_loss_during_write" && stagePathLoss(a) {
					f.observations = attributes{"writer_sha256": sha}
				}
			}
			if op == "fault_path_loss_during_write" && (a.str("target_kind") == "remote" || stagePathLoss(a)) {
				return f.recover(ctx, "path")
			}
			return nil
		case <-time.After(time.Duration(a.number("sample_interval_s", 10)) * time.Second):
			if monitor := a.obj("monitor_chaos"); monitor != nil {
				if err = f.status(ctx, monitor.str("alias"), 0); err != nil {
					return err
				}
				for key, probe := range map[string]string{"monitor_absent": "verify_client_endpoint_connection", "monitor_present": "verify_client_any_endpoint_connection"} {
					if _, err = f.remote(child, role, probe, a.obj(key), nil); err != nil {
						return err
					}
				}
			}
		}
	}
}

func stagePathLoss(a attributes) bool {
	phase := a.str("phase")
	return a.str("target_kind") == "local" && (phase == "before_fsync" || phase == "after_fsync")
}
