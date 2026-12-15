# 正式 Suite 覆盖清单

> 本清单由配置自动生成。v4 矩阵按正式参考环境筛选缓存路径。更新用 `go run ./cmd/dingofs-test-runner-suite-doc`，校验用 `go run ./cmd/dingofs-test-runner-suite-doc --check`。

按预设查适用用例，见[客户端预设与 Case 覆盖矩阵](#客户端预设与-case-覆盖矩阵)。按测试目标选择入口，见[套件选择指南](../suite-selection.md)。按用例 ID 查所属 Group，见[Case 覆盖索引](#case-覆盖索引)。

10 份配置定义了 35 个 Suite 和 146 个 Group。按每个 Group 计一次，共 373 个用例实例，选用了 136 个不同 Case（共注册 136 个）。

全部已注册 Case 均被正式 Group 选用。

## Suite 总览

选择 Suite 名称可查看成员 Group。同一 Case 被两个 Group 选用，在该 Suite 中计为两个实例。

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `attached/16-tikv.yaml` | [integration](#suite-1) | 2 | 58 |
| `attached/16-tikv.yaml` | [smoke](#suite-2) | 1 | 2 |
| `managed/16-tikv.yaml` | [integration](#suite-3) | 22 | 32 |
| `managed/16-tikv.yaml` | [smoke](#suite-4) | 1 | 1 |
| `managed/cache-capacity.yaml` | [integration](#suite-5) | 2 | 4 |
| `managed/cache-capacity.yaml` | [privileged-integration](#suite-6) | 2 | 2 |
| `managed/cache-integration.yaml` | [fault](#suite-7) | 2 | 2 |
| `managed/cache-integration.yaml` | [integration](#suite-8) | 10 | 10 |
| `managed/cache-integration.yaml` | [isolated-clients](#suite-9) | 7 | 7 |
| `managed/cache-integration.yaml` | [node-read](#suite-10) | 1 | 1 |
| `managed/cache-integration.yaml` | [remote-metadata](#suite-11) | 1 | 1 |
| `managed/cache-integration.yaml` | [smoke](#suite-12) | 4 | 4 |
| `managed/cache-integration.yaml` | [writeback-recovery](#suite-13) | 2 | 2 |
| `managed/cache-member.yaml` | [integration](#suite-14) | 1 | 8 |
| `managed/client-cache.yaml` | [integration](#suite-15) | 11 | 33 |
| `managed/client-cache.yaml` | [local-remote-cache](#suite-16) | 1 | 1 |
| `managed/consistency.yaml` | [cache-consistency](#suite-17) | 11 | 37 |
| `managed/consistency.yaml` | [cache-smoke](#suite-18) | 4 | 12 |
| `managed/consistency.yaml` | [close-to-open](#suite-19) | 4 | 28 |
| `managed/consistency.yaml` | [integration](#suite-20) | 4 | 26 |
| `managed/consistency.yaml` | [metadata-cache](#suite-21) | 13 | 13 |
| `managed/consistency.yaml` | [metadata-single](#suite-22) | 6 | 18 |
| `managed/consistency.yaml` | [multi-reader](#suite-23) | 1 | 1 |
| `managed/consistency.yaml` | [regression](#suite-24) | 1 | 1 |
| `managed/consistency.yaml` | [smoke](#suite-25) | 1 | 2 |
| `managed/filesystem-management.yaml` | [accounting](#suite-26) | 1 | 3 |
| `managed/filesystem-management.yaml` | [integration](#suite-27) | 6 | 14 |
| `managed/filesystem.yaml` | [continuous](#suite-28) | 1 | 1 |
| `managed/filesystem.yaml` | [integration](#suite-29) | 3 | 26 |
| `managed/filesystem.yaml` | [regression](#suite-30) | 1 | 2 |
| `managed/filesystem.yaml` | [tools](#suite-31) | 1 | 3 |
| `managed/recovery.yaml` | [diagnostics](#suite-32) | 8 | 8 |
| `managed/recovery.yaml` | [fault](#suite-33) | 5 | 5 |
| `managed/recovery.yaml` | [integration](#suite-34) | 3 | 3 |
| `managed/recovery.yaml` | [writeback-limited](#suite-35) | 2 | 2 |

## 客户端预设与 Case 覆盖矩阵

从客户端参数库读取 38 个预设。按参考环境筛选后的 Suite 任务和 Case 实际绑定的角色统计，同一预设下的 Case 按 ID 去重。这里只展示计划覆盖，执行结果和命中路径需查本次报告。

### 远程缓存组合

只统计两份远程参数库中开启暂存的基础组合。括号内为关联的 Case 数，空格表示尚未定义该预设。见[空缺组合评估](../../configs/profiles/clients/README.md#空缺组合评估)。

| 本地模式 | 写时填充 | 写回 | 共享组 | 独立组 |
| --- | --- | --- | --- | --- |
| 分层缓存 | 开 | 关 | [`local-and-remote-cache`](#preset-local-and-remote-cache)（2） | — |
| 分层缓存 | 开 | 开 | — | — |
| 分层缓存 | 关 | 关 | — | — |
| 分层缓存 | 关 | 开 | — | — |
| 仅本地暂存 | 开 | 关 | [`local-stage-shared-remote-fill-on-write`](#preset-local-stage-shared-remote-fill-on-write)（3） | [`local-stage-remote-fill-on-write`](#preset-local-stage-remote-fill-on-write)（1） |
| 仅本地暂存 | 开 | 开 | [`local-stage-shared-remote-writeback-fill-on`](#preset-local-stage-shared-remote-writeback-fill-on)（3） | — |
| 仅本地暂存 | 关 | 关 | [`local-stage-shared-remote-fill-on-read`](#preset-local-stage-shared-remote-fill-on-read)（3） | [`local-stage-remote-fill-on-read`](#preset-local-stage-remote-fill-on-read)（1） |
| 仅本地暂存 | 关 | 开 | [`local-stage-shared-remote-writeback-fill-off`](#preset-local-stage-shared-remote-writeback-fill-off)（3） | — |
| 仅远程组 | 开 | 关 | [`shared-remote-fill-on-write`](#preset-shared-remote-fill-on-write)（24） | [`remote-fill-on-write`](#preset-remote-fill-on-write)（15） |
| 仅远程组 | 开 | 开 | [`shared-remote-writeback-fill-on`](#preset-shared-remote-writeback-fill-on)（3） | [`remote-writeback`](#preset-remote-writeback)（3） |
| 仅远程组 | 关 | 关 | [`shared-remote-fill-on-read`](#preset-shared-remote-fill-on-read)（3） | [`remote-fill-on-read`](#preset-remote-fill-on-read)（3） |
| 仅远程组 | 关 | 开 | [`shared-remote-writeback-fill-off`](#preset-shared-remote-writeback-fill-off)（3） | — |

### 各预设适用的 Case

“默认”表示 YAML 未指定。选择 Suite 链接可查各批次的角色和用例。

| 客户端预设 | 存储 / 本地读 / 暂存 | 缓存组 / 填充 / 写回 | 其他显式设置 | Suite | Case 数 | Case ID |
| --- | --- | --- | --- | --- | ---: | --- |
| <a id="preset-fuse-metadata-off"></a>[`fuse-metadata-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/consistency/integration](#suite-20) | 1 | `meta.negative_dentry_rename_publish` |
| <a id="preset-local-and-remote-cache"></a>[`local-and-remote-cache`](../../configs/profiles/clients/remote-shared.yaml) | disk / 开 / 开 | shared / 开 / 关 | — | [managed/client-cache/local-remote-cache](#suite-16)<br>[managed/consistency/cache-consistency](#suite-17) | 2 | `cache.layered_read`<br>`data.generation_invalidation_matrix` |
| <a id="preset-local-read-cache"></a>[`local-read-cache`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 关 | — | [managed/16-tikv/integration](#suite-3)<br>[managed/client-cache/integration](#suite-15) | 3 | `cache.local_disk_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-read-cache-stage-off"></a>[`local-read-cache-stage-off`](../../configs/profiles/clients/local.yaml) | disk / 开 / 关 | — / 默认 / 关 | — | [managed/consistency/cache-consistency](#suite-17)<br>[managed/consistency/cache-smoke](#suite-18)<br>[managed/consistency/close-to-open](#suite-19)<br>[managed/recovery/diagnostics](#suite-32)<br>[managed/recovery/fault](#suite-33) | 18 | `data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.serial_strict_matrix`<br>`data.sparse_seek_write`<br>`data.unlink_recreate_visibility`<br>`meta.readdir_mutation`<br>`meta.rename_overwrite_atomicity` |
| <a id="preset-local-stage-remote-fill-on-read"></a>[`local-stage-remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 关 / 关 | — | [managed/16-tikv/integration](#suite-3)<br>[managed/cache-integration/isolated-clients](#suite-9) | 1 | `cache.local_stage_remote_fill_false_cto_read` |
| <a id="preset-local-stage-remote-fill-on-write"></a>[`local-stage-remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 开 / 关 | — | [managed/16-tikv/integration](#suite-3)<br>[managed/cache-integration/isolated-clients](#suite-9) | 1 | `cache.local_stage_remote_fill_true_cto_read` |
| <a id="preset-local-stage-shared-remote-fill-on-read"></a>[`local-stage-shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 关 | — | [managed/client-cache/integration](#suite-15) | 3 | `cache.local_stage_remote_fill_false_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-fill-on-write"></a>[`local-stage-shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 关 | — | [managed/client-cache/integration](#suite-15) | 3 | `cache.local_stage_remote_fill_true_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-off"></a>[`local-stage-shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [managed/client-cache/integration](#suite-15) | 3 | `cache.local_stage_remote_fill_false_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-on"></a>[`local-stage-shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [managed/client-cache/integration](#suite-15) | 3 | `cache.local_stage_remote_fill_true_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-writeback"></a>[`local-writeback`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""` | [managed/16-tikv/integration](#suite-3)<br>[managed/client-cache/integration](#suite-15)<br>[managed/recovery/integration](#suite-34)<br>[managed/recovery/writeback-limited](#suite-35) | 6 | `cache.local_disk_writeback_read`<br>`data.overwrite`<br>`data.writeback_remote_persistence`<br>`data.writeback_restart_recovery`<br>`data.writeback_stale_stage_no_replay`<br>`fs.smoke` |
| <a id="preset-local-writeback-backlog"></a>[`local-writeback-backlog`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s<br>分片 1<br>上传并发 1 | [managed/recovery/writeback-limited](#suite-35) | 1 | `data.writeback_restart_recovery` |
| <a id="preset-local-writeback-default-suffix"></a>[`local-writeback-default-suffix`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | — | [managed/consistency/cache-consistency](#suite-17)<br>[managed/consistency/cache-smoke](#suite-18)<br>[managed/consistency/close-to-open](#suite-19)<br>[managed/consistency/metadata-cache](#suite-21)<br>[managed/consistency/metadata-single](#suite-22)<br>[managed/recovery/diagnostics](#suite-32)<br>[managed/recovery/fault](#suite-33) | 26 | `data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.generation_invalidation_matrix`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.serial_strict_matrix`<br>`data.size_transition_matrix`<br>`data.sparse_seek_write`<br>`data.two_writer_truncate_append`<br>`data.writeback_recreate_inode`<br>`data.writeback_rename_held_fd`<br>`data.writeback_rename_publish`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.remote_metadata_matrix`<br>`meta.rename_overwrite_atomicity` |
| <a id="preset-local-writeback-fuse-attr-off"></a>[`local-writeback-fuse-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒 | [managed/consistency/metadata-cache](#suite-21)<br>[managed/consistency/metadata-single](#suite-22) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-entry-off"></a>[`local-writeback-fuse-entry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 目录项 0 秒 | [managed/consistency/metadata-cache](#suite-21)<br>[managed/consistency/metadata-single](#suite-22) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-off"></a>[`local-writeback-fuse-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/consistency/metadata-cache](#suite-21) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-fuse-readdir-off"></a>[`local-writeback-fuse-readdir-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE readdir 关 | [managed/consistency/metadata-cache](#suite-21)<br>[managed/consistency/metadata-single](#suite-22) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-vfs-off"></a>[`local-writeback-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/consistency/metadata-cache](#suite-21) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-rate-limited"></a>[`local-writeback-rate-limited`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s | [managed/recovery/writeback-limited](#suite-35) | 1 | `data.writeback_stale_stage_no_replay` |
| <a id="preset-local-writeback-vfs-dentry-off"></a>[`local-writeback-vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒 | [managed/consistency/metadata-single](#suite-22) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-inode-attr-off"></a>[`local-writeback-vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS inode 0 秒 | [managed/consistency/metadata-single](#suite-22) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-off"></a>[`local-writeback-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [managed/consistency/metadata-cache](#suite-21) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-no-cache"></a>[`no-cache`](../../configs/profiles/clients/local.yaml) | none / 关 / 开 | — / 关 / 关 | — | [managed/16-tikv/integration](#suite-3)<br>[managed/16-tikv/smoke](#suite-4)<br>[managed/client-cache/integration](#suite-15)<br>[managed/consistency/cache-consistency](#suite-17)<br>[managed/consistency/cache-smoke](#suite-18)<br>[managed/consistency/close-to-open](#suite-19)<br>[managed/consistency/integration](#suite-20)<br>[managed/consistency/smoke](#suite-25)<br>[managed/recovery/diagnostics](#suite-32)<br>[managed/recovery/fault](#suite-33) | 37 | `cache.no_cache_read`<br>`data.append_visibility`<br>`data.chunk_boundary_partial_overwrite`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remount_persistence`<br>`data.sparse_seek_write`<br>`data.truncate_append_visibility`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_open_fd`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`meta.batch_namespace_visibility`<br>`meta.deep_path_functionality`<br>`meta.directory_tree_rename_visibility`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.readdir_pagination_large_dir`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_recreate_old_visibility`<br>`meta.rename_visibility`<br>`meta.single_dir_create_visibility` |
| <a id="preset-no-cache-stage-off"></a>[`no-cache-stage-off`](../../configs/profiles/clients/local.yaml) | none / 关 / 关 | — / 关 / 关 | — | [managed/16-tikv/integration](#suite-3)<br>[managed/consistency/cache-consistency](#suite-17)<br>[managed/consistency/multi-reader](#suite-23)<br>[managed/filesystem-management/accounting](#suite-26)<br>[managed/filesystem-management/integration](#suite-27)<br>[managed/filesystem/continuous](#suite-28)<br>[managed/filesystem/integration](#suite-29)<br>[managed/filesystem/regression](#suite-30)<br>[managed/filesystem/tools](#suite-31)<br>[managed/recovery/fault](#suite-33) | 47 | `data.fdatasync_open_crash_recovery`<br>`data.hardlink_inode_coherence`<br>`data.hardlink_open_fd_lifecycle`<br>`data.multi_reader_visibility`<br>`data.rename_open_fd_persistence`<br>`data.size_transition_matrix`<br>`data.symlink_semantics`<br>`data.truncate_append_continuous_visibility`<br>`data.truncate_open_fd_visibility`<br>`data.write_during_read_consistency`<br>`dirstat.basic_delta_matrix`<br>`dirstat.recursive_reconcile`<br>`dirstat.rename_accounting`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`metadata.cross_client_manifest_10k`<br>`metadata.ctime_cross_client`<br>`metadata.directory_attr_roundtrip`<br>`metadata.mtime_cross_client`<br>`metadata.permission_change_visibility`<br>`metadata.readdir_stat_manifest_consistency`<br>`metadata.rename_overwrite_identity`<br>`metadata.rsync_incremental`<br>`metadata.rsync_small_file_dataset`<br>`metadata.tar_backup_restore`<br>`metadata.three_client_convergence`<br>`metadata.unlink_recreate_identity`<br>`mount_subdir.bidirectional_visibility`<br>`mount_subdir.nested_mapping`<br>`mount_subdir.remount_persistence`<br>`mount_subdir.rename_boundary_visibility`<br>`quota.cross_directory_move_accounting`<br>`quota.fs_capacity_boundary`<br>`quota.fs_inode_boundary`<br>`quota.mutation_reclaim_matrix`<br>`quota.subdir_capacity_inode_matrix`<br>`trash.delete_restore_integrity`<br>`warmup.directory_filelist_matrix`<br>`xattr.cross_client_visibility`<br>`xattr.cross_directory_move_preservation`<br>`xattr.hardlink_inode_sharing`<br>`xattr.large_value_boundary`<br>`xattr.lifecycle_matrix`<br>`xattr.namespace_mutation_matrix`<br>`xattr.rename_preservation`<br>`xattr.truncate_preservation`<br>`xattr.unlink_recreate_isolation` |
| <a id="preset-remote-fill-on-read"></a>[`remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 关 / 关 | — | [managed/16-tikv/integration](#suite-3)<br>[managed/cache-integration/integration](#suite-8)<br>[managed/cache-integration/isolated-clients](#suite-9)<br>[managed/cache-integration/node-read](#suite-10)<br>[managed/cache-integration/smoke](#suite-12) | 3 | `cache.joint_remote_lazy_fill_read`<br>`cache.joint_remote_node_read`<br>`cache.remote_read_fill_false` |
| <a id="preset-remote-fill-on-write"></a>[`remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 关 | — | [managed/16-tikv/integration](#suite-3)<br>[managed/cache-integration/fault](#suite-7)<br>[managed/cache-integration/integration](#suite-8)<br>[managed/cache-integration/isolated-clients](#suite-9)<br>[managed/cache-integration/remote-metadata](#suite-11)<br>[managed/cache-integration/smoke](#suite-12) | 15 | `cache.joint_remote_delete_recreate`<br>`cache.joint_remote_direct_read`<br>`cache.joint_remote_fill_write_read`<br>`cache.joint_remote_overwrite_refresh`<br>`cache.joint_remote_remount_persistence`<br>`cache.joint_remote_rename_visibility`<br>`cache.joint_remote_repeated_hit`<br>`cache.joint_remote_truncate_refresh`<br>`cache.member_outage_overwrite_visibility`<br>`cache.member_outage_read`<br>`cache.remote_read`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix` |
| <a id="preset-remote-writeback"></a>[`remote-writeback`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 开 | 写回后缀 `""` | [managed/cache-integration/integration](#suite-8)<br>[managed/cache-integration/writeback-recovery](#suite-13) | 3 | `cache.joint_remote_writeback_flush`<br>`cache.joint_remote_writeback_flushed_restart`<br>`cache.joint_remote_writeback_pending_restart` |
| <a id="preset-shared-remote-fill-on-read"></a>[`shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 关 | — | [managed/client-cache/integration](#suite-15) | 3 | `cache.remote_read_fill_false`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-fill-on-write"></a>[`shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 关 | — | [managed/client-cache/integration](#suite-15)<br>[managed/consistency/cache-consistency](#suite-17)<br>[managed/consistency/cache-smoke](#suite-18)<br>[managed/consistency/close-to-open](#suite-19)<br>[managed/consistency/metadata-cache](#suite-21)<br>[managed/consistency/regression](#suite-24)<br>[managed/recovery/diagnostics](#suite-32)<br>[managed/recovery/fault](#suite-33) | 24 | `cache.remote_read`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`data.serial_strict_matrix`<br>`data.sparse_seek_write`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`meta.directory_tree_rename_visibility`<br>`meta.readdir_mutation`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-dentry-off"></a>[`shared-remote-fuse-dentry-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/consistency/metadata-cache](#suite-21) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-inode-off"></a>[`shared-remote-fuse-inode-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/consistency/metadata-cache](#suite-21) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-off"></a>[`shared-remote-fuse-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/consistency/metadata-cache](#suite-21) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-vfs-off"></a>[`shared-remote-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/consistency/metadata-cache](#suite-21) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-vfs-off"></a>[`shared-remote-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [managed/consistency/metadata-cache](#suite-21) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-writeback-fill-off"></a>[`shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [managed/client-cache/integration](#suite-15) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-writeback-fill-on"></a>[`shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [managed/client-cache/integration](#suite-15) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-vfs-dentry-off"></a>[`vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS 目录项 0 秒 | [managed/consistency/integration](#suite-20) | 1 | `meta.negative_dentry_rename_publish` |
| <a id="preset-vfs-inode-attr-off"></a>[`vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS inode 0 秒 | [managed/consistency/integration](#suite-20) | 1 | `meta.negative_dentry_rename_publish` |

## Group 明细

客户端角色与 Profile 来自 Group 声明。用 `validate --environment` 校验配置，用 `plan` 检查现场资源和挂载条件。

### attached/16-tikv.yaml

[套件 YAML](../../configs/suites/attached/16-tikv.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-1"></a>`integration` | [integration--single-client](#group-2)<br>[integration--cross-client](#group-1) |
| <a id="suite-2"></a>`smoke` | [smoke--single-client](#group-3) |

<a id="group-1"></a>

#### integration--cross-client

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.append_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_visibility` |
| `meta.rename_visibility` |
| `data.sparse_seek_write` |
| `data.disjoint_pwrite` |
| `data.unlink_open_fd` |
| `meta.readdir_mutation` |
| `meta.readdir_pagination_large_dir` |
| `meta.single_dir_create_visibility` |
| `data.close_to_open_visibility` |
| `data.fsync_visibility` |
| `data.truncate_append_visibility` |
| `data.truncate_append_continuous_visibility` |
| `data.truncate_extend_zero_fill` |
| `io.block_size_integrity_matrix` |
| `io.random_sequential_pattern_matrix` |
| `meta.batch_namespace_visibility` |
| `meta.deep_path_functionality` |
| `meta.directory_tree_rename_visibility` |
| `meta.negative_dentry_create_publish` |
| `meta.negative_dentry_rename_publish` |
| `meta.rename_overwrite_atomicity` |
| `meta.rename_recreate_old_visibility` |
| `metadata.ctime_cross_client` |
| `metadata.mtime_cross_client` |
| `metadata.directory_attr_roundtrip` |
| `metadata.rename_overwrite_identity` |
| `metadata.unlink_recreate_identity` |
| `xattr.cross_client_visibility` |
| `xattr.rename_preservation` |
| `xattr.cross_directory_move_preservation` |
| `xattr.truncate_preservation` |
| `xattr.hardlink_inode_sharing` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.serial_strict_matrix` |
| `data.size_transition_matrix` |
| `data.writeback_rename_publish` |
| `data.hardlink_inode_coherence` |
| `data.hardlink_open_fd_lifecycle` |
| `data.rename_open_fd_persistence` |
| `data.symlink_semantics` |
| `data.truncate_open_fd_visibility` |
| `data.write_during_read_consistency` |
| `meta.remote_metadata_matrix` |
| `metadata.cross_client_manifest_10k` |
| `metadata.readdir_stat_manifest_consistency` |

<a id="group-2"></a>

#### integration--single-client

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `xattr.lifecycle_matrix` |
| `xattr.namespace_mutation_matrix` |
| `xattr.unlink_recreate_isolation` |
| `xattr.large_value_boundary` |

<a id="group-3"></a>

#### smoke--single-client

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

### managed/16-tikv.yaml

[套件 YAML](../../configs/suites/managed/16-tikv.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-3"></a>`integration` | [integration--remote-reader--cache.remote_read](#group-19)<br>[integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-20)<br>[integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-21)<br>[integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-22)<br>[integration--local-disk-cache-cto](#group-13)<br>[integration--local-disk-cache-writeback](#group-14)<br>[integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-15)<br>[integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-16)<br>[integration--no-cache](#group-17)<br>[integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-18)<br>[integration--joint-fill--cache.joint_remote_fill_write_read](#group-7)<br>[integration--joint-fill--cache.joint_remote_repeated_hit](#group-10)<br>[integration--joint-fill--cache.joint_remote_direct_read](#group-6)<br>[integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-8)<br>[integration--joint-fill--cache.joint_remote_truncate_refresh](#group-11)<br>[integration--joint-fill--cache.joint_remote_rename_visibility](#group-9)<br>[integration--joint-fill--cache.joint_remote_delete_recreate](#group-5)<br>[integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-12)<br>[integration--cache-members](#group-4)<br>[integration--three-clients](#group-25)<br>[integration--subdir-scope](#group-24)<br>[integration--subdir-nested](#group-23) |
| <a id="suite-4"></a>`smoke` | [smoke--no-cache](#group-26) |

<a id="group-4"></a>

#### integration--cache-members

| Case（展开顺序） |
| --- |
| `cache_node.start_conf` |
| `cache_node.member_list` |
| `cache_node.member_weight` |
| `cache_node.member_unlock` |
| `cache_node.member_leave` |
| `cache_node.member_delete` |
| `cache_node.sigterm_restart` |
| `cache_node.sigkill_restart` |

<a id="group-5"></a>

#### integration--joint-fill--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-6"></a>

#### integration--joint-fill--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-7"></a>

#### integration--joint-fill--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-8"></a>

#### integration--joint-fill--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-9"></a>

#### integration--joint-fill--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-10"></a>

#### integration--joint-fill--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-11"></a>

#### integration--joint-fill--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-12"></a>

#### integration--joint-lazy--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-13"></a>

#### integration--local-disk-cache-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `cache.local_disk_read` |

<a id="group-14"></a>

#### integration--local-disk-cache-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） |
| --- |
| `cache.local_disk_writeback_read` |

<a id="group-15"></a>

#### integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-16"></a>

#### integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-17"></a>

#### integration--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `cache.no_cache_read` |

<a id="group-18"></a>

#### integration--remote-only-fill-false-cto--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-19"></a>

#### integration--remote-reader--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-20"></a>

#### integration--remote-writer-reader--data.remote_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-21"></a>

#### integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-22"></a>

#### integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-23"></a>

#### integration--subdir-nested

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.nested_mapping` |
| `mount_subdir.rename_boundary_visibility` |

<a id="group-24"></a>

#### integration--subdir-scope

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.bidirectional_visibility` |

<a id="group-25"></a>

#### integration--three-clients

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.multi_reader_visibility` |
| `metadata.permission_change_visibility` |
| `metadata.three_client_convergence` |

<a id="group-26"></a>

#### smoke--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `cache.no_cache_read` |

### managed/cache-capacity.yaml

[套件 YAML](../../configs/suites/managed/cache-capacity.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-5"></a>`integration` | [integration--directories](#group-28)<br>[integration--capacity](#group-27) |
| <a id="suite-6"></a>`privileged-integration` | [privileged-integration--threshold-10pct](#group-29)<br>[privileged-integration--threshold-5pct](#group-30) |

<a id="group-27"></a>

#### integration--capacity

| Case（展开顺序） |
| --- |
| `cache_node.multi_dir_size_ratio_initialization` |
| `cache_node.capacity_ratio_configuration` |

<a id="group-28"></a>

#### integration--directories

| Case（展开顺序） |
| --- |
| `cache_node.multi_cache_dirs_initialization` |
| `cache_node.multi_dir_independent_status` |

<a id="group-29"></a>

#### privileged-integration--threshold-10pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_10pct` |

<a id="group-30"></a>

#### privileged-integration--threshold-5pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_5pct` |

### managed/cache-integration.yaml

[套件 YAML](../../configs/suites/managed/cache-integration.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-7"></a>`fault` | [fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-32)<br>[fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-31) |
| <a id="suite-8"></a>`integration` | [integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-36)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-40)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-35)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-38)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-37)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-41)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-39)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-34)<br>[integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-33)<br>[integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-42) |
| <a id="suite-9"></a>`isolated-clients` | [isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-47)<br>[isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-43)<br>[isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-44)<br>[isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-45)<br>[isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-48)<br>[isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-49)<br>[isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-46) |
| <a id="suite-10"></a>`node-read` | [node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-50) |
| <a id="suite-11"></a>`remote-metadata` | [remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-51) |
| <a id="suite-12"></a>`smoke` | [smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-54)<br>[smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-55)<br>[smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-53)<br>[smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-52) |
| <a id="suite-13"></a>`writeback-recovery` | [writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-57)<br>[writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-56) |

<a id="group-31"></a>

#### fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.member_outage_overwrite_visibility` |

<a id="group-32"></a>

#### fault--single.isolated-remote.fill-on-write--cache.member_outage_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.member_outage_read` |

<a id="group-33"></a>

#### integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-34"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-35"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-36"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-37"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-38"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_remount_persistence` |

<a id="group-39"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-40"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-41"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-42"></a>

#### integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flush` |

<a id="group-43"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-44"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-45"></a>

#### isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-46"></a>

#### isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-47"></a>

#### isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-48"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-49"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-50"></a>

#### node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_node_read` |

<a id="group-51"></a>

#### remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-52"></a>

#### smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-53"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-54"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-55"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-56"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flushed_restart` |

<a id="group-57"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_pending_restart` |

### managed/cache-member.yaml

[套件 YAML](../../configs/suites/managed/cache-member.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-14"></a>`integration` | [integration--members](#group-58) |

<a id="group-58"></a>

#### integration--members

| Case（展开顺序） |
| --- |
| `cache_node.start_conf` |
| `cache_node.member_list` |
| `cache_node.member_weight` |
| `cache_node.member_unlock` |
| `cache_node.member_leave` |
| `cache_node.member_delete` |
| `cache_node.sigterm_restart` |
| `cache_node.sigkill_restart` |

### managed/client-cache.yaml

[套件 YAML](../../configs/suites/managed/client-cache.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-15"></a>`integration` | [integration--single.no-cache.stage-on](#group-65)<br>[integration--single.local-read.stage-on](#group-59)<br>[integration--single.local-writeback.all-suffixes](#group-64)<br>[integration--single.local-stage-shared-remote.fill-on-read](#group-60)<br>[integration--single.local-stage-shared-remote.writeback-fill-off](#group-62)<br>[integration--single.local-stage-shared-remote.fill-on-write](#group-61)<br>[integration--single.local-stage-shared-remote.writeback-fill-on](#group-63)<br>[integration--single.shared-remote.fill-on-read](#group-66)<br>[integration--single.shared-remote.writeback-fill-off](#group-68)<br>[integration--single.shared-remote.fill-on-write](#group-67)<br>[integration--single.shared-remote.writeback-fill-on](#group-69) |
| <a id="suite-16"></a>`local-remote-cache` | [local-remote-cache--single.layered-cache](#group-70) |

<a id="group-59"></a>

#### integration--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_read` |

<a id="group-60"></a>

#### integration--single.local-stage-shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-61"></a>

#### integration--single.local-stage-shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-62"></a>

#### integration--single.local-stage-shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_writeback_read` |

<a id="group-63"></a>

#### integration--single.local-stage-shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-on |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_writeback_read` |

<a id="group-64"></a>

#### integration--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_writeback_read` |

<a id="group-65"></a>

#### integration--single.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.no_cache_read` |

<a id="group-66"></a>

#### integration--single.shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read_fill_false` |

<a id="group-67"></a>

#### integration--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read` |

<a id="group-68"></a>

#### integration--single.shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

<a id="group-69"></a>

#### integration--single.shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-on |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

<a id="group-70"></a>

#### local-remote-cache--single.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `cache.layered_read` |

### managed/consistency.yaml

[套件 YAML](../../configs/suites/managed/consistency.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-17"></a>`cache-consistency` | [cache-consistency--dual.local-read.stage-off](#group-71)<br>[cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-75)<br>[cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[cache-consistency--triple.local-writeback.default-suffix](#group-78)<br>[cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-80)<br>[cache-consistency--triple.local-writeback.default-suffix--block-2](#group-79)<br>[cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-81)<br>[cache-consistency--triple.local-read.stage-off](#group-77)<br>[cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-76)<br>[cache-consistency--dual.no-cache.stage-off](#group-73) |
| <a id="suite-18"></a>`cache-smoke` | [cache-smoke--dual.local-read.stage-off](#group-82)<br>[cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-85)<br>[cache-smoke--dual.shared-remote.fill-on-write](#group-84)<br>[cache-smoke--dual.local-writeback.default-suffix](#group-83) |
| <a id="suite-19"></a>`close-to-open` | [close-to-open--dual.no-cache.stage-on](#group-88)<br>[close-to-open--dual.local-read.stage-off](#group-86)<br>[close-to-open--dual.shared-remote.fill-on-write](#group-89)<br>[close-to-open--dual.local-writeback.default-suffix](#group-87) |
| <a id="suite-20"></a>`integration` | [integration--dual.no-cache.stage-on](#group-93)<br>[integration--dual.no-cache.reader-vfs-dentry-off](#group-91)<br>[integration--dual.no-cache.reader-vfs-inode-attr-off](#group-92)<br>[integration--dual.no-cache.reader-fuse-metadata-off](#group-90) |
| <a id="suite-21"></a>`metadata-cache` | [metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-106)<br>[metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-102)<br>[metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-105)<br>[metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-104)<br>[metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-100)<br>[metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-101)<br>[metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-103)<br>[metadata-cache--dual.shared-remote.fill-on-write](#group-94)<br>[metadata-cache--dual.shared-remote.reader-fuse-off](#group-97)<br>[metadata-cache--dual.shared-remote.reader-vfs-off](#group-99)<br>[metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-98)<br>[metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-96)<br>[metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-95) |
| <a id="suite-22"></a>`metadata-single` | [metadata-single--dual.local-writeback.default-suffix](#group-107)<br>[metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-111)<br>[metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-112)<br>[metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-108)<br>[metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-109)<br>[metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-110) |
| <a id="suite-23"></a>`multi-reader` | [multi-reader--triple.no-cache.stage-off](#group-113) |
| <a id="suite-24"></a>`regression` | [regression--dual.shared-remote.fill-on-write](#group-114) |
| <a id="suite-25"></a>`smoke` | [smoke--dual.no-cache.stage-on](#group-115) |

<a id="group-71"></a>

#### cache-consistency--dual.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.unlink_recreate_visibility` |
| `meta.rename_overwrite_atomicity` |
| `data.close_to_open_visibility` |
| `data.serial_strict_matrix` |
| `data.sparse_seek_write` |
| `data.disjoint_pwrite` |
| `meta.readdir_mutation` |

<a id="group-72"></a>

#### cache-consistency--dual.local-writeback.default-suffix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `meta.rename_overwrite_atomicity` |
| `data.fsync_visibility` |
| `data.close_to_open_visibility` |
| `data.size_transition_matrix` |
| `data.serial_strict_matrix` |
| `data.writeback_rename_publish` |
| `data.sparse_seek_write` |
| `data.disjoint_pwrite` |
| `meta.readdir_mutation` |

<a id="group-73"></a>

#### cache-consistency--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.size_transition_matrix` |

<a id="group-74"></a>

#### cache-consistency--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |
| `data.close_to_open_visibility` |
| `meta.remote_cache_rename_overwrite_atomicity` |
| `data.serial_strict_matrix` |
| `meta.directory_tree_rename_visibility` |
| `meta.remote_metadata_matrix` |
| `data.sparse_seek_write` |
| `data.disjoint_pwrite` |
| `meta.readdir_mutation` |

<a id="group-75"></a>

#### cache-consistency--dual.writer-no-cache.reader-shared-remote

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.remote_cache_overwrite_visibility` |
| `data.unlink_recreate_visibility` |

<a id="group-76"></a>

#### cache-consistency--triple.layered-cache--data.generation_invalidation_matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |
| `client3` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `data.generation_invalidation_matrix` |

<a id="group-77"></a>

#### cache-consistency--triple.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |
| `client3` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.chunk_cache_matrix` |

<a id="group-78"></a>

#### cache-consistency--triple.local-writeback.default-suffix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.chunk_cache_matrix` |

<a id="group-79"></a>

#### cache-consistency--triple.local-writeback.default-suffix--block-2

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.writeback_rename_held_fd` |
| `data.writeback_recreate_inode` |

<a id="group-80"></a>

#### cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.generation_invalidation_matrix` |

<a id="group-81"></a>

#### cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-82"></a>

#### cache-smoke--dual.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.unlink_recreate_visibility` |
| `meta.rename_overwrite_atomicity` |
| `data.close_to_open_visibility` |

<a id="group-83"></a>

#### cache-smoke--dual.local-writeback.default-suffix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `meta.rename_overwrite_atomicity` |
| `data.fsync_visibility` |
| `data.close_to_open_visibility` |

<a id="group-84"></a>

#### cache-smoke--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |
| `data.close_to_open_visibility` |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-85"></a>

#### cache-smoke--dual.writer-no-cache.reader-shared-remote

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.remote_cache_overwrite_visibility` |
| `data.unlink_recreate_visibility` |

<a id="group-86"></a>

#### close-to-open--dual.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |
| `data.overwrite_reopen_visibility` |

<a id="group-87"></a>

#### close-to-open--dual.local-writeback.default-suffix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |
| `data.overwrite_reopen_visibility` |

<a id="group-88"></a>

#### close-to-open--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |
| `data.overwrite_reopen_visibility` |

<a id="group-89"></a>

#### close-to-open--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |
| `data.overwrite_reopen_visibility` |

<a id="group-90"></a>

#### integration--dual.no-cache.reader-fuse-metadata-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | fuse-metadata-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-91"></a>

#### integration--dual.no-cache.reader-vfs-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-92"></a>

#### integration--dual.no-cache.reader-vfs-inode-attr-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-inode-attr-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-93"></a>

#### integration--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `meta.rename_visibility` |
| `meta.negative_dentry_create_publish` |
| `data.truncate_visibility` |
| `data.truncate_extend_zero_fill` |
| `data.fsync_visibility` |
| `data.close_to_open_visibility` |
| `meta.single_dir_create_visibility` |
| `meta.deep_path_functionality` |
| `data.unlink_recreate_visibility` |
| `meta.rename_overwrite_atomicity` |
| `meta.negative_dentry_rename_publish` |
| `meta.rename_recreate_old_visibility` |
| `meta.batch_namespace_visibility` |
| `meta.directory_tree_rename_visibility` |
| `data.append_visibility` |
| `data.truncate_append_visibility` |
| `meta.readdir_mutation` |
| `data.disjoint_pwrite` |
| `data.sparse_seek_write` |
| `meta.readdir_pagination_large_dir` |
| `data.unlink_open_fd` |
| `data.chunk_boundary_partial_overwrite` |
| `data.remount_persistence` |

<a id="group-94"></a>

#### metadata-cache--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-95"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-96"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-inode-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-inode-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-97"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-98"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-vfs-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-vfs-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-99"></a>

#### metadata-cache--dual.shared-remote.reader-vfs-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-vfs-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-100"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-attr-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-101"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-entry-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-102"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-103"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-readdir-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-104"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-vfs-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-105"></a>

#### metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-vfs-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-106"></a>

#### metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-107"></a>

#### metadata-single--dual.local-writeback.default-suffix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |
| `meta.negative_dentry_create_publish` |
| `meta.negative_dentry_rename_publish` |

<a id="group-108"></a>

#### metadata-single--dual.local-writeback.reader-fuse-attr-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-attr-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |
| `meta.negative_dentry_create_publish` |
| `meta.negative_dentry_rename_publish` |

<a id="group-109"></a>

#### metadata-single--dual.local-writeback.reader-fuse-entry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-entry-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |
| `meta.negative_dentry_create_publish` |
| `meta.negative_dentry_rename_publish` |

<a id="group-110"></a>

#### metadata-single--dual.local-writeback.reader-fuse-readdir-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-readdir-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |
| `meta.negative_dentry_create_publish` |
| `meta.negative_dentry_rename_publish` |

<a id="group-111"></a>

#### metadata-single--dual.local-writeback.reader-vfs-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-vfs-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |
| `meta.negative_dentry_create_publish` |
| `meta.negative_dentry_rename_publish` |

<a id="group-112"></a>

#### metadata-single--dual.local-writeback.reader-vfs-inode-attr-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-vfs-inode-attr-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |
| `meta.negative_dentry_create_publish` |
| `meta.negative_dentry_rename_publish` |

<a id="group-113"></a>

#### multi-reader--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.multi_reader_visibility` |

<a id="group-114"></a>

#### regression--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

<a id="group-115"></a>

#### smoke--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `meta.rename_visibility` |
| `data.fsync_visibility` |

### managed/filesystem-management.yaml

[套件 YAML](../../configs/suites/managed/filesystem-management.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-26"></a>`accounting` | [accounting--dirstat-control](#group-116) |
| <a id="suite-27"></a>`integration` | [integration--subdir-scope](#group-120)<br>[integration--subdir-nested](#group-119)<br>[integration--quota-control](#group-118)<br>[integration--dirstat-control](#group-117)<br>[integration--warmup-control](#group-122)<br>[integration--trash-control](#group-121) |

<a id="group-116"></a>

#### accounting--dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `dirstat.basic_delta_matrix` |
| `dirstat.rename_accounting` |
| `dirstat.recursive_reconcile` |

<a id="group-117"></a>

#### integration--dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `dirstat.basic_delta_matrix` |
| `dirstat.rename_accounting` |
| `dirstat.recursive_reconcile` |

<a id="group-118"></a>

#### integration--quota-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `quota.fs_capacity_boundary` |
| `quota.fs_inode_boundary` |
| `quota.subdir_capacity_inode_matrix` |
| `quota.mutation_reclaim_matrix` |
| `quota.cross_directory_move_accounting` |

<a id="group-119"></a>

#### integration--subdir-nested

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.nested_mapping` |
| `mount_subdir.rename_boundary_visibility` |

<a id="group-120"></a>

#### integration--subdir-scope

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.bidirectional_visibility` |
| `mount_subdir.remount_persistence` |

<a id="group-121"></a>

#### integration--trash-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `trash.delete_restore_integrity` |

<a id="group-122"></a>

#### integration--warmup-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `warmup.directory_filelist_matrix` |

### managed/filesystem.yaml

[套件 YAML](../../configs/suites/managed/filesystem.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-28"></a>`continuous` | [continuous--dual.no-cache.stage-off](#group-123) |
| <a id="suite-29"></a>`integration` | [integration--dual.no-cache.stage-off](#group-124)<br>[integration--triple.no-cache.stage-off](#group-126)<br>[integration--single.no-cache.stage-off](#group-125) |
| <a id="suite-30"></a>`regression` | [regression--dual.no-cache.stage-off](#group-127) |
| <a id="suite-31"></a>`tools` | [tools--dual.no-cache.stage-off](#group-128) |

<a id="group-123"></a>

#### continuous--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.truncate_append_continuous_visibility` |

<a id="group-124"></a>

#### integration--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.write_during_read_consistency` |
| `data.rename_open_fd_persistence` |
| `data.truncate_open_fd_visibility` |
| `data.hardlink_open_fd_lifecycle` |
| `io.block_size_integrity_matrix` |
| `io.random_sequential_pattern_matrix` |
| `xattr.rename_preservation` |
| `xattr.cross_directory_move_preservation` |
| `xattr.truncate_preservation` |
| `xattr.hardlink_inode_sharing` |
| `metadata.cross_client_manifest_10k` |
| `data.hardlink_inode_coherence` |
| `data.symlink_semantics` |
| `xattr.cross_client_visibility` |

<a id="group-125"></a>

#### integration--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `xattr.lifecycle_matrix` |
| `xattr.namespace_mutation_matrix` |
| `xattr.unlink_recreate_isolation` |
| `xattr.large_value_boundary` |

<a id="group-126"></a>

#### integration--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.ctime_cross_client` |
| `metadata.mtime_cross_client` |
| `metadata.directory_attr_roundtrip` |
| `metadata.rename_overwrite_identity` |
| `metadata.unlink_recreate_identity` |
| `metadata.readdir_stat_manifest_consistency` |
| `metadata.three_client_convergence` |
| `metadata.permission_change_visibility` |

<a id="group-127"></a>

#### regression--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.write_during_read_consistency` |
| `metadata.tar_backup_restore` |

<a id="group-128"></a>

#### tools--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.rsync_incremental` |
| `metadata.rsync_small_file_dataset` |
| `metadata.tar_backup_restore` |

### managed/recovery.yaml

[套件 YAML](../../configs/suites/managed/recovery.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-32"></a>`diagnostics` | [diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-133)<br>[diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-134)<br>[diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-129)<br>[diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-130)<br>[diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-135)<br>[diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-136)<br>[diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-131)<br>[diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-132) |
| <a id="suite-33"></a>`fault` | [fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-139)<br>[fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-140)<br>[fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-137)<br>[fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-141)<br>[fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-138) |
| <a id="suite-34"></a>`integration` | [integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-144)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-143)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-142) |
| <a id="suite-35"></a>`writeback-limited` | [writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-146)<br>[writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-145) |

<a id="group-129"></a>

#### diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-130"></a>

#### diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-131"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-132"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-133"></a>

#### diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-134"></a>

#### diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-135"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-136"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-137"></a>

#### fault--dual.local-read.stage-off--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-138"></a>

#### fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-139"></a>

#### fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fdatasync_open_crash_recovery` |

<a id="group-140"></a>

#### fault--dual.no-cache.stage-on--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-141"></a>

#### fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-142"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_remote_persistence` |

<a id="group-143"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-144"></a>

#### integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_stale_stage_no_replay` |

<a id="group-145"></a>

#### writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-backlog |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-146"></a>

#### writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-rate-limited |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_stale_stage_no_replay` |

## Case 覆盖索引

| Case | 正式 Group 是否选用 | Group |
| --- | --- | --- |
| `cache.joint_remote_delete_recreate` | 已选择 | [managed/16-tikv.yaml/integration--joint-fill--cache.joint_remote_delete_recreate](#group-5)<br>[managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-34) |
| `cache.joint_remote_direct_read` | 已选择 | [managed/16-tikv.yaml/integration--joint-fill--cache.joint_remote_direct_read](#group-6)<br>[managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-35)<br>[managed/cache-integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-53) |
| `cache.joint_remote_fill_write_read` | 已选择 | [managed/16-tikv.yaml/integration--joint-fill--cache.joint_remote_fill_write_read](#group-7)<br>[managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-36)<br>[managed/cache-integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-54) |
| `cache.joint_remote_lazy_fill_read` | 已选择 | [managed/16-tikv.yaml/integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-12)<br>[managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-33)<br>[managed/cache-integration.yaml/smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-52) |
| `cache.joint_remote_node_read` | 已选择 | [managed/cache-integration.yaml/node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-50) |
| `cache.joint_remote_overwrite_refresh` | 已选择 | [managed/16-tikv.yaml/integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-8)<br>[managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-37) |
| `cache.joint_remote_remount_persistence` | 已选择 | [managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-38) |
| `cache.joint_remote_rename_visibility` | 已选择 | [managed/16-tikv.yaml/integration--joint-fill--cache.joint_remote_rename_visibility](#group-9)<br>[managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-39) |
| `cache.joint_remote_repeated_hit` | 已选择 | [managed/16-tikv.yaml/integration--joint-fill--cache.joint_remote_repeated_hit](#group-10)<br>[managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-40)<br>[managed/cache-integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-55) |
| `cache.joint_remote_truncate_refresh` | 已选择 | [managed/16-tikv.yaml/integration--joint-fill--cache.joint_remote_truncate_refresh](#group-11)<br>[managed/cache-integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-41) |
| `cache.joint_remote_writeback_flush` | 已选择 | [managed/cache-integration.yaml/integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-42) |
| `cache.joint_remote_writeback_flushed_restart` | 已选择 | [managed/cache-integration.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-56) |
| `cache.joint_remote_writeback_pending_restart` | 已选择 | [managed/cache-integration.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-57) |
| `cache.layered_read` | 已选择 | [managed/client-cache.yaml/local-remote-cache--single.layered-cache](#group-70) |
| `cache.local_disk_read` | 已选择 | [managed/16-tikv.yaml/integration--local-disk-cache-cto](#group-13)<br>[managed/client-cache.yaml/integration--single.local-read.stage-on](#group-59) |
| `cache.local_disk_writeback_read` | 已选择 | [managed/16-tikv.yaml/integration--local-disk-cache-writeback](#group-14)<br>[managed/client-cache.yaml/integration--single.local-writeback.all-suffixes](#group-64) |
| `cache.local_stage_remote_fill_false_cto_read` | 已选择 | [managed/16-tikv.yaml/integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-15)<br>[managed/cache-integration.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-48)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-60) |
| `cache.local_stage_remote_fill_false_writeback_read` | 已选择 | [managed/client-cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-62) |
| `cache.local_stage_remote_fill_true_cto_read` | 已选择 | [managed/16-tikv.yaml/integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-16)<br>[managed/cache-integration.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-49)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-61) |
| `cache.local_stage_remote_fill_true_writeback_read` | 已选择 | [managed/client-cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-63) |
| `cache.member_outage_overwrite_visibility` | 已选择 | [managed/cache-integration.yaml/fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-31) |
| `cache.member_outage_read` | 已选择 | [managed/cache-integration.yaml/fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-32) |
| `cache.no_cache_read` | 已选择 | [managed/16-tikv.yaml/integration--no-cache](#group-17)<br>[managed/16-tikv.yaml/smoke--no-cache](#group-26)<br>[managed/client-cache.yaml/integration--single.no-cache.stage-on](#group-65) |
| `cache.remote_read` | 已选择 | [managed/16-tikv.yaml/integration--remote-reader--cache.remote_read](#group-19)<br>[managed/cache-integration.yaml/isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-47)<br>[managed/client-cache.yaml/integration--single.shared-remote.fill-on-write](#group-67) |
| `cache.remote_read_fill_false` | 已选择 | [managed/16-tikv.yaml/integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-18)<br>[managed/cache-integration.yaml/isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-46)<br>[managed/client-cache.yaml/integration--single.shared-remote.fill-on-read](#group-66) |
| `cache.remote_writeback_read` | 已选择 | [managed/client-cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-68)<br>[managed/client-cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-69) |
| `cache_node.capacity_ratio_configuration` | 已选择 | [managed/cache-capacity.yaml/integration--capacity](#group-27) |
| `cache_node.free_space_threshold_10pct` | 已选择 | [managed/cache-capacity.yaml/privileged-integration--threshold-10pct](#group-29) |
| `cache_node.free_space_threshold_5pct` | 已选择 | [managed/cache-capacity.yaml/privileged-integration--threshold-5pct](#group-30) |
| `cache_node.member_delete` | 已选择 | [managed/16-tikv.yaml/integration--cache-members](#group-4)<br>[managed/cache-member.yaml/integration--members](#group-58) |
| `cache_node.member_leave` | 已选择 | [managed/16-tikv.yaml/integration--cache-members](#group-4)<br>[managed/cache-member.yaml/integration--members](#group-58) |
| `cache_node.member_list` | 已选择 | [managed/16-tikv.yaml/integration--cache-members](#group-4)<br>[managed/cache-member.yaml/integration--members](#group-58) |
| `cache_node.member_unlock` | 已选择 | [managed/16-tikv.yaml/integration--cache-members](#group-4)<br>[managed/cache-member.yaml/integration--members](#group-58) |
| `cache_node.member_weight` | 已选择 | [managed/16-tikv.yaml/integration--cache-members](#group-4)<br>[managed/cache-member.yaml/integration--members](#group-58) |
| `cache_node.multi_cache_dirs_initialization` | 已选择 | [managed/cache-capacity.yaml/integration--directories](#group-28) |
| `cache_node.multi_dir_independent_status` | 已选择 | [managed/cache-capacity.yaml/integration--directories](#group-28) |
| `cache_node.multi_dir_size_ratio_initialization` | 已选择 | [managed/cache-capacity.yaml/integration--capacity](#group-27) |
| `cache_node.sigkill_restart` | 已选择 | [managed/16-tikv.yaml/integration--cache-members](#group-4)<br>[managed/cache-member.yaml/integration--members](#group-58) |
| `cache_node.sigterm_restart` | 已选择 | [managed/16-tikv.yaml/integration--cache-members](#group-4)<br>[managed/cache-member.yaml/integration--members](#group-58) |
| `cache_node.start_conf` | 已选择 | [managed/16-tikv.yaml/integration--cache-members](#group-4)<br>[managed/cache-member.yaml/integration--members](#group-58) |
| `data.append_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.chunk_boundary_partial_overwrite` | 已选择 | [managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.chunk_cache_matrix` | 已选择 | [managed/consistency.yaml/cache-consistency--triple.local-read.stage-off](#group-77)<br>[managed/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix](#group-78) |
| `data.close_only_crash_diagnostic` | 已选择 | [managed/recovery.yaml/diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-129)<br>[managed/recovery.yaml/diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-131)<br>[managed/recovery.yaml/diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-133)<br>[managed/recovery.yaml/diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-135) |
| `data.close_to_open_append_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-86)<br>[managed/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-87)<br>[managed/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-88)<br>[managed/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-89) |
| `data.close_to_open_chunk_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-86)<br>[managed/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-87)<br>[managed/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-88)<br>[managed/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-89) |
| `data.close_to_open_extend_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-86)<br>[managed/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-87)<br>[managed/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-88)<br>[managed/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-89) |
| `data.close_to_open_overwrite_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-86)<br>[managed/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-87)<br>[managed/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-88)<br>[managed/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-89) |
| `data.close_to_open_shrink_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-86)<br>[managed/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-87)<br>[managed/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-88)<br>[managed/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-89) |
| `data.close_to_open_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-71)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[managed/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-82)<br>[managed/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-83)<br>[managed/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-84)<br>[managed/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-86)<br>[managed/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-87)<br>[managed/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-88)<br>[managed/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-89)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.disjoint_pwrite` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-71)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.fdatasync_open_crash_recovery` | 已选择 | [managed/recovery.yaml/fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-139) |
| `data.fsync_crash_recovery` | 已选择 | [managed/recovery.yaml/fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-137)<br>[managed/recovery.yaml/fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-138)<br>[managed/recovery.yaml/fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-140)<br>[managed/recovery.yaml/fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-141) |
| `data.fsync_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[managed/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-83)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93)<br>[managed/consistency.yaml/smoke--dual.no-cache.stage-on](#group-115) |
| `data.generation_invalidation_matrix` | 已选择 | [managed/consistency.yaml/cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-76)<br>[managed/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-80) |
| `data.hardlink_inode_coherence` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `data.hardlink_open_fd_lifecycle` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `data.multi_reader_visibility` | 已选择 | [managed/16-tikv.yaml/integration--three-clients](#group-25)<br>[managed/consistency.yaml/multi-reader--triple.no-cache.stage-off](#group-113) |
| `data.open_unsynced_crash_diagnostic` | 已选择 | [managed/recovery.yaml/diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-130)<br>[managed/recovery.yaml/diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-132)<br>[managed/recovery.yaml/diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-134)<br>[managed/recovery.yaml/diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-136) |
| `data.overwrite` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[attached/16-tikv.yaml/smoke--single-client](#group-3)<br>[managed/client-cache.yaml/integration--single.local-read.stage-on](#group-59)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-60)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-61)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-62)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-63)<br>[managed/client-cache.yaml/integration--single.local-writeback.all-suffixes](#group-64)<br>[managed/client-cache.yaml/integration--single.no-cache.stage-on](#group-65)<br>[managed/client-cache.yaml/integration--single.shared-remote.fill-on-read](#group-66)<br>[managed/client-cache.yaml/integration--single.shared-remote.fill-on-write](#group-67)<br>[managed/client-cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-68)<br>[managed/client-cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-69) |
| `data.overwrite_reopen_visibility` | 已选择 | [managed/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-86)<br>[managed/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-87)<br>[managed/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-88)<br>[managed/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-89) |
| `data.overwrite_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-71)<br>[managed/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-75)<br>[managed/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-85) |
| `data.remote_cache_overwrite_visibility` | 已选择 | [managed/16-tikv.yaml/integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-20)<br>[managed/cache-integration.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-43)<br>[managed/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-75)<br>[managed/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-85) |
| `data.remote_shared_cache_overwrite_visibility` | 已选择 | [managed/16-tikv.yaml/integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-21)<br>[managed/cache-integration.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-44)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[managed/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-84) |
| `data.remount_persistence` | 已选择 | [managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.rename_open_fd_persistence` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `data.serial_strict_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-71)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74) |
| `data.size_transition_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[managed/consistency.yaml/cache-consistency--dual.no-cache.stage-off](#group-73) |
| `data.sparse_seek_write` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-71)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.symlink_semantics` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `data.truncate_append_continuous_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/continuous--dual.no-cache.stage-off](#group-123) |
| `data.truncate_append_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.truncate_extend_zero_fill` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.truncate_open_fd_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `data.truncate_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.two_writer_truncate_append` | 已选择 | [managed/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-81)<br>[managed/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-100)<br>[managed/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-101)<br>[managed/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-102)<br>[managed/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-103)<br>[managed/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-104)<br>[managed/consistency.yaml/metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-105)<br>[managed/consistency.yaml/metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-106) |
| `data.unlink_open_fd` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.unlink_recreate_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-71)<br>[managed/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-75)<br>[managed/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-82)<br>[managed/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-85)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `data.write_during_read_consistency` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124)<br>[managed/filesystem.yaml/regression--dual.no-cache.stage-off](#group-127) |
| `data.writeback_recreate_inode` | 已选择 | [managed/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-79) |
| `data.writeback_remote_persistence` | 已选择 | [managed/recovery.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-142) |
| `data.writeback_rename_held_fd` | 已选择 | [managed/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-79) |
| `data.writeback_rename_publish` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72) |
| `data.writeback_restart_recovery` | 已选择 | [managed/recovery.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-143)<br>[managed/recovery.yaml/writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-145) |
| `data.writeback_stale_stage_no_replay` | 已选择 | [managed/recovery.yaml/integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-144)<br>[managed/recovery.yaml/writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-146) |
| `dirstat.basic_delta_matrix` | 已选择 | [managed/filesystem-management.yaml/accounting--dirstat-control](#group-116)<br>[managed/filesystem-management.yaml/integration--dirstat-control](#group-117) |
| `dirstat.recursive_reconcile` | 已选择 | [managed/filesystem-management.yaml/accounting--dirstat-control](#group-116)<br>[managed/filesystem-management.yaml/integration--dirstat-control](#group-117) |
| `dirstat.rename_accounting` | 已选择 | [managed/filesystem-management.yaml/accounting--dirstat-control](#group-116)<br>[managed/filesystem-management.yaml/integration--dirstat-control](#group-117) |
| `fs.smoke` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[attached/16-tikv.yaml/smoke--single-client](#group-3)<br>[managed/client-cache.yaml/integration--single.local-read.stage-on](#group-59)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-60)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-61)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-62)<br>[managed/client-cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-63)<br>[managed/client-cache.yaml/integration--single.local-writeback.all-suffixes](#group-64)<br>[managed/client-cache.yaml/integration--single.no-cache.stage-on](#group-65)<br>[managed/client-cache.yaml/integration--single.shared-remote.fill-on-read](#group-66)<br>[managed/client-cache.yaml/integration--single.shared-remote.fill-on-write](#group-67)<br>[managed/client-cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-68)<br>[managed/client-cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-69) |
| `io.block_size_integrity_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `io.random_sequential_pattern_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `meta.batch_namespace_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `meta.deep_path_functionality` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `meta.directory_tree_rename_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93)<br>[managed/consistency.yaml/regression--dual.shared-remote.fill-on-write](#group-114) |
| `meta.negative_dentry_create_publish` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-107)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-108)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-109)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-110)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-111)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-112) |
| `meta.negative_dentry_rename_publish` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.reader-fuse-metadata-off](#group-90)<br>[managed/consistency.yaml/integration--dual.no-cache.reader-vfs-dentry-off](#group-91)<br>[managed/consistency.yaml/integration--dual.no-cache.reader-vfs-inode-attr-off](#group-92)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-107)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-108)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-109)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-110)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-111)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-112) |
| `meta.readdir_mutation` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-71)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `meta.readdir_pagination_large_dir` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `meta.remote_cache_rename_overwrite_atomicity` | 已选择 | [managed/16-tikv.yaml/integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-22)<br>[managed/cache-integration.yaml/isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-45)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[managed/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-84) |
| `meta.remote_metadata_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/cache-integration.yaml/remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-51)<br>[managed/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-74)<br>[managed/consistency.yaml/metadata-cache--dual.shared-remote.fill-on-write](#group-94)<br>[managed/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-95)<br>[managed/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-96)<br>[managed/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-off](#group-97)<br>[managed/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-98)<br>[managed/consistency.yaml/metadata-cache--dual.shared-remote.reader-vfs-off](#group-99)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-107)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-108)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-109)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-110)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-111)<br>[managed/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-112) |
| `meta.rename_overwrite_atomicity` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-71)<br>[managed/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-72)<br>[managed/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-82)<br>[managed/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-83)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `meta.rename_recreate_old_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `meta.rename_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93)<br>[managed/consistency.yaml/smoke--dual.no-cache.stage-on](#group-115) |
| `meta.single_dir_create_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/consistency.yaml/integration--dual.no-cache.stage-on](#group-93) |
| `metadata.cross_client_manifest_10k` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `metadata.ctime_cross_client` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--triple.no-cache.stage-off](#group-126) |
| `metadata.directory_attr_roundtrip` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--triple.no-cache.stage-off](#group-126) |
| `metadata.mtime_cross_client` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--triple.no-cache.stage-off](#group-126) |
| `metadata.permission_change_visibility` | 已选择 | [managed/16-tikv.yaml/integration--three-clients](#group-25)<br>[managed/filesystem.yaml/integration--triple.no-cache.stage-off](#group-126) |
| `metadata.readdir_stat_manifest_consistency` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--triple.no-cache.stage-off](#group-126) |
| `metadata.rename_overwrite_identity` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--triple.no-cache.stage-off](#group-126) |
| `metadata.rsync_incremental` | 已选择 | [managed/filesystem.yaml/tools--dual.no-cache.stage-off](#group-128) |
| `metadata.rsync_small_file_dataset` | 已选择 | [managed/filesystem.yaml/tools--dual.no-cache.stage-off](#group-128) |
| `metadata.tar_backup_restore` | 已选择 | [managed/filesystem.yaml/regression--dual.no-cache.stage-off](#group-127)<br>[managed/filesystem.yaml/tools--dual.no-cache.stage-off](#group-128) |
| `metadata.three_client_convergence` | 已选择 | [managed/16-tikv.yaml/integration--three-clients](#group-25)<br>[managed/filesystem.yaml/integration--triple.no-cache.stage-off](#group-126) |
| `metadata.unlink_recreate_identity` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--triple.no-cache.stage-off](#group-126) |
| `mount_subdir.bidirectional_visibility` | 已选择 | [managed/16-tikv.yaml/integration--subdir-scope](#group-24)<br>[managed/filesystem-management.yaml/integration--subdir-scope](#group-120) |
| `mount_subdir.nested_mapping` | 已选择 | [managed/16-tikv.yaml/integration--subdir-nested](#group-23)<br>[managed/filesystem-management.yaml/integration--subdir-nested](#group-119) |
| `mount_subdir.remount_persistence` | 已选择 | [managed/filesystem-management.yaml/integration--subdir-scope](#group-120) |
| `mount_subdir.rename_boundary_visibility` | 已选择 | [managed/16-tikv.yaml/integration--subdir-nested](#group-23)<br>[managed/filesystem-management.yaml/integration--subdir-nested](#group-119) |
| `quota.cross_directory_move_accounting` | 已选择 | [managed/filesystem-management.yaml/integration--quota-control](#group-118) |
| `quota.fs_capacity_boundary` | 已选择 | [managed/filesystem-management.yaml/integration--quota-control](#group-118) |
| `quota.fs_inode_boundary` | 已选择 | [managed/filesystem-management.yaml/integration--quota-control](#group-118) |
| `quota.mutation_reclaim_matrix` | 已选择 | [managed/filesystem-management.yaml/integration--quota-control](#group-118) |
| `quota.subdir_capacity_inode_matrix` | 已选择 | [managed/filesystem-management.yaml/integration--quota-control](#group-118) |
| `trash.delete_restore_integrity` | 已选择 | [managed/filesystem-management.yaml/integration--trash-control](#group-121) |
| `warmup.directory_filelist_matrix` | 已选择 | [managed/filesystem-management.yaml/integration--warmup-control](#group-122) |
| `xattr.cross_client_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `xattr.cross_directory_move_preservation` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `xattr.hardlink_inode_sharing` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `xattr.large_value_boundary` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[managed/filesystem.yaml/integration--single.no-cache.stage-off](#group-125) |
| `xattr.lifecycle_matrix` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[managed/filesystem.yaml/integration--single.no-cache.stage-off](#group-125) |
| `xattr.namespace_mutation_matrix` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[managed/filesystem.yaml/integration--single.no-cache.stage-off](#group-125) |
| `xattr.rename_preservation` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `xattr.truncate_preservation` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem.yaml/integration--dual.no-cache.stage-off](#group-124) |
| `xattr.unlink_recreate_isolation` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[managed/filesystem.yaml/integration--single.no-cache.stage-off](#group-125) |
