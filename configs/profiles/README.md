# 客户端参数与环境组合

[配置指南](../README.md) · [客户端预设](clients/README.md) · [选择环境组合](#选择环境组合) · [示例](#示例)

这里维护客户端启动参数、角色组合和缓存磁盘布局。要添加测试，先在[环境组合列表](#选择环境组合)找能复用的组合，在 [Suite](../suites/README.md) 中选取它，再用 [Environment](../environments/README.md) 提供实际挂载、主机、程序和缓存池。

## 从现有配置开始

1. 从[拓扑表](#选择环境组合)找到角色与缓存资源匹配的组合。比较两个角色的 `profile` 指向，确认是否只改变了待验证参数。
2. 需要新增组合时，先在现有拓扑文件声明唯一组合名，再由 [Suite](../suites/README.md#按-profile-生成任务) 选取。核对共享文件中使用 `profiles: all` 的其他 Suite。
3. 在仓库根目录用 `./devtest cases profiles data.fsync_visibility --target 40-dingofs` 检查候选项。实际执行后按[客户端配置证据](../environments/README.md#从用例定位客户端)核实参数。

[缓存路径与证据](#缓存路径与运行证据) · [旧预设迁移](#客户端预设迁移) · [旧组合迁移](#组合名迁移) · [历史复测](#迁移和复测)

## 复用双端用例清单

[快速检查](cases/dual-quick.yaml)和[双端回归](cases/dual-regression.yaml)仅维护有序的用例 ID。v4 Suite 可在 `matrix` 行中使用 `cases_file: ../../profiles/cases/dual-regression.yaml`，同一行不能再声明 `cases`、`categories` 或 `tags`。引用相对于 Suite 文件解析，必须位于 `profiles` 目录内。清单使用 `version: 1` 和非空的 `cases` 列表。Runner 记录清单来源和摘要，按各自的 Profile 验证用例适用性。

## 选择客户端参数

`profile_files` 可以导入多份 `version: 1` 文件。每份文件通过 `profiles` 定义单个客户端的启动参数。角色通过 `clients.<角色>.profile` 选择预设。

先按测试目的选[客户端预设](clients/README.md)，再查[预设与 Case 覆盖矩阵](../../docs/generated/suite-coverage.md#客户端预设与-case-覆盖矩阵)。本地、共享远程、隔离远程、元数据、区间 I/O 和 CTO 的具体参数均在预设指南中维护。

例如[缓存联测 Suite](../suites/cache/fill-policy.yaml) 用覆盖规则 `profiles: [single.isolated-remote.fill-on-read]` 选中[联测矩阵](topologies/isolated-cache.yaml)中的单端读时填充组合，`client1` 采用 `remote-fill-on-read` 预设。只筛选这个组合时传 `--environment-profile single.isolated-remote.fill-on-read`。指定客户端参数时传 `--client-profile client1=remote-fill-on-read`。

## 选择环境组合

先看是否需要专用资源或参数。普通读写、共享远程缓存和分层缓存按客户端数量选文件。同机运行由 Suite 的 `client_placement: same-host` 指定。

| 测试需要 | 拓扑文件 |
|---|---|
| 一个客户端读写、缓存命中或写回 | [single-client.yaml](topologies/single-client.yaml) |
| 双端直接与缓冲交接、区间操作和共享映射 | [range-io.yaml](topologies/range-io.yaml) |
| 两端读写，包括写端和读端参数不同的场景 | [dual-client.yaml](topologies/dual-client.yaml) |
| 一写两读或两写一读 | [triple-client.yaml](topologies/triple-client.yaml) |
| 对照 FUSE、VFS 元数据缓存参数 | [metadata-cache.yaml](topologies/metadata-cache.yaml) |
| 独立缓存组、成员启停、故障或淘汰 | [isolated-cache.yaml](topologies/isolated-cache.yaml) |
| 无客户端的缓存磁盘布局和水位 | [cache-capacity.yaml](topologies/cache-capacity.yaml) |
| 使用已有挂载点 | [existing-mounts.yaml](topologies/existing-mounts.yaml) |
| 客户端挂载不同层级的子目录 | [subdir.yaml](topologies/subdir.yaml) |
| 同一挂载的独立进程与双挂载关闭重开对照 | [cto.yaml](topologies/cto.yaml) |
| 同机三端缓存过期 | [cache-expiry.yaml](topologies/cache-expiry.yaml) |
| 客户端与缓存成员的启动方式 | [startup.yaml](topologies/startup.yaml) |

**怎样组合多个文件？** 只用一个文件时写 `environment_profiles_file`。跨文件时按下面的顺序列出所需文件，再用 Suite 的 `matrix` 或 `case_profiles` 选择实际执行的组合。完整例子见[目录发布](../suites/filesystem/publication.yaml)。

```yaml
environment_profiles_files:
  - ../../profiles/topologies/single-client.yaml
  - ../../profiles/topologies/dual-client.yaml
```

- 同一层只能选单文件、多文件或内联 `environment_profiles` 之一。子 Suite 的引用替换顶层引用。外部文件合并时禁止重复路径、同名组合和多个默认值。
- `profiles: all` 按文件和组合的声明顺序遍历。可用 `profile_scope` 限定候选范围。例如[缓存读取路径](../suites/cache/read-path.yaml)按 `profile_scope` 选取配置，排除基础操作用的 `single.no-cache.stage-off` 和独立验证的 `single.layered-cache`。
- 组合的正式名称见各文件的 `environment_profiles`。`aliases` 保留旧报告和脚本中的名称，遍历全部组合时不会重复执行。新增用例请使用正式名称。
- 独立缓存组合没有声明 `resources` 时，由 Suite 的 [group_defaults.resources.cache.subject](../../docs/resource-usage.md#同一套件复用默认资源) 提供资源，见[缓存联测](../suites/cache/fill-policy.yaml)。

### 组合名怎么读

**无客户端的缓存组合**直接按布局命名，例如 `directories` 和 `threshold-10pct`。复用已有布局时，只在 [capacity.yaml](../suites/cache/capacity.yaml) 对应的 `cases` 下追加用例 ID。需要新布局时改[磁盘预设](topologies/cache-capacity.yaml)，机器和端口仍由环境清单提供。

**有客户端的组合**采用 `<客户端拓扑>.<缓存模式>.<关键策略>`。段内用 `-` 连接单词，不需要额外策略时可省略第三段。`--` 留给框架拼接批次 ID。点号是名称的一部分，命令行按完整名称精确匹配。

| 组合 | 测试场景 |
| --- | --- |
| `single.no-cache.stage-on` | 单客户端关闭数据缓存，保留暂存开关 |
| `dual.local-read.stage-off` | 两端开启本地读缓存，关闭暂存 |
| `dual.shared-remote.fill-on-write` | 两端借用环境中已有的共享远程组，写时填充 |
| `dual.writer-no-cache.reader-shared-remote` | 非对称组合的两段分别描述角色。写端使用 `no-cache`，读端使用 `shared-remote-fill-on-write` |
| `triple.local-writeback.all-suffixes` | 三端本地写回，显式允许无扩展名文件 |
| `single.isolated-remote.fill-on-read` | 单端使用按批次创建的远程缓存组，读时填充 |

通用双端和三端组合见 `dual-client.yaml` 和 `triple-client.yaml`，独立组、CTO 和元数据使用上表对应的专项文件。`dual.isolated-remote.fill-on-write` 由成员故障和元数据测试分别选择，每个联测用例独立申请和释放缓存组。

## 示例

下面的 v4 配置可放在 `configs/suites/consistency/` 目录运行。它复用双客户端矩阵，限定用例只在本地读缓存和共享远程缓存上执行。

```yaml
version: 4
profile_files:
- ../../profiles/clients/local.yaml
- ../../profiles/clients/remote-shared.yaml
environment_profiles_file: ../../profiles/topologies/dual-client.yaml
suites:
  smoke:
    matrix:
      - profiles: [dual.local-read.stage-off, dual.shared-remote.fill-on-write]
        cases: [data.close_to_open_visibility]
```

`profiles: all` 会遍历矩阵中所有组合。对共享矩阵，直接列出组合名可以固定运行范围，避免其他套件新增组合后意外增加任务。`--strict-coverage` 会阻止因资源缺失而缩减范围。实际通过情况还要核对执行报告。共享配置不会让两次故障测试共用同一批进程，也不会授予已有挂载或共享组的控制权。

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

旧配置按 `dual.`、`triple.` 前缀分别迁移到双端、三端库。跨库时使用 `environment_profiles_files`。原来使用 `all` 时，请核对候选范围。

旧名按所在矩阵区分，未设置自动别名。`consistency/namespace.yaml` 内联的 `pair-no-cache` 对应 `dual.no-cache.stage-on`，原多端矩阵的同名组合对应 `dual.no-cache.stage-off`。按 Suite 文件查阅[完整名称对照](../../internal/config/testdata/topology-renames.yaml)，其中 `文件名#Suite` 优先于文件级映射。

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

使用新配置前请[重新构建 Runner](../../README.md#构建与查看用例)。[客户端崩溃](../suites/recovery/client-crash.yaml) 的 `fault` 通过两条覆盖规则保留关闭暂存的 fdatasync 在前、四组 fsync 在后的顺序。旧版程序会拒绝新字段。原报告保留旧组合名和原始 GroupID，按历史失败复测需还原[对应快照](#恢复历史快照)和当时的程序。

## 迁移和复测

客户端参数和公共矩阵统一放在 `configs/profiles/`。引用路径相对 Suite 所在目录解析。`configs/suites/<功能域>/` 下的配置使用 `../../profiles/`。个人配置迁入功能目录时也要同步更新文件顶层及各 Suite 的引用。加载器逐级向上查找最近的 `profiles/` 目录。

当前客户端参数库和环境组合库见上方[选择环境组合](#选择环境组合)。专项组合可在配置文件顶层内联。旧路径没有自动重定向，个人 Suite 可按[文件迁移表](#文件迁移表)更新。

[跨客户端一致性](../suites/consistency/namespace.yaml) 的基础双端组合使用 `--environment-profile dual.no-cache.stage-on`。旧版的 `baseline`、`coverage`、`default_profile` 和 `run_on_profiles` 字段仍可加载。新配置在 `matrix` 中显式指定 `profiles` 与 `cases`，详见[Suite 配置迁移](../suites/README.md#按-profile-生成任务)。

以下离线检查对照固定的迁移样本，比较批次顺序、用例、资源、客户端参数与覆盖排除项。覆盖规则迁移沿用 `2026-12-14-coverage-rules` 的历史矩阵、预算和 Run，转换后的 Suite 段单独保存在[测试样本](../../internal/config/testdata/coverage-rules.yaml)。当前工作区用 `--check` 校验两份清单。

```bash
go test -buildvcs=false -tags profilemigration ./internal/config -run '^Test(TopologyMigration|SuiteLevelMigration|SuiteLevelRunParity|CoverageRulesMigration)$' -count=1
go run -buildvcs=false ./cmd/dingofs-test-runner-suite-doc --check
```

### 文件迁移表

原 `40-dingofs.yaml` 中的客户端参数按用途拆到 [local](clients/local.yaml)、[remote-shared](clients/remote-shared.yaml) 和 [metadata](clients/metadata.yaml)。通过环境清单的 `remote_cache.bindings.shared` 绑定共享缓存组，避免沿用旧配置中的固定组名。

原 `metadata-cache-off.yaml` 的磁盘基线见[客户端预设迁移](#客户端预设迁移)。旧 `reader-metadata-off` 同时关闭多层缓存。需要单独定位一个参数时，使用[读端元数据对照](../suites/consistency/metadata.yaml)。复现旧参数组合请从 Git 提取原文件。

<details>
<summary>查看旧文件和现行入口的对应关系</summary>

#### 客户端参数

| 原文件 | 功能与现用位置 |
| --- | --- |
| `client-cache-modes.yaml` | 本地缓存和写回见 [local](clients/local.yaml)，借用远程组见 [remote-shared](clients/remote-shared.yaml) |
| `client-metadata-cache.yaml` | 读端元数据开关见 [metadata](clients/metadata.yaml) |
| `16-tikv-managed-cache-modes.yaml` | 本地及无缓存参数见 [local](clients/local.yaml)，临时组预设见 [remote-isolated](clients/remote-isolated.yaml) |
| `cache-client-lifecycle-presets.yaml` | 联合读写和成员中断的客户端预设见 [remote-isolated](clients/remote-isolated.yaml) |
| `cache-observation-regression-presets.yaml` | 限速和积压写端见 [local](clients/local.yaml)，临时组观测见 [remote-isolated](clients/remote-isolated.yaml) |
| `acceptance-40-isolation.yaml` | 整层关闭 FUSE 和 VFS 缓存的对照见 [metadata](clients/metadata.yaml)。未关闭缓存的对照角色复用 [local](clients/local.yaml) 和 [remote-shared](clients/remote-shared.yaml) 的预设 |
| `acceptance-40-split.yaml` | 拆分属性、目录项和 readdir 开关的对照也见 [metadata](clients/metadata.yaml)，只需导入一次 |

#### 组合矩阵

| 原文件 | 功能与现用位置 |
| --- | --- |
| `single-client-configs.yaml` | 单端缓存模式见 [single-client](topologies/single-client.yaml) |
| `two-client-no-cache-configs.yaml` | 文件工具使用 [dual-client](topologies/dual-client.yaml) 的 `dual.no-cache.stage-off` |
| `inode-metadata-io-configs.yaml` | 基础测试按[客户端数量](#选择环境组合)选择关闭 stage 的组合 |
| `close-to-open-client-configs.yaml` | 关闭重开使用 [dual-client](topologies/dual-client.yaml) ，以 Suite 的 Matrix 为准 |
| `crash-boundaries-configs.yaml` | 崩溃专项使用 [dual-client](topologies/dual-client.yaml)，增加关闭 stage 的组合 |
| `cache-consistency-client-configs.yaml` | 缓存一致性见 [dual-client](topologies/dual-client.yaml) 和 [triple-client](topologies/triple-client.yaml) |
| `cache-client-lifecycle-configs.yaml` | 客户端和临时组的联合生命周期见 [isolated-cache](topologies/isolated-cache.yaml) |

#### 专项组合

| 原文件 | 现行入口 |
| --- | --- |
| `16-tikv-attached-configs.yaml`、`16-tikv-managed-configs.yaml` | [已有挂载](topologies/existing-mounts.yaml)、[16-tikv 回归](../runs/client/integration.yaml) |
| `cache-capacity-topology-configs.yaml` | [容量与水位](topologies/cache-capacity.yaml) |
| `cache-isolation-configs.yaml` | [读端元数据参数对照](topologies/metadata-cache.yaml) |
| `cache-member-lifecycle-configs.yaml` | [缓存成员管理](../suites/cache/member.yaml) |
| `cache-observation-regression-configs.yaml` | [写回积压与远程元数据观测](../runs/cache/observation.yaml) |
| `cross-client-configs.yaml` | [跨端一致性](../suites/consistency/namespace.yaml)，旧 `baseline` 现为 `dual.no-cache.stage-on` |
| `filesystem-features-configs.yaml` | [子目录挂载](topologies/subdir.yaml) |
| `multi-reader-client-configs.yaml` | [一写两读](../suites/consistency/multi-reader.yaml) |

</details>

### 恢复历史快照

普通测试使用[固定的 v3 样本](../../internal/config/testdata/cross-client-consistency-v3.yaml)，可在没有 Git 的环境执行。带 `profilemigration` 标签的历史迁移测试从本地提交 `d137b07c` 同时读取 Suite 和 Profile，解压到临时目录。浅克隆需先取得该提交及其文件。

在仓库根目录运行以下命令可独立检查历史文件。快照还原到临时目录，不会覆盖当前配置。

```bash
revision=d137b07c9a26a4fbf9b2949ffee9984ae53f6d1d
snapshot=2026-12-14-profile-layout
work=$(mktemp -d)
git archive "$revision" "configs/profiles/.archive/$snapshot" "configs/suites/.archive/$snapshot" configs/profiles/.legacy | tar -x -C "$work"
for kind in profiles suites
do
  (cd "$work/configs/$kind/.archive/$snapshot" && sha256sum -c SHA256SUMS)
done
```

可选快照依次为 `2026-12-14-profile-layout`、`2026-12-14-managed-domains`、`2026-12-14-suite-levels`、`2026-12-14-topology-names` 和 `2026-12-14-coverage-rules`。将上面的 `snapshot` 传给测试可复核指定阶段。

```bash
DINGOFS_PROFILE_SNAPSHOT="$snapshot" go test -buildvcs=false -tags profilemigration ./internal/config -run '^TestProfileSnapshotEquivalence$' -count=1
```
