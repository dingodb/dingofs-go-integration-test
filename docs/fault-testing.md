# 独立故障测试与环境选择

Jenkins env79 的构建、续跑和原版本恢复见 [操作说明](env79-jenkins.md)。

[环境配置](../configs/environments/dedicated/79-dingostore.yaml)沿用参考工程 `conf/env/env_79_dingofs.yaml` 的节点、MDS 和缓存组。当前使用已有自动化卷 `dingofs-minio-bj-79-auto`，S3 端点为 `http://10.220.32.18:9198`，桶为 `dingofs`。Go Runner 负责挂载、业务断言、恢复编排和证据记录，独立检出的 `dingofs-chaos-tool` 负责注入、状态、租约和恢复。普通 `run`、`plan`、开发自测和发布回归不选取这些用例。`--allow-process-fault` 仅适用于原有受控进程故障。

[数据完整性异常专项设计与 GC 预留](fault-integrity.md)

[84 条历史异常用例迁移前复核](fault-legacy-review.md)

[历史用例的 Go 编排、分批验证及对照方法](fault-workflow-go.md)

[env79 已知问题分类与 Jenkins 失败判定](fault-known-issues.md)

## 用例定义

[114 个 v2 YAML](../internal/cases/definitions/fault/)与普通用例共用解析器、片段展开、步骤检查和契约摘要。`cases list` 可查看全部定义，`cases list --category fault` 只列出故障用例。30 条原生用例（默认 6 条、[数据完整性专项](fault-integrity.md) 22 条和持续元数据变更 2 条）的 `parameters` 声明环境契约、Plan、Scene 和风险级别。[默认片段](../internal/cases/fragments/external-chaos.yaml)和[完整性片段](../internal/cases/fragments/integrity.yaml)各定义 8 个步骤，对应预检、注入、两次故障状态检查、跨端业务验证、恢复、复读和清理。[持续操作片段](../internal/cases/fragments/crash-manifest.yaml)供 CONSISTENCY-015 和 DUR-META-01 使用。两者都在写端达到进度门槛后触发受管客户端强杀，随后双端复核[卷外清单](scenario-design/metadata/crash-consistency.md)。[CONSISTENCY-016](../internal/cases/definitions/fault/tc-fault-consistency-016.yaml) 单独定义 11 个步骤，要求新写端上传旧进程退出后留下的全部暂存块。017 在第一轮重放取得进展后再次强杀专用写端。DUR-META-02 在单个 MDS 强杀期间继续同步八次变更。工作负载失败后仍尝试恢复故障。016 和 017 开始写入后如发生失败，会保留现场供复核，清理需显式恢复。`fault.json` 中的 `Events` 按步骤 ID 关联证据，`Checks` 记录判定，缺少必需检查时不能通过。

修改源文件后重新构建 Runner。使用 `cases validate --file` 可以离线校验草稿，草稿不会注册为可执行故障。普通 `cases audit` 和发布覆盖统计的范围仍是普通执行目录。

## 离线查看

