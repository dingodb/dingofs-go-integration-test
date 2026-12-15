package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
)

// Each observation reads once, at the configured consistency boundary.
func CacheMemberOutageOverwriteVisibility(ctx context.Context, c *CaseContext) error {
	return cacheOutageDualPhases(ctx, c, func(string) (context.Context, error) { return ctx, nil })
}

func cacheOutageDualWorkflow(c *CaseContext) workflowRun {
	return workflowPhases(c, func(ctx context.Context, begin workflowBegin) error {
		return cacheOutageDualPhases(ctx, c, begin)
	})
}

func cacheOutageDualPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var err error
	if ctx, err = begin("确认缓存成员在线"); err != nil {
		return err
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.CacheControl == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, isolated cache controller and checks required")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("unsupported cache outage consistency contract %q", c.ConsistencyContract)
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
	if ctx, err = begin("发布初始版本"); err != nil {
		return err
	}
	if err = publishJointVersion(ctx, c, path, v1, "v1"); err != nil {
		return err
	}
	if ctx, err = begin("读取并验证初始版本"); err != nil {
		return err
	}
	if err = readJointVersion(ctx, c, path, v1, "v1"); err != nil {
		return err
	}
	if ctx, err = begin("停止成员并解锁"); err != nil {
		return err
	}
	return runMemberOutage(ctx, c, begin, online, func(ctx context.Context) error {
		writeCtx, err := begin("发布覆盖版本")
		if err != nil {
			return err
		}
		if err = publishJointVersion(writeCtx, c, path, v2, "v2"); err != nil {
			return err
		}
		readCtx, err := begin("读取并验证覆盖版本")
		if err != nil {
			return err
		}
		return readJointVersion(readCtx, c, path, v2, "v2")
	}, func(ctx context.Context) error {
		return readJointVersion(ctx, c, path, v2, "recovered")
	})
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
