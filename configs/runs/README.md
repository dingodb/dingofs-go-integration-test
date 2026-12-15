# Run 编排配置

Run 文件通过 `suite`（版本 1、2）或 `suites`（版本 3）引用已有 Suite。通用清单可在满足专项要求的环境中复用，集群专用清单面向指定集群。环境的传入方式由 Run 文件版本决定。

| 适用范围 | Run 文件 | 用途 | 环境指定方式 |
| --- | --- | --- | --- |
| 通用 | [smoke.yaml](smoke.yaml)（version 1） | 双端基础可见性与缓存冒烟。40 参考环境下 9 个用例、14 个场景、5 个批次、预计 10 次初始挂载 | 传入 `--environment`，需要双端和已有共享缓存组 |
| 通用 | `regular.yaml`（version 1） | 40 参考环境的离线计划选中 42 个用例、75 个场景，分为 21 个批次，预计 32 次初始挂载。需要三个客户端、共享缓存和 tar | 命令行传入 `--environment`，所有 selection 共用 |
| 通用 | [cache-consistency.yaml](cache-consistency.yaml)（version 1） | 缓存一致性 37 项和普通写回恢复 3 项，共 14 个批次 | 传入 `--environment`，需要三个客户端和已有共享缓存组 |
| 通用 | [cache-observation-regression.yaml](cache-observation-regression.yaml)（version 1） | 限速写回 2 项和临时缓存组的元数据验证 1 项 | 传入 `--environment`，需要三个客户端和 `lifecycle-tests` 池 |
| 通用 | `process-fault.yaml`（version 1） | 串行执行客户端崩溃恢复和缓存成员停机场景 | 命令行传入 `--environment`，指定独立的故障测试环境 |
| 40 专用 | [cluster40-process-fault.yaml](cluster40-process-fault.yaml)（version 3） | 串行执行临时缓存成员中断 2 项、客户端崩溃恢复 5 项。关闭启动重试 | 主环境使用 `--environment`，客户端崩溃批次由 node40 本地执行 |
| 40 专用 | [release.yaml](release.yaml)（version 3） | [发布必测](../../docs/regression-quality.md)，127 个用例、235 个场景、259 个计划执行项，8 项诊断与 7 项能力缺口不计入通过 | 传入 `--environment`，复用 full 的路由与授权规则 |
| 40 专用 | [full.yaml](full.yaml)（version 3） | [全量回归、已知问题和续跑](../../docs/full-regression.md)，136 个用例、250 个场景、274 个计划执行项，含特权磁盘夹具 | 主环境使用 `--environment`，清单内声明同机和节点本地路由 |
| 16 TiKV 专用 | `16-tikv-regression.yaml`（version 2） | 顺序执行 16 集群的 Attached 和 Managed 回归 | 每条 selection 在 YAML 中指定自己的 `environment`，命令行只传 `--run-file` |

[冒烟与集成选择、报告定位和复测](../../docs/functional-test-workflow.md)

单环境清单可通过 `run.type` 指定 `dev`、`smoke`、`integration` 或 `fault`，通过 `run.keep_report: true` 长期保留。多环境清单按批次保留独立运行，使用同一个 `execution_id` 关联。版本验收可在命令行增加 `--run-name release-5.0-acceptance --run-type integration --keep-report`。[执行命名与复测](../../docs/reporting.md#识别一次执行)

版本 3 的汇总报告在 `output/regressions/<regression_id>/`。版本 1、2 默认写入 `output/runs/<RunID>/`。按类型查找请使用 `output/by-name/<类型>/<日期>/<运行名称>`。多环境清单的不同批次写入各自的 RunID 目录。单环境清单可用 `run.output` 指定其他父目录。依赖旧分类目录的收集任务请改用本次返回的报告路径。复测需匹配当时的配置和 Runner 版本。[保留与归档](../../docs/report-archiving.md)

## 通用日常回归示例（40 集群）

在仓库根目录执行以下命令。前两条离线校验配置、显示每一批的客户端复用和独占原因。最后一条使用环境锁执行测试。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner plan --summary --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner run --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml
```

## 隔离故障回归

`process-fault.yaml` 串行执行 7 个任务，包括 4 种配置的 fsync、1 项 fdatasync、缓存中断时的单端读取和双端覆盖写。前 5 项需要受控的本地写端，远程缓存配置还需要可借用的 shared 组。后 2 项操作独立的 lifecycle-tests 池。40 常规环境可单独规划后 2 项。

```bash
runner=./bin/dingofs-test-runner
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/process-fault.yaml \
  --environment examples/joint-cache/environment.yaml
"$runner" plan --dry-run --strict-coverage --config configs/suites/managed/cache-integration.yaml \
  --suite fault --environment configs/environments/40-dingostore.yaml
"$runner" plan --dry-run --run-file configs/runs/cluster40-process-fault.yaml \
  --environment configs/environments/40-dingostore.yaml
```

以上命令仅生成计划。执行时先核实环境 ID、锁、程序、文件系统、共享组和专用缓存池。使用已核实的配置，将 `plan --dry-run` 换为 `run --allow-process-fault`。授权仅对当次调用有效，不能授予已有挂载或共享缓存的控制权。

40 专项沿用 [full 的节点路由](../../docs/full-regression.md)。检查主控和 node40 两处的环境锁及输出目录。只允许进程故障，无需文件系统管理和磁盘夹具权限。执行后分别检查两个子报告的 `audit`、缓存会话和客户端重启记录，再确认原有共享缓存、临时端口、挂载与进程已回到基线。

## 16 TiKV 专用回归

在 version 2 的每条 selection 中，`config` 和 `environment` 的相对路径都以 Run YAML 所在目录为基准。例如，16 集群的 Managed 批次使用以下配置。

```yaml
  - config: ../suites/managed/16-tikv.yaml
    environment: ../environments/16-tikv-managed.yaml
    suite: integration
```

完整清单包含 Attached 和 Managed 两次选择，共 90 项、24 个执行批次。Managed 部分包含缓存成员停机，缺少授权时在首批开始前退出。仅使用已有挂载的自测可以单独选择 Attached 套件。在仓库根目录执行以下命令即可校验或运行整份清单。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/16-tikv-regression.yaml
./bin/dingofs-test-runner run --strict-coverage --allow-process-fault --run-file configs/runs/16-tikv-regression.yaml
```