在项目根目录执行。清单查询不需要外部仓库。计划校验需要 Git、Python 3、安装了工具依赖的 Python 环境和工具源码。适配器核对[依赖锁](../configs/dependencies.yaml) 中的工具提交、受版本管理的配置和脚本、协议 v2 及目标映射，并执行 `validate` 和 `dry-run`。这一步不登录集群。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" cases list --category fault
"$runner" cases show TC-FAULT-EXTERNAL-CHAOS-001 --format yaml
"$runner" cases validate --file internal/cases/definitions/fault/remote_cache_cache1_io_recovery.yaml
"$runner" fault list
export DINGOFS_CHAOS_TOOL_PATH="$(realpath ../dingofs-chaos-tool)"
env79=configs/environments/dedicated/79-dingostore.yaml
suite=configs/specials/fault/suites/native.yaml
"$runner" fault list --suite "$suite" --category network
"$runner" fault plan --environment "$env79" --suite "$suite" --run-level regression
"$runner" fault plan --environment "$env79"
"$runner" fault plan --environment "$env79" --case TC-FAULT-EXTERNAL-CHAOS-014
```

可用 `--chaos-tool-path DIR` 覆盖环境变量。以下 6 项沿用参考项目的 ID 和 Plan/Scene，采用统一的 Go 跨端业务检查。[外部故障清单](generated/external-chaos-inventory.csv)还收录了数据完整性用例及持续元数据变更用例。84 条历史用例的执行方式见下文。

| 用例 ID 后缀 | 目标 | 写端 / 读端 | 额外检查 |
|---|---|---|---|
| 001 | 停止并恢复 cache1 | 79 / 98 | 按成员 ID、端点和在线状态确认 3 → 2 → 3 |
| 003 | 单向延迟 20 ms | 79 / 98 | 79 到 10.225.10.124，确认故障窗口内业务完成 |
| 004 | 单向丢包 5% | 79 / 98 | 同一链路，恢复后确认三成员在线 |
| 014 | 单 MDS SIGKILL | 98 / 36 | 无缓存，恢复后复查服务 |
| 015 | 单 Coordinator SIGKILL | 98 / 36 | 无缓存，恢复后复查服务 |
| 016 | 单 Store SIGKILL | 98 / 36 | 无缓存，恢复后复查服务 |

### 001 缓存启动参数

固定版本的 chaos-tool 使用 `--daemonize=true` 和等号形式的启动参数。Go 适配器核对脚本 SHA-256 后原样复制到临时 Catalog，供注入失败回滚与独立恢复使用。

在项目根目录执行以下测试可使用外部脚本验证恢复命令及重复恢复。测试使用模拟进程和模拟 SSH 调用，不连接集群。

```bash
DINGOFS_CHAOS_TOOL_PATH="$(realpath ../dingofs-chaos-tool)" go test ./internal/fault/external -run TestFaultCacheRecoveryCommand -v
```

### 网络故障与恢复

env79 的 chaosd v1.5.0 按原始时间单位处理延迟。临时清单仅将核对过地址的 `chaos_agent_1` 的时间倍率设为 1，避免 20 ms 被放大成 20 s。工具在注入后校验失败时可能已撤销延迟、未写入 UID，仍留下分类规则。恢复时先核对脚本摘要，再用本次执行 UUID 查询同一主机上的 chaosd 记录。仅在 UUID、network 类型、动作和状态均匹配时执行对应恢复及残留检查。005 解除分区后还会核对本次 UUID 对应的 OUTPUT 链和 ipset。仅当该链已无跳转引用、仅含本次设备和集合的一条 DROP 规则、集合也没有其他引用时才清理。发现额外引用时阻断并保留恢复标记。原始工具配置不变。

### 完整故障目录

[all.yaml](../configs/specials/fault/suites/all.yaml) 包含 30 条原生用例和 84 条历史用例。无筛选条件的 `fault list` 展示全部，`fault plan` 默认只校验原六条。用以下命令离线校验适用于当前环境的计划，或按 ID 查看双缓存用例。

### 按环境选择用例

[逐条适用性表](generated/fault-applicability.csv)列出全部用例的归属、依赖、两套配置的筛选结果和静态限制。Jenkins 默认使用 [79-dingostore](../configs/environments/dedicated/79-dingostore.yaml)。[40-tikv-plan](../configs/environments/dedicated/40-tikv-plan.yaml) 仅供离线筛选，没有真实目标、凭据或执行状态。

| 归属 | 数量 | 筛选规则 |
| --- | ---: | --- |
| DingoStore 专属 | 34 | 需要 DingoStore 后端及对应能力。包括 Coordinator、Store、MDS 重启及已绑定的 MDS 网络目标 |
| TiKV 专属 | 4 | 需要 TiKV 进程或端口故障能力。01、02 可列入离线计划，03、05 仍禁止实跑 |
| 通用 | 61 | 两种后端复用同一用例。环境需显式声明客户端、缓存、网络或 S3 等对应能力 |
| 指定集群 | 15 | 7 条辅助 MDS 地址故障仅适用于 env79。8 条缓存用例依赖原项目指定的 env40 DingoStore 或 env79 |

DingoStore 全量计划收录 110 条，其中 108 条待预检、2 条受限。`tools/env79_campaign.py` 沿用原批次，排除新增的五条高风险崩溃一致性用例。TiKV 示例配置只声明两项 TiKV 能力，未核验的通用能力默认关闭。两种环境互相排除对方的专属场景。不适用项只在 `fault matrix` 中展示，不计入执行、失败或受限数。混合选择保留适用项，若全部不适用则停止并提示原因。

```bash
# 只读取环境和用例定义，无需连接集群
"$runner" fault matrix
tikv=configs/environments/dedicated/40-tikv-plan.yaml
"$runner" fault list --environment "$tikv"
"$runner" fault plan --environment "$tikv" --suite configs/specials/fault/suites/all.yaml
python3 tools/fault_applicability.py --runner "$runner"
```

新增离线环境时，在 `configs/environments/dedicated/` 新建 YAML，指定独立的 `id`、后端 `contract`、`plan_only: true` 和已核验的 `capabilities`。可用能力与逐条归属见[筛选规则](../internal/fault/external/applicability.yaml)。每个用例只能出现一次。遗漏、重复、未知能力或跨后端声明会阻止规划。用例中的原始环境契约继续用于核对历史来源和执行证据。套件的 `environment: any` 允许跨环境选例，指定具体 ID 时只能用于该环境。

`fault matrix` 和 `fault plan` 缺省选择 DingoStore。Jenkins 脚本通过 `FAULT_ENVIRONMENT` 选择配置文件名（去掉 .yaml），例如 `FAULT_ENVIRONMENT=40-tikv-plan` 配合 `PLAN`。恢复续跑需匹配原构建的环境和版本。离线环境拒绝预检、故障注入及恢复。当前仅 env79 接入真实驱动，真实操作仍须显式指定环境并通过原有目标、卷、锁、租约和恢复检查。其他部署接入真实执行前须单独核验这些绑定。历史 Python 工程扫描整个 fault 目录时可能选入没有环境限制的用例，Go 不会自动将这类用例认定为通用。

### 对照历史用例

```bash
export DINGOFS_FAULT_REFERENCE_PATH=../auto/dingofs-integration-test
all=configs/specials/fault/suites/all.yaml
"$runner" fault plan --environment "$env79" --suite "$all"
"$runner" cases show TC-FAULT-EXTERNAL-CHAOS-002 --format yaml
legacy=$(mktemp -d)
git -C "$DINGOFS_FAULT_REFERENCE_PATH" --no-replace-objects archive 0b6204d87de15086e92bc9e9309d4f609ba04abd testcases/fault_test_cases | tar -xf - -C "$legacy"
python3 -B tools/sync_fault_cases.py --legacy "$legacy" --chaos-tool "$DINGOFS_CHAOS_TOOL_PATH"
```

84 个参考 YAML 保留步骤顺序、逐步检查、来源摘要、配置名称及所有 Plan/Scene 组合。生成脚本默认比对内容，复核变更后用 `--write` 同步。仅选中历史用例时需要参考工程及其 Python 依赖。Go 从本地 Git 仓库提取固定提交 `0b6204d87de15086e92bc9e9309d4f609ba04abd` 的临时快照，无需切换分支。Python 校验源文件 SHA-256、原始参数、验证规则、操作序列和场景引用。执行时由原项目的 FaultTestExecutor 处理原有业务、预期错误和清理，Go 持有集群锁，使用独立挂载目录和同一份执行状态。仅当执行器返回 PASS、所有声明的步骤依次成功、清理和恢复均确认时才判通过。KNOWN_BUG、跳过、步骤缺失和清理失败均不能通过。

新增用例执行时均要求 `--allow-external-fault` 和 `--allow-high-risk`。先查看计划中的 `Blocked`。env79 保留整机重启 `TC-FAULT-DUR-NODE-01` 和 S3 域名解析故障 `TC-FAULT-BACKEND-FAULT-03` 两项限制。整机重启在 Go 入口和参考执行器内均被阻止。Jenkins 单独列出受限项，直接用 Runner 执行含受限项的套件会在预检或实跑前阻断整批。空白限制字段仅代表通过静态校验，仍需对应的故障窗口及现场预检。双缓存恢复按相反顺序核对各场景的执行归属。缺少资源清理证据时保留 pending 标记。

S3 场景按配置选择 env79 已有隔离卷。运行前在三个 MDS 上核对卷 ID、端点和桶，不创建新卷。代理卷使用 `10.225.10.248:18084`，管理接口只在持锁期间经 SSH 转发至本机回环端口 18085，要求上游为 `http://10.220.32.18:9198` 且注入前无活动规则。仅 DNS 场景使用专用域名。错误凭据和不存在的桶各使用独立卷。凭据保留在存储端。

