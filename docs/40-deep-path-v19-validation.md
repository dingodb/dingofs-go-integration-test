# 40 集群 100 层深目录场景验证

2026-10-12，`meta.deep_path_functionality` 在 `consistency-baseline` 独立 Managed 双客户端组单场景执行。`plan` 返回 `READY`，`run` 返回 `PASS`，RunID 为 `7a74a34bd1090c123db9528e2faf7bdd`。[原始报告](40-deep-path-v19-report.json)记录 9 项必需检查全部通过，深度为 100，合计验证 170 字节；reader 在最终文件写入后 52.49 毫秒读到完整内容，配置收敛窗口为 10 秒。

资源组状态为 `Closed`，准备与关闭各一次，无重启、执行错误或清理错误。临时单场景配置仅选择 `meta.deep_path_functionality`；正式 `configs/local/40-dingostore.yaml` 使用 v19 完整严格清单。

与老项目相比，writer 保留深层创建、顶层改名、改名后追加、删除和重建的核心操作；reader 只验证最终深路径。新框架按自有文件和目录逐项删除，避免对未归属对象执行递归删除。
