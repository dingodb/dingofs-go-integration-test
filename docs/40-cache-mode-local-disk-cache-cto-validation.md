# 40 集群 local-disk-cache CTO 验证（2026-10-14）

使用 `cache-mode-local-disk-cache-cto` Suite，Profile 为本地磁盘缓存、CTO、关闭远程组填充。构建独立部署在 40 节点 `/home/dingofs/dingofs-test/cache-mode-20261014-r5/`。`plan` 中 `fs.smoke`、`data.overwrite`、`cache.local_disk_read` 均为 READY。

实跑 RunID `c04f26683c5010b361839905c67d0ea5`，三个用例均 PASS，Suite 完整通过。[原始报告](40-cache-mode-local-disk-cache-cto-report.json)保存在本仓库，远端原件位于 `/home/dingofs/dingofs-test/results/c04f26683c5010b361839905c67d0ea5/report.json`。

64 KiB 文件首次直接读的本地缓存写入增加 65,536 字节；第二次直接读的本地加载增加 65,536 字节。两个窗口的远程读取增量均为 0，静默窗口计数器稳定，读取内容与长度均正确。写入期间远程缓存填充和暂存字节没有增加。报告记录同一客户端生命周期中 PrepareCount=1、CloseCount=1，状态 Closed。

客户端指标不能证明 S3 GET/PUT 次数；此次验证数据量小于参考用例的 50 MiB。
