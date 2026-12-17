# DingoFS 功能、模块、集成测试与开发自测的统一选测设计

工程维护一份可复现、可审计的测试资产。测试人员定义需要验证的行为和覆盖边界，开发人员可直接消费同一份资产。使用者身份不改变用例断言。选测范围、资源授权、验收要求分别指定。

## 1. 从任务进入

| 任务 | 用户提供 | 框架负责 | 完成标准 |
|---|---|---|---|
| 单点复现 | Case 或失败记录，可指定挂载 | 恢复原参数、角色和输入，展示与原现场差异 | 说明该场景复现与否 |
| 单功能验证 | 行为，如覆盖写后的缓存失效 | 选择正例、边界、对照及适用模式 | 功能必测组合都有结果 |
| 模块测试 | 模块和抽样或完整范围 | 展开模块内已评审场景，单列需专项授权的项 | 按模块基线列出漏测及原因 |
| 集成测试 | 业务链路或已有 Run | 组合多角色、组件和资源，验证跨组件状态变化 | 链路关键断言、独立回归项和清理分别验收 |
| 发布回归 | 版本、环境、发布清单 | 冻结计划、核对执行项和证据、审计 | 遵循既有发布判定 |
| 开发自测 | 已有挂载或新构建，可加功能名 | 推荐小范围，解释实际验证范围与耗时来源 | 按所选范围判定，注明未覆盖的正式要求 |

开发自测是简化操作的入口，可复用上面任意层次。测试人员也能使用快速入口。

## 2. 当前入口的真实含义

40-dingostore 离线计划复核如下。批次与初始挂载估算来自计划，不包含场景中的重挂。

| 选择 | 用例 | 场景 | 批次 | 初始挂载 |
|---|---:|---:|---:|---:|
| --module client-cache | 3 | 3 | 3 | 3 |
| [cache.yaml](../configs/suites/managed/client/cache.yaml) 的 cache-refresh | 8 | 8 | 4 | 8 |
| [cache-consistency](../configs/runs/cache-consistency.yaml) | 24 | 40 | 14 | 35 |
| [regular](../configs/runs/regular.yaml) | 42 | 75 | 21 | 32 |

模块当前默认取日常样本。cache-refresh 横跨本地、写回、共享远程和分层路径，八项中只有四项归 client-cache。cache-consistency 引用 consistency 和 recovery 两份配置。不同入口范围有交叉，不能按数量推断包含关系。计划应支持按场景比较新增、遗漏、参数差异和重复来源。

## 3. Feature 复核结论

保留按功能查找和选测的入口。撤回把 Feature 固定放在 Module 与 Case 之间的建议。功能描述使用者或其他组件能观察到的行为，允许跨模块、跨组件。模块沿用现有主归属，供维护和统计使用。开发人员选择改动点时，由索引推荐相关功能和需要核验的组件。测试人员可以直接从行为进入。

### 为什么不能直接按名称或模块生成

[当前目录](../internal/testscope/catalog.json)的 192 个 Case 分属 15 个模块。仅 ID 含 rename 的就有 17 个，分布在 mount、namespace、attr、meta-cache、recovery、distributed-cache、quota-stat 七个模块。这是检索线索，不能直接当作 rename 的验收范围。改名可以是被验证的行为，也可以只是触发缓存或目录统计变化的步骤。

同一模块内也存在不同证明力度。[远端按需读取](../internal/cases/definitions/cache/joint_remote_lazy_fill_read.yaml)和[节点冷热读](../internal/cases/definitions/cache/joint_remote_node_read.yaml)都有 single.isolated-remote.fill-on-read 路由。前者是日常样本，后者在 node-read 专项中。二者使用相同的挂载组合，只有后者检查冷读节点 miss 和 GET、复读节点 hit 且没有新增 GET。日常抽样无法代替节点改动的关键断言。

### 从三类开发改动复核

| 改动与功能入口 | 要验证的行为与可复用证据 | 验收边界 |
|---|---|---|
| Client 本地读缓存，覆盖写后重新读取 | [cache.refresh_local_overwrite](../internal/cases/definitions/cache/refresh_local_overwrite.yaml) 在双端建立 V1 热缓存，等长覆盖后等待一致性窗口，检查 V2 首读内容与回源、复读内容与本地命中 | 新 Client 要实际担任被测读端。不能外推至持续打开的 FD、即时可见或内部淘汰算法 |
| Client 元数据缓存，负目录项后的改名发布 | [meta.negative_dentry_rename_publish](../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) 先查目标不存在，再由另一端发布，检查窗口后的路径、属性与内容。可对照读端 VFS dentry 开关 | 查过不存在只证明访问前提。要归因到具体缓存层还要核验生效参数和该层证据 |
| MDS 命名空间，改名覆盖 | [metadata.rename_overwrite_identity](../internal/cases/definitions/metadata/rename_overwrite_identity.yaml) 核对新目标 inode 来源。[meta.rename_overwrite_atomicity](../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml) 核对最后发布后 10 秒边界的完整版本 | 后者并发窗口内允许记录临时缺失或内容差异。不能以 ID 声称严格原子性。若产品要求全过程原子可见，应另审接口契约、补足相应测试 |
| Cache 节点读服务，按需回源与热命中 | 节点冷热读用例中的 cold-node、warm-node 与客户端内容和路径检查共同验收 | 要求目标缓存构建实际服务该组。节点观测缺失时仅报告已取得的客户端证据 |
| MDS 与 Cache 成员管理，权重变更 | [cache_node.member_weight](../internal/cases/definitions/cache_node/member_weight.yaml) 在独立组核验权重修改、在线状态和恢复，无需挂载 | 不证明客户端请求按权重重新分布。该例见[成员 Suite](../configs/suites/managed/distributed-cache/member.yaml)，仅从日常路由建索引会漏掉 |

