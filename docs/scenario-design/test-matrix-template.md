# 六层测试矩阵复用模板

[元数据完整样例](metadata/metadata-test-strategy.md) · [各域优先级源表](dfs-test-matrix.csv) · [生成与检查工具](../../tools/review_test_matrix.py)

## 初始化另一个测试域

从仓库根目录执行，使用 Python 3.10 以上和项目 Go 工具链。示例为文件数据与 I/O。每个目标行生成 L1–L6 六个单元，初始均标记为待审。已存在的目录不会被覆盖。

```bash
python3 tools/review_test_matrix.py --prefix io --init '文件数据与 I/O'
```

目录位于 `docs/scenario-design/io/`。其他域将 `io` 换成新的小写前缀，并使用源表“测试域”列的准确名称。选定前缀后保持单元 ID 稳定。新增操作时先更新目标矩阵，再在已建目录手工加入新单元，保留旧编号。

## 人工维护的输入

| 输入 | 填写要求 |
|---|---|
| review.json | domain 取目标矩阵域名，modules 填写要求穷举的模块名，例如元数据的 namespace、attr、meta-cache。空列表不检查模块遗漏 |
| 前缀-coverage-matrix.csv | 每操作每层唯一一行。复核产品承诺、操作步骤、断言及反例，填写已覆盖、部分或缺失。不得删除暂未实现的目标 |
| 前缀-bindings.csv | 每 Case 一行。核查入口采用仓库相对路径加函数名，例如 `internal/cases/metadata_p0.go:crossParentLifecycle`。关联单元用空格分隔。仅作参照的单元前加 `~`，不支持覆盖结论 |
| 独立入口和专项证据列 | 非 full 的专项填写独立入口路径。可选专项 CSV 需在“用例”列唯一匹配，并提供“环境配置”“状态”“RunID”。独立证据人工审阅，不与普通执行摘要合并 |

**复制以下场景卡，写入该域的 test-strategy.md。**

| 字段 | 必填内容 |
|---|---|
| 目标 | 操作、层级、优先级、产品支持边界、最小能检出的错误 |
| 初态与身份 | 测试卷、角色、UID/GID、对象代次、有效参数、缓存预热方式 |
| 操作顺序 | 屏障、开始与结束、提交点、故障窗口、首次观察和最终期限 |
| 期望模型 | 卷外清单、允许的调用结果及终态，哪些结果禁止出现 |
| 断言和反例 | 具体检查 ID、正常样本、能触发失败的最小反例及代码入口 |
| 前提不成立 | 无重叠、能力不足、身份错误、未命中故障的记录方式 |
| 实测与回收 | 构建、环境、种子、RunID、首次失败、复测、资源恢复 |

再编写 gap-analysis.md 和 p0-plan.md。前者按层级、优先级及独立场景给出数量和漏检原因，后者按失败复核、缺失、补强排列，逐项列出 ID、环境、实施方法与完成条件。两份结论需结合代码及原始报告人工更新。

## 生成、离线校验和历史录入

以元数据为例。默认只读校验，`--write` 刷新派生 CSV，`--verify-retests` 逐条离线核对复测入口只选中目标场景。工具调用 Runner 的 plan --dry-run，不执行 run。当前项目的 [coverage.csv](coverage.csv) 基于 40-dingofs，切换环境须先核对正式基线是否一致。

```bash
work=$(mktemp -d)
go build -buildvcs=false -o "$work/runner" ./cmd/dingofs-test-runner
python3 tools/check_scenario_design.py --runner "$work/runner"
python3 tools/review_test_matrix.py --prefix metadata --runner "$work/runner" --write
python3 tools/review_test_matrix.py --prefix metadata --runner "$work/runner" --verify-retests
python3 -m unittest discover -s tools -p 'test_review_test_matrix.py'
```

示例中所有脚本从仓库根目录运行。新域在完成待审项后把 prefix 换成相应名称。脚本校验目标唯一性、优先级、实现状态与直接关联、函数存在性、必审模块、计划选择、Case 和 Profile。单元与函数的语义关系、声明检查是否真实执行仍需代码评审。

