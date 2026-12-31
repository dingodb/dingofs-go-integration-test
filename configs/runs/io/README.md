# 数据 I/O 常规回归

[全部 Run](../README.md) · [六层评审与缺口](../../../docs/scenario-design/io/io-test-strategy.md) · [覆盖和历史实测](../../../docs/scenario-design/io/io-overview.md) · [复测参数](../../../docs/scenario-design/io/io-retest.csv)

两份计划从已有 Suite 选取用例，full 包含 P0。按目标选一份即可。

| 计划 | 选取规则 | Case | 唯一场景 | 选择批次 |
|---|---|---:|---:|---:|
| [io/p0](p0.yaml) | 直接关联至少一个六层 P0 单元 | 74 | 123 | 29 |
| [io/full](full.yaml) | 本域评审范围内全部常规用例，含参考项 | 86 | 140 | 29 |

[写入与追加专项](../../../docs/scenario-design/io/io-test-strategy.md#写入与追加专项)采用独立 Go 测试。单端写入和追加异常归 data，短写后的跨端首读归 consistency，追加恢复留给 recovery。两份常规计划均不自动执行这些专项。

从仓库根目录使用当前源码构建并预览。以下命令只读取配置，不探测集群。

```bash
work=$(mktemp -d)
go build -buildvcs=false -o "$work/runner" ./cmd/dingofs-test-runner
"$work/runner" plan --dry-run --strict-coverage --environment configs/environments/40-dingofs.yaml --run-file configs/runs/io/p0.yaml
"$work/runner" plan --dry-run --strict-coverage --environment configs/environments/40-dingofs.yaml --run-file configs/runs/io/full.yaml
```

计划使用 v2 串行选择。部分批次通过 `environment_profile` 限定原全量计划中的配置。选择批次和实际挂载组的统计口径见 [Suite 索引](../../../docs/generated/suite-index.md#run)。

真实执行涉及受管客户端、最多三个挂载、共享缓存及受控重挂。两份计划均不包含客户端强杀、配额变更或磁盘故障注入。这些操作在[独立专项清单](../../../docs/scenario-design/io/io-overview.md#独立专项)单列。

由 [矩阵工具](../../../tools/review_test_matrix.py)生成。变更判据或选取时先改[关联表](../../../docs/scenario-design/io/io-bindings.csv)，再按[维护步骤](../../../docs/scenario-design/io/io-test-strategy.md#离线复核)生成和核验。
