# DingoFSTest 自动化测试框架设计

一个客户端覆盖写入一个文件，另一个客户端读到了新内容。要判定跨客户端测试通过，还要确认两端使用同一文件系统上的独立挂载，读操作发生在约定的时刻，读出的字节符合预先生成的期望。DingoFSTest 将这三件事分别交给环境预检、用例和检查账本。这样，同一条用例既能在已有挂载上执行，也能用于比较不同缓存配置。

本文面向编写用例、维护运行器和使用报告做回归验收的工程师。实现基线为 `cecd584`。命令速查见[项目 README](../README.md)，各次现场运行的通过情况以对应报告为准。

## 1. 从配置到一次可判定的测试

```mermaid
flowchart TD
    A["CLI 或 Go API"] --> B["展开环境、Profile、Group 和 Suite"]
    Y["用例 YAML 与 Go 注册表"] --> C["匹配角色、能力和检查契约"]
    B --> C
    C --> D["Runner 保存本次选择清单"]
    D --> E["获取环境锁，探测实际资源"]
    E --> F["调度 Group，准备客户端会话"]
    F --> G["Go handler 驱动各角色的 Helper"]
    G --> H["文件操作结果、属性和观测数据"]
    H --> I["比较独立预期，记录必需检查"]
    I --> J["汇总用例、清理状态和覆盖结果"]
    F -->|会话关闭或隔离| J
```

| 对象 | 它决定什么 | 实现入口 |
| --- | --- | --- |
| Environment、Profile | 环境提供主机、客户端身份、挂载或程序位置。Profile 表达 Managed 客户端的缓存参数，同一个用例可换 Profile 重跑。 | [配置展开](../internal/config/unified.go)、[Profile 加载](../internal/config/profile_files.go) |
| Case | YAML 定义参数、业务步骤和必需检查键。Go 注册项声明角色和能力，handler 决定文件操作顺序和取证时机。注册时按用例 ID 配对并计算定义摘要。 | [定义模型](../internal/cases/definition.go)、[用例注册表](../internal/cases/registry.go) |
| Group、Suite | Group 把具体客户端、Profile 和用例放进同一个执行上下文。Suite 选择一组 Group。同一 Case 在四个 Group 中出现，就有四个应独立计入覆盖的实例。 | [套件选择](../internal/config/unified.go)、[正式套件覆盖清单](generated/suite-coverage.md) |
| Session、Helper | Session 负责组内资源的准备、身份和关闭。Helper 在目标主机执行文件操作，协议用运行、会话、实例及角色身份关联请求和证据。 | [环境会话](../internal/environment/session.go)、[Helper 协议](../internal/executor/protocol.go) |
| 检查账本、Report | 账本按当前用例契约记录预期与实际。Report 另行汇总用例判定、组错误、清理和覆盖，让调用者能判断整次运行是否可验收。 | [检查账本](../internal/check/ledger.go)、[报告模型](../internal/report/model.go) |

### 三个入口的职责

- **`validate` 离线验证配置。** 适合在 CI 中提前发现未知字段、无效用例引用或不兼容的配置组合。Suite/Group 配置使用 `version: 3`。运行跨文件回归时，run-file v1 通过 `--environment` 为所有选择指定同一环境，run-file v2 在每个批次内指定环境并逐批执行。[配置校验入口](../internal/cli/configuration.go)、[单环境 run-file](../internal/config/run_file.go)、[分批 run-file](../internal/config/run_sequence.go)
- **`plan` 探测环境。** 获取环境锁后核查当前主机、挂载或运行前提，返回每一项的适用性。`READY` 表示具备执行条件，`SKIP` 表示缺少声明的能力，`BLOCKED` 表示预检受阻，`MISSING` 表示套件的必选项未被选入。使用 `--upgrade` 预览升级时，待升级后核验的项目标为 `PENDING_UPGRADE`。[计划生成](../internal/runner/plan.go)
- **`run` 执行并留下证据。** Runner 先写入所选实例及缺失必选项的占位记录，再获取环境锁、复核资源、调度和回收。哪怕准备阶段失败，已经写出的清单也能回答“原定要跑什么”。`run` 独立处理本次环境状态，可以直接调用。Go API 的 `Plan`、`Run` 同样委托给 Runner。[执行入口](../internal/runner/run.go)、[公共 Go API](../dingofstest.go)