可选历史录入如下。仅在需要导入本地报告时执行，路径为 runs 目录或其上级归档。原始报告不随模板分发。

```bash
python3 tools/review_test_matrix.py --runner "$work/runner" --write --refresh-from output/runs
python3 tools/review_test_matrix.py --runner "$work/runner" --write --refresh-from output/overnight40-20261228
```

- history.csv 只记录已完成、未取消运行中的 PASS 或 FAIL 实例标识与摘要，按场景、运行和实例去重。旧记录追加保留，生成时重新匹配环境、Case、Profile、场景、定义与契约。缺少报告时不虚构结果。需要审计中断、受阻、诊断或清理时查看原始执行报告。
- case-mapping.csv 每个正式场景一行，包含所有关联单元、用例级检查 ID、来源套件、实际计划选入、最近结果及历史失败。独立专项另列。单元内多项检查可分别失败，必须查看失败检查，不能由任一整条 Case 的状态自动判定整格。
- retest.csv 提供最近 FAIL 或缺少匹配记录的正式场景的离线预演参数。保留原套件的角色和资源绑定。含多个套件来源时选择最后一个，并由 `--verify-retests` 核对实际场景身份。独立专项不自动生成复测指令。

复核顺序是先看目标判据，再沿 Case 和 Profile 查实际断言，最后看运行及恢复证据。每次刷新统计后同步更新分析和计划。只有发布要求中的同一候选构建、指定环境及有效证据齐备时才可下发布结论。

## 生成常规 P0 和全量入口

以[元数据](../../configs/runs/metadata/README.md)为样板。在已完成评审的域内，给 `review.json` 增加 `"generate_runs":true`。域前缀用于 `configs/runs/<前缀>/`，须避开已有手工计划。当前以 40-dingofs 为参考。用当前源码构建 Runner 后执行以下命令。

```bash
python3 tools/review_test_matrix.py --prefix metadata --write
python3 tools/review_test_matrix.py --prefix metadata --verify-retests
go run -buildvcs=false ./cmd/dingofs-test-runner-suite-doc
python3 tools/check_dev_modules.py --write
```

工具从正式 full 计划取源 Suite，按 Case 保留原 Profile 组合。P0 只取直接关联，full 包含所有常规绑定。独立入口单列。若两个来源仅部分重叠且无法整组去重，工具会报告冲突。复核来源后再生成，勿按数量手工删减。检查模式逐项比对离线计划的场景 ID、Case、Profile 和隔离要求，并验证覆盖概览是否同步。其他测试域将两条命令中的 metadata 换成对应前缀。

[数据 I/O 实例](io/io-test-strategy.md)在 review.json 启用 `"pin_profiles":true`，保留原全量计划限定的 Profile。生成器会按 Profile 拆分选择，只保留该组合中的 Case。选择后重新校验场景 ID、执行次数和隔离要求。若全局 full 已包含某项故障或管理用例，本域仍可通过独立入口列单独评审，不将其带入常规执行。

## L5、L6 专项复核卡

每个域保留独立的专项入口和证据表，按下表区分实现、离线验证和产品验收。新增用例前先查已有 ID、参数组合、断言和执行报告。

| 复核项 | 应记录的内容 | 元数据样例 |
|---|---|---|
| 计划 | 操作、优先级、Case ID、配置及目标清单，标出多个目标复用同一用例的关系 | [恢复配置和目标数](metadata/fault-recovery-review.md) |
| 离线 | 使用的实际规模、轮次、模拟输入、反例和清理结果。缩小负载只计入实现验证 | [规模与长稳](metadata/metadata-l6-offline.md) |
| 正式执行 | 构建、环境、挂载身份、独占范围、故障命中或有效负载时长、门槛和结果文件 | [恢复证据](metadata/l5-evidence-79-20261230.csv) |
| 结论 | 分列失败、补跑、旧版证据、缺失观测与资源释放。核对选取清单和最终结果逐项匹配，缺项不判通过 | [元数据评审入口](metadata/metadata-test-strategy.md) |

每次复核写明哪些目标仍需实测，保留失败记录。专项证据独立保存，常规回归的分母不随专项清单数量变化。
