# Run 编排配置

先选测试目的，再选具体清单。Run 名称取本目录下的相对路径，去掉 `.yaml`。例如 `full` 是正式全量回归，`selftest/full` 是原有的 19 项开发自测，`cache/full` 仅补齐正式全量未覆盖的缓存组合。

| 目的 | 入口 | 选择规则 |
| --- | --- | --- |
| 正式回归 | [smoke](smoke.yaml) · [regular](regular.yaml) · [full](full.yaml) · [release](release.yaml) | 冒烟、日常、全量、发布必测。40 为正式范围的参考环境 |
| 元数据专项 | [metadata/p0](metadata/p0.yaml) · [metadata/full](metadata/full.yaml) | [常规回归范围和独立专项边界](metadata/README.md) |
| 开发自测 | [selftest/](selftest/README.md) | 同机客户端验证或 40 环境组合 |
| 客户端回归 | [client/](client/README.md) | 独立基线或日常补测 |
| 缓存回归 | [cache/](cache/README.md) | 一致性、观察、完整矩阵或按档补测 |
| 通用故障回归 | [fault/](fault/README.md) | 使用独立故障环境，要求本地写端 |
| 节点本地测试 | [故障与诊断](fault/README.md) · [磁盘水位](cache/capacity.yaml) | 由环境提供相应 Worker 和专用资源 |

