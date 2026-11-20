# 40 环境常规回归基线（2026-11-03）

本轮完成 `single-client-all` 和 `dual-client-regular-all` 的基线执行，并用独立会话补齐被清理错误阻断的项目。64 个“用例 × Profile 组合”均取得单项结果：**59 PASS、5 FAIL**。原始双客户端聚合运行仍有清理错误，整套回归尚未通过。

本轮保留现有框架和被测系统代码，仅为执行副本调整工作目录、报告目录和专用端口。没有缩小负载、延长一致性窗口或修改断言。

## 执行范围与结果口径

| 执行批次 | PASS | FAIL | INCONCLUSIVE | 退出码 | 组最终状态 |
| --- | ---: | ---: | ---: | ---: | --- |
| 原始 `single-client-all` | 33 | 0 | 0 | 0 | 11 Closed |
| 原始 `dual-client-regular-all` | 5 | 2 | 24 | 2 | 8 Quarantined |
| 补跑 `dual-client-pending` | 21 | 3 | 0 | 1 | 8 Closed |
| 按原始 64 个组合合并单项观察 | 59 | 5 | 0 | 不适用 | 不替代原始聚合状态 |

原始双客户端运行只执行了基线组的前七项；第七项功能通过，但 helper 清理超时。当前工作根目录随后被隔离，其余 24 项均未启动，报告中的 `InstanceID` 为空。后七组没有实际启动客户端，不能将八个 Quarantined 理解为八次独立清理失败。

在核实原始运行的客户端、helper、挂载和端口均已回收后，补跑只选择这 24 个未启动组合，使用新的工作根目录；保持组内顺序、Profile、seed、负载及检查窗口。原始结果没有被覆盖，既有 FAIL 没有通过重复运行挑选结果。

[完整 64 行结果矩阵](40-regular-baseline-20261103-results.csv) 同时保留 `original_status`、`observed_status`、来源批次、RunID、InstanceID、必要检查数和 VerifiedBytes。59 个 PASS 均核对了必要检查完成、检查通过及最低校验字节数；其中单目录用例仅代表功能断言通过，清理问题单独保留。

| 原始组 | 合并后的功能结果 | Profile |
| --- | --- | --- |
| 单客户端 11 组 | 33 PASS | 各组对应同名 Profile，明细见 CSV |
| `dual-baseline` | 11 PASS / 5 FAIL | writer、reader 均为 `cache-mode-no-cache` |
| `dual-local-read-on` | 3 PASS | 两端均为 `cache-mode-local-disk-cache-on-stage-off-cto` |
| `dual-remote-reader` | 3 PASS | writer 为 `cache-mode-no-cache`；reader 为 `cache-mode-remote-only-fill-true-cto` |
| `dual-remote-shared` | 3 PASS | 两端均为 `cache-mode-remote-only-fill-true-cto` |
| `dual-writeback` | 3 PASS | 两端均为 `cache-mode-local-disk-cache-writeback-default-suffix` |
| `dual-reader-vfs-dentry-off` | 1 PASS | reader 为 `metadata-cache-vfs-dentry-ttl-zero` |
| `dual-reader-vfs-inode-off` | 1 PASS | reader 为 `metadata-cache-vfs-inode-attr-ttl-zero` |
| `dual-reader-fuse-off` | 1 PASS | reader 为 `metadata-cache-fuse-attr-entry-ttl-zero-readdir-off` |

后三组 writer 均为 `cache-mode-no-cache`，各自执行 `meta.negative_dentry_rename_publish`。本次该用例在默认基线组也通过，因此这四个 PASS 不能证明五项失败由某个缓存开关单独引起。

## 五项功能失败

五项失败都属于 `dual-baseline` 的元数据可见性检查，当前客户端与参数组合未满足场景声明的 `bounded-convergence / 10s` 契约。

| 用例 | 失败阶段与观察 | 收敛检查记录的耗时 | 来源 |
| --- | --- | ---: | --- |
| `meta.rename_visibility` | rename 后旧名仍存在，`reader-old-absent` 失败 | 10.010032260s | 原始运行 |
| `meta.negative_dentry_create_publish` | 删除后 reader 仍认为目标存在，`reader-deleted` 失败 | 10.003544406s | 原始运行 |
| `meta.rename_recreate_old_visibility` | rename 后旧名仍存在，尚未进入后续旧名重建验证 | 10.018714970s | 补跑 |
| `meta.batch_namespace_visibility` | 16 个 `original-00` 至 `original-15` 路径仍存在 | 10.078496951s | 补跑 |
| `meta.directory_tree_rename_visibility` | 旧目录树仍可 stat、open、readdir | 10.033243643s | 补跑 |

第二项失败发生在删除发布阶段，不能根据用例名称将其归为“创建后不可见”。当前证据也不等同于数据损坏、服务端状态未提交或永久不收敛；每项仅运行至既定的 10 秒观察边界。

原始基线 reader 的启动后参数实测为：

| 参数 | 实测值 |
| --- | --- |
| `fuse_attr_cache_timeout_s` | 1 |
| `fuse_entry_cache_timeout_s` | 1 |
| `fuse_enable_readdir_cache` | true |
| `vfs_meta_dentry_cache_ttl_s` | 10 |
| `vfs_meta_inode_attr_ttl_s` | 10 |

`cache-mode-no-cache` 关闭的是该 Profile 声明的数据缓存路径，实际元数据缓存仍启用。10 秒元数据 TTL 与 10 秒测试窗口接近，是后续定位的重要线索；当前运行没有对这五个失败逐项做单变量对照，不能据此完成缓存层归因。失败检查及末次观察见 [verification.json](40-regular-baseline-20261103-reports/verification.json)。

