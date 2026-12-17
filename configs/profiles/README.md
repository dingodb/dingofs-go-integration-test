# 客户端参数与环境组合

这里维护客户端启动参数、角色组合和缓存磁盘布局。要添加测试，先在[环境组合列表](#选择环境组合)找能复用的组合，在 [Suite](../suites/README.md) 中选取它，再用 [Environment](../environments/README.md) 提供实际挂载、主机、程序和缓存池。

## 选择客户端参数

`profile_files` 可以导入多份 `version: 1` 文件。每份文件通过 `profiles` 定义单个客户端的启动参数。角色通过 `clients.<角色>.profile` 选择预设。

[客户端预设指南](clients/README.md) 按用途列出四个参数文件，包含标志位解释和筛选示例。可在[预设与 Case 覆盖矩阵](../../docs/generated/suite-coverage.md#客户端预设与-case-覆盖矩阵)查找实际选用这些预设的正式 Suite。

| 参数库 | 适用范围 |
| --- | --- |
| [local.yaml](clients/local.yaml) | 不接入远程组，测试基础读写、本地读缓存、写回或限速恢复 |
| [remote-shared.yaml](clients/remote-shared.yaml) | 借用已有的 `shared` 组，覆盖分层缓存、远程填充和写回 |
| [remote-isolated.yaml](clients/remote-isolated.yaml) | 绑定本批次创建的 `subject` 组，验证读写、重挂和成员故障 |
| [metadata.yaml](clients/metadata.yaml) | 对照 FUSE 和 VFS 元数据缓存，包含本地写回及共享远程缓存下的诊断预设 |

例如[缓存联测 Suite](../suites/managed/distributed-cache/integration.yaml) 用 覆盖规则 `profiles: [single.isolated-remote.fill-on-read]` 选中[联测矩阵](topologies/distributed-cache.yaml)中的单端读时填充组合，`client1` 采用 `remote-fill-on-read` 预设。只筛选这个组合时传 `--environment-profile single.isolated-remote.fill-on-read`。指定客户端参数时传 `--client-profile client1=remote-fill-on-read`。

## 选择环境组合

`environment_profiles_file` 导入一份 `version: 1` 矩阵。矩阵内的 `environment_profiles` 指定各个角色的客户端参数、缓存资源及一致性约定。文件引用相对于 Suite 所在目录解析，正式 Suite 的引用目标须在 `configs/profiles/` 内。v4 不支持递归导入。

| 组合库 | 功能 | 引用示例 |
| --- | --- | --- |
| [topologies/single-client.yaml](topologies/single-client.yaml) | 11 种单端缓存配置 | [单端缓存路径](../suites/managed/client/cache.yaml) |
| [topologies/no-cache-clients.yaml](topologies/no-cache-clients.yaml) | 关闭数据缓存和 stage 的单端、双端和三端 | [基础 I/O 与元数据](../suites/managed/filesystem/basic-operations.yaml)、[rsync 与 tar](../suites/managed/filesystem/basic-operations.yaml) |
| [topologies/multi-client.yaml](topologies/multi-client.yaml) | 12 种双端和三端组合，覆盖无缓存、读缓存、共享组和写回，含非对称读写 | [关闭重开和缓存一致性](../suites/managed/client/consistency.yaml)、[恢复与故障](../suites/managed/client/recovery.yaml) |
| [topologies/consistency-metadata.yaml](topologies/consistency-metadata.yaml) | 双端和三端元数据缓存的分层及单变量对照 | [metadata-cache 和 metadata-single](../suites/managed/client/consistency.yaml) |
| [topologies/publication.yaml](topologies/publication.yaml) | 目录发布、同名重建和首读的 8 个固定组合 | [publication](../suites/managed/filesystem/publication.yaml) |
| [topologies/distributed-cache.yaml](topologies/distributed-cache.yaml) | 客户端与临时缓存成员联合运行，按组创建和回收 | [客户端与缓存成员联测](../suites/managed/distributed-cache/integration.yaml) |
| [topologies/cache-capacity.yaml](topologies/cache-capacity.yaml) | 无客户端，提供双目录、容量比例、10% 和 5% 剩余空间阈值四种布局 | [缓存容量测试](../suites/managed/distributed-cache/capacity.yaml) |

目录发布矩阵通过 `python3 tools/check_dev_modules.py --write` 生成。复用七个公共拓扑，保持套件原有的顺序及范围。参与端目录发布使用 `dual.no-cache.stage-off-reader-fuse-metadata-off`，写端关闭 stage。负目录项改名发布继续使用 `dual.no-cache.reader-fuse-metadata-off`，写端开启 stage。两者均在读端关闭 FUSE 元数据缓存。切勿直接将两个名称合并。

专项可以直接在 Suite 内声明 `environment_profiles`。例如 [16 TiKV Attached](../suites/attached/filesystem.yaml) 选择已有挂载，挂载身份来自公共清单。文件顶层引用外部矩阵时，不能同时内联组合和 `default_profile`。单个 Suite 可用自己的 `environment_profiles_file` 切换到另一份矩阵，组合和默认 Profile 都以所选矩阵为准。

**复用分布式缓存矩阵**时，`distributed-cache.yaml` 负责角色、参数和一致性约定。消费方须在 v4 Suite 文件顶层提供 [`group_defaults.resources.cache.subject`](../../docs/resource-usage.md#同一套件复用默认资源)，也可直接参考[缓存联测](../suites/managed/distributed-cache/integration.yaml)。仓库外直接引用此矩阵的配置也需同步补上资源声明。

### 组合名怎么读

**无客户端的缓存组合**直接按布局命名，例如 `directories` 和 `threshold-10pct`。复用已有布局时，只在 [capacity.yaml](../suites/managed/distributed-cache/capacity.yaml) 对应的 `cases` 下追加用例 ID。需要新布局时改[磁盘预设](topologies/cache-capacity.yaml)，机器和端口仍由环境清单提供。

**有客户端的组合**采用 `<客户端拓扑>.<缓存模式>.<关键策略>`。段内用 `-` 连接单词，不需要额外策略时可省略第三段。`--` 留给框架拼接批次 ID。点号是名称的一部分，命令行按完整名称精确匹配。

| 组合 | 测试场景 |
| --- | --- |
| `single.no-cache.stage-on` | 单客户端关闭数据缓存，保留暂存开关 |
| `dual.local-read.stage-off` | 两端开启本地读缓存，关闭暂存 |
| `dual.shared-remote.fill-on-write` | 两端借用环境中已有的共享远程组，写时填充 |
| `dual.writer-no-cache.reader-shared-remote` | 非对称组合的两段分别描述角色。写端使用 `no-cache`，读端使用 `shared-remote-fill-on-write` |
| `triple.local-writeback.all-suffixes` | 三端本地写回，显式允许无扩展名文件 |
| `single.isolated-remote.fill-on-read` | 单端使用按批次创建的远程缓存组，读时填充 |

两端和三端组合共用 `multi-client.yaml`。基础文件测试仍可单独引用 `no-cache-clients.yaml`，只需导入本地客户端预设。两个矩阵中的 `dual.no-cache.stage-off` 绑定相同。`dual.isolated-remote.fill-on-write` 由成员故障和元数据测试分别选择，每个联测用例独立申请和释放缓存组。

## 示例

下面的 v4 配置可放在 `configs/suites/managed/client/` 目录运行。它复用双客户端矩阵，限定用例只在本地读缓存和共享远程缓存上执行。

```yaml
version: 4
profile_files:
- ../../../profiles/clients/local.yaml
- ../../../profiles/clients/remote-shared.yaml
environment_profiles_file: ../../../profiles/topologies/multi-client.yaml
suites:
  smoke:
    coverage_rules:
      - profiles: [dual.local-read.stage-off, dual.shared-remote.fill-on-write]
        cases: [data.close_to_open_visibility]
```

`profiles: all` 会遍历矩阵中所有组合。对共享矩阵，直接列出组合名可以固定运行范围，避免其他套件新增组合后意外增加任务。`--strict-coverage` 要求显式指定的组合均适用且通过。共享配置不会让两次故障测试共用同一批进程，也不会授予已有挂载或共享组的控制权。

## 缓存路径与运行证据

客户端预设需声明 `cache_store`、`enable_cache`、`enable_stage` 和 `vfs_data_writeback`。`cache_group` 和 `cache_group_ref` 二选一。可以通过环境的 `client_base_config` 或客户端绑定的 `base_config` 指定基础配置。生成 `client.conf` 时，预设覆盖基础参数，Runner 负责分配 `cache_dir`、`log_dir` 和前台运行方式。

- `no-cache` 保留 stage，`no-cache-stage-off` 同时关闭 stage。后者用于 fdatasync 持久性边界和文件工具回归。
- `local-writeback` 显式指定空后缀，允许无扩展名的测试文件进入写回路径。名称带 `default-suffix` 的变体沿用客户端默认值。
- `cache_group: ''` 表示无远程组。`cache_group_ref: shared` 由环境的 `remote_cache.bindings.shared` 绑定到实际组。`cache_group_ref: subject` 指向该组合在 `resources.cache.subject` 申请的隔离资源。
- `fill_group_cache` 控制远程填充，`vfs_data_writeback` 控制写回。`fill-on-write` 和 `fill-on-read` 分别表示写时填充和读时填充。实际可见性窗口由一致性契约决定。
- Managed 运行时，Runner 为每个角色生成 `client.conf`，保留实际参数和来源摘要。启动参数不能单独证明缓存命中，专项还会采集运行证据。Attached 复用已有挂载，框架不会改写客户端参数。

加载器会检查所有导入文件和整份 Suite 的引用。没有被任何组合用到的预设无需额外环境资源。选择 Suite 时只绑定该入口的资源。使用 `validate --config` 校验整份文件时，环境需满足所有入口的要求。端口、工作目录和缓存路径由 Runner 分配。[组件配置说明](../../docs/environment-yaml-configuration.md#组件配置文件)

## 客户端预设迁移

个人 Suite 先更新 `profile_files`，再按表替换 `clients.<角色>.profile` 和脚本中的 `--client-profile`。客户端预设与环境组合分别迁移，后者见[组合名迁移](#组合名迁移)。旧文件路径和预设名没有自动别名。

| 原文件 | 现用文件 |
| --- | --- |
| `cache.yaml` | [local.yaml](clients/local.yaml) |
| `shared-cache.yaml` | [remote-shared.yaml](clients/remote-shared.yaml) |
| `isolated-cache.yaml` | [remote-isolated.yaml](clients/remote-isolated.yaml)，本次保留五个预设名 |
| `metadata.yaml`、`isolation.yaml` | [metadata.yaml](clients/metadata.yaml)，只导入一次。使用原 `wb-baseline` 或 `remote-baseline` 预设时分别加上 `local.yaml` 或 `remote-shared.yaml` |

<details>
<summary>展开本地、共享远程、元数据和诊断预设的新旧名称对照</summary>

| 原预设 | 新预设 | 所在文件 |
| --- | --- | --- |
| `cache-mode-no-cache` | `no-cache` | `local.yaml` |
| `cache-mode-no-cache-stage-off` | `no-cache-stage-off` | `local.yaml` |
| `cache-mode-local-disk-cache-cto` | `local-read-cache` | `local.yaml` |
| `cache-mode-local-disk-cache-on-stage-off-cto` | `local-read-cache-stage-off` | `local.yaml` |
| `cache-mode-local-disk-cache-writeback` | `local-writeback` | `local.yaml` |
| `cache-mode-local-disk-cache-writeback-default-suffix` | `local-writeback-default-suffix` | `local.yaml` |
| `limited-writer` | `local-writeback-rate-limited` | `local.yaml` |
| `queued-writer` | `local-writeback-backlog` | `local.yaml` |
| `cache-mode-layered-local-remote-cto` | `local-and-remote-cache` | `remote-shared.yaml` |
| `cache-mode-remote-only-fill-true-cto` | `shared-remote-fill-on-write` | `remote-shared.yaml` |
| `cache-mode-remote-only-fill-false-cto` | `shared-remote-fill-on-read` | `remote-shared.yaml` |
| `cache-mode-remote-only-fill-true-writeback` | `shared-remote-writeback-fill-on` | `remote-shared.yaml` |
| `cache-mode-remote-only-fill-false-writeback` | `shared-remote-writeback-fill-off` | `remote-shared.yaml` |
| `cache-mode-local-stage-remote-fill-true-cto` | `local-stage-shared-remote-fill-on-write` | `remote-shared.yaml` |
| `cache-mode-local-stage-remote-fill-false-cto` | `local-stage-shared-remote-fill-on-read` | `remote-shared.yaml` |
| `cache-mode-local-stage-remote-fill-true-writeback` | `local-stage-shared-remote-writeback-fill-on` | `remote-shared.yaml` |
| `cache-mode-local-stage-remote-fill-false-writeback` | `local-stage-shared-remote-writeback-fill-off` | `remote-shared.yaml` |
| `metadata-cache-vfs-dentry-ttl-zero` | `vfs-dentry-off` | `metadata.yaml` |
| `metadata-cache-vfs-inode-attr-ttl-zero` | `vfs-inode-attr-off` | `metadata.yaml` |
| `metadata-cache-fuse-attr-entry-ttl-zero-readdir-off` | `fuse-metadata-off` | `metadata.yaml` |
| `wb-baseline` | `local-writeback-default-suffix` | `local.yaml` |
| `wb-fuse` | `local-writeback-fuse-off` | `metadata.yaml` |
| `wb-vfs` | `local-writeback-vfs-off` | `metadata.yaml` |
| `wb-both` | `local-writeback-fuse-vfs-off` | `metadata.yaml` |
| `split-wb-attr` | `local-writeback-fuse-attr-off` | `metadata.yaml` |
| `split-wb-entry` | `local-writeback-fuse-entry-off` | `metadata.yaml` |
| `split-wb-readdir` | `local-writeback-fuse-readdir-off` | `metadata.yaml` |
| `remote-baseline` | `shared-remote-fill-on-write` | `remote-shared.yaml` |
| `remote-fuse` | `shared-remote-fuse-off` | `metadata.yaml` |
| `remote-vfs` | `shared-remote-vfs-off` | `metadata.yaml` |
| `remote-both` | `shared-remote-fuse-vfs-off` | `metadata.yaml` |
| `split-remote-fuse-inode` | `shared-remote-fuse-inode-off` | `metadata.yaml` |
| `split-remote-fuse-dentry` | `shared-remote-fuse-dentry-off` | `metadata.yaml` |

原 `cache-mode-local-disk-cache-off-stage-off-cto` 没有被现用 Suite 引用，已从公共库移除。仍需使用该磁盘对照的个人 Suite 可以把以下预设添加到顶层 `profiles`。

```yaml
profiles:
  cache-mode-local-disk-cache-off-stage-off-cto:
    cache_store: disk
    enable_cache: false
    enable_stage: false
    cache_group: ''
    vfs_data_writeback: false
```

</details>

<details>
<summary>展开更早版本的独立缓存预设迁移表</summary>

下表仅适用于原 `isolated-cache.yaml` 的预设。共享组中的同名预设请使用上表。

| 旧预设名 | 新预设名 |
| --- | --- |
| `joint-fill`、`remote-only`、`metadata-reader-writer` | `remote-fill-on-write` |
| `joint-lazy`、`cache-mode-remote-only-fill-false-cto` | `remote-fill-on-read` |
| `joint-writeback` | `remote-writeback` |
| `cache-mode-local-stage-remote-fill-true-cto` | `local-stage-remote-fill-on-write` |
| `cache-mode-local-stage-remote-fill-false-cto` | `local-stage-remote-fill-on-read` |

[CI 配置](../ci/client-cache-integration.yaml) 必须能单独加载，内联了前三个预设。原 CI 专用的 `joint:remote` 也已合并到 `remote-fill-on-write`。

</details>

## 组合名迁移

原 `dual-client-cache.yaml` 和 `multi-client-cache.yaml` 统一改为 `multi-client.yaml`。更新 `environment_profiles_file` 后，按原文件替换覆盖规则中的 `profiles`、`required_profiles`、旧版的 `default_profile` 和 `run_on_profiles` 及脚本的 `--environment-profile`。个人配置原来使用 `all` 时，注意新矩阵覆盖 11 种组合。需要固定范围时请显式列出组合。

旧名按所在矩阵区分，未设置自动别名。`client/consistency.yaml` 内联的 `pair-no-cache` 对应 `dual.no-cache.stage-on`，原多端矩阵的同名组合对应 `dual.no-cache.stage-off`。按 Suite 文件查阅[完整名称对照](../../internal/config/testdata/topology-renames.yaml)，其中 `文件名#Suite` 优先于文件级映射。

<details>
<summary>查看公共矩阵原有的 34 个名称</summary>

| 原矩阵 | 原组合 | 新组合 |
| --- | --- | --- |
| `single-client.yaml` | `no-cache` | `single.no-cache.stage-on` |
| `single-client.yaml` | `local-disk-cache-cto` | `single.local-read.stage-on` |
| `single-client.yaml` | `local-disk-cache-writeback` | `single.local-writeback.all-suffixes` |
| `single-client.yaml` | `local-stage-remote-fill-false-cto` | `single.local-stage-shared-remote.fill-on-read` |
| `single-client.yaml` | `local-stage-remote-fill-false-writeback` | `single.local-stage-shared-remote.writeback-fill-off` |
| `single-client.yaml` | `local-stage-remote-fill-true-cto` | `single.local-stage-shared-remote.fill-on-write` |
| `single-client.yaml` | `local-stage-remote-fill-true-writeback` | `single.local-stage-shared-remote.writeback-fill-on` |
| `single-client.yaml` | `remote-only-fill-false-cto` | `single.shared-remote.fill-on-read` |
| `single-client.yaml` | `remote-only-fill-false-writeback` | `single.shared-remote.writeback-fill-off` |
| `single-client.yaml` | `remote-only-fill-true-cto` | `single.shared-remote.fill-on-write` |
| `single-client.yaml` | `remote-only-fill-true-writeback` | `single.shared-remote.writeback-fill-on` |
| `dual-client-cache.yaml` | `no-cache-stage-off` | `dual.no-cache.stage-off` |
| `dual-client-cache.yaml` | `no-cache` | `dual.no-cache.stage-on` |
| `dual-client-cache.yaml` | `local-read` | `dual.local-read.stage-off` |
| `dual-client-cache.yaml` | `remote-shared` | `dual.shared-remote.fill-on-write` |
| `dual-client-cache.yaml` | `writeback` | `dual.local-writeback.default-suffix` |
| `multi-client-cache.yaml` | `pair-local-read` | `dual.local-read.stage-off` |
| `multi-client-cache.yaml` | `pair-remote-reader` | `dual.writer-no-cache.reader-shared-remote` |
| `multi-client-cache.yaml` | `pair-remote-shared` | `dual.shared-remote.fill-on-write` |
| `multi-client-cache.yaml` | `pair-writeback` | `dual.local-writeback.default-suffix` |
| `multi-client-cache.yaml` | `three-writeback` | `triple.local-writeback.default-suffix` |
| `multi-client-cache.yaml` | `three-local-read` | `triple.local-read.stage-off` |
| `multi-client-cache.yaml` | `three-layered` | `triple.layered-cache` |
| `multi-client-cache.yaml` | `pair-no-cache` | `dual.no-cache.stage-off` |
| `multi-client-cache.yaml` | `three-writeback-all-suffixes` | `triple.local-writeback.all-suffixes` |
| `multi-client-cache.yaml` | `pair-writeback-all-suffixes` | `dual.local-writeback.all-suffixes` |
| `distributed-cache.yaml` | `fill` | `single.isolated-remote.fill-on-write` |
| `distributed-cache.yaml` | `lazy` | `single.isolated-remote.fill-on-read` |
| `distributed-cache.yaml` | `writeback` | `single.isolated-remote.writeback` |
| `distributed-cache.yaml` | `fault-pair` | `dual.isolated-remote.fill-on-write` |
| `distributed-cache.yaml` | `remote-metadata` | `dual.isolated-remote.fill-on-write` |
| `no-cache-clients.yaml` | `writer-reader` | `dual.no-cache.stage-off` |
| `no-cache-clients.yaml` | `writer-two-readers` | `triple.no-cache.stage-off` |
| `no-cache-clients.yaml` | `single` | `single.no-cache.stage-off` |

</details>

使用新配置前请[重新构建 Runner](../../README.md#构建与查看用例)。[恢复与故障](../suites/managed/client/recovery.yaml) 的 `fault` 通过两条覆盖规则保留关闭暂存的 fdatasync 在前、四组 fsync 在后的顺序。旧版程序会拒绝新字段。原报告保留旧组合名和原始 GroupID，按历史失败复测需还原[对应快照](.archive/README.md)和当时的程序。

## 迁移和复测

客户端参数和公共矩阵统一放在 `configs/profiles/`。引用路径相对 Suite 所在目录解析。`configs/suites/managed/<功能域>/` 下的配置使用 `../../../profiles/`，`configs/suites/attached/` 下的配置使用 `../../profiles/`。个人配置迁入功能目录时也要同步更新文件顶层及各 Suite 的引用。加载器逐级向上查找最近的 `profiles/` 目录。

当前客户端参数库和环境组合库见上方[选择环境组合](#选择环境组合)。专项组合可在配置文件顶层内联。旧路径没有自动重定向，个人 Suite 可按[文件迁移表](.archive/README.md)更新。更早的历史配置见 [.legacy](.legacy/README.md)。

[跨客户端一致性](../suites/managed/client/consistency.yaml) 的基础双端组合使用 `--environment-profile dual.no-cache.stage-on`。旧版的 `baseline`、`coverage`、`default_profile` 和 `run_on_profiles` 字段仍可加载。新配置在 `coverage_rules` 中显式指定 `profiles` 与 `cases`，详见[Suite 配置迁移](../suites/README.md#按-profile-生成任务)。

以下离线检查对照固定的迁移样本，比较批次顺序、用例、资源、客户端参数与覆盖排除项。覆盖规则迁移沿用 `2026-12-14-coverage-rules` 的历史矩阵、预算和 Run，转换后的 Suite 段单独保存在[测试样本](../../internal/config/testdata/coverage-rules.yaml)。当前工作区用 `--check` 校验两份清单。

```bash
go test -buildvcs=false -tags profilemigration ./internal/config -run '^Test(TopologyMigration|SuiteLevelMigration|SuiteLevelRunParity|CoverageRulesMigration)$' -count=1
go run -buildvcs=false ./cmd/dingofs-test-runner-suite-doc --check
```

组合更名检查对照 `2026-12-14-topology-names` 和 `2026-12-14-coverage-rules`。更早的迁移可通过 `DINGOFS_PROFILE_SNAPSHOT` 选择快照并执行 `TestProfileSnapshotEquivalence`。
