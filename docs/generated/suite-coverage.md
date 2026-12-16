# 正式 Suite 覆盖清单

> 本清单由配置自动生成。v4 矩阵按正式参考环境筛选缓存路径。更新用 `go run ./cmd/dingofs-test-runner-suite-doc`，校验用 `go run ./cmd/dingofs-test-runner-suite-doc --check`。

查 Run 范围、资源和权限，见[入口索引](suite-index.md)。按预设查适用用例，见[客户端预设与 Case 覆盖矩阵](#客户端预设与-case-覆盖矩阵)。按测试目标选择入口，见[套件选择指南](../suite-selection.md)。按用例 ID 查所属 Group，见[Case 覆盖索引](#case-覆盖索引)。

10 份配置定义了 35 个 Suite 和 146 个 Group。按每个 Group 计一次，共 373 个用例实例，选用了 136 个不同 Case（共注册 136 个）。

全部已注册 Case 均被正式 Group 选用。

## Suite 总览

选择 Suite 名称可查看成员 Group。同一 Case 被两个 Group 选用，在该 Suite 中计为两个实例。


### attached

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `attached/16-tikv.yaml` | [integration](#suite-1) | 2 | 58 |
| `attached/16-tikv.yaml` | [smoke](#suite-2) | 1 | 2 |

### managed/client

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `managed/client/cache.yaml` | [integration](#suite-3) | 11 | 33 |
| `managed/client/cache.yaml` | [local-remote-cache](#suite-4) | 1 | 1 |
| `managed/client/consistency.yaml` | [cache-consistency](#suite-5) | 11 | 37 |
| `managed/client/consistency.yaml` | [cache-smoke](#suite-6) | 4 | 12 |
| `managed/client/consistency.yaml` | [close-to-open](#suite-7) | 4 | 28 |
| `managed/client/consistency.yaml` | [integration](#suite-8) | 4 | 26 |
| `managed/client/consistency.yaml` | [metadata-cache](#suite-9) | 13 | 13 |
| `managed/client/consistency.yaml` | [metadata-single](#suite-10) | 6 | 18 |
| `managed/client/consistency.yaml` | [multi-reader](#suite-11) | 1 | 1 |
| `managed/client/consistency.yaml` | [regression](#suite-12) | 1 | 1 |
| `managed/client/consistency.yaml` | [smoke](#suite-13) | 1 | 2 |
| `managed/client/recovery.yaml` | [diagnostics](#suite-14) | 8 | 8 |
| `managed/client/recovery.yaml` | [fault](#suite-15) | 5 | 5 |
| `managed/client/recovery.yaml` | [integration](#suite-16) | 3 | 3 |
| `managed/client/recovery.yaml` | [writeback-limited](#suite-17) | 2 | 2 |

### managed/cluster-specific

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `managed/cluster-specific/16-tikv.yaml` | [integration](#suite-18) | 22 | 32 |
| `managed/cluster-specific/16-tikv.yaml` | [smoke](#suite-19) | 1 | 1 |

### managed/distributed-cache

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `managed/distributed-cache/capacity.yaml` | [integration](#suite-20) | 2 | 4 |
| `managed/distributed-cache/capacity.yaml` | [privileged-integration](#suite-21) | 2 | 2 |
| `managed/distributed-cache/integration.yaml` | [fault](#suite-22) | 2 | 2 |
| `managed/distributed-cache/integration.yaml` | [integration](#suite-23) | 10 | 10 |
| `managed/distributed-cache/integration.yaml` | [isolated-clients](#suite-24) | 7 | 7 |
| `managed/distributed-cache/integration.yaml` | [node-read](#suite-25) | 1 | 1 |
| `managed/distributed-cache/integration.yaml` | [remote-metadata](#suite-26) | 1 | 1 |
| `managed/distributed-cache/integration.yaml` | [smoke](#suite-27) | 4 | 4 |
| `managed/distributed-cache/integration.yaml` | [writeback-recovery](#suite-28) | 2 | 2 |
| `managed/distributed-cache/member.yaml` | [integration](#suite-29) | 1 | 8 |

### managed/filesystem

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `managed/filesystem/basic-operations.yaml` | [continuous](#suite-30) | 1 | 1 |
| `managed/filesystem/basic-operations.yaml` | [integration](#suite-31) | 3 | 26 |
| `managed/filesystem/basic-operations.yaml` | [regression](#suite-32) | 1 | 2 |
| `managed/filesystem/basic-operations.yaml` | [tools](#suite-33) | 1 | 3 |
| `managed/filesystem/management.yaml` | [accounting](#suite-34) | 1 | 3 |
| `managed/filesystem/management.yaml` | [integration](#suite-35) | 6 | 14 |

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
| <a id="preset-fuse-metadata-off"></a>[`fuse-metadata-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/integration](#suite-8) | 1 | `meta.negative_dentry_rename_publish` |
| <a id="preset-local-and-remote-cache"></a>[`local-and-remote-cache`](../../configs/profiles/clients/remote-shared.yaml) | disk / 开 / 开 | shared / 开 / 关 | — | [managed/client/cache/local-remote-cache](#suite-4)<br>[managed/client/consistency/cache-consistency](#suite-5) | 2 | `cache.layered_read`<br>`data.generation_invalidation_matrix` |
| <a id="preset-local-read-cache"></a>[`local-read-cache`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 关 | — | [managed/client/cache/integration](#suite-3)<br>[managed/cluster-specific/16-tikv/integration](#suite-18) | 3 | `cache.local_disk_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-read-cache-stage-off"></a>[`local-read-cache-stage-off`](../../configs/profiles/clients/local.yaml) | disk / 开 / 关 | — / 默认 / 关 | — | [managed/client/consistency/cache-consistency](#suite-5)<br>[managed/client/consistency/cache-smoke](#suite-6)<br>[managed/client/consistency/close-to-open](#suite-7)<br>[managed/client/recovery/diagnostics](#suite-14)<br>[managed/client/recovery/fault](#suite-15) | 18 | `data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.serial_strict_matrix`<br>`data.sparse_seek_write`<br>`data.unlink_recreate_visibility`<br>`meta.readdir_mutation`<br>`meta.rename_overwrite_atomicity` |
| <a id="preset-local-stage-remote-fill-on-read"></a>[`local-stage-remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 关 / 关 | — | [managed/cluster-specific/16-tikv/integration](#suite-18)<br>[managed/distributed-cache/integration/isolated-clients](#suite-24) | 1 | `cache.local_stage_remote_fill_false_cto_read` |
| <a id="preset-local-stage-remote-fill-on-write"></a>[`local-stage-remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 开 / 关 | — | [managed/cluster-specific/16-tikv/integration](#suite-18)<br>[managed/distributed-cache/integration/isolated-clients](#suite-24) | 1 | `cache.local_stage_remote_fill_true_cto_read` |
| <a id="preset-local-stage-shared-remote-fill-on-read"></a>[`local-stage-shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 关 | — | [managed/client/cache/integration](#suite-3) | 3 | `cache.local_stage_remote_fill_false_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-fill-on-write"></a>[`local-stage-shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 关 | — | [managed/client/cache/integration](#suite-3) | 3 | `cache.local_stage_remote_fill_true_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-off"></a>[`local-stage-shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-3) | 3 | `cache.local_stage_remote_fill_false_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-on"></a>[`local-stage-shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-3) | 3 | `cache.local_stage_remote_fill_true_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-writeback"></a>[`local-writeback`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-3)<br>[managed/client/recovery/integration](#suite-16)<br>[managed/client/recovery/writeback-limited](#suite-17)<br>[managed/cluster-specific/16-tikv/integration](#suite-18) | 6 | `cache.local_disk_writeback_read`<br>`data.overwrite`<br>`data.writeback_remote_persistence`<br>`data.writeback_restart_recovery`<br>`data.writeback_stale_stage_no_replay`<br>`fs.smoke` |
| <a id="preset-local-writeback-backlog"></a>[`local-writeback-backlog`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s<br>分片 1<br>上传并发 1 | [managed/client/recovery/writeback-limited](#suite-17) | 1 | `data.writeback_restart_recovery` |
| <a id="preset-local-writeback-default-suffix"></a>[`local-writeback-default-suffix`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | — | [managed/client/consistency/cache-consistency](#suite-5)<br>[managed/client/consistency/cache-smoke](#suite-6)<br>[managed/client/consistency/close-to-open](#suite-7)<br>[managed/client/consistency/metadata-cache](#suite-9)<br>[managed/client/consistency/metadata-single](#suite-10)<br>[managed/client/recovery/diagnostics](#suite-14)<br>[managed/client/recovery/fault](#suite-15) | 26 | `data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.generation_invalidation_matrix`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.serial_strict_matrix`<br>`data.size_transition_matrix`<br>`data.sparse_seek_write`<br>`data.two_writer_truncate_append`<br>`data.writeback_recreate_inode`<br>`data.writeback_rename_held_fd`<br>`data.writeback_rename_publish`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.remote_metadata_matrix`<br>`meta.rename_overwrite_atomicity` |
| <a id="preset-local-writeback-fuse-attr-off"></a>[`local-writeback-fuse-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒 | [managed/client/consistency/metadata-cache](#suite-9)<br>[managed/client/consistency/metadata-single](#suite-10) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-entry-off"></a>[`local-writeback-fuse-entry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 目录项 0 秒 | [managed/client/consistency/metadata-cache](#suite-9)<br>[managed/client/consistency/metadata-single](#suite-10) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-off"></a>[`local-writeback-fuse-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-9) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-fuse-readdir-off"></a>[`local-writeback-fuse-readdir-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-9)<br>[managed/client/consistency/metadata-single](#suite-10) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-vfs-off"></a>[`local-writeback-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-9) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-rate-limited"></a>[`local-writeback-rate-limited`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s | [managed/client/recovery/writeback-limited](#suite-17) | 1 | `data.writeback_stale_stage_no_replay` |
| <a id="preset-local-writeback-vfs-dentry-off"></a>[`local-writeback-vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒 | [managed/client/consistency/metadata-single](#suite-10) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-inode-attr-off"></a>[`local-writeback-vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS inode 0 秒 | [managed/client/consistency/metadata-single](#suite-10) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-off"></a>[`local-writeback-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [managed/client/consistency/metadata-cache](#suite-9) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-no-cache"></a>[`no-cache`](../../configs/profiles/clients/local.yaml) | none / 关 / 开 | — / 关 / 关 | — | [managed/client/cache/integration](#suite-3)<br>[managed/client/consistency/cache-consistency](#suite-5)<br>[managed/client/consistency/cache-smoke](#suite-6)<br>[managed/client/consistency/close-to-open](#suite-7)<br>[managed/client/consistency/integration](#suite-8)<br>[managed/client/consistency/smoke](#suite-13)<br>[managed/client/recovery/diagnostics](#suite-14)<br>[managed/client/recovery/fault](#suite-15)<br>[managed/cluster-specific/16-tikv/integration](#suite-18)<br>[managed/cluster-specific/16-tikv/smoke](#suite-19) | 37 | `cache.no_cache_read`<br>`data.append_visibility`<br>`data.chunk_boundary_partial_overwrite`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remount_persistence`<br>`data.sparse_seek_write`<br>`data.truncate_append_visibility`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_open_fd`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`meta.batch_namespace_visibility`<br>`meta.deep_path_functionality`<br>`meta.directory_tree_rename_visibility`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.readdir_pagination_large_dir`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_recreate_old_visibility`<br>`meta.rename_visibility`<br>`meta.single_dir_create_visibility` |
| <a id="preset-no-cache-stage-off"></a>[`no-cache-stage-off`](../../configs/profiles/clients/local.yaml) | none / 关 / 关 | — / 关 / 关 | — | [managed/client/consistency/cache-consistency](#suite-5)<br>[managed/client/consistency/multi-reader](#suite-11)<br>[managed/client/recovery/fault](#suite-15)<br>[managed/cluster-specific/16-tikv/integration](#suite-18)<br>[managed/filesystem/basic-operations/continuous](#suite-30)<br>[managed/filesystem/basic-operations/integration](#suite-31)<br>[managed/filesystem/basic-operations/regression](#suite-32)<br>[managed/filesystem/basic-operations/tools](#suite-33)<br>[managed/filesystem/management/accounting](#suite-34)<br>[managed/filesystem/management/integration](#suite-35) | 47 | `data.fdatasync_open_crash_recovery`<br>`data.hardlink_inode_coherence`<br>`data.hardlink_open_fd_lifecycle`<br>`data.multi_reader_visibility`<br>`data.rename_open_fd_persistence`<br>`data.size_transition_matrix`<br>`data.symlink_semantics`<br>`data.truncate_append_continuous_visibility`<br>`data.truncate_open_fd_visibility`<br>`data.write_during_read_consistency`<br>`dirstat.basic_delta_matrix`<br>`dirstat.recursive_reconcile`<br>`dirstat.rename_accounting`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`metadata.cross_client_manifest_10k`<br>`metadata.ctime_cross_client`<br>`metadata.directory_attr_roundtrip`<br>`metadata.mtime_cross_client`<br>`metadata.permission_change_visibility`<br>`metadata.readdir_stat_manifest_consistency`<br>`metadata.rename_overwrite_identity`<br>`metadata.rsync_incremental`<br>`metadata.rsync_small_file_dataset`<br>`metadata.tar_backup_restore`<br>`metadata.three_client_convergence`<br>`metadata.unlink_recreate_identity`<br>`mount_subdir.bidirectional_visibility`<br>`mount_subdir.nested_mapping`<br>`mount_subdir.remount_persistence`<br>`mount_subdir.rename_boundary_visibility`<br>`quota.cross_directory_move_accounting`<br>`quota.fs_capacity_boundary`<br>`quota.fs_inode_boundary`<br>`quota.mutation_reclaim_matrix`<br>`quota.subdir_capacity_inode_matrix`<br>`trash.delete_restore_integrity`<br>`warmup.directory_filelist_matrix`<br>`xattr.cross_client_visibility`<br>`xattr.cross_directory_move_preservation`<br>`xattr.hardlink_inode_sharing`<br>`xattr.large_value_boundary`<br>`xattr.lifecycle_matrix`<br>`xattr.namespace_mutation_matrix`<br>`xattr.rename_preservation`<br>`xattr.truncate_preservation`<br>`xattr.unlink_recreate_isolation` |
| <a id="preset-remote-fill-on-read"></a>[`remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 关 / 关 | — | [managed/cluster-specific/16-tikv/integration](#suite-18)<br>[managed/distributed-cache/integration/integration](#suite-23)<br>[managed/distributed-cache/integration/isolated-clients](#suite-24)<br>[managed/distributed-cache/integration/node-read](#suite-25)<br>[managed/distributed-cache/integration/smoke](#suite-27) | 3 | `cache.joint_remote_lazy_fill_read`<br>`cache.joint_remote_node_read`<br>`cache.remote_read_fill_false` |
| <a id="preset-remote-fill-on-write"></a>[`remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 关 | — | [managed/cluster-specific/16-tikv/integration](#suite-18)<br>[managed/distributed-cache/integration/fault](#suite-22)<br>[managed/distributed-cache/integration/integration](#suite-23)<br>[managed/distributed-cache/integration/isolated-clients](#suite-24)<br>[managed/distributed-cache/integration/remote-metadata](#suite-26)<br>[managed/distributed-cache/integration/smoke](#suite-27) | 15 | `cache.joint_remote_delete_recreate`<br>`cache.joint_remote_direct_read`<br>`cache.joint_remote_fill_write_read`<br>`cache.joint_remote_overwrite_refresh`<br>`cache.joint_remote_remount_persistence`<br>`cache.joint_remote_rename_visibility`<br>`cache.joint_remote_repeated_hit`<br>`cache.joint_remote_truncate_refresh`<br>`cache.member_outage_overwrite_visibility`<br>`cache.member_outage_read`<br>`cache.remote_read`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix` |
| <a id="preset-remote-writeback"></a>[`remote-writeback`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 开 | 写回后缀 `""` | [managed/distributed-cache/integration/integration](#suite-23)<br>[managed/distributed-cache/integration/writeback-recovery](#suite-28) | 3 | `cache.joint_remote_writeback_flush`<br>`cache.joint_remote_writeback_flushed_restart`<br>`cache.joint_remote_writeback_pending_restart` |
| <a id="preset-shared-remote-fill-on-read"></a>[`shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 关 | — | [managed/client/cache/integration](#suite-3) | 3 | `cache.remote_read_fill_false`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-fill-on-write"></a>[`shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 关 | — | [managed/client/cache/integration](#suite-3)<br>[managed/client/consistency/cache-consistency](#suite-5)<br>[managed/client/consistency/cache-smoke](#suite-6)<br>[managed/client/consistency/close-to-open](#suite-7)<br>[managed/client/consistency/metadata-cache](#suite-9)<br>[managed/client/consistency/regression](#suite-12)<br>[managed/client/recovery/diagnostics](#suite-14)<br>[managed/client/recovery/fault](#suite-15) | 24 | `cache.remote_read`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`data.serial_strict_matrix`<br>`data.sparse_seek_write`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`meta.directory_tree_rename_visibility`<br>`meta.readdir_mutation`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-dentry-off"></a>[`shared-remote-fuse-dentry-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-9) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-inode-off"></a>[`shared-remote-fuse-inode-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-9) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-off"></a>[`shared-remote-fuse-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-9) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-vfs-off"></a>[`shared-remote-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-9) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-vfs-off"></a>[`shared-remote-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [managed/client/consistency/metadata-cache](#suite-9) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-writeback-fill-off"></a>[`shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-3) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-writeback-fill-on"></a>[`shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-3) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-vfs-dentry-off"></a>[`vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS 目录项 0 秒 | [managed/client/consistency/integration](#suite-8) | 1 | `meta.negative_dentry_rename_publish` |
| <a id="preset-vfs-inode-attr-off"></a>[`vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS inode 0 秒 | [managed/client/consistency/integration](#suite-8) | 1 | `meta.negative_dentry_rename_publish` |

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

### managed/client/cache.yaml

[套件 YAML](../../configs/suites/managed/client/cache.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-3"></a>`integration` | [integration--single.no-cache.stage-on](#group-10)<br>[integration--single.local-read.stage-on](#group-4)<br>[integration--single.local-writeback.all-suffixes](#group-9)<br>[integration--single.local-stage-shared-remote.fill-on-read](#group-5)<br>[integration--single.local-stage-shared-remote.writeback-fill-off](#group-7)<br>[integration--single.local-stage-shared-remote.fill-on-write](#group-6)<br>[integration--single.local-stage-shared-remote.writeback-fill-on](#group-8)<br>[integration--single.shared-remote.fill-on-read](#group-11)<br>[integration--single.shared-remote.writeback-fill-off](#group-13)<br>[integration--single.shared-remote.fill-on-write](#group-12)<br>[integration--single.shared-remote.writeback-fill-on](#group-14) |
| <a id="suite-4"></a>`local-remote-cache` | [local-remote-cache--single.layered-cache](#group-15) |

<a id="group-4"></a>

#### integration--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_read` |

<a id="group-5"></a>

#### integration--single.local-stage-shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-6"></a>

#### integration--single.local-stage-shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-7"></a>

#### integration--single.local-stage-shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_writeback_read` |

<a id="group-8"></a>

#### integration--single.local-stage-shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-on |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_writeback_read` |

<a id="group-9"></a>

#### integration--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_writeback_read` |

<a id="group-10"></a>

#### integration--single.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.no_cache_read` |

<a id="group-11"></a>

#### integration--single.shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read_fill_false` |

<a id="group-12"></a>

#### integration--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read` |

<a id="group-13"></a>

#### integration--single.shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

<a id="group-14"></a>

#### integration--single.shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-on |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

<a id="group-15"></a>

#### local-remote-cache--single.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `cache.layered_read` |

### managed/client/consistency.yaml

[套件 YAML](../../configs/suites/managed/client/consistency.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-5"></a>`cache-consistency` | [cache-consistency--dual.local-read.stage-off](#group-16)<br>[cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-20)<br>[cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[cache-consistency--triple.local-writeback.default-suffix](#group-23)<br>[cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-25)<br>[cache-consistency--triple.local-writeback.default-suffix--block-2](#group-24)<br>[cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-26)<br>[cache-consistency--triple.local-read.stage-off](#group-22)<br>[cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-21)<br>[cache-consistency--dual.no-cache.stage-off](#group-18) |
| <a id="suite-6"></a>`cache-smoke` | [cache-smoke--dual.local-read.stage-off](#group-27)<br>[cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-30)<br>[cache-smoke--dual.shared-remote.fill-on-write](#group-29)<br>[cache-smoke--dual.local-writeback.default-suffix](#group-28) |
| <a id="suite-7"></a>`close-to-open` | [close-to-open--dual.no-cache.stage-on](#group-33)<br>[close-to-open--dual.local-read.stage-off](#group-31)<br>[close-to-open--dual.shared-remote.fill-on-write](#group-34)<br>[close-to-open--dual.local-writeback.default-suffix](#group-32) |
| <a id="suite-8"></a>`integration` | [integration--dual.no-cache.stage-on](#group-38)<br>[integration--dual.no-cache.reader-vfs-dentry-off](#group-36)<br>[integration--dual.no-cache.reader-vfs-inode-attr-off](#group-37)<br>[integration--dual.no-cache.reader-fuse-metadata-off](#group-35) |
| <a id="suite-9"></a>`metadata-cache` | [metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-51)<br>[metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-47)<br>[metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-50)<br>[metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-49)<br>[metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-45)<br>[metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-46)<br>[metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-48)<br>[metadata-cache--dual.shared-remote.fill-on-write](#group-39)<br>[metadata-cache--dual.shared-remote.reader-fuse-off](#group-42)<br>[metadata-cache--dual.shared-remote.reader-vfs-off](#group-44)<br>[metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-43)<br>[metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-41)<br>[metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-40) |
| <a id="suite-10"></a>`metadata-single` | [metadata-single--dual.local-writeback.default-suffix](#group-52)<br>[metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-56)<br>[metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-57)<br>[metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-53)<br>[metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-54)<br>[metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-55) |
| <a id="suite-11"></a>`multi-reader` | [multi-reader--triple.no-cache.stage-off](#group-58) |
| <a id="suite-12"></a>`regression` | [regression--dual.shared-remote.fill-on-write](#group-59) |
| <a id="suite-13"></a>`smoke` | [smoke--dual.no-cache.stage-on](#group-60) |

<a id="group-16"></a>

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

<a id="group-17"></a>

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

<a id="group-18"></a>

#### cache-consistency--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.size_transition_matrix` |

<a id="group-19"></a>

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

<a id="group-20"></a>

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

<a id="group-21"></a>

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

<a id="group-22"></a>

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

<a id="group-23"></a>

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

<a id="group-24"></a>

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

<a id="group-25"></a>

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

<a id="group-26"></a>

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

<a id="group-27"></a>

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

<a id="group-28"></a>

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

<a id="group-29"></a>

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

<a id="group-30"></a>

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

<a id="group-31"></a>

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

<a id="group-32"></a>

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

<a id="group-33"></a>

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

<a id="group-34"></a>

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

<a id="group-35"></a>

#### integration--dual.no-cache.reader-fuse-metadata-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | fuse-metadata-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-36"></a>

#### integration--dual.no-cache.reader-vfs-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-37"></a>

#### integration--dual.no-cache.reader-vfs-inode-attr-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-inode-attr-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-38"></a>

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

<a id="group-39"></a>

#### metadata-cache--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-40"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-41"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-inode-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-inode-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-42"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-43"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-vfs-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-vfs-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-44"></a>

#### metadata-cache--dual.shared-remote.reader-vfs-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-vfs-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-45"></a>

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

<a id="group-46"></a>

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

<a id="group-47"></a>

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

<a id="group-48"></a>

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

<a id="group-49"></a>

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

<a id="group-50"></a>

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

<a id="group-51"></a>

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

<a id="group-52"></a>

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

<a id="group-53"></a>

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

<a id="group-54"></a>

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

<a id="group-55"></a>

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

<a id="group-56"></a>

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

<a id="group-57"></a>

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

<a id="group-58"></a>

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

<a id="group-59"></a>

#### regression--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

<a id="group-60"></a>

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

### managed/client/recovery.yaml

[套件 YAML](../../configs/suites/managed/client/recovery.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-14"></a>`diagnostics` | [diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-65)<br>[diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-66)<br>[diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-61)<br>[diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-62)<br>[diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-67)<br>[diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-68)<br>[diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-63)<br>[diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-64) |
| <a id="suite-15"></a>`fault` | [fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-71)<br>[fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-72)<br>[fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-69)<br>[fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-73)<br>[fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-70) |
| <a id="suite-16"></a>`integration` | [integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-76)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-75)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-74) |
| <a id="suite-17"></a>`writeback-limited` | [writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-78)<br>[writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-77) |

<a id="group-61"></a>

#### diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-62"></a>

#### diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-63"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-64"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-65"></a>

#### diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-66"></a>

#### diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-67"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-68"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-69"></a>

#### fault--dual.local-read.stage-off--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-70"></a>

#### fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-71"></a>

#### fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fdatasync_open_crash_recovery` |

<a id="group-72"></a>

#### fault--dual.no-cache.stage-on--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-73"></a>

#### fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-74"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_remote_persistence` |

<a id="group-75"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-76"></a>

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

<a id="group-77"></a>

#### writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-backlog |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-78"></a>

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

### managed/cluster-specific/16-tikv.yaml

[套件 YAML](../../configs/suites/managed/cluster-specific/16-tikv.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-18"></a>`integration` | [integration--remote-reader--cache.remote_read](#group-94)<br>[integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-95)<br>[integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-96)<br>[integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-97)<br>[integration--local-disk-cache-cto](#group-88)<br>[integration--local-disk-cache-writeback](#group-89)<br>[integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-90)<br>[integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-91)<br>[integration--no-cache](#group-92)<br>[integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-93)<br>[integration--joint-fill--cache.joint_remote_fill_write_read](#group-82)<br>[integration--joint-fill--cache.joint_remote_repeated_hit](#group-85)<br>[integration--joint-fill--cache.joint_remote_direct_read](#group-81)<br>[integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-83)<br>[integration--joint-fill--cache.joint_remote_truncate_refresh](#group-86)<br>[integration--joint-fill--cache.joint_remote_rename_visibility](#group-84)<br>[integration--joint-fill--cache.joint_remote_delete_recreate](#group-80)<br>[integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-87)<br>[integration--cache-members](#group-79)<br>[integration--three-clients](#group-100)<br>[integration--subdir-scope](#group-99)<br>[integration--subdir-nested](#group-98) |
| <a id="suite-19"></a>`smoke` | [smoke--no-cache](#group-101) |

<a id="group-79"></a>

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

<a id="group-80"></a>

#### integration--joint-fill--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-81"></a>

#### integration--joint-fill--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-82"></a>

#### integration--joint-fill--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-83"></a>

#### integration--joint-fill--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-84"></a>

#### integration--joint-fill--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-85"></a>

#### integration--joint-fill--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-86"></a>

#### integration--joint-fill--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-87"></a>

#### integration--joint-lazy--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-88"></a>

#### integration--local-disk-cache-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `cache.local_disk_read` |

<a id="group-89"></a>

#### integration--local-disk-cache-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） |
| --- |
| `cache.local_disk_writeback_read` |

<a id="group-90"></a>

#### integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-91"></a>

#### integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-92"></a>

#### integration--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `cache.no_cache_read` |

<a id="group-93"></a>

#### integration--remote-only-fill-false-cto--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-94"></a>

#### integration--remote-reader--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-95"></a>

#### integration--remote-writer-reader--data.remote_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-96"></a>

#### integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-97"></a>

#### integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-98"></a>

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

<a id="group-99"></a>

#### integration--subdir-scope

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.bidirectional_visibility` |

<a id="group-100"></a>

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

<a id="group-101"></a>

#### smoke--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `cache.no_cache_read` |

### managed/distributed-cache/capacity.yaml

[套件 YAML](../../configs/suites/managed/distributed-cache/capacity.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-20"></a>`integration` | [integration--directories](#group-103)<br>[integration--capacity](#group-102) |
| <a id="suite-21"></a>`privileged-integration` | [privileged-integration--threshold-10pct](#group-104)<br>[privileged-integration--threshold-5pct](#group-105) |

<a id="group-102"></a>

#### integration--capacity

| Case（展开顺序） |
| --- |
| `cache_node.multi_dir_size_ratio_initialization` |
| `cache_node.capacity_ratio_configuration` |

<a id="group-103"></a>

#### integration--directories

| Case（展开顺序） |
| --- |
| `cache_node.multi_cache_dirs_initialization` |
| `cache_node.multi_dir_independent_status` |

<a id="group-104"></a>

#### privileged-integration--threshold-10pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_10pct` |

<a id="group-105"></a>

#### privileged-integration--threshold-5pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_5pct` |

### managed/distributed-cache/integration.yaml

[套件 YAML](../../configs/suites/managed/distributed-cache/integration.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-22"></a>`fault` | [fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-107)<br>[fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-106) |
| <a id="suite-23"></a>`integration` | [integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-111)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-115)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-110)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-113)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-112)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-116)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-114)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-109)<br>[integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-108)<br>[integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-117) |
| <a id="suite-24"></a>`isolated-clients` | [isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-122)<br>[isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-118)<br>[isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-119)<br>[isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-120)<br>[isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-123)<br>[isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-124)<br>[isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-121) |
| <a id="suite-25"></a>`node-read` | [node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-125) |
| <a id="suite-26"></a>`remote-metadata` | [remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-126) |
| <a id="suite-27"></a>`smoke` | [smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-129)<br>[smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-130)<br>[smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-128)<br>[smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-127) |
| <a id="suite-28"></a>`writeback-recovery` | [writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-132)<br>[writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-131) |

<a id="group-106"></a>

#### fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.member_outage_overwrite_visibility` |

<a id="group-107"></a>

#### fault--single.isolated-remote.fill-on-write--cache.member_outage_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.member_outage_read` |

<a id="group-108"></a>

#### integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-109"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-110"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-111"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-112"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-113"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_remount_persistence` |

<a id="group-114"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-115"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-116"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-117"></a>

#### integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flush` |

<a id="group-118"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-119"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-120"></a>

#### isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-121"></a>

#### isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-122"></a>

#### isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-123"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-124"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-125"></a>

#### node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_node_read` |

<a id="group-126"></a>

#### remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-127"></a>

#### smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-128"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-129"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-130"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-131"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flushed_restart` |

<a id="group-132"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_pending_restart` |

### managed/distributed-cache/member.yaml

[套件 YAML](../../configs/suites/managed/distributed-cache/member.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-29"></a>`integration` | [integration--members](#group-133) |

<a id="group-133"></a>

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

### managed/filesystem/basic-operations.yaml

[套件 YAML](../../configs/suites/managed/filesystem/basic-operations.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-30"></a>`continuous` | [continuous--dual.no-cache.stage-off](#group-134) |
| <a id="suite-31"></a>`integration` | [integration--dual.no-cache.stage-off](#group-135)<br>[integration--triple.no-cache.stage-off](#group-137)<br>[integration--single.no-cache.stage-off](#group-136) |
| <a id="suite-32"></a>`regression` | [regression--dual.no-cache.stage-off](#group-138) |
| <a id="suite-33"></a>`tools` | [tools--dual.no-cache.stage-off](#group-139) |

<a id="group-134"></a>

#### continuous--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.truncate_append_continuous_visibility` |

<a id="group-135"></a>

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

<a id="group-136"></a>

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

<a id="group-137"></a>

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

<a id="group-138"></a>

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

<a id="group-139"></a>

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

### managed/filesystem/management.yaml

[套件 YAML](../../configs/suites/managed/filesystem/management.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-34"></a>`accounting` | [accounting--dirstat-control](#group-140) |
| <a id="suite-35"></a>`integration` | [integration--subdir-scope](#group-144)<br>[integration--subdir-nested](#group-143)<br>[integration--quota-control](#group-142)<br>[integration--dirstat-control](#group-141)<br>[integration--warmup-control](#group-146)<br>[integration--trash-control](#group-145) |

<a id="group-140"></a>

#### accounting--dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `dirstat.basic_delta_matrix` |
| `dirstat.rename_accounting` |
| `dirstat.recursive_reconcile` |

<a id="group-141"></a>

#### integration--dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `dirstat.basic_delta_matrix` |
| `dirstat.rename_accounting` |
| `dirstat.recursive_reconcile` |

<a id="group-142"></a>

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

<a id="group-143"></a>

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

<a id="group-144"></a>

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

<a id="group-145"></a>

#### integration--trash-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `trash.delete_restore_integrity` |

<a id="group-146"></a>

#### integration--warmup-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `warmup.directory_filelist_matrix` |

## Case 覆盖索引

| Case | 正式 Group 是否选用 | Group |
| --- | --- | --- |
| `cache.joint_remote_delete_recreate` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_delete_recreate](#group-80)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-109) |
| `cache.joint_remote_direct_read` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_direct_read](#group-81)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-110)<br>[managed/distributed-cache/integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-128) |
| `cache.joint_remote_fill_write_read` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_fill_write_read](#group-82)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-111)<br>[managed/distributed-cache/integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-129) |
| `cache.joint_remote_lazy_fill_read` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-87)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-108)<br>[managed/distributed-cache/integration.yaml/smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-127) |
| `cache.joint_remote_node_read` | 已选择 | [managed/distributed-cache/integration.yaml/node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-125) |
| `cache.joint_remote_overwrite_refresh` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-83)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-112) |
| `cache.joint_remote_remount_persistence` | 已选择 | [managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-113) |
| `cache.joint_remote_rename_visibility` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_rename_visibility](#group-84)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-114) |
| `cache.joint_remote_repeated_hit` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_repeated_hit](#group-85)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-115)<br>[managed/distributed-cache/integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-130) |
| `cache.joint_remote_truncate_refresh` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_truncate_refresh](#group-86)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-116) |
| `cache.joint_remote_writeback_flush` | 已选择 | [managed/distributed-cache/integration.yaml/integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-117) |
| `cache.joint_remote_writeback_flushed_restart` | 已选择 | [managed/distributed-cache/integration.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-131) |
| `cache.joint_remote_writeback_pending_restart` | 已选择 | [managed/distributed-cache/integration.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-132) |
| `cache.layered_read` | 已选择 | [managed/client/cache.yaml/local-remote-cache--single.layered-cache](#group-15) |
| `cache.local_disk_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-read.stage-on](#group-4)<br>[managed/cluster-specific/16-tikv.yaml/integration--local-disk-cache-cto](#group-88) |
| `cache.local_disk_writeback_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-writeback.all-suffixes](#group-9)<br>[managed/cluster-specific/16-tikv.yaml/integration--local-disk-cache-writeback](#group-89) |
| `cache.local_stage_remote_fill_false_cto_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-5)<br>[managed/cluster-specific/16-tikv.yaml/integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-90)<br>[managed/distributed-cache/integration.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-123) |
| `cache.local_stage_remote_fill_false_writeback_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-7) |
| `cache.local_stage_remote_fill_true_cto_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-6)<br>[managed/cluster-specific/16-tikv.yaml/integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-91)<br>[managed/distributed-cache/integration.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-124) |
| `cache.local_stage_remote_fill_true_writeback_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-8) |
| `cache.member_outage_overwrite_visibility` | 已选择 | [managed/distributed-cache/integration.yaml/fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-106) |
| `cache.member_outage_read` | 已选择 | [managed/distributed-cache/integration.yaml/fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-107) |
| `cache.no_cache_read` | 已选择 | [managed/client/cache.yaml/integration--single.no-cache.stage-on](#group-10)<br>[managed/cluster-specific/16-tikv.yaml/integration--no-cache](#group-92)<br>[managed/cluster-specific/16-tikv.yaml/smoke--no-cache](#group-101) |
| `cache.remote_read` | 已选择 | [managed/client/cache.yaml/integration--single.shared-remote.fill-on-write](#group-12)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-reader--cache.remote_read](#group-94)<br>[managed/distributed-cache/integration.yaml/isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-122) |
| `cache.remote_read_fill_false` | 已选择 | [managed/client/cache.yaml/integration--single.shared-remote.fill-on-read](#group-11)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-93)<br>[managed/distributed-cache/integration.yaml/isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-121) |
| `cache.remote_writeback_read` | 已选择 | [managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-13)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-14) |
| `cache_node.capacity_ratio_configuration` | 已选择 | [managed/distributed-cache/capacity.yaml/integration--capacity](#group-102) |
| `cache_node.free_space_threshold_10pct` | 已选择 | [managed/distributed-cache/capacity.yaml/privileged-integration--threshold-10pct](#group-104) |
| `cache_node.free_space_threshold_5pct` | 已选择 | [managed/distributed-cache/capacity.yaml/privileged-integration--threshold-5pct](#group-105) |
| `cache_node.member_delete` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-79)<br>[managed/distributed-cache/member.yaml/integration--members](#group-133) |
| `cache_node.member_leave` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-79)<br>[managed/distributed-cache/member.yaml/integration--members](#group-133) |
| `cache_node.member_list` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-79)<br>[managed/distributed-cache/member.yaml/integration--members](#group-133) |
| `cache_node.member_unlock` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-79)<br>[managed/distributed-cache/member.yaml/integration--members](#group-133) |
| `cache_node.member_weight` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-79)<br>[managed/distributed-cache/member.yaml/integration--members](#group-133) |
| `cache_node.multi_cache_dirs_initialization` | 已选择 | [managed/distributed-cache/capacity.yaml/integration--directories](#group-103) |
| `cache_node.multi_dir_independent_status` | 已选择 | [managed/distributed-cache/capacity.yaml/integration--directories](#group-103) |
| `cache_node.multi_dir_size_ratio_initialization` | 已选择 | [managed/distributed-cache/capacity.yaml/integration--capacity](#group-102) |
| `cache_node.sigkill_restart` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-79)<br>[managed/distributed-cache/member.yaml/integration--members](#group-133) |
| `cache_node.sigterm_restart` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-79)<br>[managed/distributed-cache/member.yaml/integration--members](#group-133) |
| `cache_node.start_conf` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-79)<br>[managed/distributed-cache/member.yaml/integration--members](#group-133) |
| `data.append_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.chunk_boundary_partial_overwrite` | 已选择 | [managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.chunk_cache_matrix` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix](#group-23) |
| `data.close_only_crash_diagnostic` | 已选择 | [managed/client/recovery.yaml/diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-61)<br>[managed/client/recovery.yaml/diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-63)<br>[managed/client/recovery.yaml/diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-65)<br>[managed/client/recovery.yaml/diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-67) |
| `data.close_to_open_append_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-31)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-32)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-33)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-34) |
| `data.close_to_open_chunk_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-31)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-32)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-33)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-34) |
| `data.close_to_open_extend_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-31)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-32)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-33)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-34) |
| `data.close_to_open_overwrite_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-31)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-32)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-33)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-34) |
| `data.close_to_open_shrink_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-31)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-32)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-33)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-34) |
| `data.close_to_open_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-16)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-27)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-28)<br>[managed/client/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-29)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-31)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-32)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-33)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-34)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.disjoint_pwrite` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-16)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.fdatasync_open_crash_recovery` | 已选择 | [managed/client/recovery.yaml/fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-71) |
| `data.fsync_crash_recovery` | 已选择 | [managed/client/recovery.yaml/fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-69)<br>[managed/client/recovery.yaml/fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-70)<br>[managed/client/recovery.yaml/fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-72)<br>[managed/client/recovery.yaml/fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-73) |
| `data.fsync_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-28)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38)<br>[managed/client/consistency.yaml/smoke--dual.no-cache.stage-on](#group-60) |
| `data.generation_invalidation_matrix` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-21)<br>[managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-25) |
| `data.hardlink_inode_coherence` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `data.hardlink_open_fd_lifecycle` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `data.multi_reader_visibility` | 已选择 | [managed/client/consistency.yaml/multi-reader--triple.no-cache.stage-off](#group-58)<br>[managed/cluster-specific/16-tikv.yaml/integration--three-clients](#group-100) |
| `data.open_unsynced_crash_diagnostic` | 已选择 | [managed/client/recovery.yaml/diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-62)<br>[managed/client/recovery.yaml/diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-64)<br>[managed/client/recovery.yaml/diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-66)<br>[managed/client/recovery.yaml/diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-68) |
| `data.overwrite` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[attached/16-tikv.yaml/smoke--single-client](#group-3)<br>[managed/client/cache.yaml/integration--single.local-read.stage-on](#group-4)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-5)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-6)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-7)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-8)<br>[managed/client/cache.yaml/integration--single.local-writeback.all-suffixes](#group-9)<br>[managed/client/cache.yaml/integration--single.no-cache.stage-on](#group-10)<br>[managed/client/cache.yaml/integration--single.shared-remote.fill-on-read](#group-11)<br>[managed/client/cache.yaml/integration--single.shared-remote.fill-on-write](#group-12)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-13)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-14) |
| `data.overwrite_reopen_visibility` | 已选择 | [managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-31)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-32)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-33)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-34) |
| `data.overwrite_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-16)<br>[managed/client/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-20)<br>[managed/client/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-30) |
| `data.remote_cache_overwrite_visibility` | 已选择 | [managed/client/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-20)<br>[managed/client/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-30)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-95)<br>[managed/distributed-cache/integration.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-118) |
| `data.remote_shared_cache_overwrite_visibility` | 已选择 | [managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[managed/client/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-29)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-96)<br>[managed/distributed-cache/integration.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-119) |
| `data.remount_persistence` | 已选择 | [managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.rename_open_fd_persistence` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `data.serial_strict_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-16)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19) |
| `data.size_transition_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[managed/client/consistency.yaml/cache-consistency--dual.no-cache.stage-off](#group-18) |
| `data.sparse_seek_write` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-16)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.symlink_semantics` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `data.truncate_append_continuous_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/continuous--dual.no-cache.stage-off](#group-134) |
| `data.truncate_append_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.truncate_extend_zero_fill` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.truncate_open_fd_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `data.truncate_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.two_writer_truncate_append` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-26)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-45)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-46)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-47)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-48)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-49)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-50)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-51) |
| `data.unlink_open_fd` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.unlink_recreate_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-16)<br>[managed/client/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-20)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-27)<br>[managed/client/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-30)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `data.write_during_read_consistency` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135)<br>[managed/filesystem/basic-operations.yaml/regression--dual.no-cache.stage-off](#group-138) |
| `data.writeback_recreate_inode` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-24) |
| `data.writeback_remote_persistence` | 已选择 | [managed/client/recovery.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-74) |
| `data.writeback_rename_held_fd` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-24) |
| `data.writeback_rename_publish` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17) |
| `data.writeback_restart_recovery` | 已选择 | [managed/client/recovery.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-75)<br>[managed/client/recovery.yaml/writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-77) |
| `data.writeback_stale_stage_no_replay` | 已选择 | [managed/client/recovery.yaml/integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-76)<br>[managed/client/recovery.yaml/writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-78) |
| `dirstat.basic_delta_matrix` | 已选择 | [managed/filesystem/management.yaml/accounting--dirstat-control](#group-140)<br>[managed/filesystem/management.yaml/integration--dirstat-control](#group-141) |
| `dirstat.recursive_reconcile` | 已选择 | [managed/filesystem/management.yaml/accounting--dirstat-control](#group-140)<br>[managed/filesystem/management.yaml/integration--dirstat-control](#group-141) |
| `dirstat.rename_accounting` | 已选择 | [managed/filesystem/management.yaml/accounting--dirstat-control](#group-140)<br>[managed/filesystem/management.yaml/integration--dirstat-control](#group-141) |
| `fs.smoke` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[attached/16-tikv.yaml/smoke--single-client](#group-3)<br>[managed/client/cache.yaml/integration--single.local-read.stage-on](#group-4)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-5)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-6)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-7)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-8)<br>[managed/client/cache.yaml/integration--single.local-writeback.all-suffixes](#group-9)<br>[managed/client/cache.yaml/integration--single.no-cache.stage-on](#group-10)<br>[managed/client/cache.yaml/integration--single.shared-remote.fill-on-read](#group-11)<br>[managed/client/cache.yaml/integration--single.shared-remote.fill-on-write](#group-12)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-13)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-14) |
| `io.block_size_integrity_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `io.random_sequential_pattern_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `meta.batch_namespace_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `meta.deep_path_functionality` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `meta.directory_tree_rename_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38)<br>[managed/client/consistency.yaml/regression--dual.shared-remote.fill-on-write](#group-59) |
| `meta.negative_dentry_create_publish` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-52)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-53)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-54)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-55)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-56)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-57) |
| `meta.negative_dentry_rename_publish` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.reader-fuse-metadata-off](#group-35)<br>[managed/client/consistency.yaml/integration--dual.no-cache.reader-vfs-dentry-off](#group-36)<br>[managed/client/consistency.yaml/integration--dual.no-cache.reader-vfs-inode-attr-off](#group-37)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-52)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-53)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-54)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-55)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-56)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-57) |
| `meta.readdir_mutation` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-16)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `meta.readdir_pagination_large_dir` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `meta.remote_cache_rename_overwrite_atomicity` | 已选择 | [managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[managed/client/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-29)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-97)<br>[managed/distributed-cache/integration.yaml/isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-120) |
| `meta.remote_metadata_matrix` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-19)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.fill-on-write](#group-39)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-40)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-41)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-off](#group-42)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-43)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-vfs-off](#group-44)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-52)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-53)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-54)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-55)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-56)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-57)<br>[managed/distributed-cache/integration.yaml/remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-126) |
| `meta.rename_overwrite_atomicity` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-16)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-17)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-27)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-28)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `meta.rename_recreate_old_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `meta.rename_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38)<br>[managed/client/consistency.yaml/smoke--dual.no-cache.stage-on](#group-60) |
| `meta.single_dir_create_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-38) |
| `metadata.cross_client_manifest_10k` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `metadata.ctime_cross_client` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-137) |
| `metadata.directory_attr_roundtrip` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-137) |
| `metadata.mtime_cross_client` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-137) |
| `metadata.permission_change_visibility` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--three-clients](#group-100)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-137) |
| `metadata.readdir_stat_manifest_consistency` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-137) |
| `metadata.rename_overwrite_identity` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-137) |
| `metadata.rsync_incremental` | 已选择 | [managed/filesystem/basic-operations.yaml/tools--dual.no-cache.stage-off](#group-139) |
| `metadata.rsync_small_file_dataset` | 已选择 | [managed/filesystem/basic-operations.yaml/tools--dual.no-cache.stage-off](#group-139) |
| `metadata.tar_backup_restore` | 已选择 | [managed/filesystem/basic-operations.yaml/regression--dual.no-cache.stage-off](#group-138)<br>[managed/filesystem/basic-operations.yaml/tools--dual.no-cache.stage-off](#group-139) |
| `metadata.three_client_convergence` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--three-clients](#group-100)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-137) |
| `metadata.unlink_recreate_identity` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-137) |
| `mount_subdir.bidirectional_visibility` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--subdir-scope](#group-99)<br>[managed/filesystem/management.yaml/integration--subdir-scope](#group-144) |
| `mount_subdir.nested_mapping` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--subdir-nested](#group-98)<br>[managed/filesystem/management.yaml/integration--subdir-nested](#group-143) |
| `mount_subdir.remount_persistence` | 已选择 | [managed/filesystem/management.yaml/integration--subdir-scope](#group-144) |
| `mount_subdir.rename_boundary_visibility` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--subdir-nested](#group-98)<br>[managed/filesystem/management.yaml/integration--subdir-nested](#group-143) |
| `quota.cross_directory_move_accounting` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-142) |
| `quota.fs_capacity_boundary` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-142) |
| `quota.fs_inode_boundary` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-142) |
| `quota.mutation_reclaim_matrix` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-142) |
| `quota.subdir_capacity_inode_matrix` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-142) |
| `trash.delete_restore_integrity` | 已选择 | [managed/filesystem/management.yaml/integration--trash-control](#group-145) |
| `warmup.directory_filelist_matrix` | 已选择 | [managed/filesystem/management.yaml/integration--warmup-control](#group-146) |
| `xattr.cross_client_visibility` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `xattr.cross_directory_move_preservation` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `xattr.hardlink_inode_sharing` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `xattr.large_value_boundary` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[managed/filesystem/basic-operations.yaml/integration--single.no-cache.stage-off](#group-136) |
| `xattr.lifecycle_matrix` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[managed/filesystem/basic-operations.yaml/integration--single.no-cache.stage-off](#group-136) |
| `xattr.namespace_mutation_matrix` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[managed/filesystem/basic-operations.yaml/integration--single.no-cache.stage-off](#group-136) |
| `xattr.rename_preservation` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `xattr.truncate_preservation` | 已选择 | [attached/16-tikv.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-135) |
| `xattr.unlink_recreate_isolation` | 已选择 | [attached/16-tikv.yaml/integration--single-client](#group-2)<br>[managed/filesystem/basic-operations.yaml/integration--single.no-cache.stage-off](#group-136) |
