# DingoFSTest 分布式文件系统测试架构设计分享

本文面向文件系统研发和测试工程师，介绍 DingoFSTest 当前的架构、关键设计取舍，以及这些设计如何支撑可信的自动化回归。建议分享时长约 30 分钟。

核心观点：分布式文件系统测试需要同时明确测试契约、建立独立预期、控制执行环境并保存证据。只有操作成功或最终读到正确数据，还不足以支撑一致性、缓存路径和持久性的结论。

## 1 为什么需要这样的测试架构

分布式文件系统向应用提供文件操作接口，背后却包含多个客户端、元数据缓存、数据缓存、远程缓存和持久化存储。同一个 read 成功，可能对应完全不同的数据来源；同一个 fsync 返回，也需要分别讨论跨客户端可见性和故障后的恢复能力。

测试因此面临四类问题：

| 问题 | 可能产生的错误结论 | 当前设计的应对方式 |
|---|---|---|
| 读写经过不同缓存层 | 数据正确就认为远程缓存命中 | 内容检查与缓存路径证据分开 |
| 多客户端观察存在时间差 | 无限重试后成功就认为一致性正确 | 显式一致性契约和有限收敛窗口 |
| 测试进程与挂载发生异常 | 环境错误被当作产品错误，或后续测试继续污染现场 | Helper 隔离、身份核验、Session 隔离 |
| 用例没有完整执行 | 没有报错就认为通过 | 必需检查项完整性与具体断言 |

当前项目主要承担确定性的功能、一致性、缓存路径和客户端恢复回归。支持主机清单和客户端实例绑定，以及一写多读的跨客户端场景。框架能对自有缓存成员执行信号终止与重启，如 `cache_node.sigterm_restart`、`cache_node.sigkill_restart`，也有覆盖特定写入顺序的双写端场景。MDS 或对象存储故障恢复、任意多写端并发历史的正确性判定超出这些用例的覆盖范围。

## 2 测试模型 Case Group Suite

框架将测试意图与运行配置分离。

| 概念 | 回答的问题 | 示例 |
|---|---|---|
| Case 测试用例 | 测什么，执行什么步骤，什么条件算通过 | 覆盖写可见性、rename 发布、fsync 崩溃恢复 |
| Group 测试配置组 | 用什么客户端和环境执行这些用例 | writer 与 reader、缓存 Profile、一致性契约 |
| Suite 测试套件 | 本次回归覆盖哪些配置组 | 四种缓存 Profile 下的跨客户端最终一致性套件（历史名称 `strict-cto-all`） |

一个 Case 可以在不同 Group 中复用，Suite 将这些配置组合成回归矩阵。例如，覆盖写场景可以分别运行在无数据缓存、本地读缓存、共享远程缓存和 writeback 配置下。复用的是语义检查，变化的是环境条件。

Suite 配置使用 `version: 3`，通过 `--group` 或 `--suite` 选择范围。也可以用 `--run-file` 指定运行清单。报告保留完整选择集合，缺能力或角色的用例记为 SKIP。至少一个用例通过、其余仅因能力缺失而跳过时，退出码仍可为 0。Suite 或版本 1 运行清单只有在退出码为 0 且所选项（含可选项）全部 PASS 时才标记 `suite_complete=true`。版本 2 清单按每条选择单独出报告，Suite 批次沿用相同规则，Group 批次及单挂载自测按用例结果验收。[运行清单](../multi-suite-runs.md)

用例定义与执行实现也有明确分工：

- `internal/cases/definitions/` 的 YAML 保存设计、步骤和检查契约。
- Go handler 实现实际操作与阶段顺序。
- `steps[].checks` 声明必须完成且通过的检查项；原 `verification` 块已移除。
- `parameters` 是 handler 的执行输入；预期长度和内容由这些参数生成。定义编入程序，修改 YAML 后需重新构建。

这一选择保留了复杂文件操作的编码能力，同时让用例的用途和判定条件可以被检索、展示和生成文档。固定语义放在 `design`，验收说明并入整体或步骤描述；实际验证字节数仅作为报告统计。

## 3 整体架构与职责分层

```mermaid
flowchart TD
    A[CLI 或 Go API] --> B[Config 配置解析与选择]
    B --> C[Runner 预检 编排 调度 汇总]
    C --> D[Environment Session 资源生命周期]
    D --> E[Attached 或 DingoFS Driver]
    C --> F[Case 操作步骤与语义]
    F --> G[Executor Helper 操作协议]
    G --> H[POSIX 操作与客户端挂载]
    F --> I[Check 独立预期与检查账本]
    C --> J[缓存组与缓存路径观测]
    I --> K[Report JSON、Markdown 与 JUnit]
    J --> K
    C --> K
```

