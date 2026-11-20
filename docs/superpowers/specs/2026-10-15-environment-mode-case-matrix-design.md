# 按环境和配置组合组织用例的设计

> 历史设计：本文件记录最初的三文件布局。后续确认将四个独立重挂载 Scenario 归入双客户端配置文件；当前入口见 [`docs/40-suite-migration.md`](../../40-suite-migration.md)，实施计划见 [`2026-10-15-dual-client-lifecycle-consolidation.md`](../plans/2026-10-15-dual-client-lifecycle-consolidation.md)。

## 意图与范围

目标是让一个 Scenario 表示**一套固定的客户端角色配置、一次 Prepare/Close 生命周期、按顺序执行的一组适用用例**；Suite 负责选择一个或多个 Scenario。配置组合由客户端参数、角色拓扑、二进制版本和一致性条件共同确定，不能只按“本地缓存 / 远程缓存 / writeback”三个标签分类，也不从用例 `tags` 自动生成笛卡尔积。

本轮先盘点并设计 `40-dingostore` Managed 环境的迁移。`16-tikv` 是 Attached 环境，Suite 无法切换已挂载客户端的 Profile，应按现有挂载的真实配置另做矩阵，不复制 40 环境的组合。成功标准是：当前 40 环境的用例不丢失；13 个 `cache.*` 定义都有明确适用组合；同一套可复用客户端配置尽量共用生命周期；重挂载、恢复和需要独立观测窗口的用例有明确边界；每个 Suite 的覆盖版本准确说明所验内容。

## 当前盘点

`configs/suites/40-*.yaml` 现有 4 个文件、33 个执行单元：`40-cache-mode.yaml` 11 个 Scenario，`40-cache.yaml` 15 个直接 Suite，`40-metadata.yaml` 5 个直接 Suite，`40-visibility.yaml` 2 个 Scenario。按所声明的 Profile 参数、角色、实际客户端二进制及补齐默认值后的一致性契约/窗口比较（不把端口、用例名计入配置），共得到 **22 种配置签名**。6 类签名由多个执行单元重复使用。相同签名只是合并候选，不代表可以无条件合并生命周期。

现有 v2 解析器只允许 Suite 引用**同一个 YAML** 的 Scenario；`case_sets` 只复用 case ID 列表。Runner 对每个 Scenario 对应的 Group 执行一次 Prepare，再顺序执行 cases，最后 Close。`run.timeout` 对所选 Suite 的整次运行生效。因此拆文件后，每个文件可以有自己的聚合 Suite，但目前没有跨文件的 `40-all` 入口；不能靠复制 Scenario 实现跨文件聚合。

### 单客户端组合（13 种签名）

以下 11 项均已在 `40-cache-mode.yaml`，每项先执行 `fs.smoke`、`data.overwrite`，再执行表中专项用例。前缀 `cache-mode-` 省略；`CTO/writeback`、`fill`、本地/远程层是独立维度。

| 组合后缀 | 专项用例 |
| --- | --- |
| `no-cache` | `cache.no_cache_read` |
| `local-disk-cache-cto` | `cache.local_disk_read` |
| `local-disk-cache-writeback` | `cache.local_disk_writeback_read` |
| `local-stage-remote-fill-false-cto` | `cache.local_stage_remote_fill_false_cto_read` |
| `local-stage-remote-fill-false-writeback` | `cache.local_stage_remote_fill_false_writeback_read` |
| `local-stage-remote-fill-true-cto` | `cache.local_stage_remote_fill_true_cto_read` |
| `local-stage-remote-fill-true-writeback` | `cache.local_stage_remote_fill_true_writeback_read` |
| `remote-only-fill-false-cto` | `cache.remote_read_fill_false` |
| `remote-only-fill-false-writeback` | `cache.remote_writeback_read` |
| `remote-only-fill-true-cto` | `cache.remote_read` |
| `remote-only-fill-true-writeback` | `cache.remote_writeback_read` |

`40-cache.yaml` 另有 `local-read-off` 和 `local-read-on` 两个单客户端组合，都明确覆盖 `fs.smoke`、`data.overwrite`，且使用 **v1 客户端二进制**；即使与主线某些参数看起来相近，也不能并入主线签名。`remote-cache-read` 与上表 `remote-only-fill-true-cto` 的实际参数和主线二进制相同，并重复运行 `cache.remote_read`，可作为迁移时消除的重复入口。两个 remote-only writeback 组合共用一个专项 case ID 是有意的：该用例分别验证 `fill=false` 和 `fill=true` 的有效配置。

