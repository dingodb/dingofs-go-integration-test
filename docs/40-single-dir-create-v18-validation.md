# 40 集群单目录创建过程可见性验证

2026-10-12，`meta.single_dir_create_visibility` 在 `consistency-baseline` 的独立 Managed 双客户端组单场景执行。`plan` 返回 `READY`，最终代码运行返回 `PASS`。[原始报告](40-single-dir-create-v18-report.json)记录 7 项必需检查全部通过：writer 发布 1000 个文件；reader 在发布期间完成 1678 次扫描，对首次看到的正式文件立即核对 stat 和完整内容；最终 1000 个名称与 manifest 完全一致，完整读取并核对 52,000 字节，发布结束后 364 毫秒内得到最终集合。

资源组状态为 `Closed`，准备和关闭各一次，没有重启，也没有执行或清理错误。临时单场景配置仅选 `meta.single_dir_create_visibility`；正式 `configs/local/40-dingostore.yaml` 使用 v18 完整严格清单。

与老项目相比，新框架以进程内信号协调 reader 先扫描和首个文件发布，无需在 DFS 建 `.coord` 文件；核心的临时文件同步、rename 发布、并发 readdir、首次 stat/open/read 以及最终精确目录集合断言保留。
