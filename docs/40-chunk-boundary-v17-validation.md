# 40 集群 chunk 边界局部覆盖与截断验证

2026-10-12，`data.chunk_boundary_partial_overwrite` 在 `consistency-baseline` 无数据缓存、无远程缓存、无 writeback 的独立 Managed 双客户端组单场景运行。`plan` 返回 `READY`，实际运行返回 `PASS`。

[原始报告](40-chunk-boundary-v17-report.json)记录 40 项必需检查全部通过、两阶段完整 SHA-256 累计验证 805,699,584 字节。三个覆盖文件分别在 64 MiB−1、64 MiB、64 MiB+1 写入 4 KiB，三个截断文件分别缩小到对应长度；六文件在原挂载和双客户端受控重挂载后都通过尺寸、摘要和 guard/EOF 校验。

报告的 writer/reader 进程 PID、启动标识和挂载 ID 在重挂载前后均变化，文件系统来源保持 `DingoFS:dingofs-main-auto`。[资源日志](40-chunk-boundary-v17-resources.json)显示组状态 `Closed`、一次准备、一次重启、一次关闭，执行错误与清理错误均为空。临时单场景配置仅将 `consistency-baseline` 缩为该用例并缩小该组的必测清单；正式 `configs/local/40-dingostore.yaml` 保留完整组且版本为 v17。

新框架用六个平级文件便于重挂载接管时精确检查目录全集；老项目将覆盖和截断文件放在各自子目录。该用例不测试并发写、稀疏写、缓存模式组合、断电或服务端故障。
