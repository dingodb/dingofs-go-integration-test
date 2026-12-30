# DingoFS 功能回归与定位指南

[功能、模块、集成测试与开发自测的统一选测设计](testing-scope.md)

## 选择最小可验证范围

在仓库根目录执行命令。[构建 Runner](../README.md#构建与查看用例) 后，先用 `plan --dry-run` 确认选择和授权，再在指定环境执行。离线计划只验证配置、静态适用条件和资源需求，实际挂载、权限、缓存路径和恢复结果取决于现场证据。

| 测试目标 | 入口 | 验证范围 |
|---|---|---|
| 开发单挂载自测 | `--mount PATH --suite smoke` | 在同一个已有挂载上运行 `fs.smoke` 和 `data.overwrite`。验证基本读写和覆盖后的字节内容 |
| 已有双端回归 | [16-TiKV Attached](../configs/suites/filesystem/existing-mounts.md) 的 `--suite integration --environment-profile cross-client` | 两个独立挂载上的可见性和文件系统语义。环境配置须匹配实际挂载 |
| 双端基础冒烟 | [跨客户端一致性](../configs/suites/consistency/namespace.yaml) 的 `smoke` | 无数据读缓存，保留 stage，检查 rename 和 fsync 可见性。只需两端 |
| 双端缓存冒烟 | [smoke.yaml](../configs/runs/smoke.yaml) | 40 参考环境选中 11 个用例、16 个场景、5 批次，预计初始挂载 10 次。包含无缓存、本地读、远程读端、共享远程和写回 |
| 日常集成 | [regular.yaml](../configs/runs/regular.yaml) | 40 参考环境选中 71 个用例、104 个场景、27 批次。包含[单端随机写后顺序读、单端与跨端随机读、异文件混合读写](scenario-design/basic-io.md)、单端缓存路径与[热块变更](../configs/suites/cache/local-invalidation.yaml)、跨端可见性、重挂和多读端检查 |
| 受控故障 | [process-fault.yaml](../configs/runs/fault/process-fault.yaml) | 使用独立资源和显式授权。检查持久化、成员中断与恢复。普通冒烟不需要故障授权 |

### 按用例直接执行

从仓库根目录使用已构建的 Runner。以下命令仅做静态查询和离线预演。

```bash
runner=./bin/dingofs-test-runner
env_file=configs/environments/40-dingofs.yaml
id=data.close_to_open_visibility

# 只有一个场景时，直接按 ID 选中
"$runner" plan --environment "$env_file" --case cache.layered_path_isolation --summary

# 查看正式 Suite 中的所有 Profile 名称与来源，脚本可追加 --format json
"$runner" cases profiles "$id"

# 精确选择一个场景
"$runner" plan --environment "$env_file" --case "$id" --profile dual.local-read.stage-off --summary

# 预览全部不同场景，含已有挂载和受控客户端
"$runner" plan --environment "$env_file" --case "$id" --all-profiles --summary
```

确认目标环境、资源和权限后再执行。该命令会在目标环境实际运行测试。

```bash
"$runner" run --environment "$env_file" --case "$id" --profile dual.local-read.stage-off
```

- **来源**　Runner 从正式 Suite 的 Matrix 查找已声明的组合，包括未加入 Full 的专项。不会把 Case 与所有已知 Profile 自由组合。单独执行不会复现整批用例的前序操作和并发负载。
- **选择**　一次指定一个 Case。省略 Profile 时若解析出多个不同场景，命令列出候选并退出，退出码为 2。指定 `--profile` 或 `--all-profiles` 二选一。也可用 `--environment-profile` 代替 `--profile`。
- **去重**　静态 Profile 名称数可能多于场景数。以 40 环境的 CTO 用例为例，`cross-client` 与 `dual-client` 在当前环境中对应同一场景。相同场景 ID 且执行约束兼容时只执行一次。若同名 Profile 存在不同场景或约束冲突，请按提示用 `--config FILE --suite NAME --case ID --environment-profile NAME` 指定来源，并传入原环境。
- **环境与授权**　全部场景按批次执行。某个候选无法在目标环境解析时，命令报告失败来源，避免遗漏该组合。可以改用明确的 Profile。故障、磁盘夹具和文件系统管理仍需原有显式授权，要求节点本地执行的场景仍应走对应 Run。
- **结果**　`plan --dry-run` 的 JSON 在 `request_coverage.required` 列出实际选中的场景，`batches` 记录来源和计划。实际运行的 JSON 还包含逐批报告路径。模块抽样、指定 Suite 和已有挂载点的入口继续可用。

### 单项功能与模块选测

以 40 参考环境的跨客户端一致性为例。先查看用例的步骤和断言，再决定需要执行的范围。以下命令只查询和预览。

```bash
runner=./bin/dingofs-test-runner
env_file=configs/environments/40-dingofs.yaml
"$runner" cases show data.fsync_visibility
"$runner" plan --environment "$env_file" --module consistency --case data.fsync_visibility --summary
"$runner" plan --environment "$env_file" --module consistency --case data.fsync_visibility --case data.overwrite_visibility --summary
"$runner" plan --environment "$env_file" --module consistency --summary
```

确认环境和场景后，将选中的命令里的 `plan` 改为 `run`，去掉 `--summary`，保留相同的选择条件。终端会打印选测报告路径。开发人员也可以通过 [./devtest](dev-selftest.md) 使用同一组选测能力。

**模块选测默认执行日常样本。** 指定用例时，一个用例可能命中多个参数组合。需要完整验收时，先用 `"$runner" suites find --module consistency` 查询[正式套件](../configs/suites/README.md)，对照[用例与参数组合表](generated/case-profile-matrix.csv)确定必测范围，再逐套件或通过[回归清单](../configs/runs/README.md)执行。检查未选中、不适用和受阻的场景。严格覆盖检查针对所选计划，无法自动补入计划以外的测试。

### 开发单挂载

`--mount` 需要已有的可写挂载根。输出目录放在被测文件系统之外。同一实际环境应使用相同的环境 ID。16 和 40 自动选择[协调节点](environment-lock.md)，未登记的本机挂载默认仅在本机同一用户下互斥。不写 `--suite` 时仍默认只运行 `fs.smoke`，也可以用 `--case ID` 指定一项。

```bash
runner=./bin/dingofs-test-runner
"$runner" plan --dry-run --mount /mnt/dingofs --suite smoke --describe
DINGOFS_ENVIRONMENT_ID=40-dingofs \
  "$runner" run --mount /mnt/dingofs --suite smoke
```

单挂载入口允许 POSIX 挂载。查看 HTML 的“实测挂载身份”确认角色、文件系统类型、来源和根目录。`selection_scope=mount` 时，`PASS` 只覆盖所选操作，`suite_complete` 保持为 `false`。单挂载入口不接受重挂、故障控制或整套严格验收。

### Managed 冒烟和日常集成

以下命令复用已有 Suite 和 Profile。使用 [40 参考环境](../configs/environments/40-dingofs.yaml) 前确认客户端程序、端口范围、已有文件系统和 `shared` 缓存组。完整回归另需第三个客户端。缺少共享缓存组时，可以单独执行双端基础冒烟。

```bash
runner=./bin/dingofs-test-runner
env_file=configs/environments/40-dingofs.yaml
run_file=configs/runs/smoke.yaml
"$runner" plan --dry-run --strict-coverage --run-file "$run_file" --environment "$env_file"
  "$runner" run --strict-coverage --run-file "$run_file" --environment "$env_file"
```

把 `run_file` 改为 `configs/runs/regular.yaml` 可执行日常集成。重挂只作用于本次运行管理的客户端。缓存路径专项要核对命中、填充或回源证据。跨端可见性要核对一致性契约和读取时刻，10 秒边界通过不能证明关闭后立即可见。

## 收集与判定

[测试报告与失败定位](reporting.md) 说明如何配置构建信息与已知缺陷、生成跨运行首页和日报，以及导出 Allure 结果。

默认结果位于 `output/runs/<RunID>/`。用 `./devtest report --run <RunID>` 查看所属执行。以 RunID 为单位归档整个输出目录。保留原始进程退出码、Runner 构建、环境与 Suite 的版本信息。日志可能含路径、主机名或配置内容，请按环境权限保存。多环境清单还需保留标准输出的批次 JSON 和每批的报告目录，核对已返回的批次数与 `selected_batches` 是否一致。

| 文件 | 作用 |
|---|---|
| `summary.json` | CI 收集[测试用例与测试场景](reporting.md#测试用例与测试场景)、计划执行项、覆盖缺口、失败定位、环境锁状态及复测对照 |
| `report.html` | 浏览器本地打开。按环境组合、状态和关键字筛选，展开查看检查项、步骤和日志链接 |
| `diagnostics.json` | 已定稿的异常或整套覆盖不完整时生成。汇总首条异常、最近观察、缓存路径和可用的清理前证据 |
| `report.json` | 完整定义快照、角色参数、来源、会话、检查、观察、缓存与生命周期证据。用于复测 |
| `junit.xml` | CI 展示每任务耗时与判定。缺少必测项、环境隔离或清理失败会留下错误记录 |
| `report.md` | 适合终端或代码评审中查阅，先看首条异常，再查详细检查和配置证据 |

- **整套验收**要求进程退出码为 0、`verdict=PASS` 且 `suite_complete=true`。建议在 CI 中始终加 `--strict-coverage`。普通模式可能因能力不足跳过任务，即使退出码为 0，完整选择的结论也可能为 `INCOMPLETE`。
- **自测或复测**核对选择范围、各任务和退出码。复测通过并不会补写原始验收结果。整套放行需重新执行完整清单。
- **静态排除**按组合单独统计。`excluded` 不进入任务分母，`required_excluded` 单列必测排除。诊断观察 `OBSERVED` 不作为持久性通过证据。
- **运行中断**若只留下初始 `report.json`，其中有 `started_at` 且无 `finished_at`，离线摘要标为 `UNFINISHED`。先检查步骤日志、残留进程及环境锁。历史报告没有这两个时间字段时沿用保存的结果。

## 从异常定位到复测

1. 先检查运行错误、隔离状态和清理错误。环境处于 `quarantined` 时按[异常恢复流程](environment-lock.md#异常恢复)核实现场，避免并发复用。
2. 用 `GroupID + Case ID` 确认任务。相同 ID 在不同缓存模式下的结果分别计算。`summary.json` 的 `issues` 保留首条异常步骤、角色、检查键、预期值、实际值及原因。后续 `NOT_RUN` 表示步骤未执行。
3. 按 `InstanceID` 查步骤、阶段和各角色事件日志，按 `SessionID` 查资源日志。对于重挂，核对挂载 ID 与缓存目录策略。对于缓存一致性，核对角色的生效参数和 `report.json` 中的实际路径证据。
4. 原选择与环境不变时，在原命令中加入 `--failed-from /绝对路径/report.json`，先做离线计划。复测是局部选择，移除 `--strict-coverage`。Runner 会核对二进制、种子、配置及用例契约，并在执行前复核资源身份。若初次运行在获取已有挂载身份前就失败，修复环境后按原选择重新执行。多环境清单需按失败批次的配置、环境和 Suite 单独复测。

`parent_run` 指向直接上一次运行，`retests` 列出同一批次与用例前后的状态。一个共享任务可有多个 Suite 来源，报告保留全部来源。

### 离线重建

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner-report ./cmd/dingofs-test-runner-report
dir=/path/to/run
./bin/dingofs-test-runner-report --input "$dir/report.json" --format html --output "$dir/report.html"
./bin/dingofs-test-runner-report --input "$dir/report.json" --format summary --output "$dir/summary.json"
```

默认输出 Markdown。重建仅使用已有 JSON。旧报告没有保存的日志、挂载身份或复测信息不会补造。将 HTML 与对应日志放在同一目录，便于点击查看证据。
