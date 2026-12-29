package cases

import (
	"context"
	"fmt"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
)

func init() {
	registerConsistencyCase("cache.local_expire_refill", localExpireRefill, func(h Handler, _ ...string) Registration { return cacheReadRegistration(h, "local-expiry-cto") },
		[]string{"single-client", "local-cache", "cache-refresh", "path-evidence"}, []workflowStep{
			{"写入原版本", []string{"written"}},
			{"冷读并填充本地缓存", []string{"cold-content", "cold-path"}},
			{"复读确认本地命中", []string{"warm-content", "warm-path"}},
			{"等待本地缓存过期并恢复参数", []string{"expired"}},
			{"过期后首次直读并重新填充", []string{"refill-content", "refill-path"}},
			{"复读确认重新命中", []string{"repeat-content", "repeat-path"}},
			{"删除缓存用例文件", []string{"deleted"}},
		})
	for _, scenario := range []string{"fill_write_read", "expire_refill"} {
		steps := []workflowStep{
			{"验证成员与缓存组绑定", []string{"initial-online", "group-binding"}},
			{"写入并验证缓存路径", []string{"write-complete", "write-path"}},
			{"直接读取初始载荷", []string{"initial-read-content", "initial-read-path", "initial-read-node"}},
		}
		if scenario == "expire_refill" {
			steps = append(steps, workflowStep{"等待独占成员缓存过期并恢复参数", []string{"expired"}},
				workflowStep{"过期后首次直读并重新填充", []string{"cold-content", "cold-path", "cold-node", "refilled"}})
		}
		steps = append(steps, workflowStep{"再次直接读取并核验缓存路径", []string{"read-content", "read-path", "read-node"}}, workflowStep{"删除缓存用例文件", []string{"deleted"}})
		registerWorkflow("cache.joint_remote_"+scenario, []string{"joint-cache", "normal", "remote-cache", "path-evidence"}, steps, func(c *CaseContext) workflowRun { return jointNormalWorkflow(c, scenario, cachepath.JointFillCTO) })
	}
}

func verifyExpiry(ctx context.Context, c *CaseContext, expire func(context.Context) (cachepath.CacheClearEvidence, error)) error {
	if expire == nil || c.ClearEvidence == nil {
		return fmt.Errorf("managed cache expiry unavailable")
	}
	ev, err := expire(ctx)
	*c.ClearEvidence = ev
	if err != nil {
		return err
	}
	return c.Checks.Bool("expired", true, ev.Expired())
}

func localExpireRefill(_ context.Context, c *CaseContext, begin workflowBegin) error {
	client, ok := c.Client.(CacheClient)
	if !ok || c.JointPhases == nil {
		return fmt.Errorf("managed client with local metrics required")
	}
	c.Cache = client
	name := c.paramString("filename", "payload")
	data, err := versionPayload(c, name, 1)
	if err != nil {
		return err
	}
	ctx, err := begin("写入原版本")
	if err != nil {
		return err
	}
	op, err := c.Client.WriteFile(ctx, name, data)
	if err = operation("write", op, err); err != nil {
		return err
	}
	if err = c.Checks.Length("written", int64(len(data)), op.Bytes); err != nil {
		return err
	}
	for _, r := range []struct {
		op, key string
		phase   cachepath.JointPhase
	}{
		{"冷读并填充本地缓存", "cold", cachepath.JointLocalFillRead},
		{"复读确认本地命中", "warm", cachepath.JointLocalRead},
		{"过期后首次直读并重新填充", "refill", cachepath.JointLocalFillRead},
		{"复读确认重新命中", "repeat", cachepath.JointLocalRead},
	} {
		if r.key == "refill" {
			ctx, err = begin("等待本地缓存过期并恢复参数")
			if err != nil {
				return err
			}
			if err = verifyExpiry(ctx, c, c.ClearLocalCache); err != nil {
				return err
			}
		}
		ctx, err = begin(r.op)
		if err != nil {
			return err
		}
		if err = hotRead(ctx, c, r.key, name, data, r.phase); err != nil {
			return err
		}
	}
	ctx, err = begin("删除缓存用例文件")
	if err != nil {
		return err
	}
	return remove(ctx, c)
}

func measuredRemoteFill(c *CaseContext, begin workflowBegin, read func(context.Context, string, bool) error, size uint64, expire bool) error {
	ctx, err := begin("直接读取初始载荷")
	if err != nil {
		return err
	}
	if err = measureNodeRead(ctx, c, "initial-read", "warm", size, read, true); err != nil {
		return err
	}
	if expire {
		control, ok := c.CacheControl.(cachegroup.ExpiryController)
		if !ok {
			return &InconclusiveError{Reason: "owned member expiry unavailable"}
		}
		ctx, err = begin("等待独占成员缓存过期并恢复参数")
		if err != nil {
			return err
		}
		if err = verifyExpiry(ctx, c, control.ExpireCache); err != nil {
			return err
		}
		prev := (*c.CacheUsage)[len(*c.CacheUsage)-1]
		empty, err := jointUsage(ctx, c)
		if err != nil {
			return err
		}
		if !empty.Follows(prev) {
			return &InconclusiveError{Reason: "cache member changed during expiry"}
		}
		if !empty.Empty() {
			return &InconclusiveError{Reason: "cache member no longer empty"}
		}
		ctx, err = begin("过期后首次直读并重新填充")
		if err != nil {
			return err
		}
		if err = measureNodeRead(ctx, c, "cold", "refetch", size, read, false); err != nil {
			return err
		}
		if err = waitJointUsage(ctx, c, empty, cachegroup.RemoteFillThreshold); err != nil {
			return err
		}
		if err = c.Checks.Bool("refilled", true, true); err != nil {
			return err
		}
	}
	ctx, err = begin("再次直接读取并核验缓存路径")
	if err != nil {
		return err
	}
	if err = measureNodeRead(ctx, c, "read", "warm", size, read, true); err != nil {
		return err
	}
	ctx, err = begin("删除缓存用例文件")
	if err != nil {
		return err
	}
	return remove(ctx, c)
}
