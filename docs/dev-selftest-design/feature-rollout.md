# DingoFS 轻量级 Feature 选测实施方案

2026-12-17 · 已接入 Runner。使用示例见[开发自测](../dev-selftest.md)和[测试人员工作流](../functional-test-workflow.md)。

## 1. 决策与边界

采纳 Case 上的可选 `features` 字段，增加一个受控词典和横向选测入口。保留 Domain、Module 主归属，保留 Tag 的测试特征语义。Suite 决定已评审的用例与挂载配对，Run 编排正式回归。Feature 只参与检索、选择和解释。第一期不增加独立执行器、功能专属 Suite、产品覆盖率或需要手工维护的验证点树。

使用者从三个问题进入。测哪个模块用 `--module`，测哪个行为用 `--feature`，复现具体逻辑用 `--case`。组件改动参考[源码联动表](source-map.csv)。指定构建是否实际参与验证沿用构建证据检查，MDS 服务环境和 MDS 新构建的区别见[统一选测设计](../testing-scope.md#3-feature-复核结论)。

### 当前仓库的约束

| 统计口径 | 当前基线 | 对实施的影响 |
|---|---|---|
| 已注册 Case | 5 个域、15 个模块、192 条用例 | 全库检索从已注册定义出发，未打标用例仍可被原入口选择 |
| 40 环境 full / release | 311 / 296 个去重场景，335 / 320 个执行项 | 标注后对照场景 ID、执行来源和断言分类，不按总数单独验收 |
| [Managed 常规路由](../../internal/testscope/catalog.json) | 164 条用例对应 274 条路由，55 条 Sample，14 条 Smoke，标志可重叠 | 28 条用例没有常规路由。仅凭模块样本或通用冒烟不能构建功能基线 |
| [Attached](../../internal/cli/attached.go) | 根据挂载数从已发布的 Attached Suite 取路由 | 不得把 Managed 场景改名为 Attached，未知参数不能证明路径 |

[首批 32 个候选功能及示例](feature-candidates.csv)为评审快照。每行仅核对一条真实用例，数字只属于该示例，不能当成功能总数。当前使用[自动生成的功能索引](../generated/feature-index.md)，运行时代码不读取评审快照。

## 2. 词典与打标

第一批试点 `rename`、`overwrite`、`cache-refresh`、`remote-cache`、`cache-node-read`、`writeback`。它们涵盖跨模块、单用例多模式、专项权限、节点证据和快测遗漏。后续按实际选测需要扩至 25～35 项。只在有独立选择价值时拆分功能。成员管理和容量各收敛为一项。fsync 和 fdatasync 的行为边界不同，不为凑数量将后者计入前者。未单列的 fdatasync 可直接选 Case。

词典位于 `internal/cases/features.yaml`，由 cases 包直接嵌入，避免本地和远程 Runner 依赖工作目录或另存一份生成词典。文件只能声明稳定 ID、中文名和打标边界。例如以下为节选。

```yaml
version: 1
features:
  overwrite:
    name: 覆盖写
    description: 验证已有文件被覆盖写后的内容或可见性。单纯 rename 替换不计入。
  cache-refresh:
    name: 缓存刷新
    description: 先建立旧版本缓存证据，再验证变更后的内容和读取路径。
  local-cache:
    name: 本地读缓存
    description: 具备本地加载证据，仅读回正确数据不够。
```

Case YAML 增量示例，文件为 [cache.refresh_local_overwrite](../../internal/cases/definitions/cache/refresh_local_overwrite.yaml)。

```yaml
features: [overwrite, local-cache, cache-refresh]
```

- 每个关联必须能指出一个实际断言或完整的断言序列。上例需要 V1 复读命中、V2 首读内容和路径、V2 复读命中。评审意见中列出证据，无需新增逐条映射文件。
- [远端按需读取](../../internal/cases/definitions/cache/joint_remote_lazy_fill_read.yaml)能标 remote-cache。只有具备 cold-node、warm-node 等节点证据的[节点冷热读](../../internal/cases/definitions/cache/joint_remote_node_read.yaml)才能标 cache-node-read。普通文件创建、清理、经过的调用不能作为打标依据。
- 只标该 Case 在命中范围内能稳定支撑的行为。若只有少数 Profile 有特定断言，先沿用 Suite 精确选择或拆分行为不同的 Case。不能依据 Profile 名推断路径。诊断、受阻和正式断言分列。
- 定义加载时校验 ID 格式、白名单、重复项、数量。通常 0～3 项，第 4 项仅限说明理由的复合矩阵，使用同一 Case 可选字段 `feature_exception_reason`，无理由或非四项却写理由时报错。超过 4 项一律报错。评审者确认例外合理性，不通过名字猜测矩阵。
- 全库构建时检查每个生效词条至少关联 1 个已注册 Case，不能用示例或未注册文件凑数。只有专项路由的功能允许检索，列表明确标明“仅专项”。没有正式配对的条目暴露为设计缺口。新增标签要有正反例，不能靠数量限制代替语义评审。

## 3. 一套筛选规则

第一期支持 `./devtest features`、`cases`、`plan`、`run` 和通用 Runner 对应的 list、plan、run 入口。位置参数 `./devtest CLIENT` 继续走现有同机流程。要同时选择功能和新构建，使用 `./devtest run --client-binary ... --feature ...`，不静默切换环境或建卷方式。

```bash
./devtest features
./devtest cases --feature rename
./devtest cases --feature rename --target 16-TiKV --attached
./devtest plan --target 40-dingofs-DingoStore --managed --feature overwrite --summary
./devtest plan --target 40-dingofs-DingoStore --managed --feature rename --smoke --summary
./devtest plan --target 40-dingofs-DingoStore --managed --module client-cache --feature overwrite --all-profiles --summary
./devtest plan --target 40-dingofs-DingoStore --managed --feature overwrite --environment-profile single.local-read.stage-on --summary
./devtest plan --target 40-dingofs-DingoStore --managed --feature cache-node-read --cache-binary ./build/dingo-cache --summary
```

| 输入 | 约定 |
|---|---|
| features 或 cases 无环境 | 展示全部功能或所有关联 Case，包括专项，给出主模块、对应路由数和示例。支持 JSON |
| cases 带环境 | 逐条显示该环境下的候选路由、快测入选状态及阻断原因。离线可安排不等于在线验证完成 |
| 重复 --feature | 取并集，去重，保留所有命中原因。未知值立即报错。每个显式点选功能都需要命中，否则 plan/run 返回 2 |
| --domain / --module | 继承现有域和模块之间的并集规则，再与 Feature 范围取交集 |
| --tag | 在功能范围内按现有可选测试特征求交集。包含 Feature 时不允许 Tag 绕过快测或授权。无 Feature 命令保留原有行为 |
| --case | 显式 Case 优先，须满足所有筛选条件，选其全部匹配常规路由并提示展开成本。显式项不存在或不兼容时阻断，不能被其他命中掩盖 |
| --all-profiles | 新增，仅在功能模式下展开匹配的全部常规路由。与单 Profile 互斥。仍排除诊断和特权专项 |
| --environment-profile | 功能模式下只选同名已发布组合，可选非日常常规路由。显示来源和每个角色的实际参数。同名组合若配置含义不一致，阻断并提示 Suite 精确入口 |
| --attached / --mount | 只使用当前挂载拓扑的已发布路由。默认从单端 smoke 或双端 quick 取与功能相交的项。--all-profiles 可扩大到对应 integration。拒绝 Managed 配方及重新挂载 |
| --smoke | 保留额外并入通用冒烟的含义，独立列出新增项和成本。与精确 Profile 同用时，只允许同 Profile 的冒烟，若无匹配则给出冲突提示，绝不拉入其他挂载 |
| --require-all | 第一阶段拒绝与 Feature 混用，避免把现有按模块 Case 的检查解释为全部场景验收 |
| --config、--run-file、专项授权 | 第一阶段不混入功能快捷选测。提示使用原有 Suite 或 Run 命令，单独确认范围与授权 |

默认可查询所有关联项。没有常规入口时给出具体 Suite、Profile、资源和所需授权，不能将授权标志视为选测请求。Feature 不能改变 release、full 的入选条件或执行顺序。

## 4. 快测与安全边界

### 先保证测对，再控制成本

现有业务入口的 `--smoke` 会做并集。直接复用 `Sample` 也有缺陷。data.overwrite 的 11 个常规 Profile 中没有日常样本，cache.refresh_local_overwrite 和 cache.joint_remote_node_read 也都没有。因此约定单独指定 `--feature` 就是功能快测，`--feature … --smoke` 是功能快测加通用冒烟。

1. 先按注册定义确定请求集合，再按已发布的常规或 Attached 路由取候选。故障注入、诊断、能力受限、磁盘夹具、文件系统控制等专项单列。已评审普通隔离组可保留，仍须满足组、池、成员和构建要求。大矩阵、长耗时、需重启或专用资源的项不自动进入快测。
2. [module-policy.csv](module-policy.csv) 的“快测候选”列只引用已有常规路由，格式为 `优先级:Case@Profile`。1 到 4 按数字升序，同级按用例 ID 和稳定目录顺序。由 [check_dev_modules.py](../../tools/check_dev_modules.py) 校验归属、去重、排除专项并生成路由索引。既有 Sample/Smoke 不自动成为 Managed 快测候选。
3. 每个功能选择优先级最高的可用候选。冷读热读等有状态验证在同一个 Case 内完成。附加冒烟与重叠候选统一去重。无候选时显式提示，不能自动扩大到全量。
4. 选择新构建时优先要求使用该构建的有效路由。新 Cache 构建不能用借用共享组代替。离线明确缺资源时可在等价快测候选中选择并记录理由；没有等价项则阻断。普通全组合模式、显式 Profile 或 Case 不得静默减少范围。运行中失败不得改选或降为跳过。
5. 本期以单功能常见路径 1～3 个场景、目标参考环境约 2～3 分钟为优化目标。记录构建准备、启动挂载、用例、清理及等待分段耗时。未实测前只报挂载数、批次与资源成本，不能承诺耗时。多功能请求、追加通用冒烟与全组合模式分别统计。

### 计划、执行与报告

计划保留请求、匹配用例、候选场景、入选场景、额外冒烟、预计批次与挂载数。逐条使用稳定原因码，如未抽样、仅专项、缺资源、拓扑不符、待在线核验、指定构建未使用。未选专项不能算 PASS。只命中通用冒烟时，不得判功能已验证。已选项缺资源、请求功能零命中或参数冲突时返回 2，执行前阻断。成功仅表示本次所选范围通过。

多个功能命中相同路由时保留全部来源，复用现有路由与场景身份逻辑，不按 Case ID 跨 Profile 合并。正式 Run 中的多来源执行项保持不变。rerun 使用冻结的原场景和参数，不按最新词典重新选测。Feature 标签不改变执行契约，但 Case YAML 原文参与 DefinitionDigest，补标后历史严格复测可能因摘要不同被拒绝。保留原版本 Runner 或按新版本重新生成计划，禁止放宽历史校验。

## 5. 合入步骤与验收

| 顺序 | 修改位置 | 合入条件 |
|---|---|---|
| 1. 元数据与只读查询 | [definition.go](../../internal/cases/definition.go)、[definition_load.go](../../internal/cases/definition_load.go)、[registry.go](../../internal/cases/registry.go)、[cases.go](../../internal/cli/cases.go) | 加载、复制、序列化、全文索引及词典门禁通过。试点 Case 逐条评审，旧定义仍合法。仅标注变化时行为摘要不变 |
| 2. 统一选测 | [testscope](../../internal/testscope/catalog.go)、[modules.go](../../internal/cli/modules.go)、[dev_inspect.go](../../internal/cli/dev_inspect.go)、[attached.go](../../internal/cli/attached.go) | 共用一个筛选函数。无环境查全部，有环境列候选，与 plan 的选择理由对得上。生成索引使用完整注册表和正式场景清单，不局限于常规路由 |
| 3. 命令及报告 | [cli.go](../../internal/cli/cli.go)、[devtest.go](../../internal/cli/devtest.go)、[dev_execution.go](../../internal/cli/dev_execution.go) | 检查命令白名单、快捷入口自动追加 smoke 的条件、组合参数错误和报告来源。plan 与 run 在相同输入下使用同一组选择，复测保持原范围 |
| 4. 回归及扩展 | [模块校验](../../tools/check_dev_modules.py)、[回归审计](../../tools/check_regression_quality.py)、使用指南 | 先核对试点场景并在线测时，再逐批评审其余 Case。无 Feature 旧命令的选择、授权、来源和批次不漂移 |

### 必测反例

- 词条拼错、重复、无引用、四项无理由、五项、空功能名均被拒绝。未标注的旧 Case 能正常加载。
- rename 跨 namespace 与 meta-cache。加模块条件后取交集。并发最终一致性不得显示为全过程严格原子性。
- overwrite 快测不会自动运行 11 个组合。显式选择 data.overwrite 的 single.local-read.stage-on 时只生成该场景。双功能同时命中 cache.refresh_local_overwrite 时调度一次、保留两个来源。
- 节点冷热读验收必须出现 cold-node 和 warm-node。普通远程读取或只有通用冒烟时不能满足 cache-node-read。
- writeback 不自动启动进程故障。16 环境缺组绑定或指定池时给出具体缺口。已有挂载缺少专项路由时不能自动切换为 Managed。
- 旧版和新版分别保存 cases audit、模块默认计划、通用 smoke、regular、full、release 的 JSON。逐项比较场景、来源、分类与执行契约，单列允许改变的 YAML 摘要。回归报告分开记录离线选测结果和实际运行证据。


## 更新索引

1. 修改词典或 Case 的 features 后，重新构建 Runner。增删快测候选时仅调整 module-policy.csv。所有新增路由须已被正式 Suite 发布。
2. 修改 Case 原文会改变定义摘要。先比较新旧 full 的全部执行项、来源和契约，确认变动可接受后按发布流程更新 release.yaml 的 matrix_sha256。
3. 执行 `python3 tools/check_dev_modules.py --write --runner ./bin/dingofs-test-runner`，重新构建两个 Runner，再不带 --write 复核。生成的 catalog.json 与 feature-index.md 均不手改。
4. 执行 `go test ./internal/cases ./internal/cli -run TestFeature` 和 `python3 tools/check_regression_quality.py`。发布门禁仍以正式计划为准。