Runner 管理执行顺序和结果，Environment 管理资源，Case 描述语义，Executor 执行操作，Check 判定契约。文件系统操作放在独立 Helper 中，使控制进程能够单独管理请求、超时和执行进程。

协议携带 RunID、SessionID、InstanceID、ActorID、序列号及版本信息。这些身份把一次操作关联到具体运行、配置组会话、用例实例和客户端角色，便于识别协议错误及追溯操作证据。

当前已经具备 Driver 接口和 POSIX 操作层，但环境准备、缓存指标和部分编排逻辑仍然具有明显的 DingoFS 特征。它提供了进一步抽象的基础，尚不能据此称为任意分布式文件系统的通用适配平台。

## 4 一次测试如何执行

```mermaid
sequenceDiagram
    participant U as CLI
    participant R as Runner
    participant S as Environment Session
    participant C as Case
    participant H as Helper
    participant V as Check
    participant P as Report
    U->>R: 选择 Group 或 Suite
    R->>R: 展开配置和用例选择
    R->>P: 保存完整待执行清单
    R->>R: 获取环境锁并执行在线预检
    R->>S: 准备组资源并核验客户端身份
    S-->>R: 返回资源身份
    R->>C: 调度用例及独立实例目录
    C->>H: 按阶段执行文件操作
    H-->>C: 返回数据 属性与操作证据
    C->>V: 提交独立预期与实际观察
    V-->>R: 返回检查结果
    R->>S: 清理或隔离资源
    R->>P: 汇总结果与证据
```

先保存完整待执行清单，可以让尚未执行的项目保持可见，避免中途失败后报告只呈现已经完成的部分。

组内普通文件用例复用已准备的客户端，各用例使用独立实例目录与 Helper。重挂载、恢复或缓存成员操作由 Runner 和 Session 按用例要求管理资源生命周期。

`plan` 不只是静态打印配置，还会探测配置所指环境；`run` 执行测试。因此演示 plan 时也需要准备可访问的环境。

## 5 第一项关键设计 显式一致性契约

