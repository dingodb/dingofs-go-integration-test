# 双客户端 helper 清理预算修补验收（2026-11-04）

**清理预算问题已修复并通过现场验收。** 1000 文件用例及后续用例正常执行，原始完整双客户端 31 项在同一次运行中全部启动并取得结果：26 PASS、5 FAIL，8 组均 Closed，没有顶层错误或清理错误。整套功能回归仍未通过，五项元数据可见性失败继续保留。

本次只修改两个生产文件；复用现有生命周期配置，保持原有用例负载、Profile 和 10 秒一致性窗口。

## 修改范围

- [group_case.go](../internal/runner/group_case.go) 将 `g.Lifecycle.WithDefaults().CleanupTimeout` 传给普通双端执行函数。
- [dual.go](../internal/runner/dual.go) 的正常关闭及 reader 启动失败回收路径使用该预算；reader 返回后再创建 writer 的独立后台上下文，避免前一端耗尽后一端的期限。
- 保留 reader 关闭失败时 writer 的证据保留、错误合并、supervisor 终止和会话隔离语义。单客户端、重挂载、协议、调度与用例定义未修改。

40 环境原有 `lifecycle.cleanup_timeout: 15s` 保持原值；每端 helper 关闭交换各使用 15 秒预算。底层 `RequestTimeout` 仍可能截断更长的清理配置，`terminate` 保留额外等待，因此该预算不是 `Close` 全过程的严格墙钟上限。本轮请求超时为 120 分钟，没有截断 15 秒清理预算。

修改前快照和源码哈希在本地临时目录保留；当前目录没有有效 Git 元数据，未创建提交或 worktree。[审查用差异](40-helper-cleanup-20261104-reports/changes.patch) 覆盖两个生产文件、三个既有测试文件和一个新增测试文件。36 个用例定义的哈希全部未变，没有新增配置项、依赖或抽象层。

## 本地验证

新增五项真实 runner / supervisor / helper 集成回归，仅在测试夹具中注入关闭响应延迟或 reader 握手失败，目标文件读写仍使用真实本地文件：

| 回归 | 验证内容 |
| --- | --- |
| `TestDualHelperCleanupUsesConfiguredBudget` | 配置 7 秒、writer 关闭延迟 6 秒时正常完成，并启动下一用例、删除成功实例命名空间 |
| `TestDualHelperCleanupBudgetsAreIndependent` | 两端各延迟 1.2 秒，在各自 2 秒预算内均成功关闭 |
| `TestDualHelperCleanupTimeoutRetainsEvidenceAndQuarantines` | reader 延迟 3 秒、预算 2 秒时保留清理错误并隔离；writer 仍成功关闭且保留 4 MiB payload，后续用例未启动 |
| `TestDualHelperCleanupAfterReaderStartFailure` | reader 握手失败后，writer 使用配置的 7 秒预算完成延迟 6 秒的回收 |
| `TestDualHelperCleanupContinuesAfterCancellation` | 以 reader 开始关闭为屏障取消用例上下文，双端清理仍完成 |

配置生效、预算超时和启动回收三项反例，在修改生产代码前观察到预期失败：7 秒配置仍被固定 5 秒截断，2 秒配置则被忽略。独立预算和取消场景同时作为保护性回归保留。

最终 `go test ./... -count=1`、`go vet ./...`、`go test -race -p 1 ./internal/runner ./internal/executor -count=1` 全部通过，`cases validate` 确认 36 个定义有效。race 中 `-p 1` 只串行执行包；用例与测试内部并发保持原样。

初次沙箱测试中的 `TestClearLocalCacheViaAPIRestoresFlagsAndConfirmsZero`、`TestClearLocalCacheViaAPIRejectsMissingUsageAndRestoresFlags` 因回环 socket 权限失败，获准在沙箱外运行后通过。初次 race 的取消测试在 10 秒准备屏障超时；该等待包含 race 下的真实 4 MiB 写读准备，因此改为套件既有 60 秒上限，并在 runner 提前结束时立即报错。实际 2 秒清理回归值、场景负载和 10 秒观察窗口均未改变，随后单项及完整相关 race 检查均通过。

一次独立只读审查没有发现 Critical、Important 或 Minor 问题。[审查记录](40-helper-cleanup-20261104-reports/review.md)、[修补前反例](40-helper-cleanup-20261104-reports/red-tests.log)、[完整测试](40-helper-cleanup-20261104-reports/full-tests.log) 和 [最终 race 输出](40-helper-cleanup-20261104-reports/final-race-tests.log) 已归档。超时回归覆盖预算耗尽与终止等待，不将其描述成强制 kill 的专项验证。

## 40 环境实跑

节点 `10.220.32.40`，用户 `dingofs`；使用既有 `dingofs-main-auto`、MDS `10.220.32.42:26900`，新建独立 Managed 客户端、工作目录和端口。被测客户端版本仍为 `main, ci/cd build-main:f018b8dc2 + relwithdebinfo`。

测试程序 SHA256：`cc69d31446ffdd5d9b93112799f85e9eb2121f890cfa8acacba170fa6e3a0cc8`。因缺少有效 Git 元数据，使用 `go build -buildvcs=false` 编译；两轮现场运行使用同一程序，上传后逐项核对哈希。

