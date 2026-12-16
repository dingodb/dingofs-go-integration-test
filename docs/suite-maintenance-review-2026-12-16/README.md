# DingoFS Suite 划分与维护成本评审

> 这是实施前的评审记录。两份试验补丁已合入工作区，保留供查阅，当前配置无需再次应用。最新入口和资源见[生成索引](../generated/suite-index.md)，查询与计划比较见[选择指南](../suite-selection.md)和[对比说明](../scenario-analysis.md#对比两份离线计划)。

2026-12-16 · 正式 Suite v4 · 16 TiKV 与 40 DingoStore 环境 v3 · 离线评审

**建议保留按资源管理方式分目录、按验证目标分文件的结构。使用者从 Run 选回归范围，维护者从场景的主要断言找 Suite。** 先把入口、权限和引用关系做成一张自动更新的表，再简化一致性和缓存配置。现有 v4 能支持这两项试验，暂时无需新语法。

按[正式文件发现规则](../../internal/config/suite_coverage.go#L16)统计，10 份文件包含 35 个具名 Suite、95 条覆盖规则。按[参考环境](../../configs/environments/)共展开 146 个 Group、373 个用例实例，覆盖 136 个不同 Case。373 是累加所有独立入口的结果。40 环境的 [full](../../configs/runs/full.yaml) 实际计划为 136 个 Case、250 个场景和 274 个执行项。[全部入口和用例反查](../generated/suite-coverage.md#suite-总览)

## 1. 当前按什么分，哪些边界值得保留

| 当前层次 | 实际划分依据 | 建议的维护边界 |
|---|---|---|
| `attached/`、`managed/` | 复用已有挂载，或由框架控制客户端、挂载和缓存成员 | 保留。目录帮助找文件，真正的执行模式取决于配置解析。纯缓存成员也属于 Managed |
| 8 份通用 Managed 文件 | 被验证的行为和所需资源 | 保留。遇到分类交叉，先看失败时要证明哪条行为，再看是否需要独立资源 |
| 两份 `16-tikv.yaml` | 指定集群的已有挂载能力和动态资源组合 | 保留兼容入口。16 已有挂载覆盖 58 项，Managed 补齐 32 项。两边 Case ID 交集为空。新集群先复用通用文件，能力差异写进环境及 Run |
| 文件内的 `suites` | 同时包含范围、测试语义、拓扑、权限和诊断用途 | 允许单独执行有明确理由的专项。把“哪天跑、发布跑哪些、在哪台节点跑”留给 Run。局部复测用筛选 |
| `coverage_rules` 与 Profile | 用例与角色组合的配对 | Case 定义步骤、断言和能力。客户端预设定义单角色参数，拓扑定义角色搭配与资源，Suite 选择需要验证的配对 |
| [11 份 Run 清单](../../configs/runs/README.md) | 回归目的、跨文件选择、顺序和路由 | 快速检查用 `smoke`，日常用 `regular`，全量审计用 `full`，发布必测由 `release` 引用 `full`。不要另抄一份发布 Case 表 |

**入口命名约定。** 新增入口用 `integration` 表示领域基线，用 `smoke` 和 `regression` 表示有固定选择理由的子集。专项优先描述验证目标，如 `close-to-open`。仅改变客户端数量或缓存参数时先用 Profile，只有需要独立执行时再保留专名。用例是否涉及故障、是否只作观察，由执行要求和计划分类给出，不从名字推断。已有名字供脚本继续使用。

### 维护一个新场景时怎么选文件

| 主要验证目标 | 首选文件 | 容易混淆的边界 |
|---|---|---|
| 文件、目录、inode、链接、xattr 或工具兼容性 | [filesystem](../../configs/suites/managed/filesystem/basic-operations.yaml) | 即使需要两三端，主要检查文件语义也放这里。切换子目录挂载或管理文件系统另选下项 |
| 子目录、配额、目录统计、预热、回收站 | [filesystem-management](../../configs/suites/managed/filesystem/management.yaml) | 区分同机挂载与管理权限。`accounting` 可独立验收目录统计，不受配额能力缺失影响 |
| 单端缓存命中、暂存、填充、写回路径 | [client-cache](../../configs/suites/managed/client/cache.yaml) | 若要一起创建和回收临时缓存组，优先看缓存联测 |
| 发布后另一端何时看到哪个版本 | [consistency](../../configs/suites/managed/client/consistency.yaml) | 关闭重开、读端缓存对照、一写两读都归这里。改变读端参数先考虑 Profile |
| 重启、崩溃、积压后的恢复与持久性 | [recovery](../../configs/suites/managed/client/recovery.yaml) | 区分正常停止、故障后必须恢复、仅作行为观察 |
| 客户端与临时缓存组的交互 | [cache-integration](../../configs/suites/managed/distributed-cache/integration.yaml) | 客户端和隔离组共同准备与回收。仅操作缓存成员时看下两项 |
| 缓存成员生命周期、成员关系与信号重启 | [cache-member](../../configs/suites/managed/distributed-cache/member.yaml) | 不挂载客户端，独立成员池，部分用例需要进程故障授权 |
| 多目录、容量比和磁盘水位 | [cache-capacity](../../configs/suites/managed/distributed-cache/capacity.yaml) | 普通目录测试与需要节点本地特权磁盘夹具的测试分开 |

例如 `data.remote_cache_overwrite_visibility` 在 [consistency](../../configs/suites/managed/client/consistency.yaml#L216) 验证无缓存写端与共享远程读端，在 [cache-integration](../../configs/suites/managed/distributed-cache/integration.yaml#L36) 验证临时组下的双端配置。保留一个 Case 定义以及两个明确的覆盖配对。以 Case 前缀、客户端数量或缓存开关作为目录主轴，都会把其中一个维度重复写进其他层。

## 2. 按优先级处理的问题

### P1　让使用者能选对入口，并在执行前看清权限

[选择指南](../suite-selection.md#L9)写的是日常从 2 份文件选 4 个 Suite。[regular.yaml](../../configs/runs/regular.yaml#L4) 实际从 3 份文件选 6 个，指南的入口表缺了 `filesystem/regression`、`filesystem/continuous`、`consistency/regression` 和 `cache-integration/isolated-clients`。[策略文档](../integration-test-strategy.md#L36)还写着日常 72 项、20 批、30 次初始挂载。当前严格计划是 75 项、21 批、32 次。照旧表准备环境，容易漏掉 tar 依赖和历史回归用例。

**建议只人工维护“按目标怎么选、为什么单列”。** 从[现有覆盖清单生成器](../../internal/config/suite_coverage.go#L31)和离线计划生成入口表，用已有 `--check` 校验。每行显示文件和 Suite、被哪些 Run 选中、代表环境、客户端数、缓存池或外部工具、故障与管理权限、是否只观察。未完成能力探测时标明待确认。按 Case 反查优先复用[已生成的索引](../generated/suite-coverage.md#case-覆盖索引)。目前 [`suites list` 必须先给文件](../../internal/cli/configuration.go#L87)，后续可在同一命令提供跨文件检索。

以下是使用者最需要看到的几行信息。执行授权仍由调用者显式提供。

| 想做什么 | 推荐入口 | 计划与条件 |
|---|---|---|
| 快速验证双端可见性和缓存 | [smoke](../../configs/runs/smoke.yaml) | 14 项、5 批，需要两端和已有共享组。这里只选 consistency 的两个入口 |
| 做日常回归 | [regular](../../configs/runs/regular.yaml) | 75 项、21 批，需要三个受控客户端、共享组和 tar |
| 在 40 做标准故障专项 | [cluster40-process-fault](../../configs/runs/cluster40-process-fault.yaml) | 7 项，需 `--allow-process-fault`。其中 5 项经本地客户端路由执行，直接用 40 主环境选 `recovery/fault` 缺少 `client.crash` |
| 操作缓存成员 | [cache-member/integration](../../configs/suites/managed/distributed-cache/member.yaml#L16) | 8 项中有 4 项涉及进程故障。完整执行需要 `--allow-process-fault` |
| 验证目录统计或特权水位 | [accounting](../../configs/suites/managed/filesystem/management.yaml#L38) 或 [cluster40-capacity](../../configs/runs/cluster40-capacity.yaml) | 前者 3 项，需 `--allow-filesystem-control`。后者 2 项，需 `--allow-disk-fixture` 并路由到缓存节点 |

`fault` 也不能代表全部进程故障范围。除了上表的 7 项，发布必测还有 [writeback-recovery](../../configs/suites/managed/distributed-cache/integration.yaml#L58) 的 2 项和成员管理中的 4 项。普通 [缓存联测 integration](../../configs/suites/managed/distributed-cache/integration.yaml#L19) 是 10 项，[独立 CI 同名入口](../../configs/ci/client-cache-integration.yaml#L107) 是 11 项且含故障。建议在入口表标出 CI 的独立分发方式和差集，保留其[自包含预设校验](../../internal/config/isolated_cache_profiles_test.go#L115)。

### P1　让覆盖和成本变化在合并前可见

用临时副本做了两次单变量修改，均未改动正式文件。

| 修改 | 离线结果 | 建议 |
|---|---|---|
| 在[单端矩阵](../../configs/profiles/topologies/single-client.yaml)给 `no-cache` 增加一个同参数、不同名的组合 | `client-cache/integration` 选中 33 → 36 项，仍为 33 个场景。`regular` 严格计划通过，75 → 78 项，场景数仍为 75，初始挂载 32 → 33。`full` 274 → 277 项，`release` 因矩阵摘要不符拒绝 | 对 `profiles: all` 自动显示新旧场景、执行次数、批次、挂载和排除原因的差异。同场景新增来源要解释用途 |
| 去掉 [filesystem/regression 的 jobs 覆盖](../../configs/suites/managed/filesystem/basic-operations.yaml#L45)，继承文件的 `jobs: 1` | `regular` 第 5 个选择加载失败。其他选择为 `jobs: 2`，[Run v1 要求 jobs 一致](../../internal/config/run_file.go#L109) | 在引用处说明并发约束。报错列出冲突的两个入口、实际值和继承来源。改 Suite 时检查所有引用它的 Run |

[单端缓存](../../configs/suites/managed/client/cache.yaml#L16) 的 122 个候选中有 89 个按路径静态排除，33 个适用。保留这种有意扩展的矩阵扫描，并保留远程写回的两个 `required_profiles`。固定冒烟组合和故障用例宜显式声明。把 `all` 机械替换成全部名字会使原来允许排除的组合也成为必选，改变[严格覆盖语义](../../internal/config/coverage_rules.go#L114)。

### P2　合并重复声明时保留独立执行的理由

[full](../../configs/runs/full.yaml#L19) 的 250 个场景中有 21 个来自多个入口，共 24 条额外来源。对当前计划运行 [analyze_scenarios.py](../../tools/analyze_scenarios.py)，16 条涉及会话隔离，8 条涉及批次并发，可复核合并候选为 0。建议保留现有执行计数与来源。`scenario_id` 表达[场景意图](../../internal/runner/scenario.go#L14)，不包含运行顺序、会话冷热状态和全部调度参数。

例如 `cache-smoke` 的 12 项都在 `cache-consistency` 的 37 项内。优先补充子集校验，显示每条冒烟用例对应的完整场景，避免两份列表独立漂移。现有[子集测试](../../internal/config/consistency_boundary_test.go#L27)已按组合名和 Case 对照 40 项跨文件清单，可再按解析后的场景核对直接父入口。

[日常清单](../../configs/runs/regular.yaml) 选择单端缓存 33 项、双端基础 26 项、缓存冒烟 12 项、一写两读 1 项，以及文件系统和一致性的历史回归 2 项和 1 项。两个 `regression` 固定了三项历史问题，其中文件系统两项横跨 `integration` 和 `tools`。目前 Run v1 只选整个 Suite，命令行也[不能叠加 Run 和 Case 筛选](../../internal/cli/cli.go#L191)。保留这两个小入口并标注选入原因，继续校验[六个历史失败组合](../../internal/runner/quality_test.go#L13)。待出现更多同类清单，再评估是否值得支持按有序的 Case 和 Profile 配对引用子集。

## 3. 两个可独立评审的 v4 配置试验

两份补丁仅供评审，在临时副本应用并核对。本次评审未改动正式 YAML、Runner、测试及发布摘要。行数含注释和空行，用于说明阅读位置及重复量。

### 建议先采用 [一致性配置试验](consistency.patch)

[consistency.yaml](../../configs/suites/managed/client/consistency.yaml#L132) 有 9 个入口、33 条规则、24 个内联组合，承担 full 中 137/274 个执行项。当前读者要翻过 131 行才看到可选 Suite。建议保留同一领域文件，调整内容分布。

- 5 个基础组合留在文件内。把 13 个分层对照和 6 个单变量对照集中到一份 `consistency-metadata.yaml`。只让两个元数据入口引用它。`regression` 改用已有 [multi-client.yaml](../../configs/profiles/topologies/multi-client.yaml#L19) 的同名双端组合。
- 当前多端默认值已是 [`final-consistency` 和 10 秒](../../internal/config/load.go#L802)。试验移除 6 处等值重复声明，在矩阵文件头注明约定，保留[单变量与契约测试](../../internal/config/profile_coverage_test.go#L12)。
- [cache-smoke](../../configs/suites/managed/client/consistency.yaml#L207) 原来要从 7 条规则和一张 `profile_order` 拼出 4 个组合各跑哪 3 项。改成每个组合一条规则，按首次出现顺序执行。节选如下。

```yaml
coverage_rules:
  - profiles: [dual.local-read.stage-off]
    cases:
      - data.unlink_recreate_visibility
      - meta.rename_overwrite_atomicity
      - data.close_to_open_visibility
  - profiles: [dual.writer-no-cache.reader-shared-remote]
    cases:
      - data.overwrite_visibility
      - data.remote_cache_overwrite_visibility
      - data.unlink_recreate_visibility
```

主文件 336 → 234 行，`suites` 第 132 → 33 行。新增矩阵 89 行，两份合计 323 行，净减少 13 行。代价是查元数据参数多打开一个文件，冒烟 Case 引用从 8 次增至 12 次。适合小而不对称的清单。`close-to-open` 的 4 个组合共测 7 项，现有一条规则已能说明 28 个任务，继续沿用。

### 有条件采用 [缓存资源试验](cache-resources.patch)

[distributed-cache.yaml](../../configs/profiles/topologies/distributed-cache.yaml#L6) 的 7 个组合都申请同一个池、相同成员、初始状态和作用域。仓库正式入口里仅 [cache-integration.yaml](../../configs/suites/managed/distributed-cache/integration.yaml#L7) 引用它。试验在该 Suite 文件顶层声明一次 `group_defaults.resources`，矩阵保留各组合差异。两份合计 163 → 117 行，联测 `integration` 仍是 10 项、10 个独立批次。

**采用前需确认外部脚本是否直接引用该矩阵。** 提取后，其他引用方也要提供资源声明。若需要矩阵独立复用，保留当前写法更稳妥。该默认值只填补[整个缺失的 resources 块](../../internal/config/group_defaults.go#L9)，显式块会整个替换，`resources: {}` 可关闭继承。默认声明不会让多个 Group 共用缓存进程。16 Managed 同时有普通客户端、专用缓存组和成员池，继续就地显式声明，避免新组合意外继承隔离池。

## 4. 日常维护规则与验收

1. **改步骤、断言或适用条件**，改 [Case 定义](../../internal/cases/README.md)。普通新增用例优先复用已有 Profile，只向匹配的一条或几条规则追加 ID。按覆盖目标决定是否进入 16、自包含 CI 和发布范围。
2. **只改客户端参数或多端搭配**，分别改 [clients](../../configs/profiles/clients/) 或 [topologies](../../configs/profiles/topologies/)。只改机器、路径、端口、可用资源时改 [environments](../../configs/environments/)。共享矩阵扩张时检查所有 `all` 引用方。
3. **新增 Suite 前写清独立执行理由**，例如不同权限、资源生命周期、节点路由、断言与诊断判定、独立超时预算，或稳定复用的回归子集。临时挑单例、标签或组合用现有筛选。需要组合已有入口或改变执行顺序时只改 Run。
4. **检查有效计划**。对比有序的来源、Case、Profile、场景、契约和排除项，再核对会话边界、权限、路由、资源、种子、超时和并发。当前 [v4 拒绝 case_sets](../../internal/config/setup_suites.go#L45)，[加载器也拒绝 YAML 锚点和合并键](../../internal/config/load.go#L245)。避免为了减少几行重复引入多级继承。

### 验证记录

- 评审期间公共环境切换到 v3，取 14:21（北京时间）的工作区副本，以同一版 Runner、相同目录与同一组环境分别展开基线和两份补丁合用的配置。核查 10 份 Suite 索引、35 个独立入口和 11 份 Run。通用 `process-fault` 使用[本机示例](../../examples/joint-cache/environment.yaml)，16 用自身环境，其他 Run 用 40。Run v1/v2 加严格覆盖，v3 走自身编排。按上述条件 11 份 Run 均可离线展开。
- 直接用 40 主环境且不额外授权时，两个管理入口要求文件系统控制权限，两个客户端中断入口缺少本地控制能力。补充离线验证后，`accounting` 可规划 3 项，`recovery/fault` 和 `diagnostics` 在本机示例中分别规划 5 和 8 项。`filesystem-management/integration` 仍受配额单位限制。full 通过[分开选择各 Profile](../../configs/runs/full.yaml#L32)保留 7 项能力缺口，release 另排除 8 项观察。
- 单独核对输入和选择摘要后，比对计划中的任务、顺序、批次、资源和调度参数，结果一致。full 的 33 个选择批次和 release 的 29 个选择批次逐项相同，[发布矩阵摘要](../../internal/regression/release.go#L37)均为 `00fb7b4c…`。两者各有 15 个选择的 `selection_digest` 改变。迁移后应新开运行，旧报告复测和续跑保留原输入。
- 基线 [离线质量脚本](../../tools/check_regression_quality.py)、配置包测试、试验副本的覆盖文档检查及导出、CLI、回归和 Runner 相关测试通过。额外启用 `profilemigration` 运行 [TestCoverageRulesMigration](../../internal/config/topology_snapshot_test.go#L34) 时，**原始配置已失败**。12 月 14 日快照的容量套件没有当前的 30 分钟预算，缓存联测也没有 `isolated-clients`。建议冻结该次迁移前后的成对样本，当前变更另做前后计划对照，保留历史快照。
- 以上均为离线结果，未连接集群、执行真实用例或验证运行耗时。仓库外对共享矩阵的直接引用尚未核实。

### 从仓库根目录复核

```bash
export PATH="$PWD/.tools/go1.24.13/bin:$PATH"
review_dir=$(mktemp -d)
runner="$review_dir/runner"
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
env40=configs/environments/40-dingostore.yaml
"$runner" plan --dry-run --summary --strict-coverage --run-file configs/runs/regular.yaml --environment "$env40"
"$runner" plan --dry-run --summary --config configs/suites/managed/consistency.yaml \
  --suite cache-consistency --case data.remote_cache_overwrite_visibility --environment "$env40"

# 保留可供重复来源分析的计划
python3 tools/check_regression_quality.py --output "$review_dir/plans"
python3 tools/analyze_scenarios.py duplicates "$review_dir/plans/full.json"
```
