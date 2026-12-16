# 按环境 Profile 执行的测试框架

## 评审结果与实现边界

Run 在 `selections` 中选取 Suite。Suite 用 `coverage_rules` 表达用例和环境组合的覆盖关系。10 份正式 Suite 文件使用 v4，环境 Profile 允许不同角色使用不同客户端预设，也支持零客户端的纯缓存服务用例。单客户端缓存集成只写一次每条 Case。用例声明和实际 Profile 参数决定所需缓存路径是否成立，计划另外决定对哪些合法路径取样。[单客户端缓存计划](../configs/suites/managed/client/cache.yaml)

生命周期评审确认，两个 Suite 引用同一组参数不一定可以共享资源。Run 文件编译时比较实际客户端、文件系统、契约、缓存和备选槽位，保护专属会话及有副作用的资源。重叠任务保留全部来源。1000 个合成定义在六种环境下的回归，同时检验任务计数与 Fake Driver 的生命周期事件。两个重叠 Suite 的端到端回归使用本地 Helper 执行真实文件操作。[批次合并及计数测试](../internal/config/run_file_test.go) · [执行器回归](../internal/executor/run_file_batch_integration_test.go)

报告评审要求区分预测和观测。使用 `plan --dry-run` 在取得环境锁之前展开计划，查看逐个组合的适用性和排除原因。运行的 `report.json` 保存 `selection_sources`、`step_executions` 和 `execution_efficiency`。就绪挂载及释放数来自所拥有客户端的资源日志。原有挂载、缓存成员会话和用例主动重启分别统计。准备失败或资源身份未知时，报告保留已经发生的事件。[离线计划](../internal/runner/dry_run.go) · [资源会话](../internal/environment/session.go) · [效率指标](../internal/report/efficiency.go)

失败重跑沿用原来的 `run` 或 `plan` 参数，加 `--failed-from /绝对路径/report.json`。程序核对自身二进制、配置和用例契约摘要、种子及已分配槽位，再选择失败或未完成的任务。正式执行复核原报告已有的基础配置和挂载身份。源文件和原程序必须可用，已变化的条件会导致拒绝。报告引用原 Run ID。当前实现不会从历史报告恢复被测集群数据快照，也不能证明临时文件系统与原先是同一实例。[重跑实现](../internal/runner/failed_selection.go)

以下章节中的 Worker 跨用例常驻、在线切换、自动生成合法维度组合、pairwise 和风险覆盖属于扩展设计。当前覆盖所用的合法环境组合在 Profile 文件中显式声明。生产集群中的挂载耗时、缓存路径和一致性结果须用对应环境的现场运行报告验收。

## 一、测试人员维护什么

日常只需要回答三个问题。**Case** 说明怎样操作、看到什么才算通过，以及它需要的能力。**Profile** 描述一套具体可运行环境，包含每个客户端角色各自的配置。**Suite** 说明这次要测哪些用例、在哪些环境范围取样。调度器从这三者推导实际任务和批次。调度批次没有手写名单。

冒烟和集成是测试计划入口。元数据、数据、缓存是用例分类。负目录项、并发改名、打开后删除是测试点，可以作为 Case 名称或标签。三者在不同位置表达。新增一种客户端缓存配置时，在环境目录增加映射，已有普通用例自动参与要求全覆盖的计划。新增普通用例时，按现有分类和层级注册，即可进入匹配这些条件的 Suite。冒烟名单可以刻意保持短小和显式。

步骤继续使用现有 Go 注册表、YAML 步骤、角色拓扑、Helper 和检查账本。环境 Profile 与 Suite 在计划阶段汇合，执行器复用已有资源锁和环境会话。[跨客户端配置](../configs/suites/managed/client/consistency.yaml) · [匹配实现](../internal/applicability/match.go) · [多文件运行](multi-suite-runs.md)

## 二、目标配置及对象