## 2. 客户端所有权决定执行边界

在双客户端用例中，写端和读端各有一个 Helper 和一个独立挂载。实线表示用例发出请求后，文件操作到达 DingoFS 的路径。虚线表示 Session 对挂载的准备与核验。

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

调度器为每个待运行的 Group 检查候选资源。资源暂被占用时，Group 可以等待下一轮调度。所有候选都已被隔离时，本次运行会记录 `Blocked`。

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

内容断言失败通常可保留结果并继续后续用例。执行错误、清理错误或资源安全错误会停止本组继续派发，取消并等待在途任务。若客户端或文件系统状态无法确认，框架保留现场，记录隔离状态，供操作者核查后恢复环境。[组结果与隔离](../internal/runner/group_outcomes.go)、[环境恢复说明](environment-lock.md)

Group 收尾时，调度器检查隔离状态和清理错误。遇到任一项，本轮停止分配该组占用的资源。其他普通 Group 仍可使用健康的独立资源，候选资源全部不可用的 Group 标记为 `Blocked`。如果出问题的是全局独占 Group，所有等待调度的 Group 都会被阻断。[跨组调度](../internal/runner/group_schedule.go)

## 3. 如何设计预热后的跨客户端覆盖写用例

reader 已经读过旧版，writer 再向同一路径发布新版。reader 在发布后 10 秒边界重新打开时，应得到哪一版内容和属性？用例 `data.close_to_open_overwrite_visibility` 为这个问题定义了期望。正式套件 `strict-cto-all` 把包含该用例的同一份 Case 列表展开到无缓存、本地读缓存、共享远端缓存和 writeback 四个 Group，四组复用同一套判定。[用例定义](../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml)、[套件配置](../configs/suites/managed/strict-close-to-open.yaml)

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

同一 Group 复用客户端时，缓存状态可能从上一条用例延续下来。要证明这次读取命中了远端缓存，用例先记录静默期基线，再比较测量期的计数器。可归因的测量窗口里，远端读取字节和命中数都增加、本地读取量和远端未命中数均无增量，路径检查才通过。出现本地读取或远端未命中记为 `FAIL`。若静默期已有背景流量、计数器重置、挂载身份或版本变化，或没有可归因的远端读取，则记为 `INCONCLUSIVE`。[路径判定实现](../internal/cachepath/evaluate.go)、[不可归因窗口的反例](../internal/cachepath/evaluate_test.go)

## 4. 报告如何支持回归验收

运行过程中，`check.Ledger` 接收 YAML 契约声明的检查键。全部必需项记录且通过才能得到账本级 `PASS`。发现断言不满足时为 `FAIL`，仅缺少证据时为 `INCONCLUSIVE`，未知或重复键产生账本错误。Runner 再结合执行错误、能力跳过和诊断结果汇总用例。诊断用例可产生 `OBSERVED`，例如记录未同步写入发生客户端崩溃后的可见状态。[账本实现](../internal/check/ledger.go)、[结果模型](../internal/report/model.go)

### 如何判读客户端恢复结果

恢复后读到了完整文件，这次观察能支持什么结论，取决于写端确认了什么、故障发生在哪个进程，以及恢复时保留了哪些缓存。