### 串行执行与续跑

在仓库根目录按下文设置 SSH、外部工具及参考工程路径并编译 Runner。用 `python3 tools/env79_campaign.py --since "$START"` 汇总本次窗口，START 为含时区的 ISO 8601 时间。报告保存在 `output/fault/env79-campaign.md`。指定 `--execute --until "$END"` 后才会依次执行未通过或尚未执行的用例。可重复指定 `--case ID` 限定范围。每次重新启动都会核对完整清单、环境和存储信息，跳过最新实跑已通过且完成清理的用例。

脚本在结束时间前 45 分钟停止派发。创建 `output/fault/env79.stop` 可让队列在当前用例清理完成后暂停。若发现未恢复记录、待核对标记或缺少本次执行日志会停止，核实归属和恢复状态后再续跑。请勿直接移除待恢复标记。

### env79 专项参数和复测差异

- 跑全目录时，计划检查会拒绝整机重启。禁止把 `all.yaml` 用作直接实跑清单。串行工具只允许已核对的用例 ID。其默认行为是跳过已通过项，需要复核时可另加 `--repeat ID`，重复项必须在选定范围内。
- MDS、Coordinator、Store 实例滚动场景通过 chaos-tool 的 `run` 启动。执行前做计划校验、试运行和 9 个服务实例状态核对，结束后要求选中场景的全部 3 步成功、工作负载通过且实例恢复。运行记录写到临时工作区，不写入外部项目。
- 辅助地址用例的挂载点、客户端和 TCP 连接按本轮目录、PID、源和目标地址及端口核对。06 的临时服务端口使用 22598。07 的 7 轮业务最长 360 秒，独立自动恢复定时器设置为 420 秒，保留原采样和主动恢复。
- 缓存负载分布 002、005 在 .98 原盘空间低于 10% 时只为 test_v52 的 cache2 使用同机独立临时缓存目录。保留原成员 ID 和空间阈值，结束后核查原目录，再清理临时目录。
- 只有本地 Stage 临时路径丢失 002、003 的专项复测支持 `DINGOFS_FAULT_STAGE_RETRY_1S=1`。它把临时客户端的上传重试间隔改为 1 秒。未设置时使用客户端默认值，报告按次标识差异。
- 针对 Coordinator 切换时元数据请求约 40 秒后才返回的现场现象，EXTERNAL-CHAOS-011 可通过 `DINGOFS_FAULT_RPC_60S=1` 对照测试 60 秒客户端元数据 RPC 超时。只改变隔离客户端参数，另行记录默认 10 秒配置下的异常。
- 对旧 S3 重试参数，通过现场客户端帮助信息核对支持的名称后映射到 put/get，保留重试次数和用例检查。新版客户端使用内置退避，记录在 `reference-steps.jsonl`。

