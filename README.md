# DingoFSTest

DingoFSTest 用于验证 DingoFS 的文件操作、多端一致性、缓存行为与故障恢复。开发自测和正式回归共用用例、配置与执行引擎。

[快速开始](#快速开始) · [选择测试范围](#选择测试范围) · [查看结果](#查看结果) · [配置指南](configs/README.md) · [文档中心](docs/README.md) · [工具索引](tools/README.md)

## 快速开始

### 构建与查看用例

在 Linux 控制机上安装 Go 1.24 或更高版本，在仓库根目录执行。首次构建需要能取得 Go 模块依赖。

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./devtest environments list
./bin/dingofs-test-runner cases show data.fsync_visibility
```

`./devtest` 是快捷入口，它优先使用 `bin/devtest-runner`，找不到时使用上面构建的 `bin/dingofs-test-runner`。如果本机已有前者，请用同一源码重新构建它，避免两种入口使用不同版本。

### 离线预览

下面以 `40-dingofs` 的冒烟计划为例。命令读取本地配置，不连接集群。

```bash
./devtest plan --target 40-dingofs --run smoke --summary
```

先看目标环境和选中的场景，再看缺口、批次及预计挂载次数。这个计划需要两个受管客户端和共享缓存组。预览成功只说明配置可以展开，在线资源和权限仍需现场确认。

只想检查一次改动时，可以缩小到一条 Case 或一个 Suite。

```bash
./devtest plan --target 40-dingofs --case data.fsync_visibility --summary
./devtest plan --target 40-dingofs --suite consistency/namespace#smoke --summary
```

### 运行测试

**以下命令会在目标集群启动客户端并写入测试数据。** 先核实[环境身份](configs/environments/README.md#40-dingofs-的身份)、[登录凭据](configs/credentials/README.md)和[环境占用](docs/environment-lock.md)，确认可以使用测试卷与共享组后再执行。

```bash
./devtest run --target 40-dingofs --run smoke --strict-coverage
```

`--strict-coverage` 阻止因资源缺失而缩减范围。首次使用已有挂载或本地客户端程序时，按[开发自测指南](docs/dev-selftest.md#选择执行入口)选择模式。

### 查看结果

```bash
./devtest history
./devtest report
```

`report` 默认查看当前账号最近结束的任务。多人或并行运行时，用 `./devtest report --execution ID` 指定这次的执行编号。也可以在控制机打开 `output/executions/index.html`。

1. 核对环境、版本、场景数和实际执行范围。跳过、诊断、能力缺口分别查看。
2. 检查失败步骤、预期与实际值，再确认挂载、进程和缓存组的回收状态。
3. 普通整套 Suite 验收同时要求退出码为 0 且 `report.json` 中 `suite_complete` 为 `true`。发布验收另按[发布规则](docs/regression-quality.md)检查冻结范围与证据。

排查中断时，先保留报告目录与客户端日志。用 `python3 tools/analyze_run_progress.py RUN_DIR` 查看已落盘的步骤，把 `RUN_DIR` 换成单次运行目录。进度信息只用于诊断。

[按执行查看报告](docs/reporting.md#按执行查看测试结果) · [定位失败现场](docs/reporting.md#从失败任务查到现场) · [复测开发自测失败项](docs/dev-selftest.md#只重跑失败场景)

## 选择测试范围

| 我想做什么 | 从哪里开始 | 重点核对 |
|---|---|---|
| 验证本次代码改动 | [开发自测](docs/dev-selftest.md) | 待测程序、启动参数、模块默认样本 |
| 复现单个问题 | [按用例选择场景](docs/functional-test-workflow.md#按用例直接执行) | 原报告的 Case、Profile、场景 ID 和版本 |
| 按模块或功能选测 | [模块索引](docs/generated/module-index.md) · [功能索引](docs/generated/feature-index.md) | 快测样本与完整覆盖的区别 |
| 跑冒烟或日常回归 | [Run 选择指南](configs/runs/README.md) | `smoke`、`regular` 的资源要求 |
| 做全量回归或发布验收 | [全量与续跑](docs/full-regression.md) · [发布必测](docs/regression-quality.md) | 断言、诊断、受限项与授权 |
| 验证客户端与启动兼容性 | [客户端回归](configs/runs/client/README.md) · [启动专项](docs/dingo-cli-startup-compatibility.md) | 已有挂载、客户端版本、隔离池 |
| 验证元数据 | [常规回归](configs/runs/metadata/README.md) · [覆盖与实测](docs/scenario-design/metadata/metadata-overview.md) | 常规场景、持久性和规模验证的边界 |
| 验证缓存 | [机制专项](configs/suites/cache/README.md) · [缓存补测](configs/runs/cache/README.md) | 命中与回源证据、基线已选项 |
| 验证重挂、崩溃和写回恢复 | [恢复测试选择指南](configs/suites/recovery/README.md) | 同步边界、受控对象、恢复判据 |
| 定向注入 MDS 或网络故障 | [独立故障专项](configs/specials/README.md) | 专用环境、授权及恢复条件 |
| 执行 POSIX 外部工具 | [xfstests、fsx、fsstress](docs/posix-tools.md) | 工具依赖与专用环境 |
| 接入环境或新增用例 | [环境接入](configs/environments/README.md) · [YAML 用例开发](docs/case-authoring/README.md) | 实际资源、用例归属和回归范围 |

### 如何选择命令

- `./devtest` 适合按目标环境、模块、功能、Case、Suite 或 Run 选测。`--suite smoke` 与 `--run smoke` 对应不同清单，见[自测示例](configs/runs/selftest/README.md)。
- `./bin/dingofs-test-runner` 用于精确指定 YAML、检查草稿、查询覆盖或选择独立故障流程。普通 Runner 的 `plan --summary` 输出离线摘要，`plan --dry-run` 输出离线 JSON。单独使用 `plan` 可能探测现场。
- `--case ID` 可能展开多个场景。复现时可通过 `--profile NAME` 指定组合，或用 `--all-profiles` 检查候选范围。

```bash
./devtest cases profiles data.overwrite_visibility --target 40-dingofs
./devtest plan --target 40-dingofs --case data.overwrite_visibility --profile dual.no-cache.stage-off --summary
```

## 测试体系

Case 定义动作和断言，Profile 指定客户端参数与角色组合，Suite 把两者配对，Run 组织执行范围。Environment 提供实际测试资源并关联 Deployment。参见[配置关系与修改入口](configs/README.md)。

<!-- suite-tree:start -->
```text
configs/suites/
├── filesystem/      文件系统操作
├── data/            数据读写
├── consistency/     多端一致性
├── cache/           缓存机制
├── recovery/        持久化与恢复
├── management/      管理功能
└── application/     应用兼容
```
<!-- suite-tree:end -->

按核心断言选择[Suite 分类](configs/suites/README.md)。最新用例数、场景数、执行项和资源要求见[生成索引](docs/generated/suite-index.md)。不同目标环境的实际范围以本次离线计划为准。

## 测试环境与客户端模式

| 入口 | 适用场景 | 客户端由谁管理 |
|---|---|---|
| `--attached` 或 `--mount` | 复用已有挂载验证读写 | 提供方管理，结束后保留挂载 |
| `--dev` | 验证本地构建或自定义参数 | Runner 按开发配置启动和回收 |
| `--integration` | 使用正式资源执行套件或回归 | 按 Suite 复用已有挂载或由 Runner 管理 |

Attached 和 Managed 描述客户端的生命周期。选择 Dev 或 Integration 还决定使用哪套资源和 MDS。`40` 与 `40-dingofs` 是不同部署，执行前请核对环境 ID、端点和卷名。

## 第一次添加用例或查看覆盖

1. 按[用例开发指南](docs/case-authoring/README.md)编写草稿，在正式用例目录之外调试。
2. 对照[用例目录](docs/generated/case-catalog.md)和[Suite 职责](configs/suites/README.md#新增用例先看哪里)，复用已有动作与[客户端组合](configs/profiles/README.md)。
3. 正式 Case 随 Runner 构建。重新构建后检查模块归属、Suite、全量和发布范围。只改 Suite 时可以直接重新生成计划。

```bash
./bin/dingofs-test-runner cases validate --file docs/case-authoring/repeated_read.yaml
./bin/dingofs-test-runner cases plan --summary --file docs/case-authoring/repeated_read.yaml \
  --profile single.no-cache.stage-off --environment configs/environments/40-dingofs.yaml
```

[用例实现与断言](internal/cases/README.md) · [覆盖矩阵](docs/generated/coverage-matrix.html) · [对比计划](docs/scenario-analysis.md#对比两份离线计划)

## 执行安全与授权

- 普通重挂、[受控进程故障](configs/runs/fault/README.md)和[独立故障注入](docs/fault-testing.md)的权限不同。先核对故障对象、隔离资源和恢复路径。
- 磁盘夹具、文件系统管理和进程中断分别授权。仅对本次计划中已确认的资源开放相应权限。独立故障专项禁止整机重启。
- 控制进程中断或回收状态不明时，先按[环境锁与恢复](docs/environment-lock.md)检查归属，保留日志和清理记录。

## 项目目录与更多文档

| 目录 | 用途 |
|---|---|
| [cmd/](cmd/) | Runner、报告与索引生成命令 |
| [configs/](configs/README.md) | 查找配置、修改组合、验证范围 |
| [internal/](internal/) | 执行引擎、[用例实现](internal/cases/README.md)和报告逻辑 |
| [tools/](tools/README.md) | 配置核查、调度、分析与维护工具 |
| [docs/](docs/README.md) | 操作指南、专项设计、自动生成资料和历史评审 |