执行副本仅调整工作目录、输出目录和端口，Profile 文件逐字节一致；保持 seed `1`、jobs/group_jobs `1`、套件超时 `120m`、`bounded-convergence / 10s`、原始 31 项选择及顺序。定向选择是其中的单目录与紧随其后的深路径用例，二者独立于完整运行，不替换完整运行结果。

| 执行 | 结果 | 组状态 | 退出码 | RunID |
| --- | --- | --- | ---: | --- |
| 定向两项 | 2 PASS | 1 Closed | 0 | `da2a3178e86aa999dd86164ba8f9015c` |
| 完整 `dual-client-regular-all` | 26 PASS / 5 FAIL，0 未启动 | 8 Closed | 1 | `9bd77ab39344f69735233e331324c5d7` |

定向组 `wall_duration` 为 80.27 秒；完整八组该字段合计 355.08 秒。这是报告记录的运行时长，不包含人工审批等待，也不作为性能提升结论。

| 用例 | 定向验证 | 完整套件中的验证 |
| --- | --- | --- |
| `meta.single_dir_create_visibility` | PASS；7 检查；52000 字节；writer Seq 3003 `close` 成功 | PASS；同样 7 检查、52000 字节，writer Seq 3003 `close` 成功 |
| `meta.deep_path_functionality` | PASS；9 检查；170 字节 | PASS；同样 9 检查、170 字节 |

原始基线运行中 writer Seq 3003 的 `close` 曾超时，导致后续 24 项未启动。本轮完整运行无需补跑，31 项全部有 InstanceID；33 次现场用例执行（定向 2 次、完整 31 次）的共 66 个 helper 最终 `close` 事件均核对成功。所有 PASS 同时核对必要检查完成及最低校验字节数。

## 剩余功能失败与跨次变化

本次五项失败均在默认双端基线组，表现为旧路径或删除状态未在 10 秒内收敛：

| 本次失败用例 | 失败观察 | 收敛检查耗时 |
| --- | --- | ---: |
| `meta.rename_visibility` | rename 后旧名仍存在 | 10.011264052s |
| `meta.negative_dentry_rename_publish` | 删除后 reader 仍认为目标存在；失败发生在删除阶段 | 10.002975448s |
| `meta.rename_recreate_old_visibility` | rename 后旧名仍存在 | 10.011529348s |
| `meta.batch_namespace_visibility` | 16 个原路径仍存在 | 10.179999711s |
| `meta.directory_tree_rename_visibility` | 旧目录树仍可 stat、open、readdir | 10.020065577s |

与 [上一轮基线](40-regular-baseline-20261103-validation.md) 合并观察相比，失败数量同为五项，名单并不完全相同：`meta.negative_dentry_create_publish` 从 FAIL 变为 PASS，`meta.negative_dentry_rename_publish` 从 PASS 变为 FAIL。其余四项仍失败。[31 行对照矩阵](40-helper-cleanup-20261104-results.csv) 保留上轮原始状态、上轮补齐后的状态及本次状态。

本轮只修补场景执行后的关闭路径，不能将某个功能用例由 FAIL 变 PASS 归因于元数据问题已修复。上述跨次变化需要以重复、单变量对照进一步定位。

基线 reader 的实测元数据参数仍为 FUSE attr/entry `1s/1s`、readdir cache `true`、VFS dentry/inode attr TTL `10s/10s`。元数据缓存 TTL 与测试窗口相近仍是线索，当前证据尚未完成缓存层归因，也不等同于永久不收敛或数据损坏。三组 reader 元数据缓存对照中的 rename-publish 用例本轮通过，但其 Profile 和执行时机不同，不能替代失败用例的严格单变量实验。

## 资源回收与适用边界

最终审计于 `2026-11-04T05:50:43Z` 记录：本轮 18 个客户端 PID 与启动标识均已退出，路径下无活动客户端或 helper、无本轮 FUSE 挂载，专用端口 `12540–12563` 全部释放。运行前的三个 DingoFS 挂载逐项保持一致。借用缓存组在完整套件记录的观察中均为 READY，未调整其成员。

原始报告、事件和失败证据保留；本报告只确认活动资源回收，不宣称全部测试数据被删除。jobs/group_jobs 仍为 1，尚未据此验收多用例并发隔离、跨主机客户端或崩溃恢复。

本次已完成用户确认的清理修复和完整回归两项工作。后续优先选择跨次稳定失败的 `meta.rename_visibility` 做重复和单变量缓存对照；再安排小规模并发隔离验收。

## 证据位置

- [定向原始报告](40-helper-cleanup-20261104-reports/dual-helper-cleanup-target-report.json)、[完整原始报告](40-helper-cleanup-20261104-reports/dual-client-regular-all-report.json)、[验证事实与事件哈希](40-helper-cleanup-20261104-reports/verification.json)。
- [配置与程序清单](40-helper-cleanup-20261104-reports/manifest.json)、[预检结果](40-helper-cleanup-20261104-reports/preflight-summary.json)、[最终资源审计](40-helper-cleanup-20261104-reports/final-cleanup-audit.json)。
- 远端完整目录：`/home/dingofs/dingofs-test/helper-cleanup-20261103-nuzrley4/`，原始报告位于 `results/<suite>/<RunID>/report.json`。
- 本地快照、差异、核对脚本、原始事件和证据包：`/tmp/go-auto-helper-cleanup-20261103-nuzrley4/`。目录名称保留实施开始日期，现场验收日期为 11 月 4 日。
