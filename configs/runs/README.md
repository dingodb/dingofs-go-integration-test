# Run 编排配置

[配置指南](../README.md) · [离线预览](#先预览测试范围) · [日常回归示例](#通用日常回归示例40-集群) · [结果验收](#如何验收)

Run 名称取本目录下的相对路径，去掉 `.yaml`。`./devtest plan --run` 接受名称，传给 Runner `--run-file` 的是文件路径。命令均从仓库根目录执行。

| 目的 | 入口 | 选择规则 |
|---|---|---|
| 开发快速验证 | [selftest](selftest/README.md) | `--suite smoke` 选开发档位，`--run smoke` 按正式冒烟匹配可用场景。`selftest/full` 只覆盖同机自测 |
| 冒烟与日常 | [smoke](smoke.yaml) · [regular](regular.yaml) | 用 40-dingofs 作参考环境，核对共享缓存与多端资源 |
| 全量与发布 | [full](../../docs/full-regression.md) · [release](../../docs/regression-quality.md) | 全量保留诊断与能力缺口，发布按冻结范围验收 |
| 客户端 | [client](client/README.md) | 组合回归、P0、独立基线或扣除 regular 后补测 |
| 缓存 | [cache](cache/README.md) | `cache/all` 独立运行整个矩阵，`cache/full` 只补正式 full 的缺口 |
| 数据 I/O | [io](io/README.md) | 按六层判据选取 P0 或完整常规范围，故障与配额专项单列 |
| 元数据 | [metadata](metadata/README.md) | P0 或完整常规范围。独立故障和规模测试另行验收 |
| 启动兼容性 | [startup](../../docs/dingo-cli-startup-compatibility.md) | [冒烟](startup/smoke.yaml)、[回归](startup/regression.yaml)、[完整](startup/full.yaml)、[恢复](startup/recovery.yaml)。恢复涉及进程故障 |
| 受控进程故障 | [fault](fault/README.md) | 使用隔离资源，按本地写端或 Worker 选择计划 |
| 磁盘水位 | [cache/capacity](cache/capacity.yaml) | 需要 disk-control、专用容量池与磁盘夹具授权 |
| 定向注入服务故障 | [独立专项](../specials/README.md) | 由 `fault` 子命令按专用清单选取，不传 `--run` |

[全量](full.yaml)和[发布必测](release.yaml)在 `cto-matrix` 的选择项上使用 `cto_mode: auto`，并独立执行 `cache-expiry`。其余选择项沿用原有判断规则。详见[一致性判断时机](../../docs/environment-yaml-configuration.md#复用同一套用例按配置判断)。

新增用例优先修改 [Suite](../suites/README.md)，开发模块选择维护 [modules.yaml](../modules.yaml)。只有需要独立执行的范围才增加 Run。通用计划通过环境参数复用，通用故障测试放入 `fault/`。具体节点在环境文件的 `worker_bindings` 中选择。独立专项场景保留在 [specials/](../specials/)。

旧脚本迁移时先核对[当前清单](../../docs/generated/suite-index.md#run)。Runner 对部分旧路径提供兼容解析，直接读取 YAML 的外部工具应使用现有文件路径。

## 先预览测试范围

以下命令仅离线规划。第三条需要将 `./build/dingo-client` 替换为控制机上实际存在的客户端程序。`--summary` 展示摘要，Runner 的 `plan --dry-run` 输出 JSON。省略这两个选项的普通 Runner `plan` 可能探测现场。

```bash
./devtest plan --target 16-tikv --integration --run smoke --summary
./devtest plan --target 16-tikv --attached --run smoke --summary
./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client --run smoke --summary
./devtest plan --target 40-dingofs --run client/integration --summary
```

- 集成回归直接指定 `--run`，也可显式传 `--integration`。正式 smoke、regular、full 的参考范围来自 40 环境。目标环境缺少共享缓存、主机、隔离池或逻辑 Worker 时，计划逐项保留缺口和原因，只执行其余适用场景。相同任务的重复执行仍独立计数。
- `--attached`、`--mount` 与 `--dev` 可选 smoke、regular、full。它们按 Case 与已有挂载或开发自测的合法组合取交集，场景 ID 和执行结果独立记录。`--require-all` 要求目标 Case 全部匹配。使用 `--run selftest/smoke` 只选同机自测清单，切换开发程序仍要显式选 `--dev`。
- v2 可切换环境的组合按批次检查，批次内部分资源缺失时整批列入缺口。v4 补测根据目标环境的有效计划和场景 ID 扣除已安排项。基线是否真正通过需要另查同一构建的执行报告。
- `plan --dry-run` 或 `plan --summary` 不探测在线状态。配置错误、场景身份改变、授权缺失和执行异常不作为正常跳过。没有可执行项、独立故障请求不完整或发布矩阵不符时阻止执行。`release` 仍校验原始冻结矩阵。v1、v2、v4 的 `--strict-coverage` 禁止环境缩减。直接用 Runner 预览 v3 时请省略该选项，逐项核对编排与报告。
- 集成部分计划的 JSON 在 `adaptation` 下列出目标数、选中数和缺口。报告的实际覆盖率按真实执行项除以目标项计算，资源缺口不计通过。使用 `./devtest report --execution ID` 查看记录。v1 和 v3 实际执行的子清单保留在被 Git 忽略的 `.adapted/` 下供追溯。归档前不要清理仍需续跑的清单。

## 入口与环境

[自动生成的入口索引](../../docs/generated/suite-index.md#run)列出每份 Run 的版本、参考环境、覆盖规模、挂载估算、资源与权限。在仓库根目录运行 `./bin/dingofs-test-runner runs list --format json` 可同时查看实际选中的 Suite。

- **v1** 直接选取 Suite。正式 `smoke`、`regular` 由命令行指定环境。
- **v2** 按选择顺序串行执行，固定环境和可覆盖的默认环境规则见[客户端组合回归](#客户端组合回归)。
- **v3** 通过路由绑定 Worker。正式 `full`、`release` 及部分进程故障和磁盘专项使用这种编排。
- **v4** 按矩阵独立执行或扣除基线，见[基线规则](#选取范围和基线)。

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

先离线校验配置，查看各组客户端复用和独占原因。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
./bin/dingofs-test-runner plan --summary --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
```

以下命令会获取环境锁并写入测试卷。先核对三端、共享组、工具和登录权限。

```bash
./bin/dingofs-test-runner run --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
```

## 隔离故障回归

按[通用故障回归](fault/README.md)选择本地写端或 Worker。普通重挂无需进程故障授权。涉及进程中断的计划必须核对隔离资源，执行时单独传 `--allow-process-fault`。授权只对当次调用有效，不能用于控制已有挂载或共享缓存。

## 同机开发自测

[同机自测档位](selftest/README.md) 按需选择基础读写、双端可见性、三端收敛、重挂和缓存读路径。

## 客户端组合回归

v2 的每条 selection 可以用 `environment_profile` 指定一个环境配置名，并和 `cases` 同时限定选取范围。省略时沿用原 Suite 的配置范围。

v2 的 `default_environment` 提供默认值，显式传入 `--target` 或 `--environment` 时使用指定环境。固定的 `environment` 仍不允许覆盖。两种字段互斥，不能与单条 selection 的环境混用。多集群串行清单仍可省略顶层环境，为每条 selection 分别指定路径。相对路径以 Run 文件目录为基准。

参考 [client/integration.yaml](client/integration.yaml)。每项可用 `cases` 筛选源 Suite，保留原有 Profile、顺序与挂载分组。省略时选择整个 Suite，空列表、重复 ID 和未知 ID 会报错。`timeout` 指定该批次的时限，显式命令行超时优先。资源与授权见[客户端回归](client/README.md)。

## 如何验收

1. 用本次执行编号查看 `./devtest report --execution ID`，核对目标环境、构建及[统计口径](../README.md#怎样读计划和报告)。
2. 对比计划目标与实际执行，核查缺口、诊断、失败和清理情况。进程退出码为 0 仍可能有跳过。普通整套 Suite 还要检查 `suite_complete`。
3. 补测只能与同一构建、同一环境的基线结果一起判断。发布和全量按[回归质量指南](../../docs/regression-quality.md)独立核对。

## 按模块对比执行证据

先用 `./devtest history` 取执行编号。将下列 ID 替换为实际编号。支持一个或多个编号，也可使用唯一前缀。

```bash
./devtest coverage ID1 ID2
./devtest coverage --format json ID1 ID2
```

表格按模块分别列出记录项、真实执行项、通过项、环境缺口及未匹配 Case。真实执行要求存在已开始的测试步骤。JSON 的 `scenarios` 以实际执行的场景 ID 归组，保留重复执行的结果。部分运行提前停止时，记录项数可能低于计划数，完整分母以原计划和 `adaptation.target` 为准。不同模式同名 Case 不能按名称抵扣。旧回归缺少场景或原始报告证据时，查询会提示查看原始汇总。
