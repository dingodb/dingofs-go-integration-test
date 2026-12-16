# DingoFSTest 的用例与缓存模式组合评审

2026-12-15 · 以 40 集群的正式配置为主，交叉核对 16 TiKV 的 Attached 和 Managed 计划。本文中的任务数来自离线计划。历史实测单独标注。

## 建议保留现有组合方式，改变验收方式

**保留 Case、环境 Profile 和 Suite 三层。通用功能按配置复用，缓存专项按角色和实际路径验收，恢复专项还要证明发生了目标状态转换。** 最优先的改动是补齐静态约束，以及让评审者能从结果看出每条用例证明了什么。

测试人员可以用一个问题决定是否复用 Case。把两个客户端都换成无数据缓存配置，原来的步骤、前提和通过条件还成立吗？

| 测试目标 | 如何组织 | 哪些证据足以支持结论 |
| --- | --- | --- |
| 覆盖写、截断后重新打开文件 | 复用同一个 Case，按风险选择多种 Profile | 在约定边界读到预期版本，长度、内容和相关属性正确 |
| 读端直接读取必须经过远程缓存 | 复用读写动作，单列路径检查，声明读端角色要求 | 读端绑定正确，静默窗口有效，远程读字节与命中增加，本地加载和未命中无增量 |
| 证明缓存节点冷读回源、热读命中 | 独立组专项，保留冷、热两次观测顺序 | 除客户端证据，还需节点首次 miss 和对象 GET、复读 hit 且无新增 GET |
| 写回重启重放 | 独立会话，显式控制积压和缓存目录复用 | 停机后仍有本次写入的块，新写端接管并上传这些块，暂存排空，独立读端内容正确 |
| 成员管理、磁盘容量 | 按资源和生命周期选择，不需要文件系统客户端的用例不用绑定客户端缓存模式 | 成员状态、磁盘指标、资源身份及回收结果 |