## helper 清理问题

`meta.single_dir_create_visibility` 保持 1000 文件负载，七项必要功能检查全部通过，校验 52000 字节；最终收敛检查耗时约 335.55ms。随后原始聚合报告记录清理错误 `context deadline exceeded\nsignal: killed`。

- reader 事件 Seq 5630：`close` 成功。
- writer 事件 Seq 3003：`close` 返回 `context deadline exceeded`。
- 原始聚合运行后续 24 项未启动，工作根目录维持隔离状态。

源码中的双端 helper 关闭共用硬编码的 5 秒上下文，先关闭 reader，再关闭 writer，见 [dual.go](../internal/runner/dual.go)。helper 的正常清理逐一删除其拥有的文件，再清理目录，见 [root_linux.go](../internal/drivers/posix/root_linux.go)；关闭后 supervisor 等待 2 秒再强制终止，见 [supervisor_linux.go](../internal/executor/supervisor_linux.go)。环境配置里的 `lifecycle.cleanup_timeout: 15s` 用于客户端生命周期，没有替代这里的 helper 5 秒预算。

因此，本轮直接证实的是 **1000 文件用例触发 helper 关闭预算耗尽，并阻断整个工作根目录的后续运行**；具体删除耗时分布仍需在修复验证时观察。隔离避免了在清理状态不确定时继续复用环境，这一保护应保留。[清理事件摘录](40-regular-baseline-20261103-reports/cleanup-evidence.json) 附有原始事件文件 SHA256。

下一步优先做小范围修复：让 helper 关闭使用现有生命周期中明确、有界的清理预算，保证 reader、writer 都有机会完成关闭；保持 1000 文件负载和 10 秒一致性窗口。先复验该用例及同组后续用例，再重跑原始双客户端套件。当前证据不需要引入新的调度器、自动重试或资源管理层。

## 环境、输入与隔离核查

- 执行节点 `10.220.32.40`，用户 `dingofs`；Managed 独立客户端，文件系统 `dingofs-main-auto`，MDS `10.220.32.42:26900`。
- 被测客户端版本：`main, ci/cd build-main:f018b8dc2 + relwithdebinfo`。
- 测试程序 SHA256：`da9da3e43369be350fb33be1b81245e0e05fb07ad6e7c5d11dea8c63f636beef`，与前一轮定向验收一致。
- 原始及补跑均保持 seed `1`、jobs `1`、group_jobs `1`、套件超时 `120m`；双端保持 `bounded-convergence / 10s`。
- Profile 文件逐字节一致；原始配置与执行副本经结构化比较，差异限于工作目录、输出目录和显式专用端口。补跑仅另设工作/输出目录、环境文件引用并缩减为未启动项。
- 原始计划为 33/33、31/31 READY；补跑为 24/24 READY。借用的 `client-gn-auto` 三成员在记录时均在线且权重为 100，未发现环境前置条件阻断。
- 预留 35 个端口：`12400–12410` 和 `12420–12443`，包括配置中未执行的重启场景端口；运行前后均未发现本轮端口占用残留。
- 最终按 PID 与启动标识核对本轮 29 个客户端身份：全部退出；本轮路径下无活动 helper、客户端或 FUSE 挂载。原有三个 DingoFS 挂载与运行前快照逐项相同。失败命名空间、日志和诊断文件保留，不宣称测试数据全部删除。
- 九个已修补源码文件哈希与上一轮验收记录一致；本轮未修改框架或被测系统代码。

本轮验证了串行执行时的会话资源隔离、失败隔离和资源回收，以及双端用例内部读写交错。jobs/group_jobs 均为 1，尚不能证明多用例或多组并发时无串扰，也没有覆盖跨机器客户端及崩溃恢复。本轮范围不包含 `dual-client-restart-all`。待清理问题解决后，再用现有机制安排小规模并发隔离验收即可。

曾经尝试通过现有挂载只读观察失败路径，但未建立其后端与本轮 MDS 的等价关系，因此该观察未用于本报告的状态判断或归因。

## 原始证据

| 批次 | RunID | 原始报告 |
| --- | --- | --- |
| 单客户端 | `e41afa631c10ebc31d3568d05998156b` | [report.json](40-regular-baseline-20261103-reports/single-client-all-report.json) |
| 双客户端原始聚合 | `d5269fb3eef271d37a88aed202dd0837` | [report.json](40-regular-baseline-20261103-reports/dual-client-regular-all-report.json) |
| 未启动项补跑 | `9dc06c704cb2c12b06dabf10fc4c415e` | [report.json](40-regular-baseline-20261103-reports/dual-client-pending-report.json) |

配置、程序与端口清单见 [manifest.json](40-regular-baseline-20261103-reports/manifest.json)；补跑选择见 [pending-manifest.json](40-regular-baseline-20261103-reports/pending-manifest.json)。[最终资源核查](40-regular-baseline-20261103-reports/final-cleanup-audit.json) 与 [运行前快照](40-regular-baseline-20261103-reports/preflight-audit.json) 均已归档。

远端完整目录：`/home/dingofs/dingofs-test/regular-baseline-20261103-pt5ogdwq/`；各报告位于其 `results/<批次>/<RunID>/report.json`。

本地完整执行副本、计划、事件、日志、输入对照和证据压缩包：`/tmp/go-auto-40-baseline-20261103-pt5ogdwq/`。可复跑的本轮证据核对脚本为该目录下的 `build-deliverables.py`；全部断言已通过，报告文件和压缩包哈希记录在 `verification.json`。
