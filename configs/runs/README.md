# Run 编排配置

测试计划统一用 Run 表达。顶层的常规 Run 通过 `suite`（版本 1、2）或 `suites`（版本 3）引用已有 Suite。[cache/](cache/README.md) 下的矩阵 Run（版本 4）在 `selections` 中直接引用源 Suite，按需筛选 Case 和 Profile，再按 `baseline` 扣除已覆盖场景。通用清单可在满足专项要求的环境中复用，集群专用清单面向指定集群。环境的传入方式由 Run 文件版本决定。

[自动生成的入口索引](../../docs/generated/suite-index.md#run)列出每份 Run 的版本、参考环境、覆盖规模、挂载估算、资源与权限。在仓库根目录运行 `./bin/dingofs-test-runner runs list --format json` 可同时查看实际选中的 Suite。

| 入口 | 用途 | 环境指定方式 |
| --- | --- | --- |
| [smoke](smoke.yaml) | 双端基础可见性和缓存冒烟 | v1 传入 `--environment` |
| [regular](regular.yaml) | 日常回归，含文件系统和一致性历史问题 | v1 传入 `--environment` |
| [client-baseline](client-baseline.yaml) | 排查客户端问题，覆盖可见性、数据完整性、写回恢复和分层缓存，共 15 个场景 | v1 传入 `--environment` |
| [client-supplement](client-supplement.yaml) | 已跑 regular 时补齐基线差集的 6 个场景，与 client-baseline 二选一 | v1 传入 `--environment` |
| [cache-consistency](cache-consistency.yaml) | 缓存一致性和普通写回恢复 | v1 传入 `--environment` |
| [cache-observation-regression](cache-observation-regression.yaml) | 限速写回和临时缓存组的元数据验证 | v1 传入 `--environment` |
| [process-fault](process-fault.yaml) | 串行验证客户端崩溃恢复和缓存成员中断 | v1 传入独立故障环境，需要本地写端 |
| [16-tikv-regression](16-tikv-regression.yaml) | 顺序执行 Attached 和 Managed 回归 | v2 清单指定环境，只传 `--run-file` |
| [cluster40-process-fault](cluster40-process-fault.yaml) | 缓存成员中断及客户端崩溃恢复，关闭启动重试 | v3 传入 40 主环境，客户端崩溃在 node40 执行 |
| [cluster40-diagnostics](cluster40-diagnostics.yaml) | 观察未同步写崩溃边界 | v3 传入 40 主环境，node40 启动本地双端 |
| [cluster40-capacity](cluster40-capacity.yaml) | 隔离池的磁盘水位检查 | v3 传入 40 主环境，node40 使用容量池 |
| [release](release.yaml) | [发布必测](../../docs/regression-quality.md)，排除诊断和能力缺口 | v3 传入 40 主环境，复用 full 的路由与授权规则 |
| [full](full.yaml) | [全量回归、已知问题和续跑](../../docs/full-regression.md) | v3 传入 40 主环境，清单声明同机和节点本地路由 |

开发自测统一放在 [dev/](dev/README.md)，包含 5 档同机自测和 2 份 40 环境组合。自测与客户端对照计划都需要单独选择。

新建 v3 发布执行时，结果目录的 `inputs/` 保存全量和发布清单。Full 在当前发布策略匹配时也保存这两份文件。快速调度脚本将匹配清单放在本轮的 `configs/runs/`。导入旧报告只认可当前清单或[内置的历史清单](../../internal/regression/releasehistory/README.md)。

**维护 v1 清单时检查 `jobs`。** 一份清单中的 Suite 必须具有相同的有效值。加载时依次使用 Suite 自身的 `run.jobs`、配置文件顶层的 `run.jobs` 和默认值 1。清单的 `group_jobs` 单独控制批次间并发。合并等价批次后保留全部选择来源，可用 `suites find --case ID` 反查。

[冒烟与集成选择、报告定位和复测](../../docs/functional-test-workflow.md)

单环境清单可通过 `run.type` 指定 `dev`、`smoke`、`integration` 或 `fault`，通过 `run.keep_report: true` 长期保留。多环境清单按批次保留独立运行，使用同一个 `execution_id` 关联。版本验收可在命令行增加 `--run-name release-5.0-acceptance --run-type integration --keep-report`。[执行命名与复测](../../docs/reporting.md#识别一次执行)

版本 3 的汇总报告在 `output/regressions/<regression_id>/`。版本 1、2、4 默认写入 `output/runs/<RunID>/`。按类型查找请使用 `output/by-name/<类型>/<日期>/<运行名称>`。多环境清单的不同批次写入各自的 RunID 目录。单环境清单可用 `run.output` 指定其他父目录。依赖旧分类目录的收集任务请改用本次返回的报告路径。复测需匹配当时的配置和 Runner 版本。[保留与归档](../../docs/report-archiving.md)

## 缓存矩阵 Run

[五份缓存计划](cache/README.md)使用 `--run-file` 和 `--environment`。例如 `full.yaml` 执行全量回归，`cache/full.yaml` 只补测全量回归中缺少的缓存场景。`cache/all.yaml` 独立执行完整缓存矩阵。原有 CI 和发布清单不会自动追加这些任务。

```bash
./bin/dingofs-test-runner plan --summary \
  --run-file configs/runs/cache/daily.yaml \
  --environment configs/environments/40-dingofs-DingoStore.yaml
```

`runs list` 同时列出常规 Run 和矩阵 Run。JSON 中矩阵 Run 的 `matrix` 字段给出矩阵文件、基线、目标数和已有数。`suites find` 保持常规 Run 的统计口径。矩阵补测范围见[入口索引](../../docs/generated/suite-index.md#矩阵-run)和[挂载成本](../../docs/cache-coverage-strategy.md)。

## 通用日常回归示例（40 集群）

在仓库根目录执行以下命令。前两条离线校验配置、显示每一批的客户端复用和独占原因。最后一条使用环境锁执行测试。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs-DingoStore.yaml
./bin/dingofs-test-runner plan --summary --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs-DingoStore.yaml
./bin/dingofs-test-runner run --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs-DingoStore.yaml
```

## 隔离故障回归

`process-fault.yaml` 串行执行 7 个任务，包括 4 种配置的 fsync、1 项 fdatasync、缓存中断时的单端读取和双端覆盖写。前 5 项需要受控的本地写端，远程缓存配置还需要可借用的 shared 组。后 2 项操作独立的 lifecycle-tests 池。40 常规环境可单独规划后 2 项。

```bash
runner=./bin/dingofs-test-runner
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/process-fault.yaml \
  --environment configs/environments/dedicated/local-fault.yaml
"$runner" plan --dry-run --strict-coverage --config configs/suites/cache/fallback.yaml \
  --suite fault --environment configs/environments/40-dingofs-DingoStore.yaml
"$runner" plan --dry-run --run-file configs/runs/cluster40-process-fault.yaml \
  --environment configs/environments/40-dingofs-DingoStore.yaml
```

以上命令仅生成计划。执行时先核实环境 ID、锁、程序、文件系统、共享组和专用缓存池。使用已核实的配置，将 `plan --dry-run` 换为 `run --allow-process-fault`。授权仅对当次调用有效，不能授予已有挂载或共享缓存的控制权。

40 专项沿用 [full 的节点路由](../../docs/full-regression.md)。检查主控和 node40 两处的环境锁及输出目录。只允许进程故障，无需文件系统管理和磁盘夹具权限。执行后分别检查两个子报告的 `audit`、缓存会话和客户端重启记录，再确认原有共享缓存、临时端口、挂载与进程已回到基线。

## 同机开发自测

[五档同机 Run](dev/README.md) 按需选择基础读写、双端可见性、三端收敛、重挂和缓存读路径。

## 16-TiKV 专用回归

16 的 Run v2 在顶层声明一次公共环境。声明后，单条 selection 不允许覆盖。多集群串行清单仍可省略顶层环境，为每条 selection 分别指定路径。相对路径以 Run 文件目录为基准。

```yaml
version: 2
environment: ../environments/16-TiKV.yaml
selections:
  - config: ../suites/filesystem/existing-mounts.yaml
    suite: integration
  - config: ../suites/cache/member-lifecycle.yaml
    suite: integration
  - config: ../suites/consistency/convergence.yaml
    suite: integration
  - config: ../suites/management/subdir.yaml
    suite: integration
    timeout: 150m
    cases:
      - mount_subdir.bidirectional_visibility
      - mount_subdir.nested_mapping
      - mount_subdir.rename_boundary_visibility
```

v2 的每个选择可以用 `cases` 筛选源 Suite 中的用例，保留原有 Profile、顺序与挂载分组。省略时选择整个 Suite。空列表、重复 ID 和未知 ID 会在执行前报错。此处只选择三项，完整的子目录 Suite 还会验证重挂。可用 `timeout` 指定该批次的时限，显式命令行超时优先。

完整清单包含 已有挂载、缓存路径、三端一致性和子目录映射四次选择，共 90 项、24 个执行批次。Managed 部分包含缓存成员停机，缺少授权时在首批开始前退出。仅使用已有挂载的自测可以单独选择 Attached 套件。在仓库根目录执行以下命令即可校验或运行整份清单。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/16-tikv-regression.yaml
./bin/dingofs-test-runner run --strict-coverage --allow-process-fault --run-file configs/runs/16-tikv-regression.yaml
```