环境文件描述机器、程序、文件系统和缓存资源。Case 目录存放步骤和验证。Suite 选择用例和覆盖范围，可以内联专项角色组合，也可以引用 [公共矩阵与客户端预设](../configs/profiles/README.md)。环境 Profile 可以引用多个预设，允许 client1 和 client2 完全不同。解析时沿用全量基础 conf、环境覆盖和运行时字段的生成与校验规则，报告记录实际生效配置。

以下是跨客户端计划的简化示例。[正式文件](../configs/suites/managed/client/consistency.yaml) 引用三份客户端参数库，`integration` 选择四组读写角色，环境库存由命令行传入。

```yaml
version: 4
profile_files:
- ../../../profiles/clients/local.yaml
- ../../../profiles/clients/metadata.yaml

environment_profiles:
  dual.no-cache.stage-on:
    clients:
      client1: {profile: no-cache}
      client2: {profile: no-cache}
  dual.no-cache.reader-vfs-dentry-off:
    clients:
      client1: {profile: no-cache}
      client2: {profile: vfs-dentry-off}
  dual.no-cache.reader-vfs-inode-attr-off:
    clients:
      client1: {profile: no-cache}
      client2: {profile: vfs-inode-attr-off}
  dual.no-cache.reader-fuse-metadata-off:
    clients:
      client1: {profile: no-cache}
      client2: {profile: fuse-metadata-off}
suites:
  smoke:
    coverage_rules:
      - profiles: [dual.no-cache.stage-on]
        cases: [meta.rename_visibility, data.fsync_visibility]
  integration:
    coverage_rules:
      - profiles: [dual.no-cache.stage-on]
        cases: [meta.rename_visibility]
      - profiles: all
        cases: [meta.negative_dentry_rename_publish]
run: {timeout: 120m, seed: 1}
```

