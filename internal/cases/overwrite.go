package cases

import "context"

// Overwrite 实现 data.overwrite，验证单客户端同路径覆盖写。
// 步骤：依次写入并读回由 seed 生成的 64 KiB v1、v2，最后删除文件。
// 判定：两版的写入字节数、读取长度和完整内容均正确，删除后文件不存在；
// 本用例不判定读取经过哪个缓存层。
func Overwrite(ctx context.Context, c *CaseContext) error {
	for _, generation := range []uint64{1, 2} {
		if err := roundtrip(ctx, c, generation); err != nil {
			return err
		}
	}
	return remove(ctx, c)
}
