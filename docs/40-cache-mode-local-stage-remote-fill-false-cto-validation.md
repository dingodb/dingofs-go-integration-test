# 40 集群 local-stage remote-fill-false CTO 验证（2026-10-14）

使用 `cache-mode-local-stage-remote-fill-false-cto` Suite，Profile 为本地磁盘 stage、关闭本地 cache 读取、远程缓存组 `client-gn-auto`、`fill_group_cache=false`、CTO。独立构建部署在 40 节点 `/home/dingofs/dingofs-test/cache-mode-20261014-r8/`。`plan` 中三个用例均 READY，借用缓存组的三个预期成员在线。

最终实跑 RunID `477d3e2b7f260e26c41dc125c5e840be`，`fs.smoke`、`data.overwrite` 和 `cache.local_stage_remote_fill_false_cto_read` 均 PASS，Suite 完整通过。[原始报告](40-cache-mode-local-stage-remote-fill-false-cto-report.json)保存在本仓库，远端原件位于 `/home/dingofs/dingofs-test/results/477d3e2b7f260e26c41dc125c5e840be/report.json`。

64 KiB 文件写入期间，本地 stage/cache 与远程组 cache/put 字节增量均为 0。两次直接读取各校验完整内容；每个测量窗口远程范围读取增加 65,536 字节、客户端命中增加 2，miss 和本地加载增加 0。两个静默窗口计数器稳定。报告记录同一客户端生命周期 PrepareCount=1、CloseCount=1、状态 Closed。

客户端命中不能区分远程节点内部缓存命中与内部回源；此用例不能证明 S3 GET/PUT 次数或服务端缓存占用，数据量也小于参考用例的 50 MiB。
