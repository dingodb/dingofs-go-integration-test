# 用一份 YAML 调试普通用例并接入回归

[文档中心](../README.md) · [校验草稿](#校验和预览草稿) · [实际调试](#直接调试草稿) · [正式接入](#检查正式接入) · [扩展 Go 动作](../../internal/cases/README.md#扩展动作与测试)

第一次练习建议只完成草稿校验和离线计划。后面的示例沿用同一终端的变量，运行前确认目标环境。

普通 Case 可共享兼容的挂载，各自在独立目录执行。需要单独占用挂载时写 `isolation: exclusive`，需要创建新客户端时写 `isolation: fresh`。允许并发的用例可写 `isolation: shared`，在通过版本审核前仍单独执行。框架负责分配并发额度。[隔离与示例](../group-parallel-execution.md)

下面的两个文件可以配合使用。用例 ID 为 `data.repeated_read`，示例默认放在正式目录外，不影响回归范围。

1. [Case 文件](repeated_read.yaml) 在 client1 写入 32 KiB，连续两次完整读回，最后删除并确认路径不存在。第二次读取是独立步骤，使用独立的长度和内容检查。
2. [Suite 文件](repeated-read.suite.yaml) 在单套件 `repeated-read` 中选择 `single.no-cache.stage-off`。将 ID 放在 Suite 的 `cases`，用 `matrix` 选择配置。见[如何增加用例或只选部分配置](../../docs/matrix-quickstart.md)。

## 校验和预览草稿

在仓库根目录使用[当前版本的 Runner](../../README.md#构建与查看用例)。这些命令读取磁盘文件，不会注册或执行用例。

```bash
runner=./bin/dingofs-test-runner
draft=docs/case-authoring/repeated_read.yaml
"$runner" cases validate --file "$draft"
"$runner" cases show --file "$draft"
"$runner" cases show --file "$draft" --format yaml
```

预期有 4 步、6 项账本检查，另含写入和删除的 2 项操作成功检查。每步都要按顺序写出 `checks`，例如读回时填写 `[读取长度正确, 完整内容一致]`。删除其中任一项，`cases validate --file` 会报告具体步骤和预期清单。

两次读回分别叫 `read-v1` 和 `read-v1-2`。把第二次读取的版本改为 2，校验会指出当前没有写入该版本。写错角色、操作或参数也会在执行前报错。

## 直接调试草稿

从仓库根目录执行。只需构建一次包含新命令的 Runner。每次修改草稿后，直接重新运行下面的命令。计划和执行使用正式的用例编译器与资源检查，本次命令在内存中组合一个用例和一个配置。

```bash
runner=./bin/dingofs-test-runner
draft=docs/case-authoring/repeated_read.yaml
env_file=configs/environments/40-dingofs.yaml
profile=single.no-cache.stage-off
"$runner" cases plan --file "$draft" --profile "$profile" --environment "$env_file" --summary
```

预期选中 1 个场景，预计初始挂载 1 次。把 `--summary` 换成 `--describe` 可查看包含展开步骤的 JSON。两种预览都不连接集群。

**下面的命令会使用指定环境、获取环境锁并启动客户端。** 确认目标环境和离线计划后再执行。

```bash
"$runner" cases run --file "$draft" --profile "$profile" --environment "$env_file"
```

- 草稿使用未注册的新 ID 和已有可复用动作。已经注册的 ID、专用 Go 工作流、缓存成员配方和独立故障用例继续走原入口。普通草稿按默认独占策略运行。
- 指定受管环境和一个 `configs/profiles/topologies/` 中的配置名。客户端预设来自同一套配置目录的 `profiles/clients/`。同名配置的定义有差异时会报错。测试双端行为时，可复制[覆盖写示例](../../internal/cases/definitions/data/overwrite_visibility.yaml)，将 ID 改成 `data.draft_overwrite_visibility`，再选 `dual.no-cache.stage-on`。
- 运行结束后查看终端打印的 `report.json` 和 `report.html`。本例应有 4 个步骤、6 项账本检查，共核验 65,536 字节。草稿记录原始文件摘要、独立的草稿契约摘要和 `draft_case` 标记。草稿不进入正式验收，正式报告审计只认可内置定义。

## 检查正式接入

```bash
"$runner" cases check --file "$draft"
"$runner" cases check data.fsync_visibility
```

第一条命令比较草稿和当前二进制，未接入的示例会列出待处理项并返回 2。第二条命令检查一个已注册用例。用 `--root DIR` 指定仓库根目录。模块归属取自内置的 `internal/testscope/catalog.json`。Suite、full 和 release 来自工作区，后两项沿用 40-dingofs 参考环境做离线审核。检查只读，保留已审核的发布排除项。新增用例加入正式目录时还需登记唯一的业务模块，并复核全量和发布影响。

也可用 `./devtest cases check data.fsync_visibility`。检查同时列出功能标签、普通自测路由和默认样本数量。缺少功能标签会提示检索影响，已审核的专项排除仍按原有规则判定。使用 `python3 tools/check_regression_quality.py` 复核模块索引、覆盖文档、Full 和 Release 统计及发布矩阵，范围变化时需同步更新对应说明。

## 加入目录并查看运行计划

Case 在构建时嵌入，Suite 在运行时读取。以下命令把两份示例分别放到 Case 和 Suite 目录，离线查看 40 环境计划。Suite 中的相对路径以复制后的目录为准。仅试用时请在独立副本中操作。

```bash
cp -n "$draft" internal/cases/definitions/data/repeated_read.yaml
suite_file=configs/suites/filesystem/repeated-read.yaml
cp -n docs/case-authoring/repeated-read.suite.yaml "$suite_file"
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" cases show data.repeated_read
"$runner" plan --dry-run --strict-coverage --describe \
  --config "$suite_file" \
  --environment configs/environments/40-dingofs.yaml
```

计划应选中 1 个用例、1 个场景、1 个执行项。新用例默认独占执行。要用已有挂载实测该单端用例，参见[单挂载说明](../../docs/functional-test-workflow.md#开发单挂载)，指定 `--case data.repeated_read`。报告中的 `step_executions` 记录每步状态、耗时、检查结果和关联的 Helper 调用。

正式全量清单启用 `require_all_cases`。合入前将新用例安排到全量已选择的 Suite，或按流程把新增的 Suite 纳入全量清单。范围发生变化后，按[发布必测流程](../../docs/regression-quality.md)复核矩阵和更新摘要。

## 跨客户端覆盖写

[覆盖写的正式定义](../../internal/cases/definitions/data/overwrite_visibility.yaml)包含六步。两个独立客户端访问同一文件系统，单次写入 64 KiB。以下两列对应[本地回归测试](../../internal/cases/step_preview_test.go)的两个分支。

| 步骤 | 执行端与动作 | 正常 | 模拟旧读 |
| --- | --- | --- | --- |
| `write-v1` | client1 写入 v1 | PASS | PASS |
| `read-v1` | client2 轮询并校验 v1 | PASS | PASS |
| `write-v2` | client1 覆盖写 v2 | PASS | PASS |
| `read-v2` | client2 在覆盖写返回满 10 秒后读取并校验 v2 | PASS | FAIL |
| `remove` | client1 删除文件，保留删除调用证据 | PASS | NOT_RUN |
| `check-deleted` | client2 在删除返回满 10 秒后确认路径不存在 | PASS | NOT_RUN |

源文件列出了 10 项账本检查和 3 项操作成功检查。文本预览会列出两类条件，展开的 YAML 和 JSON 保留原有账本检查 ID。写入和读取各有结论。第 4 步读到旧版时，可以同时看到第 3 步的写入成功证据。第 5 步必须有删除调用返回成功的记录。第 6 步只检查读端是否仍能看到原路径。

```bash
"$runner" cases show data.overwrite_visibility
go test -buildvcs=false ./internal/cases -run '^TestOverwriteVisibilitySteps$' -count=1 -v
```

本地测试使用缩短的观察窗口验证正常、旧读、删除被拒绝三种结果。集群上的一致性窗口仍为 10 秒。