| 要验证什么 | 故障或重启前提 | 恢复后如何判定 |
| --- | --- | --- |
| 已经确认的 fsync 写入能否经受 writer 崩溃 | Managed writer 写入默认 16 MiB 的确定性数据，完成 fsync 和关闭，记录大小与 mtime。Runner 核验所有权，通过 pidfd 向本组 writer 发送 SIGKILL 并确认退出。 | writer 复用原缓存，reader 使用全新缓存。在恢复后 10 秒边界，reader 重新打开文件，核对摘要、读取长度、EOF、大小和 mtime。通过时，结论限于这次客户端进程故障。[fsync 崩溃恢复用例](../internal/cases/definitions/data/fsync_crash_recovery.yaml) |
| 本地 writeback 待上传块是否在重启后重放 | 停止旧 writer 后，记录其缓存中仍待上传的块 ID。新 writer 复用同一缓存目录。 | 需要对应块上传成功、待上传队列排空以及独立 reader 内容正确三项证据。若未观测到积压，即使读回内容正确，重放结论仍为 `INCONCLUSIVE`。[writeback 重放用例](../internal/cases/definitions/data/writeback_restart_recovery.yaml) |
| 普通 close 或文件仍打开时崩溃，reader 会看到什么 | 两类诊断用例都在数据文件尚未执行 fsync 时终止 writer，分别保留已关闭和未关闭两种条件。 | 新 reader 记录完整、部分、空文件、路径缺失或读取错误等实际结果。完成诊断记为 `OBSERVED`，持久性验收使用上面的 fsync 用例。[普通 close 诊断](../internal/cases/definitions/data/close_only_crash_diagnostic.yaml)、[未关闭文件诊断](../internal/cases/definitions/data/open_unsynced_crash_diagnostic.yaml) |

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
| 一套回归能否放行 | 进程退出码、`report.json` 的 `suite_complete`，以及供 CI 展示的 `junit.xml` | 单次 Runner 报告的选择范围为 `suite` 或 `run-file`、退出码为 0 且全部入选实例均为 PASS 时，才会置 `suite_complete=true`。一项 PASS 加一项因能力不足而 SKIP 可以退出 0，整套仍未通过。直接挂载和单 Group 使用用例结果及退出码。多环境分批运行应逐批检查各自的报告。[汇总条件](../internal/runner/run.go)、[分批执行](../internal/cli/run_sequence.go)、[JUnit 映射](../internal/report/junit.go) |
| 当前定义有哪些历史验收证据 | 40 集群离线验收台账 | 台账按用例 ID、定义版本与定义文件 SHA-256 匹配已有报告。同一当前定义存在多个结果时，FAIL 优先，其次是证据不充分，再是 PASS。只有旧定义的证据时，当前定义记为未执行。[台账与证据分类](../internal/acceptance/ledger.go) |

排查一次失败时，先确定 Group、Case、运行 ID 和实例 ID，再沿对应的定义快照、检查键、操作事件和清理记录定位原因。CI 可用退出码区分断言失败（1）、执行或清理错误（2）、覆盖或证据不完整（3）和取消（130）。同一次运行里，执行错误的优先级高于断言失败。[退出码规则及测试](../internal/report/model_test.go)

复现一次历史 PASS 时，还要对照执行程序。定义摘要来自 YAML 原始字节，单独修改 Go handler 可以保持同一份定义摘要。台账工具的 `--program` 会计算生成台账时传入的二进制的 SHA-256。要认定某次测试使用了这个构建，还需要比对该次运行留存的二进制或构建摘要。[台账来源与构建摘要](../internal/acceptance/ledger.go)

## 5. 六份早期设计在当前实现中的去向

这些稿件均形成于实施前。下表链接固定到归档前的 Git 版本，从新克隆的仓库也能追溯原文。

