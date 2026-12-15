# DingoFSTest 用例目录

> 自动生成，请勿手工编辑。用例内容以链接的 YAML 为准；客户端与能力要求来自 Go 注册。

## Cache

| ID | 名称 | Run level | 客户端要求 | 能力要求 | Tags | 定义 |
| --- | --- | --- | --- | --- | --- | --- |
| `cache.joint_remote_delete_recreate` | 远端删除重建隔离 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_delete_recreate.yaml) |
| `cache.joint_remote_direct_read` | 远端边界直接读取 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_direct_read.yaml) |
| `cache.joint_remote_fill_write_read` | 远端填充读写 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_fill_write_read.yaml) |
| `cache.joint_remote_lazy_fill_read` | 远端按需读取 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_lazy_fill_read.yaml) |
| `cache.joint_remote_node_read` | 缓存节点冷读回源与热读命中 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, remote-cache, node-read, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_node_read.yaml) |
| `cache.joint_remote_overwrite_refresh` | 远端覆盖写刷新 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_overwrite_refresh.yaml) |
| `cache.joint_remote_remount_persistence` | 远端正常重挂载读取 | regression | client1 | cache.observe, cache.member.observe, cache.member.control, client.remount | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_remount_persistence.yaml) |
| `cache.joint_remote_rename_visibility` | 远端重命名可见性 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_rename_visibility.yaml) |
| `cache.joint_remote_repeated_hit` | 远端连续命中 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_repeated_hit.yaml) |
| `cache.joint_remote_truncate_refresh` | 远端截断刷新 | regression | client1 | cache.observe, cache.member.observe, cache.member.control | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_truncate_refresh.yaml) |
| `cache.joint_remote_writeback_flush` | 远端写回正常卸载与上传验证 | regression | client1 | cache.observe, cache.member.observe, cache.member.control, client.remount | joint-cache, normal, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_writeback_flush.yaml) |
| `cache.joint_remote_writeback_flushed_restart` | 远端写回上传后重启与持久性 | regression | client1 | cache.observe, cache.member.observe, cache.member.control, client.remount | joint-cache, remote-cache, writeback, process-fault, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_writeback_flushed_restart.yaml) |
| `cache.joint_remote_writeback_pending_restart` | 远端写回待上传时重启与重放 | regression | client1 | cache.observe, cache.member.observe, cache.member.control, client.remount | joint-cache, remote-cache, writeback, process-fault, path-evidence | [YAML](../../internal/cases/definitions/cache/joint_remote_writeback_pending_restart.yaml) |
| `cache.layered_read` | 分层缓存冷读、热读与清理后重读 | regression | client1 | cache.observe | single-client, local-cache, remote-cache, cto, cache-clear, path-evidence | [YAML](../../internal/cases/definitions/cache/layered_read.yaml) |
| `cache.local_disk_read` | 本地磁盘缓存连续直接读取 | nightly | client1 | cache.observe | single-client, local-cache, cto, path-evidence | [YAML](../../internal/cases/definitions/cache/local_disk_read.yaml) |
| `cache.local_disk_writeback_read` | 本地磁盘缓存 writeback 写入及连续读取 | nightly | client1 | cache.observe | single-client, local-cache, writeback, path-evidence | [YAML](../../internal/cases/definitions/cache/local_disk_writeback_read.yaml) |
| `cache.local_stage_remote_fill_false_cto_read` | 本地 stage 远程缓存 fill=false CTO 连续读取 | nightly | client1 | cache.observe | single-client, local-stage, remote-cache, fill-false, cto, path-evidence | [YAML](../../internal/cases/definitions/cache/local_stage_remote_fill_false_cto_read.yaml) |
| `cache.local_stage_remote_fill_false_writeback_read` | 本地 stage 远程缓存 fill=false writeback 路径切换 | nightly | client1 | cache.observe | single-client, local-stage, remote-cache, fill-false, writeback, cache-clear, path-evidence | [YAML](../../internal/cases/definitions/cache/local_stage_remote_fill_false_writeback_read.yaml) |
| `cache.local_stage_remote_fill_true_cto_read` | 本地 stage 远程缓存 fill=true CTO 连续读取 | nightly | client1 | cache.observe | single-client, local-stage, remote-cache, fill-true, cto, path-evidence | [YAML](../../internal/cases/definitions/cache/local_stage_remote_fill_true_cto_read.yaml) |
| `cache.local_stage_remote_fill_true_writeback_read` | 本地 stage 远程缓存 fill=true writeback 三次读取 | regression | client1 | cache.observe | single-client, local-stage, remote-cache, fill-true, writeback, cache-clear, path-evidence | [YAML](../../internal/cases/definitions/cache/local_stage_remote_fill_true_writeback_read.yaml) |
| `cache.member_outage_overwrite_visibility` | 缓存成员故障期间双客户端覆盖写可见性 | regression | client1, client2；独立挂载；同一文件系统 | cache.member.observe, cache.member.control | multi-client, isolated, cache-fault, overwrite, final-consistency | [YAML](../../internal/cases/definitions/cache/member_outage_overwrite_visibility.yaml) |
| `cache.member_outage_read` | 缓存成员异常退出与恢复期间读取校验 | regression | client1 | cache.member.observe, cache.member.control | single-client, isolated, cache-fault, read-write | [YAML](../../internal/cases/definitions/cache/member_outage_read.yaml) |
| `cache.no_cache_read` | 无缓存模式直接读取 | nightly | client1 | cache.observe | single-client, no-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/no_cache_read.yaml) |
| `cache.remote_read` | 单客户端远程缓存读取路径 | regression | client1 | cache.observe | single-client, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/remote_read.yaml) |
| `cache.remote_read_fill_false` | 关闭写入填充时的远程缓存连续读取 | nightly | client1 | cache.observe | single-client, remote-cache, fill-false, path-evidence | [YAML](../../internal/cases/definitions/cache/remote_read_fill_false.yaml) |
| `cache.remote_writeback_read` | 仅远程缓存 writeback 连续读取 | nightly | client1 | cache.observe | single-client, remote-cache, writeback, path-evidence | [YAML](../../internal/cases/definitions/cache/remote_writeback_read.yaml) |
| `warmup.directory_filelist_matrix` | 目录与文件列表预热矩阵 | regression | client1 | control.warmup | warmup, cache | [YAML](../../internal/cases/definitions/warmup/directory_filelist_matrix.yaml) |

