# Go 分布式文件系统测试框架：完整分析与设计

日期：2026-09-22  
状态：设计提案，尚未实现或在集群执行验证。  
配套文档：[实现方案](fstest-implementation-plan.md)。

修订说明：补充参考 `dingofs-new-autotest` 的设计与实现，增加 Recipe/Suite 组合、client/cache 配置合成、操作与校验器分离、分阶段健康基线及离线报告。参考依据与不直接沿用的部分见第 16 节。

## 1. 目标与结论

建设一个暂名 `fstest` 的 Go 测试框架，覆盖分布式文件系统功能、元数据一致性、数据一致性、分布式缓存及故障恢复。开发可以只提供已有挂载点，或提供 MDS 地址与文件系统身份开始测试；测试人员可以由框架管理客户端、缓存配置和生命周期，执行配置矩阵与多机回归。

核心架构决策如下：

1. 单二进制 CLI 与 Go 测试 API 共用执行内核，首版支持 Linux。
2. 场景描述行为与语义前提，Profile 描述配置，Environment 描述实际目标与所有权，Plan 描述执行和调度。
3. 支持 Attached 和 Managed 两种接入方式，客户端和缓存分别管理所有权。
4. 同一场景复用于不同客户端配置，配置合法性、能力、操作影响由适配器解释。
5. 资源锁、节点、缓存组名和调度并发数不进入场景定义。
6. 配置组复用环境，场景实例隔离数据，调度器根据实际资源冲突并行执行。
7. 内容正确、路径证据、可见性、持久性是不同结论，分别校验和报告。

### 1.1 项目级约束

以下约束同时适用于实现方案所有任务：

- 首版运行平台为 Linux，提供 CLI 与 Go API，共用执行内核。
- 默认使用已有文件系统，不创建文件系统，不要求对象存储密钥。
- 场景不得包含物理资源标识、资源锁模式和环境部署步骤；被测生命周期行为除外。
- Attached 资源不得因普通运行被卸载、重启、修改配置或全局清理缓存。
- Profile、实际生效配置、语义契约与覆盖证据必须进入报告。
- 不支持、配置未知、环境错误、验证失败、无法判定不得合并成通过。
- 默认关闭故障注入，不自动改变场景语义以适配能力不足的环境。
- 预期模型、操作历史与报告必须写在被测文件系统之外。
- 本轮仅交付设计和实施文档，不修改原测试项目，不执行真实集群操作。

### 1.2 非目标与范围

首版不实现 Web 平台、测试数据库服务、通用任意脚本 DSL、集群安装系统或新的故障注入平台。不承诺一个挂载点可以验证所有缓存路径或 MDS 内部状态。不把完整文件系统语义都建模为一个全局线性化问题。

集群安装继续使用现有部署工具；已有 chaos 工具通过明确的外部协议接入。超大规模目录测试使用分片和流式校验扩展，不以千亿文件作为第一版验收门槛。

## 2. 现有项目调研与借鉴

调研入口是 `auto/dingofs-integration-test`，结论来自源码和文档静态阅读，不代表所有现有场景已经运行通过。

| 现有组成 | 观察与依据 | 新框架处理 |
| --- | --- | --- |
| YAML + Python 执行器 | [ClientTestExecutor](../auto/dingofs-integration-test/src/client_test/executor.py) 组合大量操作 mixin，支持丰富场景 | 保留测试意图、断言和原用例 ID，以 Go 场景实现 |
| 集中环境配置 | [EnvironmentConfig](../auto/dingofs-integration-test/src/config/models.py) 同时包含存储、SSH、客户端、缓存和故障参数 | 按接入方式和实际需要加载，挂载点测试不依赖完整集群配置 |
| 历史一致性 | [history](../auto/dingofs-integration-test/src/client_test/history/model.py) 已区分成功、错误、结果未知，维护状态模型 | 迁移语义与反例样本，复用成熟检查器并保留有限模型 |
| 数据生成 | [PayloadOracle](../auto/dingofs-integration-test/src/client_test/history/payload.py) 包含版本、长度和校验信息 | 扩展为偏移可寻址的确定性数据与区间模型 |
| 缓存配置场景 | [mode](../auto/dingofs-integration-test/testcases/client_test_cases/verify_client/cache/mode) 覆盖 local、remote、stage、fill、writeback | 提取配置 Profile 与路径断言，不复制整套挂载步骤 |
| 元数据 Go Worker 编排 | [WorkerManager](../auto/dingofs-integration-test/src/metadata_consistency_test/worker_manager.py) 管理远端 HTTP Worker | 此测试仓库未找到对应 Go 实现，新框架不能假设已有可用 Worker |
| 元数据结果聚合 | [collect_results](../auto/dingofs-integration-test/src/metadata_consistency_test/executor.py) 按 violations 聚合 | 新设计另外要求实际校验量、分片完整性和 Worker 完成证据 |
| 外部异常 | [chaos 文档](../auto/dingofs-integration-test/docs/chaos/README.md) 定义生命周期与恢复 | 封装为可选控制适配器，保留执行身份、恢复和健康验证 |

额外查看了同工作区 DingoFS 源码：[MDSClient](../dingofs/src/client/vfs/metasystem/mds/mds_client.h) 包含 MountFs、Heartbeat、Lookup、Create、ReadDir、Open/Release 等操作；[RPC](../dingofs/src/client/vfs/metasystem/mds/rpc.h) 使用 BRPC。它们说明直接测试 MDS 需要处理协议、路由、文件系统身份和会话，不能仅生成 Go protobuf 就假定可以 gRPC 调用。该源码版本与实际目标版本是否匹配，应在适配器开发时确认。

