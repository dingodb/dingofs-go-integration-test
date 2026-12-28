package external

import (
	"context"
	"dingofs-test/internal/executor"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

//go:embed probe_cleanup.py
var probeCleanup string

func (j *journal) trackProbe() bool {
	return os.Getenv("DINGOFS_FAULT_VERIFY_RECOVERY") == "1" && (j.Plan.ID == "TC-FAULT-EXTERNAL-CHAOS-015" || j.Plan.ID == "TC-FAULT-EXTERNAL-CHAOS-016")
}

func (w *workload) inspectProbe(ctx context.Context, phase string, pinned []uint64) error {
	j := w.record
	if len(j.Reads) != 1 || j.Reads[0].Name != "baseline" || j.Reads[0].ExpectedSHA256 != j.Reads[0].SHA256 {
		return fmt.Errorf("missing baseline proof")
	}
	g := j.Plan.group(j.OwnerRunID, j.dir)
	resources := w.session.Resources()
	if len(resources) != 2 {
		return fmt.Errorf("missing probe mounts")
	}
	var first string
	for i, r := range resources {
		if phase == "remove" && i > 0 {
			break
		}
		ep := executor.RemoteEndpoint{Host: r.Host, IdentityFile: g.Clients[i].SSHIdentityFile, KnownHostsFile: g.Clients[i].SSHKnownHostsFile}
		ssh, err := executor.SSHCommand(ep, "--internal-helper")
		if err != nil {
			return err
		}
		end := len(ssh.Args) - 3
		args := append(ssh.Args[1:end:end], ssh.Args[end], "/usr/bin/python3", "-")
		cmd := exec.CommandContext(ctx, ssh.Path, args...)
		cmd.Env = ssh.Env
		cmd.WaitDelay = 2 * time.Second
		data, err := json.Marshal([]any{r.Path, r.MountID, j.OwnerRunID, j.Reads[0].SHA256, phase, pinned})
		if err != nil {
			return err
		}
		cmd.Stdin = strings.NewReader(probeCleanup + "\ninspect(*json.loads(" + fmt.Sprintf("%q", string(data)) + "))\n")
		raw, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("probe %s client %d: %w", phase, i, err)
		}
		if i > 0 && first != string(raw) {
			return fmt.Errorf("probe identity differs across clients")
		}
		first = string(raw)
	}
	var ids []uint64
	count := 3
	if phase == "inspect" || phase == "remove" {
		count++
	}
	if json.Unmarshal([]byte(first), &ids) != nil || len(ids) != count {
		return fmt.Errorf("invalid probe identity")
	}
	if j.ProbeIdentity == nil {
		j.ProbeIdentity = map[string][]uint64{}
	}
	j.ProbeIdentity[phase] = ids
	return j.save()
}

func (w *workload) cleanupRejectedCreate(ctx context.Context) error {
	j := w.record
	if !j.trackProbe() || len(j.ProbeIdentity["before"]) != 3 || len(j.Events) < 4 {
		return nil
	}
	last := j.Events[len(j.Events)-4:]
	if last[0].Phase != "workload" || last[0].Action != "result" || last[0].Error != "write and fsync active: file exists" || last[2].Phase != "recover" || last[2].Action != "result" || last[2].Error != "" || j.ExecutionID == "" {
		return nil
	}
	if err := w.inspectProbe(ctx, "inspect", j.ProbeIdentity["before"]); err != nil {
		return err
	}
	if err := w.inspectProbe(ctx, "remove", j.ProbeIdentity["inspect"]); err != nil {
		return err
	}
	return w.inspectProbe(ctx, "absent", j.ProbeIdentity["before"])
}
