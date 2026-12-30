package external

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"dingofs-test/internal/executor"
)

//go:embed workflow_host.py
var hostDriver []byte

//go:embed workflow_io.py
var ioDriver []byte

//go:embed workflow_switch.py
var switchDriver []byte

func (f *flow) ssh(ctx context.Context, role, op string, args, verify attributes) (attributes, error) {
	if role != "fs1" && role != "fs2" && role != "fs3" {
		return nil, fmt.Errorf("unknown client %s", role)
	}
	e := f.c.env
	n := e.Nodes[role[2]-'1']
	ep := e.endpoint(n.Host)
	ssh, err := executor.SSHCommand(ep, "--internal-helper")
	if err != nil {
		return nil, err
	}
	if op == "cleanup_isolated_cache_members" {
		// Offline propagation and verified removal have separate wait budgets.
		args = maps.Clone(args)
		if args == nil {
			args = attributes{}
		}
		args["timeout"] = float64(max(300, args.number("timeout", 0)))
	}
	request := attributes{"id": f.j.Plan.ID, "run": f.c.run, "role": role, "op": op, "params": args, "verify": verify, "fs": f.j.Plan.Filesystem, "nodes": e.Nodes, "client_binary": e.ClientBinary, "client_config": e.ClientConfig, "cache_group": e.CacheGroup, "dingo": e.Dingo, "launcher": e.Launcher}
	request["restoring"] = f.restoring
	duration := args.number("timeout", 600)
	if op == "verify_local_disk_cache_status" && args["down_indexes"] == nil &&
		(f.j.Plan.ID == "TC-FAULT-CLIENT-CACHE-002" || f.j.Plan.ID == "TC-FAULT-CLIENT-CACHE-003") {
		// Disk recovery and background upload each have a full wait window.
		duration = 2 * args.number("timeout", 120)
		request["budget"] = duration
	}
	data, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	bounded, stop := context.WithTimeout(ctx, time.Duration(duration+45)*time.Second)
	defer stop()
	// Insert SSH options before the destination, including for sshpass.
	end := len(ssh.Args) - 3
	argv := append(ssh.Args[1:end:end], "-o", "ServerAliveInterval=10", "-o", "ServerAliveCountMax=6", ssh.Args[end], "/usr/bin/python3", "-")
	cmd := exec.CommandContext(bounded, ssh.Path, argv...)
	cmd.Env = ssh.Env
	cmd.WaitDelay = 3 * time.Second
	var probe []byte
	if strings.HasPrefix(op, "mds_switch_") {
		probe = switchDriver
	} else if f.j.Plan.writebackCrash() {
		probe = writebackDriver
	} else if f.j.Plan.crashManifest() {
		probe = crashDriver
	}
	cmd.Stdin = bytes.NewReader(bytes.Join([][]byte{hostDriver, ioDriver, probe, []byte("entry(" + strconv.Quote(string(data)) + ")")}, []byte("\n")))
	if op == "archive_stage" {
		return f.receiveStage(cmd, args.str("expected"))
	}
	raw, err := cmd.Output()
	if err != nil && bounded.Err() != nil {
		return nil, fmt.Errorf("%s %s remote execution: %w (%v)", role, op, bounded.Err(), err)
	}
	if err != nil {
		return nil, fmt.Errorf("%s %s remote execution: %w", role, op, err)
	}
	var result attributes
	if json.Unmarshal(raw, &result) != nil || result["ok"] != true {
		return result, fmt.Errorf("%s %s: %s", role, op, result.str("error"))
	}
	f.observeStart(role, op, result)
	return result, nil
}