## 选测、预检和无故障基线

[专项套件索引](../configs/specials/README.md)列出各套件的准确范围。原六条用例保留在 [native.yaml](../configs/specials/fault/suites/native.yaml)。需要按主题选测时，将 `--suite` 指向同目录的 `cache.yaml`、`mds.yaml`、`network.yaml`、`coordinator.yaml`、`store.yaml` 或 `s3.yaml`。例如下列两条命令分别查看 MDS 套件和全部回归用例。

```bash
"$runner" fault list --suite configs/specials/fault/suites/mds.yaml
"$runner" fault list --suite configs/specials/fault/suites/regression.yaml
```

每个套件按 `cases` 的声明顺序串行执行。先校验全部引用，再取 `--case`、`--category` 和 `--run-level` 的交集。`--case` 可重复指定不同 ID。原六条的类别可使用 `cache`、`network`、`mds`、`coordinator`、`store`。其中前三条用例属于 `regression`，后三条属于 `nightly`。未知或重复 ID、显式 ID 被过滤、空选集及 YAML 未知字段均报错。Suite 不包含授权选项。

Go 客户端和 chaos-tool 可共用原项目的 SSH 密钥路径。Go 端默认使用系统 SSH 配置。若主机指纹保存在独立文件中，设置 `DINGOFS_SSH_KNOWN_HOSTS_FILE` 为该文件的绝对路径，Go 端会严格核对。不要将私钥或 S3 凭据写入仓库。

