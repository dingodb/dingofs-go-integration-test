# 40 集群 local-stage remote-fill-false writeback 验证（2026-10-14）

使用 `cache-mode-local-stage-remote-fill-false-writeback` Suite。Profile 启用本地 stage 和 writeback，关闭本地 cache 读取，指定远程组 `client-gn-auto` 且 `fill_group_cache=false`。该 Scenario 的专属客户端 API 端口为 `11505`。独立构建部署在 40 节点 `/home/dingofs/dingofs-test/cache-mode-20261014-r11/`；`plan` 中三个用例均 READY，借用缓存组三个预期成员在线。

最终实跑 RunID `e150b1d7efeb249ca66c5af3305cb3a5`，`fs.smoke`、`data.overwrite` 和 `cache.local_stage_remote_fill_false_writeback_read` 均 PASS，Suite 完整通过。[原始报告](40-cache-mode-local-stage-remote-fill-false-writeback-report.json)保存在本仓库，远端原件位于 `/home/dingofs/dingofs-test/results/e150b1d7efeb249ca66c5af3305cb3a5/report.json`。

64 KiB 文件写入时，本地 stage 增加 65,536 字节，远程组 cache/put 增量均为 0。首读本地加载增加 65,536 字节，远程读取为 0。stage 块清零后，客户端 API 将本地缓存 `used_bytes` 从 266,240 降至 0，并恢复了原始过期参数。次读远程读取增加 65,536 字节、客户端命中增加 2，本地加载增量为 0。两次读取内容正确。报告记录同一客户端生命周期 PrepareCount=1、CloseCount=1、状态 Closed。

首次实跑因 bRPC `/flags` 表格解析失败而 INCONCLUSIVE；第二次发现 Go 默认请求头收到 HTML 页面，随后将请求头调整为与旧用例 `curl` 相同的纯文本格式，最终验证通过。两次失败均发生在读取原始参数阶段，未修改客户端缓存参数。

客户端命中不能区分远程节点内部命中与回源；本用例无法证明 S3 请求次数，测试数据量小于参考用例的 50 MiB。
