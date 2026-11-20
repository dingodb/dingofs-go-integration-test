# 40 集群负目录项直接创建验证

参考老项目 `dfs_negative_dentry_invalidation_multiclient`，新增 `meta.negative_dentry_create_publish`：reader 先对 `published` 执行 `stat` 并得到 ENOENT；writer 直接创建、写入、关闭 1 MiB 文件；reader 再逐轮核对完整内容、元数据和精确目录清单，并在删除后确认路径消失。用例使用独立 Managed writer/reader 客户端，不借用远程缓存组。

2026-10-12 的两个独立 40 集群运行均为 `PASS`，各验证完整 1,048,576 字节，客户端组状态为 `Closed`，无执行或清理错误。

| Reader 配置 | 创建后首轮 | 删除后收敛 | 原始报告 |
| --- | --- | --- | --- |
| 默认元数据缓存（VFS dentry/inode TTL 各 10 秒） | 114.9 毫秒，内容与元数据正确 | 第 90 轮，9.164 秒 | [报告](40-negative-create-default-metadata-report.json) |
| 关闭元数据缓存 | 133.4 毫秒，内容与元数据正确 | 首轮，5.6 毫秒 | [报告](40-negative-create-metadata-off-report.json) |

默认组的删除可见性接近 10 秒窗口，后续运行可能暴露超时；该差异保留为严格判定，不延长窗口。两组已纳入 `40-dingostore-v16` 严格必测清单。`stat` 返回 ENOENT 证明进行了负查询，不单独证明客户端内部缓存了该结果。