## Cache node

| ID | 名称 | Run level | 客户端要求 | 能力要求 | Tags | 定义 |
| --- | --- | --- | --- | --- | --- | --- |
| `cache_node.capacity_ratio_configuration` | 缓存容量比例配置 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, cache-disk, capacity-ratio | [YAML](../../internal/cases/definitions/cache_node/capacity_ratio_configuration.yaml) |
| `cache_node.free_space_threshold_10pct` | 缓存磁盘 10% 空闲水位 | regression | 无客户端 | cache.member.observe, cache.member.control, cache.disk-fixture | cache-node, cache-disk, threshold, privileged | [YAML](../../internal/cases/definitions/cache_node/free_space_threshold_10pct.yaml) |
| `cache_node.free_space_threshold_5pct` | 缓存磁盘 5% 空闲水位 | regression | 无客户端 | cache.member.observe, cache.member.control, cache.disk-fixture | cache-node, cache-disk, threshold, privileged | [YAML](../../internal/cases/definitions/cache_node/free_space_threshold_5pct.yaml) |
| `cache_node.member_delete` | 删除离线且已解锁的缓存成员 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, isolated, lifecycle | [YAML](../../internal/cases/definitions/cache_node/member_delete.yaml) |
| `cache_node.member_leave` | 缓存成员单独离组 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, isolated, lifecycle | [YAML](../../internal/cases/definitions/cache_node/member_leave.yaml) |
| `cache_node.member_list` | 缓存成员列表随实例增加 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, isolated, lifecycle | [YAML](../../internal/cases/definitions/cache_node/member_list.yaml) |
| `cache_node.member_unlock` | 离线成员解锁后重新上线 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, isolated, lifecycle | [YAML](../../internal/cases/definitions/cache_node/member_unlock.yaml) |
| `cache_node.member_weight` | 缓存成员权重变更及恢复 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, isolated, lifecycle | [YAML](../../internal/cases/definitions/cache_node/member_weight.yaml) |
| `cache_node.multi_cache_dirs_initialization` | 多缓存目录初始化 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, cache-disk, topology | [YAML](../../internal/cases/definitions/cache_node/multi_cache_dirs_initialization.yaml) |
| `cache_node.multi_dir_independent_status` | 多目录独立状态 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, cache-disk, observation | [YAML](../../internal/cases/definitions/cache_node/multi_dir_independent_status.yaml) |
| `cache_node.multi_dir_size_ratio_initialization` | 多目录容量初始化 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, cache-disk, capacity | [YAML](../../internal/cases/definitions/cache_node/multi_dir_size_ratio_initialization.yaml) |
| `cache_node.sigkill_restart` | 缓存成员异常退出后恢复 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, isolated, lifecycle | [YAML](../../internal/cases/definitions/cache_node/sigkill_restart.yaml) |
| `cache_node.sigterm_restart` | 缓存成员正常停止后恢复 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, isolated, lifecycle | [YAML](../../internal/cases/definitions/cache_node/sigterm_restart.yaml) |
| `cache_node.start_conf` | 配置文件启动缓存成员 | regression | 无客户端 | cache.member.observe, cache.member.control | cache-node, isolated, lifecycle | [YAML](../../internal/cases/definitions/cache_node/start_conf.yaml) |