### 2.1 方案比较

| 路线 | 优点 | 局限 | 决策 |
| --- | --- | --- | --- |
| 原 Python 框架逐行迁移 Go | 初期结构对应容易 | 原配置和生命周期耦合继续存在 | 不选 |
| 仅增加 `go test` 集成用例 | 开发体验简单 | 测试人员的配置矩阵、多机和报告能力不足 | 作为 API 入口，不作为全部架构 |
| Go 内核 + CLI/API + 文件系统适配器 | 场景共享，轻量接入，可管理环境 | 需要先明确接口与判定契约 | 推荐 |

## 3. 用户路径与最小输入

以下命令均为拟议接口。

```bash
# 单挂载点开发自测；默认小规模 smoke
fstest run --mount /mnt/myfs

# 两个独立客户端的一致性验证
fstest run --mount /mnt/client-a --mount /mnt/client-b --suite consistency

# 直接验证 MDS；该模式不覆盖文件数据读写
fstest run --driver dingofs --mds 127.0.0.1:6700 --fs devfs --suite mds

# 查看当前环境可以执行的场景与缺失条件
fstest plan --mount /mnt/myfs --suite cache

# 自动化按配置文件创建客户端，运行预设矩阵
fstest run --config managed.yaml --matrix regression --jobs 4

# 离线重新检查已有操作历史，不访问目标集群
fstest check-history --input ./artifacts/run-id/history.jsonl
```

Attached 模式只必需挂载路径。`--driver`、MDS、观测端点是按需增强；CLI 显式参数优先于可选配置文件，再使用默认值。框架专用的 SSH 等凭据采用现有系统机制或秘密引用，不写入报告。

Managed 模式的最低输入是驱动、MDS 地址、已有文件系统名、客户端二进制和 Profile。SSH 主机只在远端运行时需要；缓存进程由框架创建时才需要 cache 二进制和缓存配置。能从 PATH 或服务端可靠发现的信息可省略，发现失败必须解释。

目标文件系统身份只有在可唯一确定时自动解析；多个候选时要求明确 `--fs`。只提供 MDS 地址不自动创建文件系统，也不从多个文件系统中任取一个。

默认建议：`smoke`、最多 2 个并行场景、每个活跃工作节点最多 4 个 I/O 槽、每实例最多 100 个文件和 64 MiB 新增有效载荷、普通实例 60 秒执行期限。具有明确最低规模的场景若超出预算，在计划阶段拒绝或要求扩大预算，不能缩小到失去测试意义。元数据、大文件、故障套件使用显式档位。

## 4. 分层架构

```mermaid
flowchart TD
    Entry[CLI / Go testing adapter] --> Catalog[Scenario catalog]
    Entry --> Config[Profiles and target config]
    Catalog --> Planner[Planner]
    Config --> Providers[Attached / Managed providers]
    Providers --> Env[Environment snapshot]
    Env --> Planner
    Planner --> Scheduler[Scheduler and environment pool]
    Scheduler --> Runtime[Scenario runtime]
    Runtime --> Drivers[POSIX / MDS / Cache / Fault adapters]
    Drivers --> Exec[Local child process / Remote worker]
    Runtime --> Oracle[Data model / Metadata model / History checker]
    Oracle --> Report[Evidence and reports]
```

### 4.1 Scenario：只描述测试意图

包括稳定 ID、标签、逻辑角色、语义前提、操作流程和断言。例如跨客户端覆盖场景需要 writer、reader 属于同一文件系统且为独立客户端。场景不写节点、缓存目录、锁模式或环境挂载命令。

场景内部并发属于测试语义，可以通过逻辑并发阶段表达；它与调度器的同时执行用例数是两回事。生成文件数、块大小、actor 数等负载参数由运行参数提供，但不能低于场景成立的最低要求。

步骤采用 `Operation + Checks`：Operation 负责行为或证据采集，Verifier 使用已采集的不可变结果判断，返回结构化 Assertion，而非仅返回布尔值。Verifier 默认不得自行访问挂载点、发 RPC 或修改环境；需要新的观测时显式加入采集 Operation，使 Planner 能看到它的资源影响。复杂并发仍由 Go 场景构建有界流程，首版不增加第二套 YAML 步骤解释器。

生命周期本身是被测行为时，场景可以调用 `RestartClient(reader)`、`RejoinCache(member)` 等逻辑操作。具体进程与资源控制由适配器绑定。

### 4.2 Profile：表达客户端配置与合法组合

Profile 记录用户期望的配置。适配器转换成厂商参数，并返回配置指纹、实际生效配置、支持能力、证据来源与未知字段。用户声明不能伪装成实际读取结果。

预设名称仅代表配置，不能隐式改变一致性断言。`writeback=false` 不直接等价于所有操作满足 CTO；语义由已验证的版本契约与运行选择共同确定。

Profile 的配置对象区分 client 与 cache daemon。客户端角色绑定 ClientProfile；逻辑缓存组绑定 CacheProfile，其缓存容量、淘汰和服务参数独立版本化。相同 client flags 配不同 CacheProfile 是不同测试环境。borrowed 缓存只读取和匹配其实际配置，不为满足 Recipe 修改服务参数。

### 4.3 Environment：身份、拓扑、能力、所有权

