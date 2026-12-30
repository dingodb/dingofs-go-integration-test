# DingoFSTest

DingoFSTest 是 DingoFS 自动化测试工程，支持单项功能验证、模块测试、跨组件集成测试和发布回归。开发人员可以用 `./devtest` 快速验证代码改动。两个入口共用用例、套件、参数预设和执行引擎。

## 自动化测试体系

按**核心验证目标**选择 Suite。用例定义验证步骤，Suite 组合用例与客户端配置，Run 安排执行范围。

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

**恢复测试怎么选？** 重挂、同步后崩溃和写回恢复先查 [recovery 与 fault 选用指南](configs/suites/recovery/README.md)。组合已有用例看[通用故障 Run](configs/runs/fault/README.md)，定向重启 MDS 或注入网络故障看[独立故障专项](configs/specials/README.md)。

[元数据回归](configs/runs/metadata/README.md) · [元数据覆盖与实测](docs/scenario-design/metadata/metadata-overview.md) · [七类职责与归类示例](configs/suites/README.md) · [可视化浏览 Suite](docs/generated/suite-topics.html) · [跨缓存模式的功能回归](docs/generated/cache-coverage.md) · [缓存命中、填充与失效专项](docs/generated/suite-topics.html#cache)

## 环境准备

16 和 40 环境使用 dingo CLI 启动受管客户端及隔离缓存。参见[启动方式、专项回归和故障定位](docs/dingo-cli-startup-compatibility.md)。

16、40、79 和 DB 集群可选用 [v4 服务端版本核验与 MDS 升级](docs/server-preparation.md)。普通回归默认复用现有服务端。

远程登录可在本机的 `configs/credentials/ssh.yaml` 中统一配置。用 `./devtest credentials check --target 40-dingofs` 离线查看各节点的认证来源。详见[控制机 SSH 登录配置](configs/credentials/README.md)。

## 先确认测试范围

| 目的 | 在仓库根目录运行 |
|---|---|
| 区分模块默认样本、可单选用例与受限项 | `./devtest modules check --target 16-tikv --module io` |
| 查看单个用例在当前环境的主机分布、缓存与备选配置 | `./devtest cases profiles data.overwrite_visibility --target 16-tikv` |
| 检查新用例的归属、标签、默认样本和发布范围 | `./devtest cases check data.fsync_visibility` |
| 让 CI 检查已有执行是否完整通过 | `./devtest coverage --require-complete EXECUTION_ID` |

模块默认抽样。单独指定 Case 可能展开多个场景。复现缺陷时请核对原报告中的场景 ID、版本和环境。详见[选测明细](docs/dev-selftest.md#按环境查询用例与模块)和[完整覆盖检查](docs/regression-quality.md#完整覆盖检查)。

## 选择测试范围

开发自测和已有双挂载可[复用双端回归用例](docs/dev-selftest.md#双端回归复用)。默认 `quick` 验证 6 项，`--suite regression` 验证同一份 52 项清单。也可以在下面两条命令中把 `--suite regression` 换成相同的一个或多个 `--case ID`。

```bash
./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client --suite regression --summary
./devtest plan --target 16-tikv --mount /mnt/dingo1 --mount /mnt/dingo2 --suite regression --summary
```

[环境清单](configs/environments/README.md)与[部署清单](configs/deployments/)按部署 ID 同名配对。用 `./devtest environments list` 查看可选模式和资源。`40-dingofs` 和 `40` 是不同部署，使用前请核对目标。

[Run 与模式选择指南](configs/runs/README.md#先预览测试范围)说明不同环境的可执行项、缺口和正式验收要求。

```bash
./devtest plan --target 16-tikv --attached --run smoke --summary
./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client --run smoke --summary
./devtest plan --target 16-tikv --integration --run smoke --summary
```

在仓库根目录构建一次 Runner。以下命令先离线预览，确认目标和用例后，把 `plan` 改为 `run` 并去掉 `--summary`。

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./devtest environments
./devtest cases list
./devtest cases profiles data.overwrite_visibility

target=40-dingofs
./devtest plan --target "$target" --case data.fsync_visibility --summary
./devtest plan --target "$target" --case data.overwrite_visibility --profile dual.no-cache.stage-off --summary
./devtest plan --target "$target" --case data.overwrite_visibility --all-profiles --summary
./devtest plan --target "$target" --suite consistency/namespace#smoke --summary
./devtest plan --target "$target" --run smoke --summary
```

| 选择方式 | 实际执行范围 |
|---|---|
| `--case ID` | 开发自测，使用模块配置中为这个用例安排的场景，可能有多个 |
| `--case ID --profile NAME` | 从 Suite 索引选择指定配置的一个集成场景 |
| `--case ID --all-profiles` | 在目标环境中解析各 Suite 的候选项，按场景去重 |
| `--suite 目录/文件#名称` | 对应 `configs/suites/目录/文件.yaml` 中的指定套件。省略名称时选唯一套件，多个套件时优先选 `integration`，其余情况列出选项 |
| `--run 名称` | 对应 `configs/runs/名称.yaml`，支持子目录。v2 的 default_environment 可由 --target 覆盖，固定环境不可覆盖 |

`--target NAME` 和 `--environment FILE` 二选一。未指定时使用 `DINGOFS_TEST_ENVIRONMENT`，再回退到 `16-tikv`。上例的 Smoke 依赖共享缓存，使用 40 集群。选择缺少所需资源的环境会提示原因，程序不会自动换集群。原有 Runner 命令仍可使用，详见[按用例直接执行](docs/functional-test-workflow.md#按用例直接执行)。

[查看统一报告](docs/reporting.md)可用 `./devtest history` 和 `./devtest report ID --failed`。有重跑记录的开发自测可先用 `./devtest rerun ID --dry-run` 检查原失败场景。

## 第一次添加用例或查看覆盖

从[新成员上手指南](docs/matrix-quickstart.md)开始。打开 [visibility.yaml](configs/suites/consistency/visibility.yaml)，这是一个单 Suite 文件，`name` 和 `description` 说明目标，`cases` 列出用例，`matrix` 指定哪些配置运行哪些用例。只有一个 Suite 时可以省略 `--suite`。用下面的命令预览用例与配置的对应关系，无需连接集群。

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner plan --summary --strict-coverage \
  --config configs/suites/consistency/visibility.yaml --suite cross-client-visibility \
  --environment configs/environments/40-dingofs.yaml
```

开发普通用例时可以先写[一份 YAML 草稿](docs/case-authoring/README.md#直接调试草稿)，修改后直接预览。下面的命令只生成离线计划。

```bash
./bin/dingofs-test-runner cases plan --summary \
  --file docs/case-authoring/repeated_read.yaml \
  --profile single.no-cache.stage-off \
  --environment configs/environments/40-dingofs.yaml
```

用 `cases run` 指定相同的文件、配置和环境即可实际运行。正式接入时用 `cases check --file PATH` 同时检查注册、模块、Suite、全量和发布范围。

新增用例前，按[套件职责表](docs/suite-responsibilities.md)选入口。要确认一条用例在某种缓存配置下是否进入全量或发布回归，可用 [coverage 命令](docs/scenario-analysis.md#核对单套件与回归计划的交集)。

快速查某个用例在哪些缓存配置下测试，可以在本地浏览器打开[交互覆盖表](docs/generated/coverage-matrix.html)，也可直接读[缓存计划表](docs/generated/cache-coverage.md)或下载 [CSV](docs/generated/coverage-matrix.csv)。下列命令离线计算最新计划，支持[按模块、套件、配置筛选](docs/scenario-analysis.md#跨档查看用例与环境)。

```bash
./bin/dingofs-test-runner coverage matrix --scope cache --case data.overwrite_visibility
```

测试计划统一使用 Run。预览[日常缓存补测](configs/runs/cache/README.md)时，`B` 表示 regular 已经选中，`+` 表示本次需要补测。另见[各档覆盖策略](docs/cache-coverage-strategy.md)和[缓存矩阵实跑结果](docs/cache-validation-20261222.md)。

```bash
./bin/dingofs-test-runner plan --summary \
  --run-file configs/runs/cache/daily.yaml \
  --environment configs/environments/40-dingofs.yaml
```

## 客户端与缓存节点 P0 专项

[257 个旧入口逐项对照与本轮实施结果](DingoFS-用例差距与P0实施.md)列出了新增、复用和待补的判据。

[客户端 P0 专项](configs/suites/consistency/client-p0.yaml)涵盖目录发布、并发改名、写回旧句柄、清单首读、目录时间和八阶段定位写。先用下列命令预览 40 环境的 9 个执行项。真实运行需使用同版本 Runner 与 Helper，具备三个受管客户端、共享缓存组及 rsync。

```bash
go run ./cmd/dingofs-test-runner plan --dry-run --run-file configs/runs/client/p0.yaml --environment configs/environments/40-dingofs.yaml
```

[缓存节点 P0 专项](docs/cache-node-p0.md)在专用节点检查启动异常、原始配置解析、组列表和优雅停止。默认不启动缓存进程。

## 40-dingofs 客户端 P1、P2 专项

[执行说明](tools/client_matrix/README.md)和[旧用例对照表](tools/client_matrix/legacy.csv)包含跨端缓存、权限、并发历史、写回重挂、异常挂载及工具负载。[实测结果](docs/client-matrix-40.md)按环境组合列出断言与失败证据。专项独立执行，不改变 full 和 release 计划。

## 跑完测试看哪里

运行 `./devtest report` 查看当前系统账号最近结束的任务。打开终端打印的「执行报告」，或在本机打开 `output/executions/index.html` 按执行编号、环境和日期筛选。先看整体结论和资源回收，再展开用例查看客户端配置、缓存和日志路径。详细用法见[按执行查看测试结果](docs/reporting.md#按执行查看测试结果)。

## 按测试目标选择入口

| 任务 | 从哪里开始 | 如何确认覆盖 |
| --- | --- | --- |
| 验证单个功能或复现问题 | [按模块指定一个或多个用例](docs/functional-test-workflow.md#单项功能与模块选测) | 核对用例、客户端数量和实际参数组合 |
| 测试一个模块 | [模块索引](docs/generated/module-index.md) · [选测与完整验收](docs/functional-test-workflow.md#单项功能与模块选测) | 快速检查用 `--module`。完整验收按目标套件核对必测场景和未覆盖项 |
| 测试缓存命中、刷新、清理后回读 | [客户端缓存专项](configs/suites/cache/README.md) | 用 `suites list --domain cache` 查三个入口，按文件执行 `plan --summary` |
| 验证多组件协作 | [日常集成](configs/runs/regular.yaml) · [集成测试指南](docs/functional-test-workflow.md) | 核对跨客户端可见性、缓存路径和资源回收 |
| 40 集群普通回归 | [普通回归调度脚本](tools/ordinary40.py) | `python3 tools/ordinary40.py --optimized` 离线核对 416 项，加 `--execute` 执行。排除故障、管理变更和磁盘夹具 |
| 全量回归与发布验收 | [全量回归](docs/full-regression.md) · [发布必测](docs/regression-quality.md) | 按固定清单审计覆盖和结果 |
| POSIX 外部工具 | [xfstests、fsx、fsstress](docs/posix-tools.md) | 使用 `posix plan` 查看清单，按专用环境执行预检和测试 |
| 持久化与恢复 | [恢复 Suite 与故障专项选用指南](configs/suites/recovery/README.md) | 按同步边界、故障目标和重挂方式选测。未同步写入的诊断结果单列 |
| 独立环境故障注入 | [env_79 故障专项](docs/fault-testing.md) · [独立 YAML](configs/environments/dedicated/79-dingostore.yaml) | 用 `cases list --category fault` 查看 [YAML 用例库](internal/cases/definitions/fault/)，按[专项套件索引](configs/specials/README.md)选择原六条、冒烟、回归或主题套件。`fault precheck` 检查环境，`fault baseline` 验证双端读写，`fault run` 需单独授权 |
| 开发自测 | [开发自测指南](docs/dev-selftest.md) | 用 `./devtest` 选择改动范围，按需指定挂载、程序和参数 |

已有挂载和受控启动两种模式都适用于测试人员和开发人员。需要验证新二进制或启动参数时，选择受控启动。只需在已有客户端上复现读写问题时，可复用挂载。

[正常功能增量与选测命令](docs/scenario-design/normal-functions.md) · [功能覆盖审计与补测决策](docs/functional-coverage-audit.md) · [断言有效性与并发干扰审计](docs/assertion-audit.md) · [40 集群快速全量入口](docs/cluster40-weekend.md#复现与交接) · [功能与一致性测试场景总体设计](docs/scenario-design/README.md) · [三端数据一致性用例](docs/scenario-design/data-transitions.md) · [元数据并发用例](docs/scenario-design/namespace-parallel.md) · [缓存失效用例](docs/scenario-design/cache-refresh.md) · [联合一致性用例](docs/scenario-design/joint-publication.md) · [执行结果审计与发布必测](docs/regression-quality.md) · [40 集群全量回归与断点续跑](docs/full-regression.md) · [日常回归清单](configs/runs/README.md)

[开发自测与模块划分方案](docs/dev-selftest-design/README.md) · [按五个功能域浏览用例和预览选测范围](docs/dev-selftest-design/preview.html) · [框架分工与验收清单](docs/dev-selftest-design/acceptance.md)

[按模块查用例和配置](docs/generated/module-index.html) · [所有正式 Suite 与 Profile 对照](docs/generated/module-index.md) · [维护模块分类](configs/modules.yaml)

[按功能选测](docs/dev-selftest.md#按功能选测) · [功能、用例与挂载组合索引](docs/generated/feature-index.md)

在已构建的工作区运行 `./devtest features` 查看横跨模块的功能。用 `./devtest cases --feature rename` 查找用例，或用 `./devtest plan --target 40-dingofs --managed --feature rename --summary` 预览快测。加 `--all-profiles` 展开常规组合，专项仍按套件独立执行。

## 构建与查看用例

在 Linux 上安装 Go 1.24 或更高版本，在项目根目录的同一终端执行以下命令。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" cases list
"$runner" modules list
"$runner" cases list --domain filesystem
"$runner" suites find --module namespace
"$runner" plan --environment configs/environments/40-dingofs.yaml --smoke --module namespace --summary
"$runner" cases audit
"$runner" cases show fs.smoke
"$runner" cases show data.overwrite_visibility
"$runner" cases validate --file docs/case-authoring/repeated_read.yaml
"$runner" cases show --file docs/case-authoring/repeated_read.yaml --format yaml
```

`cases show` 可查看单个用例的客户端要求、执行步骤和检查项。[按分类浏览用例](docs/generated/case-catalog.md)

`fs.smoke` 的三步依次是 `write-v1` 写入 64 KiB、`read-v1` 读回并核对长度和内容、`cleanup` 删除并查询文件。用 `"$runner" cases show fs.smoke --format yaml` 可以查看当前程序内置的用例定义。结合实际环境查看计划时给 `plan` 加上 `--describe`。[用例 YAML](internal/cases/definitions/fs/smoke.yaml) · [步骤说明](internal/cases/README.md#fssmoke基本读写)

## 选择客户端模式

已有站点可直接选择[正式套件](configs/suites/README.md)和[环境](configs/environments/README.md)。接入新环境时从[环境接入指南](configs/environments/README.md)生成模板。用例以 [internal/cases/definitions](internal/cases/definitions) 为准，Runner 自测输入放在相应包的 `testdata` 下。

两种模式共用用例、检查项和报告格式。选择时看测试是否需要控制客户端的启动参数和生命周期。

| 模式 | 适合的测试 | 客户端由谁管理 |
| --- | --- | --- |
| Attached | 在已有挂载上验证读写，或检查两个现有客户端能否看到同一份数据 | 使用者提供挂载。Runner 通过挂载执行用例，结束后保留原客户端及挂载。 |
| Managed | 切换缓存 Profile，或验证重挂载、客户端重启和崩溃恢复 | Runner 按环境批次启动和挂载客户端。普通用例在独立目录中复用挂载，批次结束时卸载并回收。清理状态不确定时隔离并保留现场。 |

正式环境按集群选择一份 [v4 公共清单](configs/environments/README.md)。`attached.clients` 登记已有挂载，`dev.client` 与 `integration.client` 分别登记开发和集成客户端资源。开发自测直接读取 `dev.mds` 地址，集成测试使用 `integration.mds`。套件在 Profile 中选择 Attached 或默认的 Managed。同机受控客户端由套件顶层的 `client_placement: same-host` 指定。旧环境文件仍支持 `environment.mode` 和 `clients.instances`。[客户端拓扑](docs/client-topology.md) · [文件系统生命周期](docs/filesystem-lifecycle.md)

## Case、Suite 和环境 Profile

[按七类测试目标选择 Suite](configs/suites/README.md)，再用 [Run](configs/runs/README.md) 选择回归范围。旧脚本请查[路径对照](configs/suites/topics.md#旧入口迁移)。

从[自动生成的入口索引](docs/generated/suite-index.md)查看每份回归的覆盖规模、资源和权限。以下命令在仓库根目录离线查询，支持 `--format json`。

```bash
./bin/dingofs-test-runner runs list
./bin/dingofs-test-runner suites list --domain client
./bin/dingofs-test-runner suites find --case data.fsync_visibility
```

修改配置前后可保存两份 `plan --dry-run` JSON，用 [`plan diff`](docs/scenario-analysis.md#对比两份离线计划) 对照执行项、批次和预计挂载次数。

**[新增普通用例](docs/case-authoring/README.md)主要改两份 YAML。** Case 用 `operation` 组合已有动作，用 `checks` 逐步列出中文通过条件。框架校验条件并绑定实际检查，每一步分别记录状态、耗时和证据。Suite 选择执行这些动作的 Profile。Case 随 Runner 构建，Suite 在运行时读取。[可复用动作与专用流程](internal/cases/README.md#新增用例的接入约定)

固定组合可以在 Suite 的 [`case_profiles`](configs/suites/README.md#按-case-维护固定配对) 中按 Case ID 维护。查看 [Case × Profile 计划表](docs/generated/case-profile-matrix.csv)或[双端缓存对照套件](configs/suites/consistency/visibility.yaml)。

Suite 的 `matrix` 把用例与环境组合（`profiles`）配对。已有 `coverage_rules` 配置继续兼容。环境 Profile 指定每个角色的客户端参数或缓存资源。同一用例验证无缓存和本地读缓存两种配置，报告会显示 **1 个测试用例、2 个测试场景**。若冒烟与集成套件分别执行了其中一个场景，该场景在首页只计一次。在该场景详情中展开“计划执行项”可分别查看各来源的结果。同一 Profile 下相邻的普通用例仍可共享客户端批次。

[元数据 P0 的运行方法、身份要求和验收边界](docs/scenario-design/metadata-p0.md) · [元数据日常回归、缺陷复测与持久化实测](docs/scenario-design/metadata-rollout-20261230.md)

40 环境的全量计划包含 238 个测试用例、381 个测试场景。发布必测单独统计 229 个用例、366 个场景。[单跑发布与一致性测试](configs/suites/topics.md#发布与一致性测试) · [如何读场景统计](docs/reporting.md#测试用例与测试场景) · [分析重复来源和多轮变化](docs/scenario-analysis.md)

正式 Suite 采用 v4。新增用例时，在 `case_profiles` 中列出配对，或在覆盖范围相同的规则中追加 ID。`profiles: [single.isolated-remote.fill-on-read]` 只选择读时填充组合，`profiles: all` 遍历当前矩阵。`profile_files` 引用[客户端参数库](configs/profiles/README.md)，`environment_profiles_file` 引用公共组合，也可用 `environment_profiles` 内联专项角色和资源。物理主机、二进制、端口及缓存池由 `--environment` 指定。[Suite 配置与旧版迁移](configs/suites/README.md#按-profile-生成任务) · [选择指南](docs/suite-selection.md)

### 开发自测、回归与故障授权

用 `./devtest clients --last` 查看最近一次运行的客户端。用 `./devtest clients --run <RunID前缀> --case <用例ID> --conf` 查找实际启动配置、挂载点、缓存与日志路径。详见[从用例定位客户端](configs/environments/README.md#从用例定位客户端)。
运行目录按时间、场景、角色和启动序号组织。使用 `./devtest cleanup --target 40-dingofs --host node40` 预览到期资源。详见[动态客户端目录和保留策略](configs/environments/README.md#动态客户端目录和保留策略)。

在已配置的控制机上，开发自测统一使用 `./devtest`。修复代码后可用 [`./devtest rerun ID` 只重跑失败场景](docs/dev-selftest.md#只重跑失败场景)。执行报告中的「查看原始总报告」链接保留[开发选测详情](docs/dev-selftest.md#核验程序版本参数和结果) `output/devtest/<execution_id>/report.html`，可按场景核对程序和启动参数。使用 `--attached` 复用环境中的写端和读端，或用 `--mount` 临时指定已有挂载。用 `./devtest environments` 查看[环境和模式](configs/environments/README.md)。混合环境默认 Managed，已有挂载显式加 `--attached`。[如何选择两种模式](docs/dev-selftest.md#选择已有挂载或受控客户端)。重复传入 `--case` 可[按模块指定一个或多个用例](docs/dev-selftest.md#按模块指定用例)。[开发自测参数及路径规则](docs/dev-selftest.md#冒烟与模块组合)

```bash
export DINGOFS_TEST_ENVIRONMENT=configs/environments/40-dingofs.yaml
./devtest environments
./devtest environments inspect 16-tikv --offline
./devtest cases --target 16-tikv --attached --module consistency
./devtest cases --module consistency
./devtest plan --attached --target 16-tikv --smoke --summary
./devtest plan --dev --target 40-dingofs --client-binary ./build/dingo-client --module io --summary
./devtest plan --integration --target 40-dingofs --module io --summary
./devtest plan --mount /mnt/dingo1 --mount /mnt/dingo2 --module consistency --case data.fsync_visibility --summary
./devtest plan --smoke --module distributed-cache --summary
./devtest run --smoke --module distributed-cache \
  --client-binary ./build/dingo-client --cache-binary ./build/dingo-cache \
  --client-flag log_v=2 --cache-flag log_v=3 --work-root /tmp/my-devtest
```

已有挂载直接传路径，单端默认跑 2 项基础读写，双端默认跑 6 项可见性检查。位置参数提交客户端时默认在 16 的 MDS 上创建临时卷，并在同一主机启动双端。先核对[凭据与公共环境](configs/environments/README.md#控制端凭据)。切换执行环境与选择 MDS 相互独立。

```bash
./devtest --mount /mnt/dingofs
./devtest --worker node16 --mount /mnt/dingofs
./devtest --mount /mnt/dingo1 --mount /mnt/dingo2
./devtest ./dingo-client
./devtest dev ./dingo-client --target 40-dingofs --module consistency --dry-run
```

已有挂载由提供方管理，运行结束后保留原客户端和挂载。查看[开发自测](docs/dev-selftest.md)了解跨机测试、环境模板、单例复测和结果审计。

每次执行都会生成可读名称和 `manifest.json`。可用 `--run-name issue-1234` 指定标签，通过 `./bin/dingofs-test-runner-report --history output --lookup issue-1234` 查找唯一运行。[执行命名与复测](docs/reporting.md#识别一次执行)

[测试报告与失败定位](docs/reporting.md) 介绍组件版本、已知缺陷、失败现场、历史对比、日报和 Allure 导出。执行 `./bin/dingofs-test-runner-report --history output` 后打开 [离线报告中心](output/index.html)。从“测试总览”查看结论、用例数、场景数和场景通过率。点击失败场景查看具体证据。重复执行的场景可展开执行记录，查看每次结果。在“测试场景”中可以对照同一用例在不同缓存策略下的结果。

在工作机上可运行 `./bin/dingofs-test-runner-report --history output --serve 127.0.0.1:8890`，打开[报告中心](http://127.0.0.1:8890/)或[故障套件](http://127.0.0.1:8890/#suites/fault)。从其他电脑访问时，可使用 [SSH 隧道](docs/reporting.md#从浏览器访问)或[内网临时预览链接](docs/reporting.md#内网临时预览)。

首页的“历史归档”可查看已移出的旧报告。运行 `python3 tools/archive_reports.py` 可预览超过保留期的记录。[保留策略、校验与恢复](docs/report-archiving.md)

[功能回归与定位指南](docs/functional-test-workflow.md) 提供单挂载自测、双端冒烟、日常集成、报告归档与失败复测的完整步骤。已有挂载可用 `--mount /mnt/dingofs --suite smoke` 一次执行基本读写和覆盖写。Managed 双端缓存冒烟使用 [smoke.yaml](configs/runs/smoke.yaml)。

开发自测可以直接复用已有挂载。需要重挂时，在同一个测试文件系统上启动一组 Managed 客户端。普通重挂无需故障授权。完整回归使用 `--strict-coverage` 核对各个必测配置，单项复现保留普通模式。

```bash
runner=./bin/dingofs-test-runner
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/smoke.yaml \
  --environment configs/environments/40-dingofs.yaml
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/regular.yaml \
  --environment configs/environments/40-dingofs.yaml
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/fault/process-fault.yaml \
  --environment configs/environments/templates/local-fault.yaml
```

想快速查看每批共用哪些客户端、哪些用例独占以及预计挂载次数，可将上面的 `plan --dry-run` 改为 `plan --summary`。两者都只读取配置。前者输出 JSON，后者输出中文摘要。详见[客户端生命周期与串并行验收](docs/resource-concurrency.md#受控客户端的串并行验收)。

离线计划的 `process_fault_cases` 会列出客户端崩溃和缓存成员停机用例。选择这些任务时，实际执行需要独立资源和 `run --allow-process-fault`，包括 16 集群全量回归。授权只对本次运行有效。详见[接入和故障边界](docs/integration-test-strategy.md)、[回归清单](configs/runs/README.md)与[套件迁移](configs/suites/topics.md#旧入口迁移)。

## 运行测试

选择与你的环境对应的示例，在项目根目录执行。使用配置文件时，先用 `validate` 检查配置，用 `plan --dry-run` 离线预览批次、跳过原因和预计初始挂载数，再用 `plan` 探测现场、用 `run` 执行测试。

正式集群由固定节点协调。使用 `./devtest environment status` 查询占用。详见[环境使用状态与恢复](docs/environment-lock.md)。

使用动态端口、已有文件系统的 Managed 日常回归，可在首次执行和重跑时都加 `--auto-recover`。控制进程中断后，下一次匹配的执行会在独占锁下核对并回收本次拥有的客户端、挂载和端口租约。默认关闭。详见[适用范围与拒绝条件](docs/environment-lock.md#受管客户端自动恢复)。

### 方式一 · 复用已有挂载（Attached）

单客户端自测可直接传 `--mount`。将 `/mnt/dingofs` 换成可写的实际挂载根，并按该挂载所属环境填写 ID。报告目录放在被测文件系统之外。

```bash
DINGOFS_ENVIRONMENT_ID=40-dingofs \
  ./bin/dingofs-test-runner run \
  --mount /mnt/dingofs --case fs.smoke
```

16-tikv 的 `integration` 套件中，`cross-client` 环境组合使用 node16、node17 上同一文件系统的两个独立挂载。环境文件已配置环境 ID `16-tikv`。核对主机和挂载路径后即可运行。[Attached 套件说明](configs/suites/filesystem/existing-mounts.md)

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/filesystem/existing-mounts.yaml
env_file=configs/environments/16-tikv.yaml
suite=integration

"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --suite "$suite" --environment-profile cross-client --describe
"$runner" run  --config "$config" --environment "$env_file" --suite "$suite" --environment-profile cross-client
```

### 方式二 · 由 Runner 管理测试客户端（Managed）

下面的 40 集群示例使用已有文件系统（`filesystem.mode: existing`）。环境文件已配置环境 ID `40-dingofs`，由 node40 协调。首次运行前将仓库的 `client-base.conf` 安装到客户端节点，并核对文件系统名称、MDS 地址、客户端程序和工作目录。[40 环境安装命令](configs/environments/README.md#40-客户端基础配置) · [Managed 客户端配置](docs/environment-yaml-configuration.md#managed-客户端)

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/consistency/namespace.yaml
env_file=configs/environments/40-dingofs.yaml
suite=integration

"$runner" suites list --config "$config"
"$runner" plan --dry-run --config "$config" --environment "$env_file" --suite "$suite"
"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --suite "$suite" --describe
"$runner" run  --config "$config" --environment "$env_file" --suite "$suite"
```

在上述跨客户端套件中，将 `suite` 设为 `smoke` 执行两个冒烟用例，设为 `integration` 执行四种客户端组合下的 26 个用例实例，其中包含重挂载。追加 `--case data.remount_persistence` 可单独选择该用例。单 Suite 也可按 `--tag`、`--environment-profile` 和 `--client-profile client2=预设名` 组合筛选。[Suite 编写说明](configs/suites/README.md)

在一个 Run 中执行 40 集群日常回归，可直接传 `--run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml` 给 `plan --dry-run`、`plan` 或 `run`。同一用例从多份 Suite 选入兼容环境时，任务只运行一次，报告记录全部来源。

合并前可在仓库根目录运行 `python3 tools/check_regression_quality.py`，离线核对检查契约、历史失败组合、磁盘授权和发布清单。40 环境的日常回归包含 tar 恢复检查，需要客户端具备 tar。共享配置默认使用 SSH 密钥。

## 查看结果

执行中或控制进程中断后，用 `python3 tools/analyze_run_progress.py "$run_dir"` 核对已落盘的用例和仍在执行的实例。进度只用于诊断，正式判定仍以最终报告和独立审计为准。详见[中断后查看进度](docs/regression-quality.md#中断后查看进度)。

每份普通运行报告附带 `resources.json`。失败时可查看 `diagnostics.json` 中的步骤时间线与复测参数。用 `"$runner" audit --report "$report_json"` 复核判定依据。详见[审计与复测](docs/regression-quality.md)。

`run` 创建报告目录后显示 RunID 和目录的绝对路径，普通运行结束时给出 `report.json` 的路径。v2 run-file 的每个批次都有自己的目录。

开发自测、冒烟、集成和故障测试共用 `output/runs/`。每次运行只保存一份原始结果。在 `output/executions/index.html` 按执行类型、日期或名称查找记录，展开批次查看原始报告。

```text
output/runs/<RunID>/report.json
output/executions/<日期>/<执行目录>/report.html
```

单挂载可用 `--output DIR` 自定义存放位置。自定义输出直接写入 `DIR/<RunID>/`。正式验收时，在集成回归命令后追加 `--run-type integration --run-name release-5.0-acceptance --keep-report`。首页选择“长期保留”可查找这些记录。运行类型和保留标记不影响执行权限或判定标准。

| 文件 | 什么时候看 |
| --- | --- |
| `report.html` | 离线筛选结果、查看实测挂载，展开失败步骤并打开日志 |
| `summary.json` | 收集 CI 结论、用例与场景统计、计划执行项、覆盖缺口与复测结果 |
| `report.md` | 人工查看用例结果，定位失败步骤，对照预期值和实际值 |
| `report.json` | 验收整个 Suite，或查找某个用例的检查项、观察记录和清理错误 |
| `junit.xml` | 在 CI 中展示测试结果 |

### 判断是否通过

- **整个 Suite** 只有在进程退出码为 `0` 且 `report.json` 中的 `suite_complete` 为 `true` 时才算通过。例如，一项通过、另一项因缺少能力而跳过时，退出码可以为 `0`，但 `suite_complete` 为 `false`。
- **单挂载或按 Case 筛选** 按退出码和所选用例的实际结果验收。

### 排查失败

在 `report.html` 筛选未通过任务，或在 `report.md` 找到失败步骤，再用批次 ID（`GroupID`）、环境 Profile 和用例 ID 定位 `report.json` 中对应的 `Cases` 条目。

- v2 用例在每个步骤开始前将 `START` 写入终端和本次运行目录的 `<InstanceID>-steps.jsonl`。运行中可用 `tail -f` 跟踪同一文件。每个并发分支有自己的步骤 ID、客户端和偏移，定位等待中的分支时按 ID 配对开始和结束记录。
- 结束后查看该实例的 `step_executions`。例如 `read-v1` 的 `length/v1` 通过、`content/v1` 失败表示等长错读，证据给出第一个不同字节的偏移。后续步骤因前一步失败而跳过时记作 `NOT_RUN`，缺少结束证据的步骤结果为 `UNKNOWN`。JUnit 的用例输出使用相同的步骤 ID。若 Runner 被强制终止而未能写出最终报告，以 JSONL 中只有 `START` 的步骤定位中断现场，其执行结果待确认。
- 查客户端读写等操作，用该条目的 `InstanceID` 在同目录匹配 `<InstanceID>*-events.json`。这些记录在组内用例调度结束时写入。
- `data.fsync_visibility` 执行期间可直接查看 `<InstanceID>-phases.jsonl`，定位最后确认的阶段。[阶段记录与两种执行方式](docs/helper-design.md#fsync-可见性用例的阶段记录)
- 查挂载准备或资源清理，用 `SessionID` 打开 `<SessionID>-resources.json`。报告的 `Groups` 中也给出了对应组的 `ResourceJournal` 路径。
- 查 Managed 客户端用了哪份配置，在 `report.md` 的“客户端配置证据”按节点和角色对照基础文件与本次生成的 `client.conf`。日志目录见生成配置的 `log_dir`。

用原选择复测失败任务时，在相同的 Suite、环境和种子条件下给 `plan --dry-run` 或 `run` 追加 `--failed-from /absolute/path/to/report.json`。原报告须含选择摘要、用例定义和契约证据。重跑的 `parent_run` 指向原 Run。

## 详细设计

- 了解 Case、Profile、Suite 的分工，以及如何用读写、缓存和恢复证据判定测试结果。[自动化测试框架设计](docs/framework-design.md)
- 了解同一环境批次如何复用客户端、何时隔离资源，以及如何从报告追查一次会话。[Session 设计与生命周期](docs/session-design.md)
- 了解用例如何通过 Helper 操作本机或远端挂载，以及如何按角色追查一次读写。[Helper 设计与执行流程](docs/helper-design.md)
- 参照 `fs.smoke` 逐步写出读写动作和检查项，并将用例加入目标 Suite。[用例设计与接入约定](internal/cases/README.md#新增用例的接入约定)
- 查找旧客户端用例的迁移优先级、可复用的 Go 用例及待补检查。[客户端测试场景迁移方案与逐项清单](docs/client-test-migration/README.md)
- 按测试目标选择回归套件，确认每个 Suite 覆盖哪些环境和用例。[套件选择与覆盖边界](docs/suite-selection.md)
- 一次 Run 按 Group 准备和回收客户端，每个 Case 使用独立实例目录。用例作者只声明能否共享挂载、是否需要独占。[并行调度与资源隔离](docs/group-parallel-execution.md)
