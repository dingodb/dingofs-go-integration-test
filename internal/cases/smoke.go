package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"syscall"
)

type TargetError struct {
	Op    string
	Errno int
}

func (e *TargetError) Error() string {
	return fmt.Sprintf("%s: %s (errno=%d)", e.Op, syscall.Errno(e.Errno), e.Errno)
}
func operation(op string, r executor.OpResult, err error) error {
	if err != nil {
		return fmt.Errorf("%s transport: %w", op, err)
	}
	if r.Errno != 0 {
		return &TargetError{op, r.Errno}
	}
	return nil
}
func roundtrip(ctx context.Context, c *CaseContext, generation uint64) error {
	data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), generation, 0, c.paramSize("version_size", 65536))
	if err != nil {
		return err
	}
	r, err := c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
	if err = operation("write", r, err); err != nil {
		return err
	}
	key := fmt.Sprintf("v%d", generation)
	if err = c.Checks.Length("write-complete/"+key, int64(len(data)), r.Bytes); err != nil {
		return err
	}
	actual, r, err := c.Client.ReadFile(ctx, c.paramString("filename", "payload"))
	if err = operation("read", r, err); err != nil {
		return err
	}
	return errors.Join(c.Checks.Length("length/"+key, int64(len(data)), int64(len(actual))), c.Checks.Content("content/"+key, data, actual))
}
func remove(ctx context.Context, c *CaseContext) error {
	r, err := c.Client.Remove(ctx, c.paramString("filename", "payload"))
	if err = operation("remove", r, err); err != nil {
		return err
	}
	exists, r, err := c.Client.Exists(ctx, c.paramString("filename", "payload"))
	if err = operation("exists", r, err); err != nil {
		return err
	}
	return c.Checks.Bool("deleted", false, exists)
}

// Smoke 实现 fs.smoke，验证单客户端的最小文件读写与删除。
// 步骤：写入由 seed 生成的 64 KiB v1，读回完整内容，再删除文件。
// 判定：写入字节数、读取长度和内容正确，删除后文件不存在。
func Smoke(ctx context.Context, c *CaseContext) error {
	if err := roundtrip(ctx, c, 1); err != nil {
		return err
	}
	return remove(ctx, c)
}