```bash
export DINGOFS_SSH_IDENTITY_FILE="$HOME/.ssh/rocky_70"
# 已在本机保存专用主机指纹时启用，其他控制机仍可使用默认 known_hosts。
if [ -f "$PWD/configs/environments/credentials/env79/known_hosts" ]; then
  export DINGOFS_SSH_KNOWN_HOSTS_FILE="$PWD/configs/environments/credentials/env79/known_hosts"
fi
"$runner" fault status --environment "$env79"
"$runner" fault precheck --environment "$env79" --suite "$suite"
"$runner" fault baseline --environment "$env79"
```

- `status` 读取工具共享目录、各配置子目录以及 Go 运行目录的执行记录，列出未恢复项和 pending 日志。`ExecutionState` 是本次配置用于保存和恢复执行的目录。它不发起恢复，也不刷新租约。
- `precheck` 持有站点独占锁和专项锁，检查遗留状态、三台机器的 SSH、dingo、客户端程序和配置、FUSE 权限。通过 36 查询每个 MDS 的在线列表、卷 ID 和存储绑定。选中缓存或网络用例时，核对缓存组原三成员的身份、端点、状态和权重。对静态目标调用工具预检。034 的目标成员在执行时创建，先列在 `Deferred` 中。实际执行时，必须用刚创建的独立成员 UUID 通过 `chaos_precheck`，再对同一 UUID 注入 SIGSTOP。预检命令不挂载或注入。`ChaosReady` 仅表示工具预检成功，整体以命令退出码为准。
- `minio.s3` 中的端点和桶必须与卷实际绑定一致。客户端使用 MDS 为已有卷保存的凭据，不建卷、不修改凭据。三台机器都用 curl 对桶发起无凭据 HEAD 请求，HTTP 401 或 403 表示服务可达，写权限由基线验证。仅接受北京 MinIO 对应的卷名和端点，连接失败时不回退。
- `baseline` 持有同一把锁并核对环境，在 79 和 98 上创建独立挂载，执行同步写入、跨端摘要校验、截断、改名、复读和清理。它会写入本次独有的测试数据，不调用注入和恢复操作，结果单独记为 `env79-baseline`。

### 双缓存、网络分区和独立缓存暂停

002 依次停止 cache1、cache2，仅保留 cache3 做跨端一致性验证，按 cache2、cache1 的顺序恢复。005 检查单向分区期间的元数据请求和恢复后的读写。034 暂停测试专用的单成员缓存组，原用例为降级直读保留 315 秒保护时间。可用以下命令离线查看三条计划。

```bash
"$runner" fault plan --environment "$env79" --suite "$all"   --case TC-FAULT-EXTERNAL-CHAOS-002 --case TC-FAULT-EXTERNAL-CHAOS-005   --case TC-FAULT-EXTERNAL-CHAOS-034
```

每个运行在不同主机挂载到相同的 `<work_root>/<run-id>/mount` 路径，便于读端按源客户端路径复读。卷内业务数据和清理范围使用 `go-auto-fault-<run-id>` 子目录，端口有占用时停止挂载。报告目录的 `reference-steps.jsonl` 按时间记录执行进度。故障期间使用 `fault status` 核对运行归属。

## 现场条件与运行

- 仅在专用故障窗口运行。确认控制机和恢复通道在故障范围外，`rocky-main`、`dingofs-minio-bj-79-auto`、`test_v52` 和三个节点均无其他业务占用。缓存和网络测试要求三成员预先在线。工具中的旧目标名 `metadata_host_40` 在此环境指向 79。
- 控制机需能以 `rocky` 免交互 SSH 到 `10.220.70.79/98/36`，三端均需有 curl 和可用的 FUSE 设备。
- 节点使用现有卷和远端基础配置，Runner 在 `/home/rocky/go-auto/fault` 下创建本次专属挂载，不操作已有挂载。各节点的固定端口为 11079、11098、11036。当前受控驱动只接受一个 MDS 发现地址，两个客户端都从写端所在节点的内网 MDS 发现服务。三条内网地址均与外部工具核对。
- 所有控制任务应使用同一控制机和同一个 chaos-tool 检出目录，共用原项目的集群锁文件。锁文件已存在时允许工具仓库只读。所有 Go 任务应共用同一份环境文件和运行目录。执行前检查工具默认目录、各故障配置子目录及 Go 运行目录的遗留记录。执行必须显式提供 `--case` 或 `--suite`。先核对整批授权和预检结果，整批持锁。每次只注入一条用例，任何失败都阻止后续用例。