[全量](full.yaml)和[发布必测](release.yaml)在 `cto-matrix` 的选择项上使用 `cto_mode: auto`，并独立执行 `cache-expiry`。其余选择项沿用原有判断规则。详见[一致性判断时机](../../docs/environment-yaml-configuration.md#复用同一套用例按配置判断)。

新增用例优先修改 [Suite](../suites/README.md)，开发模块选择维护 [modules.yaml](../modules.yaml)。只有需要独立执行的范围才增加 Run。通用计划通过环境参数复用，通用故障测试放入 `fault/`。具体节点在环境文件的 `worker_bindings` 中选择。独立专项场景保留在 [specials/](../specials/)。

旧根目录及 `dedicated/`、`cluster/`、`dev/` 的入口可继续通过 Runner 的 `--run-file` 和开发快捷入口 `--run` 使用。旧文件仍存在时优先读取原文件。直接读取 YAML 的外部工具需要改用下表路径。

## 先预览测试范围

```bash
./devtest plan --target 16-tikv --integration --run smoke --summary
./devtest plan --target 16-tikv --attached --run smoke --summary
./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client --run smoke --summary
./devtest plan --target 40-dingofs --run client/integration --summary
```

- 集成回归直接指定 `--run`，也可显式传 `--integration`。正式 smoke、regular、full 的参考范围来自 40 环境。目标环境缺少共享缓存、主机、隔离池或逻辑 Worker 时，计划逐项保留缺口和原因，只执行其余适用场景。相同任务的重复执行仍独立计数。
- `--attached`、`--mount` 与 `--dev` 可选 smoke、regular、full。它们按 Case 与已有挂载或开发自测的合法组合取交集，场景 ID 和执行结果独立记录。`--require-all` 要求目标 Case 全部匹配。使用 `--run selftest/smoke` 只选同机自测清单，切换开发程序仍要显式选 `--dev`。
- v2 可切换环境的组合按批次检查，批次内部分资源缺失时整批列入缺口。v4 补测根据目标环境的有效计划和场景 ID 扣除已安排项。基线是否真正通过需要另查同一构建的执行报告。
- `plan --dry-run` 或 `plan --summary` 不探测在线状态。配置错误、场景身份改变、授权缺失和执行异常不作为正常跳过。没有可执行项、独立故障请求不完整或发布矩阵不符时阻止执行。`release` 仍校验原始冻结矩阵。v1、v2、v4 的 `--strict-coverage` 禁止环境缩减。
- 集成部分计划的 JSON 在 `adaptation` 下列出目标数、选中数和缺口。报告的实际覆盖率按真实执行项除以目标项计算，资源缺口不计通过。使用 `./devtest report --execution ID` 查看记录。v1 和 v3 实际执行的子清单保留在被 Git 忽略的 `.adapted/` 下供追溯。归档前不要清理仍需续跑的清单。

## 入口与环境

[自动生成的入口索引](../../docs/generated/suite-index.md#run)列出每份 Run 的版本、参考环境、覆盖规模、挂载估算、资源与权限。在仓库根目录运行 `./bin/dingofs-test-runner runs list --format json` 可同时查看实际选中的 Suite。

| 入口 | 用途 | 环境指定方式 |
| --- | --- | --- |
| [smoke](smoke.yaml) | 双端基础可见性和缓存冒烟 | v1 传入 `--environment` |
| [regular](regular.yaml) | 日常回归，含文件系统和一致性历史问题 | v1 传入 `--environment` |
| [full](full.yaml) | [全量回归、已知问题和续跑](../../docs/full-regression.md) | v3 传入目标环境，同机和节点本地路由按资源检查 |
| [release](release.yaml) | [发布必测](../../docs/regression-quality.md)，排除诊断和能力缺口 | v3 必须匹配 full 冻结矩阵及授权条件 |
| [client/baseline](client/baseline.yaml) | 排查客户端问题，覆盖可见性、数据完整性、写回恢复和分层缓存，共 15 个场景 | v1 传入 `--environment` |
| [client/supplement](client/supplement.yaml) | 自动扣除 regular 已选的 11 项，只补测 4 项。单独跑完整基线时无需补测 | v4 传入 `--environment` |
| [cache/consistency](cache/consistency.yaml) | 缓存一致性和普通写回恢复 | v1 传入 `--environment` |
| [cache/observation](cache/observation.yaml) | 限速写回和临时缓存组的元数据验证 | v1 传入 `--environment` |
| [fault/process-fault](fault/process-fault.yaml) | 串行验证客户端崩溃恢复和缓存成员中断 | v1 传入独立故障环境，需要本地写端 |
| [client/integration](client/integration.yaml) | 顺序执行 Attached 和 Managed 回归 | v2 默认 16-tikv，也可传 `--environment` |
| [fault/worker-process-fault](fault/worker-process-fault.yaml) | 缓存成员中断及客户端崩溃恢复，关闭启动重试 | v3 需 client-control 绑定和独立缓存池 |
| [fault/diagnostics](fault/diagnostics.yaml) | 观察未同步写崩溃边界 | v3 需 client-control 绑定 |
| [cache/capacity](cache/capacity.yaml) | 隔离池的磁盘水位检查 | v3 需 disk-control 绑定和容量池 |

开发自测统一放在 [selftest/](selftest/README.md)，包含 5 档同机自测和 2 份默认使用 40 的环境组合。自测与客户端对照计划都需要单独选择。

新建 v3 发布执行时，结果目录的 `inputs/` 保存全量和发布清单。Full 在当前发布策略匹配时也保存这两份文件。快速调度脚本将匹配清单放在本轮的 `configs/runs/`。导入旧报告只认可当前清单或[内置的历史清单](../../internal/regression/releasehistory/README.md)。

**维护 v1 清单**时选择所需用例来源。Runner 合并等价 Group 后保留全部来源。不同来源存在显式串行约束时，整次 Run 采用更严格的组内限制。用 `plan --summary` 检查复用、并发和资源互斥。

[冒烟与集成选择、报告定位和复测](../../docs/functional-test-workflow.md)

单环境清单可通过 `run.type` 指定 `dev`、`smoke`、`integration` 或 `fault`，通过 `run.keep_report: true` 长期保留。多环境清单按批次保留独立运行，使用同一个 `execution_id` 关联。版本验收可在命令行增加 `--run-name release-5.0-acceptance --run-type integration --keep-report`。[执行命名与复测](../../docs/reporting.md#识别一次执行)

版本 3 的汇总报告在 `output/regressions/<regression_id>/`。版本 1、2、4 默认写入 `output/runs/<RunID>/`。按执行类型查找可打开 `output/executions/index.html`。多环境清单的不同批次写入各自的 RunID 目录。单环境清单可用 `run.output` 指定其他父目录。依赖旧分类目录的收集任务请改用本次返回的报告路径。复测需匹配当时的配置和 Runner 版本。[保留与归档](../../docs/report-archiving.md)

## 选取范围和基线

40 环境按场景 ID 检查 smoke ⊆ regular ⊆ release ⊆ full。冒烟包含跨端追加和截断，日常追加跨父目录移动、硬链接、扩展属性、覆盖重开和两项分层缓存检查。Full 还覆盖关闭 stage 的双端覆盖重开。发布沿用 Full 中的全部必测来源，保留独立会话的重复执行。

v4 的 `selections_from` 和 `selections` 二选一。前者只导入目标范围，来源可用没有调度策略、没有用例过滤的 v1 清单，或明确设置 `baseline: none` 的独立 v4 清单。禁止嵌套引用。源套件路径相对被引用文件解析，基线路径相对当前 Run 解析。超时、并发、种子都取当前 Run。计划按场景 ID 自动扣除基线已选项，不会执行基线。

- 客户端补测引用 [client/baseline](client/baseline.yaml)，扣除 [regular](regular.yaml)。用例变更只改源套件。
- 缓存全量和发布补测均引用 [cache/all](cache/all.yaml)。同一构建按所跑基线选一个补测入口。
- 变更后运行 `python3 tools/check_regression_quality.py` 核对发布摘要、分层关系及差集。

## 缓存矩阵 Run

[五份缓存矩阵计划](cache/README.md)使用 `--run-file` 和 `--environment`。例如 `full.yaml` 执行全量回归，`cache/full.yaml` 只补测全量回归中缺少的缓存场景。`cache/all.yaml` 独立执行完整缓存矩阵。原有 CI 和发布清单不会自动追加这些任务。

```bash
./bin/dingofs-test-runner plan --summary \
  --run-file configs/runs/cache/daily.yaml \
  --environment configs/environments/40-dingofs.yaml
```

`runs list` 同时列出常规 Run、开发自测和缓存矩阵 Run。JSON 中矩阵 Run 的 `matrix` 字段给出矩阵文件、基线、目标数和已有数。`suites find` 保持常规 Run 的统计口径。矩阵补测范围见[入口索引](../../docs/generated/suite-index.md#缓存矩阵-run)和[挂载成本](../../docs/cache-coverage-strategy.md)。

## 通用日常回归示例（40 集群）

在仓库根目录执行以下命令。前两条离线校验配置、显示每一批的客户端复用和独占原因。最后一条使用环境锁执行测试。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
./bin/dingofs-test-runner plan --summary --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
./bin/dingofs-test-runner run --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
```

## 隔离故障回归

`fault/process-fault.yaml` 串行执行 7 个任务，包括 4 种配置的 fsync、1 项 fdatasync、缓存中断时的单端读取和双端覆盖写。前 5 项需要受控的本地写端，远程缓存配置还需要可借用的 shared 组。后 2 项操作独立的 lifecycle-tests 池。40 常规环境可单独规划后 2 项。

```bash
runner=./bin/dingofs-test-runner
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/fault/process-fault.yaml \
  --environment configs/environments/templates/local-fault.yaml
"$runner" plan --dry-run --strict-coverage --config configs/suites/cache/fallback.yaml \
  --suite fault --environment configs/environments/40-dingofs.yaml
"$runner" plan --dry-run --run-file configs/runs/fault/worker-process-fault.yaml \
  --environment configs/environments/40-dingofs.yaml
```

以上命令仅生成计划。执行时先核实环境 ID、锁、程序、文件系统、共享组和专用缓存池。使用已核实的配置，将 `plan --dry-run` 换为 `run --allow-process-fault`。授权仅对当次调用有效，不能授予已有挂载或共享缓存的控制权。

40 专项沿用 [full 的节点路由](../../docs/full-regression.md)。检查主控和 node40 两处的环境锁及输出目录。只允许进程故障，无需文件系统管理和磁盘夹具权限。执行后分别检查两个子报告的 `audit`、缓存会话和客户端重启记录，再确认原有共享缓存、临时端口、挂载与进程已回到基线。

## 同机开发自测

[五档同机 Run](selftest/README.md) 按需选择基础读写、双端可见性、三端收敛、重挂和缓存读路径。

## 客户端组合回归

v2 的 `default_environment` 提供默认值，显式传入 `--target` 或 `--environment` 时使用指定环境。固定的 `environment` 仍不允许覆盖。两种字段互斥，不能与单条 selection 的环境混用。多集群串行清单仍可省略顶层环境，为每条 selection 分别指定路径。相对路径以 Run 文件目录为基准。

```yaml
version: 2
default_environment: ../../environments/16-tikv.yaml
selections:
  - config: ../../suites/filesystem/existing-mounts.yaml
    suite: integration
  - config: ../../suites/cache/member-lifecycle.yaml
    suite: integration
  - config: ../../suites/consistency/convergence.yaml
    suite: integration
  - config: ../../suites/management/subdir.yaml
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
./bin/dingofs-test-runner validate --run-file configs/runs/client/integration.yaml
./bin/dingofs-test-runner run --strict-coverage --allow-process-fault --run-file configs/runs/client/integration.yaml
```

## 按模块对比执行证据

先用 `./devtest history` 取执行编号。将下列 ID 替换为实际编号。支持一个或多个编号，也可使用唯一前缀。

```bash
./devtest coverage ID1 ID2
./devtest coverage --format json ID1 ID2
```

表格按模块分别列出记录项、真实执行项、通过项、环境缺口及未匹配 Case。真实执行要求存在已开始的测试步骤。JSON 的 `scenarios` 以实际执行的场景 ID 归组，保留重复执行的结果。部分运行提前停止时，记录项数可能低于计划数，完整分母以原计划和 `adaptation.target` 为准。不同模式同名 Case 不能按名称抵扣。旧回归缺少场景或原始报告证据时，查询会提示查看原始汇总。