描述客户端身份、所在主机、挂载路径、文件系统身份、缓存组与服务拓扑。MDS-only 环境允许没有挂载点。能力包括读写、元数据 API、观测、重挂、缓存成员控制等，每项带 supported/unsupported/unknown 和证据。

所有权按资源记录为 borrowed 或 owned。默认只有 owned 资源可执行生命周期变更；需要测试已有服务故障时，使用显式、限定目标的控制授权，不把普通挂载点接入扩大为全局控制权。

### 4.4 Plan：根据绑定结果推导执行方式

一个实例的身份包含 `scenario ID + scenario version + role/profile bindings + semantic contract + workload parameters + seed`。同一语义契约和配置下改变运行并发，只改变调度，不改变用例身份中的测试断言。

计划列出实际环境、准备策略、操作依赖、能力匹配、生成的资源要求、预计预算、不可运行原因及证据要求。资源要求只存在于编译后的计划，不作为场景作者必须维护的字段。

### 4.5 Recipe 与 Suite：只组合，不再建立一套执行逻辑

参考项目中的 `scenario` 是“Profile + testcase 列表”的运行组合，与本方案的行为 Scenario 不是同一概念。新框架将这层命名为 Recipe，避免术语混用：

- Scenario：一个可复用的行为测试，例如 `data.overwrite_visibility`。
- Profile：client/cache 参数预设及合法性规则。
- Recipe：角色到 Profile、逻辑缓存组到 CacheProfile 的绑定，加 Scenario 选择、语义契约和负载参数。
- Suite：选择 Recipe 或 Scenario 的命名集合，例如 `smoke`、`ci-gate`、`cache`。
- Matrix level：对配置组合的覆盖档位，例如 `regression`、`nightly`，与 Suite 的业务分类分开。

Recipe 是原 Plan 输入的规范化表示，不新增调度服务或执行层。单挂载点 CLI 自动生成 Recipe；用户不必编写这些文件。自动化只需维护组合 YAML，行为与断言仍只有一份 Go 实现。

支持 Suite include/exclude、标签选择和参数覆盖，拒绝引用不存在、循环引用及相互矛盾的绑定。展开后按完整实例身份去重，保留来自哪些 Suite 的追踪关系；不同契约、seed、配置和显式重复次数不能被误去重。默认 smoke 不含故障；Suite 引用故障 Recipe 不等于自动授予故障控制权。

### 4.6 配置合成和来源追踪

Managed 使用“base conf 快照 -> Profile 覆盖 -> 本次运行专属参数 -> 实际生效值确认”。base conf 可以来自控制机或远端，但来源由 `local`/`remote` 显式指定；不能因控制机恰好存在同名文件而使用错误来源。未指定 base conf 时，只有经过版本验证的驱动默认配置才可使用；指定的 base conf 读取失败不得悄悄回退。

client 与 cache 使用同一配置合成契约。普通行为参数按 `base < Profile < 显式运行覆盖` 解析；路径、进程身份、端口等由分配器提供的字段是保留字段，不允许通用 flags 覆盖。CLI flags 的优先级按目标程序实际规则解析，不能只归档生成的 conf 就称为 effective configuration。

配置解析按真实格式使用对应解析器；遇到重复键、冲突别名、未知参数、无法无歧义展开的 include 时拒绝或要求明确规则。不得原地修改用户 base conf。记录原始来源、内容摘要、覆盖差异、传给进程的配置和参数、实际读取的配置及版本。敏感配置的完整运行副本置于受限临时目录，普通产物仅保存脱敏值和可审计来源。

客户端观测端口、cache server endpoint 由最终启动参数和配置推导，再核实端点对应的进程身份。Managed 同机多客户端的端口和缓存目录应自动分配并纳入调度资源；Attached 探测不到时标记 unavailable，按场景所需证据判定是否适用。

## 5. Attached 与 Managed 生命周期

| 行为 | Attached | Managed |
| --- | --- | --- |
| 获取客户端 | 检查已有挂载点 | 创建专用客户端并挂载 |
| 配置切换 | 不执行；仅测试实际配置 | 按 Profile 创建或重新建立客户端 |
| 缓存接入 | 可借用缓存与观测接口 | 可借用已有缓存或拥有专用缓存 |
| 文件系统 | 使用已有文件系统 | 默认仍使用已有文件系统 |
| 测试目录 | 每实例独立目录 | 每实例独立目录 |
| 结束清理 | 清理本次数据，保留用户环境 | 逆序回收 owned 资源，保留 borrowed 资源 |

### 5.1 配置组与环境池

EnvironmentGroup 按驱动版本、目标文件系统、各角色完整配置指纹、缓存拓扑、控制范围等分组，而非只按 Profile 名称分组。进程实例数、可观测性、容量与清洁度属于环境可用条件。

```text
Resolve -> Acquire -> Verify -> Ready -> InUse -> HealthCheck -> Ready
                          |                     |
                          +-> Rollback          +-> Tainted -> Quarantined
Ready -> Release -> Closed
```

Acquire 只执行一次，各实例共享可复用环境。准备到一半失败时按已登记资源逆序回滚。Release、恢复和显式清理都应可重复执行，不能通过模糊进程名杀死其他运行的进程。

普通用例运行在独立 namespace；同一个跨客户端实例的各角色必须映射到同一测试子树。创建身份标记和权限检查后才写入数据。独立目录不保证缓存容量、指标或服务故障彼此隔离。