**下列命令会在现场注入故障。** 缓存和网络用例需要 `--allow-external-fault`，三个单实例中断用例还需要 `--allow-high-risk`。

```bash
"$runner" fault run --environment "$env79" --case TC-FAULT-EXTERNAL-CHAOS-001 --allow-external-fault
"$runner" fault run --environment "$env79" --suite "$suite" --run-level regression --allow-external-fault
"$runner" fault run --environment "$env79" --case TC-FAULT-EXTERNAL-CHAOS-014 --allow-external-fault --allow-high-risk
```

## 判定与恢复

以下流程适用于六条 Go 用例。注入前写入并同步 4 MiB 基准文件，读端核对长度和 SHA-256。注入后先确认实际状态为 `active`，再写入并同步 1 MiB 文件，截断到 256 KiB，改名并检查旧名消失，每步由读端核对内容。业务完成后再次确认故障仍生效。恢复时用相同 owner run ID 和 execution ID 调用 `recover` 并重新预检。恢复后复读基准和改名文件，再做一次新文件跨端读写。任何阶段失败都不会判通过。网络场景检查工具状态和窗口内的业务结果，不统计指定链路实际命中的数据包数。

默认在 `output/fault/<批次 ID>/` 生成 `report.html`、`report.json`、`summary.json` 和 `junit.xml`，可用 `--output` 指定父目录。HTML 按 YAML 步骤展示耗时、检查和失败原因。单条执行在同目录保存 `fault.json`，批量执行按各自的 `OwnerRunID` 分子目录保存。报告包含工具提交、计划摘要、目标、阶段时间、校验结果、缓存快照和双端操作记录。同目录的 `*-resources.json` 记录受控资源。缓存缩容步骤列出各次观测的在线成员数和地址，`CacheSample` 指向 `fault.json` 中对应的快照，编号从 1 开始。

`chaos.runtime` 相对环境文件解析，默认指向本项目 `.runtime/fault/cluster_10_220_70_79`。执行状态和租约由 chaos-tool 写入其中的 `executions/` 子目录，和 `--output` 指定的报告目录分开。工具仓库的 `var/executions/cluster_10_220_70_79` 及其子目录用 `list-executions` 只读检查。任一目录有未恢复或无法确认的记录，或任一侧有 pending 标记，都会阻止执行。旧版省略 `runtime` 的配置仍使用工具仓库保存状态，需要写权限。

业务失败或收到中断时仍会尝试恢复。注入响应丢失时只按本次 owner、运行 ID、场景查找唯一执行记录，禁止重注入。恢复或资源清理未确认时，Go 入口保留运行目录下的 `cluster_10_220_70_79_external_chaos.lock.pending` 并阻止下一次执行。旧 Python 入口不会检查 Go 运行目录。中断后应同时暂停旧入口，保留运行目录、原报告和环境配置，直至恢复完成。

中断后先确认原进程已退出。在 `status` 中核对 `PendingCase` 和 `OwnerRunID`，批量执行时使用出错子目录的 ID。下面的恢复示例需先将 `owner_run_id` 设置为原运行 ID，高风险场景另加 `--allow-high-risk`。

```bash
"$runner" fault status --environment "$env79"
"$runner" fault recover --environment "$env79" --case TC-FAULT-EXTERNAL-CHAOS-001 \
  --run-id "$owner_run_id" --allow-external-fault
```

恢复命令持有集群锁，核对 pending 日志、卷和存储、工具版本、计划与用例摘要。只处理匹配本次 owner、运行 ID 和场景的唯一执行，并核对已有 execution ID。恢复后重新预检并按需复核缓存成员，写入 `recovery.json`。原始测试结果保持不变。若缺少客户端清理成功的记录，仍保留 pending 标记。由维护者核对资源日志、挂载及进程归属后处理，禁止删除集群锁或清空历史记录。

## 先按影响范围分流