func roles(a attributes) []string {
	if list, ok := a["clients"].([]any); ok {
		out := []string{}
		for _, r := range list {
			out = append(out, fmt.Sprint(r))
		}
		return out
	}
	if r := a.str("client"); r != "" {
		return []string{r}
	}
	return []string{"fs1"}
}
func (f *flow) rpc(ctx context.Context, r, op string, a, v attributes) (attributes, error) {
	f.opened[r] = true
	return f.remote(ctx, r, op, a, v)
}
func (f *flow) restoreManaged(ctx context.Context, alias string) error {
	role, op := alias, "restart"
	if alias == "cache" {
		role = "fs1"
		op = "restart_cache"
	}
	res, err := f.rpc(ctx, role, op, nil, nil)
	if err == nil {
		if alias == "cache" {
			res["stopped"] = true
		}
		f.fixtures[alias] = res
	}
	return err
}
func (f *flow) process(ctx context.Context, role, binding string) error {
	info := f.fixtures[role]
	if info == nil {
		return fmt.Errorf("missing managed process %s", role)
	}
	target, alias := "managed_client", role
	if role == "cache" {
		target = "managed_cache"
	}
	if strings.HasSuffix(binding, "#disconnect_alias") {
		alias = "socket"
	}
	if err := f.inject(ctx, alias, binding, "", target, info.obj("target")); err != nil {
		return err
	}
	if err := f.status(ctx, alias, 0); err != nil {
		return err
	}
	if alias == "socket" {
		return f.recover(ctx, alias)
	}
	return nil
}
func (f *flow) nativeVars(a attributes) string {
	vars := a.obj("vars")
	if vars.str("CACHE_MEMBER_ID") != "" {
		return "CACHE_MEMBER_ID=" + f.fixtures["cache"].obj("target").str("memberid")
	}
	if vars.str("DISK_PATH") != "" {
		d := f.fixtures["disk"]
		val := "DISK_PATH=" + d.str("mount") + ",ALLOWED_ROOT=" + d.str("root")
		if vars.str("DM_NAME") != "" {
			val += ",DM_NAME=" + d.str("dm")
		}
		return val
	}
	return ""
}
func (f *flow) restoreSet(ctx context.Context, prefix string) error {
	for i := len(f.j.Actions) - 1; i >= 0; i-- {
		a := f.j.Actions[i]
		if strings.HasPrefix(a.Alias, prefix) && f.active[a.Alias] != nil {
			if err := f.recover(ctx, a.Alias); err != nil {
				return err
			}
		}
	}
	return nil
}
func (f *flow) step(ctx context.Context, s instruction) error {
	s.Parameter = maps.Clone(s.Parameter)
	op, a, v := s.Operation, s.Parameter, s.Verify
	role := roles(a)[0]
	alias := a.str("alias")
	links := injectionSteps(s)
	switch op {
	case "prepare_writeback", "capture_writeback", "wait_writeback_progress", "capture_replay_remainder", "verify_writeback_replay", "verify_writeback_file":
		return f.writebackProbe(ctx, role, op, a)
	case "kill_mds_during_metadata":
		bounded, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		return f.concurrent(bounded, s)
	case "verify_crash_manifest":
		return f.verifyCrashManifest(ctx, role)
	case "mds_switch_prepare", "mds_switch_route", "mds_switch_active", "mds_switch_verify":
		return f.switchProbe(ctx, role, op, a)
	case rebalanceOp:
		return f.rebalance(ctx, a)
	case "chaos_precheck":
		tool, err := f.toolFor(links[0])
		if err != nil {
			return err
		}
		tool.variables = f.nativeVars(a)
		return tool.precheck(ctx)
	case "chaos_inject":
		return f.inject(ctx, alias, links[0], f.nativeVars(a), "", nil)
	case "chaos_status":
		return f.status(ctx, alias, v.number("min_hits", 0))
	case "chaos_recover":
		return f.recover(ctx, alias)
	case "stop_cache":
		alias = "shrink-" + a.str("cache")
		if err := f.inject(ctx, alias, links[0], "", "", nil); err != nil {
			return err
		}
		return f.status(ctx, alias, 0)
	case "restore_cache_cluster":
		if err := f.restoreSet(ctx, "shrink-"); err != nil {
			return err
		}
	case "set_cache_weight":
		alias = "weight-" + a.str("cache")
		if f.active[alias] != nil {
			if err := f.recover(ctx, alias); err != nil {
				return err
			}
		}
		res, err := f.rpc(ctx, "fs1", "weight", a, nil)
		if err != nil {
			return err
		}
		if res.str("weight") == a.str("weight") {
			return nil
		}
		if err = f.inject(ctx, alias, links[0], "CACHE_WEIGHT="+a.str("weight"), "", nil); err != nil {
			return err
		}
		return f.status(ctx, alias, 0)
	case "mount_client", "mount_clients", "start_isolated_cache":
		for _, r := range roles(a) {
			name := r
			if op == "start_isolated_cache" {
				name = "cache"
			}
			if f.active[name] != nil {
				if err := f.restoreManaged(ctx, name); err != nil {
					return err
				}
				if err := f.recover(ctx, name); err != nil {
					return err
				}
				continue
			}
			res, err := f.rpc(ctx, r, op, a, v)
			if err != nil {
				return err
			}
			f.fixtures[name] = res
		}
		return nil
	case "stop_isolated_cache":
		binding := dingofsPlans + "managed_cache.yaml#managed_cache_sigterm"
		if f.fixtures["cache"] != nil && f.fixtures["cache"]["stopped"] == nil {
			for _, b := range f.j.Plan.Workflow.Bindings {
				if b == binding {
					if err := f.process(ctx, "cache", binding); err != nil {
						return err
					}
					f.fixtures["cache"]["stopped"] = true
					return nil
				}
			}
		}
	case "stop_and_umount_clients", "verify_clients", "verify_thp_mode":
		list := roles(a)
		if op == "verify_thp_mode" {
			list = []string{"fs1", "fs2", "fs3"}
		}
		for _, r := range list {
			if _, err := f.rpc(ctx, r, op, a, v); err != nil {
				return err
			}
		}
		return nil
	case "setup_test_disk":
		res, err := f.rpc(ctx, role, op, a, v)
		f.fixtures["disk"] = res
		return err
	case "cleanup_test_disk":
		if f.active["path"] != nil {
			if err := f.recover(ctx, "path"); err != nil {
				return err
			}
		}
	case "kill_client", "disconnect_client_endpoint_connection":
		return f.process(ctx, role, links[0])
	case "restart_mds":
		return f.restart(ctx, a, links[0], nil)
	case "wait_mds_available", "wait_metadata_cluster_ready", "restore_mds_cluster":
		return f.waitRoles(ctx, a)
	case "chaos_metadata_operation_recovers":
		return f.pending(ctx, s)
	case "chaos_run_during_dfs", "chaos_inject_during_dfs", "dur_mds_single_file_history",
		"fault_path_loss_during_write", "kill_client_during_write", "kill_isolated_cache_during_eviction_write":
		return f.concurrent(ctx, s)
	case "fault_corrupt_local_cache_read":
		target, err := f.rpc(ctx, role, "locate_cache_block", a, nil)
		if err != nil {
			return err
		}
		delete(target, "ok")
		if err := f.inject(ctx, "block", links[0], "", "managed_block", target); err != nil {
			return err
		}
		if err := f.status(ctx, "block", 0); err != nil {
			return err
		}
		return errors.Join(f.io(ctx, role, op, a, v), f.recover(ctx, "block"))
	case "clear_remote_cache_via_api":
		r, err := f.rpc(ctx, role, op, a, v)
		if err != nil {
			return err
		}
		f.j.WeightBaseline = r.obj("before")
		if len(f.j.WeightBaseline) != 3 {
			return fmt.Errorf("incomplete weight baseline")
		}
		return nil
	case "verify_cache_weight_ratio":
		a["before"] = f.j.WeightBaseline
	case "capture_cache_usage":
		r, err := f.rpc(ctx, role, op, a, v)
		if err != nil {
			return err
		}
		f.fixtures["snapshot-"+a.str("snapshot")] = r
		return nil
	case "verify_cache_usage_delta":
		a["baseline"] = f.fixtures["snapshot-"+a.str("before")]
	}
	if strings.HasPrefix(op, "fault_mds_restart_during_") {
		return f.concurrent(ctx, s)
	}
	if strings.HasPrefix(op, "dfs_") || op == "s3_fsync_failure_visibility_before_close" {
		for _, r := range actors(a) {
			f.opened[r] = true
		}
		if op == "dfs_kill9_namespace_recovery" {
			return f.namespaceRecovery(ctx, role, a, v)
		}
		return f.multi(ctx, op, a, v)
	}
	return f.io(ctx, role, op, a, v)
}

