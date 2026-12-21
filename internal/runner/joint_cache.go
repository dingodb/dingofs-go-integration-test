package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"maps"
	"time"
)

func jointCacheResource(g environment.GroupSpec) (cachegroup.Resource, bool) {
	if len(g.Clients) == 0 {
		return cachegroup.Resource{}, false
	}
	for _, r := range g.CacheResources {
		if r.Request.Mode == "isolated" {
			return r, true
		}
	}
	return cachegroup.Resource{}, false
}

type jointCacheContextKey struct{}

func bindJointCache(g environment.GroupSpec, name string) environment.GroupSpec {
	g.Profiles = maps.Clone(g.Profiles)
	for _, c := range g.Clients {
		if g.BorrowedPeer(c.Role) {
			continue
		}
		p := g.Profiles[c.Profile]
		p.CacheGroup = name
		g.Profiles[c.Profile] = p
	}
	return g
}
func (engine Engine) prepareJointCache(ctx context.Context, g environment.GroupSpec, o Options, output, runID string) (cachegroup.Controller, error) {
	resource, _ := jointCacheResource(g)
	factory := engine.CacheFactory
	if factory == nil {
		factory = func(ctx context.Context, o cachegroup.SessionOptions) (cachegroup.Controller, error) {
			s, e := cachegroup.NewSession(ctx, o)
			if s == nil {
				return nil, e
			}
			return s, e
		}
	}
	c, err := factory(ctx, cacheSessionOptions(g, resource, runID, g.Cases[0], output, o.Timeout))
	if err != nil {
		return c, err
	}
	if c == nil {
		return nil, fmt.Errorf("cache factory returned no session")
	}
	if c.Evidence().GroupName == "" {
		return c, fmt.Errorf("cache session has no group name")
	}
	expected := cachegroup.Expectation{OnlineCount: jointPtr(len(resource.Request.InitialOnline)), Members: map[string]cachegroup.MemberExpectation{}}
	for _, role := range resource.Request.InitialOnline {
		expected.Members[role] = cachegroup.MemberExpectation{Exists: jointPtr(true), InGroup: jointPtr(true), State: jointPtr(1)}
	}
	_, err = c.Wait(ctx, expected)
	return c, err
}
func jointPtr[T any](v T) *T { return &v }
func finishJointCache(controller cachegroup.Controller, g environment.GroupSpec, o Options, clientSafe bool, group *report.GroupResult, r *report.Report) {
	if controller == nil {
		return
	}
	started := time.Now()
	resource, _ := jointCacheResource(g)
	timeout := cacheSessionOptions(g, resource, "", "", "", o.Timeout).CleanupTimeout
	cleanup, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var err error
	if clientSafe {
		err = controller.Close(cleanup)
	} else {
		err = fmt.Errorf("client cleanup unverified; cache ownership retained for recovery")
		if retain, ok := controller.(interface{ RetainForRecovery(string) error }); ok {
			err = errors.Join(err, retain.RetainForRecovery(err.Error()))
		}
	}
	evidence := controller.Evidence()
	if evidence.Quarantined && err == nil {
		err = fmt.Errorf("cache session remains quarantined: %s", evidence.CleanupError)
	}
	if err != nil {
		evidence.Quarantined = true
		evidence.CleanupError = err.Error()
		r.CleanupErrors = append(r.CleanupErrors, err.Error())
		group.State = "Quarantined"
		group.Errors = append(group.Errors, err.Error())
	}
	for i := range r.Cases {
		r.Cases[i].CacheSession = &evidence
		if err != nil && r.Cases[i].Status != report.Skip {
			r.Cases[i].Status = report.Error
			r.Cases[i].Errors = append(r.Cases[i].Errors, "cache cleanup: "+err.Error())
		}
	}
	group.WallDuration += time.Since(started)
	// executeGroup has already appended its result when this deferred cleanup runs.
	for i := range r.Groups {
		if r.Groups[i].GroupID == group.GroupID {
			r.Groups[i] = *group
		}
	}
}
