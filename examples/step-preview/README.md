# 用两份 YAML 接入一个功能用例

下面的两个文件可以配合使用。用例 ID 为 `data.repeated_read`，示例默认放在正式目录外，不影响回归范围。

1. [Case 文件](repeated_read.yaml) 在 client1 写入 32 KiB，连续两次完整读回，最后删除并确认路径不存在。第二次读取是独立步骤，使用独立的长度和内容检查。
2. [Suite 文件](repeated-read.suite.yaml) 在 `integration` 中选择 `single.no-cache.stage-off`。实际接入已有套件时，将新 ID 加到所需 `profiles` 对应的 `cases` 列表即可。

## 校验和预览草稿

在仓库根目录使用[当前版本的 Runner](../../README.md#构建与查看用例)。这些命令读取磁盘文件，不会注册或执行用例。

```bash
runner=./bin/dingofs-test-runner
draft=examples/step-preview/repeated_read.yaml
"$runner" cases validate --file "$draft"
"$runner" cases show --file "$draft"
"$runner" cases show --file "$draft" --format yaml
```

预期有 4 步、6 项账本检查，另含写入和删除的 2 项操作成功检查。每步都要按顺序写出 `checks`，例如读回时填写 `[读取长度正确, 完整内容一致]`。删除其中任一项，`cases validate --file` 会报告具体步骤和预期清单。

两次读回分别叫 `read-v1` 和 `read-v1-2`。把第二次读取的版本改为 2，校验会指出当前没有写入该版本。写错角色、操作或参数也会在执行前报错。

## 加入目录并查看运行计划

Case 在构建时嵌入，Suite 在运行时读取。以下命令把两份示例分别放到 Case 和 Suite 目录，离线查看 40 环境计划。Suite 中的相对路径以复制后的目录为准。仅试用时请在独立副本中操作。

```bash
cp -n "$draft" internal/cases/definitions/data/repeated_read.yaml
cp -n examples/step-preview/repeated-read.suite.yaml configs/suites/managed/filesystem/repeated-read.yaml
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" cases show data.repeated_read
"$runner" plan --dry-run --strict-coverage --describe \
  --config configs/suites/managed/filesystem/repeated-read.yaml \
  --suite integration --environment configs/environments/40-dingostore.yaml
```

计划应选中 1 个用例、1 个场景、1 个执行项。新用例默认独占执行。要用已有挂载实测该单端用例，参见[单挂载说明](../../docs/functional-test-workflow.md#开发单挂载)，指定 `--case data.repeated_read`。报告中的 `step_executions` 记录每步状态、耗时、检查结果和关联的 Helper 调用。

正式全量清单启用 `require_all_cases`。合入前将新用例安排到全量已选择的 Suite，或按流程把新增的 Suite 纳入全量清单。范围发生变化后，按[发布必测流程](../../docs/regression-quality.md)复核矩阵和更新摘要。

## 跨客户端覆盖写

[六步示例](overwrite_visibility.yaml) 与[正式定义](../../internal/cases/definitions/data/overwrite_visibility.yaml)相同。两个独立客户端访问同一文件系统，单次写入 64 KiB。以下两列对应[本地回归测试](../../internal/cases/step_preview_test.go)的两个分支。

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