### 5.2 数据和缓存状态隔离

实例目录为 `<mount>/.fstest/<run-id>/<instance-id>`，大规模共享子树由实例内部再分片。失败默认保留测试数据和证据，报告其位置；故障恢复和 owned 进程回收仍必须执行，不能因保留失败数据而跳过。

新文件适用于“未缓存对象首次读取”，不能替代“已有缓存被驱逐”。通过重新挂载准备 fresh reader 会改变环境，必须具有相应控制权。stage 中可能包含唯一的待上传数据，不能为得到冷缓存而直接删除。

### 5.3 超时、取消与异常退出

取消后停止新任务，为正在执行的故障安排有界恢复，再清理拥有的资源。实际文件操作在受监督子进程中执行；goroutine 取消无法保证终止阻塞的内核 I/O。若进程处于无法退出的 I/O 状态，记录残留身份并隔离环境，不能宣称已回收。

资源日志保存在控制机本地，可通过 `fstest cleanup --run <artifact-dir>` 检查并清理 owned 残留。必须核实运行已终止、进程身份和目标归属，不凭陈旧 PID 删除当前进程。

### 5.4 分阶段流水线与健康基线

统一入口依次执行：`validate -> precheck -> plan -> acquire -> verify-ready -> execute -> recover -> postcheck -> release -> verify-released -> report`。配置校验完全本地；只读 precheck 只检查本次选择需要的目标和工具。Acquire 后才进行专属测试目录上的写探针，并复核计划。每阶段都持久化结果，即使上游失败也尽力输出报告。

健康状态必须带阶段与所有权，不能只使用一个全局 clean/dirty 定义：

| 检查点 | Attached/borrowed | Managed/owned |
| --- | --- | --- |
| precheck | 原有客户端可达、挂载和服务身份符合目标 | 基础服务可用，拟使用的端口/路径无冲突 |
| verify-ready / execute 后 | 原挂载保留、服务可用 | 创建的客户端可用，预期成员和配置正确 |
| recover 后 | 没有本次授权变更的残留 | 本次受控变更恢复到执行所需基线 |
| verify-released | 原有挂载和服务仍存在，不把它们算残留 | 本次创建的进程、挂载和成员已回收，borrowed 仍健康 |

恢复目标来源于故障前快照和本次变更日志，只恢复自己改变且当前身份仍匹配的状态；不对未改变的节点无条件重启。缓存驱逐不可逆，不宣称恢复了原热度；下一场景重新准备其所需缓存状态。检测到用户或其他任务造成状态漂移时，停止控制并报告冲突，不覆盖外部变更。

普通断言失败可以继续调度资源独立的实例；恢复或健康基线失败则隔离受影响环境。fail-fast 是本次执行策略，只停止新实例，不跳过正在执行实例的必要恢复。健康检查的结果独立于测试断言，不把“无残留”当作业务测试通过。

## 6. client/cache 配置矩阵

### 6.1 配置维度

| 维度 | 通用含义 | DingoFS 映射线索 |
| --- | --- | --- |
| 本地存储 | 无、本地磁盘 | `cache_store` |
| 本地读缓存策略 | 启用、禁用 | `enable_cache` |
| stage | 开关与实际位置 | `enable_stage` 与其他参数联合解释 |
| 远程缓存 | 不接入、指定缓存组 | `cache_group` |
| 填充策略 | 是否主动贡献远程缓存 | `fill_group_cache` |
| 写回 | 同步路径、异步写回、后缀例外 | `vfs_data_writeback`、后缀设置 |
| FUSE/VFS | page cache、属性/目录项缓存、readdir、预读 | 相应客户端参数 |
| 传输 | 目标版本支持的传输方式 | 版本能力确认后纳入扩展矩阵 |

不直接枚举所有布尔笛卡尔积。由驱动版本能力表限制合法组合；不支持的参数不能静默忽略。`enable_cache=false` 不代表所有本地 blockcache load 为零，`fill_group_cache=false` 不代表不能从远程缓存读取，均需结合真实路径解释。

### 6.2 内置 Profile 家族

- `no-user-data-cache`：无用户态数据缓存基线，仍需独立记录内核缓存策略。
- `local-cache`：本地缓存，按支持情况组合写回策略。
- `remote-cache`：无本地缓存存储，按支持情况组合 fill 与 writeback。
- `local-stage-remote`：本地 stage 与远程缓存，读路径依真实实现验证。
- `local-and-remote`：多级读缓存组合，仅在目标版本支持且已验证时提供。

每个 Profile 有版本、期望 flags、合法性规则和预期路径，不把 YAML 文件名或描述当作服务端真实保证。

### 6.3 异配置客户端组合

| writer | reader | 必测问题 |
| --- | --- | --- |
| 无数据缓存 | 本地缓存 | 已缓存旧数据后的覆盖、截断、删除重建 |
| 本地 writeback | 远程缓存 | 发布边界、跨客户端可见性、持久化后内容 |
| 远程 fill=true | 同组 fill=false | 共享读取和版本正确性 |
| 缓存组 G1 | 缓存组 G2 | 同一文件系统跨缓存组的可见性 |
| 本地+远程 | 无数据缓存 | 达到持久化边界后的独立路径验证 |
| 任意支持配置 | 相同配置的独立客户端 | 基础一致性与相同配置回归 |

顺序有意义，A 写 B 读不等同于 B 写 A 读。另设不同文件系统同路径、同文件名场景验证缓存键隔离。该场景需要用户提供两个已有文件系统，默认不自动创建。

