# 17/18 节点 P2 跨主机验收（2026-11-10）

使用[独立 Attached 套件](../configs/suites/attached/16-p2-cross-host.yaml)和[环境绑定](environment-consolidation-20261112/original-environments/16-tikv-p2-attached.yaml)，在 `dingofs-stability-main16-3clients-4291` 上由 17 节点写入、18 节点读取。当前 helper 以独立路径 `/tmp/dingofs-test-p2-20261110` 部署到两节点，SHA-256 均为 `47632c9d5753384512173e5de2fa700f7ca512186d89aada35dbad61be07b2ec`，原有 `dingofs-test-r15` 未覆盖。

[预检](16-p2-cross-host-20261110-reports/plan.json)中 3 个实例均为 READY。RunID `b03a79bfd8a190a2dd695f596ba01566` 的[机器报告](16-p2-cross-host-20261110-reports/final-report.json)和[阅读版报告](16-p2-cross-host-20261110-reports/final-report.md)记录 `suite_complete=true`，`data.sparse_seek_write`、`meta.readdir_mutation`、`data.unlink_open_fd` 均 PASS；Group `Closed`，没有运行或清理错误。17/18 节点未发现本轮 helper 进程残留。

17/18 的执行用户 UID 不同，跨主机测试文件权限沿用 0644，因此本轮不包含需要 reader 写同一文件的 `data.disjoint_pwrite`。此次只验证现有 Attached 挂载和无显式缓存模式声明的跨主机读取语义，不证明其他缓存配置或故障恢复结果。
