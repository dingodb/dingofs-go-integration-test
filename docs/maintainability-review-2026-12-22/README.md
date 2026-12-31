# DingoFS 测试框架长期可维护性复核

> **历史记录**　[历史评审与实测](../README.md#历史评审与实测) · [当前回归与验收](../regression-quality.md)。结论、配置和行号对应当时版本。原始运行产物需从当时的工作区或归档中查找。

2026-12-22 · 基于 `80a99e8` 及复核时工作区的未提交变更 · 40-dingofs-DingoStore 环境离线计划 · Go 1.26.12

**建议保留现有架构，先修复失败定位和新增用例流程中的具体问题。** 现有组合筛选、批次复用和发布审核都有实测价值。后续如果普通用例仍持续要求修改多个 Go 包，再按实际重复模式提取共用动作。此次只读分析已有运行报告，所有试改都在临时副本或 Go overlay 中完成。

[10 份计划统计](plans.csv) · [两次目录改名失败的逐场景证据](rename-evidence.csv) · [现有套件职责](../suite-responsibilities.md) · [用例接入约定](../../internal/cases/README.md#新增用例的接入约定)

## 一、决策与优先级

| 优先级 | 发现 | 建议动作 | 验收信号 |
|---|---|---|---|
| 立即核实 | 目录树改名后旧路径仍可访问，两次报告各 5 项失败，2 种配置匹配当前发布必测项 | 交由客户端与框架维护者联合定位，保留原时限、断言和失败状态 | 同一轮能关联旧名查询、父目录枚举及客户端和 MDS 证据。原异常消失需另有相同契约的实测结果 |
| 优先修复 | 重复步骤的错误提示使用首个步骤 ID | 校验时输出当前调用的最终 ID，保留原始检查键的匹配规则 | 第二次读回删去一条检查时，明确报第 3 步 `read-v1-2`，已有成功场景身份不变 |
| 优先简化 | 新用例独立计划能通过，正式接入牵动模块归属、总量测试、全量和发布审核 | 统一列出缺失条件。用目录集合校验归属，用明确的发布清单审计范围 | 新增普通 Case 无须改通用 Go 测试里的数量常量，漏归属、错归属、漏入全量、发布变更仍可拦截 |
| 逐步优化 | Runner 有依赖具体 Case ID 的执行分支 | 先收敛已有重复语义，保留安全策略和特殊流程 | 相同能力由同一声明驱动，错误拓扑、未授权故障、未评审并发依然拒绝或保守执行 |
| 持续观察 | 覆盖范围会随 Suite 扩大，实际耗时集中在少量 Case | 用场景差异、挂载估算、实际耗时和检错证据一起决定选测范围 | 每次范围调整能列出新增风险、场景和代价。没有充分依据时不缩减发布范围 |

## 二、最值得先查的一份失败证据

### 现场已有记录

在 `output/runs/<RunID>/report.json` 中抽取已结束的两份 cluster40 记录。第一份 `617bec47ad10184abcf40eec1e647efe` 为 cache-all，耗时约 66 分钟，101 项中 96 通过、5 失败。第二份 `991012a83e95245486abdec15e1feaed` 的 5 项全部失败。两份记录的 Runner 摘要相同，结束时环境状态均为 ready。后者说明资源已释放，不能据此判定测试通过。两份属于同一环境的相关样本。

10 条记录均为 `meta.directory_tree_rename_visibility` 的 `verify-rename`。读端约在改名返回 10 秒后开始检查，父目录枚举时只看到 `new-tree`，同一轮内旧树的 6 个路径仍可 stat，3 个旧文件仍可读，3 个旧目录仍可枚举。各查询依次发生，不能当作同一时刻的快照。现有报告不足以确定故障位于内核缓存、客户端、MDS 或其他路径，也不能根据 5 个配置推断有 5 个独立缺陷。

| 出现相同失败的配置 | 匹配当前 release 必测 | 匹配现有已知问题规则 |
|---|---|---|
| `dual.no-cache.stage-on` | 是 | 是 |
| `dual.shared-remote.fill-on-write` | 是 | 是 |
| `dual.local-read.stage-off` | 否 | 否 |
| `dual.local-writeback.all-suffixes` | 否 | 否 |
| `dual.layered-cache` | 否 | 否 |

必测匹配核对了 `scenario_id`、定义摘要、契约摘要和 `required`。已知问题匹配核对 [cluster40 规则](../../configs/ci/cluster40-known-issues.yaml) 中的 Case、Profile、步骤、阶段与差异模式。这只说明发布验证应重点核实这两个场景。历史缓存专项没有执行完整发布流程，也没有证据说明当前候选客户端版本相同。其余三组不自动扩大豁免范围。

### 断言能够检错，失败信息还能更清楚

[目录树用例](../../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml) 声明了旧名 stat、读取和枚举检查。两份报告的每条失败记录均有 13 个已写入检查且全部通过，最后一个是 `rename/complete`。失败原因在步骤和观察记录中。

[observeTree](../../internal/cases/directory_tree_rename.go#L337) 先保存观测，再调用 [advance](../../internal/cases/visibility.go#L42)。最终窗口不匹配时直接返回一致性错误，后面的 `rename/old-absent`、`rename/old-open`、`rename/old-directories` 等分项未写到账本。[Runner](../../internal/runner/run.go#L862) 会把一致性错误判为 FAIL。仅统计已写入的通过检查会遗漏该类失败。

用临时 Go overlay 复用 [TestDirectoryTreeRenameVisibility](../../internal/cases/directory_tree_rename_test.go#L203)，切换到 `final-consistency`，使用 20 ms 本地模拟窗口。正常对照为 31 项检查通过。旧文件残留、旧目录残留、旧目录可枚举、旧文件可读、新内容错误、大小错误、新文件缺失共 7 个负例均返回错误并记录差异。单独汇总检查账本为 INCONCLUSIVE，实际 Runner 另处理返回错误。该试验只验证判定路径，不验证线上 10 秒时限或产品根因。

建议在现有步骤报告中直接展示首个不匹配路径、操作、期望、实际与观察时间，并明确区分未记录和未执行。诊断优先利用已有调用，不增加预热或重试。正常对照、7 个负例和已有传输异常测试都应保留，不能用延长窗口消除失败。

## 三、用一次真实接入试验衡量复杂度

在独立源码副本中使用[连续读回示例](../../docs/case-authoring/README.md)，将 Case 放入 `internal/cases/definitions/data/`，Suite 放入 `configs/suites/consistency/`，客户端目录与示例文档所用的 filesystem 目录同级。没有更改原工作区注册或清单。

| 试验 | 实际结果 | 判断 |
|---|---|---|
| 验证草稿 | 4 步、6 项账本检查、2 项操作成功检查 | 可复用操作已支持简单接入 |
| 仅新增 Case 和 Suite 两份 YAML，重新构建 | 独立计划成功，1 个场景、1 个批次、1 次初始挂载 | 这一步无须编写 Go 处理函数 |
| 运行正式全量计划 | 拒绝并提示 `full regression is missing data.repeated_read` | [全量检查](../../internal/regression/plan.go#L483) 正常发挥作用 |
| 临时把新 Suite 引入 full | 从 400 到 401 个执行项，282 到 283 次预计初始挂载。release 拒绝旧矩阵摘要 | [发布保护](../../internal/regression/release.go#L80) 应保留，不能自动改写摘要 |
| 仅注册新 Case 后测试业务归属，再临时补进 io 模块 | 先报 `incomplete catalog`，补齐后仍报 `data 77`，测试固定预期 76 | [模块测试](../../internal/cli/modules_test.go#L17) 把完整性和历史数量绑在一起 |
| 运行简写用例的逐项删减测试 | [TestCompactEveryDeclaredCheckIsRequired](../../internal/cases/compact_test.go#L166) 能拒绝缺少检查的第二次读回，却报告 `step 3 (read-v1)`，应为 `read-v1-2` | [简写编译器](../../internal/cases/compact.go#L126) 在生成重复调用后缀之前做了校验 |

临时副本只为校验错误提供带序号的步骤 ID，保持检查键匹配不变，`go test -count=1 ./internal/cases -run '^TestCompact'` 通过。该验证没有把试改写入项目。示例接入后的副本存在预期的准入失败，正式目录原样的 7 个相关包测试通过。

**可以自动推导的内容**包括模块总数及每个域的计数、缺失与重复登记项、受影响的 Run、预计批次和挂载变化。模块语义归属、是否进入发布、并发权限和故障授权仍需明确评审。可用独立的关键 ID 归属样例检测误分类，避免直接从同一份目录同时生成输入与期望。保留全量完整性检查和经审核的发布摘要。

## 四、哪些抽象应该保留，哪些应收敛

| 现有概念 | 处理建议 | 理由 |
|---|---|---|
| Environment、Profile、Case、Suite、Run | 作为用户主要入口保留 | 分别表达资源、参数、行为、组合和执行计划 |
| Matrix、Group | 复用现有 Suite 矩阵和自动分批 | 作者声明覆盖关系，框架安排会话和挂载。无需另加 CI Job 配置层 |
| 执行步骤、断言、观测、异常恢复 | 保留 | 目录改名实例说明步骤和原始观测是定位依据，不能只保留一个布尔结果 |
| 单 Suite 与多 Suite 写法 | 新建优先单 Suite，按改动渐进收敛 | 旧入口承载资源和授权约束。迁移须保留场景身份、顺序、执行条件与失败判定 |
| 多种 Run 版本 | 用任务目标引导选入口 | 单环境、跨环境、全量发布、缓存补测的执行契约不同。现阶段无需再加版本，也不做一次性合并 |

按[当前 Case.Reusable()](../../internal/cases/registry.go#L217) 对 `cases.Catalog()` 逐条计数，236 条常规用例中，13 条由独立于 Case ID 的动作选择实现，209 条按原生工作流注册，14 条归入缓存成员配方。统计不包含独立故障入口。**13 不是能共享底层操作的用例总数**，也不表示其余 223 条都要重写。它提示“两份 YAML”有适用边界。优先观察下一批新用例是否反复需要相同操作，避免按迁移数量考核。

### 优先处理的耦合点

1. [配置加载](../../internal/config/load.go#L778) 对 `data.fsync_visibility` 单独要求相同命名空间根。目录中已有 `SameNamespaceRoot` 字段，当前该用例实际声明为 false。优先评估在注册项声明此要求，再移除加载器的用例名判断。保留拒绝延迟子目录挂载的测试，审计契约摘要变化后再迁移。
2. [双端执行](../../internal/runner/dual.go#L41) 按具体 ID 开启 fsync 阶段日志和元数据权限身份，[多端执行](../../internal/runner/multi.go#L62) 也有角色特例。先把角色选择和证据需求放到现有执行契约可以承载的位置。一次迁移一个行为，验证旧结果、日志、回收和失败分类不变。
3. [重挂操作](../../internal/runner/remount.go#L31) 区分恢复与独立读取。保留流程差异。不要把任意脚本、循环和异常处理塞入普通 YAML。[并发评审](../../internal/runner/concurrency_policy.go#L292) 与[共享准入](../../internal/runner/environment_lock.go#L143) 属于保护策略，不能按用例名前缀推断或批量放开。

## 五、矩阵与执行成本

| 计划 | 不重复用例 | 唯一场景 | 执行项 | 预计初始挂载 |
|---|---:|---:|---:|---:|
| smoke | 9 | 14 | 14 | 10 |
| regular | 42 | 75 | 75 | 32 |
| full | 236 | 376 | 400 | 282 |
| release | 227 | 361 | 385 | 266 |
| cache/all | 20 | 101 | 101 | 29 |
| cache/full 补测 | 20 | 55 | 55 | 25 |

常规计划的统计排除 SKIP。regular 的 164 个候选项中有 89 项不适用。full 的 400 项包括 385 项必测、8 项观察和 7 项不支持。各计划的批次口径不同，v3 统计回归编排批次，其他表内计划统计客户端批次。初始挂载是计划估算，不含用例内重挂。

- **避免重复跑整套缓存。** full 与缓存 101 项有 46 个相同场景 ID。仅补缺口可用 `configs/runs/cache/full.yaml`，单独执行 55 项。相比 full 加 cache/all，少选 46 项，预计初始挂载只减少 4 次。挂载和任务减少比例不同，不据此承诺节约多少时间。补测也不会自动加入发布必测。
- **保留有意重复。** full 中 355 个场景出现一次，18 个两次，3 个三次。多出来的 24 项横跨不同来源和会话约束。[既有会话评审](../suite-responsibilities.md#为什么不合并重复场景) 已列出原因。合并前要确认初始化、缓存冷热、身份、并发和恢复语义一致。
- **检查组合变化的连带影响。** 在临时副本给 [cross-client-visibility](../../configs/suites/consistency/visibility.yaml) 的 `cases` 列表追加 `data.append_visibility`，独立计划由 26 项增到 31 项，批次和初始挂载保持 6 和 12。合并缓存矩阵时与 file-io 重复，被[矩阵校验](../../internal/matrixrun/select.go#L49) 拒绝。换成 `data.overwrite_reopen_visibility` 又与 cto 冲突。建议提交时同时预览源 Suite 和消费它的 Run，提示冲突的两个来源。
- **按实际成本排序。** 在上述首份 cache-all 报告里，5 个块大小场景累计约 550 秒，5 个顺序与随机模式场景约 306 秒，5 个分块关闭重开场景约 284 秒。三类共 15 项占全部用例累计运行时间约 32%。样本仅一次，累计运行时间不等于流水线墙钟时间。先采集多次同配置报告，再决定是否调整分档，保留边界和历史缺陷复现项。

## 六、后续验证

建议先用一个普通用例、一条复杂重挂用例和一个真实失败做小范围试点。记录新增用例实际改动文件、是否触及 Runner、断言负例能否被拒绝、审阅时能否直接定位失败、各回归档新增场景和节点占用。用多轮数据决定是否需要结构性重构。

本次原工作区执行了以下检查。请从项目根目录运行。需要可用 Go 工具链。v3 不接受 `--strict-coverage`，完整性由 full 的 `require_all_cases` 和 release 的矩阵摘要检查。

```bash
set -e
d=$(mktemp -d)
r="$d/runner"
envfile=configs/environments/40-dingofs-DingoStore.yaml
go build -buildvcs=false -o "$r" ./cmd/dingofs-test-runner
"$r" cases validate --file docs/case-authoring/repeated_read.yaml
for f in smoke regular cache/pr cache/daily cache/full cache/release cache/all
do
  "$r" plan --dry-run --strict-coverage --environment "$envfile" \
    --run-file "configs/runs/$f.yaml" > "$d/${f//\//-}.json"
done
for f in full release
do
  "$r" plan --dry-run --environment "$envfile" \
    --run-file "configs/runs/$f.yaml" > "$d/$f.json"
done
"$r" plan --dry-run --strict-coverage --environment "$envfile" \
  --config configs/suites/consistency/visibility.yaml --suite cross-client-visibility > "$d/visibility.json"
go test ./internal/{cases,config,runner,matrixrun,cli,acceptance,applicability}
```

本次没有做全仓测试、线上部署或故障注入。报告中的运行 ID 仅用于回查本地证据，未复制原始运行日志和环境凭据。未验证实际团队上手时间、故障发生率及多次运行的稳定性。
