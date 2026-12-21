package runner

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"dingofs-test/internal/report"
)

// InspectDevMounts uses the normal supervised identity probe without the
// cross-client write preflight, client startup or workload execution.
func InspectDevMounts(ctx context.Context, o Options, ports map[string]int) (mounts []InspectedMount, err error) {
	if o.DevTarget == nil || !o.DevTarget.Attached() {
		return nil, fmt.Errorf("expected borrowed mounts")
	}
	o.LockWaitSet, o.LockWait = true, 0
	o, err = defaults(o)
	if err != nil {
		return nil, err
	}
	cfg, err := configuration(o)
	if err != nil {
		return nil, err
	}
	if len(cfg.Groups) != 1 || cfg.Groups[0].Mode != "attached" {
		return nil, fmt.Errorf("expected one attached group")
	}
	output, err := filepath.Abs(cfg.OutputDir)
	if err != nil {
		return nil, err
	}
	o.Timeout = 30 * time.Second
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	lease, err := acquireEnvironment(ctx, cfg, o, ID(), "plan", "", nil)
	if err != nil {
		return nil, err
	}
	ctx, stopGuard := lease.Guard(ctx)
	defer stopGuard()
	defer func() {
		p := recover()
		closeErr := lease.Close(p == nil && !unsafeProbeError(err), "mount inspection interrupted or residual process requires verification")
		if p != nil {
			panic(p)
		}
		err = errors.Join(err, closeErr)
	}()
	g := cfg.Groups[0]
	ids, processes, err := probeAttachedGroup(ctx, o, g, output)
	if err != nil {
		return nil, err
	}
	for _, m := range attachedMountEvidence(g, ids, processes) {
		item := InspectedMount{AttachedMount: m}
		for _, c := range g.Clients {
			if c.Role == m.Role {
				item.AttachedCache = inspectAttachedCache(ctx, c.Host, ports[m.Role], m.Mount, m.Identity)
				break
			}
		}
		mounts = append(mounts, item)
	}
	return mounts, nil
}

type InspectedMount struct {
	report.AttachedMount
	AttachedCache
}
