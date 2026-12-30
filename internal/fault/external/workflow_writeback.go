package external

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
)

//go:embed workflow_writeback.py
var writebackDriver []byte

const writebackHold = "writeback stage or replay requires review"

func (c Case) writebackCrash() bool {
	return c.ID == cases.CrashWritebackID || c.ID == cases.CrashReplayID
}

func writebackSteps(cold map[string]any, twice bool) []instruction {
	// Match local-writeback-backlog. The managed restart reuses client.conf
	// (and client-data), while fs2 starts with no local or shared data cache.
	opts := maps.Clone(cold)
	maps.Copy(opts, map[string]any{
		"--enable_cache": true, "--enable_stage": true, "--cache_store": "disk",
		"--vfs_data_writeback": true, "--vfs_data_writeback_suffix": "",
		"--io_bandwidth_write_mb": 1, "--shards": 1, "--upload_stage_max_inflights": 1,
		"--block_access_logging": true,
	})
	writer := attributes{"client": "fs1"}
	pair := []any{"fs1", "fs2"}
	steps := []instruction{
		{Operation: "mount_client", Parameter: attributes{"client": "fs1", "override_args": opts}},
		{Operation: "prepare_writeback", Parameter: writer},
		{Operation: "kill_client", Parameter: writer},
		{Operation: "verify_client_exited", Parameter: writer},
		{Operation: "capture_writeback", Parameter: writer},
		{Operation: "stop_and_umount", Parameter: writer},
	}
	if twice {
		// Restart the writer alone. The cold reader only mounts after both crashes.
		steps = append(steps,
			instruction{Operation: "mount_client", Parameter: writer},
			instruction{Operation: "wait_writeback_progress", Parameter: attributes{"client": "fs1", "timeout": float64(60)}},
			instruction{Operation: "kill_client", Parameter: writer},
			instruction{Operation: "verify_client_exited", Parameter: writer},
			instruction{Operation: "capture_replay_remainder", Parameter: writer},
			instruction{Operation: "stop_and_umount", Parameter: writer})
	}
	return append(steps, []instruction{
		{Operation: "mount_clients", Parameter: attributes{"clients": pair, "override_args": cold}},
		{Operation: "verify_writeback_replay", Parameter: attributes{"client": "fs1", "timeout": float64(120)}},
		{Operation: "verify_writeback_file", Parameter: attributes{"client": "fs2"}},
		{Operation: "verify_writeback_file", Parameter: writer},
		{Operation: "stop_and_umount_clients", Parameter: attributes{"clients": pair}},
	}...)
}

func (f *flow) writebackProbe(ctx context.Context, role, op string, a attributes) error {
	if !f.j.Plan.writebackCrash() || !f.j.Plan.crashManifest() {
		return fmt.Errorf("unexpected writeback workflow")
	}
	if op == "prepare_writeback" {
		f.writebackStarted = true
	} else {
		if f.crashEvidence == nil {
			return fmt.Errorf("missing writeback evidence")
		}
		a["manifest"] = f.crashEvidence
	}
	res, err := f.rpc(ctx, role, op, a, nil)
	if err != nil {
		return err
	}
	m := res.obj("manifest")
	if m.str("run") != f.c.run || m.str("case") != f.j.Plan.ID || len(m.str("sha256")) != 64 {
		return fmt.Errorf("invalid writeback evidence on %s", role)
	}
	// A success acknowledgement alone must not authorize the next step.
	// Evidence may grow across phases, but previously saved fields are immutable.
	for key, prior := range f.crashEvidence {
		if !reflect.DeepEqual(m[key], prior) {
			return fmt.Errorf("writeback evidence changed on %s: %s", role, key)
		}
	}
	before, _ := m["before"].([]any)
	if len(before) == 0 || m.number("length", 0) != 16<<20 || m.number("writer_pid", 0) < 2 {
		return fmt.Errorf("missing writeback backlog")
	}
	if op != "prepare_writeback" && len(m.obj("retained")) == 0 {
		return fmt.Errorf("missing retained stage blocks")
	}
	remaining := m.obj("retained")
	if f.j.Plan.ID == cases.CrashReplayID {
		if op == "prepare_writeback" && len(before) < 2 {
			return fmt.Errorf("insufficient blocks for interrupted replay")
		}
		if op == "wait_writeback_progress" {
			completed, _ := m["progress_uploaded"].([]any)
			pending, _ := m["progress_pending"].([]any)
			target := f.fixtures[role].obj("target")
			if len(completed) == 0 || len(pending) == 0 || m.number("replay_pid", 0) == m.number("writer_pid", 0) ||
				m.number("replay_pid", 0) != target.number("pid", -1) || m.number("replay_start", 0) != target.number("start_ticks", -1) {
				return fmt.Errorf("missing replay progress before second crash")
			}
		}
		if op == "capture_replay_remainder" || op == "verify_writeback_replay" || op == "verify_writeback_file" {
			remaining = m.obj("second_retained")
			completed, _ := m["first_completed"].([]any)
			unaccounted := maps.Clone(m.obj("retained"))
			for key, digest := range remaining {
				if unaccounted[key] != digest {
					return fmt.Errorf("retained block changed: %s", key)
				}
				delete(unaccounted, key)
			}
			if len(remaining) == 0 || len(completed) == 0 || len(completed) != len(unaccounted) {
				return fmt.Errorf("incomplete second handoff")
			}
			for _, key := range completed {
				delete(unaccounted, fmt.Sprint(key))
			}
			if len(unaccounted) != 0 {
				return fmt.Errorf("unaccounted stage blocks")
			}
		}
	}
	if op == "verify_writeback_replay" || op == "verify_writeback_file" {
		uploaded, _ := m["uploaded"].([]any)
		missing := maps.Clone(remaining)
		for _, key := range uploaded {
			delete(missing, fmt.Sprint(key))
		}
		if len(missing) != 0 || len(uploaded) != len(remaining) || m.number("pending", -1) != 0 {
			return fmt.Errorf("incomplete writeback replay")
		}
	}
	f.observations = res
	if op == "verify_writeback_file" {
		if res.str("digest") != m.str("sha256") || res.str("client") != role {
			return fmt.Errorf("invalid writeback read on %s", role)
		}
		return nil
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := report.AtomicWrite(f.j.dir, "writeback-manifest.json", data); err != nil {
		return err
	}
	f.crashEvidence = m
	return nil
}