// Keep the original manifest probe and its synchronization files outside
// the directory whose exact entry set is compared across SIGKILL.
func (f *flow) namespaceRecovery(ctx context.Context, role string, a, v attributes) error {
	phase := a.str("phase")
	if (phase != "prepare" && phase != "verify") || a.str("scenario_root") == "" {
		return errors.New("invalid namespace recovery phase or root")
	}
	probe := attributes{"client": role, "scenario_root": a.str("scenario_root") + "/durability",
		"action": phase, "seed": float64(20260810), "payload_size": float64(32768), "timeout": a["timeout"]}
	if err := f.multi(ctx, "dfs_kill9_namespace_recovery", a, v); err != nil {
		return err
	}
	return f.io(ctx, role, "dur_dir_fsync_boundary", probe, nil)
}

// The verifier may run on a different host. Keep the pre-fault identities
// in the controller, outside the filesystem under test.
func (f *flow) directoryEvidence(a, res attributes) error {
	key := "dur_dir_fsync_boundary/" + a.str("scenario_root")
	digest := res.str("directory_digest")
	if len(digest) != 64 {
		return fmt.Errorf("missing directory identity evidence %s", key)
	}
	switch a.str("action") {
	case "prepare":
		f.checks[key] = digest
	case "verify":
		if f.checks[key] == "" || f.checks[key] != digest {
			return fmt.Errorf("directory identity mismatch %s: expected %q got %q", key, f.checks[key], digest)
		}
	default:
		return fmt.Errorf("invalid directory action")
	}
	return nil
}