### 双客户端组合（9 种签名）

表中 `baseline` 指 `test:local-read-off` / `baseline` 两个名称代表的相同参数；`metadata-off` 指 `test:metadata-cache-off` / `reader-metadata-off`。所有组合还需保留二进制、10s 收敛窗口、端口等运行条件。

| writer → reader | 现有执行单元 | 迁移判断 |
| --- | --- | --- |
| baseline → baseline | `consistency-baseline`、`unlink-recreate-no-read-cache`、`remount-persistence`、`rename-overwrite-atomicity`、`negative-dentry-baseline`、`visibility-baseline` | 普通可见性/元数据用例可归入一个组合；`data.chunk_boundary_partial_overwrite` 和 `data.remount_persistence` 单列生命周期。 |
| baseline → metadata-off | `consistency-reader-metadata-cache-off`、`negative-dentry-reader-metadata-cache-off`、`visibility-reader-metadata-off` | 普通用例可归入一个组合，保留每个 case ID。 |
| local-read-on → local-read-on | `unlink-recreate-local-read-cache`、`rename-overwrite-local-read-cache` | 可归入一个组合。 |
| baseline → remote-cache-fill | `remote-cache-visibility`、`unlink-recreate-remote-cache` | 可归入一个组合；包含 `cache.remote_overwrite_visibility`。 |
| remote-cache-fill → remote-cache-fill | `remote-cache-shared-overwrite`、`rename-overwrite-remote-cache` | 可归入一个组合；包含 `cache.remote_shared_overwrite_visibility`、`cache.rename_overwrite_atomicity`。 |
| local-writeback → local-writeback | `rename-overwrite-writeback` | 普通 writeback 可见性用例保留；`data.writeback_restart_recovery`、`data.writeback_remote_persistence` 单列生命周期。 |
| baseline → dentry-off | `reader-vfs-dentry-off` | 独立组合。 |
| baseline → inode-off | `reader-vfs-inode-off` | 独立组合。 |
| baseline → fuse-off | `reader-fuse-off` | 独立组合。 |

上表 5 类重复签名加单客户端的 1 类，正好是当前 6 类重复。对 baseline 和 metadata-off 组合，迁移清单必须逐条展开原有 `cases` / `case_sets`，不能只按 Suite 名推断覆盖。`40-visibility.yaml` 已把同一配置的五个可见性用例分别合并到两个 Scenario，可作为这次迁移的已验证组织样例。

按当前 YAML 展开后，双客户端的完整 case ID 分配如下；括号中的用例进入独立生命周期，其余是同配置的普通用例候选：

| writer → reader | 现有 case ID |
| --- | --- |
| baseline → baseline | `meta.rename_visibility`, `meta.negative_dentry_create_publish`, `data.truncate_visibility`, `data.truncate_extend_zero_fill`, `data.fsync_visibility`, `data.close_to_open_visibility`, `meta.single_dir_create_visibility`, `meta.deep_path_functionality`, `data.unlink_recreate_visibility`, `meta.rename_overwrite_atomicity`, `meta.negative_dentry_rename_publish`, `meta.rename_recreate_old_visibility`, `meta.batch_namespace_visibility`, `meta.directory_tree_rename_visibility`, `data.append_visibility`, `data.truncate_append_visibility`; 独立：`data.chunk_boundary_partial_overwrite`, `data.remount_persistence`。 |
| baseline → metadata-off | `meta.rename_visibility`, `meta.negative_dentry_create_publish`, `meta.negative_dentry_rename_publish`, `meta.rename_recreate_old_visibility`, `meta.batch_namespace_visibility`, `meta.directory_tree_rename_visibility`, `data.append_visibility`, `data.truncate_append_visibility`。 |
| local-read-on → local-read-on | `data.unlink_recreate_visibility`, `data.close_to_open_visibility`, `meta.rename_overwrite_atomicity`。 |
| baseline → remote-cache-fill | `data.overwrite_visibility`, `cache.remote_overwrite_visibility`, `data.unlink_recreate_visibility`。 |
| remote-cache-fill → remote-cache-fill | `cache.remote_shared_overwrite_visibility`, `data.close_to_open_visibility`, `cache.rename_overwrite_atomicity`。 |
| local-writeback → local-writeback | `meta.rename_overwrite_atomicity`, `data.fsync_visibility`, `data.close_to_open_visibility`; 独立：`data.writeback_restart_recovery`, `data.writeback_remote_persistence`。 |
| baseline → dentry-off / inode-off / fuse-off | 三种组合各执行一次 `meta.negative_dentry_rename_publish`。 |