每条规则中列出的组合和用例两两配对。`profiles: all` 按当前矩阵声明顺序展开。同一组合跨规则使用时先汇总用例，再按所需的客户端和缓存生命周期分批。重复配对、未知组合或无匹配用例的选择器会报错。筛选时同类标签取并集，不同筛选条件取交集。[覆盖规则和旧版迁移](../configs/suites/README.md#按-profile-生成任务)

也可以把组合移到 `environment_profiles_file` 引用的矩阵中。下面的独立矩阵给出了另一个写端对照示例。client1 和 client2 是独立挂载。预设名来自仓库，shared 由具体环境绑定。分布式缓存服务可用、角色连接该服务以及本次读取实际经过该服务，分别由库存、角色配置和运行证据描述。

```yaml
version: 1
environment_profiles:
  two-no-cache:
    clients:
      client1: {profile: no-cache}
      client2: {profile: no-cache}
  writer-writeback:
    clients:
      client1: {profile: local-writeback}
      client2: {profile: no-cache}
```

环境少时直接列合法 Profile。后续重复组合增多时，可以引入维度表展开，例如缓存模式 × 分布式缓存开关，通过产品映射生成同样的具体 Profile。每个合法组合必须有明确的角色绑定、产品参数及契约，未实现的映射报配置错误，已声明非法的组合记录排除原因。跨客户端不对称、只需缓存成员而无需挂载等拓扑可直接命名。用例和执行器只接触展开结果。

| 对象 | 身份和内容 |
|---|---|
| Case | 稳定 ID、版本、分类和层级、角色与能力要求、步骤、必需检查、参数、特殊隔离要求 |
| Profile | 角色到客户端预设及主机的映射、文件系统身份、缓存服务绑定、挂载配置、契约和适配器身份 |
| Task | Case、有效 Profile、参数、契约、重复序号及确定性 seed。来源 Suite 是可多值的追踪属性 |
| Batch | 能安全共用资源的一组任务，含资源指纹、资源锁、执行顺序及重建边界 |
| OperationResult | 客户端、Worker 世代、Session、操作及关联步骤、原始返回、errno、字节数、EOF、开始与完成事件 |
| Run snapshot | 选择条件、Case/程序版本、配置摘要、任务表、种子、覆盖缺口和运行证据。敏感配置采用受控快照或引用 |

同一 Case 被两个 Suite 选中，环境、参数、契约和重复序号相同，只运行一次并归属两个来源。目前 Case 使用 Run seed。未来引入迭代时，应把重复序号和派生种子写入任务快照。

## 三、从用例条件到实际批次

1. 离线校验并解析库存、全量客户端和缓存配置、挂载拓扑和产品契约。配置名可以不同，只在实际资源及隔离域可证等价时合并。
2. 选 Case，展开合法 Profile。逐角色检查所需能力和角色关系，例如 writer 可异步写回、reader 绕开本地数据缓存、两端独立挂载且同一文件系统和命名空间。将现有 ExecutionRequirements 扩展为这项判断的唯一入口，删除按 Case ID 特判观测端的需要。
3. 逐条展开 `coverage_rules` 中的组合和用例，按组合汇总并保留用例顺序。最低覆盖约束单独校验，例如专项要求至少覆盖一次远程读路径。筛选或配置使约束无法满足时，输出缺口并令验收计划失败。each_dimension、pairwise 和 risk_based 后续实现，对外开放前必须可以列出实际覆盖及遗漏。
4. 合并相同 Task 并保存全部来源。先按集群和分布式缓存服务指纹排序，再按客户端与挂载指纹分批。指纹包含物理资源身份、角色绑定、有效启动参数、二进制版本、挂载根及参数、缓存路径与所有权、文件系统创建策略和资源作用域。运行时分配的端口用分配策略和约束参与比较。环境名称或参数文件路径都不足以证明等价。
5. 输出纯离线 dry-run。展示唯一 Case 数、合法 Profile 数、候选和选中任务数、批次数、预测初始化及逐角色挂载次数、排除原因和未覆盖项。对无法离线确认的能力单列待探测。运行前用同一份计划执行预检，写入变化原因，禁止静默缩减矩阵。
6. 批内先按确定顺序串行，沿用既有资源互斥、租约及环境锁。跨批复用缓存服务需要证明所有权、服务配置和健康状态一致。替换客户端参数只重建受影响角色，前提是适配器能证明其他角色和会话仍有效。第一期允许保守重建客户端批次；在线切换仅针对产品支持且可验证生效的参数开放。

**能力判定分两阶段。** 配置声明支持可进入候选；明确不支持记 SKIP 及原因；未知保留到预检。探测证实支持才满足需要实证的前置条件。资源不可用或无法建立前置状态记 BLOCKED，探测器执行或协议错误记 ERROR。证据证明行为违反已声明契约记 FAIL。保留声明值、探测值、时间和证据来源。强制覆盖统计只计真正完成所要求验证的任务。

## 四、挂载复用、隔离及恢复

Managed Batch 准备资源、启动客户端、确认挂载身份一次，随后每个 Task 创建自己的逻辑目录、操作 Session 和资源清单。同一逻辑目录按角色解析到各自挂载根。每条用例结束时关闭 FD、释放锁、回收目录并检查未完成操作。批结束时按所有权逆序卸载并停止客户端。Attached 只核对和绑定已有挂载，报告中本次创建挂载为零。纯缓存批次可有零个客户端。

特殊要求放在 Case 上，明确作用范围和理由。只需独占观测窗口的用例串行运行；需要已知冷缓存的用例请求对应层的 Fixture；明确验证重挂载的用例才执行重挂载。跨客户端基线原有七条单独会话。目录变更、分页遍历、分段定位写、稀疏写和打开后删除这五项只操作各自实例目录中的文件及句柄，可以复用挂载。在同一本地目录的两份角色视图上，真实 Linux Helper 连续执行这五项。测试驱动记录到每个角色各一次启动和停止，五个实例目录均独立回收。若 Helper 清理结果未知，执行器隔离会话并阻断下一用例。另外两项 `data.chunk_boundary_partial_overwrite` 和 `data.remount_persistence` 进入同一批次，在各自的独占执行窗口内重挂载两端并验证身份。连续执行回归核对了前一项结束时与后一项开始时的两端身份，还在第二次重挂载后执行了普通写读验证。[连续执行和清理回归](../internal/executor/helper_cleanup_integration_test.go)

批次依次经历准备、可用、执行、清理和关闭，失败时进入隔离。部分初始化每成功一步登记所有权，失败后按日志回收。用例断言失败且清理可证成功时可以继续；Worker 失联、有未决修改、挂载身份变化、缓存状态未知时先隔离受影响资源。重新探测、清理并建立新世代后才能复用。恢复失败保留现场，将依赖该资源的任务标记 BLOCKED。其他独立批次按资源锁继续。

## 五、执行层和验证层

| 现有位置 | 推荐职责及依赖 |
|---|---|
| internal/config、cases | 加载配置和注册表。YAML 保留人可读步骤、操作目标及预期；Go 负责复杂并发、循环和验证。注册时检查步骤 ID、必需检查、角色和处理函数 |
| internal/applicability、runner | 前者做无副作用的能力匹配，后者把选择编译成 Task 和 Batch，运行时只消费已解析计划。计划比较、预测和重跑共用这条路径 |
| internal/environment、drivers/dingofs、cachegroup | 管理资源所有权、准备、健康、清理、隔离及产品配置生效证据。已有 Session 继续管理环境批次 |
| internal/executor、drivers/posix | Supervisor 管理真实挂载上的 Helper。Operation 只处理操作语义、参数、调用结果和记录，无需知道 Suite |
| internal/cases、check、observation、steptrace、report | 场景通过角色 API 调用 Operation，Fixture 提供观测证据，Ledger 核对必需检查。步骤报告引用操作及检查证据 |

第一期在现有包中新增计划数据结构和纯函数。单独建立调度服务、环境池或 YAML 工作流解释器会增加状态同步和运维成本，现有单 Runner 足以验证批次复用。先复用现有 Helper 在多次请求间保存状态的能力；只有测得进程创建成本显著、且完成跨用例句柄泄漏测试后，再将 Worker 生命周期延长到整个批次。

**Worker 与时序。** 有状态操作由拥有 FD 的进程执行，以 Worker 世代、操作 Session 与逻辑 Handle 联合定位。进程重启使旧句柄全部失效。普通 stat、mkdir 走角色 API，无需作者创建 Session。顺序步骤由 Go 调用次序或显式依赖控制。并发步骤用屏障同步发起，等待各侧结果，再判断允许的结局。随机步骤保存种子和实际操作序列。记录控制端发出的请求、收到的响应和依赖边，以因果关系重建历史。不同主机的时钟用于诊断。阻塞 syscall 通过受监管的 Helper 隔离，取消后区分请求未发出、已确认完成和结果未知。终止 Helper 后仍需检查挂载及未决状态。

**缓存 Fixture。** 每个状态要求指定层、角色、对象范围、准备方法、成功证据与清理方法。Linux 页缓存、客户端数据与元数据缓存、负目录项、分布式缓存分别取证。读取路径需建立可归因的计数器基线、排除其他客户端和本地命中干扰，结合读后差值及内容校验判定。冷状态无法验证时记录 BLOCKED；测量发生干扰导致结果无法归因时记录 INCONCLUSIVE。全局清理、容量竞争申请对应作用域的独占资源。结合现有 cachegroup、metrics、observation 提供针对具体产品能力的函数，避免每个用例重复准备逻辑。

**一致性契约。** 任务开始前冻结产品允诺的观察边界，例如发布后重新打开、已确认刷回、特定缓存 TTL 或同步后恢复。校验目标包含名称、文件身份、属性、内容版本及长度；仅在产品保证稳定的范围内比较身份。并发排他创建要求恰一方成功、另一方得到约定 errno，随后目录与内容唯一。并发 rename 根据成功返回和目标状态验证合法终局；open 后 unlink 分别验证路径消失和原 FD 仍访问同一对象；truncate 与 write 根据实际重叠区和允许顺序验证长度及数据。超时且无法辨别提交结果时保留历史及不确定结论。必需检查缺失不能判 PASS。

## 六、用例作者的两个接入示例

**普通元数据用例。** 以新增同类用例 meta.rename_open_identity 为例。作者在 definitions/metadata 下填写名称、metadata-consistency 分类和三个步骤 open-source、rename-source、verify-open-handle；另有明确的关闭与清理步骤。Go 注册时选择双客户端、同一文件系统和独立挂载模板。第一步 client1 写入确定性内容并保持 FD，记录 fstat；第二步 client2 rename 并记录结果；第三步在约定可见性边界由 client2 验证旧路径 ENOENT、新路径内容，再由 client1 通过旧 FD 核对身份和内容。每个比较有稳定 check ID。关闭 FD、删除用例目录并记录结果。注册一次即进入选择该分类的集成计划。自测应覆盖正确行为、错误 errno、错读内容及漏记必需检查。[已有改名用例](../internal/cases/definitions/metadata/rename_visibility.yaml)

**缓存专项用例。** 以远程命中验证为例。作者声明 reader 能访问分布式缓存、能排除本地命中、可读取并归因该角色的路径指标，按观察范围申请独占。步骤依次是 prepare-object 写入带种子内容，verify-populated 证明目标已进入指定缓存，capture-baseline 记录指标，read-on-reader 执行目标读取，verify-path 同时核对读回字节和远程路径证据，最后清理。服务关闭的 Profile 静态排除；指标接口探测报错记 ERROR；无法证明填充记 BLOCKED；在有效观测条件下证实走错路径记 FAIL。开启服务但 reader 未连接的组合仍不适用。新增时仅提交 Case YAML、Go 操作及注册、该用例的正反例测试。适配器已有该能力时无需改 Planner。[已有远程读取用例](../internal/cases/definitions/cache/remote_read.yaml)

## 七、矩阵、报告和重跑示例

验收用 Mock 适配器定义三个角色缓存模式 A、B、C 和远端服务关、开。六种组合都合法。仅 C 提供所需异步写回；三个“开”环境均能证明专项所需远程读路径。取一条通用元数据、一条写回和一条远程读取用例，均设置 `profiles: all`。这个例子的模式和证据由 Mock 提供。现场 DingoFS 必须按实际配置和探测计算。

| 用例 | A关 | A开 | B关 | B开 | C关 | C开 |
|---|---|---|---|---|---|---|
| 通用元数据 | 执行 | 执行 | 执行 | 执行 | 执行 | 执行 |
| 写回专项 | 缺写回 | 缺写回 | 缺写回 | 缺写回 | 执行 | 执行 |
| 远端读取 | 缺远端 | 执行 | 缺远端 | 执行 | 缺远端 | 执行 |

结果为 3 个定义、6 个 Profile、18 个候选、11 个任务、7 个不适用组合。在无需特殊重置且每套配置有两个独立 Managed 客户端时，预计 6 批、12 次挂载和 12 次卸载。增加第二个同时选中通用元数据的 Suite，任务及挂载数相同，报告增加选择来源。批次执行归并与 Case 步骤中的主动重挂载分别计数。

结果同时提供 PASS、FAIL、SKIP、BLOCKED、ERROR、TIMEOUT、INCONCLUSIVE、CANCELLED。任务状态和操作结论分别记录，例如任务超时，有一条写入提交状态未知，环境已隔离。报告路径为 Run → Profile/Batch → Task/Iteration → Step → Operation/Check。每个诊断步骤展示角色、对象、调用参数、原始返回和 errno、期待值、实测值、引用的指标及日志。保存生效配置和挂载身份、种子、版本、Worker 世代、Session、操作历史及清理结论。对大量数据记录摘要、长度和首个差异位置。

生命周期报告从实际成功/失败事件汇总初始化、启动、挂载、卸载、停止、重置及重建次数和原因，分别展示预测和实测。复用次数定义为已就绪客户端批次内首次任务之后成功进入的任务数。记录准备、执行和清理的持续时间，区分批次失败、重试和用例主动重挂载。重跑读取原任务快照，恢复环境、参数、种子、契约和必要的前置准备。资源身份、程序或配置版本无法重现时明确列出差异，禁止当作原条件重跑成功。

目标 CLI 沿用现有二进制：cases list/show 查询用例；profiles list 查看环境；suites list 查看计划；plan --dry-run 离线展开；plan 执行预检；run 运行相同选择；rerun 按历史 Run 和失败任务恢复。选择器支持 Suite、精确 Case、标签、客户端缓存模式及远端缓存状态。两个 Suite 联合选择形成一个 Run。模式过滤落实到指定角色，避免不对称拓扑含义不明。

## 八、关键执行流程与迁移验收

以下是包之间的调用约定，名称用于说明设计。

```go
profiles := ResolveProfiles(inventory, adapter)
candidates := Match(selectedCases, profiles)
tasks, gaps := SelectCoverage(candidates, policy)
batches := BuildBatches(Deduplicate(tasks))
plan := Describe(batches, candidates, gaps)
```

配置、最低覆盖和资源冲突先校验。干运行返回同一份计划。正式执行在已取得资源所有权后准备批次，逐任务创建上下文、执行 Fixture、步骤与检查、登记清理结果。每次申请资源后立即登记逆序清理；部分准备失败和取消也走这一路径。下一任务启动前必须获得明确的环境健康结论。计划阶段绝不调用挂载或注入操作。

| 阶段 | 交付 | 可重复验收 |
|---|---|---|
| 1. 固化基线、替换入口 | 导出各正式 Suite 的用例、参数、Profile、契约、隔离和覆盖清单。新增纯计划器，迁移正式配置、CI、命令示例及文档，在同一切换点移除旧解析和旧 CLI | 快照逐任务对照，增加或减少的任务都能说明原因；旧 Suite 名、Group 选择、setups 以及按 Profile 手写 Case 名单的新配置均拒绝；排序、配置摘要、种子可复现 |
| 2. 环境批次和报告 | 批次按资源身份合并，任务隔离，记录预测与实测计数 | Fake 适配器实跑 1000 个普通定义 × 6 个单客户端环境，断言 6000 个任务、6 次初始化、6 次挂载和卸载；双角色变为 12 次挂载和卸载；跨 Suite 重叠有完整来源且挂载数相同 |
| 3. 能力、缓存和一致性 | 逐角色条件、前置状态证据、可重放操作、专项断言 | 六环境矩阵精确产生上述 11 个任务；本地 Linux 上运行排他创建、rename、打开后删除及交错读写；错误内容、缺失检查、指标污染等反例均无法通过 |
| 4. 故障边界、现场验收和重跑 | 先以 Fake/本地子进程模拟异常，冻结快照并按原任务重跑；经授权在真实挂载上验证产品行为 | 覆盖半初始化失败、Helper 退出、遗留句柄、取消和清理失败；下一任务无法取得未知资源；真实 DingoFS 核对挂载次数、契约和路径证据。此阶段设计不要求本轮进行现场故障注入 |

迁移按验收数据切换，旧文件只作迁移对照输入。目标解析器不接收旧格式，不保留历史命令别名。实施中同步更新生成的用例与覆盖文档、运行脚本、示例和测试夹具。不能只替换跨客户端试点而宣布全仓完成。

**首版必须交付**单一公开配置、确定性计划器、逐角色能力匹配、跨 Suite 批次复用、任务隔离、独立缓存前置证据、清理与隔离、可靠报告及快照重跑。**后续扩展**包括 pairwise 和风险覆盖、跨用例常驻 Worker、在线配置切换、复杂历史搜索、集群故障与长稳策略。是否需要这些扩展，以覆盖缺口和真实耗时决定。首版最重要的发布门槛是三项独立证据：测试人员无需逐环境复制名单；报告实测高成本操作随批次增长；任何缺少必要证据的专项用例都不会得到 PASS。