### 6.4 选择档位

开发默认只测试当前绑定；smoke 运行少量关键实例；regression 运行必测清单加合法两两组合；nightly 增加故障、容量、旧节点重加入和长时间负载。两两组合用于控制数量，不能代替风险场景的显式覆盖。

报告分别列出请求组合、支持组合、执行组合、跳过组合和验证结论，防止减少矩阵后仍称为全覆盖。

## 7. 测试体系与校验契约

| 套件 | 核心覆盖 | 前提 |
| --- | --- | --- |
| 功能 | create/open/read/write、目录、rename、链接、权限、xattr、错误码 | 一个挂载点；特殊权限和特性按能力启用 |
| 元数据 | lookup/stat/readdir、分页完整性、属性、链接数、身份、命名空间并发 | 挂载点或 MDS API，跨端需独立客户端 |
| 数据 | 覆盖、追加、截断、稀疏区、短写、跨块边界、版本与内容 | 一个或多个客户端 |
| 缓存 | 填充、命中、失效、淘汰、回源、容量、旧版本重加入 | 对应配置与可观测性，变更场景需控制权 |
| 持久性 | fsync/fdatasync、父目录同步、恢复后内容与命名空间 | 已确认的持久性契约与故障模型 |
| 故障 | client/MDS/cache 停止、重启、隔离和恢复 | 显式启用及目标控制能力 |

### 7.1 数据 Oracle

数据由 `(seed, file-id, generation, offset)` 确定，按块包含版本与校验信息。区间模型记录每次写入真正成功的字节、截断后大小和稀疏零区。随机偏移验证可直接重新生成预期字节，不要求保存完整副本。

校验区分错误长度、旧版本、未知内容、损坏、缺失文件和短读。两个客户端读到相同错误内容不构成通过；故障前未明确完成的写入不能盲目加入已提交预期状态。

### 7.2 元数据 Oracle

维护预期命名空间和硬链接关系，检查目录枚举与 lookup/stat 的一致性。`inode` 是否能跨客户端或跨 MDS API 直接比较由适配器契约决定，不能假设所有文件系统均一致。

全量清单比对在写入停止并建立屏障后执行；并发 readdir 只断言目标契约保证的性质，不能假定是某一瞬间的目录快照。时间戳比较考虑精度和契约，不把所有变化都降级为 warning。

### 7.3 可见性契约

明确区分 immediate、close-to-open、bounded-convergence。通用挂载点的默认 smoke 只检查单客户端已完成操作和关闭重开后的确定性结果；跨客户端强语义套件必须有明确契约来源。

严格立即可见只在规定边界后观察，失败不得通过重试隐藏。限定收敛记录首次观察和达到正确结果的时间，不超过约定期限；持续出现损坏内容不能仅因最终收敛而被忽略。

### 7.4 持久性契约

契约记录成功确认点、允许故障类型、保证保存的数据与目录状态。client 退出、cache 丢失、MDS 重启、存储节点丢失是不同故障域。`fsync`、`fdatasync`、文件 close 和父目录 fsync 不相互替代。

未 fsync 的行为按目标保证建模，不能一律要求保存，也不能接受任意内容损坏。writeback 开关不能自动推导全套持久性语义。

### 7.5 操作历史与模型检查

记录调用、返回、角色、序号、结果及关联屏障。用协调器在分发前记录调用、收到结果后记录返回，形成保守的外层时间区间；它不会凭空证明网络延迟遮蔽的真实时间先后。需要验证明确顺序时，通过返回确认后再发下一操作的屏障建立因果关系。不能直接排序各机器墙钟声称获得精确全局历史。