### `cache.*` 定义覆盖

`internal/cases/definitions/cache` 共 13 个定义：10 个单客户端 ID 已被上述 11 个缓存模式组合覆盖；3 个双客户端 ID 分别在 `baseline → remote-cache-fill`、`remote-cache-fill → remote-cache-fill`（两个 ID）下。`cache.rename_overwrite_atomicity` 的专门 Profile 约束没有全部声明在 definition YAML 中；配置加载器也只对一部分 cache case 做硬编码兼容校验。因此矩阵映射需显式维护，`tags` 和 `run_level` 仅作描述信息，不能作为自动调度条件。

## 建议的目标布局

按**环境 + 客户端角色形态 + 生命周期边界**组织文件；在文件内部按具体配置组合定义 Scenario，再用 Suite 聚合。建议的 40 环境目标入口为：

| 文件 | 内容 | 聚合范围 |
| --- | --- | --- |
| `40-single-client-modes.yaml` | 11 个缓存模式及 v1 二进制的 2 个单客户端组合 | 单客户端矩阵；保留单组合入口。 |
| `40-dual-client-modes.yaml` | 9 种 writer/reader 参数组合下的普通 cache、data、meta 用例 | 双客户端普通用例矩阵；保留单组合入口。 |
| `40-lifecycle-modes.yaml` | 重挂载、客户端重启、恢复或需独立观测的用例 | 各自独立 Scenario，避免其副作用影响后续普通用例。 |

迁移时**移动**既有定义和端口，不在新旧文件中同时保留相同运行单元；随后删除已迁走的旧入口，更新命令示例与测试。旧 Suite 名如需保留，只能作为引用同文件 Scenario 的兼容入口，且其覆盖范围发生变化时必须更换 `coverage_version`。不能让一个 Scenario 在 cases 之间切换 Profile。单文件中的 `*-all` 仅表示该文件的聚合范围；如果将来必须一次命令跨三个文件运行，应另行设计跨文件清单/编排，而不是复制配置组合。

这种布局优于按三类缓存标签建三个文件，因为同一组合还涉及 `fill`、`enable_stage`、`enable_cache`、二进制、读写角色和元数据缓存。它也避免一个超大 YAML 共用单一 `run.timeout`：不同文件可给普通单客户端、双客户端和恢复用例分别设定预算。

## 迁移和验收规则

1. 生成机器可检查的“旧文件/Suite/Scenario → 新文件/Scenario → 有效 Profile/角色/用例”对照表；按实际展开的 case ID 比较，记录有意消除的重复入口，不能丢 case。旧覆盖版本和报告仍作为历史证据，新组合用新的覆盖版本。
2. 先迁单客户端组合，保留 11 种模式的参数、顺序和各自专项路径用例；把 v1 二进制组合显式标识。迁移双客户端普通组合时，逐条评估 case 间是否依赖干净缓存、全局指标或收敛窗口；遇到冲突就保持独立 Scenario，即使配置签名相同。
3. `data.chunk_boundary_partial_overwrite`、`data.remount_persistence`、`data.writeback_restart_recovery`、`data.writeback_remote_persistence` 走 Runner 的重挂载路径，默认各占独立 Scenario。写回和缓存路径用例涉及计数器及异步回刷，实际合并前还需核对清理与稳定窗口。
4. 校验每个新 Suite 的 Profile/角色/用例适配、端口唯一、严格覆盖与聚合顺序；执行 `plan` 和本地测试，再分别在 40 集群运行单组合及聚合入口并核对 Prepare/Close 次数、报告的有效配置和结果。仅本地配置测试不能证明集群路径或性能指标正确。
5. 11 个缓存模式目前的 `-config-v1` 覆盖只证明已有客户端路径检查，不等于旧参考用例的对象存储上传、回源和 `used_bytes` 全覆盖。迁移不能顺便把覆盖版本或说明改成“完整等价”。

## 实施边界

本设计使用现有 v2 Scenario/Suite 语义，不要求自动根据 case metadata 选配置，也不要求改 Runner 生命周期。跨文件聚合、Attached 环境的配置识别以及新的声明式 case/Profile 约束属于后续独立设计。实施前应先形成逐 case 的迁移对照和测试计划，再改 YAML 与文档。
