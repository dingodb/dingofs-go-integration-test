# 40 Managed 模式矩阵验收记录（2026-10-15）

这是合并生命周期 Scenario **之前**的三文件布局验收记录；表中的 `dual-client-all` 仅有九个普通 Group，`lifecycle-all` 来自现已移除的独立 YAML。当前入口及范围见[Suite 迁移说明](40-suite-migration.md)，旧报告保持原始身份。

本次使用 `40-dingostore` 环境，在 40 节点以 `dingofs` 用户运行当时的三个 v2 Suite 文件。配置仍借用 `client-gn-auto` 缓存组。运行二进制为 `mode-matrix-20261015-r2`；修复前的重挂载抽样使用 `r1`。本地 `go test ./... -count=1` 通过；三个聚合入口在目标节点上的 `plan` 分别给出 37、39、4 个 READY 执行项。

| Suite | 报告 | 结果 | 生命周期 |
| --- | --- | --- | --- |
| `single-client-all` | [7538f89c](40-mode-matrix-20261015-reports/7538f89ce17da7d796601dcc14c487c0/report.json) | 33 PASS、4 INCONCLUSIVE | 13 个 Group 均 Closed，Prepare/Close 各 1 次 |
| `dual-client-all` | [4a97c670](40-mode-matrix-20261015-reports/4a97c670581af15ab3bd9876f6fc3184/report.json) | 33 PASS、6 FAIL | 9 个 Group 均 Closed，Prepare/Close 各 1 次 |
| `lifecycle-all` | [9fc5a942](40-mode-matrix-20261015-reports/9fc5a9427597d158f79c2a6f178cf90b/report.json) | 3 PASS、1 INCONCLUSIVE | 4 个 Group 均 Closed，Prepare/Close/Restart 各 1 次 |

三个报告合计 80 个执行项、36 个不同 case ID，包含 `internal/cases/definitions/cache` 的全部 13 个 `cache.*` ID。各聚合报告中的 `required` 与 `effective_groups` 分别对应 13、9、4 个 Group，且每个 Group 有独立 SessionID。聚合运行未触及各文件的 120m/120m/90m 超时。结束后 `findmnt -t fuse.dingofs` 只显示运行前已有的三个无关挂载。

## 抽样与问题定位

| 抽样 Suite | 报告 | 结果 |
| --- | --- | --- |
| `cache-mode-no-cache` | [9364adf8](40-mode-matrix-20261015-reports/9364adf805982888ecbe8d357eaea9e8/report.json) | 3 PASS |
| `cache-mode-remote-only-fill-false-writeback` | [e4b28001](40-mode-matrix-20261015-reports/e4b2800108d51d116f5728fb94a7678b/report.json) | 3 PASS |
| `dual-baseline` | [16c45a68](40-mode-matrix-20261015-reports/16c45a685485c88b452844e65ec2af85/report.json) | 9 PASS、7 FAIL |
| `dual-remote-shared` | [6de6fc39](40-mode-matrix-20261015-reports/6de6fc3939f27a1d97797be74aa75376/report.json) | 3 PASS |
| `lifecycle-chunk-boundary-baseline`（r1） | [eae523dc](40-mode-matrix-20261015-reports/eae523dcaebc506931a13265c8d0a60a/report.json) | 1 ERROR，Group Quarantined |
| `lifecycle-chunk-boundary-baseline`（r2） | [fba6e8f9](40-mode-matrix-20261015-reports/fba6e8f9fd6ed365695d37fc2fc307bb/report.json) | 1 PASS，Restart/Close 各 1 次 |

`dual-client-all` 的 6 个 FAIL 全在 `dual-baseline`：`meta.rename_visibility`、`meta.negative_dentry_create_publish`、`meta.rename_recreate_old_visibility`、`meta.batch_namespace_visibility`、`meta.directory_tree_rename_visibility`、`data.truncate_append_visibility`。读端在 10 秒窗口内未满足相关可见性检查。抽样时还有 `meta.negative_dentry_rename_publish` 失败，而聚合时它通过；此 case 使用相同 baseline Profile 单独运行也失败，见[隔离报告](40-mode-matrix-20261015-reports/3de97c2ff6b164d1cb323a3a10a25ae8/report.json)。这说明至少该失败不依赖前序 case；其余失败尚未逐项隔离，不能排除配置环境或跨 case 影响。`dual-reader-metadata-off` 等另外 8 个 Group 共 23 项全部通过，且没有 Group/清理错误。

`single-client-all` 的 11 个主线缓存模式全部通过。两个 v1 二进制组合各有 `fs.smoke` 和 `data.overwrite` 未执行：客户端已启动并挂载，但准备阶段健康检查的 helper 返回 EOF，四项标为 INCONCLUSIVE。两组均完成 Close；这两个组合仍需查明 v1 客户端与 helper 的交互问题。

`lifecycle-all` 中 `data.writeback_restart_recovery` 为 INCONCLUSIVE，原因是重启前没有观察到 stage block，恢复路径未被验证；另三个生命周期 case 通过。它所在的 Group 仍完成了 Restart 和 Close。缓存服务端 `used_bytes`、对象存储的逐项对账也不属于这些报告已证明的范围。

首次 chunk boundary 抽样发现 Runner 把重挂载后被 Linux 复用的 MountID 当作旧挂载未替换，尽管 PID、进程启动标记、挂载路径和缓存目录均已变化。该判定使 Group 被隔离并保留了两个会话挂载。只卸载了该会话的两个准确挂载点，确认其进程退出、无测试挂载残留；随后用新的进程身份、路径、缓存目录及同一文件系统来源校验替代 MountID 必须变化的条件。针对复用 MountID 的回归测试通过，r2 同一抽样 PASS。

这些报告证明配置选择、用例清单和每个 Scenario 的生命周期边界已按新矩阵执行。整套严格覆盖仍未通过，后续需要分别排查 baseline 可见性、v1 健康检查与 writeback stage 观察条件。
