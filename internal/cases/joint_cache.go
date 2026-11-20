package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
)

// CacheMemberOutageRead checks byte integrity while an owned cache member is
// offline and after restart. It does not attribute reads to a cache or backend.
func CacheMemberOutageRead(ctx context.Context, c *CaseContext) error {
	if c == nil || c.Client == nil || c.CacheControl == nil || c.Checks == nil {
		return fmt.Errorf("client, isolated cache controller and checks required")
	}
	online := cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{"member1": {Exists: cacheValue(true), InGroup: cacheValue(true), State: cacheValue(1)}}}
	if err := cacheWait(ctx, c, "initial-online", online); err != nil {
		return err
	}
	if err := roundtrip(ctx, c, 1); err != nil {
		return err
	}
	if controller, ok := c.CacheControl.(interface {
		RunProcessFault(context.Context, string, func(context.Context) error, func(context.Context) error) error
	}); ok {
		err := controller.RunProcessFault(ctx, "member1", func(ctx context.Context) error {
			if err := cacheUnlockOffline(ctx, c, "member1"); err != nil {
				return err
			}
			return readCacheFaultPayload(ctx, c, "offline")
		}, func(ctx context.Context) error {
			if err := cacheWait(ctx, c, "restarted-online", online); err != nil {
				return err
			}
			return readCacheFaultPayload(ctx, c, "recovered")
		})
		if err != nil {
			return err
		}
		return remove(ctx, c)
	}
	if err := c.CacheControl.Kill(ctx, "member1"); err != nil {
		return err
	}
	if err := cacheUnlockOffline(ctx, c, "member1"); err != nil {
		return err
	}
	if err := readCacheFaultPayload(ctx, c, "offline"); err != nil {
		return err
	}
	if err := c.CacheControl.Start(ctx, "member1"); err != nil {
		return err
	}
	if err := cacheWait(ctx, c, "restarted-online", online); err != nil {
		return err
	}
	if err := readCacheFaultPayload(ctx, c, "recovered"); err != nil {
		return err
	}
	return remove(ctx, c)
}
func readCacheFaultPayload(ctx context.Context, c *CaseContext, phase string) error {
	path := c.paramString("filename", "payload")
	expected, err := check.Payload(c.Seed, path, 1, 0, c.paramSize("version_size", 65536))
	if err != nil {
		return err
	}
	actual, r, err := c.Client.ReadFile(ctx, path)
	if err = operation("read-"+phase, r, err); err != nil {
		return err
	}
	return errors.Join(c.Checks.Length("length/"+phase, int64(len(expected)), int64(len(actual))), c.Checks.Content("content/"+phase, expected, actual))
}
