# Suite 配置

这里的 Suite 选择测试用例、客户端组合和覆盖范围。每份 YAML 的文件头说明测试目标和运行条件。执行模式决定由谁管理资源。

- **Attached（复用已有挂载）**：用例通过环境中已经挂载的客户端执行。目录名和 YAML 模式值均为 `attached`。
- **Managed（由框架管理测试资源）**：框架按环境 Profile 创建或控制测试客户端、挂载或隔离缓存成员。目录名和 YAML 模式值均为 `managed`。

通用 Managed 场景按测试目标选取，可配对满足其资源要求的环境。正式入口有 [9 份 Managed 配置](managed/README.md) 和 1 份 Attached 配置，见[目标索引](../../docs/suite-selection.md)。[历史配置与恢复方法](.archive/README.md)

## 按 Profile 生成任务

正式 Suite 文件使用 `version: 4`。手写 Suite 时，每条用例在 `cases` 中登记一次。验收导出遇到不同的执行顺序时，可将同一用例分列到互不重叠的组合中。每个用例在同一组合下最多出现一次。Suite 的 `run_on_profiles` 指定在哪些环境组合上运行。单条 Case 可以单独指定，省略时继承 Suite 的选择。也可使用 `tags` 或 `categories` 从已注册 Case 中筛选。

`profile_files` 引入 [configs/profiles/clients/](../profiles/clients/README.md) 下的客户端预设。角色、参数和资源绑定的方式取决于组合的适用范围。

