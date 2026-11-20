# 40 集群 local-stage remote-fill-true writeback 验证（2026-10-14）

使用 `cache-mode-local-stage-remote-fill-true-writeback` Suite，Profile 为本地磁盘 stage、关闭本地 cache 读取、远程缓存组 `client-gn-auto`、`fill_group_cache=true`、writeback。独立构建部署在 40 节点 `/home/dingofs/dingofs-test/cache-mode-20261014-r13/`。`plan` 中三个用例均 READY，借用缓存组的三个预期成员在线。

实跑 RunID `ec5d697bf5edc4594fb359a16eca5e6a`，`fs.smoke`、`data.overwrite` 和 `cache.local_stage_remote_fill_true_writeback_read` 均 PASS，Suite 完整通过。[原始报告](40-cache-mode-local-stage-remote-fill-true-writeback-report.json)保存在本仓库，远端原件位于 `/home/dingofs/dingofs-test/results/ec5d697bf5edc4594fb359a16eca5e6a/report.json`。

64 KiB 文件写入期间，本地 stage 增加 65,536 字节，远程组 cache/put 与本地 cache 增量均为 0。清理前两次直接读取各从本地加载 65,536 字节，远程读取为 0。等待 stage 块清零后，客户端 API 将本地缓存占用从 266,240 字节降至 0，并恢复原始参数。清理后第三次直接读取从远程组读取 65,536 字节、客户端命中 2 次，本地加载为 0。三次都校验完整内容。报告记录同一客户端生命周期 PrepareCount=1、CloseCount=1、状态 Closed。

客户端命中不能区分远程节点内部缓存命中与内部回源；此用例不能证明 S3 GET/PUT 次数或服务端缓存占用，数据量也小于参考用例的 50 MiB。
