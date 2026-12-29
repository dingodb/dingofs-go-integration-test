package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"fmt"
	"time"
)

var layeredSteps = []workflowStep{
	{"写入并验证缓存路径", []string{"write-complete", "write-path"}},
	{"冷读远程组", []string{"cold-content", "cold-path"}},
	{"复读本地缓存", []string{"warm-content", "warm-path"}},
	{"等待暂存清空并清理本地缓存", []string{"local-cache-cleared"}},
	{"清理后读取远程组", []string{"evicted-content", "evicted-path"}},
	{"覆盖写入第二版", []string{"overwrite-complete", "overwrite-path"}},
	{"校验覆盖后的新版本", []string{"updated-content", "updated-path"}},
	{"删除缓存用例文件", []string{"deleted"}},
}

func init() {
	registerWorkflow("cache.layered_read", []string{"single-client", "local-cache", "remote-cache", "cto", "cache-clear", "path-evidence"}, layeredSteps, layeredWorkflow)
}

func layeredRead(ctx context.Context, c *CaseContext) error {
	run := layeredWorkflow(c)
	for _, step := range layeredSteps {
		if err := run(ctx, StepDefinition{Operation: step.Operation}); err != nil {
			return err
		}
	}
	return nil
}

func layeredWorkflow(c *CaseContext) workflowRun {
	var data []byte
	return func(ctx context.Context, step StepDefinition) error {
		if c == nil || c.Client == nil || c.Cache == nil || c.Checks == nil || c.ClearLocalCache == nil || c.ClearEvidence == nil || c.JointPhases == nil {
			return fmt.Errorf("managed cache client, clear API and evidence required")
		}
		name := c.paramString("filename", "payload")
		var phase cachepath.JointPhase
		var key string
		switch step.Operation {
		case "写入并验证缓存路径":
			key, phase = "write", cachepath.JointWrite
		case "覆盖写入第二版":
			key, phase = "overwrite", cachepath.JointWrite
		case "冷读远程组":
			key, phase = "cold", cachepath.JointLayeredRead
		case "复读本地缓存":
			key, phase = "warm", cachepath.JointLocalRead
		case "清理后读取远程组":
			key, phase = "evicted", cachepath.JointLayeredRead
		case "校验覆盖后的新版本":
			key, phase = "updated", cachepath.JointLayeredRead
		case "等待暂存清空并清理本地缓存":
			period := c.CacheQuietPeriod
			if period <= 0 {
				period = time.Second
			}
			return clearDrainedLocalCache(ctx, c, period)
		case "删除缓存用例文件":
			return remove(ctx, c)
		default:
			return fmt.Errorf("unknown layered operation %q", step.Operation)
		}
		before, err := jointQuiet(ctx, c)
		if err != nil {
			return err
		}
		if phase == cachepath.JointWrite {
			version := uint64(1)
			if key == "overwrite" {
				version = 2
			}
			data, err = check.Payload(c.Seed, name, version, 0, c.paramSize("version_size", 65536))
			if err != nil {
				return err
			}
			op, e := c.Client.WriteFile(ctx, name, data)
			if e = operation(key, op, e); e != nil {
				return e
			}
			if err = c.Checks.Length(key+"-complete", int64(len(data)), op.Bytes); err != nil {
				return err
			}
		} else if err = checkDirectPayload(ctx, c, name, data, key+"-content"); err != nil {
			return err
		}
		after, err := jointSnapshot(ctx, c)
		if err != nil {
			return err
		}
		if phase == cachepath.JointWrite {
			after, err = waitJointFill(ctx, c, before, after)
			if err != nil {
				return err
			}
		}
		if phase.IsLayeredRemote() {
			after, err = settleJoint(ctx, c, after)
			if err != nil {
				return err
			}
		}
		if err = jointRecord(ctx, c, key+"-path", name, cachepath.JointLayeredCTO, phase, before, after, uint64(len(data))); err != nil {
			return err
		}
		return c.Checks.Bool(key+"-path", true, true)
	}
}
