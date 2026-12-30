# 功能、用例与挂载组合

由 `tools/check_dev_modules.py --write` 生成。统计 40 全量清单的去重场景。一个用例可以属于多个功能，各行不能相加。快测候选需继续匹配环境，同一功能默认只选一个可用候选。详见[选测说明](../dev-selftest.md#按功能选测)。

| 功能 | 名称 | 用例 | 场景 | 常规 | 快测候选 |
|---|---|---:|---:|---:|---:|
| [append](#append) | 追加写 | 7 | 17 | 17 | 1 |
| [cache-capacity](#cache-capacity) | 缓存容量与水位 | 7 | 7 | 5 | 0 |
| [cache-fill](#cache-fill) | 远端填充 | 9 | 12 | 12 | 1 |
| [cache-member](#cache-member) | 缓存成员管理 | 12 | 14 | 4 | 0 |
| [cache-node-read](#cache-node-read) | 节点冷热读 | 2 | 2 | 2 | 1 |
| [cache-refresh](#cache-refresh) | 缓存刷新 | 24 | 26 | 26 | 2 |
| [chunk-boundary](#chunk-boundary) | 跨块读写 | 8 | 15 | 15 | 1 |
| [close-to-open](#close-to-open) | 关闭重开可见性 | 13 | 43 | 43 | 1 |
| [dentry-cache](#dentry-cache) | 目录项缓存可见性 | 9 | 25 | 25 | 1 |
| [dirstat](#dirstat) | 目录统计 | 3 | 3 | 0 | 0 |
| [fsync](#fsync) | 文件同步可见性 | 12 | 20 | 16 | 2 |
| [hardlink](#hardlink) | 硬链接 | 12 | 15 | 15 | 1 |
| [layered-cache](#layered-cache) | 分层缓存 | 6 | 6 | 6 | 1 |
| [local-cache](#local-cache) | 本地读缓存 | 14 | 14 | 14 | 4 |
| [open-fd](#open-fd) | 打开句柄语义 | 15 | 16 | 16 | 1 |
| [overwrite](#overwrite) | 覆盖写 | 45 | 109 | 108 | 6 |
| [permission](#permission) | 权限变更与拒绝 | 13 | 15 | 15 | 1 |
| [quota](#quota) | 配额限制 | 5 | 5 | 0 | 0 |
| [readdir](#readdir) | 目录读取 | 6 | 9 | 9 | 1 |
| [remote-cache](#remote-cache) | 远端访问 | 30 | 39 | 39 | 6 |
| [remount](#remount) | 重挂后持久性 | 3 | 3 | 3 | 1 |
| [rename](#rename) | 改名及覆盖 | 46 | 88 | 87 | 8 |
| [sparse-file](#sparse-file) | 稀疏文件 | 5 | 10 | 10 | 1 |
| [subdir-mount](#subdir-mount) | 子目录挂载 | 4 | 4 | 4 | 1 |
| [symlink](#symlink) | 符号链接 | 2 | 2 | 2 | 1 |
| [trash](#trash) | 回收站 | 1 | 1 | 0 | 0 |
| [truncate](#truncate) | 截断与扩展 | 34 | 76 | 76 | 1 |
| [unlink](#unlink) | 删除及重建 | 21 | 34 | 34 | 3 |
| [warmup](#warmup) | 预热 | 1 | 1 | 0 | 0 |
| [writeback](#writeback) | 写回 | 20 | 23 | 21 | 4 |
| [writeback-recovery](#writeback-recovery) | 写回恢复 | 6 | 8 | 6 | 1 |
| [xattr](#xattr) | 扩展属性 | 9 | 9 | 9 | 1 |

## append

追加写。 核对追加内容及偏移。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| client-cache | [`cache.local_hot_append`](../../internal/cases/definitions/cache/local_hot_append.yaml) | `single.local-read.stage-on` | 常规 |
| consistency | [`data.alias_append_after_cut`](../../internal/cases/definitions/data/alias_append_after_cut.yaml) | `triple.writeback-plain-layered` | 常规 |
| consistency | [`data.append_visibility`](../../internal/cases/definitions/data/append_visibility.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| consistency | [`data.close_to_open_append_visibility`](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_append_visibility`](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_append_visibility`](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_append_visibility`](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.truncate_append_handoff`](../../internal/cases/definitions/data/truncate_append_handoff.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.truncate_append_handoff`](../../internal/cases/definitions/data/truncate_append_handoff.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.truncate_append_visibility`](../../internal/cases/definitions/data/truncate_append_visibility.yaml) | `dual.no-cache.stage-on` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-attr-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-entry-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-readdir-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-vfs-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-vfs-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.default-suffix` | 常规 |

## cache-capacity

缓存容量与水位。 验证缓存容量、目录布局或磁盘水位。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| cache-capacity | [`cache.joint_remote_capacity_cycle`](../../internal/cases/definitions/cache/joint_remote_capacity_cycle.yaml) | `single.isolated-remote.capacity-2mib` | 常规 |
| cache-capacity | [`cache_node.capacity_ratio_configuration`](../../internal/cases/definitions/cache_node/capacity_ratio_configuration.yaml) | `capacity` | 常规 |
| cache-capacity | [`cache_node.free_space_threshold_10pct`](../../internal/cases/definitions/cache_node/free_space_threshold_10pct.yaml) | `threshold-10pct` | 专项或受限 --allow-disk-fixture node-local |
| cache-capacity | [`cache_node.free_space_threshold_5pct`](../../internal/cases/definitions/cache_node/free_space_threshold_5pct.yaml) | `threshold-5pct` | 专项或受限 --allow-disk-fixture node-local |
| cache-capacity | [`cache_node.multi_cache_dirs_initialization`](../../internal/cases/definitions/cache_node/multi_cache_dirs_initialization.yaml) | `directories` | 常规 |
| cache-capacity | [`cache_node.multi_dir_independent_status`](../../internal/cases/definitions/cache_node/multi_dir_independent_status.yaml) | `directories` | 常规 |
| cache-capacity | [`cache_node.multi_dir_size_ratio_initialization`](../../internal/cases/definitions/cache_node/multi_dir_size_ratio_initialization.yaml) | `capacity` | 常规 |

## cache-fill

远端填充。 验证远端填充策略对读写路径的影响。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| cache-capacity | [`cache.joint_remote_capacity_cycle`](../../internal/cases/definitions/cache/joint_remote_capacity_cycle.yaml) | `single.isolated-remote.capacity-2mib` | 常规 |
| distributed-cache | [`cache.joint_remote_expire_refill`](../../internal/cases/definitions/cache/joint_remote_expire_refill.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.joint_remote_fill_write_read`](../../internal/cases/definitions/cache/joint_remote_fill_write_read.yaml) | `single.isolated-remote.fill-on-write` | 快测候选 2 |
| distributed-cache | [`cache.local_stage_remote_fill_false_cto_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_false_cto_read.yaml) | `single.local-stage-isolated-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_false_cto_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_false_cto_read.yaml) | `single.local-stage-shared-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_true_cto_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_true_cto_read.yaml) | `single.local-stage-isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_true_cto_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_true_cto_read.yaml) | `single.local-stage-shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.remote_group_isolation`](../../internal/cases/definitions/cache/remote_group_isolation.yaml) | `dual.split-remote.cto` | 常规 |
| distributed-cache | [`cache.remote_lazy_reuse`](../../internal/cases/definitions/cache/remote_lazy_reuse.yaml) | `dual.shared-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.remote_node_reuse`](../../internal/cases/definitions/cache/remote_node_reuse.yaml) | `dual.isolated-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.remote_read_fill_false`](../../internal/cases/definitions/cache/remote_read_fill_false.yaml) | `single.isolated-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.remote_read_fill_false`](../../internal/cases/definitions/cache/remote_read_fill_false.yaml) | `single.shared-remote.fill-on-read` | 常规 |

## cache-member

缓存成员管理。 验证成员身份、状态变更或中断恢复。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| cache-member | [`cache.member_outage_overwrite_visibility`](../../internal/cases/definitions/cache/member_outage_overwrite_visibility.yaml) | `dual.isolated-remote.fill-on-write` | 专项或受限 --allow-process-fault |
| cache-member | [`cache.member_outage_read`](../../internal/cases/definitions/cache/member_outage_read.yaml) | `single.isolated-remote.fill-on-write` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.member_delete`](../../internal/cases/definitions/cache_node/member_delete.yaml) | `members` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.member_leave`](../../internal/cases/definitions/cache_node/member_leave.yaml) | `members` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.member_list`](../../internal/cases/definitions/cache_node/member_list.yaml) | `members` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.member_list`](../../internal/cases/definitions/cache_node/member_list.yaml) | `members-startup-dingo-args` | 常规 |
| cache-member | [`cache_node.member_list`](../../internal/cases/definitions/cache_node/member_list.yaml) | `members-startup-dingo-mixed` | 常规 |
| cache-member | [`cache_node.member_unlock`](../../internal/cases/definitions/cache_node/member_unlock.yaml) | `members` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.member_weight`](../../internal/cases/definitions/cache_node/member_weight.yaml) | `members` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.sigkill_restart`](../../internal/cases/definitions/cache_node/sigkill_restart.yaml) | `members` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.sigterm_restart`](../../internal/cases/definitions/cache_node/sigterm_restart.yaml) | `members` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.start_args`](../../internal/cases/definitions/cache_node/start_args.yaml) | `members-startup-dingo-args` | 常规 |
| cache-member | [`cache_node.start_conf`](../../internal/cases/definitions/cache_node/start_conf.yaml) | `members` | 专项或受限 --allow-process-fault |
| cache-member | [`cache_node.start_mixed`](../../internal/cases/definitions/cache_node/start_mixed.yaml) | `members-startup-dingo-mixed` | 常规 |

## cache-node-read

节点冷热读。 要求节点冷读未命中与回源、热读命中且无新增回源。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| cache-capacity | [`cache.joint_remote_capacity_cycle`](../../internal/cases/definitions/cache/joint_remote_capacity_cycle.yaml) | `single.isolated-remote.capacity-2mib` | 常规 |
| distributed-cache | [`cache.joint_remote_node_read`](../../internal/cases/definitions/cache/joint_remote_node_read.yaml) | `single.isolated-remote.fill-on-read` | 快测候选 2 |

## cache-refresh

缓存刷新。 建立旧版本缓存后核对变化后的数据和读取路径。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_overwrite_refresh`](../../internal/cases/definitions/cache/joint_remote_overwrite_refresh.yaml) | `single.isolated-remote.fill-on-write` | 快测候选 4 |
| distributed-cache | [`cache.joint_remote_truncate_refresh`](../../internal/cases/definitions/cache/joint_remote_truncate_refresh.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.layered_path_isolation`](../../internal/cases/definitions/cache/layered_path_isolation.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.layered_peer_handoff`](../../internal/cases/definitions/cache/layered_peer_handoff.yaml) | `dual.layered-cache` | 常规 |
| client-cache | [`cache.local_expire_refill`](../../internal/cases/definitions/cache/local_expire_refill.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_append`](../../internal/cases/definitions/cache/local_hot_append.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_overwrite`](../../internal/cases/definitions/cache/local_hot_overwrite.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_rename_recreate`](../../internal/cases/definitions/cache/local_hot_rename_recreate.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_truncate`](../../internal/cases/definitions/cache/local_hot_truncate.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_unlink_recreate`](../../internal/cases/definitions/cache/local_hot_unlink_recreate.yaml) | `single.local-read.stage-on` | 常规 |
| distributed-cache | [`cache.refresh_layered_cycles`](../../internal/cases/definitions/cache/refresh_layered_cycles.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.refresh_layered_recreate`](../../internal/cases/definitions/cache/refresh_layered_recreate.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.refresh_layered_replace`](../../internal/cases/definitions/cache/refresh_layered_replace.yaml) | `dual.layered-cache` | 常规 |
| client-cache | [`cache.refresh_local_cycles`](../../internal/cases/definitions/cache/refresh_local_cycles.yaml) | `dual.local-read.stage-on` | 常规 |
| client-cache | [`cache.refresh_local_overwrite`](../../internal/cases/definitions/cache/refresh_local_overwrite.yaml) | `dual.local-read.stage-on` | 快测候选 2 |
| client-cache | [`cache.refresh_local_recreate`](../../internal/cases/definitions/cache/refresh_local_recreate.yaml) | `dual.local-read.stage-on` | 常规 |
| distributed-cache | [`cache.refresh_remote_cycles`](../../internal/cases/definitions/cache/refresh_remote_cycles.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.refresh_remote_replace`](../../internal/cases/definitions/cache/refresh_remote_replace.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.refresh_remote_shorten`](../../internal/cases/definitions/cache/refresh_remote_shorten.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| client-cache | [`cache.refresh_writeback_replace`](../../internal/cases/definitions/cache/refresh_writeback_replace.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| client-cache | [`cache.refresh_writeback_shorten`](../../internal/cases/definitions/cache/refresh_writeback_shorten.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| distributed-cache | [`cache.remote_path_isolation`](../../internal/cases/definitions/cache/remote_path_isolation.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.remote_path_isolation`](../../internal/cases/definitions/cache/remote_path_isolation.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`cache.remote_peer_handoff`](../../internal/cases/definitions/cache/remote_peer_handoff.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| consistency | [`cache.remote_peer_handoff`](../../internal/cases/definitions/cache/remote_peer_handoff.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| client-cache | [`cache.writeback_hot_mutation`](../../internal/cases/definitions/cache/writeback_hot_mutation.yaml) | `single.local-writeback.all-suffixes` | 常规 |

## chunk-boundary

跨块读写。 验证跨块操作的边界数据。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| io | [`data.chunk_boundary_partial_overwrite`](../../internal/cases/definitions/data/chunk_boundary_partial_overwrite.yaml) | `dual.no-cache.stage-on` | 快测候选 2 |
| consistency | [`data.chunk_cache_matrix`](../../internal/cases/definitions/data/chunk_cache_matrix.yaml) | `triple.local-read.stage-off` | 常规 |
| consistency | [`data.chunk_cache_matrix`](../../internal/cases/definitions/data/chunk_cache_matrix.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| consistency | [`data.chunk_cache_matrix`](../../internal/cases/definitions/data/chunk_cache_matrix.yaml) | `triple.same-host-local-read.stage-off` | 常规 |
| io | [`data.chunk_cut_regrow`](../../internal/cases/definitions/data/chunk_cut_regrow.yaml) | `triple.writeback-plain-layered` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `single.cto.direct` | 常规 |
| io | [`data.mixed_seam_swap`](../../internal/cases/definitions/data/mixed_seam_swap.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.mixed_seam_swap`](../../internal/cases/definitions/data/mixed_seam_swap.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.seam_handoff`](../../internal/cases/definitions/data/seam_handoff.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.seam_handoff`](../../internal/cases/definitions/data/seam_handoff.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.seeded_boundary_patches`](../../internal/cases/definitions/data/seeded_boundary_patches.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.sparse_double_seam`](../../internal/cases/definitions/data/sparse_double_seam.yaml) | `triple.writeback-plain-layered` | 常规 |

## close-to-open

关闭重开可见性。 核验写端关闭后读端重开的可见性。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| consistency | [`data.close_to_open_append_visibility`](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_append_visibility`](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_append_visibility`](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_append_visibility`](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.close_to_open_extend_visibility`](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_extend_visibility`](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_extend_visibility`](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_extend_visibility`](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.close_to_open_overwrite_visibility`](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_overwrite_visibility`](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_overwrite_visibility`](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_overwrite_visibility`](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.close_to_open_shrink_visibility`](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_shrink_visibility`](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_shrink_visibility`](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_shrink_visibility`](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.close_to_open_visibility`](../../internal/cases/definitions/data/close_to_open_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_visibility`](../../internal/cases/definitions/data/close_to_open_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_visibility`](../../internal/cases/definitions/data/close_to_open_visibility.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.close_to_open_visibility`](../../internal/cases/definitions/data/close_to_open_visibility.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| consistency | [`data.close_to_open_visibility`](../../internal/cases/definitions/data/close_to_open_visibility.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| consistency | [`data.close_to_open_visibility`](../../internal/cases/definitions/data/close_to_open_visibility.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.close_to_open_visibility`](../../internal/cases/definitions/data/close_to_open_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_visibility`](../../internal/cases/definitions/data/close_to_open_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.fdatasync_replace`](../../internal/cases/definitions/data/fdatasync_replace.yaml) | `triple.writeback-plain-layered` | 常规 |
| consistency | [`data.held_reopen_first`](../../internal/cases/definitions/data/held_reopen_first.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.mixed_tail_handoff`](../../internal/cases/definitions/data/mixed_tail_handoff.yaml) | `triple.writeback-plain-layered` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.reopen_quiet`](../../internal/cases/definitions/data/reopen_quiet.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.reopen_quiet`](../../internal/cases/definitions/data/reopen_quiet.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.reopen_quiet`](../../internal/cases/definitions/data/reopen_quiet.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.reopen_sample`](../../internal/cases/definitions/data/reopen_sample.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.reopen_sample`](../../internal/cases/definitions/data/reopen_sample.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.reopen_sample`](../../internal/cases/definitions/data/reopen_sample.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.sync_rename_close`](../../internal/cases/definitions/data/sync_rename_close.yaml) | `triple.writeback-plain-layered` | 常规 |

## dentry-cache

目录项缓存可见性。 核对已访问目录项在更新后的可见性。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| meta-cache | [`data.negative_alias_publish`](../../internal/cases/definitions/data/negative_alias_publish.yaml) | `triple.writeback-plain-layered` | 常规 |
| meta-cache | [`meta.cross_parent_reuse`](../../internal/cases/definitions/metadata/cross_parent_reuse.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.negative_dentry_create_publish`](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| meta-cache | [`meta.negative_dentry_create_publish`](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) | `dual.local-writeback.reader-fuse-attr-off` | 常规 |
| meta-cache | [`meta.negative_dentry_create_publish`](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) | `dual.local-writeback.reader-fuse-entry-off` | 常规 |
| meta-cache | [`meta.negative_dentry_create_publish`](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) | `dual.local-writeback.reader-fuse-readdir-off` | 常规 |
| meta-cache | [`meta.negative_dentry_create_publish`](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) | `dual.local-writeback.reader-vfs-dentry-off` | 常规 |
| meta-cache | [`meta.negative_dentry_create_publish`](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) | `dual.local-writeback.reader-vfs-inode-attr-off` | 常规 |
| meta-cache | [`meta.negative_dentry_create_publish`](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) | `dual.no-cache.stage-on` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-fuse-attr-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-fuse-entry-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-fuse-readdir-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-vfs-dentry-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-vfs-inode-attr-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.no-cache.reader-fuse-metadata-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.no-cache.reader-vfs-dentry-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.no-cache.reader-vfs-inode-attr-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.no-cache.stage-on` | 快测候选 2 |
| meta-cache | [`meta.publish_negative`](../../internal/cases/definitions/metadata/publish_negative.yaml) | `dual.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.publish_positive`](../../internal/cases/definitions/metadata/publish_positive.yaml) | `dual.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.rename_recreate_old_visibility`](../../internal/cases/definitions/metadata/rename_recreate_old_visibility.yaml) | `dual.no-cache.stage-on` | 常规 |
| namespace | [`meta.warm_exclusive_create`](../../internal/cases/definitions/metadata/warm_exclusive_create.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.warm_tree_replacement`](../../internal/cases/definitions/metadata/warm_tree_replacement.yaml) | `dual.layered-cache` | 常规 |
| meta-cache | [`meta.warm_tree_replacement`](../../internal/cases/definitions/metadata/warm_tree_replacement.yaml) | `dual.no-cache.stage-off` | 常规 |

## dirstat

目录统计。 验证目录统计增量或校准。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| quota-stat | [`dirstat.basic_delta_matrix`](../../internal/cases/definitions/dirstat/basic_delta_matrix.yaml) | `dirstat-control` | 专项或受限 --allow-filesystem-control |
| quota-stat | [`dirstat.recursive_reconcile`](../../internal/cases/definitions/dirstat/recursive_reconcile.yaml) | `dirstat-control` | 专项或受限 --allow-filesystem-control |
| quota-stat | [`dirstat.rename_accounting`](../../internal/cases/definitions/dirstat/rename_accounting.yaml) | `dirstat-control` | 专项或受限 --allow-filesystem-control |

## fsync

文件同步可见性。 核验 fsync 后的可见性或持久性，不含 fdatasync。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| recovery | [`data.fsync_crash_recovery`](../../internal/cases/definitions/data/fsync_crash_recovery.yaml) | `dual.local-read.stage-off` | 专项或受限 --allow-process-fault node-local |
| recovery | [`data.fsync_crash_recovery`](../../internal/cases/definitions/data/fsync_crash_recovery.yaml) | `dual.local-writeback.default-suffix` | 专项或受限 --allow-process-fault node-local |
| recovery | [`data.fsync_crash_recovery`](../../internal/cases/definitions/data/fsync_crash_recovery.yaml) | `dual.no-cache.stage-on` | 专项或受限 --allow-process-fault node-local |
| recovery | [`data.fsync_crash_recovery`](../../internal/cases/definitions/data/fsync_crash_recovery.yaml) | `dual.shared-remote.fill-on-write` | 专项或受限 --allow-process-fault node-local |
| consistency | [`data.fsync_open_sample`](../../internal/cases/definitions/data/fsync_open_sample.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.fsync_open_sample`](../../internal/cases/definitions/data/fsync_open_sample.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.fsync_two_readers`](../../internal/cases/definitions/data/fsync_two_readers.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.fsync_visibility`](../../internal/cases/definitions/data/fsync_visibility.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| consistency | [`data.fsync_visibility`](../../internal/cases/definitions/data/fsync_visibility.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| mount | [`data.random_overwrite_remount`](../../internal/cases/definitions/data/random_overwrite_remount.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| mount | [`data.random_overwrite_remount`](../../internal/cases/definitions/data/random_overwrite_remount.yaml) | `dual.no-cache.stage-off` | 常规 |
| mount | [`data.remount_persistence`](../../internal/cases/definitions/data/remount_persistence.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| namespace | [`data.rename_held_write`](../../internal/cases/definitions/data/rename_held_write.yaml) | `dual.no-cache.stage-off` | 常规 |
| io | [`data.seeded_truncate_mix`](../../internal/cases/definitions/data/seeded_truncate_mix.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| io | [`data.seeded_truncate_mix`](../../internal/cases/definitions/data/seeded_truncate_mix.yaml) | `dual.no-cache.stage-off` | 常规 |
| io | [`data.size_boundary_transitions`](../../internal/cases/definitions/data/size_boundary_transitions.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.sync_rename_close`](../../internal/cases/definitions/data/sync_rename_close.yaml) | `triple.writeback-plain-layered` | 常规 |
| consistency | [`data.truncate_append_handoff`](../../internal/cases/definitions/data/truncate_append_handoff.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.truncate_append_handoff`](../../internal/cases/definitions/data/truncate_append_handoff.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.writeback_close_history`](../../internal/cases/definitions/data/writeback_close_history.yaml) | `triple.local-writeback.history` | 常规 |

## hardlink

硬链接。 核对硬链接共享身份和生命周期。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| consistency | [`data.alias_append_after_cut`](../../internal/cases/definitions/data/alias_append_after_cut.yaml) | `triple.writeback-plain-layered` | 常规 |
| namespace | [`data.alias_patch_refresh`](../../internal/cases/definitions/data/alias_patch_refresh.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.alias_patch_refresh`](../../internal/cases/definitions/data/alias_patch_refresh.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`data.hardlink_inode_coherence`](../../internal/cases/definitions/data/hardlink_inode_coherence.yaml) | `dual.no-cache.stage-off` | 快测候选 1 |
| namespace | [`data.hardlink_open_fd_lifecycle`](../../internal/cases/definitions/data/hardlink_open_fd_lifecycle.yaml) | `dual.no-cache.stage-off` | 常规 |
| namespace | [`data.held_alias_rename`](../../internal/cases/definitions/data/held_alias_rename.yaml) | `triple.writeback-plain-layered` | 常规 |
| namespace | [`data.linked_name_reuse`](../../internal/cases/definitions/data/linked_name_reuse.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`data.negative_alias_publish`](../../internal/cases/definitions/data/negative_alias_publish.yaml) | `triple.writeback-plain-layered` | 常规 |
| namespace | [`data.replace_alias_race`](../../internal/cases/definitions/data/replace_alias_race.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.replace_alias_race`](../../internal/cases/definitions/data/replace_alias_race.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`data.replace_linked_pair`](../../internal/cases/definitions/data/replace_linked_pair.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.replace_linked_pair`](../../internal/cases/definitions/data/replace_linked_pair.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`fs.hardlink_failure_integrity`](../../internal/cases/definitions/fs/hardlink_failure_integrity.yaml) | `single.no-cache.stage-off` | 常规 |
| attr | [`metadata.alias_permission`](../../internal/cases/definitions/metadata/alias_permission.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`xattr.hardlink_inode_sharing`](../../internal/cases/definitions/xattr/hardlink_inode_sharing.yaml) | `dual.no-cache.stage-off` | 常规 |

## layered-cache

分层缓存。 验证本地和远端多层缓存路径。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.layered_path_isolation`](../../internal/cases/definitions/cache/layered_path_isolation.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.layered_peer_handoff`](../../internal/cases/definitions/cache/layered_peer_handoff.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.layered_read`](../../internal/cases/definitions/cache/layered_read.yaml) | `single.layered-cache` | 快测候选 3 |
| distributed-cache | [`cache.refresh_layered_cycles`](../../internal/cases/definitions/cache/refresh_layered_cycles.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.refresh_layered_recreate`](../../internal/cases/definitions/cache/refresh_layered_recreate.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.refresh_layered_replace`](../../internal/cases/definitions/cache/refresh_layered_replace.yaml) | `dual.layered-cache` | 常规 |

## local-cache

本地读缓存。 验证实际本地缓存加载。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.layered_read`](../../internal/cases/definitions/cache/layered_read.yaml) | `single.layered-cache` | 快测候选 3 |
| client-cache | [`cache.local_disk_read`](../../internal/cases/definitions/cache/local_disk_read.yaml) | `single.local-read.stage-on` | 快测候选 1 |
| client-cache | [`cache.local_disk_writeback_read`](../../internal/cases/definitions/cache/local_disk_writeback_read.yaml) | `single.local-writeback.all-suffixes` | 快测候选 1 |
| client-cache | [`cache.local_expire_refill`](../../internal/cases/definitions/cache/local_expire_refill.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_append`](../../internal/cases/definitions/cache/local_hot_append.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_overwrite`](../../internal/cases/definitions/cache/local_hot_overwrite.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_rename_recreate`](../../internal/cases/definitions/cache/local_hot_rename_recreate.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_truncate`](../../internal/cases/definitions/cache/local_hot_truncate.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.local_hot_unlink_recreate`](../../internal/cases/definitions/cache/local_hot_unlink_recreate.yaml) | `single.local-read.stage-on` | 常规 |
| client-cache | [`cache.refresh_local_cycles`](../../internal/cases/definitions/cache/refresh_local_cycles.yaml) | `dual.local-read.stage-on` | 常规 |
| client-cache | [`cache.refresh_local_overwrite`](../../internal/cases/definitions/cache/refresh_local_overwrite.yaml) | `dual.local-read.stage-on` | 快测候选 2 |
| client-cache | [`cache.refresh_local_recreate`](../../internal/cases/definitions/cache/refresh_local_recreate.yaml) | `dual.local-read.stage-on` | 常规 |
| client-cache | [`cache.writeback_hot_mutation`](../../internal/cases/definitions/cache/writeback_hot_mutation.yaml) | `single.local-writeback.all-suffixes` | 常规 |
| client-cache | [`cache.writeback_suffix`](../../internal/cases/definitions/cache/writeback_suffix.yaml) | `single.local-writeback.selected-suffixes` | 常规 |

## open-fd

打开句柄语义。 核对已打开句柄在路径或数据变化后的语义。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| consistency | [`data.fdatasync_replace`](../../internal/cases/definitions/data/fdatasync_replace.yaml) | `triple.writeback-plain-layered` | 常规 |
| namespace | [`data.hardlink_open_fd_lifecycle`](../../internal/cases/definitions/data/hardlink_open_fd_lifecycle.yaml) | `dual.no-cache.stage-off` | 常规 |
| namespace | [`data.held_alias_rename`](../../internal/cases/definitions/data/held_alias_rename.yaml) | `triple.writeback-plain-layered` | 常规 |
| recovery | [`data.hot_replace_held`](../../internal/cases/definitions/data/hot_replace_held.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.recreate_dual_write`](../../internal/cases/definitions/data/recreate_dual_write.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.recreate_dual_write`](../../internal/cases/definitions/data/recreate_dual_write.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.recreate_held_updates`](../../internal/cases/definitions/data/recreate_held_updates.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`data.rename_held_write`](../../internal/cases/definitions/data/rename_held_write.yaml) | `dual.no-cache.stage-off` | 常规 |
| namespace | [`data.rename_open_fd_persistence`](../../internal/cases/definitions/data/rename_open_fd_persistence.yaml) | `dual.no-cache.stage-off` | 快测候选 3 |
| consistency | [`data.replace_held_updates`](../../internal/cases/definitions/data/replace_held_updates.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`data.truncate_open_fd_visibility`](../../internal/cases/definitions/data/truncate_open_fd_visibility.yaml) | `dual.no-cache.stage-off` | 常规 |
| namespace | [`data.unlink_open_fd`](../../internal/cases/definitions/data/unlink_open_fd.yaml) | `dual.no-cache.stage-on` | 常规 |
| recovery | [`data.writeback_rename_held_fd`](../../internal/cases/definitions/data/writeback_rename_held_fd.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| io | [`fs.open_offsets_eof`](../../internal/cases/definitions/fs/open_offsets_eof.yaml) | `single.no-cache.stage-off` | 常规 |
| namespace | [`meta.replace_open_snapshot`](../../internal/cases/definitions/metadata/replace_open_snapshot.yaml) | `dual.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.unlink_open_race`](../../internal/cases/definitions/metadata/unlink_open_race.yaml) | `dual.no-cache.stage-off` | 常规 |

## overwrite

覆盖写。 验证已有数据覆盖后的内容或可见性。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_overwrite_refresh`](../../internal/cases/definitions/cache/joint_remote_overwrite_refresh.yaml) | `single.isolated-remote.fill-on-write` | 快测候选 4 |
| distributed-cache | [`cache.layered_path_isolation`](../../internal/cases/definitions/cache/layered_path_isolation.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.layered_peer_handoff`](../../internal/cases/definitions/cache/layered_peer_handoff.yaml) | `dual.layered-cache` | 常规 |
| client-cache | [`cache.local_hot_overwrite`](../../internal/cases/definitions/cache/local_hot_overwrite.yaml) | `single.local-read.stage-on` | 常规 |
| cache-member | [`cache.member_outage_overwrite_visibility`](../../internal/cases/definitions/cache/member_outage_overwrite_visibility.yaml) | `dual.isolated-remote.fill-on-write` | 专项或受限 --allow-process-fault |
| client-cache | [`cache.refresh_local_cycles`](../../internal/cases/definitions/cache/refresh_local_cycles.yaml) | `dual.local-read.stage-on` | 常规 |
| client-cache | [`cache.refresh_local_overwrite`](../../internal/cases/definitions/cache/refresh_local_overwrite.yaml) | `dual.local-read.stage-on` | 快测候选 2 |
| distributed-cache | [`cache.remote_path_isolation`](../../internal/cases/definitions/cache/remote_path_isolation.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.remote_path_isolation`](../../internal/cases/definitions/cache/remote_path_isolation.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`cache.remote_peer_handoff`](../../internal/cases/definitions/cache/remote_peer_handoff.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| consistency | [`cache.remote_peer_handoff`](../../internal/cases/definitions/cache/remote_peer_handoff.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| namespace | [`data.alias_patch_refresh`](../../internal/cases/definitions/data/alias_patch_refresh.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.alias_patch_refresh`](../../internal/cases/definitions/data/alias_patch_refresh.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.chunk_boundary_partial_overwrite`](../../internal/cases/definitions/data/chunk_boundary_partial_overwrite.yaml) | `dual.no-cache.stage-on` | 快测候选 2 |
| consistency | [`data.chunk_remote_first`](../../internal/cases/definitions/data/chunk_remote_first.yaml) | `triple.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_chunk_visibility`](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.close_to_open_overwrite_visibility`](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_overwrite_visibility`](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_overwrite_visibility`](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_overwrite_visibility`](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.fsync_open_sample`](../../internal/cases/definitions/data/fsync_open_sample.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.fsync_open_sample`](../../internal/cases/definitions/data/fsync_open_sample.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.layered-cache` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.local-read.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.generation_invalidation_matrix`](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | `triple.layered-cache` | 常规 |
| consistency | [`data.generation_invalidation_matrix`](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| consistency | [`data.held_reopen_first`](../../internal/cases/definitions/data/held_reopen_first.yaml) | `dual.no-cache.stage-off` | 常规 |
| io | [`data.mixed_seam_swap`](../../internal/cases/definitions/data/mixed_seam_swap.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.mixed_seam_swap`](../../internal/cases/definitions/data/mixed_seam_swap.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.mixed_tail_handoff`](../../internal/cases/definitions/data/mixed_tail_handoff.yaml) | `triple.writeback-plain-layered` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.local-read.stage-on` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.local-stage-shared-remote.fill-on-read` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.local-stage-shared-remote.fill-on-write` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.local-stage-shared-remote.writeback-fill-off` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.local-stage-shared-remote.writeback-fill-on` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.local-writeback.all-suffixes` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.no-cache.stage-on` | 快测候选 1 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.shared-remote.fill-on-read` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.shared-remote.fill-on-write` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.shared-remote.writeback-fill-off` | 常规 |
| io | [`data.overwrite`](../../internal/cases/definitions/data/overwrite.yaml) | `single.shared-remote.writeback-fill-on` | 常规 |
| consistency | [`data.overwrite_read_race`](../../internal/cases/definitions/data/overwrite_read_race.yaml) | `triple.no-cache.stage-off` | 快测候选 4 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.overwrite_reopen_visibility`](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.overwrite_visibility`](../../internal/cases/definitions/data/overwrite_visibility.yaml) | `dual.local-read.stage-off` | 快测候选 3 |
| consistency | [`data.overwrite_visibility`](../../internal/cases/definitions/data/overwrite_visibility.yaml) | `dual.writer-no-cache.reader-shared-remote` | 常规 |
| recovery | [`data.random_overwrite_drained`](../../internal/cases/definitions/data/random_overwrite_drained.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| mount | [`data.random_overwrite_remount`](../../internal/cases/definitions/data/random_overwrite_remount.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| mount | [`data.random_overwrite_remount`](../../internal/cases/definitions/data/random_overwrite_remount.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.recreate_dual_write`](../../internal/cases/definitions/data/recreate_dual_write.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.recreate_dual_write`](../../internal/cases/definitions/data/recreate_dual_write.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.remote_cache_overwrite_visibility`](../../internal/cases/definitions/data/remote_cache_overwrite_visibility.yaml) | `dual.isolated-remote.cto` | 常规 |
| consistency | [`data.remote_cache_overwrite_visibility`](../../internal/cases/definitions/data/remote_cache_overwrite_visibility.yaml) | `dual.writer-no-cache.reader-shared-remote` | 常规 |
| consistency | [`data.remote_shared_cache_overwrite_visibility`](../../internal/cases/definitions/data/remote_shared_cache_overwrite_visibility.yaml) | `dual.isolated-remote.cto` | 常规 |
| consistency | [`data.remote_shared_cache_overwrite_visibility`](../../internal/cases/definitions/data/remote_shared_cache_overwrite_visibility.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.reopen_quiet`](../../internal/cases/definitions/data/reopen_quiet.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.reopen_quiet`](../../internal/cases/definitions/data/reopen_quiet.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.reopen_quiet`](../../internal/cases/definitions/data/reopen_quiet.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.reopen_sample`](../../internal/cases/definitions/data/reopen_sample.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.reopen_sample`](../../internal/cases/definitions/data/reopen_sample.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.reopen_sample`](../../internal/cases/definitions/data/reopen_sample.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| namespace | [`data.replace_alias_race`](../../internal/cases/definitions/data/replace_alias_race.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.replace_alias_race`](../../internal/cases/definitions/data/replace_alias_race.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.rotate_then_patch`](../../internal/cases/definitions/data/rotate_then_patch.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.rotate_then_patch`](../../internal/cases/definitions/data/rotate_then_patch.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.same_page_writes`](../../internal/cases/definitions/data/same_page_writes.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.same_page_writes`](../../internal/cases/definitions/data/same_page_writes.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.seam_handoff`](../../internal/cases/definitions/data/seam_handoff.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.seam_handoff`](../../internal/cases/definitions/data/seam_handoff.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.seeded_boundary_patches`](../../internal/cases/definitions/data/seeded_boundary_patches.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.seeded_truncate_mix`](../../internal/cases/definitions/data/seeded_truncate_mix.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| io | [`data.seeded_truncate_mix`](../../internal/cases/definitions/data/seeded_truncate_mix.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| io | [`data.shrink_prefix_race`](../../internal/cases/definitions/data/shrink_prefix_race.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.shrink_prefix_race`](../../internal/cases/definitions/data/shrink_prefix_race.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.sliding_handoff`](../../internal/cases/definitions/data/sliding_handoff.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.sliding_handoff`](../../internal/cases/definitions/data/sliding_handoff.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.truncate_patch_cycles`](../../internal/cases/definitions/data/truncate_patch_cycles.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.truncate_patch_cycles`](../../internal/cases/definitions/data/truncate_patch_cycles.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.write_during_read_consistency`](../../internal/cases/definitions/data/write_during_read_consistency.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.writer_return`](../../internal/cases/definitions/data/writer_return.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.writer_return`](../../internal/cases/definitions/data/writer_return.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-attr-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-entry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-inode-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-readdir-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-vfs-dentry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-vfs-inode-attr-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-dentry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-inode-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-vfs-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-vfs-off` | 常规 |
| attr | [`metadata.mtime_cross_client`](../../internal/cases/definitions/metadata/mtime_cross_client.yaml) | `triple.no-cache.stage-off` | 常规 |

## permission

权限变更与拒绝。 检查访问授权、拒绝和权限变更。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| namespace | [`data.deep_tree_move`](../../internal/cases/definitions/data/deep_tree_move.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.deep_tree_move`](../../internal/cases/definitions/data/deep_tree_move.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`data.negative_alias_publish`](../../internal/cases/definitions/data/negative_alias_publish.yaml) | `triple.writeback-plain-layered` | 常规 |
| attr | [`metadata.access_revocation`](../../internal/cases/definitions/metadata/access_revocation.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`metadata.alias_permission`](../../internal/cases/definitions/metadata/alias_permission.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`metadata.creation_mask`](../../internal/cases/definitions/metadata/creation_mask.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`metadata.ctime_cross_client`](../../internal/cases/definitions/metadata/ctime_cross_client.yaml) | `dual.no-cache.stage-off-reader-fuse-metadata-off` | 常规 |
| attr | [`metadata.ctime_cross_client`](../../internal/cases/definitions/metadata/ctime_cross_client.yaml) | `triple.no-cache.stage-off` | 常规 |
| attr | [`metadata.denied_mutations`](../../internal/cases/definitions/metadata/denied_mutations.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`metadata.directory_access_cycle`](../../internal/cases/definitions/metadata/directory_access_cycle.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`metadata.directory_attr_roundtrip`](../../internal/cases/definitions/metadata/directory_attr_roundtrip.yaml) | `triple.no-cache.stage-off` | 常规 |
| attr | [`metadata.group_mask`](../../internal/cases/definitions/metadata/group_mask.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`metadata.permission_change_visibility`](../../internal/cases/definitions/metadata/permission_change_visibility.yaml) | `triple.no-cache.stage-off` | 快测候选 1 |
| namespace | [`metadata.replace_permission`](../../internal/cases/definitions/metadata/replace_permission.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`metadata.setgid_directory`](../../internal/cases/definitions/metadata/setgid_directory.yaml) | `dual.no-cache.stage-off` | 常规 |

## quota

配额限制。 验证配额边界、记账及回收。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| quota-stat | [`quota.cross_directory_move_accounting`](../../internal/cases/definitions/quota/cross_directory_move_accounting.yaml) | `quota-control` | 专项或受限 unsupported --allow-filesystem-control |
| quota-stat | [`quota.fs_capacity_boundary`](../../internal/cases/definitions/quota/fs_capacity_boundary.yaml) | `quota-control` | 专项或受限 unsupported --allow-filesystem-control |
| quota-stat | [`quota.fs_inode_boundary`](../../internal/cases/definitions/quota/fs_inode_boundary.yaml) | `quota-control` | 专项或受限 unsupported --allow-filesystem-control |
| quota-stat | [`quota.mutation_reclaim_matrix`](../../internal/cases/definitions/quota/mutation_reclaim_matrix.yaml) | `quota-control` | 专项或受限 unsupported --allow-filesystem-control |
| quota-stat | [`quota.subdir_capacity_inode_matrix`](../../internal/cases/definitions/quota/subdir_capacity_inode_matrix.yaml) | `quota-control` | 专项或受限 unsupported --allow-filesystem-control |

## readdir

目录读取。 核对目录遍历结果、分页或一致性。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| namespace | [`meta.batch_namespace_visibility`](../../internal/cases/definitions/metadata/batch_namespace_visibility.yaml) | `dual.no-cache.stage-on` | 常规 |
| meta-cache | [`meta.publish_peer_changes`](../../internal/cases/definitions/metadata/publish_peer_changes.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`meta.readdir_mutation`](../../internal/cases/definitions/metadata/readdir_mutation.yaml) | `dual.local-read.stage-off` | 常规 |
| namespace | [`meta.readdir_mutation`](../../internal/cases/definitions/metadata/readdir_mutation.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| namespace | [`meta.readdir_mutation`](../../internal/cases/definitions/metadata/readdir_mutation.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| namespace | [`meta.readdir_mutation`](../../internal/cases/definitions/metadata/readdir_mutation.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| namespace | [`meta.readdir_pagination_large_dir`](../../internal/cases/definitions/metadata/readdir_pagination_large_dir.yaml) | `dual.no-cache.stage-on` | 常规 |
| namespace | [`meta.rmdir_create_race`](../../internal/cases/definitions/metadata/rmdir_create_race.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`metadata.readdir_stat_manifest_consistency`](../../internal/cases/definitions/metadata/readdir_stat_manifest_consistency.yaml) | `triple.no-cache.stage-off` | 常规 |

## remote-cache

远端访问。 核验远端缓存访问路径或远端读写计数。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_delete_recreate`](../../internal/cases/definitions/cache/joint_remote_delete_recreate.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.joint_remote_direct_read`](../../internal/cases/definitions/cache/joint_remote_direct_read.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.joint_remote_expire_refill`](../../internal/cases/definitions/cache/joint_remote_expire_refill.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.joint_remote_fill_write_read`](../../internal/cases/definitions/cache/joint_remote_fill_write_read.yaml) | `single.isolated-remote.fill-on-write` | 快测候选 2 |
| distributed-cache | [`cache.joint_remote_lazy_fill_read`](../../internal/cases/definitions/cache/joint_remote_lazy_fill_read.yaml) | `single.isolated-remote.fill-on-read` | 快测候选 1 |
| distributed-cache | [`cache.joint_remote_node_read`](../../internal/cases/definitions/cache/joint_remote_node_read.yaml) | `single.isolated-remote.fill-on-read` | 快测候选 2 |
| distributed-cache | [`cache.joint_remote_overwrite_refresh`](../../internal/cases/definitions/cache/joint_remote_overwrite_refresh.yaml) | `single.isolated-remote.fill-on-write` | 快测候选 4 |
| distributed-cache | [`cache.joint_remote_remount_persistence`](../../internal/cases/definitions/cache/joint_remote_remount_persistence.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.joint_remote_rename_visibility`](../../internal/cases/definitions/cache/joint_remote_rename_visibility.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.joint_remote_repeated_hit`](../../internal/cases/definitions/cache/joint_remote_repeated_hit.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.joint_remote_truncate_refresh`](../../internal/cases/definitions/cache/joint_remote_truncate_refresh.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.layered_read`](../../internal/cases/definitions/cache/layered_read.yaml) | `single.layered-cache` | 快测候选 3 |
| distributed-cache | [`cache.local_stage_remote_fill_false_cto_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_false_cto_read.yaml) | `single.local-stage-isolated-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_false_cto_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_false_cto_read.yaml) | `single.local-stage-shared-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_false_writeback_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_false_writeback_read.yaml) | `single.local-stage-shared-remote.writeback-fill-off` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_true_cto_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_true_cto_read.yaml) | `single.local-stage-isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_true_cto_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_true_cto_read.yaml) | `single.local-stage-shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_true_writeback_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_true_writeback_read.yaml) | `single.local-stage-shared-remote.writeback-fill-on` | 常规 |
| distributed-cache | [`cache.refresh_remote_cycles`](../../internal/cases/definitions/cache/refresh_remote_cycles.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.refresh_remote_replace`](../../internal/cases/definitions/cache/refresh_remote_replace.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.refresh_remote_shorten`](../../internal/cases/definitions/cache/refresh_remote_shorten.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.remote_group_isolation`](../../internal/cases/definitions/cache/remote_group_isolation.yaml) | `dual.split-remote.cto` | 常规 |
| distributed-cache | [`cache.remote_lazy_reuse`](../../internal/cases/definitions/cache/remote_lazy_reuse.yaml) | `dual.shared-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.remote_node_reuse`](../../internal/cases/definitions/cache/remote_node_reuse.yaml) | `dual.isolated-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.remote_path_isolation`](../../internal/cases/definitions/cache/remote_path_isolation.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.remote_path_isolation`](../../internal/cases/definitions/cache/remote_path_isolation.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`cache.remote_peer_handoff`](../../internal/cases/definitions/cache/remote_peer_handoff.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| consistency | [`cache.remote_peer_handoff`](../../internal/cases/definitions/cache/remote_peer_handoff.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.remote_read`](../../internal/cases/definitions/cache/remote_read.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.remote_read`](../../internal/cases/definitions/cache/remote_read.yaml) | `single.shared-remote.fill-on-write` | 快测候选 3 |
| distributed-cache | [`cache.remote_read_fill_false`](../../internal/cases/definitions/cache/remote_read_fill_false.yaml) | `single.isolated-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.remote_read_fill_false`](../../internal/cases/definitions/cache/remote_read_fill_false.yaml) | `single.shared-remote.fill-on-read` | 常规 |
| distributed-cache | [`cache.remote_writeback_read`](../../internal/cases/definitions/cache/remote_writeback_read.yaml) | `single.shared-remote.writeback-fill-off` | 常规 |
| distributed-cache | [`cache.remote_writeback_read`](../../internal/cases/definitions/cache/remote_writeback_read.yaml) | `single.shared-remote.writeback-fill-on` | 常规 |
| consistency | [`data.chunk_remote_first`](../../internal/cases/definitions/data/chunk_remote_first.yaml) | `triple.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.remote_cache_overwrite_visibility`](../../internal/cases/definitions/data/remote_cache_overwrite_visibility.yaml) | `dual.isolated-remote.cto` | 常规 |
| consistency | [`data.remote_cache_overwrite_visibility`](../../internal/cases/definitions/data/remote_cache_overwrite_visibility.yaml) | `dual.writer-no-cache.reader-shared-remote` | 常规 |
| consistency | [`data.remote_shared_cache_overwrite_visibility`](../../internal/cases/definitions/data/remote_shared_cache_overwrite_visibility.yaml) | `dual.isolated-remote.cto` | 常规 |
| consistency | [`data.remote_shared_cache_overwrite_visibility`](../../internal/cases/definitions/data/remote_shared_cache_overwrite_visibility.yaml) | `dual.shared-remote.fill-on-write` | 常规 |

## remount

重挂后持久性。 核对重新挂载后的数据或目录状态。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_remount_persistence`](../../internal/cases/definitions/cache/joint_remote_remount_persistence.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| mount | [`data.remount_persistence`](../../internal/cases/definitions/data/remount_persistence.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| mount | [`mount_subdir.remount_persistence`](../../internal/cases/definitions/mount_subdir/remount_persistence.yaml) | `subdir-scope` | 常规 |

## rename

改名及覆盖。 核对改名后的身份、可见性、完整性或错误语义。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_rename_visibility`](../../internal/cases/definitions/cache/joint_remote_rename_visibility.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| client-cache | [`cache.local_hot_rename_recreate`](../../internal/cases/definitions/cache/local_hot_rename_recreate.yaml) | `single.local-read.stage-on` | 常规 |
| namespace | [`data.deep_tree_move`](../../internal/cases/definitions/data/deep_tree_move.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.deep_tree_move`](../../internal/cases/definitions/data/deep_tree_move.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.fdatasync_replace`](../../internal/cases/definitions/data/fdatasync_replace.yaml) | `triple.writeback-plain-layered` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.layered-cache` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.local-read.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.generation_invalidation_matrix`](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | `triple.layered-cache` | 常规 |
| consistency | [`data.generation_invalidation_matrix`](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| namespace | [`data.held_alias_rename`](../../internal/cases/definitions/data/held_alias_rename.yaml) | `triple.writeback-plain-layered` | 常规 |
| io | [`data.mixed_seam_swap`](../../internal/cases/definitions/data/mixed_seam_swap.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.mixed_seam_swap`](../../internal/cases/definitions/data/mixed_seam_swap.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`data.rename_held_write`](../../internal/cases/definitions/data/rename_held_write.yaml) | `dual.no-cache.stage-off` | 常规 |
| namespace | [`data.rename_open_fd_persistence`](../../internal/cases/definitions/data/rename_open_fd_persistence.yaml) | `dual.no-cache.stage-off` | 快测候选 3 |
| namespace | [`data.replace_alias_race`](../../internal/cases/definitions/data/replace_alias_race.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.replace_alias_race`](../../internal/cases/definitions/data/replace_alias_race.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.replace_held_updates`](../../internal/cases/definitions/data/replace_held_updates.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`data.replace_linked_pair`](../../internal/cases/definitions/data/replace_linked_pair.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| namespace | [`data.replace_linked_pair`](../../internal/cases/definitions/data/replace_linked_pair.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.rotate_then_patch`](../../internal/cases/definitions/data/rotate_then_patch.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.rotate_then_patch`](../../internal/cases/definitions/data/rotate_then_patch.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.sync_rename_close`](../../internal/cases/definitions/data/sync_rename_close.yaml) | `triple.writeback-plain-layered` | 常规 |
| recovery | [`data.writeback_rename_held_fd`](../../internal/cases/definitions/data/writeback_rename_held_fd.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| recovery | [`data.writeback_rename_publish`](../../internal/cases/definitions/data/writeback_rename_publish.yaml) | `dual.local-writeback.default-suffix` | 快测候选 4 |
| quota-stat | [`dirstat.rename_accounting`](../../internal/cases/definitions/dirstat/rename_accounting.yaml) | `dirstat-control` | 专项或受限 --allow-filesystem-control |
| namespace | [`fs.cross_parent_lifecycle`](../../internal/cases/definitions/fs/cross_parent_lifecycle.yaml) | `single.no-cache.stage-off` | 常规 |
| namespace | [`fs.rename_nonempty_integrity`](../../internal/cases/definitions/fs/rename_nonempty_integrity.yaml) | `single.no-cache.stage-off` | 快测候选 3 |
| namespace | [`meta.batch_namespace_visibility`](../../internal/cases/definitions/metadata/batch_namespace_visibility.yaml) | `dual.no-cache.stage-on` | 常规 |
| namespace | [`meta.cross_parent_replace_read`](../../internal/cases/definitions/metadata/cross_parent_replace_read.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.cross_parent_reuse`](../../internal/cases/definitions/metadata/cross_parent_reuse.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`meta.cross_parent_subtree`](../../internal/cases/definitions/metadata/cross_parent_subtree.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`meta.deep_path_functionality`](../../internal/cases/definitions/metadata/deep_path_functionality.yaml) | `dual.no-cache.stage-on` | 常规 |
| meta-cache | [`meta.directory_publish_cold`](../../internal/cases/definitions/metadata/directory_publish_cold.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.directory_publish_participant`](../../internal/cases/definitions/metadata/directory_publish_participant.yaml) | `dual.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.directory_publish_participant`](../../internal/cases/definitions/metadata/directory_publish_participant.yaml) | `dual.no-cache.stage-off-reader-fuse-metadata-off` | 常规 |
| namespace | [`meta.directory_tree_rename_visibility`](../../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml) | `dual.no-cache.stage-on` | 常规 |
| namespace | [`meta.directory_tree_rename_visibility`](../../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-fuse-attr-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-fuse-entry-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-fuse-readdir-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-vfs-dentry-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.local-writeback.reader-vfs-inode-attr-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.no-cache.reader-fuse-metadata-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.no-cache.reader-vfs-dentry-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.no-cache.reader-vfs-inode-attr-off` | 常规 |
| meta-cache | [`meta.negative_dentry_rename_publish`](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | `dual.no-cache.stage-on` | 快测候选 2 |
| namespace | [`meta.parallel_rename`](../../internal/cases/definitions/metadata/parallel_rename.yaml) | `triple.no-cache.stage-off` | 快测候选 3 |
| meta-cache | [`meta.publish_peer_changes`](../../internal/cases/definitions/metadata/publish_peer_changes.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`meta.remote_cache_rename_overwrite_atomicity`](../../internal/cases/definitions/metadata/remote_cache_rename_overwrite_atomicity.yaml) | `dual.isolated-remote.cto` | 常规 |
| namespace | [`meta.remote_cache_rename_overwrite_atomicity`](../../internal/cases/definitions/metadata/remote_cache_rename_overwrite_atomicity.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-attr-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-entry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-inode-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-readdir-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-vfs-dentry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-vfs-inode-attr-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-dentry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-inode-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-vfs-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-vfs-off` | 常规 |
| namespace | [`meta.rename_overwrite_atomicity`](../../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml) | `dual.local-read.stage-off` | 常规 |
| namespace | [`meta.rename_overwrite_atomicity`](../../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| namespace | [`meta.rename_overwrite_atomicity`](../../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml) | `dual.no-cache.stage-on` | 常规 |
| namespace | [`meta.rename_overwrite_strict`](../../internal/cases/definitions/metadata/rename_overwrite_strict.yaml) | `dual.no-cache.strict-rename` | 常规 |
| meta-cache | [`meta.rename_recreate_old_visibility`](../../internal/cases/definitions/metadata/rename_recreate_old_visibility.yaml) | `dual.no-cache.stage-on` | 常规 |
| namespace | [`meta.rename_unlink_race`](../../internal/cases/definitions/metadata/rename_unlink_race.yaml) | `triple.no-cache.stage-off` | 快测候选 4 |
| meta-cache | [`meta.rename_visibility`](../../internal/cases/definitions/metadata/rename_visibility.yaml) | `dual.no-cache.stage-off-reader-fuse-metadata-off` | 常规 |
| meta-cache | [`meta.rename_visibility`](../../internal/cases/definitions/metadata/rename_visibility.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| namespace | [`meta.replace_open_snapshot`](../../internal/cases/definitions/metadata/replace_open_snapshot.yaml) | `dual.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.warm_tree_replacement`](../../internal/cases/definitions/metadata/warm_tree_replacement.yaml) | `dual.layered-cache` | 常规 |
| meta-cache | [`meta.warm_tree_replacement`](../../internal/cases/definitions/metadata/warm_tree_replacement.yaml) | `dual.no-cache.stage-off` | 常规 |
| namespace | [`metadata.rename_overwrite_identity`](../../internal/cases/definitions/metadata/rename_overwrite_identity.yaml) | `triple.no-cache.stage-off` | 快测候选 2 |
| namespace | [`metadata.replace_permission`](../../internal/cases/definitions/metadata/replace_permission.yaml) | `dual.no-cache.stage-off` | 常规 |
| mount | [`mount_subdir.rename_boundary_visibility`](../../internal/cases/definitions/mount_subdir/rename_boundary_visibility.yaml) | `subdir-nested` | 常规 |
| attr | [`xattr.cross_directory_move_preservation`](../../internal/cases/definitions/xattr/cross_directory_move_preservation.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`xattr.rename_preservation`](../../internal/cases/definitions/xattr/rename_preservation.yaml) | `dual.no-cache.stage-off` | 常规 |

## sparse-file

稀疏文件。 验证稀疏区间和空洞读取。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| io | [`data.chunk_cut_regrow`](../../internal/cases/definitions/data/chunk_cut_regrow.yaml) | `triple.writeback-plain-layered` | 常规 |
| io | [`data.shrink_sparse_patch`](../../internal/cases/definitions/data/shrink_sparse_patch.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.shrink_sparse_patch`](../../internal/cases/definitions/data/shrink_sparse_patch.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.sparse_double_seam`](../../internal/cases/definitions/data/sparse_double_seam.yaml) | `triple.writeback-plain-layered` | 常规 |
| io | [`data.sparse_seek_write`](../../internal/cases/definitions/data/sparse_seek_write.yaml) | `dual.local-read.stage-off` | 常规 |
| io | [`data.sparse_seek_write`](../../internal/cases/definitions/data/sparse_seek_write.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| io | [`data.sparse_seek_write`](../../internal/cases/definitions/data/sparse_seek_write.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| io | [`data.sparse_seek_write`](../../internal/cases/definitions/data/sparse_seek_write.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| io | [`data.truncate_patch_cycles`](../../internal/cases/definitions/data/truncate_patch_cycles.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.truncate_patch_cycles`](../../internal/cases/definitions/data/truncate_patch_cycles.yaml) | `triple.no-cache.stage-off` | 常规 |

## subdir-mount

子目录挂载。 核对子目录映射、隔离或发布行为。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| mount | [`mount_subdir.bidirectional_visibility`](../../internal/cases/definitions/mount_subdir/bidirectional_visibility.yaml) | `subdir-scope` | 快测候选 1 |
| mount | [`mount_subdir.nested_mapping`](../../internal/cases/definitions/mount_subdir/nested_mapping.yaml) | `subdir-nested` | 常规 |
| mount | [`mount_subdir.remount_persistence`](../../internal/cases/definitions/mount_subdir/remount_persistence.yaml) | `subdir-scope` | 常规 |
| mount | [`mount_subdir.rename_boundary_visibility`](../../internal/cases/definitions/mount_subdir/rename_boundary_visibility.yaml) | `subdir-nested` | 常规 |

## symlink

符号链接。 验证符号链接解析、断链或循环。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| namespace | [`data.symlink_semantics`](../../internal/cases/definitions/data/symlink_semantics.yaml) | `dual.no-cache.stage-off` | 快测候选 1 |
| namespace | [`fs.symlink_failure_lifecycle`](../../internal/cases/definitions/fs/symlink_failure_lifecycle.yaml) | `single.no-cache.stage-off` | 常规 |

## trash

回收站。 验证回收站删除和恢复。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| trash | [`trash.delete_restore_integrity`](../../internal/cases/definitions/trash/delete_restore_integrity.yaml) | `trash-control` | 专项或受限 unsupported --allow-filesystem-control |

## truncate

截断与扩展。 核对收缩、扩展或截断重写后的数据。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_truncate_refresh`](../../internal/cases/definitions/cache/joint_remote_truncate_refresh.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| client-cache | [`cache.local_hot_truncate`](../../internal/cases/definitions/cache/local_hot_truncate.yaml) | `single.local-read.stage-on` | 常规 |
| distributed-cache | [`cache.refresh_layered_cycles`](../../internal/cases/definitions/cache/refresh_layered_cycles.yaml) | `dual.layered-cache` | 常规 |
| distributed-cache | [`cache.refresh_remote_cycles`](../../internal/cases/definitions/cache/refresh_remote_cycles.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| distributed-cache | [`cache.refresh_remote_shorten`](../../internal/cases/definitions/cache/refresh_remote_shorten.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| client-cache | [`cache.refresh_writeback_shorten`](../../internal/cases/definitions/cache/refresh_writeback_shorten.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.alias_append_after_cut`](../../internal/cases/definitions/data/alias_append_after_cut.yaml) | `triple.writeback-plain-layered` | 常规 |
| consistency | [`data.chunk_cache_matrix`](../../internal/cases/definitions/data/chunk_cache_matrix.yaml) | `triple.local-read.stage-off` | 常规 |
| consistency | [`data.chunk_cache_matrix`](../../internal/cases/definitions/data/chunk_cache_matrix.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| consistency | [`data.chunk_cache_matrix`](../../internal/cases/definitions/data/chunk_cache_matrix.yaml) | `triple.same-host-local-read.stage-off` | 常规 |
| io | [`data.chunk_cut_regrow`](../../internal/cases/definitions/data/chunk_cut_regrow.yaml) | `triple.writeback-plain-layered` | 常规 |
| consistency | [`data.chunk_remote_first`](../../internal/cases/definitions/data/chunk_remote_first.yaml) | `triple.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.close_to_open_extend_visibility`](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_extend_visibility`](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_extend_visibility`](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_extend_visibility`](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.close_to_open_shrink_visibility`](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | `dual.cto.cached` | 常规 |
| consistency | [`data.close_to_open_shrink_visibility`](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.close_to_open_shrink_visibility`](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | `single.cto.cached` | 常规 |
| consistency | [`data.close_to_open_shrink_visibility`](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | `single.cto.direct` | 常规 |
| consistency | [`data.empty_peer_rewrite`](../../internal/cases/definitions/data/empty_peer_rewrite.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.empty_peer_rewrite`](../../internal/cases/definitions/data/empty_peer_rewrite.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.layered-cache` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.local-read.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.generation_invalidation_matrix`](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | `triple.layered-cache` | 常规 |
| consistency | [`data.generation_invalidation_matrix`](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| consistency | [`data.regrow_cycles`](../../internal/cases/definitions/data/regrow_cycles.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.seeded_truncate_mix`](../../internal/cases/definitions/data/seeded_truncate_mix.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| io | [`data.seeded_truncate_mix`](../../internal/cases/definitions/data/seeded_truncate_mix.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| io | [`data.shrink_prefix_race`](../../internal/cases/definitions/data/shrink_prefix_race.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.shrink_prefix_race`](../../internal/cases/definitions/data/shrink_prefix_race.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.shrink_read_race`](../../internal/cases/definitions/data/shrink_read_race.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.shrink_sparse_patch`](../../internal/cases/definitions/data/shrink_sparse_patch.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.shrink_sparse_patch`](../../internal/cases/definitions/data/shrink_sparse_patch.yaml) | `triple.no-cache.stage-off` | 常规 |
| io | [`data.size_boundary_transitions`](../../internal/cases/definitions/data/size_boundary_transitions.yaml) | `dual.no-cache.stage-off` | 常规 |
| io | [`data.size_transition_matrix`](../../internal/cases/definitions/data/size_transition_matrix.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| io | [`data.size_transition_matrix`](../../internal/cases/definitions/data/size_transition_matrix.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.truncate_append_continuous_visibility`](../../internal/cases/definitions/data/truncate_append_continuous_visibility.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.truncate_append_handoff`](../../internal/cases/definitions/data/truncate_append_handoff.yaml) | `dual.cto.direct` | 常规 |
| consistency | [`data.truncate_append_handoff`](../../internal/cases/definitions/data/truncate_append_handoff.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.truncate_append_visibility`](../../internal/cases/definitions/data/truncate_append_visibility.yaml) | `dual.no-cache.stage-on` | 常规 |
| consistency | [`data.truncate_extend_zero_fill`](../../internal/cases/definitions/data/truncate_extend_zero_fill.yaml) | `dual.no-cache.stage-on` | 常规 |
| namespace | [`data.truncate_open_fd_visibility`](../../internal/cases/definitions/data/truncate_open_fd_visibility.yaml) | `dual.no-cache.stage-off` | 常规 |
| io | [`data.truncate_patch_cycles`](../../internal/cases/definitions/data/truncate_patch_cycles.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| io | [`data.truncate_patch_cycles`](../../internal/cases/definitions/data/truncate_patch_cycles.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.truncate_visibility`](../../internal/cases/definitions/data/truncate_visibility.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-attr-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-entry-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-readdir-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-fuse-vfs-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.client2-vfs-off` | 常规 |
| consistency | [`data.two_writer_truncate_append`](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| io | [`fs.open_offsets_eof`](../../internal/cases/definitions/fs/open_offsets_eof.yaml) | `single.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.isolated-remote.fill-on-write` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-attr-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-entry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-inode-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-fuse-readdir-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-vfs-dentry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.local-writeback.reader-vfs-inode-attr-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-dentry-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-inode-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-fuse-vfs-off` | 常规 |
| meta-cache | [`meta.remote_metadata_matrix`](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | `dual.shared-remote.reader-vfs-off` | 常规 |
| attr | [`xattr.truncate_preservation`](../../internal/cases/definitions/xattr/truncate_preservation.yaml) | `dual.no-cache.stage-off` | 常规 |

## unlink

删除及重建。 验证删除后的可达性、重建隔离或旧句柄。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_delete_recreate`](../../internal/cases/definitions/cache/joint_remote_delete_recreate.yaml) | `single.isolated-remote.fill-on-write` | 常规 |
| client-cache | [`cache.local_hot_unlink_recreate`](../../internal/cases/definitions/cache/local_hot_unlink_recreate.yaml) | `single.local-read.stage-on` | 常规 |
| distributed-cache | [`cache.refresh_layered_recreate`](../../internal/cases/definitions/cache/refresh_layered_recreate.yaml) | `dual.layered-cache` | 常规 |
| client-cache | [`cache.refresh_local_recreate`](../../internal/cases/definitions/cache/refresh_local_recreate.yaml) | `dual.local-read.stage-on` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.layered-cache` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.local-read.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.generation_first_open`](../../internal/cases/definitions/data/generation_first_open.yaml) | `triple.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.generation_invalidation_matrix`](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | `triple.layered-cache` | 常规 |
| consistency | [`data.generation_invalidation_matrix`](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| namespace | [`data.linked_name_reuse`](../../internal/cases/definitions/data/linked_name_reuse.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.recreate_dual_write`](../../internal/cases/definitions/data/recreate_dual_write.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.recreate_dual_write`](../../internal/cases/definitions/data/recreate_dual_write.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.recreate_held_updates`](../../internal/cases/definitions/data/recreate_held_updates.yaml) | `triple.no-cache.stage-off` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.local-writeback.default-suffix` | 常规 |
| consistency | [`data.serial_strict_matrix`](../../internal/cases/definitions/data/serial_strict_matrix.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| namespace | [`data.unlink_open_fd`](../../internal/cases/definitions/data/unlink_open_fd.yaml) | `dual.no-cache.stage-on` | 常规 |
| consistency | [`data.unlink_recreate_immediate`](../../internal/cases/definitions/data/unlink_recreate_immediate.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.unlink_recreate_immediate`](../../internal/cases/definitions/data/unlink_recreate_immediate.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| consistency | [`data.unlink_recreate_immediate`](../../internal/cases/definitions/data/unlink_recreate_immediate.yaml) | `dual.no-cache.stage-off` | 常规 |
| consistency | [`data.unlink_recreate_immediate`](../../internal/cases/definitions/data/unlink_recreate_immediate.yaml) | `dual.shared-remote.fill-on-write` | 常规 |
| consistency | [`data.unlink_recreate_visibility`](../../internal/cases/definitions/data/unlink_recreate_visibility.yaml) | `dual.local-read.stage-off` | 常规 |
| consistency | [`data.unlink_recreate_visibility`](../../internal/cases/definitions/data/unlink_recreate_visibility.yaml) | `dual.no-cache.stage-on` | 快测候选 1 |
| consistency | [`data.unlink_recreate_visibility`](../../internal/cases/definitions/data/unlink_recreate_visibility.yaml) | `dual.writer-no-cache.reader-shared-remote` | 常规 |
| recovery | [`data.writeback_recreate_inode`](../../internal/cases/definitions/data/writeback_recreate_inode.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| namespace | [`meta.parallel_create_unlink`](../../internal/cases/definitions/metadata/parallel_create_unlink.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.publish_delete`](../../internal/cases/definitions/metadata/publish_delete.yaml) | `triple.no-cache.stage-off` | 常规 |
| meta-cache | [`meta.publish_peer_changes`](../../internal/cases/definitions/metadata/publish_peer_changes.yaml) | `triple.no-cache.stage-off` | 常规 |
| namespace | [`meta.rename_unlink_race`](../../internal/cases/definitions/metadata/rename_unlink_race.yaml) | `triple.no-cache.stage-off` | 快测候选 4 |
| meta-cache | [`meta.unlink_open_race`](../../internal/cases/definitions/metadata/unlink_open_race.yaml) | `dual.no-cache.stage-off` | 常规 |
| namespace | [`metadata.unlink_recreate_identity`](../../internal/cases/definitions/metadata/unlink_recreate_identity.yaml) | `triple.no-cache.stage-off` | 快测候选 2 |
| attr | [`xattr.unlink_recreate_isolation`](../../internal/cases/definitions/xattr/unlink_recreate_isolation.yaml) | `single.no-cache.stage-off` | 常规 |

## warmup

预热。 验证预热任务及结果。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| warmup | [`warmup.directory_filelist_matrix`](../../internal/cases/definitions/warmup/directory_filelist_matrix.yaml) | `warmup-control` | 专项或受限 unsupported --allow-filesystem-control |

## writeback

写回。 核对写回路径、发布行为或持久性。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_writeback_flush`](../../internal/cases/definitions/cache/joint_remote_writeback_flush.yaml) | `single.isolated-remote.writeback` | 快测候选 4 |
| distributed-cache | [`cache.joint_remote_writeback_flushed_restart`](../../internal/cases/definitions/cache/joint_remote_writeback_flushed_restart.yaml) | `single.isolated-remote.writeback` | 专项或受限 --allow-process-fault |
| distributed-cache | [`cache.joint_remote_writeback_pending_restart`](../../internal/cases/definitions/cache/joint_remote_writeback_pending_restart.yaml) | `single.isolated-remote.writeback` | 专项或受限 --allow-process-fault |
| client-cache | [`cache.local_disk_writeback_read`](../../internal/cases/definitions/cache/local_disk_writeback_read.yaml) | `single.local-writeback.all-suffixes` | 快测候选 1 |
| distributed-cache | [`cache.local_stage_remote_fill_false_writeback_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_false_writeback_read.yaml) | `single.local-stage-shared-remote.writeback-fill-off` | 常规 |
| distributed-cache | [`cache.local_stage_remote_fill_true_writeback_read`](../../internal/cases/definitions/cache/local_stage_remote_fill_true_writeback_read.yaml) | `single.local-stage-shared-remote.writeback-fill-on` | 常规 |
| client-cache | [`cache.refresh_writeback_replace`](../../internal/cases/definitions/cache/refresh_writeback_replace.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| client-cache | [`cache.refresh_writeback_shorten`](../../internal/cases/definitions/cache/refresh_writeback_shorten.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| distributed-cache | [`cache.remote_writeback_read`](../../internal/cases/definitions/cache/remote_writeback_read.yaml) | `single.shared-remote.writeback-fill-off` | 常规 |
| distributed-cache | [`cache.remote_writeback_read`](../../internal/cases/definitions/cache/remote_writeback_read.yaml) | `single.shared-remote.writeback-fill-on` | 常规 |
| client-cache | [`cache.writeback_hot_mutation`](../../internal/cases/definitions/cache/writeback_hot_mutation.yaml) | `single.local-writeback.all-suffixes` | 常规 |
| client-cache | [`cache.writeback_suffix`](../../internal/cases/definitions/cache/writeback_suffix.yaml) | `single.local-writeback.selected-suffixes` | 常规 |
| recovery | [`data.hot_replace`](../../internal/cases/definitions/data/hot_replace.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| recovery | [`data.hot_replace_held`](../../internal/cases/definitions/data/hot_replace_held.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| recovery | [`data.random_overwrite_drained`](../../internal/cases/definitions/data/random_overwrite_drained.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| recovery | [`data.writeback_recreate_inode`](../../internal/cases/definitions/data/writeback_recreate_inode.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| recovery | [`data.writeback_remote_persistence`](../../internal/cases/definitions/data/writeback_remote_persistence.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| recovery | [`data.writeback_rename_held_fd`](../../internal/cases/definitions/data/writeback_rename_held_fd.yaml) | `triple.local-writeback.default-suffix` | 常规 |
| recovery | [`data.writeback_rename_publish`](../../internal/cases/definitions/data/writeback_rename_publish.yaml) | `dual.local-writeback.default-suffix` | 快测候选 4 |
| recovery | [`data.writeback_restart_recovery`](../../internal/cases/definitions/data/writeback_restart_recovery.yaml) | `dual.local-writeback.all-suffixes` | 快测候选 1 |
| recovery | [`data.writeback_restart_recovery`](../../internal/cases/definitions/data/writeback_restart_recovery.yaml) | `dual.local-writeback.writer-backlog` | 常规 |
| recovery | [`data.writeback_stale_stage_no_replay`](../../internal/cases/definitions/data/writeback_stale_stage_no_replay.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| recovery | [`data.writeback_stale_stage_no_replay`](../../internal/cases/definitions/data/writeback_stale_stage_no_replay.yaml) | `triple.local-writeback.writer-rate-limited` | 常规 |

## writeback-recovery

写回恢复。 验证写回状态在重启或重挂后的恢复。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| distributed-cache | [`cache.joint_remote_writeback_flushed_restart`](../../internal/cases/definitions/cache/joint_remote_writeback_flushed_restart.yaml) | `single.isolated-remote.writeback` | 专项或受限 --allow-process-fault |
| distributed-cache | [`cache.joint_remote_writeback_pending_restart`](../../internal/cases/definitions/cache/joint_remote_writeback_pending_restart.yaml) | `single.isolated-remote.writeback` | 专项或受限 --allow-process-fault |
| recovery | [`data.random_overwrite_drained`](../../internal/cases/definitions/data/random_overwrite_drained.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| recovery | [`data.writeback_remote_persistence`](../../internal/cases/definitions/data/writeback_remote_persistence.yaml) | `dual.local-writeback.all-suffixes` | 常规 |
| recovery | [`data.writeback_restart_recovery`](../../internal/cases/definitions/data/writeback_restart_recovery.yaml) | `dual.local-writeback.all-suffixes` | 快测候选 1 |
| recovery | [`data.writeback_restart_recovery`](../../internal/cases/definitions/data/writeback_restart_recovery.yaml) | `dual.local-writeback.writer-backlog` | 常规 |
| recovery | [`data.writeback_stale_stage_no_replay`](../../internal/cases/definitions/data/writeback_stale_stage_no_replay.yaml) | `triple.local-writeback.all-suffixes` | 常规 |
| recovery | [`data.writeback_stale_stage_no_replay`](../../internal/cases/definitions/data/writeback_stale_stage_no_replay.yaml) | `triple.local-writeback.writer-rate-limited` | 常规 |

## xattr

扩展属性。 核对扩展属性的读写、保持或隔离。

| 主模块 | 用例 | 挂载组合 | 选测范围 |
|---|---|---|---|
| attr | [`xattr.cross_client_visibility`](../../internal/cases/definitions/xattr/cross_client_visibility.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`xattr.cross_directory_move_preservation`](../../internal/cases/definitions/xattr/cross_directory_move_preservation.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`xattr.hardlink_inode_sharing`](../../internal/cases/definitions/xattr/hardlink_inode_sharing.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`xattr.large_value_boundary`](../../internal/cases/definitions/xattr/large_value_boundary.yaml) | `single.no-cache.stage-off` | 常规 |
| attr | [`xattr.lifecycle_matrix`](../../internal/cases/definitions/xattr/lifecycle_matrix.yaml) | `single.no-cache.stage-off` | 快测候选 1 |
| attr | [`xattr.namespace_mutation_matrix`](../../internal/cases/definitions/xattr/namespace_mutation_matrix.yaml) | `single.no-cache.stage-off` | 常规 |
| attr | [`xattr.rename_preservation`](../../internal/cases/definitions/xattr/rename_preservation.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`xattr.truncate_preservation`](../../internal/cases/definitions/xattr/truncate_preservation.yaml) | `dual.no-cache.stage-off` | 常规 |
| attr | [`xattr.unlink_recreate_isolation`](../../internal/cases/definitions/xattr/unlink_recreate_isolation.yaml) | `single.no-cache.stage-off` | 常规 |
