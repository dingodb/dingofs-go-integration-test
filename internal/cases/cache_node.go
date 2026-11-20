package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"errors"
	"fmt"
)

func cacheValue[T any](v T) *T { return &v }
func cacheWait(ctx context.Context, c *CaseContext, key string, w cachegroup.Expectation) error {
	_, err := c.CacheControl.Wait(ctx, w)
	if err == nil {
		return c.Checks.Bool(key, true, true)
	}
	var assertion *cachegroup.StateAssertionError
	if errors.As(err, &assertion) {
		return errors.Join(err, c.Checks.Bool(key, true, false))
	}
	return err
}
func cacheInitial(ctx context.Context, c *CaseContext) error {
	if c == nil || c.CacheControl == nil || c.Checks == nil {
		return fmt.Errorf("cache member controller and checks required")
	}
	return cacheWait(ctx, c, "initial-empty", cachegroup.Expectation{Count: cacheValue(0)})
}
func cacheOnline(ctx context.Context, c *CaseContext, key string, roles ...string) error {
	w := cachegroup.Expectation{Count: cacheValue(len(roles)), OnlineCount: cacheValue(len(roles)), Members: map[string]cachegroup.MemberExpectation{}}
	for _, r := range roles {
		w.Members[r] = cachegroup.MemberExpectation{Exists: cacheValue(true), InGroup: cacheValue(true), State: cacheValue(1)}
	}
	return cacheWait(ctx, c, key, w)
}
func cacheStart(ctx context.Context, c *CaseContext, roles ...string) error {
	for _, r := range roles {
		if err := c.CacheControl.Start(ctx, r); err != nil {
			return fmt.Errorf("start %s: %w", r, err)
		}
	}
	return nil
}
func cacheSingle(ctx context.Context, c *CaseContext) error {
	if err := cacheInitial(ctx, c); err != nil {
		return err
	}
	if err := cacheStart(ctx, c, "member1"); err != nil {
		return err
	}
	return cacheOnline(ctx, c, "initial-online", "member1")
}
func CacheNodeStartConf(ctx context.Context, c *CaseContext) error { return cacheSingle(ctx, c) }
func CacheNodeMemberList(ctx context.Context, c *CaseContext) error {
	if err := cacheInitial(ctx, c); err != nil {
		return err
	}
	if err := cacheStart(ctx, c, "member1", "member2"); err != nil {
		return err
	}
	if err := cacheOnline(ctx, c, "two-online", "member1", "member2"); err != nil {
		return err
	}
	if err := cacheStart(ctx, c, "member3"); err != nil {
		return err
	}
	return cacheOnline(ctx, c, "three-online", "member1", "member2", "member3")
}
func CacheNodeMemberWeight(ctx context.Context, c *CaseContext) error {
	if err := cacheSingle(ctx, c); err != nil {
		return err
	}
	s, err := c.CacheControl.Observe(ctx, true)
	if err != nil {
		return err
	}
	id := ""
	for _, r := range c.CacheControl.Evidence().Resources {
		if r.Role == "member1" {
			id = r.MemberID
		}
	}
	var original *float64
	for _, m := range s.Members {
		if m.ID == id {
			original = cacheValue(m.Weight)
		}
	}
	if original == nil {
		return fmt.Errorf("member1 original weight missing")
	}
	for _, v := range []struct {
		key    string
		weight float64
	}{{"weight-50", 50}, {"weight-200", 200}, {"weight-restored", *original}} {
		if err := c.CacheControl.SetWeight(ctx, "member1", v.weight); err != nil {
			return err
		}
		if err := cacheWait(ctx, c, v.key, cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{"member1": {InGroup: cacheValue(true), State: cacheValue(1), Weight: cacheValue(v.weight)}}}); err != nil {
			return err
		}
	}
	return nil
}
func cacheUnlockOffline(ctx context.Context, c *CaseContext, role string) error {
	if err := cacheWait(ctx, c, "offline", cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{role: {Exists: cacheValue(true), State: cacheValue(3)}}}); err != nil {
		return err
	}
	if err := c.CacheControl.Unlock(ctx, role); err != nil {
		return err
	}
	return cacheWait(ctx, c, "unlocked", cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{role: {Exists: cacheValue(true), Locked: cacheValue(false)}}})
}
func CacheNodeMemberUnlock(ctx context.Context, c *CaseContext) error {
	if err := cacheSingle(ctx, c); err != nil {
		return err
	}
	if err := cacheWait(ctx, c, "initial-locked", cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{"member1": {Locked: cacheValue(true)}}}); err != nil {
		return err
	}
	if err := c.CacheControl.Kill(ctx, "member1"); err != nil {
		return err
	}
	if err := cacheUnlockOffline(ctx, c, "member1"); err != nil {
		return err
	}
	if err := cacheStart(ctx, c, "member1"); err != nil {
		return err
	}
	return cacheOnline(ctx, c, "restarted-online", "member1")
}
func CacheNodeMemberLeave(ctx context.Context, c *CaseContext) error {
	if err := cacheInitial(ctx, c); err != nil {
		return err
	}
	if err := cacheStart(ctx, c, "member1", "member2"); err != nil {
		return err
	}
	if err := cacheOnline(ctx, c, "two-online", "member1", "member2"); err != nil {
		return err
	}
	if err := c.CacheControl.Leave(ctx, "member2"); err != nil {
		return err
	}
	// Deliberately do not kill: this checks leave, not leave combined with process failure.
	return cacheWait(ctx, c, "left-group", cachegroup.Expectation{Count: cacheValue(1), OnlineCount: cacheValue(1), Members: map[string]cachegroup.MemberExpectation{"member2": {InGroup: cacheValue(false)}, "member1": {InGroup: cacheValue(true), State: cacheValue(1)}}})
}
func CacheNodeMemberDelete(ctx context.Context, c *CaseContext) error {
	if err := cacheInitial(ctx, c); err != nil {
		return err
	}
	if err := cacheStart(ctx, c, "member1", "member2"); err != nil {
		return err
	}
	if err := cacheOnline(ctx, c, "two-online", "member1", "member2"); err != nil {
		return err
	}
	if err := c.CacheControl.Kill(ctx, "member2"); err != nil {
		return err
	}
	if err := cacheUnlockOffline(ctx, c, "member2"); err != nil {
		return err
	}
	if err := c.CacheControl.Delete(ctx, "member2"); err != nil {
		return err
	}
	return cacheWait(ctx, c, "globally-deleted", cachegroup.Expectation{Count: cacheValue(1), Members: map[string]cachegroup.MemberExpectation{"member2": {Exists: cacheValue(false)}, "member1": {InGroup: cacheValue(true), State: cacheValue(1)}}})
}
func CacheNodeSIGTERMRestart(ctx context.Context, c *CaseContext) error {
	return cacheRestart(ctx, c, false)
}
func CacheNodeSIGKILLRestart(ctx context.Context, c *CaseContext) error {
	return cacheRestart(ctx, c, true)
}
func cacheRestart(ctx context.Context, c *CaseContext, kill bool) error {
	if err := cacheSingle(ctx, c); err != nil {
		return err
	}
	if kill {
		if err := c.CacheControl.Kill(ctx, "member1"); err != nil {
			return err
		}
		if err := cacheWait(ctx, c, "after-signal", cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{"member1": {Locked: cacheValue(true)}}}); err != nil {
			return err
		}
	} else {
		if err := c.CacheControl.Stop(ctx, "member1"); err != nil {
			return err
		}
		if err := cacheWait(ctx, c, "after-signal", cachegroup.Expectation{Count: cacheValue(0), Members: map[string]cachegroup.MemberExpectation{"member1": {InGroup: cacheValue(false)}}}); err != nil {
			return err
		}
	}
	if err := cacheUnlockOffline(ctx, c, "member1"); err != nil {
		return err
	}
	if err := cacheStart(ctx, c, "member1"); err != nil {
		return err
	}
	return cacheOnline(ctx, c, "restarted-online", "member1")
}