线性化检查只适用于明确原子性的操作或已确认模型，不假设多次 write 是整文件原子操作。可使用 [Porcupine](https://github.com/anishathalye/porcupine) 作为成熟 Go 检查器；文件系统状态机和契约由本框架提供。涉及跨路径 rename、hardlink 的操作不能随意按路径独立切分。

超时且结果未知的修改操作保留可能生效/未生效分支。模型检查超时为 INCONCLUSIVE。操作事件缺失属于采集错误，不能把不完整历史视为合法历史。seed 重现负载，记录的计划与屏障辅助重放，不承诺复现任意内核竞态。

## 8. 缓存专项的证据与执行

每个专项分为准备、路径确认、变更、数据验证、恢复验证。例如旧缓存重加入场景：建立 v1 缓存证据；节点离线；写入 v2 并达到约定持久化边界；独立路径验证 v2；保留旧目录重新加入；fresh reader 多次检查只能得到契约允许的新版本。

证据按层采集：内核、本地 blockcache、remote client、cache server、object backend。客户端 `object_get=0` 不能证明 cache server 没有回源。整体 used_bytes 增长只能辅助证明填充，不能单独证明某次读取命中。

优先采用请求/文件级 trace 或指标。若只有进程级计数，需要独占对应客户端；若只有共享缓存组计数，需独占组且控制背景负载。无法排除外部业务干扰时，路径专项记为无法判定，即使数据校验已经通过。

保留两类运行：默认真实内核缓存策略的端到端测试，以及明确绕过特定缓存层的路径专项。direct I/O 的效果需按实际实现确认，不能把全部用例改成 direct I/O 后声称覆盖 page cache 一致性。

## 9. 资源推导与并发执行

### 9.1 资源声明不下沉到场景

场景调用逻辑操作；操作注册表由框架维护能力和影响描述；适配器在角色绑定后生成实际影响。示例：

| 逻辑操作 | 绑定后的推导 |
| --- | --- |
| `WriteFile(writer, path)` | 实例 namespace 变更，使用客户端与文件系统共享访问权 |
| `RestartClient(reader)` | 实际客户端独占，影响其所有挂载别名 |
| `PrepareColdCache(reader)` | 根据场景语义选择新对象或定向驱逐；不能等价时使用专用环境或拒绝 |
| `ObserveRemoteHit(reader)` | 请求级观测可共享，聚合计数按观测范围独占 |
| `EvictCache(group)` | 实际缓存组及依赖状态独占 |
| `RestartMDS(service)` | 服务故障域独占，阻止所有依赖该服务的操作 |

所有访问都需要登记依赖资源的共享访问权，不能只给破坏性操作登记独占锁，否则不会与普通读写冲突。资源映射是依赖图，缓存组可能被多个文件系统共同引用，不能只按单棵目录树推导。

操作效果预先描述，包括循环与分支可能调用的操作上界。动态执行只能在已批准的效果范围内；无法预先确定影响的扩展使用独占目标环境的保守策略或拒绝，不允许运行一半临时升级锁导致死锁。

### 9.2 资源身份与能力

本地挂载别名通过 mount 信息、客户端身份等归一化，远端还包含主机身份。同文件系统并不等于同客户端，两个路径也不自动等于两个客户端。无法确认独立身份时，不运行要求独立客户端的场景；无法确认服务故障域时，禁止细粒度故障并行。

调度器在实例开始前原子获取完整 claim 集合和资源预算，结束后释放。首版使用实例级持有，优先保证语义与死锁可分析性；不要一开始按每个系统调用获取资源锁。独占等待者需要公平队列，防止被不断插入的共享任务饿死。

### 9.3 三层并发与预算

配置组之间、同组实例之间、实例内部 actor 并发统一计入预算。实例声明的是逻辑 actor/操作需求，实际 I/O 槽和调度并发由计划推导。节点、MDS、缓存容量、文件数和新增数据量均有上限。

压力场景的固定负载属于测试契约，调度器不能悄悄限流改变目标；无法分配预算时等待或拒绝。功能测试采用有界并发，避免负载饱和把普通行为测试变成偶然压力测试。

不同配置组只有在实际资源无冲突且预算足够时并行。具有性能断言的测量场景需隔离背景负载；普通共享环境的吞吐数据只做观测，不作为无干扰性能基准。

### 9.4 多 Runner

首版由单个 Runner 调度多个本地/远端 Worker，不依赖中心调度服务。多个 CI Runner 共用目标时，需由 CI 分配独占环境，或使用所有 Runner 共同遵守的共享锁机制。Runner 自己的内存锁无法保护另一个控制机。

若使用租约机制，租约过期不代表旧任务已经停止；必须结合 fencing 或确认原任务结束后才能转交控制。该能力未实现前，不开放同一共享集群的多 Runner 故障并发。

## 10. 缩短整体执行时间

优化顺序为：提前筛选不适用实例；按配置组复用客户端和缓存；并行准备独立资源；在不冲突实例之间动态调度；用状态检测替换固定 sleep；按历史耗时减少尾部等待；按 smoke/regression/nightly 控制矩阵。

通用状态检测也必须有 deadline、退避和连续健康条件。故障恢复的稳定窗口是语义要求时不能为追求速度删除。重试只用于契约允许的就绪与瞬态控制操作，不能对非幂等修改或一致性失败自动重试掩盖问题。

每次报告分开统计计划、准备、排队、执行、校验、恢复、清理、报告时间及资源等待原因。比较串行和并行效率时必须使用相同实例集合、负载、seed 集合和校验强度，同时报告实际校验量与失败分布。不预先承诺固定加速倍数。

复用同组环境减少准备耗时；不共享可变测试文件，不把全量校验暗中改成采样，不以取消必要恢复换取速度。

## 11. MDS、远端执行与外部工具

### 11.1 MDS 接入

先确认目标版本 protobuf、BRPC 协议、服务发现、路由重定向、认证、挂载登记与会话要求。用真实服务验证 GetFsInfo、Lookup/Create、ReadDir 分页、GetAttr 和删除闭环，并核对错误码。

优先采用能够证明兼容的 Go 传输或服务已暴露的协议接口。若暂不可行，用可选的、版本化 JSONL 进程桥接已有 MDS 客户端能力，明确标记 `transport=bridge`；核心框架仍是 Go，但该模式有额外依赖。只用 CLI 管理命令不能声称覆盖所有文件级 RPC，也不能因为 protobuf 存在就假设 gRPC 可用。

MDS 测试不直接修改存储后端数据库。挂载视图与 MDS API 对比应在规定同步边界后进行，并归一化 inode、属性精度等差异。

### 11.2 远端 Worker

同一二进制支持 `worker` 子命令。首选 SSH 启动并通过标准输入输出传输版本化 JSONL，避免要求常驻服务和额外开放端口。所有事件带 run/instance/worker ID、序号、协议版本和类型；日志写 stderr，业务数据禁止混入协议流。

Worker 在本机执行场景操作，数据留在目标挂载点附近；控制端只收历史、摘要和必要证据。通道采用有界队列和背压，记录实际落盘状态；连接断开或事件缺失不能以“未发现违规”通过。断线后不自动重复非幂等操作。

### 11.3 外部工具

fsx、fsstress、pjd-fstest、xfstests 等以可选工具适配器接入，保留版本、参数、退出码和日志。需要格式化、全局挂载控制或专用 scratch 设备的工具只能运行在满足其隔离要求的环境，不能直接复用任意 Attached 挂载点。

## 12. 状态、报告与复现

| 状态 | 含义 |
| --- | --- |
| PASS | 所有必要断言与证据完成，实际校验量满足要求 |
| FAIL | 有明确的被测系统行为违反契约证据 |
| SKIP | 执行前确认不支持能力或不适用 |
| ERROR | 配置、环境准备、协议、采集或框架执行错误 |
| INCONCLUSIVE | 观测归因不足、模型检查预算不足等导致无法判定 |

实例同时保留数据、路径、可见性、持久性等子结论。某一必要子结论无法判定时，整体不能 PASS。清理失败单独记录，不能覆盖原始 FAIL；影响资源可用性时标记环境污染。

退出码约定：0 为所有必需实例通过；1 为测试失败；2 为输入、环境或执行错误；3 为未达到覆盖要求或必要验证无法判定；取消采用 130。混合结果优先保留所有实例详情，进程退出码按 2 > 1 > 3 > 0 汇总。执行集合为空不得返回成功。

输出终端摘要、机器可读 JSON、JUnit 和独立 HTML。JUnit 的状态映射不能隐藏 INCONCLUSIVE 和覆盖不足：在属性中保留原始状态，并让必测集的这些结果导致非零退出。

产物增加 `phases.json`、`precheck.json`、`health-before.json`、`health-after.json` 和配置来源记录。统一 RunReport 是各报告格式的事实来源，原始事件日志可重建 RunReport。`fstest summarize --run <dir>` 和 `fstest report --run <dir>` 只读取产物，不重新访问目标环境。Allure 作为可选导出器接入已有 CI，不成为普通测试的必需依赖；显式要求该导出器时，生成失败应在报告阶段反映为 ERROR。

主断言使用什么工具采集不决定证据强弱；证据要满足正确作用域、时间窗口、目标身份和可归因性。日志与目录摘要用于诊断，不能在缺少必要命中证据时自动替代路径断言。采集缺失与数值为零必须区分，计数器类型、重置和采样窗口由观测适配器解释。

已知缺陷豁免作为可选 CI 策略，不改变原始结果。规则至少包含 issue、失效日期、适用版本/Profile、场景和具体失败断言及签名；不匹配的错误不得一并豁免，环境/采集 ERROR 不因某个业务缺陷放行。报告单独列出 observed status 与 gate disposition，豁免项不计入 PASS。首版可以只记录已知问题而保持门禁失败，不必立即实现豁免引擎。

证据目录包含配置摘要、实际参数来源、计划、资源日志、操作历史、校验结果、指标快照、故障恢复记录和复现命令。日志与报告脱敏。seed 可重建数据和负载序列，`check-history` 可离线重验，在线复现还需相同配置与前提，不能保证相同竞态调度。

## 13. 现有用例迁移策略

1. 建立源用例清单，记录原 ID、测试意图、准备步骤、断言、清理和依赖能力。
2. 分类为普通行为、有配置前提的行为、生命周期本身被测三类。
3. 把环境准备性的挂载/卸载提取到 Provider，保留语义性的重挂/重启。
4. 把参数组合提取为 Profile，把行为与 Oracle 提取为共享场景。
5. 建立 `原用例 ID -> 新场景 + Profile + 契约 + 参数` 映射，维护显式未迁移原因。
6. 先比较固定 seed 和代表性场景，再扩展矩阵；场景等价需核对断言和证据，不能只比较通过率。
7. 旧 Python 框架可调用 `fstest` 并消费 JSON/JUnit，迁移期间允许并存。

## 14. 分期交付与验收

| 阶段 | 交付 | 验收重点 |
| --- | --- | --- |
| M0 契约与协议验证 | 核心模型、结果定义、DingoFS 协议可行性记录 | 不把未实现接口伪装为能力，不阻塞通用挂载点路线 |
| M1 开发可用 | Attached、CLI/API、功能与数据 smoke、报告、基本有界并发 | 一个挂载点可运行，原环境不被回收，故意数据损坏能检出 |
| M2 自动化可用 | Managed、Profile、环境池、远端 Worker、冲突调度、MDS 接入 | 同配置复用、异配置可调度、资源别名和失败恢复正确 |
| M3 一致性与缓存 | 多客户端模型、配置矩阵、路径观测、缓存状态准备 | 同场景异配置复用，旧版本和假命中不通过 |
| M4 故障与迁移 | 生命周期/故障场景、外部工具、迁移目录、效率基线 | 必测覆盖可信，恢复失败隔离，等覆盖串并行对比 |

框架自身要经过模拟文件系统、故意损坏适配器、Worker 故障和真实隔离测试环境的验证。测试工具能否识别已知错误，比默认环境全部显示通过更重要。

## 15. 关键风险与处理决策

| 风险 | 处理 |
| --- | --- |
| MDS BRPC 与 Go 生态不直接兼容 | M0 提前验证，原生协议不可行时显式采用进程桥接；不虚报覆盖 |
| 配置真实语义随版本变化 | Profile 版本化，生效配置读取，能力表与契约绑定 |
| 多层缓存遮蔽实际路径 | 分层证据、受控路径专项、端到端真实配置并行维护 |
| 资源身份不清造成并发互扰 | 归一化身份和依赖图；未知范围采用保守隔离或拒绝 |
| 自动化任务崩溃导致环境遗留 | 资源日志、幂等恢复、残留身份核实及隔离 |
| 操作历史收集放宽真实时间顺序 | 保守区间明确报告，必要语义由屏障建立，限制结论范围 |
| 大规模日志和模型计算失控 | 分片、流式落盘、预算限制、超时不判通过 |
| 默认跳过掩盖覆盖缺失 | 必测清单、覆盖门禁、零执行非成功 |

实现路线与每阶段文件、接口、测试和验收步骤见配套[实现方案](fstest-implementation-plan.md)。

## 16. 对 dingofs-new-autotest 的对照与取舍

本次补充阅读了该项目的设计、README、配置组合、执行器、配置合成、健康检查和报告入口。下表明确区分设计意图、代码中可见的实现和本方案决策；未运行其真实集群或引用 README 的历史测试数字作为本次验证结果。

| 借鉴点 | 依据 | 本方案补充 |
| --- | --- | --- |
| 配置组合引用共享文件系统用例 | [scenarios.yaml](../dingofs-new-autotest/config/scenarios.yaml) 多个组合引用 shared_fs_semantics | 增加 Recipe/Suite，Go 行为 Scenario 不承担配置组合职责 |
| Action 与 Verifier 分离 | [registry.py](../dingofs-new-autotest/framework/case/registry.py)、[executor.py](../dingofs-new-autotest/framework/case/executor.py) | 独立注册表、结构化 Assertion；Verifier 消费证据，不隐藏远端 I/O |
| 远端真实配置叠加本次参数 | [base-conf 设计](../dingofs-new-autotest/docs/superpowers/specs/2026-05-26-remote-cache-base-conf-design.md) | client/cache 共用合成规则，显式来源、优先级与实际配置证据 |
| validate/precheck/suite/health/report 分阶段 | [流水线实现](../dingofs-new-autotest/tools/run_suite_with_report.py) | 阶段日志、失败后报告、按能力预检、离线汇总与重建 |
| 基于状态差异恢复 | [框架设计第 7 节](../dingofs-new-autotest/docs/superpowers/specs/2026-05-22-dingofs-cache-integration-framework-design.zh.md) 描述 restore_changed | 以状态快照+变更日志+身份检查实现，避免无条件重启；不假设参考项目已完整实现 |
| CI 固定产物与 Allure | [README](../dingofs-new-autotest/README.md) | 稳定 RunReport、可选 Allure、各阶段可追踪 |
| 独立保留 legacy | [迁移设计](../dingofs-new-autotest/docs/superpowers/specs/2026-05-28-legacy-migration-design.md) | 可选外部适配，不把 Python legacy 搬进 Go 内核；迁移对账按断言 |

### 16.1 不直接沿用的部分

1. 参考项目 [CaseExecutor.execution_mode](../dingofs-new-autotest/framework/case/executor.py) 结合 `parallel_safe` 与 disruptive 决策。新框架保留操作影响元数据，但不要求用例作者设置资源策略，也不把任一破坏性操作扩大为全局串行。
2. [run_matrix.py](../dingofs-new-autotest/tools/run_matrix.py) 对每个 case 调用 `run_real_baseline`，后者包含启动缓存、挂载和最终卸载。新框架采用配置组生命周期，避免把“设计上一个 scenario”误认为实现上已经复用了挂载。
3. [health/checks.py](../dingofs-new-autotest/framework/health/checks.py) 将仍挂载、进程仍运行和成员仍注册视为 dirty。这适用于某类清理后检查，不能用于 Attached 可用性检查；本方案按阶段和所有权生成期望。
4. [conf_overlay.py](../dingofs-new-autotest/framework/config/conf_overlay.py) 逐行识别 `=`/`:` 并覆盖匹配项。新实现使用格式解析及重复键/别名检查，不将这种文本替换直接作为通用配置解析器。
5. [cache_verifiers.py](../dingofs-new-autotest/framework/verifiers/cache_verifiers.py) 用缺失默认零和计数增量判断。新方案显式区分缺失、重置、污染与零值，并保留归因要求。
6. [concurrent_flush.yaml](../dingofs-new-autotest/testcases/shared_fs_semantics/concurrent_flush.yaml) 明确标为 seed，目前步骤是写入后读取校验。迁移时不能因名称含 concurrent/flush 就计为并发 flush 覆盖；必须补齐并发操作和相应 Oracle。
7. [allowed_failure 处理](../dingofs-new-autotest/framework/orchestrator/scenario_runner.py) 根据用例级原因转换失败状态。新框架保持原始状态，并把可选、精确匹配的门禁豁免放在独立策略层。

### 16.2 本次优化的优先级

- P0：Recipe/Suite 命名和共享用例组合；client/cache 配置来源与有效配置；阶段化健康检查；Operation/Verifier 边界。它们直接决定低配置接入、生命周期复用和并发正确性。
- P1：离线重建报告、Allure 导出、按变更恢复的完整诊断、Suite 选择来源和覆盖对账。随着自动化交付逐步完成。
- P2：精确已知缺陷豁免、更多 legacy 外部桥接。首版保留边界与元数据，不为这些能力引入独立服务或第二套执行语言。

继续保持一套 Go 行为实现、一套执行内核和轻量 CLI。新增内容主要填补配置、验证、恢复和运行诊断的边界，不要求开发者维护更多必填配置。
