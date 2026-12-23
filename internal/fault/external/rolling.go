package external

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"dingofs-test/internal/executor"
)

// The pinned rolling scenes use chaos-tool run. Their tasks stop and start
// service instances by ID and have no independent lifecycle precheck.
func (p Plan) rolling() bool {
	if p.ID == "TC-FAULT-INTEGRITY-013" {
		return p.integrity() && p.Scene == "metadata_rolling_mds_restart"
	}
	if p.Reference == nil {
		return false
	}
	var role string
	switch p.ID {
	case "TC-FAULT-EXTERNAL-CHAOS-010":
		role = "mds"
	case "TC-FAULT-EXTERNAL-CHAOS-011", "TC-FAULT-EXTERNAL-CHAOS-041":
		role = "coordinator"
	case "TC-FAULT-EXTERNAL-CHAOS-012", "TC-FAULT-EXTERNAL-CHAOS-042":
		role = "store"
	default:
		return false
	}
	return p.Reference.Bindings == "config/plans/dingofs/metadata_rolling_restart.yaml#metadata_rolling_"+role+"_restart"
}

func (e environment) checkMetadataRoles(ctx context.Context) error {
	ep := e.endpoint(e.Nodes[0].Host)
	ep.Helper = e.Dingo
	ssh, err := executor.SSHCommand(ep, "--internal-helper")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	args := append(ssh.Args[1:len(ssh.Args)-2], e.Dingo+" cluster status -sv")
	cmd := exec.CommandContext(ctx, ssh.Path, args...)
	cmd.Env = ssh.Env
	raw, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("env79 metadata status: %w", err)
	}
	return verifyMetadataRoles(string(raw))
}

func verifyMetadataRoles(raw string) error {
	want := map[string]bool{}
	for _, host := range []string{"dingo-sunxiao-1", "dingo-sunxiao-2", "dingo-sunxiao-3"} {
		for _, role := range []string{"coordinator", "store", "mds"} {
			want[host+"/"+role] = true
		}
	}
	cluster := ""
	ids := map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 4 && strings.Join(f[:3], " ") == "cluster name :" {
			cluster = f[3]
		}
		if len(f) < 2 || (f[1] != "coordinator" && f[1] != "store" && f[1] != "mds") {
			continue
		}
		if len(f) < 6 || !want[f[2]+"/"+f[1]] || ids[f[0]] || f[3] != "1/1" || f[5] != "Up" {
			return fmt.Errorf("unexpected or unhealthy env79 metadata instance")
		}
		ids[f[0]] = true
		delete(want, f[2]+"/"+f[1])
	}
	if cluster != "rocky-main" || len(want) != 0 {
		return fmt.Errorf("expected rocky-main with nine online metadata instances")
	}
	return nil
}