## Data consistency

| ID | 名称 | Run level | 客户端要求 | 能力要求 | Tags | 定义 |
| --- | --- | --- | --- | --- | --- | --- |
| `data.append_visibility` | 跨客户端追加写入可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, append, content, metadata | [YAML](../../internal/cases/definitions/data/append_visibility.yaml) |
| `data.chunk_boundary_partial_overwrite` | 64 MiB chunk 边界局部覆盖与截断 | regression | client1, client2；独立挂载；同一文件系统 | client.remount | multi-client, chunk-boundary, pwrite, truncate, remount | [YAML](../../internal/cases/definitions/data/chunk_boundary_partial_overwrite.yaml) |
| `data.chunk_cache_matrix` | 64MiB 边界缓存失效矩阵 | nightly | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 |  | multi-client, chunk-boundary, pwrite, truncate, cache-invalidation | [YAML](../../internal/cases/definitions/data/chunk_cache_matrix.yaml) |
| `data.close_only_crash_diagnostic` | close-only writer 崩溃恢复诊断 | regression | client1, client2；独立挂载；同一文件系统 | client.remount, client.crash | multi-client, crash, diagnostic | [YAML](../../internal/cases/definitions/data/close_only_crash_diagnostic.yaml) |
| `data.close_to_open_append_visibility` | 追加数据后重新打开的跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, final-consistency, append, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) |
| `data.close_to_open_chunk_visibility` | 跨块定位覆盖后重新打开的跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, final-consistency, chunk, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) |
| `data.close_to_open_extend_visibility` | 扩展文件后重新打开的跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, final-consistency, extend, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) |
| `data.close_to_open_overwrite_visibility` | 预热后 close 与 fsync+close 覆盖写一致性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, final-consistency, overwrite, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) |
| `data.close_to_open_shrink_visibility` | 缩小文件后重新打开的跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, final-consistency, shrink, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) |
| `data.close_to_open_visibility` | fsync 并关闭文件后的跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, fsync, final-consistency, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_visibility.yaml) |
| `data.disjoint_pwrite` | 双客户端不重叠定位写 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, pwrite, concurrency | [YAML](../../internal/cases/definitions/data/disjoint_pwrite.yaml) |
| `data.fdatasync_open_crash_recovery` | fdatasync 后打开 FD 时 writer 崩溃持久性 | regression | client1, client2；独立挂载；同一文件系统 | client.remount, client.crash | multi-client, fdatasync, crash, durability | [YAML](../../internal/cases/definitions/data/fdatasync_open_crash_recovery.yaml) |
| `data.fsync_crash_recovery` | fsync 已确认数据的 writer 崩溃恢复 | regression | client1, client2；独立挂载；同一文件系统 | client.remount, client.crash | multi-client, fsync, crash, persistence | [YAML](../../internal/cases/definitions/data/fsync_crash_recovery.yaml) |
| `data.fsync_visibility` | fsync 后跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, fsync, visibility, open-fd | [YAML](../../internal/cases/definitions/data/fsync_visibility.yaml) |
| `data.generation_invalidation_matrix` | 50 代版本缓存失效 | nightly | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 | client.role-restart | multi-client, generation, cache-invalidation, rename, truncate, remount | [YAML](../../internal/cases/definitions/data/generation_invalidation_matrix.yaml) |
| `data.hardlink_inode_coherence` | 硬链接 inode 一致性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, hardlink, inode | [YAML](../../internal/cases/definitions/data/hardlink_inode_coherence.yaml) |
| `data.hardlink_open_fd_lifecycle` | hardlink 与打开句柄生命周期 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, held-fd, hardlink | [YAML](../../internal/cases/definitions/data/hardlink_open_fd_lifecycle.yaml) |
| `data.multi_reader_visibility` | 多个独立读端的跨客户端可见性 | regression | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 |  | multi-client, visibility | [YAML](../../internal/cases/definitions/data/multi_reader_visibility.yaml) |
| `data.open_unsynced_crash_diagnostic` | open-unsynced writer 崩溃恢复诊断 | regression | client1, client2；独立挂载；同一文件系统 | client.remount, client.crash | multi-client, crash, diagnostic | [YAML](../../internal/cases/definitions/data/open_unsynced_crash_diagnostic.yaml) |
| `data.overwrite` | 单客户端同路径覆盖写 | regression | client1 |  | single-client, overwrite, data-integrity | [YAML](../../internal/cases/definitions/data/overwrite.yaml) |
| `data.overwrite_reopen_visibility` | 覆盖写后关闭旧句柄并重新打开可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, held-fd, normal-operation | [YAML](../../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) |
| `data.overwrite_visibility` | 跨客户端覆盖写可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, overwrite, visibility | [YAML](../../internal/cases/definitions/data/overwrite_visibility.yaml) |
| `data.remote_cache_overwrite_visibility` | 远程缓存读端覆盖写可见性 | regression | client1, client2；独立挂载；同一文件系统 | cache.observe | multi-client, remote-cache, overwrite, visibility | [YAML](../../internal/cases/definitions/data/remote_cache_overwrite_visibility.yaml) |
| `data.remote_shared_cache_overwrite_visibility` | 共享远程缓存覆盖写可见性 | regression | client1, client2；独立挂载；同一文件系统 | cache.observe | multi-client, shared-cache, overwrite, invalidation | [YAML](../../internal/cases/definitions/data/remote_shared_cache_overwrite_visibility.yaml) |
| `data.remount_persistence` | fsync 后重挂载持久性 | regression | client1, client2；独立挂载；同一文件系统 | client.remount | multi-client, fsync, remount, persistence | [YAML](../../internal/cases/definitions/data/remount_persistence.yaml) |
| `data.rename_open_fd_persistence` | 改名前打开的句柄仍指向原文件 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, held-fd, rename | [YAML](../../internal/cases/definitions/data/rename_open_fd_persistence.yaml) |
| `data.serial_strict_matrix` | 跨客户端串行操作最终可见性矩阵 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, serial, final-consistency, overwrite, truncate, rename, recreate | [YAML](../../internal/cases/definitions/data/serial_strict_matrix.yaml) |
| `data.size_transition_matrix` | 文件长度转换最终可见性矩阵 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, size, truncate, zero-fill, final-consistency | [YAML](../../internal/cases/definitions/data/size_transition_matrix.yaml) |
| `data.sparse_seek_write` | 稀疏文件 seek 写与空洞一致性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, sparse, seek, zero-fill | [YAML](../../internal/cases/definitions/data/sparse_seek_write.yaml) |
| `data.truncate_append_continuous_visibility` | 活跃读端下截断重写的跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, truncate, append, content, metadata | [YAML](../../internal/cases/definitions/data/truncate_append_continuous_visibility.yaml) |
| `data.truncate_append_visibility` | 截断重写后追加的跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, truncate, append, content, metadata | [YAML](../../internal/cases/definitions/data/truncate_append_visibility.yaml) |
| `data.truncate_extend_zero_fill` | 跨客户端扩展零填充 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, truncate, zero-fill | [YAML](../../internal/cases/definitions/data/truncate_extend_zero_fill.yaml) |
| `data.truncate_open_fd_visibility` | truncate 对打开句柄可见 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, held-fd, truncate | [YAML](../../internal/cases/definitions/data/truncate_open_fd_visibility.yaml) |
| `data.truncate_visibility` | 跨客户端截断缩小可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, truncate, eof | [YAML](../../internal/cases/definitions/data/truncate_visibility.yaml) |
| `data.two_writer_truncate_append` | 双写者串行收缩追加 | regression | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 |  | multi-client, final-consistency, normal-operation | [YAML](../../internal/cases/definitions/data/two_writer_truncate_append.yaml) |
| `data.unlink_open_fd` | unlink 后打开 FD 保持可读 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, unlink, open-fd | [YAML](../../internal/cases/definitions/data/unlink_open_fd.yaml) |
| `data.unlink_recreate_visibility` | 删除后同路径重建可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, cache-invalidation, unlink, recreate | [YAML](../../internal/cases/definitions/data/unlink_recreate_visibility.yaml) |
| `data.write_during_read_consistency` | 覆盖写后重新打开可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, held-fd, normal-operation | [YAML](../../internal/cases/definitions/data/write_during_read_consistency.yaml) |
| `data.writeback_recreate_inode` | 删除重建新 inode | regression | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 |  | multi-client, final-consistency, normal-operation | [YAML](../../internal/cases/definitions/data/writeback_recreate_inode.yaml) |
| `data.writeback_remote_persistence` | writeback 上传完成后全新缓存重挂载 | regression | client1, client2；独立挂载；同一文件系统 | client.remount, cache.observe | multi-client, writeback, stage, remount, persistence | [YAML](../../internal/cases/definitions/data/writeback_remote_persistence.yaml) |
| `data.writeback_rename_held_fd` | 预热小文件改名与旧句柄 | regression | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 |  | multi-client, final-consistency, normal-operation | [YAML](../../internal/cases/definitions/data/writeback_rename_held_fd.yaml) |
| `data.writeback_rename_publish` | 写回缓存改名最终发布 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, final-consistency, normal-operation | [YAML](../../internal/cases/definitions/data/writeback_rename_publish.yaml) |
| `data.writeback_restart_recovery` | 本地 writeback stage 重启恢复 | regression | client1, client2；独立挂载；同一文件系统 | client.remount, cache.observe | multi-client, writeback, stage, remount, recovery | [YAML](../../internal/cases/definitions/data/writeback_restart_recovery.yaml) |
| `data.writeback_stale_stage_no_replay` | writeback 旧 stage 不得回放旧版本 | regression | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 | client.role-stop, client.role-restart, cache.observe | multi-client, writeback, stage, version, normal-unmount | [YAML](../../internal/cases/definitions/data/writeback_stale_stage_no_replay.yaml) |
| `io.block_size_integrity_matrix` | 块大小完整性矩阵 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, io, integrity | [YAML](../../internal/cases/definitions/io/block_size_integrity_matrix.yaml) |
| `io.random_sequential_pattern_matrix` | 跨客户端校验四种写入模式的文件长度和内容 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, io, random, integrity | [YAML](../../internal/cases/definitions/io/random_sequential_pattern_matrix.yaml) |
| `meta.remote_metadata_matrix` | 远端缓存元数据矩阵 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, final-consistency, normal-operation | [YAML](../../internal/cases/definitions/meta/remote_metadata_matrix.yaml) |
| `mount_subdir.bidirectional_visibility` | 子目录挂载双向可见性 | regression | client1, client2；独立挂载；同一文件系统 | client.subdir-mount | multi-client, subdir-mount, visibility | [YAML](../../internal/cases/definitions/mount_subdir/bidirectional_visibility.yaml) |
| `mount_subdir.nested_mapping` | 嵌套子目录映射 | regression | client1, client2；独立挂载；同一文件系统 | client.subdir-mount | managed, subdir, nested | [YAML](../../internal/cases/definitions/mount_subdir/nested_mapping.yaml) |
| `mount_subdir.remount_persistence` | 子目录挂载重挂载持久性 | regression | client1, client2；独立挂载；同一文件系统 | client.subdir-mount, client.remount | multi-client, subdir-mount, remount | [YAML](../../internal/cases/definitions/mount_subdir/remount_persistence.yaml) |
| `mount_subdir.rename_boundary_visibility` | 子目录 rename 边界可见性 | regression | client1, client2；独立挂载；同一文件系统 | client.subdir-mount | managed, subdir, rename | [YAML](../../internal/cases/definitions/mount_subdir/rename_boundary_visibility.yaml) |

