# Crash diagnostics execution plan

Spec: ../specs/2026-11-06-crash-diagnostics-design.md

使用writing-plans、executing-plans、test-driven-development，最终独立review；用户已确认直接实现，不重复审批。

- [x] Report：先测OBSERVED退出码/JUnit/诊断汇总，与PASS分离及错误优先级，再实现状态及字段。
- [x] Executor：真实helper验证write-open所有Final=false、FD保持、无sync/release/close；实现复用已有write协议的方法。
- [x] Cases/Runner：独立预期、一次观测和分类单测先失败再实现；复用故障生命周期，诊断禁用回收、支持open FD，保留错误证据。集成验证两边界的帧顺序、故障失败保留、部分/空/缺失/错误结果不提升PASS。
- [x] 配置/文档：Managed限制、独占策略；4严格/8诊断/12组合的独立场景矩阵和端口检查，catalog同步。
- [x] 全量与相关race、构建、独立review修复重要问题；归档证据和现场未验证状态。

Pre-flight: open-unsynced必须在CrashWriter成功后才终止旧helper；故障失败清理可直接SIGKILL自有helper，禁止协议close，但原结果仍ERROR。Runner diagnostic记录由CaseContext传递；仅ledger完成且观测完成才OBSERVED。Report.ExitCode控制suite_complete/JUnit均不得把OBSERVED变PASS。诊断不使用Reclaim，避免缺失/空文件被握手错误替代。

Ruling: 继续在当前无Git的工作目录实现，先保存源码快照至 `/tmp/go-auto-crash-diagnostics-current` 指向目录；代价是无分支隔离与提交，保留回滚依据。

## Ledger

- Task1: OBSERVED原为未知状态，退出码2断言先失败；实现后OBSERVED与PASS混合仍退出3、JUnit不变绿、错误优先级与独立汇总通过。Observed不贡献VerifiedBytes。
- Task2: 为Supervisor增加普通write保持FD方法，无新协议操作；真实helper的/proc FD及Final=false检查通过。Event新增Final证据并深拷贝。首次执行遇到并行迁移的编译中间态，未把编译失败作为该功能缺失的RED证据。
- Task3: case缺失断言先失败；20个边界/结果组合通过。Runner原缺回调时集成失败，接入后两边界各FULL/PARTIAL/EMPTY/MISSING/OTHER_CONTENT/故障失败共12组合通过。普通helper清理超时先观察到错误OBSERVED，再修正为ERROR且保留原始观测。
- Task4 Ruling: 工作区同时进行配置version 3及Scenario→Case迁移，保留其改动。本次新建独立version3 `40-crash-diagnostics.yaml`，含4严格/8诊断/12组合入口，不覆盖原严格配置。代价是新文件复制四种严格组定义，后续模式调整须同步。新配置删除迁移后不再支持的run.coverage；static config+新矩阵测试通过。
- Prerequisite: 并行迁移临时将executor测试的case元数据引用改为不存在的GroupName，按当前模型CaseName修正一处测试引用；未回退迁移逻辑。后续编译中间态和旧fixtures失败分别留日志，不伪装为本次新增功能通过。
- Independent review: 一项Important——最终Session.Close失败仍计OBSERVED。新增final-cleanup-error夹具先证明status OBSERVED/summary observed=1错误，再将已完成诊断降为ERROR并保留raw字段、汇总为errors。次要的helper清理与原错误合并优先级也统一在诊断中强制ERROR。无其他重要问题，实际FUSE及并行迁移未审查。
- Final verification: 配置迁移编译已恢复；最终 `go test -buildvcs=false ./...` 所有非POSIX包通过，仅两个原有HTTP socket测试被sandbox阻止。排除该两项后余下POSIX测试通过。新增相关executor/cases/report/runner race全部通过；44项catalog validate、生成文档check、version3四模式及Attached拒绝测试通过。CGO_ENABLED=0构建完成并更新本地CLI。
- Final evidence: 20个case边界/结果单元组合，12个生命周期边界/结果组合及两种清理失败回归；这些是本地夹具和真实helper协议验证。现场plan8项均BLOCKED、退出码2，未启动实际客户端故障用例。OBSERVED诊断不会提升为fsync PASS；留待现场的任务保持待验证。
