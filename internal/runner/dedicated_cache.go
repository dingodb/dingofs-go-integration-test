package runner

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

// The lease lives inside one environment lock. Only the serial scheduler
// accesses it. Every client session is still independently prepared and closed.
type dedicatedLeaseKey struct{}
type dedicatedLease struct {
	controller     cachegroup.Controller
	handoff        []cachegroup.DiskUsageSnapshot
	owner          environment.GroupSpec
	safe, reusable bool
}

func validateSchedule(cfg environment.Config, o Options) error {
	if cfg.Schedule == "" {
		return nil
	}
	if o.Development != nil || o.FailedFrom != "" || o.ResumeTasks != nil || o.AutoRecover || o.Upgrade || cfg.PriorReport != nil {
		return fmt.Errorf("reviewed schedule requires a complete fresh run")
	}
	if cfg.Schedule == "ordinary" || cfg.Schedule == "global" {
		return nil
	}
	if cfg.Schedule != "dedicated" || cfg.GroupJobs != 1 || len(cfg.Groups) != 2 || cfg.Jobs != 1 {
		return fmt.Errorf("dedicated schedule requires two serial client sessions")
	}
	for i, g := range cfg.Groups {
		r, ok := jointCacheResource(g)
		if !ok || len(g.CacheResources) != 1 || r.Request.Scope != "group" || len(r.Request.Members) != 1 ||
			!slices.Equal(r.Request.Members, r.Request.InitialOnline) || r.Request.DiskLayout.Fixture || len(r.Request.DiskLayout.Directories) != 0 ||
			len(g.Clients) != 1 || len(g.Cases) != 1 || g.Cases[0] != []string{"cache.remote_read", "cache.remote_read_fill_false"}[i] ||
			!reflect.DeepEqual(g.CacheResources, cfg.Groups[0].CacheResources) || !slices.Equal(g.MDS, cfg.Groups[0].MDS) || g.Filesystem != cfg.Groups[0].Filesystem {
			return fmt.Errorf("incompatible dedicated cache topology or workflow")
		}
		p := g.Profiles[g.Clients[0].Profile]
		if p.Writeback || p.EnableCache || !p.EnableStage || p.CacheGroup == "" || p.FillGroupCache == nil || *p.FillGroupCache != (i == 0) {
			return fmt.Errorf("incompatible dedicated cache profile")
		}
	}
	return nil
}

func (l *dedicatedLease) prepare(ctx context.Context, engine Engine, g environment.GroupSpec, o Options, output, runID string) (cachegroup.Controller, error) {
	if l == nil {
		return engine.prepareJointCache(ctx, g, o, output, runID)
	}
	if l.owner.ID == "" {
		if g.Cases[0] != "cache.remote_read" {
			return nil, fmt.Errorf("dedicated predecessor did not start")
		}
		l.owner = g
		var err error
		l.controller, err = engine.prepareJointCache(ctx, g, o, output, runID)
		return l.controller, err
	}
	if !l.reusable {
		return nil, fmt.Errorf("dedicated predecessor did not pass and release clients")
	}
	l.reusable = false
	r, _ := jointCacheResource(g)
	role := r.Request.InitialOnline[0]
	u, ok := l.controller.(cachegroup.UsageController)
	if !ok {
		return nil, fmt.Errorf("dedicated member lacks usage evidence")
	}
	if _, err := u.Wait(ctx, cachegroup.Expectation{OnlineCount: jointPtr(1), Members: map[string]cachegroup.MemberExpectation{role: {Exists: jointPtr(true), InGroup: jointPtr(true), State: jointPtr(1)}}}); err != nil {
		return nil, err
	}
	a, err := u.DiskUsage(ctx, role)
	if err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(time.Second):
	}
	b, err := u.DiskUsage(ctx, role)
	if err != nil {
		return nil, err
	}
	l.handoff = []cachegroup.DiskUsageSnapshot{a, b}
	if err = verifyQuietMember(u.Evidence(), a, b); err != nil {
		return nil, err
	}
	return l.controller, nil
}

func verifyQuietMember(e cachegroup.SessionEvidence, a, b cachegroup.DiskUsageSnapshot) error {
	if e.Quarantined || e.CleanupError != "" || len(e.Resources) != 1 || !b.QuietSince(a) ||
		a.SessionID != e.SessionID || a.GroupName != e.GroupName || a.MemberID != e.Resources[0].MemberID || a.StartToken != e.Resources[0].StartToken {
		return fmt.Errorf("dedicated cache identity changed or usage not quiet")
	}
	return nil
}

func (l *dedicatedLease) releaseClient(safe bool, group report.GroupResult, r report.Report) {
	l.safe = l.safe && safe
	n := group.ClientLifecycle
	released := n != nil && n.Started == 1 && n.Released == 1 && n.ReadyMounts == 1 && n.ReleasedMounts == 1
	l.reusable = l.safe && released && group.State == "Closed" && len(r.Cases) == 1 && r.Cases[0].Status == report.Pass &&
		len(group.Errors)+len(r.Errors)+len(r.CleanupErrors) == 0 && environmentReusable(r)
}

// The first session owns cleanup even when the second was never dispatched.
// Publish the final evidence to both reports only after the lease is closed.
func (l *dedicatedLease) finish(o Options, outcomes []groupOutcome) {
	if l == nil || l.controller == nil {
		return
	}
	first := &outcomes[0].Report
	group := first.Groups[0]
	finishJointCache(l.controller, l.owner, o, l.safe, &group, first)
	for i := range outcomes[1].Report.Cases {
		c := &outcomes[1].Report.Cases[i]
		c.CacheSession = first.Cases[0].CacheSession
		c.CacheUsage = append(c.CacheUsage, l.handoff...)
		if c.CacheSession.Quarantined && c.Status != report.Skip {
			c.Status = report.Error
			c.Errors = append(c.Errors, "cache cleanup: "+c.CacheSession.CleanupError)
		}
	}
}