## Filesystem function

| ID | 名称 | Run level | 客户端要求 | 能力要求 | Tags | 定义 |
| --- | --- | --- | --- | --- | --- | --- |
| `data.symlink_semantics` | 符号链接基础语义 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, symlink, metadata | [YAML](../../internal/cases/definitions/data/symlink_semantics.yaml) |
| `dirstat.basic_delta_matrix` | 目录统计基础增量矩阵 | regression | client1 | control.dirstat | dirstat | [YAML](../../internal/cases/definitions/dirstat/basic_delta_matrix.yaml) |
| `dirstat.recursive_reconcile` | 目录统计递归校准 | regression | client1 | control.dirstat | dirstat, recursive | [YAML](../../internal/cases/definitions/dirstat/recursive_reconcile.yaml) |
| `dirstat.rename_accounting` | 目录统计重命名记账 | regression | client1 | control.dirstat | dirstat, rename | [YAML](../../internal/cases/definitions/dirstat/rename_accounting.yaml) |
| `fs.smoke` | 基本文件读写 | smoke | client1 |  | single-client, read-write, delete | [YAML](../../internal/cases/definitions/fs/smoke.yaml) |
| `quota.cross_directory_move_accounting` | 跨目录移动配额记账 | regression | client1 | control.quota | quota, rename | [YAML](../../internal/cases/definitions/quota/cross_directory_move_accounting.yaml) |
| `quota.fs_capacity_boundary` | 文件系统容量配额边界 | regression | client1 | control.quota | quota, capacity | [YAML](../../internal/cases/definitions/quota/fs_capacity_boundary.yaml) |
| `quota.fs_inode_boundary` | 文件系统 inode 配额边界 | regression | client1 | control.quota | quota, inode | [YAML](../../internal/cases/definitions/quota/fs_inode_boundary.yaml) |
| `quota.mutation_reclaim_matrix` | 配额变更回收矩阵 | regression | client1 | control.quota | quota, reclaim | [YAML](../../internal/cases/definitions/quota/mutation_reclaim_matrix.yaml) |
| `quota.subdir_capacity_inode_matrix` | 子目录容量 inode 配额矩阵 | regression | client1 | control.quota | quota, directory | [YAML](../../internal/cases/definitions/quota/subdir_capacity_inode_matrix.yaml) |
| `trash.delete_restore_integrity` | 回收站删除恢复完整性 | regression | client1 | control.trash | trash, restore | [YAML](../../internal/cases/definitions/trash/delete_restore_integrity.yaml) |
| `xattr.large_value_boundary` | 扩展属性大值边界 | regression | client1 |  | xattr, boundary | [YAML](../../internal/cases/definitions/xattr/large_value_boundary.yaml) |
| `xattr.lifecycle_matrix` | 扩展属性生命周期矩阵 | regression | client1 |  | xattr, lifecycle | [YAML](../../internal/cases/definitions/xattr/lifecycle_matrix.yaml) |
| `xattr.namespace_mutation_matrix` | 扩展属性命名空间变更矩阵 | regression | client1 |  | xattr, namespace | [YAML](../../internal/cases/definitions/xattr/namespace_mutation_matrix.yaml) |