| 场景 | 用例及环境归属 | 判断依据 |
|---|---|---|
| ENOENT、权限拒绝、并发冲突、错误参数 | 现有功能用例 | 验证返回值及失败后状态，没有改变外部服务 |
| 已有用例偶发 EIO、无结论、断言失败 | 原用例保留失败，按原配置复现 | 这是历史结果。另建注入对照实验时保留独立 ID 和报告，不用注入解释未经证实的生产路径异常 |
| 本次创建的客户端崩溃、隔离成员重启、专属磁盘夹具 | 保留现有授权、独占、清理和报告规则 | 仅在框架能证明目标所有权、影响范围和恢复状态时适用。无法证明则阻断并评审是否转入专用环境 |
| MDS 或元数据后端、共享缓存服务、跨机网络、主机、磁盘及对象存储故障 | 独立故障用例和专用环境，动作交给外部工具 | 影响范围超出本次拥有的进程和目录。即使只影响一个服务实例，也要隔离所有依赖它的工作负载 |
| 错误凭据或不存在的桶 | 独立故障用例及专用文件系统配置 | 只改变故障测试资源的配置，保留与正常配置的对照，无须制造一次注入 |

本次审计的 192 条基线用例中按注册的 `process_fault` 标记有 12 条，展开为 21 个来源项。[进程故障专项](../configs/runs/fault/worker-process-fault.yaml)选中其中 7 项，另外有成员管理 4 项、联合写回恢复 2 项和仅观察 8 项。批次授权标志可能同时覆盖批次内的普通用例。迁移时逐项对账，不能仅用 Suite 名称筛选或直接删减全量分母。磁盘夹具单独核算。

## 三个隔离边界

1. **环境独立。** 故障集群有独立资产清单、环境锁、元数据后端、文件系统、对象存储测试范围、客户端和缓存资源。以实际故障影响范围复核服务实例、物理主机、网络链路、存储端点和恢复通道。禁止把日常环境改名后当故障环境。固定文件系统下动态创建缓存组只能隔离组内操作，无法隔离主机网络、共享 MDS 或存储端点。控制机和恢复通道必须在故障影响范围外。
2. **用例独立。** 使用独立目录、唯一 ID、单独的注册清单、执行入口和报告分母。故障用例声明业务目标、环境契约、目标角色、故障引用、触发条件、业务检查和恢复检查。可复用 Go 工程的数据生成、读写、摘要比对、挂载身份校验与报告逻辑。普通用例不接收可选注入参数。独立清单避免 `full.yaml` 的 `require_all_cases` 把外部故障卷入常规回归。Feature 只用于查找相关功能，不能授予故障权限。
3. **工具独立。** 由单独检出并固定版本的 dingofs-chaos-tool 管理 Catalog、Plan、Scene、注入、状态、租约和恢复。Go 适配器通过 CLI 和结构化返回值通信，保留工具版本、计划摘要、目标角色、owner run ID 和 execution ID。用例不内嵌主机命令或凭据。工具状态目录跨运行持久化，同一故障域首期串行，原项目与新入口共用互斥约束。

## 运行与验收

| 阶段 | 必须拿到的证据 | 未满足时 |
|---|---|---|
| 离线选测 | 指定环境契约、用例约束、工具版本、Plan 与 Scene、实际目标与故障域相符 | 整项阻断，不自动切换到 40 或 16。目录名和 Scene 名均不能替代目标校验 |
| 现场预检 | 显式授权、环境锁、无遗留执行、工具 precheck、健康基线、可用恢复通道及业务对照操作 | 不注入，记录阻塞原因 |
| 注入与业务交叠 | 注入意图先落盘，记录 execution ID 并续租。用工具状态和业务侧观测双重证明故障窗口命中，与操作时间线关联 | 未击中窗口时记无结论。响应丢失时查原运行状态，禁止盲目重注入 |
| 恢复 | 即使断言失败也执行恢复。按原 owner 和 execution ID 核对故障已解除，确认成员、服务健康和数据路径恢复 | 状态不明时隔离故障域、停止后续执行。中断后先只读检查，确认旧运行退出及归属后再显式恢复 |
| 验收 | 独立记录业务结果、故障有效性、恢复状态。恢复后用独立读取验证已确认数据和命名空间 | 业务反例保留失败，注入成功或恢复成功都不能单独判通过。清理未证实不得放行 |

对 D30 这类确认边界场景，先记录请求 ID、应用返回、服务端提交证据和故障时刻。仅证明 MDS 曾经退出，无法证明故障发生在提交与响应之间。没有精确触发证据时保留观察结论。