func (f *flow) io(ctx context.Context, r, op string, a, v attributes) error {
	key := a.str("checksum_key")
	if key == "" {
		key = a.str("filename")
	}
	if a != nil {
		if digest := f.checks[key]; digest != "" {
			a["expected"] = digest
		}
	}
	res, err := f.rpc(ctx, r, op, a, v)
	if err != nil {
		return err
	}
	if op == "dur_dir_fsync_boundary" {
		if f.observations == nil {
			f.observations = attributes{}
		}
		evidence := attributes{"action": a.str("action"), "directory_digest": res.str("directory_digest")}
		if fields := res.obj("directory_attributes"); len(fields) > 0 {
			evidence["directory_attributes"] = fields
		}
		f.observations[r] = evidence
		if err := f.directoryEvidence(a, res); err != nil || a.str("action") != "verify" {
			return err
		}
		next := maps.Clone(a)
		next["action"] = "reextend"
		next["baseline"] = res.str("directory_digest")
		extended, err := f.rpc(ctx, r, op, next, v)
		if err != nil {
			return err
		}
		evidence["zero_tail"] = extended["zero_tail"] == true
		if extended["zero_tail"] != true {
			return errors.New("missing recovered truncate zero-tail evidence")
		}
		return nil
	}
	if (op == "dd_read_with_verify" || op == "dd_write_with_verify" || op == "fault_corrupt_local_cache_read") && (len(res.str("sha256")) != 64 || res.number("size", 0) <= 0) {
		return fmt.Errorf("missing checksum evidence %s", key)
	}
	if (op == "verify_cache_weight_ratio" || op == "verify_cache_usage_delta") && f.j.WeightBaseline != nil {
		f.j.WeightGrowth = res.obj("growth")
		if len(f.j.WeightGrowth) < 3 {
			return fmt.Errorf("incomplete weight evidence")
		}
	}
	if op == "s3_io_verify_error_or_valid_data" {
		if res.number("errno", 0) > 0 {
			return nil
		}
		size := int64(res.number("size", -1))
		digest := res.str("sha256")
		if len(digest) != 64 || size < 0 || f.writeSizes[key] <= 0 || len(f.checks[key]) != 64 {
			return fmt.Errorf("missing verified S3 read evidence")
		}
		f.j.Reads = append(f.j.Reads, readCheck{key, f.checks[key], digest, f.writeSizes[key], size})
		if digest != f.checks[key] || size != f.writeSizes[key] {
			probe, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			return errors.Join(fmt.Errorf("silent corruption: GET returned %d/%d bytes with mismatched digest", size, f.writeSizes[key]), f.status(probe, a.str("chaos_alias"), a.number("min_hits", 1)))
		}
		return nil
	}
	if sha := res.str("sha256"); sha != "" {
		if op == "dd_read_with_verify" || op == "fault_corrupt_local_cache_read" {
			f.j.Reads = append(f.j.Reads, readCheck{key, f.checks[key], sha, int64(res.number("size", 0)), int64(res.number("size", 0))})
			if sha != f.checks[key] {
				return fmt.Errorf("checksum mismatch %s", key)
			}
		} else {
			if f.writeSizes == nil {
				f.writeSizes = map[string]int64{}
			}
			f.writeSizes[key] = int64(res.number("size", 0))
			f.checks[key] = sha
		}
	}
	return nil
}
func (f *flow) restart(ctx context.Context, a attributes, binding string, afterStart func() error) error {
	name := a.str("mds")
	if name == "" {
		name = "mds2"
	}
	if name != "mds1" && name != "mds2" && name != "mds3" {
		return fmt.Errorf("unexpected MDS selector")
	}
	return f.once(ctx, binding, "MDS_TARGET_HOST=dingo-sunxiao-"+name[3:], 1, 600, afterStart)
}
func (f *flow) waitRoles(ctx context.Context, a attributes) error {
	wait, stop := context.WithTimeout(ctx, time.Duration(a.number("timeout", 180))*time.Second)
	defer stop()
	consecutive := 0
	for {
		if err := f.c.env.checkMetadataRoles(wait); err == nil {
			consecutive++
		} else {
			consecutive = 0
		}
		if consecutive >= a.number("consecutive_successes", 1) {
			return nil
		}
		select {
		case <-wait.Done():
			return wait.Err()
		case <-time.After(time.Duration(a.number("interval", 3)) * time.Second):
		}
	}
}