### 组件身份和功能结论分开报告

复用[改动联动表](dev-selftest-design/source-map.csv)推荐功能。例如 src/blockcache/remote 属于客户端访问路径，src/blockcache/node 是缓存节点，src/mds/cachegroup 涉及成员管理。路径只作推荐，共享实现允许多选。参与测试的进程、需要验收的新构建和故障归因分开记录。

[开发构建参数](../internal/cli/development.go)支持 Client 与 Cache。[开发入口说明](dev-selftest.md)中的 --mds-target 选择服务环境。MDS 自测可从已部署环境开始，先记录目标集群、FSID、MDS 构建及生效配置。多实例混部时需确认实际处理相关请求的实例，或核实所有可能服务该请求的实例均为目标构建。需要断言特定分片、事务或故障切换时，增加对应服务端证据。仅有挂载侧结果时可报告环境行为通过，指定 MDS 构建验证仍待确认。此建议不要求框架自动替换 MDS。

### 最小实现建议

1. 功能目录只维护稳定标识、名称、同义词和可验证的行为边界。以“改名覆盖”为例，分别列出 inode 身份、并发覆盖后最终版本。目录可展示未实现的验证点。Quick、Full、故障授权、缓存模式和组件名各自独立。
2. 从正式 Suite 建索引，关联功能验证点和已有 Case、必要的 Profile 条件及关键检查项。普适行为按 Case 关联，只有部分组合能证明的行为再限定场景。区分直接验证、辅助对照和仅供诊断。复用已有检查 ID 和断言结果，避免复制步骤或另写配对矩阵。
3. 计划先展开选定范围的必测验证点，再找场景。等价候选可任选其一，明确要求对照的模式必须分别满足。缺用例、无正式配对、资源不足、证据不足分别列出。抽样不能把目标本身抽掉。显式筛选与必测冲突时说明范围缩小。
4. 同一场景命中多个功能时复用结果，保留每个功能的证据来源和原有 Run 执行项。正式验收仍检查全部必测执行项。检查项删除、断言降级或关键配对消失时 CI 提醒复审。首期先试点三类改动，暂不要求全部 Case 增加字段。

## 4. 一份资产，多种选择方式

- Case 描述行为、操作、断言和能力要求。功能可以关联多个 Case，一个 Case 可支持多个功能。模块保留现有主归属。
- Profile 表达角色及缓存参数，Suite 发布经过评审的配对。场景标识应区分影响语义的参数、角色、链路、断言方式。执行记录另存实际环境、程序摘要、重试和来源。
- 建议先在现有 Suite 或其索引中为配对补充功能和抽样标记。模块完整范围来自正式配对和评审过的必测基线。新增用例无配对、必测配对被删除都应在 CI 暴露。避免给开发另抄一套矩阵。
- Run 继续承载多套件编排与正式验收。需要共享前置状态的连续行为应使用一个有步骤和断言的场景，禁止依赖两个独立用例的执行顺序。缺少跨步骤能力时再引入专门的流程抽象。
- 环境用于绑定资源。先保存请求范围，再匹配可执行范围，最后记录实际执行。未知配置不能推断缓存路径。已有挂载不会自动升级为受控挂载。

## 5. 用一个功能验证设计

选取覆盖写缓存失效。开发快速复现选 cache.refresh_local_overwrite。测试人员验证该功能时，按评审范围增加无缓存对照、本地命中前置证据和其他支持覆盖写的模式。删除重建、替换、缩短作为相邻行为分别列出，不能用它们代替覆盖写。若某路径尚无对应断言，记录为用例设计缺口。

模块验收再展开本地缓存的其他行为。联合测试可进一步验证写端发布、读端预热后刷新、远程缓存路径证据及重挂后的内容。若需要证明远程参与，必须核对对应角色的指标及数据版本，普通读回成功只能支撑内容断言。

## 6. 落地验收

1. 为现有计划增加范围摘要，首屏给出抽样或完整、必测数、可安排数、缺口、挂载成本和所需授权。细节可展开到 Case、角色和参数。保留现有命令默认值。
2. 首批试点包括 Client 读缓存、MDS 改名覆盖和 Cache 节点冷热读。以 client-cache 为例，提供按功能查找、模块完整预览和与日常样本比较。验收时核对三项日常样本和四项双端缺口，并确认远程专项不会因同属一个 Suite 被误算进本地模块。
3. 同一功能、范围、环境和参数从开发与测试入口生成相同场景集合。开发只传挂载时说明实际可测范围，只传构建时说明将使用哪个环境、启动哪些组件。资源不足时保留原必测分母。
4. 沿用[现有审计](regression-quality.md)。故障、诊断、隔离资源和发布必测继续独立判定。工具升级前后对比 regular、full、release 的场景及来源，防止简化入口改变正式覆盖。

相关说明见[功能回归操作](functional-test-workflow.md)、[缓存模式与选测](dev-selftest-design/cache-selection.md)和[运行清单](../configs/runs/README.md)。
