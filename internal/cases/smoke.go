package cases

import (
	"context"
	"dingofs-test/internal/executor"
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
func roundtrip(ctx context.Context, c *CaseContext, generation int) error {
	key := fmt.Sprintf("v%d", generation)
	if err := writeVersion(ctx, c, c.Client, generation, "write-complete/"+key); err != nil {
		return err
	}
	return readVersion(ctx, c, c.Client, generation, "length/"+key, "content/"+key)
}

func remove(ctx context.Context, c *CaseContext) error {
	return deleteAndConfirm(ctx, c, c.Client, "deleted")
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
