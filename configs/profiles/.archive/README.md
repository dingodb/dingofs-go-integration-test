# Profile 文件迁移与恢复

[2026-12-14-coverage-rules](2026-12-14-coverage-rules/) 与[同名Suite 与 Run快照](../../suites/.archive/2026-12-14-coverage-rules/) 保存迁移到 `coverage_rules` 前的正式配置。两处均可运行 `sha256sum -c SHA256SUMS` 校验。

[2026-12-14-topology-names](2026-12-14-topology-names/) 保存环境组合点号命名和双端矩阵合并前的配置。配套使用[同名 Suite 与 Run 快照](../../suites/.archive/2026-12-14-topology-names/)，还原路径分别为 `configs/profiles/`、`configs/suites/` 和 `configs/runs/`。在各快照目录执行 `sha256sum -c SHA256SUMS` 校验。[原名称对照](../README.md#组合名迁移)

[2026-12-14-suite-levels](2026-12-14-suite-levels/) 配套保存精简 Suite 入口时的客户端预设和环境组合。校验方法见 [Suite 历史版本](../../suites/.archive/README.md)。

[2026-12-14-managed-domains](2026-12-14-managed-domains/) 保存 Managed 按领域合并前的 Profile。配套 Suite 快照与恢复方法见 [Suite 历史版本](../../suites/.archive/README.md)。

[2026-12-14-profile-layout](2026-12-14-profile-layout/) 保存此次分层前的 23 份 YAML 及原说明。下面列出各文件的功能和现用位置。对应的旧 Suite 在[同名快照](../../suites/.archive/2026-12-14-profile-layout/)中。

## 客户端参数

| 原文件 | 功能与现用位置 |
| --- | --- |
| `client-cache-modes.yaml` | 本地缓存和写回见 [local](../clients/local.yaml)，借用远程组见 [remote-shared](../clients/remote-shared.yaml) |
| `client-metadata-cache.yaml` | 读端元数据开关见 [metadata](../clients/metadata.yaml) |
| `16-tikv-managed-cache-modes.yaml` | 本地及无缓存参数见 [local](../clients/local.yaml)，临时组预设见 [remote-isolated](../clients/remote-isolated.yaml) |
| `cache-client-lifecycle-presets.yaml` | 联合读写和成员中断的客户端预设见 [remote-isolated](../clients/remote-isolated.yaml) |
| `cache-observation-regression-presets.yaml` | 限速和积压写端见 [local](../clients/local.yaml)，临时组观测见 [remote-isolated](../clients/remote-isolated.yaml) |
| `acceptance-40-isolation.yaml` | 整层关闭 FUSE 和 VFS 缓存的对照见 [metadata](../clients/metadata.yaml)。未关闭缓存的对照角色复用 [local](../clients/local.yaml) 和 [remote-shared](../clients/remote-shared.yaml) 的预设 |
| `acceptance-40-split.yaml` | 拆分属性、目录项和 readdir 开关的对照也见 [metadata](../clients/metadata.yaml)，只需导入一次 |

## 组合矩阵

| 原文件 | 功能与现用位置 |
| --- | --- |
| `single-client-configs.yaml` | 单端 11 种缓存模式见 [single-client](../topologies/single-client.yaml) |
| `two-client-no-cache-configs.yaml` | 文件工具使用 [no-cache-clients](../topologies/no-cache-clients.yaml) 的 `dual.no-cache.stage-off` |
| `inode-metadata-io-configs.yaml` | 单端、双端、三端基础测试见 [no-cache-clients](../topologies/no-cache-clients.yaml) |
| `close-to-open-client-configs.yaml` | 关闭重开使用 [multi-client](../topologies/multi-client.yaml) 的四种常规组合 |
| `crash-boundaries-configs.yaml` | 崩溃专项使用 [multi-client](../topologies/multi-client.yaml)，增加关闭 stage 的组合 |
| `cache-consistency-client-configs.yaml` | 双端、三端缓存一致性见 [multi-client](../topologies/multi-client.yaml) |
| `cache-client-lifecycle-configs.yaml` | 客户端和临时组的联合生命周期见 [distributed-cache](../topologies/distributed-cache.yaml) |

以下组合已内联到各自的 Suite。使用者可直接查看对应文件中的 `environment_profiles`。

| 原文件 | 现用 Suite 及功能 |
| --- | --- |
| `16-tikv-attached-configs.yaml` | [16 TiKV 已有挂载和跨主机权限](../../suites/attached/16-tikv.yaml) |
| `16-tikv-managed-configs.yaml` | [16 TiKV 专用池、动态挂载和子目录](../../suites/managed/16-tikv.yaml) |
| `cache-capacity-topology-configs.yaml` | [多目录容量与低水位夹具](../../suites/managed/cache-capacity.yaml) |
| `cache-isolation-configs.yaml` | [逐项调整缓存参数的读写角色](../../suites/managed/consistency.yaml) |
| `cache-member-lifecycle-configs.yaml` | [纯缓存服务的成员启停与变更](../../suites/managed/cache-member.yaml) |
| `cache-observation-regression-configs.yaml` | [写回积压与远程元数据观测](../../runs/cache-observation-regression.yaml) |
| `cross-client-configs.yaml` | [跨端可见性与读端元数据参数](../../suites/managed/consistency.yaml)，默认组合从 `baseline` 经 `pair-no-cache` 改为 `dual.no-cache.stage-on` |
| `filesystem-features-configs.yaml` | [子目录挂载和文件系统管理](../../suites/managed/filesystem-management.yaml) |
| `multi-reader-client-configs.yaml` | [一写两读的独立观察](../../suites/managed/consistency.yaml) |

## 恢复与校验

在仓库根目录运行以下命令，分别校验两份快照。

```bash
snapshot=2026-12-14-profile-layout
(cd "configs/profiles/.archive/$snapshot" && sha256sum -c SHA256SUMS)
(cd "configs/suites/.archive/$snapshot" && sha256sum -c SHA256SUMS)
```

这份快照保留旧的相对路径。在独立副本中恢复时，将 Profile 快照还原到副本根目录的 `profiles/`，将 Suite 快照还原到 `configs/suites/`。该副本中应移开 `configs/profiles/`，以免加载器优先找到它。历史失败复跑还要使用原报告对应的程序、路径、运行清单、环境和种子。避免覆盖当前工作目录里的新配置。
