# Suite 配置

这里的 Suite 选择测试用例、客户端组合和覆盖范围。每份 YAML 的文件头说明测试目标和运行条件。执行模式决定由谁管理资源。

- **Attached（复用已有挂载）**：用例通过环境中已经挂载的客户端执行。目录名和 YAML 模式值均为 `attached`。
- **Managed（由框架管理测试资源）**：框架按环境 Profile 创建或控制测试客户端、挂载或隔离缓存成员。目录名和 YAML 模式值均为 `managed`。

通用 Managed 场景按测试目标选取，可配对满足其资源要求的环境。按目标查[选择指南](../../docs/suite-selection.md)，按资源、权限和 Run 查[自动生成的入口索引](../../docs/generated/suite-index.md)。[历史配置与恢复方法](.archive/README.md)

开发自测与集成入口共用[已有挂载](attached/filesystem.yaml)和[同机受控客户端](managed/client/same-host.yaml)。借用挂载按角色数筛选已有用例，保留自己的权限和目录。正式跨机验收继续使用 `cross-client` 的目录与权限约束。同机套件的 `full` 仅覆盖同机客户端，发布验收仍使用 [正式全量矩阵](../runs/full.yaml)。

## 按业务模块找入口

[模块导航](../../docs/generated/module-index.html)展示 40 环境 Full 场景及其判定类别。[完整索引](../../docs/generated/module-index.md)覆盖所有正式 Suite，包括已有挂载、16 环境、历史回归子集及未加入 Full 的配置。用例只有一个业务主归属，可以参与多个套件。

```bash
./bin/dingofs-test-runner suites find --module namespace
./bin/dingofs-test-runner suites find --domain cache --format json
./bin/dingofs-test-runner suites find --case cache.remote_read
```

`suites find --domain` 查询五个业务域，`suites list --domain` 沿用物理目录和历史文件名筛选。按模块运行取默认样本。完整入口包含额外的授权场景，查询不启动进程或授予权限。