## Metadata consistency

| ID | 名称 | Run level | 客户端要求 | 能力要求 | Tags | 定义 |
| --- | --- | --- | --- | --- | --- | --- |
| `meta.batch_namespace_visibility` | 批量创建改名删除后的目录集合一致性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, batch, readdir, rename, unlink, metadata | [YAML](../../internal/cases/definitions/metadata/batch_namespace_visibility.yaml) |
| `meta.deep_path_functionality` | 深目录路径、改名与重建可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, deep-path, directory-tree, rename, metadata | [YAML](../../internal/cases/definitions/metadata/deep_path_functionality.yaml) |
| `meta.directory_tree_rename_visibility` | 跨客户端目录树改名与子路径可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, directory-tree, rename, metadata, content | [YAML](../../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml) |
| `meta.negative_dentry_create_publish` | 负目录项预热后的跨客户端直接创建 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, negative-dentry, create, publish, metadata | [YAML](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) |
| `meta.negative_dentry_rename_publish` | 负目录项预热后的跨客户端改名发布 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, negative-dentry, rename, publish, metadata | [YAML](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) |
| `meta.readdir_mutation` | 目录改名、删除和创建后的跨端分页遍历与最终收敛 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, directory, readdir, concurrency | [YAML](../../internal/cases/definitions/metadata/readdir_mutation.yaml) |
| `meta.readdir_pagination_large_dir` | 大目录 readdir 分页正确性 | nightly | client1, client2；独立挂载；同一文件系统 |  | multi-client, directory, readdir, pagination | [YAML](../../internal/cases/definitions/metadata/readdir_pagination_large_dir.yaml) |
| `meta.remote_cache_rename_overwrite_atomicity` | 远程缓存下并发 rename 覆盖最终一致性 | regression | client1, client2；独立挂载；同一文件系统 | cache.observe | multi-client, rename, overwrite, final-consistency, remote-cache | [YAML](../../internal/cases/definitions/metadata/remote_cache_rename_overwrite_atomicity.yaml) |
| `meta.rename_overwrite_atomicity` | 并发 rename 覆盖最终一致性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, rename, overwrite, final-consistency | [YAML](../../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml) |
| `meta.rename_recreate_old_visibility` | 改名后旧路径重建的双路径可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, rename, recreate, metadata, cache-invalidation | [YAML](../../internal/cases/definitions/metadata/rename_recreate_old_visibility.yaml) |
| `meta.rename_visibility` | 跨客户端改名与元数据可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, rename, readdir, metadata | [YAML](../../internal/cases/definitions/metadata/rename_visibility.yaml) |
| `meta.single_dir_create_visibility` | 单目录创建过程跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, directory, create, concurrent-visibility | [YAML](../../internal/cases/definitions/metadata/single_dir_create_visibility.yaml) |
| `metadata.cross_client_manifest_10k` | 跨客户端万文件清单一致性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, metadata, manifest | [YAML](../../internal/cases/definitions/metadata/cross_client_manifest_10k.yaml) |
| `metadata.ctime_cross_client` | 跨客户端权限变更后的 ctime | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, metadata, normal-operation | [YAML](../../internal/cases/definitions/metadata/ctime_cross_client.yaml) |
| `metadata.directory_attr_roundtrip` | 跨客户端目录权限与 inode | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, directory, metadata | [YAML](../../internal/cases/definitions/metadata/directory_attr_roundtrip.yaml) |
| `metadata.mtime_cross_client` | 跨客户端覆盖写后的 mtime | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, metadata, normal-operation | [YAML](../../internal/cases/definitions/metadata/mtime_cross_client.yaml) |
| `metadata.permission_change_visibility` | 两个读端观察同一文件的权限变更 | regression | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 |  | three-client, chmod, metadata | [YAML](../../internal/cases/definitions/metadata/permission_change_visibility.yaml) |
| `metadata.readdir_stat_manifest_consistency` | readdir stat manifest 一致性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, readdir, manifest | [YAML](../../internal/cases/definitions/metadata/readdir_stat_manifest_consistency.yaml) |
| `metadata.rename_overwrite_identity` | rename 覆盖 inode 身份 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, rename, inode | [YAML](../../internal/cases/definitions/metadata/rename_overwrite_identity.yaml) |
| `metadata.rsync_incremental` | 跨客户端 rsync 增量同步 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, metadata, manifest, rsync | [YAML](../../internal/cases/definitions/metadata/rsync_incremental.yaml) |
| `metadata.rsync_small_file_dataset` | 跨客户端 rsync 小文件数据集导入 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, metadata, manifest, rsync, small-files | [YAML](../../internal/cases/definitions/metadata/rsync_small_file_dataset.yaml) |
| `metadata.tar_backup_restore` | 跨客户端 tar 备份恢复 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, metadata, manifest, tar | [YAML](../../internal/cases/definitions/metadata/tar_backup_restore.yaml) |
| `metadata.three_client_convergence` | 三客户端目录身份收敛 | regression | client1, client2, client3（至少 2 个 reader，使用全部已配置 reader）；独立挂载；同一文件系统 |  | three-client, readdir, inode | [YAML](../../internal/cases/definitions/metadata/three_client_convergence.yaml) |
| `metadata.unlink_recreate_identity` | unlink 重建 inode 身份 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, unlink, inode | [YAML](../../internal/cases/definitions/metadata/unlink_recreate_identity.yaml) |
| `xattr.cross_client_visibility` | 扩展属性跨客户端可见性 | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, xattr, visibility | [YAML](../../internal/cases/definitions/xattr/cross_client_visibility.yaml) |
| `xattr.cross_directory_move_preservation` | 跨目录移动保留 xattr | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, xattr, rename | [YAML](../../internal/cases/definitions/xattr/cross_directory_move_preservation.yaml) |
| `xattr.hardlink_inode_sharing` | hardlink 共享 inode xattr | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, xattr, hardlink | [YAML](../../internal/cases/definitions/xattr/hardlink_inode_sharing.yaml) |
| `xattr.rename_preservation` | rename 保留 xattr | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, xattr, rename | [YAML](../../internal/cases/definitions/xattr/rename_preservation.yaml) |
| `xattr.truncate_preservation` | truncate 保留 xattr | regression | client1, client2；独立挂载；同一文件系统 |  | multi-client, xattr, truncate | [YAML](../../internal/cases/definitions/xattr/truncate_preservation.yaml) |
| `xattr.unlink_recreate_isolation` | 扩展属性同名重建隔离 | regression | client1 |  | xattr, unlink, recreate | [YAML](../../internal/cases/definitions/xattr/unlink_recreate_isolation.yaml) |
