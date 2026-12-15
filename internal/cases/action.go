package cases

import (
	"context"
	"errors"
	"fmt"

	"dingofs-test/internal/check"
)

// executeAction receives a compiled step. Its operation, actor, generation and
// ordered check keys have already been validated together by the compiler.
func executeAction(ctx context.Context, c *CaseContext, s StepDefinition) error {
	if c == nil || c.Checks == nil {
		return fmt.Errorf("case context and checks required")
	}
	client := c.Clients[s.Actor]
	if client == nil {
		client = c.Client
	}
	if s.Actor == "client1" && client == nil {
		return fmt.Errorf("step %s requires client %q", s.ID, s.Actor)
	}
	switch s.Operation {
	case "写入文件":
		return writeVersion(ctx, c, client, s.Generation, s.Checks[0])
	case "读回校验":
		return readVersion(ctx, c, client, s.Generation, s.Checks[0], s.Checks[1])
	case "删除并确认":
		return deleteAndConfirm(ctx, c, client, s.Checks[0])
	case "准备定位写文件":
		return prepareDisjointFile(ctx, c, client, s.Checks[0])
	case "并发定位写":
		return writeDisjointBlocks(ctx, c, s.Checks[0])
	case "校验定位写结果":
		return verifyDisjointBlocks(ctx, c, s.Checks[0], s.Checks[1], s.Checks[2])
	case "写入并观察基线":
		return appendVisibilityPhase(ctx, c, "baseline")
	case "写入并读回截断前文件":
		return truncateVisibilityPhase(ctx, c, "baseline")
	case "截断并校验大小和内容":
		return truncateVisibilityPhase(ctx, c, "truncate")
	case "删除并确认读端不可见":
		return truncateVisibilityPhase(ctx, c, "cleanup")
	case "追加并观察结果":
		return appendVisibilityPhase(ctx, c, "append")
	case "删除并观察消失":
		return appendVisibilityPhase(ctx, c, "cleanup")
	default:
		return fmt.Errorf("unknown operation %q", s.Operation)
	}
}

func versionPayload(c *CaseContext, path string, generation int) ([]byte, error) {
	return check.Payload(c.Seed, path, uint64(generation), 0, c.paramSize("version_size", 65536))
}

func writeVersion(ctx context.Context, c *CaseContext, client Client, generation int, key string) error {
	path := c.paramString("filename", "payload")
	data, err := versionPayload(c, path, generation)
	if err != nil {
		return err
	}
	r, err := client.WriteFile(ctx, path, data)
	if err = operation("write", r, err); err != nil {
		return err
	}
	return c.Checks.Length(key, int64(len(data)), r.Bytes)
}

func readVersion(ctx context.Context, c *CaseContext, client Client, generation int, lengthKey, contentKey string) error {
	path := c.paramString("filename", "payload")
	expected, err := versionPayload(c, path, generation)
	if err != nil {
		return err
	}
	actual, r, err := client.ReadFile(ctx, path)
	if err = operation("read", r, err); err != nil {
		return err
	}
	return errors.Join(c.Checks.Length(lengthKey, int64(len(expected)), int64(len(actual))), c.Checks.Content(contentKey, expected, actual))
}

func deleteAndConfirm(ctx context.Context, c *CaseContext, client Client, key string) error {
	path := c.paramString("filename", "payload")
	r, err := client.Remove(ctx, path)
	if err = operation("remove", r, err); err != nil {
		return err
	}
	exists, r, err := client.Exists(ctx, path)
	if err = operation("exists", r, err); err != nil {
		return err
	}
	return c.Checks.Bool(key, false, exists)
}
