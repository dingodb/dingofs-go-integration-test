# Suite 分类原则

**按核心断言选目录。** 先问“出现什么结果，这个测试就应该失败？”再选择客户端数量、缓存模式和运行环境。

<!-- suite-topics:start -->
| 目录 | 测试方向 | 核心验证目标 | 典型场景与入口 |
|---|---|---|---|
| [filesystem](filesystem/) | 文件系统操作 | 文件、目录和属性操作是否符合接口约定？ | [创建、删除、改名](filesystem/namespace.yaml)、[链接与扩展属性](filesystem/file.yaml) |
| [data](data/) | 数据读写 | 读回的字节是否与预期内容一致？ | [随机读写](data/read-write.yaml)、[覆盖写](data/overwrite.yaml)、[截断与回扩](data/concurrent-io.yaml) |
| [consistency](consistency/) | 多端一致性 | 其他客户端能否在约定时限内看到正确版本？ | [跨端可见性](consistency/visibility.yaml)、[关闭重开](consistency/close-to-open.yaml)、[目录项](consistency/namespace.yaml) |
| [cache](cache/) | 缓存机制 | 缓存是否按策略命中、填充、失效或淘汰？ | [读路径](cache/read-path.yaml)、[失效](cache/invalidation.yaml)、[淘汰](cache/eviction.yaml) |
| [recovery](recovery/) | 持久化与恢复 | 重挂或故障恢复后，已承诺持久化的变更是否保留？ | [重挂载](recovery/remount.yaml)、[客户端崩溃](recovery/client-crash.yaml)、[写回重放](recovery/writeback.yaml) |
| [management](management/) | 管理功能 | 管理策略是否生效，统计结果是否准确？ | [配额](management/quota.yaml)、[目录统计](management/dirstat.yaml)、[回收站](management/trash.yaml) |
| [application](application/) | 应用兼容 | 真实应用能否完成任务并产生正确结果？ | [tar 归档恢复与 rsync 同步](application/tools.yaml) |
<!-- suite-topics:end -->

