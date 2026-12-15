# 客户端参数与环境组合

这里维护客户端启动参数和角色组合。要添加测试，先在[环境组合列表](#选择环境组合)找能复用的组合，在 [Suite](../suites/README.md) 中选取它，再用 [Environment](../environments/README.md) 提供实际挂载、主机、程序和缓存池。

## 选择客户端参数

`profile_files` 可以导入多份 `version: 1` 文件。每份文件通过 `profiles` 定义单个客户端的启动参数。角色通过 `clients.<角色>.profile` 选择预设。

[客户端预设指南](clients/README.md) 按用途列出四个参数文件，包含标志位解释和筛选示例。可在[预设与 Case 覆盖矩阵](../../docs/generated/suite-coverage.md#客户端预设与-case-覆盖矩阵)查找实际选用这些预设的正式 Suite。

| 参数库 | 适用范围 |
| --- | --- |
| [local.yaml](clients/local.yaml) | 不接入远程组，测试基础读写、本地读缓存、写回或限速恢复 |
| [remote-shared.yaml](clients/remote-shared.yaml) | 借用已有的 `shared` 组，覆盖分层缓存、远程填充和写回 |
| [remote-isolated.yaml](clients/remote-isolated.yaml) | 绑定本批次创建的 `subject` 组，验证读写、重挂和成员故障 |
| [metadata.yaml](clients/metadata.yaml) | 对照 FUSE 和 VFS 元数据缓存，包含本地写回及共享远程缓存下的诊断预设 |

例如[缓存联测 Suite](../suites/managed/cache-integration.yaml) 用 `run_on_profiles: [lazy]` 选中[联测矩阵](topologies/distributed-cache.yaml)里的 `lazy`，该组合给 `client1` 指定 `remote-fill-on-read`。同一预设在 [16 TiKV](../suites/managed/16-tikv.yaml) 中对应的环境组合名为 `joint-lazy`。

## 选择环境组合

`environment_profiles_file` 导入一份 `version: 1` 矩阵。矩阵内的 `environment_profiles` 指定各个角色的客户端参数、缓存资源及一致性约定。文件引用相对于 Suite 所在目录解析，正式 Suite 的引用目标须在 `configs/profiles/` 内。v4 不支持递归导入。

| 组合库 | 功能 | 引用示例 |
| --- | --- | --- |
| [topologies/single-client.yaml](topologies/single-client.yaml) | 11 种单端缓存配置 | [单端缓存路径](../suites/managed/client-cache.yaml) |
| [topologies/no-cache-clients.yaml](topologies/no-cache-clients.yaml) | 关闭数据缓存和 stage 的单端、双端和三端 | [基础 I/O 与元数据](../suites/managed/filesystem.yaml)、[rsync 与 tar](../suites/managed/filesystem.yaml) |
| [topologies/dual-client-cache.yaml](topologies/dual-client-cache.yaml) | 无缓存、关闭 stage、本地读、共享远程、写回五种双端组合 | [关闭重开](../suites/managed/consistency.yaml)、[崩溃恢复](../suites/managed/recovery.yaml) |
| [topologies/multi-client-cache.yaml](topologies/multi-client-cache.yaml) | 双端非对称读写、三端一致性及不同写回后缀 | [缓存一致性](../suites/managed/consistency.yaml)、[写回恢复](../suites/managed/recovery.yaml) |
| [topologies/distributed-cache.yaml](topologies/distributed-cache.yaml) | 客户端与临时缓存成员联合运行，按组创建和回收 | [客户端与缓存成员联测](../suites/managed/cache-integration.yaml) |

专项可以直接在 Suite 内声明 `environment_profiles`。例如 [16 TiKV Attached](../suites/attached/16-tikv.yaml) 写明挂载身份，[容量测试](../suites/managed/cache-capacity.yaml) 写明目录容量及水位夹具。文件顶层引用外部矩阵时，不能同时内联组合和默认值。单个 Suite 可用自己的 `environment_profiles_file` 切换到另一份矩阵，组合和默认值都以所选矩阵为准。

## 示例

下面的 v4 配置可放在 `configs/suites/managed/` 目录运行。它复用双客户端矩阵，限定用例只在本地读缓存和共享远程缓存上执行。

```yaml
version: 4
profile_files:
- ../../profiles/clients/local.yaml
- ../../profiles/clients/remote-shared.yaml
environment_profiles_file: ../../profiles/topologies/dual-client-cache.yaml
suites:
  smoke:
    run_on_profiles: [local-read, remote-shared]
    cases: [data.close_to_open_visibility]
```

`run_on_profiles: all` 会遍历矩阵中所有组合。对共享矩阵，直接列出组合名可以固定运行范围，避免其他套件新增组合后意外增加任务。`--strict-coverage` 要求显式指定的组合均适用且通过。共享配置不会让两次故障测试共用同一批进程，也不会授予已有挂载或共享组的控制权。

## 缓存路径与运行证据

客户端预设需声明 `cache_store`、`enable_cache`、`enable_stage` 和 `vfs_data_writeback`。`cache_group` 和 `cache_group_ref` 二选一。可以通过环境的 `client_base_config` 或客户端绑定的 `base_config` 指定基础配置。生成 `client.conf` 时，预设覆盖基础参数，Runner 负责分配 `cache_dir`、`log_dir` 和前台运行方式。

- `no-cache` 保留 stage，`no-cache-stage-off` 同时关闭 stage。后者用于 fdatasync 持久性边界和文件工具回归。
- `local-writeback` 显式指定空后缀，允许无扩展名的测试文件进入写回路径。名称带 `default-suffix` 的变体沿用客户端默认值。
- `cache_group: ''` 表示无远程组。`cache_group_ref: shared` 由环境的 `remote_cache.bindings.shared` 绑定到实际组。`cache_group_ref: subject` 指向该组合在 `resources.cache.subject` 申请的隔离资源。
- `fill_group_cache` 控制远程填充，`vfs_data_writeback` 控制写回。环境组合名中的 `cto` 对应关闭写回的测试配置。实际可见性窗口由一致性契约决定。
- Managed 运行时，Runner 为每个角色生成 `client.conf`，保留实际参数和来源摘要。启动参数不能单独证明缓存命中，专项还会采集运行证据。Attached 复用已有挂载，框架不会改写客户端参数。

加载器会检查所有导入文件和整份 Suite 的引用。没有被任何组合用到的预设无需额外环境资源。选择 Suite 时只绑定该入口的资源。使用 `validate --config` 校验整份文件时，环境需满足所有入口的要求。端口、工作目录和缓存路径由 Runner 分配。[组件配置说明](../../docs/environment-yaml-configuration.md#组件配置文件)

## 客户端预设迁移

个人 Suite 先更新 `profile_files`，再按表替换 `clients.<角色>.profile` 和脚本中的 `--client-profile`。环境组合名、`run_on_profiles`、`default_profile` 和 `--environment-profile` 保持不变。旧文件路径和预设名没有自动别名。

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

## 迁移和复测

客户端参数和公共矩阵已从仓库根目录的 `profiles/` 迁入 `configs/profiles/`。对于 `configs/suites/managed/` 和 `configs/suites/attached/` 下的个人 Suite，将 `profile_files` 和 `environment_profiles_file` 中的 `../../../profiles/` 改为 `../../profiles/`。其他位置的 Suite 请从文件所在目录计算相对路径。加载器逐级向上查找最近的 `profiles/` 目录，公共文件应放在该目录内。

当前共有 4 份客户端参数库和 5 份环境组合库。专项组合可在配置文件顶层内联。旧路径没有自动重定向，个人 Suite 可按[文件迁移表](.archive/README.md)更新。更早的历史配置见 [.legacy](.legacy/README.md)。

[跨客户端一致性](../suites/managed/consistency.yaml) 的默认组合已从 `baseline` 改名为 `pair-no-cache`。按名称复测时使用 `--environment-profile pair-no-cache`，依赖组名的脚本也应同步更新。旧配置中的 `baseline` 和 `coverage` 仍可加载，详见[Suite 配置迁移](../suites/README.md#按-profile-生成任务)。新配置使用 `default_profile` 和 `run_on_profiles: default`，需要[当前版本的 Runner](../../README.md#构建与查看用例)。

以下命令从仓库根目录运行。第一条对齐历史快照中变更的环境组合名和客户端预设名，再对照快照和现用配置，逐套件比较客户端参数、角色、用例顺序、资源、契约及覆盖排除项。第二条核对生成的覆盖清单。两条命令均为离线检查。

```bash
go test -buildvcs=false -tags profilemigration ./internal/config -run '^TestProfileSnapshotEquivalence$' -count=1
go run -buildvcs=false ./cmd/dingofs-test-runner-suite-doc --check
```

迁移对比默认使用 `2026-12-14-profile-layout`，可用 `DINGOFS_PROFILE_SNAPSHOT` 指定两处归档中同名的其他快照。文件路径和内容哈希随迁移而变。旧报告使用 `--failed-from` 时需要原始 Runner 和输入文件，恢复方法见[归档说明](.archive/README.md)。