可直接复用已有的[节点冷热读检查](../internal/cases/definitions/cache/joint_remote_node_read.yaml)、[重启恢复流程](../internal/runner/remount.go#L175)和[块身份跟踪](../internal/runner/stage_trace.go)。这些例子说明，冷热、积压和故障时点需要在步骤中建立并验证。启动参数只能给出可能经过的路径。

## 当前组合已经解决了什么

1. **角色可以不对称。** [客户端预设](../configs/profiles/clients/)定义参数，[拓扑](../configs/profiles/topologies/multi-client.yaml)把预设分配给角色，包括无缓存写端搭配远程读端。共享组、独立组及其控制权限也影响测试能力。将这些条件压成一个全局缓存模式会丢失信息。
2. **覆盖范围和资源调度能分别调整。** [覆盖规则](../internal/config/coverage_rules.go#L114)展开候选，[适用性判断](../internal/applicability/cache_read_profile.go#L38)按绑定角色和参数匹配。[会话拆分](../internal/config/setup_suites.go#L264)区分普通复用、全新客户端和独立组联测。批内串行观测仍可能沿用同一个挂载，不能据此假设缓存已冷。
3. **场景与执行来源分开。** [场景身份](../internal/runner/scenario.go#L112)描述离线测试意图，包含 Case、角色参数、主机共享关系、资源和一致性窗口。[发布清单](../internal/regression/release.go#L34)还冻结来源、分类、定义和契约摘要。场景相同仍可能有不同的前序负载和缓存状态。

| 40 集群入口 | 不同 Case | 不同场景 | 计划执行项 | 说明 |
| --- | ---: | ---: | ---: | --- |
| smoke | 9 | 14 | 14 | 5 批，预计初始挂载 10 次 |
| regular | 42 | 75 | 75 | 21 批，预计初始挂载 32 次 |
| full | 136 | 250 | 274 | 包含 8 个观察场景和 7 个当前不支持的场景 |
| release | 127 | 235 | 259 | 保留全部必测来源 |

全量中 98 个 Case 仅对应一个场景，38 个对应多个场景。14 个 Case 无需客户端。场景维度还包括资源和拓扑，不能用单场景比例推算漏测率。应当对照每个风险点的必测集合检查缺口。

日常回归若每项沿用所在批次的拓扑并单独启动，按各批的任务数乘以初始挂载数再求和，估算需要 118 次。批量复用减少了 86 次预计初始挂载，约 73%。该估算不含重挂、重试和等待，不能等比例换算成耗时。

全量多出的 24 条执行来源中，[仓内分析工具](scenario-analysis.md)按整组评估后，16 条涉及隔离，2 条允许批次并发，6 条的整组内容或顺序不同，可合并候选为 0。可以复用冒烟和集成的选取规则，保留各自独立的执行证据。

## 三个会影响判定的问题

### 1. 观测能力和读端路径要求有一处脱节

[远程缓存改名用例](../internal/cases/definitions/metadata/remote_cache_rename_overwrite_atomicity.yaml#L41)要求读端远程命中。[注册表](../internal/cases/registry.go#L126)只给它声明了 `cache.observe`。[Managed 能力判断](../internal/applicability/match.go#L13)在存在客户端时就提供该能力。审计 136 个 Case，30 个声明了 `cache.observe`，其中仅这一条没有同时声明 `cache_read_profile`、`role_caches` 或 `joint_mode`。

用临时 v4 Suite 逐条显式选取 Case 和双端 Profile，执行 `plan --dry-run --strict-coverage`。原版共比较 7 个 Case 与 6 种双端配置，下表摘取决定方案的几组。

| Case | 双端无数据缓存，stage 开 | 写端无缓存，读端远程填充 | 双端共享远程填充 |
| --- | --- | --- | --- |
| `meta.rename_overwrite_atomicity` | 入选 | 入选 | 入选 |
| `meta.remote_cache_rename_overwrite_atomicity` | **入选，缺前置约束** | 入选 | 入选 |
| `data.remote_cache_overwrite_visibility` | 拒绝 | 入选 | 入选 |
| `data.remote_shared_cache_overwrite_visibility` | 拒绝 | 拒绝 | 入选 |

入选仅代表待探测，拒绝是单条显式选择无法满足要求，退出码为 2。正式清单给远程改名用例选的是共享或独立远程组，没有发现正式清单把它配到无缓存上。风险发生在后续编写和扩展 Suite 时。

**已验证的最小原型。** 在临时 Go overlay 中仅将该条注册改为以下写法，沿用当前正式场景的读端能力。

```go
withRoleCache(pairRegistration(RemoteCacheRenameOverwriteAtomicity, "cache.observe"), "client2", "remote-fill")
```

六组中，双端无缓存、本地读缓存及两种纯本地写回从入选变为拒绝，另外两组仍入选。40 全量的 274 条 Case、Profile、场景 ID 及顺序与原版一致，3 条执行来源的契约摘要发生变化。16 TiKV 的 58 条 Attached、32 条 Managed 计划与原版一致。原发布摘要按设计拒绝了新契约。落地时应先复核这 3 条来源再更新摘要。

原型使用的 `remote-fill` 还要求写时填充和纯远程配置。若要兼容按需填充或分层模式，需按实际断言放宽到读端可走远程路径，并保留运行时命中检查。双端同组只对要求共享关系的专项强制。没有修改正式注册表和发布清单。

### 2. 写回配置下的功能通过容易被解读为写回已发生

[三条改名及重建用例](../internal/cases/registry.go#L89)验证改名发布、旧句柄和 inode 身份。正式套件使用 [default-suffix](../configs/profiles/clients/local.yaml#L63)。例如 [改名发布](../internal/cases/normal_publish_cases.go#L37)使用无扩展名的 `payload` 和 `payload-next`，执行 fsync、关闭和改名，检查新版与临时路径。这些检查本身没有证明文件符合写回后缀策略，也没有证明发生了暂存。

建议保留现有功能结果。若发布要求证明写回时改名，再单列专项，选择明确匹配文件名的后缀策略，核实运行时参数和本次写入的暂存增量。若目标进一步要求**改名时仍有待上传块**，必须在改名边界确认该状态。fsync 可能改变待上传集合，不能单靠提前写入来推断。状态未形成时记录证据不足，已有明确功能错误仍记录失败。

历史运行 `output/cluster40-full-20261214-191601/review.md` 第 37–38 行有直接例子。常规重启恢复两次在停机时都没有待重放块。限制带宽、分片和上传并发后，4 个块有 3 个留到旧端停止以后，由新端上传并通过内容核验。该历史样本支持把积压状态列为专项前提，无法推断当前构建的实测表现。

### 3. 多配置回归和单变量诊断回答不同的问题

- [负目录项改名发布](../configs/suites/managed/client/consistency.yaml#L161)的默认读端与 `vfs-dentry-off` 还同时改变了 `cache_store` 和 `enable_stage`。这组配置可发现差异，定位 TTL 应使用 [metadata-single 的单变量校验](../internal/config/profile_coverage_test.go#L13)，再核对节点实际生效参数。
- [本地暂存加远程写回的两个流程](../internal/cases/local_stage_remote_fill_false_writeback.go#L13)在清缓存前分别读取一次和两次。要归因填充开关，应该固定文件大小、预热、读取次数、缓存初态和采样窗口。第二次热读仍有独立覆盖价值。
- [多客户端契约](../internal/config/load.go#L768)限定为 10 秒最终一致性。`close-to-open` 验证约定边界重开时的结果。[并发改名](../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml#L19)记录中间状态，允许窗口内暂时缺失或内容不一致。若产品另有即时可见、整个并发期间只读到完整版本的要求，需增加对应契约和断言，单列验收。

## 用实验证据选择覆盖规则

当前 [单端集成](../configs/suites/managed/client/cache.yaml#L13)由 2 个通用 Case 遍历 11 种配置，再按路径选出 11 个专项任务。有 89 项候选在规划期静态排除。临时对照保留通用用例的 `profiles: all`，将专项改成逐项列出匹配的 Profile。随后分别向矩阵加入一项预设，观察两种编写方式的差异。

| 单端矩阵 | 现有规则的候选 / 入选 | 专项逐项列举的候选 / 入选 | 对新增配置的影响 |
| --- | ---: | ---: | --- |
| 现有 11 项 | 122 / 33 | 33 / 33 | 入选场景及顺序相同，均为 11 批 |
| 单独增加限速本地写回 | 133 / 36 | 35 / 35 | 现有规则自动选中 `cache.local_disk_writeback_read`，列举版只多两个通用用例 |
| 单独增加关闭 stage 的无缓存配置 | 133 / 35 | 35 / 35 | 两版严格规划均成功，新配置均只入选两个通用用例 |

第三行体现了覆盖策略的边界。[路径匹配](../internal/applicability/cache_read_profile.go#L64)对这些专项统一要求开启 stage。严格模式检查已声明的要求，不会自动要求每个新增 Profile 都有缓存专项。是否需要关闭 stage 时的无缓存路径证明应由测试目标决定。

**推荐混合策略。** 保留适用性筛选和排除原因，通用行为在选定的小矩阵内遍历。只有确需锁定的组合才显式列举或用 `required_profiles` 保底。给新增 Profile 的评审输出三列，分别是新增通用用例、匹配的路径专项、预期但未匹配的专项。最后一列要从独立评审的风险目标计算，不能从同一份入选列表反推。

当前不建议全库笛卡尔积或全面改用两两组合。将来可用两两组合补充低风险参数探索，保留写回与重启、旧句柄与覆盖写后重开、负目录项与改名发布等具有明确操作顺序的必测场景。抽样只在合法角色组合中进行。

## 建议先试一个四场景对照

历史运行 `output/cluster40-full-20261214-191601/review.md` 第 31 行记录了一个值得复验的现象。覆盖写后先读旧句柄，再关闭重开，默认配置曾读到旧版。仅读端关闭 `fuse_enable_keep_cache` 后，新句柄读到了新版。两组跳过旧句柄读取时都通过。这提示应把**操作顺序和页缓存策略一起纳入覆盖**。这里的无数据缓存配置仍可能使用内核页缓存。

复用[已有的两条用例](../internal/cases/held_fd_semantics.go#L85)，固定双端 `dual.no-cache.stage-off`、4 MiB 文件、第一次读 64 KiB、覆盖后等待 10 秒。控制变量如下。

| 覆盖写满 10 秒后的操作 | 读端保留页缓存 | 读端关闭保留 |
| --- | --- | --- |
| 直接关闭旧句柄后重开 | A | B |
| 先读旧句柄，再关闭重开 | C | D |

A 与 C、B 与 D 检查多读一次旧句柄产生的影响。A 与 B、C 与 D 检查缓存保留开关的影响。四格的新句柄均须读到完整 V2，旧句柄版本仅用于诊断。记录每次新旧句柄读取时刻和是否下发 FUSE 读请求，减少把时序差异误判为缓存原因的可能。

下面的 v4 片段可在临时 Suite 中使用。读端开关属于[环境实例覆盖项](environment-yaml-configuration.md#覆盖基础文件中的参数)，在两份临时环境的 `environment.clients.instances.client2.base_config_overrides.fuse_enable_keep_cache` 分别指定 `true` 和 `false`，其他配置相同。使用当前 Runner 已离线验证，每份环境选中两项，共得到 4 个不同的场景 ID。实际复验还要核对读端生效参数。

```yaml
version: 4
profile_files: [../../../profiles/clients/local.yaml]
environment_profiles_file: ../../../profiles/topologies/no-cache-clients.yaml
suites:
  reopen:
    coverage_rules:
      - profiles: [dual.no-cache.stage-off]
        cases: [data.overwrite_reopen_visibility, data.write_during_read_consistency]
run: {timeout: 10m, seed: 1, jobs: 1, group_jobs: 1}
```

## 团队落地顺序

| 优先级 | 谁负责 | 改动与验收 |
| --- | --- | --- |
| P0 | 自动化框架维护者 | 补读端路径约束。加无缓存拒绝、读端远程允许、共享要求单独验证的规划测试。审查受影响的契约和发布摘要 |
| P1 | 用例作者与缓存测试人员 | 在现有 Case 检查中标明功能、路径、恢复的证据要求。先试点写回改名和重启重放。缺必需路径证据时，内容正确也不能让专项通过 |
| P1 | 套件维护者 | 按角色列出每个新增 Profile 命中的通用用例和专项。为每个风险点指定必须覆盖的组合或说明仅做功能对照，CI 比较变更前后差异 |
| P2 | 日常回归和发布负责人 | 按场景看覆盖，按执行项保留来源、契约、清理与失败。比较同一操作序列的参数差异，分开查看配置选中、路径已证实和证据不足 |

新增普通功能用例仍沿用 Case YAML 和 Suite YAML。步骤和检查相同的变体共用 Case，仅客户端参数变化时增加 Profile。若预期相反或故障、初始状态、观察边界改变，则复用动作，单独定义检查和场景。保留现有 ID 便于历史追溯，避免要求所有用例复制一份缓存参数表。

## 离线复核入口

本次用项目内 Go 1.24.13 从源码临时构建，执行了 49 项相关顶层测试，覆盖配置、适用性、用例、调度和回归包。未执行真实集群测试。以下命令在项目根目录执行，只构建临时程序并生成计划。

```bash
work=$(mktemp -d)
runner="$work/runner"
env40=configs/environments/40-dingostore.yaml
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" cases audit > "$work/cases.json"
"$runner" plan --dry-run --strict-coverage --config configs/suites/managed/client/cache.yaml \
  --suite integration --environment "$env40" > "$work/client-cache.json"
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/regular.yaml \
  --environment "$env40" > "$work/regular.json"
"$runner" plan --dry-run --run-file configs/runs/full.yaml \
  --environment "$env40" > "$work/full.json"
python3 tools/analyze_scenarios.py duplicates "$work/full.json"
```

复现远程改名的静态错配时，在同一终端运行以下最小计划。原版应当输出一个待探测任务。将用例 ID 换为 `data.remote_cache_overwrite_visibility` 后，原版会拒绝该配置。

```bash
mkdir -p "$work/configs/suites/managed"
cp -R configs/profiles "$work/configs/"
cat > "$work/configs/suites/managed/probe.yaml" <<'YAML'
version: 4
profile_files:
  - ../../../profiles/clients/local.yaml
  - ../../../profiles/clients/remote-shared.yaml
environment_profiles_file: ../../../profiles/topologies/multi-client.yaml
suites:
  probe:
    coverage_rules:
      - profiles: [dual.no-cache.stage-on]
        cases: [meta.remote_cache_rename_overwrite_atomicity]
run: {timeout: 30m, seed: 1, jobs: 1, group_jobs: 1}
YAML
"$runner" plan --dry-run --strict-coverage --config "$work/configs/suites/managed/probe.yaml" \
  --suite probe --environment "$env40"
```
