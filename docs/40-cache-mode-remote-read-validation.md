# 40 集群 remote-only fill=true CTO 验证（2026-10-14）

使用 [`configs/suites/40-single-client-modes.yaml`](../configs/suites/40-single-client-modes.yaml) 的 `cache-mode-remote-only-fill-true-cto` Suite。Profile 指定 `cache_store=none`、`enable_cache=false`、`enable_stage=true`、`cache_group=client-gn-auto`、`fill_group_cache=true`、`vfs_data_writeback=false`。Suite 的一个 Scenario 在一次客户端生命周期内顺序运行 `fs.smoke`、`data.overwrite`、`cache.remote_read`。

40 节点上独立部署本轮程序和配置到 `/home/dingofs/dingofs-test/cache-mode-20261014-r1/`。`plan` 返回三个用例 READY，借用缓存组的三个预期成员均在线。实跑 RunID 为 `88b66ebe6b9a82cb5414ed97c59b405a`；三个用例均 PASS，Suite 完整通过。原始[报告](40-cache-mode-remote-only-fill-true-cto-report.json)保存在本仓库，远端原件位于 `/home/dingofs/dingofs-test/results/88b66ebe6b9a82cb5414ed97c59b405a/report.json`。

`cache.remote_read` 的直接读取测量窗口：远程范围读取增加 65,536 字节，命中增加 2，miss 增加 0，本地缓存加载增加 0；两次读取的内容校验均通过。Scenario 的 PrepareCount 和 CloseCount 均为 1，状态为 Closed。资源日志记录客户端 PID `818438` 已停止；随后检查 `/proc/818438` 不存在，本次挂载点不是挂载点。

这轮验证了客户端读取路径的远程命中证据，未覆盖旧用例的 50 MiB 数据量、S3 GET/PUT 或缓存节点 `used_bytes` 断言，也不能仅据客户端指标证明缓存服务端从未回源。
