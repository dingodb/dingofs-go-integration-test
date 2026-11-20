# 40 Managed 双客户端合并验收（2026-10-15）

四个重挂载/恢复 Scenario 从原 `40-lifecycle-modes.yaml` 移入 [`40-dual-client-modes.yaml`](../configs/suites/40-dual-client-modes.yaml)，与相同角色 Profile 的普通 Scenario 放在同一文件中。每个 Scenario 仍是独立 Group，独立 Prepare/Close；重挂载 Group 在用例中独立 Restart。旧 YAML 已移除，[此前的三文件验收报告](40-mode-matrix-20261015-validation.md)保留历史身份。

在 40 节点以 `dingofs` 用户，从独立目录 `dual-client-consolidation-20261015-r1` 执行。二进制 SHA256 为 `c959bd9a599e31cbe1c2863316ec126468a7bd00367fe39da7ea0ab364eb9bf9`，双客户端 YAML SHA256 为 `05d124d0b08abc8b1f19a9444559e7924088982aa4bd17a889585bde3236ae9b`。本地 `go test ./... -count=1` 通过。

| Suite | `plan` | 实跑报告 | 结果 |
| --- | --- | --- | --- |
| `dual-client-regular-all` | 39/39 READY | 由完整聚合覆盖 | 原九个普通 Group 保留原顺序 |
| `dual-client-restart-all` | 4/4 READY | [f11cf837](40-dual-client-consolidation-20261015-reports/f11cf837d71bdde36106a7bc6b31e677/report.json) | 3 PASS、1 INCONCLUSIVE |
| `dual-baseline-all` | 18/18 READY | 由完整聚合覆盖 | baseline 普通组加两个独立重挂载组 |
| `dual-writeback-all` | 5/5 READY | 由完整聚合覆盖 | writeback 普通组加两个独立重挂载组 |
| `dual-client-all` | 43/43 READY | [379cd135](40-dual-client-consolidation-20261015-reports/379cd135506f2919870e5d3f53d0eda3/report.json) | 35 PASS、7 FAIL、1 INCONCLUSIVE |

新 `dual-client-all` 的 `coverage_version` 为 `40-dual-client-all-v2`。报告中 `required`、`effective_groups` 各有 13 个 Group，13 个 SessionID 各不相同；所有 Group 都是 `Closed`，Prepare/Close 各一次。四个重挂载 Group 各有一次 Restart，九个普通 Group 的 Restart 为零；没有 Group 或清理错误。新完整聚合 43 项与单客户端聚合 37 项合计覆盖 36 个不同 case ID，包括全部 13 个 `cache.*` 定义。两次实跑结束后，节点上仅有开始前已存在的三个无关挂载。

`dual-client-all` 的 7 个 FAIL 全在 `dual-baseline` 普通组，分别是 `meta.rename_visibility`、`meta.negative_dentry_create_publish`、`meta.negative_dentry_rename_publish`、`meta.rename_recreate_old_visibility`、`meta.batch_namespace_visibility`、`meta.directory_tree_rename_visibility`、`data.truncate_append_visibility`。这些检查均在 10 秒收敛窗口内未达到预期；此前九组普通聚合也出现同类 baseline 失败。其余 12 个 Group 没有 FAIL。`data.writeback_restart_recovery` 为 INCONCLUSIVE，原因是重启前没有观察到 stage block，恢复路径未被验证；此前的独立生命周期聚合也有同样结果。

这次验收确认了**文件合并、配置选择和生命周期隔离**。baseline 可见性与 writeback stage 的结果仍需单独排查；报告不能作为整套严格覆盖全部通过的依据。