**遇到重启或崩溃场景**，先查 [recovery 与 fault 选用指南](recovery/README.md)。例如，验证同步后写端崩溃的数据完整性选 [client-crash](recovery/client-crash.yaml)，验证父目录同步后 MDS 强杀恢复的目录状态选[元数据故障专项用例](recovery/README.md#元数据持久性在哪里验证)。

**同样是启用缓存后覆盖写文件，应该放在哪个目录？**

- 写入端读回的字节不对就失败，选 `data/`。
- 另一端关闭重开后仍读到旧版本就失败，选 `consistency/`。
- 数据正确，但旧缓存没有按策略失效就失败，选 `cache/`。

只改变缓存模式时复用 Case，调整 [Profile](../profiles/README.md)。只改变本次选测范围时调整 [Run](../runs/README.md)。

[打开七类 Suite 导航](../../docs/generated/suite-topics.html) · [按目标查更多 YAML](topics.md) · [跨缓存模式的功能矩阵](../../docs/generated/cache-coverage.md) · [查全部用例和模块](../../docs/generated/module-index.md)

跨目录回归可直接选 [元数据 P0 或全量](../runs/metadata/README.md)，也可查看[六层覆盖与历史实测](../../docs/scenario-design/metadata/metadata-overview.md)。

## 查询 Suite

在仓库根目录运行以下离线查询。把 cache 换成表中任一类别即可。

```bash
R=./bin/dingofs-test-runner
"$R" suites list --topic cache
"$R" coverage matrix --scope cache --case data.overwrite_visibility
"$R" cases show cache.refresh_local_overwrite
```

- `--topic` 按整个 Suite 的主要目标筛选，保留对照用例。按环境或回归范围组织的混合入口在“全部入口”中。旧的 `suites list --domain` 仍按历史目录或别名查询。
- [多端 Profile](../profiles/topologies/dual-client.yaml) 定义本地、共享远程、分层等配置。Suite 的 `matrix` 选择适用组合。单独增加缓存模式时优先复用 Case。需要检查实际读取路径时再增加机制断言。
- [缓存完整计划](../runs/cache/all.yaml) 在 `selections` 中直接引用读写、可见性和 CTO 三个源 Suite，只选取已有组合。执行范围见[补测计划](../runs/cache/README.md)。[七类目录](topics.md)存放源 YAML，执行时指定 Suite 和环境。
- 正式 Suite 按 `<测试目标>/` 目录自动分类。`description` 用于导航，省略时显示 Suite 名。仅用于抽样或回归的入口可在 Suite 内设置 `subset: true`，保留在完整索引。更新后运行 `python3 tools/check_dev_modules.py --write` 刷新静态页面。

## 新增用例先看哪里

1. 按断言查[完整功能主题表](topics.md)。例如检查覆盖后旧缓存是否失效，选 [invalidation.yaml](cache/invalidation.yaml)。检查另一端读到的版本，选 [visibility.yaml](consistency/visibility.yaml) 的 `cross-client-visibility`。
2. 在选中的 Suite 维护 `matrix` 或 `case_profiles`。只换缓存方式时复用 [Profile](../profiles/README.md#选择环境组合)。只调整本次选测范围时修改 [Run](../runs/README.md)。
3. 同一批次内共用挂载的操作按顺序放在一起。不同资源权限、同机限制、崩溃诊断和已有挂载可以有独立入口。先用 `suites find --case 用例ID` 核对已有组合。

## 如何修改覆盖范围

以 [关闭重开](consistency/close-to-open.yaml) 为例，沿着下面三步就能找到一条用例的运行范围。

1. **查哪些配置适用。** 在源文件的 `matrix` 中找到 `data.close_to_open_shrink_visibility`。同一条规则列出 5 个 Profile，所以该用例有 5 个组合。
2. **查环境参数。** 从 `environment_profiles_file` 进入[客户端拓扑](../profiles/topologies/dual-client.yaml)，找到 `dual.layered-cache`，再按角色查看客户端预设。
3. **查本次跑哪些组合。** [Full](../runs/full.yaml) 在 [CTO 矩阵](consistency/cto-matrix.yaml)中按挂载和缓存配置运行该用例。[缓存补测](../runs/cache/full.yaml)另选该用例在原 5 种配置下的严格检查。可在[覆盖表](../../docs/generated/cache-coverage.md)搜索用例名。新增组合只改源 Suite，再检查 Run 的筛选范围。

## 选择挂载方式

先读[新成员上手指南](../../docs/matrix-quickstart.md)，用 `plan --summary` 看用例与配置的对应关系。每份 YAML 的文件头说明测试目标和运行条件。执行模式决定由谁管理资源。

- **Attached（复用已有挂载）**：用例通过环境中已经挂载的客户端执行。YAML 模式值为 `attached`。
- **Managed（由框架管理测试资源）**：框架按环境 Profile 创建或控制测试客户端、挂载或隔离缓存成员。YAML 模式值为 `managed`。

通用 Managed 场景按测试目标选取，可配对满足其资源要求的环境。按目标查[选择指南](../../docs/suite-selection.md)，按资源、权限和 Run 查[自动生成的入口索引](../../docs/generated/suite-index.md)。[旧入口迁移](topics.md#旧入口迁移)

开发自测与集成入口共用[已有挂载](filesystem/existing-mounts.yaml)和[同机受控客户端](../runs/selftest/)。借用挂载按角色数筛选已有用例，保留自己的权限和目录。正式跨机验收继续使用 `cross-client` 的目录与权限约束。同机套件的 `full` 仅覆盖同机客户端，发布验收仍使用 [正式全量矩阵](../runs/full.yaml)。

[逐入口职责表](../../docs/suite-responsibilities.md#逐入口职责)说明已有套件的用途、Run 引用和拆分建议。按场景 ID 对比单套件与发布回归可用 [coverage 命令](../../docs/scenario-analysis.md#核对单套件与回归计划的交集)。

## 新建一个 Suite

新文件推荐一个文件只定义一个 Suite。复制[跨模式读写示例](data/read-write.yaml)，把 `name`、`description`、`cases`、`matrix` 放在文件顶层。文件名建议与 `name` 一致。正式套件的首行注释写资源条件，`description` 写测试目的，后者会显示在 `plan --summary` 中。

`plan`、`run`、`environment inspect` 和 `environment init` 在 v4 文件中只有一个 Suite 时可省略 `--suite`。已有多入口文件继续用 `suites:`，并通过 `--suite NAME` 选取。不要在同一个文件里同时写顶层 `name` 和 `suites`。Run 清单仍显式填写 `config` 和 `suite`。

## 按业务模块找入口

[模块导航](../../docs/generated/module-index.html)展示 40 环境 Full 场景及其判定类别。[完整索引](../../docs/generated/module-index.md)覆盖所有正式 Suite，包括已有挂载、16 环境、历史回归子集及未加入 Full 的配置。用例只有一个业务主归属，可以参与多个套件。

```bash
./bin/dingofs-test-runner suites find --module namespace
./bin/dingofs-test-runner suites find --domain cache --format json
./bin/dingofs-test-runner suites find --case cache.remote_read
```

`suites find --domain` 查询五个业务域，`suites list --domain` 沿用物理目录和历史文件名筛选。按模块运行取默认样本。完整入口包含额外的授权场景，查询不启动进程或授予权限。

新套件优先用 `matrix` 维护共用配置的用例集合，用 `case_profiles` 维护每个用例不同的稀疏组合。通用组合放入 [topologies](../profiles/topologies/)，每个组合名只定义一次。修改后按[生成流程](../../docs/dev-selftest-design/README.md#如何维护与复核)复核。

## 目录约定

Suite 使用 `<功能域>/<验证目标>.yaml`。目录决定导航分类，Profile 决定挂载方式。隐藏文件和归档目录不参与统计。

在各功能目录里，`profile_files`、`environment_profiles_file` 和 `environment_profiles_files` 的路径从 YAML 所在目录起算，例如 `../../profiles/clients/local.yaml`。Run 中的引用则从 Run 文件起算，例如 `../suites/consistency/namespace.yaml`。

## 新场景放在哪里

- 按主要断言选文件，再用 Profile 表达挂载方式。例如跨端读取是否可见归 `consistency/namespace.yaml`，临时缓存成员的命中和中断恢复归 `cache/fill-policy.yaml`。
- 修改步骤和通过条件时改 [Case](../../internal/cases/README.md)。新增 Case 优先加入同覆盖范围的规则。只改参数或角色组合时改[客户端预设和拓扑](../profiles/README.md)。机器、端口、路径归[环境](../environments/README.md)。
- 常规基线用 `integration`。只有需要独立授权、生命周期、节点路由、诊断判定、超时预算或长期复用子集时才新增 Suite，并在入口旁说明理由。稳定的快速检查和历史失败子集分别用 `smoke`、`regression`。临时定位用筛选，跨领域选取和执行顺序归 [Run](../runs/README.md)。
- 修改共享矩阵时复核所有 `profiles: all` 引用方。用 [`plan diff`](../../docs/scenario-analysis.md#对比两份离线计划) 对比受影响入口。提交前运行 `go run ./cmd/dingofs-test-runner-suite-doc` 更新两份清单，`python3 tools/check_regression_quality.py` 检查清单、子集和发布范围。

## 按 Case 维护固定配对

v4 Suite 可以用 `case_profiles` 按 Case ID 列出必测的环境 Profile。[发布与一致性](filesystem/publication.yaml)和[缓存一致性](consistency/visibility.yaml)已有实例。给已有用例增加组合时，在对应列表追加名称即可。Case 的步骤和检查保持原样。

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

每个 ID 只写一次，值为非空、不重复的组合名列表。Runner 按首次出现的 Profile 排序，组内按 Case 声明顺序执行调度，保留 `profile_order`、独立会话及资源互斥规则。每对都计入严格覆盖检查。单个 Suite 只能选一种写法。多条用例共用同一组条件、按标签选择或自动扩展 `profiles: all` 时，用 `matrix`。

### 核对覆盖矩阵

[cross-client-visibility](consistency/visibility.yaml) 在 Suite 的 `cases` 中列出覆盖写、截断、立即删建、改名和 fsync，再由 `matrix` 的 `cases: all` 为每条用例选择 5 个双端组合，另加 1 个非对称覆盖写。需要两台受管客户端主机及已有 shared 组。该专项独立运行，未加入 full 或 release。只验证原用例的文件语义，缓存命中和重放有独立专项。

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner plan --summary --strict-coverage \
  --config configs/suites/consistency/visibility.yaml --suite cross-client-visibility \
  --environment configs/environments/40-dingofs.yaml
./bin/dingofs-test-runner suites find --case data.overwrite_visibility
python3 tools/check_regression_quality.py
```

[Case × Profile 表](../../docs/generated/case-profile-matrix.csv)按 40 环境的离线计划生成。每行一个 Case，列名为环境 Profile。单元格记录 cross-client-visibility 和 full 的选择来源，full 再标出必测、观察或能力缺口。空白只表示两份计划均未选择。按名称汇总的计划表不能证明运行通过或实际缓存命中。

检查脚本拒绝核心配对缺失、重复和不适用。评审新增配对后用 `python3 tools/check_regression_quality.py --write-case-matrix` 刷新表格。正式 Suite 改动后先用 `go run -buildvcs=false ./cmd/dingofs-test-runner-suite-doc` 重建索引。迁移配置会改变输入摘要，历史失败复测及续跑请保留原配置和原 Runner。

## 按 Profile 生成任务

新增普通功能用例时，先用 `cases validate --file` 校验 Case，再把用例 ID 放进目标 Profile 对应的规则。[两份 YAML 的完整示例](../../docs/case-authoring/README.md)

正式 Suite 使用 `version: 4`。在 `matrix` 中，每条覆盖规则把一组环境组合和一组用例配在一起。先看 `profiles` 了解使用的客户端组合或磁盘布局，再看 `cases` 了解跑什么。Run 的 `selections` 负责选择 Suite 入口，见[冒烟清单](../runs/smoke.yaml)。

下面用 `matrix` 表达[缓存联测](cache/fill-policy.yaml)中 `integration` 的部分组合。前两条用例在写时填充模式运行，第三条只在读时填充模式运行。

```yaml
suites:
  integration:
    matrix:
      - profiles: [single.isolated-remote.fill-on-write]
        cases:
          - cache.joint_remote_fill_write_read
          - cache.joint_remote_repeated_hit
      - profiles: [single.isolated-remote.fill-on-read]
        cases: [cache.joint_remote_lazy_fill_read]
```

同一组用例要在多个环境执行时，直接在 `profiles` 中列出组合名。例如[关闭后重开](consistency/close-to-open.yaml)的 `close-to-open` 只需一条规则，5 个组合乘以 7 个用例得到 35 个任务。新增用例时，优先加入覆盖范围一致的规则。

`profile_files` 引入 [configs/profiles/clients/](../profiles/clients/README.md) 下的客户端预设。角色、参数和资源绑定的方式取决于组合的适用范围。

- 拓扑来源三选一。用 `environment_profiles_file` 引入单个文件，用 `environment_profiles_files` 顺序引入多个文件，或用 `environment_profiles` 内联定义。见[选择环境组合](../profiles/README.md#选择环境组合)。
- 单个 Suite 可以通过自己的单文件或多文件引用选择另一份矩阵。此时 `all` 和组合名只在该矩阵内解析。例如 [read-path.yaml](cache/read-path.yaml) 通过 `profile_scope` 限定 11 种单端配置，[layered.yaml](cache/layered.yaml) 只选择一个分层组合。
- 同一文件内各 Suite 继承顶层运行配置。普通用例只选择 Profile 和 Case，框架分配执行资源。需要保持组内顺序的场景可设 `run.serial_cases: true`。[隔离与并发](../../docs/group-parallel-execution.md)
- 指定 Suite 时，加载器检查文件中的引用，只为所选批次绑定环境资源。`--case`、`--tag` 和 Profile 筛选可以跳过无关批次的资源。`validate --config` 校验整份文件，需要满足全部入口的资源要求。指定 Suite 预览时使用 `plan --dry-run --config … --suite … --environment …`。

同一文件中所有组合使用相同缓存资源时，可将整块声明放入顶层 [`group_defaults.resources`](../../docs/resource-usage.md#同一套件复用默认资源)。各批次仍独立申请和回收。

### 编写覆盖规则

- 若 Suite 已声明 `cases`，矩阵行用 `cases: all` 选中该清单，或用 ID 列表选择子集。未声明的 ID、没有被任何行选中的 ID、重复配对都会报错。见 [cross-client-visibility](consistency/visibility.yaml)。

- `profiles` 必填。这里填写 `environment_profiles` 的组合名，单个组合也写成列表。客户端参数预设名写在组合内的 `clients.<角色>.profile`。`profiles: all` 会包括以后新增的组合，适合需要自动扩展覆盖范围的用例。只验证指定模式时，直接列出名称。规则内不支持 `profiles: default`。
- 若 Suite 没有声明 `cases`，行内 `cases` 只列用例 ID。也可用 `tags`、`categories` 中的一项或两项代替 `cases`，从常规用例中筛选。故障、独立缓存联测和夜间用例应显式列出 ID。空规则、未知名称和同一 Suite 内重复的用例与组合配对都会报错。
- 组合按首次出现顺序展开，`all` 遵循矩阵声明顺序。同一组合跨规则出现时，先按规则顺序汇总用例，再拆分会话。[cache-smoke](consistency/visibility.yaml) 按组合各写一条规则，按声明顺序运行。只有需要单独调整组合顺序时才写 `profile_order`，它必须恰好列出所有选中组合各一次。并行运行时，批次完成顺序由调度决定。
- 规则本身不触发重挂。相邻的普通用例可共享客户端，`fresh_client_session: true` 或自管客户端与独占缓存的联测会独立建批。缓存联测的 `integration` 有三条规则，分别覆盖写时填充 8 例、读时填充 1 例、写回 1 例，共 10 个独立批次。

### 迁移旧版 v4

新 Runner 兼容 `coverage_rules`。迁移时可直接改键名为 `matrix`，其余行保持不变，再按需将共用 ID 提到 Suite 的 `cases` 中。同一 Suite 不可混用 `matrix`、`coverage_rules` 和 `case_profiles`。

新版 Runner 仍能读取 `run_on_profiles`、`default_profile` 和更早的 `coverage`、`baseline`。同一文件允许逐个 Suite 迁移。从旧版迁到 `matrix` 时，移除 Suite 层的 `run_on_profiles` 和 `coverage`，保留 `run` 等调度设置。显式用例清单可以留在 Suite 层。若使用 `tags` 或 `categories`，把它们放进矩阵行，去掉 Suite 层的 `cases`。将旧 `default` 换成该矩阵中实际的组合名，将用例级覆盖单独写成规则。原来使用 `all` 的地方保留 `all`，以保持严格验收语义。

旧程序无法解析新规则。使用新配置前先[构建 Runner](../../README.md#构建与查看用例)。历史失败复测应匹配当时的程序和配置摘要，旧配置可从对应版本的 Git 历史中获取。

### 离线检查覆盖范围

单客户端集成测试有 11 种配置。基础用例覆盖所有配置。缓存路径专项根据生效的缓存、stage、远程组、fill、writeback 及 API 端口等属性匹配。例外是 `cache.remote_read` 按原覆盖策略专测远程填充 CTO。默认参考环境预测 33 个适用任务、89 个排除组合和 11 个批次。[单客户端矩阵](cache/read-path.yaml)

`suites list --config FILE --describe` 查看环境绑定前的候选。执行以下命令可根据实际环境离线查看适用任务、排除原因以及预计挂载数。

```bash
./bin/dingofs-test-runner plan --dry-run --config configs/suites/cache/read-path.yaml --environment configs/environments/40-dingofs.yaml
```

跨客户端 `smoke` 在 `dual.no-cache.stage-on` 上运行 2 个用例。`integration` 在 4 套配置中运行 26 个实例，分为 4 个批次，预计 8 次初始挂载。普通用例复用同配置会话，需独立客户端生命周期的 Case 在自己的定义中声明 `fresh_client_session: true`。按单个测试点复测时，可使用 `--suite integration --case data.remount_persistence`。

## 开发自测与严格验收

默认按每个 Suite 内同一用例至少有一个可执行配置做最低覆盖检查。CI 对完整 Suite 或 Run 加 `--strict-coverage`，逐项核对适用任务。显式列出的组合都必须适用。使用 `profiles: all` 时，静态不符合缓存路径的组合保留排除记录。只有 `profiles: all` 可以声明 `required_profiles`。它对本条规则的所有用例生效，必测组合不同的用例要分开写。

```yaml
matrix:
  - profiles: all
    required_profiles:
      - single.shared-remote.writeback-fill-off
      - single.shared-remote.writeback-fill-on
    cases: [cache.remote_writeback_read]
```

只有上例的两个写回配置都被选中并通过，才能满足这项目标。声明重复或不存在的配置会在加载时报错。严格模式拒绝按用例、标签、Profile 和失败报告缩小选择。单项调试仍可用普通 `--case`。

## 16-tikv 专用入口

各 Suite 的用例实例数见[生成的覆盖清单](../../docs/generated/suite-coverage.md)。

| 模式 | Suite 文件 | 环境文件 | 在 `--suite integration` 中筛选 |
| --- | --- | --- | --- |
| Attached | [filesystem/existing-mounts.yaml](filesystem/existing-mounts.yaml) | [16-tikv.yaml](../environments/16-tikv.yaml) | `--environment-profile single-client` 选 6 项，`--environment-profile cross-client` 选 52 项 |
| Managed | [client/integration.yaml](../runs/client/integration.yaml) | [16-tikv.yaml](../environments/16-tikv.yaml) | `--environment-profile three-clients` 选三端验证，`--environment-profile cache-members` 选缓存成员操作 |

两种模式都保留 `smoke` 和 `integration`。直接运行用 `--config` 和 `--environment` 指定同一行的两个文件。连跑两种模式时使用 [16-tikv 回归清单](../runs/client/integration.yaml)。筛选后的计划只代表所选范围。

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

[recovery/writeback.yaml](recovery/writeback.yaml) 的 `integration` 覆盖正常停止后的写回与恢复。同步写崩溃验证使用 [client-crash.yaml](recovery/client-crash.yaml) 的 `fault`，单测 fsync 加 `--case data.fsync_crash_recovery`。旧入口与新命令的对应关系见[迁移表](topics.md#旧入口迁移)。

[关闭重开专项](consistency/close-to-open.yaml) 的 `close-to-open` 使用无缓存、本地读缓存、共享远程缓存、写回和分层缓存 5 种配置。写端覆盖写时读端持有旧句柄，写端成功关闭后，读端立即关闭旧句柄并重新打开，核对完整新版。只复测该项可加 `--case data.overwrite_reopen_visibility`，完整入口另测首次打开的六个场景。

文件工具统一使用 [application/tools.yaml](application/tools.yaml)。用 `--suite tools` 共用一组客户端执行全部 3 项。单独复测用 `--tag rsync` 或 `--tag tar`。默认输出到 `output/runs/<RunID>/`，超时 10 分钟。

[cache/fallback.yaml](cache/fallback.yaml) 的 `fault` 单独覆盖成员中断期间的单端读取和双端覆盖写。运行该专项、客户端崩溃用例以及包含成员停机步骤的 Suite 时，需确认使用专用资源并传入 `--allow-process-fault`。16 Managed 的 `integration` 包含缓存成员停机步骤。离线计划在 `process_fault_cases` 中列出涉及的用例。

`cache/member.yaml` 是纯缓存服务生命周期 Suite，覆盖成员创建、成员关系、权重、解锁、离组、删除和信号重启；它不启动文件系统客户端，必须配对测试专用 `member-tests` isolated pool。用户可按[专用缓存配置说明](../environments/README.md#新环境如何配置专用缓存)生成环境模板。

[缓存容量测试](cache/capacity.yaml)按磁盘布局选择用例。复用布局时，把已注册的用例 ID 追加到下表对应规则的 `cases` 列表。新增布局时，先在[容量预设](../profiles/topologies/cache-capacity.yaml)中定义组合，再在 Suite 中引用它。

| 测试目标 | Suite | `profiles` |
| --- | --- | --- |
| 双目录，使用默认容量 | `integration` | `directories` |
| 双目录，10 KiB 和 20 KiB，容量比 1:2 | `integration` | `capacity` |
| 剩余空间阈值 10% | `privileged-integration` | `threshold-10pct` |
| 剩余空间阈值 5% | `privileged-integration` | `threshold-5pct` |

每条用例独立申请和回收一个缓存成员。只有两项水位测试需要节点本地磁盘夹具，实际执行时传入 `--allow-disk-fixture`。40 集群使用 [40 容量清单](../runs/cache/capacity.yaml) 和 `--environment configs/environments/40-dingofs.yaml`，由 `local-disk` 路由交给缓存节点执行。

`filesystem/file.yaml --suite integration` 覆盖 inode、基本 I/O、目录清单、链接和 xattr。[管理目录](management/) 按子目录、配额、目录统计、预热和回收站分文件，目录统计选择 `dirstat.yaml` 的 `accounting`。控制类用例在测试专用文件系统中执行，需要显式传入 `--allow-filesystem-control`。当前 `dingo quota` 只接受整数 GiB，容量边界用例需要 4–8 KiB。`integration` 的严格离线计划会报告该限制，目录统计可单独使用 `accounting`。

[consistency/namespace.yaml](consistency/namespace.yaml) 的 `integration` 测双端基础可见性，[multi-reader](consistency/multi-reader.yaml) 对比两个读端，[cache-smoke](consistency/visibility.yaml) 在四种缓存组合上运行 12 个任务。`cache-consistency` 包含 37 个任务。加上 [recovery/writeback.yaml](recovery/writeback.yaml) 的 `integration` 即为[缓存一致性完整清单](../runs/cache/consistency.yaml)的 40 个任务。日常运行范围见 [regular.yaml](../runs/regular.yaml)。

同名 Case 在不同 Profile、客户端拓扑或一致性契约下属于不同覆盖，不能仅按 Case ID 去重。历史覆盖测试逐组核对迁移后的有效配置。

通用日常回归清单 `regular.yaml` 和进程故障清单 `process-fault.yaml` 在命令行接收环境参数。40 集群的日常回归示例和故障环境要求见 [Run 编排配置](../runs/README.md)。

## 直接使用 Suite 文件

目录用于分类；常规 Managed Profile 继承环境的 `environment.mode: managed`，无需逐个声明。已有 Attached 套件和混合模式 Profile 仍可显式设置 `mode`，其优先级高于环境默认。Managed 套件应配对 Managed 环境，目录名本身不强制模式。使用 `--config` 直接校验、预检或执行正式 Suite 时，须传入 `--environment`。环境需提供所选配置要求的客户端及缓存组绑定。

```bash
./bin/dingofs-test-runner validate --config configs/suites/consistency/namespace.yaml --environment configs/environments/40-dingofs.yaml
./bin/dingofs-test-runner plan --config configs/suites/consistency/namespace.yaml --environment configs/environments/40-dingofs.yaml --suite smoke
./bin/dingofs-test-runner validate --config configs/suites/filesystem/existing-mounts.yaml --environment configs/environments/16-tikv.yaml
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

同一集群共用一份[环境清单](../environments/README.md)。管理类 Suite 声明同机要求。需要本地进程的诊断使用[节点诊断清单](../runs/fault/diagnostics.yaml)。管理操作每次显式授权。CI 使用运行时生成的环境。



活动 Suite 文件按“测试对象—测试目标”命名，不在文件名中携带用例数量或 P0/P1/P2 阶段；旧文件名的对应关系见[Suite 文件名迁移](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/suite-file-naming-migration.md)。