| 稿件与原始问题 | 当前设计的取舍 |
| --- | --- |
| [V1 分析](https://github.com/dingodb/dingofs-go-integration-test/blob/d1ff47ae10142df966ef32b28abee4bd461c73a1/fstest-design-analysis.md)和[实施计划](https://github.com/dingodb/dingofs-go-integration-test/blob/d1ff47ae10142df966ef32b28abee4bd461c73a1/fstest-implementation-plan.md)探索了通用场景编排、独立 MDS 接入和操作历史重放。 | 正式入口围绕挂载、配置组和套件组织。元数据语义通过客户端挂载验证，文件系统管理用例由专用控制器调用 dingo。现有离线工具可重绘报告、汇总历史验收。独立 MDS-only 运行入口和通用线性化历史重判仍属早期设想。[CLI](../internal/cli/cli.go)、[管理控制器](../internal/control/controller.go) |
| [V2 设计](https://github.com/dingodb/dingofs-go-integration-test/blob/d1ff47ae10142df966ef32b28abee4bd461c73a1/fstest-design-v2.md)收敛到轻量 Go Runner，[V2.1 评审](https://github.com/dingodb/dingofs-go-integration-test/blob/d1ff47ae10142df966ef32b28abee4bd461c73a1/fstest-design-v2.1-review-addendum.md)要求将操作、观察和最终判定分开。 | 复杂操作顺序留在 Go handler 中，YAML 提供可审阅的契约，Helper 负责目标侧操作，账本验证检查项是否齐全。新增一个用例可以复用已有执行接口和判定能力。[用例接入约定](../internal/cases/README.md#新增用例的接入约定) |
| [V3 整合稿](https://github.com/dingodb/dingofs-go-integration-test/blob/d1ff47ae10142df966ef32b28abee4bd461c73a1/fstest-final-design.md)与[统一命名稿](https://github.com/dingodb/dingofs-go-integration-test/blob/d1ff47ae10142df966ef32b28abee4bd461c73a1/dingofs-test-design.md)明确了两种接入模式、Group 共享生命周期和完整覆盖。 | 实现保留了三项设计。实际 CLI 为 `dingofs-test-runner`，公共 Go 包为 `dingofstest`。配置、并发审定和一致性窗口以当前代码与用例定义为准，早期命令和接口签名用于追溯决策。[CLI 入口](../cmd/dingofs-test-runner/main.go)、[公共 API](../dingofstest.go) |

## 6. 扩展与验证

设计新测试时，先写清“谁发布、何时发布、谁观察、什么结果构成失败”。这四个答案能帮助维护者判断需要改哪一层。

| 新需求 | 改动位置 | 应验证的边界 |
| --- | --- | --- |
| 在另一种缓存配置下验证同一条读写语义 | 新增或复用 Profile 和 Group，选择原 Case。 | 两组应使用相同检查契约，报告中能分辨各自的有效配置和执行结果。 |
| 相同操作在不同读取时机下有不同验收意义 | 定义独立 Case，在 YAML 声明阶段与检查键，在 Go handler 明确采样时机。 | 例如截断重写的[静默读](../internal/cases/definitions/data/truncate_append_visibility.yaml)和[持续读](../internal/cases/definitions/data/truncate_append_continuous_visibility.yaml)应分别保留证据，避免把持续读取产生的缓存状态算作静默等待的结果。 |
| 需要在 rename 或 unlink 前后使用同一个已打开文件 | 将持有句柄的操作放进 Helper，Case 按步骤调用，再补协议与生命周期测试。 | 即使同一路径后来指向别的 inode，旧句柄仍须操作原对象。应覆盖重复打开、错误释放及取消等失败路径。[已打开文件的协议测试](../internal/executor/held_fd_integration_test.go) |

对新 Case，用错误内容、错误属性或缺失检查构造反例，验证实现能给出预期失败。只有隔离目录、客户端生命周期和共享指标都允许独立执行时，才将相应版本列入并行清单。[用例设计与实现](../internal/cases/README.md)、[并发规则](group-parallel-execution.md)

在仓库根目录执行以下命令，可离线检查上文实例的定义、套件配置和四项关键行为。

```bash
go run -buildvcs=false ./cmd/dingofs-test-runner cases show data.close_to_open_overwrite_visibility
go run -buildvcs=false ./cmd/dingofs-test-runner validate \
  --config configs/suites/managed/strict-close-to-open.yaml \
  --environment configs/environments/40-dingostore.yaml
go test -count=1 -buildvcs=false \
  -run '^(TestFinalConsistencyQuietRead|TestLedgerVerdicts|TestScheduleCasesExclusiveBarrier|TestExitCode)$' \
  ./internal/cases ./internal/check ./internal/runner ./internal/report
```

上述检查验证定义和软件行为。现场验收还需运行相应环境的 `plan` 和 `run`，保留实际报告、客户端身份和清理结果。入口见[运行测试](../README.md#运行测试)。