Attached 复用已有挂载，Managed 管理客户端及其 Profile。两种模式按同一契约校验跨客户端的最终可见性。截断重写的静默与持续读取用例在窗口内产生不同的负载，并在同一边界核对最终大小与内容。判定和时间证据的解读见[一致性契约](../environment-yaml-configuration.md#一致性契约)。

跨主机组在 Case 开始前执行可逆访问探针。普通 writer/client2-reader 场景验证 client2 实际可读；`data.disjoint_pwrite` 等显式声明跨客户端写入需求的场景还验证 client2 实际可写。判断以真实操作 errno 为准，UID/GID、补充组和配置 mode 仅作为诊断证据；框架不会自动修改账号、ACL 或远端权限。

Attached 的 plan/run 报告记录挂载身份、Helper 运行身份以及经过脱敏的 `config_file` 快照。未声明或无法读取的配置在报告中记为 `unknown`。

### 发布基线、窗口内读取与最终判定

多客户端 Group 的契约固定为 `final-consistency`，窗口为 10 秒。以 `data.overwrite_visibility` 为例，读端先在窗口内读到完整 v1，建立覆盖前的基线。写端发布 v2 后重新计时，静默读端等待边界再打开文件。持续读取变体 `data.truncate_append_continuous_visibility` 则在重写后的窗口内反复打开文件，记录中间状态。两种负载均以满 10 秒后新发起的完整观察轮判定最终状态。[观察实现](../../internal/cases/visibility.go)

同一轮按用例要求采集内容、长度、属性或目录清单。报告中成功的边界检查值为逻辑窗口 10 秒，`round_started_elapsed` 和 `elapsed` 分别记录实际发起和完成时刻。由此可以判断边界时的状态，首次可见时刻和边界以后的稳定性需要额外取证。

## 6 第二项关键设计 独立预期与检查账本

测试数据由 seed、对象标识、generation 和 offset 确定生成。预期内容可以独立重建，不需要先从被测文件系统读取一份数据作为正确答案。

例如覆盖写测试使用不同 generation 生成 v1 和 v2。读端返回数据后，可以明确识别完整旧版、完整新版以及非法内容，而不只是比较两次读取是否相同。

Check Ledger 管理每个用例的检查契约：

1. 必需检查项必须全部完成。
2. 不允许未知或重复的检查项。
3. 长度、内容或摘要须匹配根据输入参数独立生成的预期值；验证字节数仅作统计。
4. 必需检查未完成、断言失败或执行出错时，不能判定 PASS。

这使“测试完整性”成为运行时约束。提前返回、漏掉验证和仅检查长度等问题，不容易静默变成绿色结果。

## 7 第三项关键设计 区分数据正确与缓存路径正确

读取内容正确，无法单独说明数据来自本地缓存、远程缓存还是对象存储。项目因此将内容检查和路径观测分开。

缓存相关用例根据具体场景收集基线、测量窗口和指标变化，记录本地缓存、远程缓存、对象存储以及 writeback stage 的证据。指标需要能够归因到本次操作，因此这些用例采用独占调度，减少其他用例的干扰。

以 writeback 恢复为例：

- 恢复后完整内容正确，说明本次恢复读取满足数据检查。
- 故障前观察到待上传 stage，才有基础讨论待上传数据恢复。
- 需要验证 stage 重放的用例，如果没有相关前置证据，应给出证据不足的结论。

严格 fsync 崩溃恢复也会记录 stage 证据；没有故障前非零 stage 时，不能额外宣称验证了待上传块重放。

## 8 第四项关键设计 资源生命周期与所有权

| 模式 | 环境来源 | 适用场景 |
|---|---|---|
| Attached | 已有挂载 | 在现有客户端上验证语义，可通过远程 Helper 执行 |
| Managed | 框架创建专用客户端 | 控制参数、挂载、重启和客户端崩溃 |

双客户端测试需要确认 writer 和 reader 指向同一文件系统，同时确实是独立客户端挂载。仅仅提供两个目录路径，不能满足这个前提。

Session 保存资源身份和操作日志，并管理准备、运行、关闭和隔离。资源状态不明时隔离配置组，避免后续用例在不可信的环境上继续执行。

重挂载和恢复场景通过所有权标记、目录集合、内容摘要等条件控制清理权限的重新获取。客户端崩溃使用 pidfd 定位本组拥有的 writer，确认退出后再进行恢复；不会回退到直接向裸 PID 发送信号。

这些机制的目的不仅是清理资源，也是在保证测试可解释性：明确故障发生在哪个客户端、恢复使用了什么缓存，以及最终由谁负责清理。

## 9 示例 从 fsync 到客户端崩溃恢复

正式用例 `data.fsync_crash_recovery` 的主流程为：

1. 在 Managed 环境中准备专用 writer 和 reader，建立所有权标记。
2. writer 写入 16 MiB 确定性内容，执行 fsync 并关闭文件。
3. 通过 pidfd 向本组 writer 发送 SIGKILL，确认进程退出。
4. 复用原 writer 缓存重启，启用全新 reader。
5. 新 reader 在恢复后的 10 秒边界检查摘要、读取长度、EOF、文件大小和 mtime，并记录结果。

该场景的故障边界是专用 writer 客户端进程。判断某次集群运行是否通过，需要核对对应报告中的进程身份、恢复步骤和读端检查结果。[用例定义](../../internal/cases/definitions/data/fsync_crash_recovery.yaml)

项目另外提供普通 close 后崩溃和未关闭 FD 时崩溃的诊断用例。它们没有执行 payload fsync，完成观察时记录 `OBSERVED`，保存完整、部分、空、缺失或读取错误等现象，不把这些结果计为持久性 PASS。

## 10 调度策略与结果模型

`group_jobs` 限制同时执行的 Group 数，`jobs` 限制同组并行用例数，两者默认 1、范围 1 至 4。共享固定客户端的 Group 串行使用该资源，启用动态运行时的 Group 可按同名配置创建独立客户端。组内按用例 ID 和版本审核并行资格，例如 `fs.smoke`、`data.overwrite_visibility` 和 `data.disjoint_pwrite` 的 v1 可并行，共享计数器、生命周期操作及未审核版本独占执行。[组内调度策略](../../internal/runner/concurrency_policy.go)

跨组并发与组内并发分别审核：已审核的命名空间用例可以在独立客户端上并行，缓存组/成员共享会限制并行，进程故障及未审核场景使用全局屏障。客户端生命周期的独占范围覆盖本次租用资源，完成清理后才释放。详见 [Group 并行执行与客户端资源](../group-parallel-execution.md)。

普通断言失败后可继续其他用例。用例 ERROR、清理错误或资源安全错误会停止该组派发，通知在途用例取消，等待它们退出并隔离相应资源。跨组调度在 Group 收尾后检查 `Quarantined` 状态和清理错误。有任一项时，本轮不再分配该组使用的资源。普通 Group 仍可使用健康的独立资源，所有候选资源均不可用时记为 `Blocked`。全局独占 Group 触发隔离时，所有尚待调度的 Group 都会被阻断。[跨组调度](../../internal/runner/group_schedule.go)

| 结果或状态 | 含义 |
|---|---|
| PASS | 必需检查完成并通过 |
| SKIP | 环境不具备用例所需能力或角色，记录缺失项与原因 |
| FAIL | 观察到目标语义或内容断言不满足 |
| ERROR | 协议、执行、框架或清理等发生错误 |
| INCONCLUSIVE | 必要检查或证据不足，无法得出通过结论 |
| OBSERVED | 完成诊断观察，不声明持久性通过 |
| Blocked | 组准备或前提受阻，是环境组状态，不应混作产品断言失败 |

JSON 保存用例定义、配置摘要、资源日志、操作证据和耗时，Markdown 按步骤展示检查，JUnit 供 CI 读取。含 OBSERVED 的报告覆盖不完整，JUnit 将诊断观察呈现为非绿色。退出码按优先级取值：取消为 130，框架或清理错误为 2，断言失败为 1，剩余未能判定（含 OBSERVED）或无用例通过为 3。[退出码与覆盖判定](../../internal/report/model.go)

## 11 设计取舍与演进空间

| 当前选择 | 获得的收益 | 代价或边界 |
|---|---|---|
| Go handler 配合 YAML 定义 | 能表达复杂操作，同时提供可读契约 | 说明参数与实现需要同步维护 |
| 独立 Helper 执行文件操作 | 控制流程与执行进程分离 | 协议、取消与清理逻辑更复杂 |
| 同组复用客户端 | 降低环境准备成本 | 客户端缓存状态可能延续，用例须明确预热与基线 |
| 保守并发策略 | 减少生命周期和指标干扰 | 大规模回归吞吐受限 |
| 保存身份与证据 | 结果可追溯，便于复盘 | 报告结构和维护成本增加 |

后续可以优先考虑三个方向，以下为架构建议：

- 将 Runner 中按具体 Case ID 分支处理证据的逻辑逐步收敛为能力声明或证据接口，降低增加用例时对编排核心的修改量。
- 加强用例定义与 handler 的参数一致性约束，减少文档与实现漂移。
- 在现有确定性回归基础上，单独建设多写者并发历史验证及 MDS、存储后端故障测试，并定义相应的判定模型和资源所有权边界。

这些扩展需要新的测试模型和验证证据，不能仅通过提高 jobs 或增加随机操作来替代。

## 12 分享演示与源码阅读入口

建议时间分配：问题与测试模型 5 分钟，架构与执行流程 5 分钟，四项关键设计 12 分钟，恢复示例和边界讨论 8 分钟。

可以先展示用例契约，再展示配置选择：

```bash
./bin/dingofs-test-runner cases list
./bin/dingofs-test-runner cases show data.overwrite_visibility
./bin/dingofs-test-runner cases validate
```

先按部署设置共享锁目录，再对可访问的环境演示在线预检。[环境锁配置](../environment-lock.md)

```bash
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks
./bin/dingofs-test-runner plan \
  --config configs/suites/managed/strict-close-to-open.yaml \
  --environment configs/environments/40-dingostore.yaml \
  --suite strict-cto-all --describe
```

真实执行需要有效客户端、挂载与集群；普通 `go test ./...` 验证框架自身，默认不连接集群。框架测试通过与被测产品通过真实场景验收，是两类不同结论。

| 阅读入口 | 重点 |
|---|---|
| [README](../../README.md) | 当前能力与验收边界 |
| [配置与执行说明](../environment-yaml-configuration.md) | 环境、配置组与套件使用方式 |
| [用例设计说明](../../internal/cases/README.md) | 具体步骤、语义与通过条件 |
| [Runner](../../internal/runner/run.go) | 运行编排及结果汇总 |
| [环境 Session](../../internal/environment/session.go) | 生命周期、资源日志和隔离 |
| [执行协议](../../internal/executor/protocol.go) | 操作与身份传递 |
| [数据生成](../../internal/check/payload.go) | 独立确定性预期 |
| [检查账本](../../internal/check/ledger.go) | 必需检查与结果判定 |

分享结束时可以围绕三个问题展开讨论：测试究竟承诺了什么语义，当前证据是否足以支持结论，以及失败之后是否能够重建当时的环境和操作过程。

跨主机资源模型、远程 Managed 及当前故障取证边界详见[客户端拓扑说明](../client-topology.md)。

客户端角色与能力要求集中在 Go 用例注册项，YAML 保留参数、步骤、检查项和其他用例说明。Group 提供实际客户端端点与配置；多读端用例绑定全部已配置 reader，执行前仍校验独立挂载及文件系统身份。CLI 和生成目录从注册项展示这些要求，YAML 导出保持定义 schema。
