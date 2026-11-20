package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
)

// CacheMemberOutageOverwriteVisibility never retries a reader observation:
// the first reopen after writer close must see the published version.
func CacheMemberOutageOverwriteVisibility(ctx context.Context, c *CaseContext) error {
	if c == nil || c.Client == nil || c.Reader == nil || c.CacheControl == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, isolated cache controller and checks required")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("cache outage overwrite requires close-to-open")
	}
	path := c.paramString("filename", "payload")
	size := c.paramSize("version_size", 65536)
	v1, err := check.Payload(c.Seed, path, 1, 0, size)
	if err != nil {
		return err
	}
	v2, err := check.Payload(c.Seed, path, 2, 0, size)
	if err != nil {
		return err
	}
	online := cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{"member1": {Exists: cacheValue(true), InGroup: cacheValue(true), State: cacheValue(1)}}}
	if err = cacheWait(ctx, c, "initial-online", online); err != nil {
		return err
	}
	if err = publishJointVersion(ctx, c, path, v1, "v1"); err != nil {
		return err
	}
	if err = readJointVersion(ctx, c, path, v1, "v1"); err != nil {
		return err
	}
	if err = c.CacheControl.Kill(ctx, "member1"); err != nil {
		return err
	}
	if err = cacheUnlockOffline(ctx, c, "member1"); err != nil {
		return err
	}
	if err = publishJointVersion(ctx, c, path, v2, "v2"); err != nil {
		return err
	}
	if err = readJointVersion(ctx, c, path, v2, "v2"); err != nil {
		return err
	}
	if err = c.CacheControl.Start(ctx, "member1"); err != nil {
		return err
	}
	if err = cacheWait(ctx, c, "restarted-online", online); err != nil {
		return err
	}
	if err = readJointVersion(ctx, c, path, v2, "recovered"); err != nil {
		return err
	}
	return remove(ctx, c)
}
func publishJointVersion(ctx context.Context, c *CaseContext, path string, data []byte, phase string) error {
	r, err := c.Client.WriteFile(ctx, path, data)
	if err = operation("writer close "+phase, r, err); err != nil {
		return err
	}
	return c.Checks.Length("write-complete/"+phase, int64(len(data)), r.Bytes)
}
func readJointVersion(ctx context.Context, c *CaseContext, path string, want []byte, phase string) error {
	if err := finalConsistencyBarrier(ctx, c, phase); err != nil {
		return err
	}
	actual, r, err := c.Reader.ReadFile(ctx, path)
	if err = operation("reader first reopen "+phase, r, err); err != nil {
		return err
	}
	return errors.Join(c.Checks.Length("reader-length/"+phase, int64(len(want)), int64(len(actual))), c.Checks.Content("reader-content/"+phase, want, actual))
}
