# DingoFSTest 自动化测试框架设计

一个客户端覆盖写入一个文件，另一个客户端读到了新内容。要判定跨客户端测试通过，还要确认两端使用同一文件系统上的独立挂载，读操作发生在约定的时刻，读出的字节符合预先生成的期望。DingoFSTest 将这三件事分别交给环境预检、用例和检查账本。这样，同一条用例既能在已有挂载上执行，也能用于比较不同缓存配置。

本文面向编写用例、维护运行器和使用报告做回归验收的工程师。实现基线为 `cecd584`。核对某次运行时，可用报告中的实际观测对照[读写、缓存和恢复的判定依据](#3-读写缓存和恢复的判定依据)。命令速查见[项目 README](../README.md)。

维护执行引擎时，请参阅[第二阶段解耦方案与审计清单](execution-engine-decoupling.md)，了解已完成的 fsync 试点、后续改造顺序和回归验收方法。

## 1. 从配置到一次可判定的测试

以跨客户端覆盖写为例，`consistency/close-to-open.yaml` 的 `close-to-open` 套件让同一条用例在五种缓存配置下回答同一个问题。

| 对象 | 它决定什么 | 在这套回归中 |
| --- | --- | --- |
| Case（用例） | 做哪些操作，怎样算通过 | `data.close_to_open_overwrite_visibility` 让写端覆盖旧版文件，读端在发布后 10 秒边界重新打开，核对新版内容和属性。[用例定义](../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) |
| 客户端配置 | 各个角色使用哪种客户端参数预设 | 例如 `dual.local-read.stage-off` 为两端选择本地读缓存。client1 写入，client2 观察。[客户端配置矩阵](../configs/profiles/topologies/dual-client.yaml) |
| Suite（套件） | 选哪些 Case 和环境配置 | `close-to-open` 在一条覆盖规则中用 `profiles: [dual.no-cache.stage-on, dual.local-read.stage-off, dual.shared-remote.fill-on-write, dual.local-writeback.default-suffix, dual.layered-cache]` 选出五套配置，各运行相同的七个 Case，每个 Case 与配置组合有独立结果。[套件配置](../configs/suites/consistency/close-to-open.yaml) |

运行时，Runner 将选中的 Group 展开为用例实例，再按资源条件调度。

```mermaid
flowchart TD
    A["CLI 或 Go API"] --> B["展开环境、Profile、Group 和 Suite"]
    Y["用例 YAML 与 Go 注册表"] --> C["匹配角色、能力和检查契约"]
    B --> C
    C --> D["Runner 保存本次选择清单"]
    D --> E["获取环境锁，探测实际资源"]
    E --> F["调度 Group，准备客户端会话"]
    F --> G["已展开的步骤或场景 handler 驱动 Helper"]
    G --> H["文件操作结果、属性和观测数据"]
    H --> I["比较独立预期，记录必需检查"]
    I --> J["汇总用例、清理状态和覆盖结果"]
    F -->|会话关闭或隔离| J
```

| 对象 | 它决定什么 | 实现入口 |
| --- | --- | --- |
| Environment、Profile | 环境提供主机、客户端身份、挂载或程序位置。Managed 客户端可通过 `base_config` 引用节点上的基础文件。Group 选择缓存 Profile，Runner 填入本次目录和端口，并在报告中记录基础文件和生成文件的快照。 | [组件配置文件](environment-yaml-configuration.md#组件配置文件)、[配置展开](../internal/config/unified.go)、[Profile 加载](../internal/config/profile_files.go) |
| 用例 YAML、Go 实现 | v2 按 YAML 中展开的步骤顺序调用 Go 动作，编译时检查角色、参数和必需检查键。v1 由对应的 Go handler 决定操作顺序和取证时机。 | [定义模型](../internal/cases/definition.go)、[步骤编译](../internal/cases/definition_compiler.go)、[用例注册表](../internal/cases/registry.go) |
| Session、Helper | Session 负责组内资源的准备、身份和关闭。Helper 在目标主机执行文件操作，协议用运行、会话、实例及角色身份关联请求和证据。 | [环境会话](../internal/environment/session.go)、[Helper 协议](../internal/executor/protocol.go) |
| 检查账本、Report | 账本按当前用例契约记录预期与实际。Report 另行汇总用例判定、组错误、清理和覆盖，让调用者能判断整次运行是否可验收。 | [检查账本](../internal/check/ledger.go)、[报告模型](../internal/report/model.go) |

### 三个入口的职责

- **`validate` 离线验证配置。** 适合在 CI 中提前发现未知字段、无效用例引用或不兼容的配置组合。Suite 使用 `version: 4`，环境 Profile 参与能力匹配和批次生成。运行跨文件回归时，run-file v1 通过 `--environment` 为所有选择指定同一环境，run-file v2 在每个批次内指定环境并逐批执行。[配置校验入口](../internal/cli/configuration.go)、[单环境 run-file](../internal/config/run_file.go)、[分批 run-file](../internal/config/run_sequence.go)
- **`plan` 探测环境。** 获取环境锁后核查当前主机、挂载或运行前提，返回每一项的适用性。`READY` 表示具备执行条件，`SKIP` 表示缺少声明的能力，`BLOCKED` 表示预检受阻，`MISSING` 表示套件的必选项未被选入。使用 `--upgrade` 预览升级时，待升级后核验的项目标为 `PENDING_UPGRADE`。[计划生成](../internal/runner/plan.go)
- **`run` 执行并留下证据。** Runner 先写入所选实例及缺失必选项的占位记录，再获取环境锁、复核资源、调度和回收。哪怕准备阶段失败，已经写出的清单也能回答“原定要跑什么”。`run` 独立处理本次环境状态，可以直接调用。Go API 的 `Plan`、`Run` 同样委托给 Runner。[执行入口](../internal/runner/run.go)、[公共 Go API](../dingofstest.go)

## 2. 客户端所有权决定执行边界

在双客户端用例中，写端和读端各有一个 Helper 和一个独立挂载。实线表示用例发出请求后，文件操作到达 DingoFS 的路径。虚线表示 Session 对挂载的准备与核验。组内复用、重启和关闭的规则见 [Session 设计与生命周期](session-design.md)。

```mermaid
flowchart TB
    subgraph Control["控制端"]
        Runner["Runner"] --> Case["Case 按角色发起操作"]
        Runner --> Session["Group Session"]
    end
    subgraph Writer["client1 · 写端"]
        WH["写端 Helper"] -->|写入| WM["写端挂载"]
    end
    subgraph Reader["client2 · 读端"]
        RH["读端 Helper"] -->|读取| RM["读端挂载"]
    end
    Case -->|写请求| WH
    Case -->|读请求| RH
    Session -. "准备与核验" .-> WM
    Session -. "准备与核验" .-> RM
    WM --> FS[("同一 DingoFS 文件系统")]
    RM --> FS
```

| 设计问题 | Attached | Managed |
| --- | --- | --- |
| 谁准备客户端 | 使用者提供可写的实际挂载根。单端自测可直接传 `--mount`，配置化运行通过 `client1`、`client2` 等引用环境实例。 | 环境描述主机、程序和工作目录，Group 选择客户端及 Profile。Runner 准备组专用客户端，组内用例复用它们。 |
| 能验证什么 | 单端读写、已有独立客户端间的可见性，以及具备观测条件的缓存用例。预检会核验双端挂载的文件系统、根及身份。 | 除普通读写外，可安排参数对照、重挂载和具备故障注入能力的恢复用例。具体适用性还取决于角色数、客户端位置和专用资源。 |
| 结束时怎么处理 | 原有客户端和挂载归外部管理。框架按实例清理获准清理的测试数据，失败现场可保留。 | 会话记录启动意图和实际获得的资源，关闭时逆序回收自有客户端。文件系统另行配置为复用已有文件系统或按组创建测试文件系统。 |

若 writer 和 reader 实际落到同一挂载，读到新内容也不能证明跨客户端可见性。Runner 对配置化的双端组核对文件系统来源、挂载根、主机和挂载身份，对要求跨主机的组还要确认主机确实不同。启动、通信和回收错误进入错误或隔离路径。能力跳过由用例声明的要求和环境实际提供的能力决定。[挂载身份校验](../internal/runner/plan.go)、[能力匹配](../internal/applicability/)、[文件系统生命周期](filesystem-lifecycle.md)

当 `client1` 和 `client2` 位于不同主机时，Runner 在用例开始前实测共享目录的访问权限。`client1` 写入探针文件，`client2` 从自己的挂载读回并核对内容。如果组中有 `data.disjoint_pwrite` 等要求跨客户端写入的用例，`client2` 还要创建自己的探针文件。预检结束时清理探针。权限不足时，报告保留失败的操作、errno 和两端 Helper 的进程身份，便于按实际执行账号排查。[跨主机访问预检](../internal/runner/cross_host_preflight.go)、[Helper 设计与执行流程](helper-design.md)

### 并发和故障隔离

```mermaid
flowchart TB
    Scan["检查候选资源、并发名额和独占要求"]
    Scan -->|无健康候选| Blocked["记录 Blocked"]
    Scan -->|资源占用、并发已满或需独占| Wait["等待在途 Group 收尾"]
    Wait -. "重新检查" .-> Scan
    Scan -->|可调度| Run["占用资源，执行用例并清理"]
    Run -->|正常收尾| Release["释放资源，后续 Group 可用"]
    Run -->|被隔离或清理出错| Quarantine["本轮停用该组资源"]
    Quarantine -->|全局独占 Group| Stop["阻断所有待调度 Group"]
```

| 范围 | 控制机制 | 设计原因 |
| --- | --- | --- |
| 两个独立任务 | 在线 `plan` 和 `run` 按环境 ID 获取共享锁。Attached 和 Managed 使用同一环境时共用锁。 | 两个任务可能共用客户端、缓存池或计数器，测试目录独立仍会互相干扰。[环境锁](../internal/runner/environment_lock.go) |
| 一个任务内的多个 Group | `group_jobs` 是并发上限。调度器根据候选客户端及资源占用决定能否同时启动，清理完成后再释放相应资源。 | 隔离效果取决于实际资源冲突。为两个 Group 配置不同名称并不足以证明它们能并行。[Group 调度](../internal/runner/group_schedule.go) |
| 一个 Group 内的多个 Case | `jobs` 限制连续可并行用例的并发数。并发策略按用例 ID 和定义版本审核，独占项构成屏障。单条用例内部仍可组织多客户端操作。 | 读写私有文件与观测共享计数器需要不同的隔离条件。增大并发上限也应保留这些条件。[版本化并发策略](../internal/runner/concurrency_policy.go)、[Case 调度](../internal/runner/case_schedule.go) |

读到旧内容会让断言失败。只要客户端身份明确、实例清理成功，下一条用例仍可复用这组客户端。执行、清理或资源安全出错时，Runner 停止本组派发，取消并等待在途任务。例如卸载失败后，原挂载可能仍在使用，框架会保留现场并隔离相关资源。其他普通 Group 仍可选用健康的独立资源。[组结果与隔离](../internal/runner/group_outcomes.go)、[环境恢复说明](environment-lock.md)

## 3. 读写、缓存和恢复的判定依据

| 要验证什么 | 通过需要哪些证据 | 缺少证据或出现反例时 |
| --- | --- | --- |
| 跨客户端覆盖写对读端可见 | 独立读端在发布后 10 秒边界重新打开文件，读到预期的完整新版。两端 stat 大小均等于预期长度，mtime 一致。 | 边界仍读到旧版记为 `FAIL`。仅漏记必需检查时，账本记为 `INCONCLUSIVE`。[覆盖写示例](#跨客户端覆盖写如何取证) |
| 本次读取命中远端缓存 | 读回内容和长度正确。与静默期基线相比，测量时远端读取字节和命中数均增加，本地读取量和远端未命中数均无增量。 | 可归因的窗口中出现本地读取或远端未命中，路径检查为 `FAIL`。静默期有背景流量、计数器重置或无法归因时为 `INCONCLUSIVE`。[远端读取用例](../internal/cases/definitions/cache/remote_read.yaml) |
| writeback 待上传块在重启后重放 | 记录旧写端停止时仍待上传的块 ID。新写端复用原缓存，观察到这些块上传成功、队列排空，并由独立读端校验完整内容。 | 即使恢复后内容正确，若没有观测到待上传块，重放结论仍为 `INCONCLUSIVE`。[writeback 重放用例](../internal/cases/definitions/data/writeback_restart_recovery.yaml) |

<a name="3-如何设计预热后的跨客户端覆盖写用例"></a>

### 跨客户端覆盖写如何取证

在 `data.close_to_open_overwrite_visibility` 中，读端先读过旧版。用例分别观察普通 close 和 fsync 后 close 两种发布方式下，读端在约定时刻读到的版本。

```mermaid
sequenceDiagram
    participant C as 控制端 Go handler
    participant W as client1 写端 Helper
    participant R as client2 读端 Helper
    participant L as 检查账本
    loop v1 预热、v2 覆盖、v3 同步覆盖
        C->>W: 写入当前代，按阶段完成发布，再 stat
        W-->>C: 写入结果、写端大小和 mtime
        C->>L: 用预期长度核对写入字节数与写端大小
        Note over C,R: 从发布完成起算，读端静默等待 10 秒边界
        C->>R: 重新打开并读取，再 stat 同一路径
        R-->>C: 读端内容、大小和 mtime
        C->>L: 核对预期字节、长度及两端属性
    end
```

1. **构造预期。** 默认每代数据为 1 MiB，按 seed、对象名、代数和偏移生成。v1、v2 通过写入并关闭发布，v3 在同一个打开的文件上完成写入、fsync 和显式关闭。每代都先核对写入字节数，并把写端 stat 大小与预期长度独立比较。[测试数据生成](../internal/check/payload.go)、[覆盖写 handler](../internal/cases/close_to_open_overwrite.go)
2. **固定观察时机。** 本例在各代发布完成后静默等待，在 10 秒边界启动读操作，随后采集读端属性。handler 核对完整内容、读取长度和读端 stat 大小，并比较两端 mtime。观察记录以发布为计时原点，`round_started_elapsed` 记录本轮开始时刻，`elapsed` 包含读取与 stat 全部完成的耗时。旧 ID 中的 `close_to_open` 沿用历史命名，本例验收的是边界时这一轮观察到的最终状态。[一致性观察实现](../internal/cases/visibility.go)
3. **解释失败。** 即使两端 stat 恰好都返回相同的错误长度，独立的长度预期仍能检出问题。若边界读到完整 v1 而预期是 v2，这是目标语义失败。若传输中断以致读不到结果，应追查执行错误。若 handler 漏记一个必需检查，账本会给出证据不全。以上三种情况对应不同的排查方向。[检查完成规则](../internal/check/ledger.go)、[运行错误分类](../internal/runner/run.go)

### 如何把缓存命中归因到一次读取

同一 Group 复用客户端，缓存状态可能从上一条用例延续下来。`cache.remote_read` 预热后先观察一段静默期，确认计数器没有变化。它以静默结束时的快照为起点，执行一次直接读取，再采集快照计算增量。若期间挂载身份或客户端版本改变，这些计数器就失去了共同的比较基准。[用例实现](../internal/cases/remote_cache.go)、[路径判定](../internal/cachepath/evaluate.go)、[不可归因窗口的反例](../internal/cachepath/evaluate_test.go)

### 如何判读客户端恢复结果

读客户端崩溃报告时，先核对故障前最后一个成功的文件操作。对已经完成 fsync 的写入，可以验证其恢复结果。对仅 close 或仍打开的数据文件，诊断用例记录实际看到的状态。

| 要验证什么 | 故障或重启前提 | 恢复后如何判定 |
| --- | --- | --- |
| 已经确认的 fsync 写入能否经受 writer 崩溃 | Managed writer 写入默认 16 MiB 的确定性数据，完成 fsync 和关闭，记录大小与 mtime。Runner 核验所有权，通过 pidfd 向本组 writer 发送 SIGKILL 并确认退出。 | writer 复用原缓存，reader 使用全新缓存。在恢复后 10 秒边界，reader 重新打开文件，核对摘要、读取长度、EOF、大小和 mtime。通过时，结论限于这次客户端进程故障。[fsync 崩溃恢复用例](../internal/cases/definitions/data/fsync_crash_recovery.yaml) |
| 普通 close 或文件仍打开时崩溃，reader 会看到什么 | 两类诊断用例都在数据文件尚未执行 fsync 时终止 writer，分别保留已关闭和未关闭两种条件。 | 新 reader 记录完整、部分、空文件、路径缺失或读取错误等实际结果。完成诊断记为 `OBSERVED`，持久性验收使用上面的 fsync 用例。[普通 close 诊断](../internal/cases/definitions/data/close_only_crash_diagnostic.yaml)、[未关闭文件诊断](../internal/cases/definitions/data/open_unsynced_crash_diagnostic.yaml) |

## 4. 报告如何支持回归验收

运行过程中，`check.Ledger` 接收 YAML 契约声明的检查键。全部必需项记录且通过才能得到账本级 `PASS`。发现断言不满足时为 `FAIL`，仅缺少证据时为 `INCONCLUSIVE`，未知或重复键产生账本错误。Runner 再结合执行错误、能力跳过和诊断结果汇总用例。[账本实现](../internal/check/ledger.go)、[结果模型](../internal/report/model.go)

### 从报告追溯证据

CI 读取每份报告时，先看本次选择范围。多环境运行清单中的每个批次单独判定。

```mermaid
flowchart TB
    Scope["读取报告的 selection_scope"]
    Scope -->|单挂载或单 Group| Cases["按退出码和所选用例结果验收"]
    Scope -->|suite 或 run-file| Exit["检查退出码"]
    Exit -->|非 0| Incomplete["suite_complete = false"]
    Exit -->|0| All["逐项核对入选用例，含可选项"]
    All -->|含 SKIP| Incomplete
    All -->|全部 PASS| Complete["suite_complete = true"]
```

| 要回答的问题 | 使用的产物 | 判读方式 |
| --- | --- | --- |
| 一条用例当时实际检查了什么 | `report.json`、`report.md` | JSON 保存用例定义快照、版本和摘要，以及本次检查与可用的观察证据。Markdown 根据这份快照展示步骤，同一份 JSON 可在离线环境重新渲染。[报告写入](../internal/report/json.go)、[离线渲染命令](../cmd/dingofs-test-runner-report/main.go) |
| 一套回归能否放行 | 进程退出码、`report.json` 的 `suite_complete`，以及供 CI 展示的 `junit.xml` | 例如，套件中一项 PASS、另一项因能力不足而 SKIP，进程可以退出 0。此时 `suite_complete=false`，报告会保留跳过的实例及原因。[汇总条件](../internal/runner/run.go)、[分批执行](../internal/cli/run_sequence.go)、[JUnit 映射](../internal/report/junit.go) |
| 当前定义有哪些历史验收证据 | 40 集群离线验收台账 | 台账核对用例 ID、定义版本和报告原始定义摘要。提供契约摘要的报告按执行契约匹配。对缺少契约摘要的迁移前报告，旧定义摘要及当前契约须匹配同一条冻结迁移记录。同一当前定义存在多个结果时，FAIL 优先，其次是证据不充分，再是 PASS。只有旧定义的证据时，当前定义记为未执行。[台账与证据分类](../internal/acceptance/ledger.go) |

排查一次失败时，先确定 Group、Case、运行 ID 和实例 ID，再沿对应的定义快照、检查键、操作事件和清理记录定位原因。CI 可用退出码区分断言失败（1）、执行或清理错误（2）、覆盖或证据不完整（3）和取消（130）。同一次运行里，执行错误的优先级高于断言失败。[退出码规则及测试](../internal/report/model_test.go)

复现一次历史 PASS 时，还要对照执行程序。定义摘要来自 YAML 原始字节，单独修改 Go handler 可以保持同一份定义摘要。台账工具的 `--program` 会计算生成台账时传入的二进制的 SHA-256。要认定某次测试使用了这个构建，还需要比对该次运行留存的二进制或构建摘要。[台账来源与构建摘要](../internal/acceptance/ledger.go)

<a name="6-扩展与验证"></a>

## 5. 扩展与验证

[普通用例的两份 YAML 示例](case-authoring/README.md)展示了从草稿到计划的完整步骤。简写在每步用 `checks` 列出中文通过条件。[步骤编译器](../internal/cases/compact.go)分配步骤 ID，并按[检查名称](../internal/cases/compact_checks.go)核对动作所需的系统调用结果和账本检查。草稿校验与内置目录使用同一套校验与绑定逻辑。

设计新测试时，先写清“谁发布、何时发布、谁观察、什么结果构成失败”。这四个答案能帮助维护者判断需要改哪一层。

| 新需求 | 改动位置 | 应验证的边界 |
| --- | --- | --- |
| 用现有动作构造不同的功能用例 | 新增 Case YAML，按实际顺序写动作和检查。将 ID 加入目标 Suite 的 `cases`，用 [`matrix`](matrix-quickstart.md) 选择配置。 | 预览展开结果，确认每步的执行端、顺序、参数和检查项。 |
| 在另一种缓存配置下验证同一条读写语义 | 在 Suite 选择对应 Profile 和原 Case。 | 两组应使用相同检查契约，报告中能分辨各自的有效配置和执行结果。 |
| 相同操作在不同读取时机下有不同验收意义 | 新建 Case，选择对应时机的动作。现有动作无法表达时，再开发 Go 动作并校验采样时机。 | 例如截断重写的[静默读](../internal/cases/definitions/data/truncate_append_visibility.yaml)和[持续读](../internal/cases/definitions/data/truncate_append_continuous_visibility.yaml)应分别保留证据，避免把持续读取产生的缓存状态算作静默等待的结果。 |
| 需要在 rename 或 unlink 前后使用同一个已打开文件 | 将持有句柄的操作放进 Helper，Case 按步骤调用，再补协议与生命周期测试。 | 即使同一路径后来指向别的 inode，旧句柄仍须操作原对象。应覆盖重复打开、错误释放及取消等失败路径。[已打开文件的协议测试](../internal/executor/held_fd_integration_test.go) |

对新 Case，用错误内容、错误属性或缺失检查构造反例，验证实现能给出预期失败。只有隔离目录、客户端生命周期和共享指标都允许独立执行时，才将相应版本列入并行清单。[用例设计与实现](../internal/cases/README.md)、[并发规则](group-parallel-execution.md)

在仓库根目录执行以下命令，可离线检查上文实例的定义、套件配置和四项关键行为。

```bash
go run -buildvcs=false ./cmd/dingofs-test-runner cases show data.close_to_open_overwrite_visibility
go run -buildvcs=false ./cmd/dingofs-test-runner validate \
  --config configs/suites/consistency/close-to-open.yaml \
  --environment configs/environments/40-dingofs-DingoStore.yaml
go test -count=1 -buildvcs=false \
  -run '^(TestFinalConsistencyQuietRead|TestLedgerVerdicts|TestScheduleCasesExclusiveBarrier|TestExitCode)$' \
  ./internal/cases ./internal/check ./internal/runner ./internal/report
```

上述检查验证定义和软件行为。现场验收还需运行相应环境的 `plan` 和 `run`，保留实际报告、客户端身份和清理结果。入口见[运行测试](../README.md#运行测试)。