- 在文件顶层，用 `environment_profiles` 内联一组环境组合，或用 `environment_profiles_file` 引入一份[共享矩阵](../profiles/README.md#选择环境组合)。这两种方式互斥。`default_profile` 是所在矩阵的默认组合。
- 单个 Suite 可以通过自己的 `environment_profiles_file` 选择另一份矩阵。此时 `default`、`all` 和组合名只在该矩阵内解析。例如 [client-cache.yaml](managed/client-cache.yaml) 的 `integration` 使用 11 种单端配置，`local-remote-cache` 单独选择文件顶层的分层组合。
- 同一文件内各 Suite 继承顶层 `run`。可在单个 Suite 的 `run` 中覆盖 `timeout`、`jobs` 或 `group_jobs`。例如 [filesystem.yaml](managed/filesystem.yaml) 的基础功能测试限时 180 分钟，工具测试限时 10 分钟。
- 指定 Suite 时，加载器检查文件中的引用，只为所选批次绑定环境资源。`--case`、`--tag` 和 Profile 筛选可以跳过无关批次的资源。`validate --config` 校验整份文件，需要满足全部入口的资源要求。指定 Suite 预览时使用 `plan --dry-run --config … --suite … --environment …`。

`run_on_profiles` 选择 `environment_profiles` 中的组合名。每个组合再通过 `clients.<角色>.profile` 引用客户端预设。

| 写法 | 运行范围 |
| --- | --- |
| `run_on_profiles: default` | 仅运行 `default_profile` 指定的组合。Suite 省略该字段时也使用此规则 |
| `run_on_profiles: all` | 遍历所有组合，按用例条件判断适用性 |
| `run_on_profiles: [dual.no-cache.reader-vfs-dentry-off, dual.no-cache.reader-fuse-metadata-off]` | 只在列出的组合上运行。单个组合也要写成列表，支持多行 |

使用默认组合时，在 `environment_profiles` 所在文件中声明 `default_profile`。如果只用 `all` 和名称列表，可省略 `default_profile`。同一列表中的名称必须存在且不能重复，默认按矩阵的组合声明顺序生成批次。

同一矩阵用于不同测试且顺序要求不同时，Suite 可用 `profile_order` 显式排列批次。它必须恰好列出该 Suite 及其 Case 合计选中的每个组合一次。漏写、重复、未知或未选中的组合都会导致加载失败。该字段不改变组合内的用例顺序或并发设置。[recovery.yaml](managed/recovery.yaml) 的 `fault` 保持 fdatasync 先执行，其他 Suite 仍按矩阵顺序展开。使用该配置前需[重建 Runner](../../README.md#构建与查看用例)。

下面节选跨客户端一致性测试的默认组合和用例选择部分。

```yaml
default_profile: dual.no-cache.stage-on
# 角色绑定见同一文件的 environment_profiles。
suites:
  smoke:
    run_on_profiles: default
    cases: [meta.rename_visibility, data.fsync_visibility]
  integration:
    run_on_profiles: default
    cases:
    - meta.rename_visibility
    - id: meta.negative_dentry_rename_publish
      run_on_profiles:
        - dual.no-cache.stage-on
        - dual.no-cache.reader-vfs-dentry-off
        - dual.no-cache.reader-vfs-inode-attr-off
        - dual.no-cache.reader-fuse-metadata-off
```

这个例子中，`meta.rename_visibility` 只在默认组合 `dual.no-cache.stage-on` 上运行，`meta.negative_dentry_rename_publish` 只在这四个组合下运行。也可写 `run_on_profiles: [dual.no-cache.reader-vfs-dentry-off, dual.no-cache.reader-fuse-metadata-off]`，只复测明确指定的组合。每个 Case 至少要有一个静态适用的配置。[跨客户端用例名单](managed/consistency.yaml)

旧版 v4 文件仍可读取。将顶层 `baseline` 改为 `default_profile`，将 `coverage: baseline` 或 `coverage: default` 改为 `run_on_profiles: default`，将 `coverage: all` 改为 `run_on_profiles: all`。原来的 `coverage: {specific: [a, b]}` 可直接写成 `run_on_profiles: [a, b]`。同一层不能同时声明新旧字段。跨客户端套件的默认组合已改名，筛选时请用 `--environment-profile dual.no-cache.stage-on`。

单客户端集成测试有 11 种配置。基础用例覆盖所有配置；缓存路径专项根据生效的缓存、stage、远程组、fill、writeback 及 API 端口等属性匹配。例外是 `cache.remote_read` 按原覆盖策略专测远程填充 CTO。默认参考环境预测 33 个适用任务、89 个排除组合和 11 个批次。[单客户端矩阵](managed/client-cache.yaml)

`suites list --describe` 查看环境绑定前的候选。执行以下命令可根据实际环境离线查看适用任务、排除原因以及预计挂载数。

```bash
./bin/dingofs-test-runner plan --dry-run --config configs/suites/managed/client-cache.yaml --suite integration --environment configs/environments/40-dingostore.yaml
```

跨客户端 `smoke` 在默认组合上运行 2 个用例。`integration` 在 4 套配置中运行 26 个实例，分为 4 个批次，预计 8 次初始挂载。普通用例复用同配置会话，需独立客户端生命周期的 Case 在自己的定义中声明 `fresh_client_session: true`。按单个测试点复测时，可使用 `--suite integration --case data.remount_persistence`。

## 开发自测与严格验收

默认按每个 Suite 内同一用例至少有一个可执行配置做最低覆盖检查。CI 对完整 Suite 或 Run 加 `--strict-coverage`，逐项核对适用任务。通过 `default` 或名称列表选中的组合都必须适用。Case 选择或继承 `run_on_profiles: all` 时，静态不符合缓存路径的组合保留排除记录。此时可用 `required_profiles` 列出其中必须匹配的组合。

```yaml
- id: cache.remote_writeback_read
  run_on_profiles: all
  required_profiles: [single.shared-remote.writeback-fill-off, single.shared-remote.writeback-fill-on]
```

只有上例的两个写回配置都被选中并通过，才能满足这项目标。声明重复或不存在的配置会在加载时报错。严格模式拒绝按用例、标签、Profile 和失败报告缩小选择。单项调试仍可用普通 `--case`。

## 16 TiKV 专用入口

各 Suite 的用例实例数见[生成的覆盖清单](../../docs/generated/suite-coverage.md)。

| 模式 | Suite 文件 | 环境文件 | 在 `--suite integration` 中筛选 |
| --- | --- | --- | --- |
| Attached | [attached/16-tikv.yaml](attached/16-tikv.yaml) | [16-tikv.yaml](../environments/16-tikv.yaml) | `--environment-profile single-client` 选 6 项，`--environment-profile cross-client` 选 52 项 |
| Managed | [managed/16-tikv.yaml](managed/16-tikv.yaml) | [16-tikv-managed.yaml](../environments/16-tikv-managed.yaml) | `--environment-profile three-clients` 选三端验证，`--environment-profile cache-members` 选缓存成员操作 |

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

[recovery.yaml](managed/recovery.yaml) 的 `integration` 覆盖正常停止后的写回与恢复。同步写崩溃验证使用 `fault`，单测 fsync 加 `--case data.fsync_crash_recovery`。旧入口与新命令的对应关系见[迁移表](managed/README.md#旧入口迁移)。

[关闭重开专项](managed/consistency.yaml) 的 `close-to-open` 使用无缓存、本地读缓存、共享远程缓存和写回 4 种配置。写端覆盖写时读端持有旧句柄，等待 10 秒后关闭并重新打开，核对完整新版。只复测该项可加 `--case data.overwrite_reopen_visibility`，完整入口另测首次打开的六个场景。

文件工具统一使用 [filesystem.yaml](managed/filesystem.yaml)。用 `--suite tools` 共用一组客户端执行全部 3 项。单独复测用 `--tag rsync` 或 `--tag tar`。默认输出到 `output/runs/<RunID>/`，超时 10 分钟。

[cache-integration.yaml](managed/cache-integration.yaml) 的 `fault` 单独覆盖成员中断期间的单端读取和双端覆盖写。运行该专项、客户端崩溃用例以及包含成员停机步骤的 Suite 时，需确认使用专用资源并传入 `--allow-process-fault`。16 Managed 的 `integration` 包含缓存成员停机步骤。离线计划在 `process_fault_cases` 中列出涉及的用例。

`cache-member.yaml` 是纯缓存服务生命周期 Suite，覆盖成员创建、成员关系、权重、解锁、离组、删除和信号重启；它不启动文件系统客户端，必须配对测试专用 `member-tests` isolated pool。用户自建环境模板见 `examples/cache-members/environment.yaml`。

在 node40 上使用 `--environment configs/environments/40-dingostore-capacity-local.yaml` 运行容量专项，使隔离缓存进程与磁盘夹具位于同一控制机。

`cache-capacity.yaml` 的 `integration` 验证双目录及 10240/20480 的容量比，`privileged-integration` 运行两个需要特权夹具的水位阈值。两种范围分开运行。每个缓存资源使用 `scope: case`，每条用例自行控制初始成员并回收缓存进程和目录。

`filesystem.yaml --suite integration` 覆盖 inode、基本 I/O、目录清单、链接和 xattr。`filesystem-management.yaml` 的 `integration` 选择子目录挂载及文件系统管理专项，`accounting` 单独选择 dirstat。控制类用例在测试专用文件系统中执行，需要显式传入 `--allow-filesystem-control`。当前 `dingo quota` 只接受整数 GiB，容量边界用例需要 4–8 KiB。`integration` 的严格离线计划会报告该限制，目录统计可单独使用 `accounting`。

[consistency.yaml](managed/consistency.yaml) 的 `integration` 测双端基础可见性，`multi-reader` 对比两个读端，`cache-smoke` 在四种缓存组合上运行 12 个任务。`cache-consistency` 包含 37 个任务。加上 [recovery.yaml](managed/recovery.yaml) 的 `integration` 即为[缓存一致性完整清单](../runs/cache-consistency.yaml)的 40 个任务。日常运行范围见 [regular.yaml](../runs/regular.yaml)。

同名 Case 在不同 Profile、客户端拓扑或一致性契约下属于不同覆盖，不能仅按 Case ID 去重。历史覆盖测试逐组核对迁移后的有效配置。

通用日常回归清单 `regular.yaml` 和进程故障清单 `process-fault.yaml` 在命令行接收环境参数。40 集群的日常回归示例和故障环境要求见 [Run 编排配置](../runs/README.md)。

## 直接使用 Suite 文件

目录用于分类；常规 Managed Profile 继承环境的 `environment.mode: managed`，无需逐个声明。已有 Attached 套件和混合模式 Profile 仍可显式设置 `mode`，其优先级高于环境默认。Managed 套件应配对 Managed 环境，目录名本身不强制模式。使用 `--config` 直接校验、预检或执行正式 Suite 时，须传入 `--environment`。环境需提供所选配置要求的客户端及缓存组绑定。

```bash
./bin/dingofs-test-runner validate --config configs/suites/managed/consistency.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner plan --config configs/suites/managed/consistency.yaml --environment configs/environments/40-dingostore.yaml --suite smoke
./bin/dingofs-test-runner validate --config configs/suites/attached/16-tikv.yaml --environment configs/environments/16-tikv.yaml
```

`--environment` 的相对路径基于命令执行目录；`profile_files` 的相对路径基于 Suite 文件所在目录。覆盖清单生成器使用仓库内代表环境离线展开配置，仅用于文档，不提供执行时的默认环境。历史验收记录和输入快照保留原路径。

两组独立资源的试点、配置职责和配对验收入口见[资源配置与并发](../../docs/resource-concurrency.md)。正式环境的默认并发不变。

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

环境选择见[环境入口与迁移说明](../environments/README.md)：同一集群可提供不同主机拓扑的环境文件，并使用相同环境锁 ID。`filesystem-management.yaml` 中的子目录挂载要求 `40-dingostore-same-host.yaml`；普通跨节点场景使用 `40-dingostore.yaml`。管理操作每次显式授权；CI 使用运行时生成的环境。



活动 Suite 文件按“测试对象—测试目标”命名，不在文件名中携带用例数量或 P0/P1/P2 阶段；旧文件名的对应关系见[Suite 文件名迁移](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/suite-file-naming-migration.md)。
