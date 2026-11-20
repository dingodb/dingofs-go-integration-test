# 40 集群 remote-only fill=false CTO 验证（2026-10-14）

使用 [`configs/suites/40-single-client-modes.yaml`](../configs/suites/40-single-client-modes.yaml) 的 `cache-mode-remote-only-fill-false-cto` Suite。Profile 指定 `cache_store=none`、`enable_cache=false`、`enable_stage=true`、`cache_group=client-gn-auto`、`fill_group_cache=false`、`vfs_data_writeback=false`。同一 Scenario 的一次客户端生命周期顺序执行 `fs.smoke`、`data.overwrite` 和 `cache.remote_read_fill_false`。

最终构建独立部署在 40 节点 `/home/dingofs/dingofs-test/cache-mode-20261014-r4/`。RunID `1fa0df423be04c87766c9415f1226c96` 的三个用例均 PASS，Suite 完整通过；[原始报告](40-cache-mode-remote-only-fill-false-cto-report.json)保存在本仓库，远端原件位于 `/home/dingofs/dingofs-test/results/1fa0df423be04c87766c9415f1226c96/report.json`。

写入 65,536 字节期间，客户端远程组 `cache_total_bytes` 与 `put_total_bytes` 都保持 0。首次和第二次直接读取均校验完整内容；每个独立测量窗口的远程范围读取增加 65,536 字节、客户端命中增加 2，miss 和本地加载增加 0。两个窗口的静默采样均无背景变化。

最初根据旧用例描述，将“首次读需要从 S3 回源”误写成“客户端 miss 必须增加”。首次实跑显示客户端已计为 hit；对照 DingoFS 源码，客户端 hit 表示远程节点成功返回数据，不能区分节点内部命中和节点内部回源。第二次实跑因测试 helper 的 `.stats` 白名单过滤了写入指标而 INCONCLUSIVE；扩大白名单到这两个指标后，最终实跑通过。因此本用例证明客户端写入未填充远程组、两次读取均由远程节点返回数据；不能证明首次读在缓存节点内部必然回源，也不能验证 S3 GET/PUT 或缓存节点占用。

报告中的 Scenario 状态为 Closed，PrepareCount 和 CloseCount 均为 1。资源日志记录客户端 PID `848521` 已停止；事后检查该 PID 不存在，本次挂载点不是挂载点。