## 后续现场验收与扩展计划

| 顺序 | 原用例 ID | 专项验收重点 |
|---|---|---|
| 1 | TC-FAULT-EXTERNAL-CHAOS-001 | 2026-12-21 在 env79 复测通过。在专用三成员缓存组内从三成员变为两成员再恢复。先跑无故障对照，验证故障生效、跨端读写、成员重入、摘要和资源释放 |
| 2 | TC-FAULT-CACHE-FAULT-03 | 复用同一故障能力，增加持续读与等长新版本发布。各阶段均有有效读取，内容只能是完整旧版或新版，看到新版后不能回退 |
| 3 | TC-FAULT-DUR-DIR-01-EXT | 文件同步和父目录同步已确认后，验证单 MDS 故障恢复后的创建、改名与删除。旧模板绑定原主机，先在外部工具中复核专用目标 |
| 4 | TC-FAULT-EXTERNAL-CHAOS-017 | 专用 S3 代理下验证 PUT SlowDown 的错误传播、跨端复读与重挂结果。与已有写回 EIO 失败分开报告 |

缓存组可在**同一故障用例**的多个客户端间共享，禁止与普通全量或另一条故障用例共用观测窗口。验证用量还需记录成员身份、基线、增量及其他流量。故障切换期间成员集合变化，按成员和阶段分别比对。没有可靠归因时不得凭集群总量判定。

首次在线验收需同时覆盖正常完成、业务失败仍能恢复、控制端中断可追踪、恢复未确认能阻断下一条。单独报告故障专项耗时及故障窗口命中率。正常功能补测后的 400 项全量按新矩阵单独计时，与原 335 项对照时分开列出新增场景。

## 原项目资产核对

基于本地 Go 定义、dingofs-integration-test 的 `0b6204d` 和 dingofs-chaos-tool 的 `3b62fc2`。参考前者的 `testcases/fault_test_cases/external_chaos/`、`src/fault_test/chaos_client.py` 和 `docs/chaos/`。以下 CSV 仅统计 external_chaos。完整用例目录另含缓存集群 5 条、客户端缓存 4 条、一致性 14 条、持久性 2 条、独立缓存组 4 条和 MDS 控制面 2 条。

- 共 78 条，含 DingoStore 元数据 22、S3 33、MDS 控制面 7、缓存 5、TiKV 4、客户端网络 3、本地磁盘 3、主机 1。
- 环境契约分别为 dingostore_external_chaos_v1 共 67 条、env79_mds_alias_v1 共 7 条、tikv_external_chaos_v1 共 4 条。部分用例另有限定环境，不能仅按契约数量判断可执行范围。
- 76 条直接引用 23 个 Plan 文件中的 56 个不同 Plan 与 Scene 组合，另 2 条为 S3 配置异常。3 条明确仅手工且禁用真实执行。清单空白字段表示原用例未声明，不推定许可。静态匹配未验证现场能力、实际目标、风险审批或故障效果。

使用前文生成的 `$legacy` 快照，在 Go 工程根目录复核。脚本只读取用例及引用的计划文件，不读取集群凭据，不调用外部工具。默认比对快照，确认原项目变更后追加 `--write` 刷新。普通质量检查不依赖这两个外部仓库。

```bash
python3 tools/audit_external_chaos.py \
  --legacy "$legacy" \
  --chaos-tool ../dingofs-chaos-tool
```


## 与普通回归互斥

`fault precheck`、`baseline`、`run` 和 `recover` 先申请 node36 的 `cluster79` 站点独占锁，再使用 chaos-tool 原有的文件锁。两个 79 公共环境的普通回归都会与这些操作互斥。故障入口遇到占用立即退出。`fault plan`、`list` 和 `status` 不占用站点。此机制覆盖使用新版 Runner 的任务，独立调用外部工具和旧版控制器无法获得这层保护。

异常中断、失联或故障资源回收无法确认时，站点保持隔离。先用 `fault status` 查看待恢复日志，再用原用例、原故障 run ID 和所需授权执行 `fault recover`。同一站点的普通回归不能接管故障日志。无可匹配日志时，核实现场和残留资源后再按[环境锁恢复流程](environment-lock.md)处理。执行器的站点锁持有者 ID 与故障日志 ID 各有用途。
