# 40 集群 local-disk-cache writeback 验证（2026-10-14）

使用 `cache-mode-local-disk-cache-writeback` Suite，Profile 启用本地磁盘缓存、stage 和 writeback，并关闭远程组填充。独立构建部署在 40 节点 `/home/dingofs/dingofs-test/cache-mode-20261014-r7/`。`plan` 中 `fs.smoke`、`data.overwrite`、`cache.local_disk_writeback_read` 均为 READY。

最终实跑 RunID `8fa97bcc6be07c847d977b7be46db5bb`，三个用例均 PASS，Suite 完整通过。[原始报告](40-cache-mode-local-disk-cache-writeback-report.json)保存在本仓库，远端原件位于 `/home/dingofs/dingofs-test/results/8fa97bcc6be07c847d977b7be46db5bb/report.json`。

64 KiB 文件写入期间，本地 stage 指标增加 65,536 字节，远程组填充和暂存字节增量均为 0。两个独立直接读取窗口各有 65,536 字节本地加载，远程读取增量均为 0；数据长度和内容正确。报告记录 PrepareCount=1、CloseCount=1、状态 Closed。

首次实跑因后台上传器在读前静默窗口加载了 65,536 字节而 INCONCLUSIVE。处理器现在最多等待 10 个静默窗口；后台流量停止后再测读路径，若持续变化仍返回 INCONCLUSIVE。该用例不验证 S3 请求次数或上传完成，测试数据量也小于参考用例的 50 MiB。