优先用 `coverage_rules` 维护共用配置的用例集合，用 `case_profiles` 维护每个用例不同的稀疏组合。通用组合放入 [topologies](../profiles/topologies/)，同名拓扑须具有相同的角色和配置。修改后按[生成流程](../../docs/dev-selftest-design/README.md#如何维护与复核)复核。

## 目录约定

Managed 入口使用 `managed/<功能域>/<验证目标>.yaml`，文件内用 Suite 名选择范围。按[功能域和路径对照](managed/README.md)查找对应文件。`attached/` 继续直接存放已有挂载配置。正式清单只扫描模式目录及其下一级目录，隐藏文件和归档目录不参与统计。

在 Managed 功能目录里，`profile_files` 和 `environment_profiles_file` 的路径从 YAML 所在目录起算，例如 `../../../profiles/clients/local.yaml`。Run 中的引用则从 Run 文件起算，例如 `../suites/managed/client/consistency.yaml`。

## 新场景放在哪里

- 按资源归属选 `attached` 或 `managed`，再按主要断言选文件。例如跨端读取是否可见归 `client/consistency.yaml`，临时缓存成员的命中和中断恢复归 `distributed-cache/integration.yaml`。
- 修改步骤和通过条件时改 [Case](../../internal/cases/README.md)。新增 Case 优先加入同覆盖范围的规则。只改参数或角色组合时改[客户端预设和拓扑](../profiles/README.md)。机器、端口、路径归[环境](../environments/README.md)。
- 常规基线用 `integration`。只有需要独立授权、生命周期、节点路由、诊断判定、超时预算或长期复用子集时才新增 Suite，并在入口旁说明理由。稳定的快速检查和历史失败子集分别用 `smoke`、`regression`。临时定位用筛选，跨领域选取和执行顺序归 [Run](../runs/README.md)。
- 修改共享矩阵时复核所有 `profiles: all` 引用方。用 [`plan diff`](../../docs/scenario-analysis.md#对比两份离线计划) 对比受影响入口。提交前运行 `go run ./cmd/dingofs-test-runner-suite-doc` 更新两份清单，`python3 tools/check_regression_quality.py` 检查清单、子集和发布范围。

## 按 Case 维护固定配对

v4 Suite 可以用 `case_profiles` 按 Case ID 列出必测的环境 Profile。[发布与一致性](managed/filesystem/publication.yaml)和[缓存一致性](managed/client/consistency.yaml)已有实例。给已有用例增加组合时，在对应列表追加名称即可。Case 的步骤和检查保持原样。

```yaml
suites:
  integration:
    case_profiles:
      data.overwrite_visibility:
        - dual.no-cache.stage-on
        - dual.local-read.stage-off
        - dual.writer-no-cache.reader-shared-remote
      data.truncate_visibility: [dual.no-cache.stage-on]
```

每个 ID 只写一次，值为非空、不重复的组合名列表。Runner 按首次出现的 Profile 排序，组内按 Case 声明顺序执行调度，保留 `profile_order`、独立会话及资源互斥规则。每对都计入严格覆盖检查。单个 Suite 只能选一种写法。多条用例共用同一组条件、按标签选择或自动扩展 `profiles: all` 时，用 `coverage_rules`。

### 核对覆盖矩阵

[core-matrix](managed/client/core-matrix.yaml) 用一条共享规则为覆盖写、截断、立即删建、改名和 fsync 各选 5 个双端组合，另加 1 个非对称覆盖写。需要两台受管客户端主机及已有 shared 组。该专项独立运行，未加入 full 或 release。只验证原用例的文件语义，缓存命中和重放有独立专项。

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner plan --summary --strict-coverage \
  --config configs/suites/managed/client/core-matrix.yaml --suite core-matrix \
  --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner suites find --case data.overwrite_visibility
python3 tools/check_regression_quality.py
```

[Case × Profile 表](../../docs/generated/case-profile-matrix.csv)按 40 环境的离线计划生成。每行一个 Case，列名为环境 Profile。单元格记录 core-matrix 和 full 的选择来源，full 再标出必测、观察或能力缺口。空白只表示两份计划均未选择。按名称汇总的计划表不能证明运行通过或实际缓存命中。

检查脚本拒绝核心配对缺失、重复和不适用。评审新增配对后用 `python3 tools/check_regression_quality.py --write-case-matrix` 刷新表格。正式 Suite 改动后先用 `go run -buildvcs=false ./cmd/dingofs-test-runner-suite-doc` 重建索引。迁移配置会改变输入摘要，历史失败复测及续跑请保留原配置和原 Runner。

## 按 Profile 生成任务

新增普通功能用例时，先用 `cases validate --file` 校验 Case，再把用例 ID 放进目标 Profile 对应的规则。[两份 YAML 的完整示例](../../examples/step-preview/README.md)

正式 Suite 使用 `version: 4`。在 `coverage_rules` 中，每条覆盖规则把一组环境组合和一组用例配在一起。先看 `profiles` 了解使用的客户端组合或磁盘布局，再看 `cases` 了解跑什么。Run 的 `selections` 负责选择 Suite 入口，见[冒烟清单](../runs/smoke.yaml)。

下面节选[缓存联测](managed/distributed-cache/integration.yaml)的 `integration`。前两条用例在写时填充模式运行，第三条只在读时填充模式运行。

```yaml
suites:
  integration:
    coverage_rules:
      - profiles: [single.isolated-remote.fill-on-write]
        cases:
          - cache.joint_remote_fill_write_read
          - cache.joint_remote_repeated_hit
      - profiles: [single.isolated-remote.fill-on-read]
        cases: [cache.joint_remote_lazy_fill_read]
```

同一组用例要在多个环境执行时，直接在 `profiles` 中列出组合名。例如[关闭后重开](managed/client/consistency.yaml)的 `close-to-open` 只需一条规则，4 个组合乘以 7 个用例得到 28 个任务。新增用例时，优先加入覆盖范围一致的规则。

`profile_files` 引入 [configs/profiles/clients/](../profiles/clients/README.md) 下的客户端预设。角色、参数和资源绑定的方式取决于组合的适用范围。

- 在文件顶层，用 `environment_profiles` 内联一组环境组合，或用 `environment_profiles_file` 引入一份[共享矩阵](../profiles/README.md#选择环境组合)。这两种方式互斥。
- 单个 Suite 可以通过自己的 `environment_profiles_file` 选择另一份矩阵。此时 `all` 和组合名只在该矩阵内解析。例如 [client/cache.yaml](managed/client/cache.yaml) 的 `integration` 使用 11 种单端配置，`local-remote-cache` 单独选择文件顶层的分层组合。
- 同一文件内各 Suite 继承顶层 `run`。可在单个 Suite 的 `run` 中覆盖 `timeout`、`jobs` 或 `group_jobs`。例如 [filesystem/basic-operations.yaml](managed/filesystem/basic-operations.yaml) 的基础功能测试限时 180 分钟，工具测试限时 10 分钟。
- 指定 Suite 时，加载器检查文件中的引用，只为所选批次绑定环境资源。`--case`、`--tag` 和 Profile 筛选可以跳过无关批次的资源。`validate --config` 校验整份文件，需要满足全部入口的资源要求。指定 Suite 预览时使用 `plan --dry-run --config … --suite … --environment …`。

同一文件中所有组合使用相同缓存资源时，可将整块声明放入顶层 [`group_defaults.resources`](../../docs/resource-usage.md#同一套件复用默认资源)。各批次仍独立申请和回收。

### 编写覆盖规则

- `profiles` 必填。这里填写 `environment_profiles` 的组合名，单个组合也写成列表。客户端参数预设名写在组合内的 `clients.<角色>.profile`。`profiles: all` 会包括以后新增的组合，适合需要自动扩展覆盖范围的用例。只验证指定模式时，直接列出名称。规则内不支持 `profiles: default`。
- `cases` 只列用例 ID。也可用 `tags`、`categories` 中的一项或两项代替 `cases`，从常规用例中筛选。故障、独立缓存联测和夜间用例应显式列出 ID。空规则、未知名称和同一 Suite 内重复的用例与组合配对都会报错。
- 组合按首次出现顺序展开，`all` 遵循矩阵声明顺序。同一组合跨规则出现时，先按规则顺序汇总用例，再拆分会话。[cache-smoke](managed/client/consistency.yaml) 按组合各写一条规则，按声明顺序运行。只有需要单独调整组合顺序时才写 `profile_order`，它必须恰好列出所有选中组合各一次。并行运行时，批次完成顺序由调度决定。
- 规则本身不触发重挂。相邻的普通用例可共享客户端，`fresh_client_session: true` 或自管客户端与独占缓存的联测会独立建批。缓存联测的 `integration` 有三条规则，分别覆盖写时填充 8 例、读时填充 1 例、写回 1 例，共 10 个独立批次。

### 迁移旧版 v4

新版 Runner 仍能读取 `run_on_profiles`、`default_profile` 和更早的 `coverage`、`baseline`。同一文件允许逐个 Suite 迁移。同一 Suite 使用 `coverage_rules` 后，须移除 Suite 层的 `run_on_profiles`、`coverage`、`cases`、`tags` 和 `categories`，保留 `run` 等调度设置。将旧 `default` 换成该矩阵中实际的组合名，将用例级覆盖单独写成规则。原来使用 `all` 的地方保留 `all`，以保持严格验收语义。

旧程序无法解析新规则。使用新配置前先[构建 Runner](../../README.md#构建与查看用例)。历史失败复测应匹配当时的程序和配置摘要，迁移前的正式配置见[历史快照](.archive/README.md)。

### 离线检查覆盖范围

单客户端集成测试有 11 种配置。基础用例覆盖所有配置。缓存路径专项根据生效的缓存、stage、远程组、fill、writeback 及 API 端口等属性匹配。例外是 `cache.remote_read` 按原覆盖策略专测远程填充 CTO。默认参考环境预测 33 个适用任务、89 个排除组合和 11 个批次。[单客户端矩阵](managed/client/cache.yaml)

`suites list --config FILE --describe` 查看环境绑定前的候选。执行以下命令可根据实际环境离线查看适用任务、排除原因以及预计挂载数。

```bash
./bin/dingofs-test-runner plan --dry-run --config configs/suites/managed/client/cache.yaml --suite integration --environment configs/environments/40-dingostore.yaml
```

跨客户端 `smoke` 在 `dual.no-cache.stage-on` 上运行 2 个用例。`integration` 在 4 套配置中运行 26 个实例，分为 4 个批次，预计 8 次初始挂载。普通用例复用同配置会话，需独立客户端生命周期的 Case 在自己的定义中声明 `fresh_client_session: true`。按单个测试点复测时，可使用 `--suite integration --case data.remount_persistence`。

## 开发自测与严格验收

默认按每个 Suite 内同一用例至少有一个可执行配置做最低覆盖检查。CI 对完整 Suite 或 Run 加 `--strict-coverage`，逐项核对适用任务。显式列出的组合都必须适用。使用 `profiles: all` 时，静态不符合缓存路径的组合保留排除记录。只有 `profiles: all` 可以声明 `required_profiles`。它对本条规则的所有用例生效，必测组合不同的用例要分开写。

```yaml
coverage_rules:
  - profiles: all
    required_profiles:
      - single.shared-remote.writeback-fill-off
      - single.shared-remote.writeback-fill-on
    cases: [cache.remote_writeback_read]
```

只有上例的两个写回配置都被选中并通过，才能满足这项目标。声明重复或不存在的配置会在加载时报错。严格模式拒绝按用例、标签、Profile 和失败报告缩小选择。单项调试仍可用普通 `--case`。

## 16 TiKV 专用入口

各 Suite 的用例实例数见[生成的覆盖清单](../../docs/generated/suite-coverage.md)。

| 模式 | Suite 文件 | 环境文件 | 在 `--suite integration` 中筛选 |
| --- | --- | --- | --- |
| Attached | [attached/filesystem.yaml](attached/filesystem.yaml) | [16-tikv.yaml](../environments/16-tikv.yaml) | `--environment-profile single-client` 选 6 项，`--environment-profile cross-client` 选 52 项 |
| Managed | [managed/cluster-specific/16-tikv.yaml](managed/cluster-specific/16-tikv.yaml) | [16-tikv.yaml](../environments/16-tikv.yaml) | `--environment-profile three-clients` 选三端验证，`--environment-profile cache-members` 选缓存成员操作 |

两种模式都保留 `smoke` 和 `integration`。直接运行用 `--config` 和 `--environment` 指定同一行的两个文件。连跑两种模式时使用 [16 TiKV 回归清单](../runs/16-tikv-regression.yaml)。筛选后的计划只代表所选范围。

### 16 集群的归类规则

16 集群优先使用 Attached。只要已有挂载、缓存节点和观测接口足以完成全部步骤并验证全部断言，就复用这些资源。只有场景需要框架按指定配置启动客户端、创建额外挂载或控制隔离缓存成员等资源时，才选用 Managed。同一场景在 16 集群全量入口中只执行一次。

2026-11-18 复核时，node16 和 node17 的客户端 bRPC `/flags` 均显示 `cache_store=disk`、`enable_cache=true`、`fill_group_cache=true`，并已绑定远程缓存组。Attached 环境登记了两个普通根挂载。以下是按当前前置条件保留在 Managed 的场景。

| Managed 专项 | 项数 | 现有环境缺少的条件 |
| --- | ---: | --- |
| 远程读 | 2 | 读端要求 `cache_store=none`。两个读端的观测接口均可用，但已有挂载启用了本地磁盘缓存。 |
| 客户端缓存 | 6 | 纯本地磁盘模式（2 项）要求不绑定远程组；本地暂存加远程缓存（2 项）要求关闭本地读缓存；无缓存和纯远程懒填充（各 1 项）要求 `cache_store=none`。 |
| 临时缓存组联测 | 8 | 联测的 `joint-fill`、`joint-lazy` 组合分别使用 `remote-fill-on-write`、`remote-fill-on-read` 预设，均要求 `cache_store=none`。 |
| 成员管理 | 8 | 需要能控制初始在线状态、按步骤启动或变更成员的隔离缓存池。例如成员列表用例先启动两个成员，再加入第三个并核对列表。 |
| 三端验证 | 3 | 多客户端可见性、权限和收敛检查需要第三个已挂载客户端；登记第三台主机还需绑定相应的客户端实例。 |
| 子目录 | 3 | 子目录可见性、嵌套映射和改名边界检查需要客户端挂载到指定子目录。 |
| 共享临时组 | 2 | 覆盖写和改名场景的两个客户端共享本批次创建的远程缓存组，均使用 `remote-fill-on-write` 预设。 |

已有挂载、缓存配置或可控资源变化后，按用例所需能力重新核对归属。缓存观测可用性和缓存路径是否符合断言应分别检查。

## 通用 Managed 专项

[client/recovery.yaml](managed/client/recovery.yaml) 的 `integration` 覆盖正常停止后的写回与恢复。同步写崩溃验证使用 `fault`，单测 fsync 加 `--case data.fsync_crash_recovery`。旧入口与新命令的对应关系见[迁移表](managed/README.md#旧入口迁移)。

[关闭重开专项](managed/client/consistency.yaml) 的 `close-to-open` 使用无缓存、本地读缓存、共享远程缓存和写回 4 种配置。写端覆盖写时读端持有旧句柄，等待 10 秒后关闭并重新打开，核对完整新版。只复测该项可加 `--case data.overwrite_reopen_visibility`，完整入口另测首次打开的六个场景。

文件工具统一使用 [filesystem/basic-operations.yaml](managed/filesystem/basic-operations.yaml)。用 `--suite tools` 共用一组客户端执行全部 3 项。单独复测用 `--tag rsync` 或 `--tag tar`。默认输出到 `output/runs/<RunID>/`，超时 10 分钟。

[distributed-cache/integration.yaml](managed/distributed-cache/integration.yaml) 的 `fault` 单独覆盖成员中断期间的单端读取和双端覆盖写。运行该专项、客户端崩溃用例以及包含成员停机步骤的 Suite 时，需确认使用专用资源并传入 `--allow-process-fault`。16 Managed 的 `integration` 包含缓存成员停机步骤。离线计划在 `process_fault_cases` 中列出涉及的用例。

`distributed-cache/member.yaml` 是纯缓存服务生命周期 Suite，覆盖成员创建、成员关系、权重、解锁、离组、删除和信号重启；它不启动文件系统客户端，必须配对测试专用 `member-tests` isolated pool。用户自建环境模板见 `examples/cache-members/environment.yaml`。

[缓存容量测试](managed/distributed-cache/capacity.yaml)按磁盘布局选择用例。复用布局时，把已注册的用例 ID 追加到下表对应规则的 `cases` 列表。新增布局时，先在[容量预设](../profiles/topologies/cache-capacity.yaml)中定义组合，再在 Suite 中引用它。

| 测试目标 | Suite | `profiles` |
| --- | --- | --- |
| 双目录，使用默认容量 | `integration` | `directories` |
| 双目录，10 KiB 和 20 KiB，容量比 1:2 | `integration` | `capacity` |
| 剩余空间阈值 10% | `privileged-integration` | `threshold-10pct` |
| 剩余空间阈值 5% | `privileged-integration` | `threshold-5pct` |

每条用例独立申请和回收一个缓存成员。只有两项水位测试需要节点本地磁盘夹具，实际执行时传入 `--allow-disk-fixture`。40 集群使用 [40 容量清单](../runs/cluster40-capacity.yaml) 和 `--environment configs/environments/40-dingostore.yaml`，由 `local-disk` 路由交给缓存节点执行。

`filesystem/basic-operations.yaml --suite integration` 覆盖 inode、基本 I/O、目录清单、链接和 xattr。`filesystem/management.yaml` 的 `integration` 选择子目录挂载及文件系统管理专项，`accounting` 单独选择 dirstat。控制类用例在测试专用文件系统中执行，需要显式传入 `--allow-filesystem-control`。当前 `dingo quota` 只接受整数 GiB，容量边界用例需要 4–8 KiB。`integration` 的严格离线计划会报告该限制，目录统计可单独使用 `accounting`。

[client/consistency.yaml](managed/client/consistency.yaml) 的 `integration` 测双端基础可见性，`multi-reader` 对比两个读端，`cache-smoke` 在四种缓存组合上运行 12 个任务。`cache-consistency` 包含 37 个任务。加上 [client/recovery.yaml](managed/client/recovery.yaml) 的 `integration` 即为[缓存一致性完整清单](../runs/cache-consistency.yaml)的 40 个任务。日常运行范围见 [regular.yaml](../runs/regular.yaml)。

同名 Case 在不同 Profile、客户端拓扑或一致性契约下属于不同覆盖，不能仅按 Case ID 去重。历史覆盖测试逐组核对迁移后的有效配置。

通用日常回归清单 `regular.yaml` 和进程故障清单 `process-fault.yaml` 在命令行接收环境参数。40 集群的日常回归示例和故障环境要求见 [Run 编排配置](../runs/README.md)。

## 直接使用 Suite 文件

目录用于分类；常规 Managed Profile 继承环境的 `environment.mode: managed`，无需逐个声明。已有 Attached 套件和混合模式 Profile 仍可显式设置 `mode`，其优先级高于环境默认。Managed 套件应配对 Managed 环境，目录名本身不强制模式。使用 `--config` 直接校验、预检或执行正式 Suite 时，须传入 `--environment`。环境需提供所选配置要求的客户端及缓存组绑定。

```bash
./bin/dingofs-test-runner validate --config configs/suites/managed/client/consistency.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner plan --config configs/suites/managed/client/consistency.yaml --environment configs/environments/40-dingostore.yaml --suite smoke
./bin/dingofs-test-runner validate --config configs/suites/attached/filesystem.yaml --environment configs/environments/16-tikv.yaml
```

`--environment` 的相对路径基于命令执行目录；`profile_files` 的相对路径基于 Suite 文件所在目录。覆盖清单生成器使用仓库内代表环境离线展开配置，仅用于文档，不提供执行时的默认环境。历史验收记录和输入快照保留原路径。

两组独立资源的试点、配置职责和配对验收入口见[资源配置与并发](../../docs/resource-concurrency.md)。六个 Managed 套件配置了最多两组并发，具体上限、隔离条件及串行对照方法见[并行调度与资源隔离](../../docs/group-parallel-execution.md#正式-managed-套件)。

## 40 集群验收账本

先构建固定程序，再离线扫描历史报告并为当前注册用例生成账本及第一批含 10～20 个 Group 的补验 Suite。

```bash
go build -buildvcs=false -o /tmp/dingofs-test-acceptance ./cmd/dingofs-test-runner
go run ./cmd/dingofs-test-runner-acceptance-ledger \
  --root . \
  --output docs/.archive/40-acceptance-ledger \
  --groups 15 \
  --program /tmp/dingofs-test-acceptance
```

生成物包含 `ledger.json`、`ledger.md`、`batch-01.yaml` 和 `provenance.json`。导出时按源 Suite 的目录边界校验共享 Profile，并将配置内嵌到批次 YAML，因此可以把批次写到仓库外。执行 `batch-01` 时必须使用 `provenance.json` 指定的 40 集群环境、共享 environment lock，并使用哈希一致的程序；任一失败后停止该批，保存报告与资源清理审计。

账本从注册目录排除带 `diagnostic` 标签的用例。复用证据要求用例 ID、定义版本一致且报告携带原始定义摘要。有契约摘要时按执行契约匹配。迁移前缺少契约摘要的旧报告，仅当旧 YAML 摘要和当前执行契约分别匹配冻结的 130 条记录中同一用例的两个摘要时可复用。行为修订号、参数、必需检查或执行要求改变后应重跑。此前已启用契约的 `io.random_sequential_pattern_matrix` 仍须提供契约摘要。

同一集群共用一份[环境清单](../environments/README.md)。`filesystem/management.yaml` 声明同机要求。需要本地进程的诊断使用[节点诊断清单](../runs/cluster40-diagnostics.yaml)。管理操作每次显式授权。CI 使用运行时生成的环境。



活动 Suite 文件按“测试对象—测试目标”命名，不在文件名中携带用例数量或 P0/P1/P2 阶段；旧文件名的对应关系见[Suite 文件名迁移](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/suite-file-naming-migration.md)。
