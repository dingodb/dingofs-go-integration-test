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
	return cacheOutageReadPhases(ctx, c, func(string) (context.Context, error) { return ctx, nil })
}
func cacheOutageReadWorkflow(c *CaseContext) workflowRun {
	return workflowPhases(c, func(ctx context.Context, begin func(string) (context.Context, error)) error {
		return cacheOutageReadPhases(ctx, c, begin)
	})
}
func cacheOutageReadPhases(ctx context.Context, c *CaseContext, begin func(string) (context.Context, error)) error {
	var err error
	if ctx, err = begin("确认缓存成员在线"); err != nil {
		return err
	}

	if c == nil || c.Client == nil || c.CacheControl == nil || c.Checks == nil {
		return fmt.Errorf("client, isolated cache controller and checks required")
	}
	online := cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{"member1": {Exists: cacheValue(true), InGroup: cacheValue(true), State: cacheValue(1)}}}
	if err := cacheWait(ctx, c, "initial-online", online); err != nil {
		return err
	}
	if ctx, err = begin("写入并读取基线数据"); err != nil {
		return err
	}
	if err := roundtrip(ctx, c, 1); err != nil {
		return err
	}
	if ctx, err = begin("停止成员并解锁"); err != nil {
		return err
	}
	return runMemberOutage(ctx, c, begin, online, func(ctx context.Context) error {
		readCtx, err := begin("读取离线期间的数据")
		if err != nil {
			return err
		}
		return readCacheFaultPayload(readCtx, c, "offline")
	}, func(ctx context.Context) error {
		return readCacheFaultPayload(ctx, c, "recovered")
	})
}

// Keep recovery registered while the workflow yields between operations. A
// cancelled step or a broken step journal must still unwind the controller.
func runMemberOutage(ctx context.Context, c *CaseContext, begin workflowBegin, online cachegroup.Expectation, workload, verify func(context.Context) error) error {
	controller, ok := c.CacheControl.(cachegroup.ProcessFaultController)
	if !ok {
		return fmt.Errorf("cache member outage requires a recovering process fault controller")
	}
	err := controller.RunProcessFault(ctx, "member1", func(ctx context.Context) error {
		if err := cacheUnlockOffline(ctx, c, "member1"); err != nil {
			return err
		}
		if err := workload(ctx); err != nil {
			return err
		}
		_, err := begin("重启并确认成员在线")
		return err
	}, func(recovery context.Context) error {
		if err := cacheWait(recovery, c, "restarted-online", online); err != nil {
			return err
		}
		readCtx, err := begin("读取恢复后的数据")
		if err != nil {
			return err
		}
		if deadline, ok := recovery.Deadline(); ok {
			var cancel context.CancelFunc
			readCtx, cancel = context.WithDeadline(context.WithoutCancel(readCtx), deadline)
			defer cancel()
		}
		return verify(readCtx)
	})
	if err != nil {
		return err
	}
	cleanup, err := begin("删除缓存用例文件")
	if err != nil {
		return err
	}
	return remove(cleanup, c)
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
