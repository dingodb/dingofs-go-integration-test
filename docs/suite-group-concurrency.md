# Suite 和 Group 并发清单

本清单覆盖 `configs/suites` 下的 YAML，按当前用例版本和调度策略整理。表中的并发段长度按配置顺序计算。实际并发数受 `jobs`、`group_jobs`、用例能否运行及运行时资源影响。

跨组限制为静态复核结果。具体环境中，使用 `plan` 查看候选资源和独占原因。实际报告的 `peak_group_jobs`、Group 执行区间、排队原因和客户端租约记录可用于核对现场并发。Attached Group 复用同一挂载时会排队。Managed 动态客户端依赖运行时分配独立工作目录和端口。依赖聚合缓存指标的专项仍须核对流量隔离。

| Suite 文件 | jobs | group_jobs | Suite 数 | Group 数 |
|---|---:|---:|---:|---:|
| `attached/16-tikv.yaml` | 1 | 1 | 6 | 9 |
| `managed/16-tikv.yaml` | 1 | 1 | 5 | 22 |
| `managed/cache-capacity-topology.yaml` | 1 | 1 | 3 | 4 |
| `managed/cache-client-lifecycle.yaml` | 1 | 1 | 4 | 10 |
| `managed/cache-consistency.yaml` | 2 | 1 | 12 | 29 |
| `managed/cache-isolation.yaml` | 1 | 1 | 3 | 13 |
| `managed/cache-member-lifecycle.yaml` | 1 | 1 | 1 | 1 |
| `managed/cache-observation-regression.yaml` | 1 | 1 | 1 | 3 |
| `managed/crash-boundaries.yaml` | 1 | 1 | 4 | 13 |
| `managed/cross-client-consistency.yaml` | 2 | 2 | 8 | 11 |
| `managed/filesystem-features.yaml` | 1 | 1 | 1 | 6 |
| `managed/inode-metadata-io.yaml` | 1 | 1 | 1 | 6 |
| `managed/single-client-cache-modes.yaml` | 2 | 1 | 1 | 11 |
| `managed/strict-close-to-open.yaml` | 1 | 1 | 1 | 4 |

当前仅 `managed/cross-client-consistency.yaml` 将默认 `group_jobs` 设为 2。这个默认值应用于同一文件中选中的任何 Suite，原有组内 `jobs=2` 同时生效。单 Group Suite 的组间峰值为 1。其他文件沿用表内值。

## attached/16-tikv.yaml

| Suite | Group 顺序 |
|---|---|
| `attached-regression` | `local-basic`, `local-filesystem-features`, `cross-node-visibility`, `cross-node-file-operations`, `cross-node-filesystem-semantics`, `cross-node-metadata`, `cross-node-inode-metadata`, `cross-node-xattr`, `cross-node-recheck` |
| `tikv-local` | `local-basic`, `local-filesystem-features` |
| `tikv-cross-node` | `cross-node-visibility`, `cross-node-file-operations`, `cross-node-filesystem-semantics`, `cross-node-metadata`, `cross-node-inode-metadata`, `cross-node-xattr` |
| `cross-node-file-operations` | `cross-node-file-operations`, `cross-node-filesystem-semantics` |
| `cross-node-inode-xattr` | `cross-node-inode-metadata`, `cross-node-xattr` |
| `cross-node-recheck` | `cross-node-recheck` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `local-basic` | `jobs=1` | 已有挂载身份 |
| `local-filesystem-features` | `jobs=1`。独占或待审核 `xattr.lifecycle_matrix`（待审核）, `xattr.namespace_mutation_matrix`（待审核）, `xattr.unlink_recreate_isolation`（待审核）, `xattr.large_value_boundary`（待审核） | 未通过跨组审核 `xattr.lifecycle_matrix`, `xattr.namespace_mutation_matrix`, `xattr.unlink_recreate_isolation`, `xattr.large_value_boundary`；已有挂载身份 |
| `cross-node-visibility` | `jobs=1` | 已有挂载身份 |
| `cross-node-file-operations` | `jobs=1`。独占或待审核 `meta.readdir_pagination_large_dir`（待审核） | 未通过跨组审核 `meta.readdir_pagination_large_dir`；已有挂载身份 |
| `cross-node-filesystem-semantics` | `jobs=1`。独占或待审核 `io.block_size_integrity_matrix`（待审核）, `io.random_sequential_pattern_matrix`（待审核） | 未通过跨组审核 `io.block_size_integrity_matrix`, `io.random_sequential_pattern_matrix`；已有挂载身份 |
| `cross-node-metadata` | `jobs=1` | 已有挂载身份 |
| `cross-node-inode-metadata` | `jobs=1`。独占或待审核 `metadata.ctime_cross_client`（待审核）, `metadata.mtime_cross_client`（待审核）, `metadata.directory_attr_roundtrip`（待审核）, `metadata.rename_overwrite_identity`（待审核）, `metadata.unlink_recreate_identity`（待审核） | 未通过跨组审核 `metadata.ctime_cross_client`, `metadata.mtime_cross_client`, `metadata.directory_attr_roundtrip`, `metadata.rename_overwrite_identity`, `metadata.unlink_recreate_identity`；已有挂载身份 |
| `cross-node-xattr` | `jobs=1`。独占或待审核 `xattr.cross_client_visibility`（待审核）, `xattr.rename_preservation`（待审核）, `xattr.cross_directory_move_preservation`（待审核）, `xattr.truncate_preservation`（待审核）, `xattr.hardlink_inode_sharing`（待审核） | 未通过跨组审核 `xattr.cross_client_visibility`, `xattr.rename_preservation`, `xattr.cross_directory_move_preservation`, `xattr.truncate_preservation`, `xattr.hardlink_inode_sharing`；已有挂载身份 |
| `cross-node-recheck` | `jobs=1`。独占或待审核 `data.close_to_open_append_visibility`（待审核）, `data.close_to_open_chunk_visibility`（待审核）, `data.close_to_open_extend_visibility`（待审核）, `data.close_to_open_overwrite_visibility`（待审核）, `data.close_to_open_shrink_visibility`（待审核）, `data.serial_strict_matrix`（待审核）, `data.size_transition_matrix`（待审核）, `data.writeback_rename_publish`（待审核）, `data.hardlink_inode_coherence`（待审核）, `data.hardlink_open_fd_lifecycle`（待审核）, `data.rename_open_fd_persistence`（待审核）, `data.symlink_semantics`（待审核）, `data.truncate_open_fd_visibility`（待审核）, `data.write_during_read_consistency`（待审核）, `meta.remote_metadata_matrix`（待审核）, `metadata.cross_client_manifest_10k`（待审核）, `metadata.readdir_stat_manifest_consistency`（待审核） | 未通过跨组审核 `data.close_to_open_append_visibility`, `data.close_to_open_chunk_visibility`, `data.close_to_open_extend_visibility`, `data.close_to_open_overwrite_visibility`, `data.close_to_open_shrink_visibility`, `data.serial_strict_matrix`, `data.size_transition_matrix`, `data.writeback_rename_publish`, `data.hardlink_inode_coherence`, `data.hardlink_open_fd_lifecycle`, `data.rename_open_fd_persistence`, `data.symlink_semantics`, `data.truncate_open_fd_visibility`, `data.write_during_read_consistency`, `meta.remote_metadata_matrix`, `metadata.cross_client_manifest_10k`, `metadata.readdir_stat_manifest_consistency`；已有挂载身份 |

## managed/16-tikv.yaml

| Suite | Group 顺序 |
|---|---|
| `remote-only` | `remote-cache-read`, `remote-cache-overwrite` |
| `cache-modes` | `cache-mode-local-disk-cache-cto`, `cache-mode-local-disk-cache-writeback`, `cache-mode-local-stage-remote-fill-false-cto`, `cache-mode-local-stage-remote-fill-true-cto`, `cache-mode-no-cache`, `cache-mode-remote-only-fill-false-cto`, `joint-fill-write-read`, `joint-lazy-fill-read`, `joint-repeated-hit`, `joint-direct-read`, `joint-overwrite-refresh`, `joint-truncate-refresh`, `joint-rename-visibility`, `joint-delete-recreate` |
| `cache-members` | `member-lifecycle` |
| `topology` | `three-client`, `subdir-scope`, `subdir-nested`, `shared-remote-1`, `shared-remote-2` |
| `managed-regression` | `remote-cache-read`, `remote-cache-overwrite`, `cache-mode-local-disk-cache-cto`, `cache-mode-local-disk-cache-writeback`, `cache-mode-local-stage-remote-fill-false-cto`, `cache-mode-local-stage-remote-fill-true-cto`, `cache-mode-no-cache`, `cache-mode-remote-only-fill-false-cto`, `joint-fill-write-read`, `joint-lazy-fill-read`, `joint-repeated-hit`, `joint-direct-read`, `joint-overwrite-refresh`, `joint-truncate-refresh`, `joint-rename-visibility`, `joint-delete-recreate`, `member-lifecycle`, `three-client`, `subdir-scope`, `subdir-nested`, `shared-remote-1`, `shared-remote-2` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `remote-cache-read` | 单用例。独占或待审核 `cache.remote_read`（共享观测） | 缓存资源或观测来源；联合缓存独占；专用缓存池 `remote-only-test` |
| `remote-cache-overwrite` | 单用例。独占或待审核 `data.remote_cache_overwrite_visibility`（共享观测） | 缓存资源或观测来源；联合缓存独占；专用缓存池 `remote-only-test` |
| `cache-mode-local-disk-cache-cto` | 单用例。独占或待审核 `cache.local_disk_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-local-disk-cache-writeback` | 单用例。独占或待审核 `cache.local_disk_writeback_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-local-stage-remote-fill-false-cto` | 单用例。独占或待审核 `cache.local_stage_remote_fill_false_cto_read`（共享观测） | 缓存资源或观测来源；联合缓存独占；专用缓存池 `remote-only-test` |
| `cache-mode-local-stage-remote-fill-true-cto` | 单用例。独占或待审核 `cache.local_stage_remote_fill_true_cto_read`（共享观测） | 缓存资源或观测来源；联合缓存独占；专用缓存池 `remote-only-test` |
| `cache-mode-no-cache` | 单用例。独占或待审核 `cache.no_cache_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-remote-only-fill-false-cto` | 单用例。独占或待审核 `cache.remote_read_fill_false`（共享观测） | 缓存资源或观测来源；联合缓存独占；专用缓存池 `remote-only-test` |
| `joint-fill-write-read` | 单用例。独占或待审核 `cache.joint_remote_fill_write_read`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `remote-only-test` |
| `joint-lazy-fill-read` | 单用例。独占或待审核 `cache.joint_remote_lazy_fill_read`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `remote-only-test` |
| `joint-repeated-hit` | 单用例。独占或待审核 `cache.joint_remote_repeated_hit`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `remote-only-test` |
| `joint-direct-read` | 单用例。独占或待审核 `cache.joint_remote_direct_read`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `remote-only-test` |
| `joint-overwrite-refresh` | 单用例。独占或待审核 `cache.joint_remote_overwrite_refresh`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `remote-only-test` |
| `joint-truncate-refresh` | 单用例。独占或待审核 `cache.joint_remote_truncate_refresh`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `remote-only-test` |
| `joint-rename-visibility` | 单用例。独占或待审核 `cache.joint_remote_rename_visibility`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `remote-only-test` |
| `joint-delete-recreate` | 单用例。独占或待审核 `cache.joint_remote_delete_recreate`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `remote-only-test` |
| `member-lifecycle` | `jobs=1`。独占或待审核 `cache_node.start_conf`（缓存生命周期）, `cache_node.member_list`（缓存生命周期）, `cache_node.member_weight`（缓存生命周期）, `cache_node.member_unlock`（缓存生命周期）, `cache_node.member_leave`（缓存生命周期）, `cache_node.member_delete`（缓存生命周期）, `cache_node.sigterm_restart`（缓存生命周期）, `cache_node.sigkill_restart`（缓存生命周期） | 缓存资源或观测来源；专用缓存池 `member-tests` |
| `three-client` | `jobs=1`。独占或待审核 `metadata.permission_change_visibility`（待审核）, `metadata.three_client_convergence`（待审核） | 未通过跨组审核 `metadata.permission_change_visibility`, `metadata.three_client_convergence` |
| `subdir-scope` | 单用例。独占或待审核 `mount_subdir.bidirectional_visibility`（待审核） | 未通过跨组审核 `mount_subdir.bidirectional_visibility` |
| `subdir-nested` | `jobs=1`。独占或待审核 `mount_subdir.nested_mapping`（待审核）, `mount_subdir.rename_boundary_visibility`（待审核） | 未通过跨组审核 `mount_subdir.nested_mapping`, `mount_subdir.rename_boundary_visibility` |
| `shared-remote-1` | 单用例。独占或待审核 `data.remote_shared_cache_overwrite_visibility`（共享观测） | 缓存资源或观测来源；联合缓存独占；专用缓存池 `remote-only-test` |
| `shared-remote-2` | 单用例。独占或待审核 `meta.remote_cache_rename_overwrite_atomicity`（共享观测） | 缓存资源或观测来源；联合缓存独占；专用缓存池 `remote-only-test` |

## managed/cache-capacity-topology.yaml

| Suite | Group 顺序 |
|---|---|
| `portable` | `cache-topology-directories`, `cache-topology-capacity` |
| `privileged` | `cache-threshold-10pct`, `cache-threshold-5pct` |
| `all` | `cache-topology-directories`, `cache-topology-capacity`, `cache-threshold-10pct`, `cache-threshold-5pct` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `cache-topology-directories` | `jobs=1`。独占或待审核 `cache_node.multi_cache_dirs_initialization`（缓存生命周期）, `cache_node.multi_dir_independent_status`（缓存生命周期） | 缓存资源或观测来源；专用缓存池 `capacity-tests` |
| `cache-topology-capacity` | `jobs=1`。独占或待审核 `cache_node.multi_dir_size_ratio_initialization`（缓存生命周期）, `cache_node.capacity_ratio_configuration`（缓存生命周期） | 缓存资源或观测来源；专用缓存池 `capacity-tests` |
| `cache-threshold-10pct` | 单用例。独占或待审核 `cache_node.free_space_threshold_10pct`（缓存生命周期） | 缓存资源或观测来源；专用缓存池 `capacity-tests` |
| `cache-threshold-5pct` | 单用例。独占或待审核 `cache_node.free_space_threshold_5pct`（缓存生命周期） | 缓存资源或观测来源；专用缓存池 `capacity-tests` |

## managed/cache-client-lifecycle.yaml

| Suite | Group 顺序 |
|---|---|
| `baseline` | `joint-fill-write-read`, `joint-lazy-fill-read`, `joint-repeated-hit`, `joint-direct-read` |
| `lifecycle` | `joint-remount-persistence`, `joint-writeback-flush` |
| `mutation` | `joint-overwrite-refresh`, `joint-truncate-refresh`, `joint-rename-visibility`, `joint-delete-recreate` |
| `all` | `joint-fill-write-read`, `joint-lazy-fill-read`, `joint-repeated-hit`, `joint-direct-read`, `joint-remount-persistence`, `joint-writeback-flush`, `joint-overwrite-refresh`, `joint-truncate-refresh`, `joint-rename-visibility`, `joint-delete-recreate` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `joint-fill-write-read` | 单用例。独占或待审核 `cache.joint_remote_fill_write_read`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-lazy-fill-read` | 单用例。独占或待审核 `cache.joint_remote_lazy_fill_read`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-repeated-hit` | 单用例。独占或待审核 `cache.joint_remote_repeated_hit`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-direct-read` | 单用例。独占或待审核 `cache.joint_remote_direct_read`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-remount-persistence` | 单用例。独占或待审核 `cache.joint_remote_remount_persistence`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-writeback-flush` | 单用例。独占或待审核 `cache.joint_remote_writeback_flush`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-overwrite-refresh` | 单用例。独占或待审核 `cache.joint_remote_overwrite_refresh`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-truncate-refresh` | 单用例。独占或待审核 `cache.joint_remote_truncate_refresh`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-rename-visibility` | 单用例。独占或待审核 `cache.joint_remote_rename_visibility`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |
| `joint-delete-recreate` | 单用例。独占或待审核 `cache.joint_remote_delete_recreate`（缓存生命周期） | 联合缓存独占；缓存资源或观测来源；专用缓存池 `lifecycle-tests` |

## managed/cache-consistency.yaml

| Suite | Group 顺序 |
|---|---|
| `cache-cross-client-all` | `writer-reader-local-read-on`, `writer-reader-remote-reader`, `writer-reader-remote-shared`, `writer-reader-writeback`, `writer-reader-writeback-restart-recovery`, `writer-reader-writeback-remote-persistence` |
| `cache-cross-client-regular-all` | `writer-reader-local-read-on`, `writer-reader-remote-reader`, `writer-reader-remote-shared`, `writer-reader-writeback` |
| `cache-cross-client-restart-all` | `writer-reader-writeback-restart-recovery`, `writer-reader-writeback-remote-persistence` |
| `cache-writer-reader-writeback-all` | `writer-reader-writeback`, `writer-reader-writeback-restart-recovery`, `writer-reader-writeback-remote-persistence` |
| `cache-cross-client-p2-cache-matrix` | `writer-reader-p2-local-read`, `writer-reader-p2-remote-shared`, `writer-reader-p2-writeback` |
| `normal-remaining-publish` | `normal-writeback-rename-publish`, `normal-writeback-rename-held-fd`, `normal-writeback-recreate-inode`, `normal-writeback-two-writer`, `normal-remote-metadata-matrix` |
| `normal-chunk-boundaries` | `normal-writeback-chunk-boundary`, `normal-readcache-chunk-boundary` |
| `normal-generations` | `normal-writeback-generations`, `normal-layered-generations` |
| `normal-size-transitions` | `normal-no-cache-size-transitions`, `normal-writeback-size-transitions` |
| `normal-serial-matrix` | `normal-writeback-serial-matrix`, `normal-remote-serial-matrix`, `normal-local-read-serial-matrix` |
| `normal-covered-baseline` | `normal-writeback-fsync`, `normal-remote-invalidation`, `normal-remote-tree-rename`, `normal-writeback-rename-replace`, `normal-local-read-invalidation` |
| `normal-writeback-stale-stage` | `normal-writeback-stale-stage` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `normal-writeback-chunk-boundary` | 单用例。独占或待审核 `data.chunk_cache_matrix`（待审核） | 未通过跨组审核 `data.chunk_cache_matrix` |
| `normal-readcache-chunk-boundary` | 单用例。独占或待审核 `data.chunk_cache_matrix`（待审核） | 未通过跨组审核 `data.chunk_cache_matrix` |
| `normal-writeback-generations` | 单用例。独占或待审核 `data.generation_invalidation_matrix`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `normal-layered-generations` | 单用例。独占或待审核 `data.generation_invalidation_matrix`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `normal-writeback-size-transitions` | 单用例。独占或待审核 `data.size_transition_matrix`（待审核） | 未通过跨组审核 `data.size_transition_matrix` |
| `normal-no-cache-size-transitions` | 单用例。独占或待审核 `data.size_transition_matrix`（待审核） | 未通过跨组审核 `data.size_transition_matrix` |
| `normal-writeback-serial-matrix` | 单用例。独占或待审核 `data.serial_strict_matrix`（待审核） | 未通过跨组审核 `data.serial_strict_matrix` |
| `normal-remote-serial-matrix` | 单用例。独占或待审核 `data.serial_strict_matrix`（待审核） | 未通过跨组审核 `data.serial_strict_matrix` |
| `normal-local-read-serial-matrix` | 单用例。独占或待审核 `data.serial_strict_matrix`（待审核） | 未通过跨组审核 `data.serial_strict_matrix` |
| `normal-writeback-fsync` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `normal-remote-invalidation` | 单用例。独占或待审核 `data.remote_shared_cache_overwrite_visibility`（共享观测） | 缓存资源或观测来源 |
| `normal-remote-tree-rename` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `normal-writeback-rename-replace` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `normal-local-read-invalidation` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `normal-writeback-stale-stage` | 单用例。独占或待审核 `data.writeback_stale_stage_no_replay`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `normal-writeback-rename-publish` | 单用例。独占或待审核 `data.writeback_rename_publish`（待审核） | 未通过跨组审核 `data.writeback_rename_publish` |
| `normal-writeback-rename-held-fd` | 单用例。独占或待审核 `data.writeback_rename_held_fd`（待审核） | 未通过跨组审核 `data.writeback_rename_held_fd` |
| `normal-writeback-recreate-inode` | 单用例。独占或待审核 `data.writeback_recreate_inode`（待审核） | 未通过跨组审核 `data.writeback_recreate_inode` |
| `normal-writeback-two-writer` | 单用例。独占或待审核 `data.two_writer_truncate_append`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `normal-remote-metadata-matrix` | 单用例。独占或待审核 `meta.remote_metadata_matrix`（待审核） | 未通过跨组审核 `meta.remote_metadata_matrix` |
| `writer-reader-p2-local-read` | 可并发段 3 条 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-p2-remote-shared` | 可并发段 3 条 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-p2-writeback` | 可并发段 3 条 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-local-read-on` | 可并发段 3 条 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-remote-reader` | 无相邻可并发用例。独占或待审核 `data.remote_cache_overwrite_visibility`（共享观测） | 缓存资源或观测来源 |
| `writer-reader-remote-shared` | 无相邻可并发用例。独占或待审核 `data.remote_shared_cache_overwrite_visibility`（共享观测）, `meta.remote_cache_rename_overwrite_atomicity`（共享观测） | 缓存资源或观测来源 |
| `writer-reader-writeback` | 可并发段 3 条 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-writeback-restart-recovery` | 单用例。独占或待审核 `data.writeback_restart_recovery`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `writer-reader-writeback-remote-persistence` | 单用例。独占或待审核 `data.writeback_remote_persistence`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |

## managed/cache-isolation.yaml

| Suite | Group 顺序 |
|---|---|
| `cache-isolation-all` | `cache-isolation-wb-baseline`, `cache-isolation-wb-fuse`, `cache-isolation-wb-vfs`, `cache-isolation-wb-both`, `cache-isolation-wb-attr`, `cache-isolation-wb-entry`, `cache-isolation-wb-readdir`, `cache-isolation-remote-baseline`, `cache-isolation-remote-fuse`, `cache-isolation-remote-vfs`, `cache-isolation-remote-both`, `cache-isolation-remote-fuse-inode`, `cache-isolation-remote-fuse-dentry` |
| `cache-isolation-writeback` | `cache-isolation-wb-baseline`, `cache-isolation-wb-fuse`, `cache-isolation-wb-vfs`, `cache-isolation-wb-both`, `cache-isolation-wb-attr`, `cache-isolation-wb-entry`, `cache-isolation-wb-readdir` |
| `cache-isolation-remote` | `cache-isolation-remote-baseline`, `cache-isolation-remote-fuse`, `cache-isolation-remote-vfs`, `cache-isolation-remote-both`, `cache-isolation-remote-fuse-inode`, `cache-isolation-remote-fuse-dentry` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `cache-isolation-wb-baseline` | 单用例。独占或待审核 `data.two_writer_truncate_append`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `cache-isolation-wb-fuse` | 单用例。独占或待审核 `data.two_writer_truncate_append`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `cache-isolation-wb-vfs` | 单用例。独占或待审核 `data.two_writer_truncate_append`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `cache-isolation-wb-both` | 单用例。独占或待审核 `data.two_writer_truncate_append`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `cache-isolation-wb-attr` | 单用例。独占或待审核 `data.two_writer_truncate_append`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `cache-isolation-wb-entry` | 单用例。独占或待审核 `data.two_writer_truncate_append`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `cache-isolation-wb-readdir` | 单用例。独占或待审核 `data.two_writer_truncate_append`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `cache-isolation-remote-baseline` | 单用例。独占或待审核 `meta.remote_metadata_matrix`（待审核） | 未通过跨组审核 `meta.remote_metadata_matrix` |
| `cache-isolation-remote-fuse` | 单用例。独占或待审核 `meta.remote_metadata_matrix`（待审核） | 未通过跨组审核 `meta.remote_metadata_matrix` |
| `cache-isolation-remote-vfs` | 单用例。独占或待审核 `meta.remote_metadata_matrix`（待审核） | 未通过跨组审核 `meta.remote_metadata_matrix` |
| `cache-isolation-remote-both` | 单用例。独占或待审核 `meta.remote_metadata_matrix`（待审核） | 未通过跨组审核 `meta.remote_metadata_matrix` |
| `cache-isolation-remote-fuse-inode` | 单用例。独占或待审核 `meta.remote_metadata_matrix`（待审核） | 未通过跨组审核 `meta.remote_metadata_matrix` |
| `cache-isolation-remote-fuse-dentry` | 单用例。独占或待审核 `meta.remote_metadata_matrix`（待审核） | 未通过跨组审核 `meta.remote_metadata_matrix` |

## managed/cache-member-lifecycle.yaml

| Suite | Group 顺序 |
|---|---|
| `cache-members` | `member-lifecycle` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `member-lifecycle` | `jobs=1`。独占或待审核 `cache_node.start_conf`（缓存生命周期）, `cache_node.member_list`（缓存生命周期）, `cache_node.member_weight`（缓存生命周期）, `cache_node.member_unlock`（缓存生命周期）, `cache_node.member_leave`（缓存生命周期）, `cache_node.member_delete`（缓存生命周期）, `cache_node.sigterm_restart`（缓存生命周期）, `cache_node.sigkill_restart`（缓存生命周期） | 缓存资源或观测来源；专用缓存池 `member-tests` |

## managed/cache-observation-regression.yaml

| Suite | Group 顺序 |
|---|---|
| `all` | `stale-stage`, `restart-recovery`, `remote-metadata` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `stale-stage` | 单用例。独占或待审核 `data.writeback_stale_stage_no_replay`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `restart-recovery` | 单用例。独占或待审核 `data.writeback_restart_recovery`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `remote-metadata` | 单用例。独占或待审核 `meta.remote_metadata_matrix`（待审核） | 未通过跨组审核 `meta.remote_metadata_matrix`；联合缓存独占；专用缓存池 `lifecycle-tests` |

## managed/crash-boundaries.yaml

| Suite | Group 顺序 |
|---|---|
| `fdatasync-open-no-cache` | `crash-fdatasync-open-no-cache` |
| `crash-recovery-all` | `crash-recovery-no-cache`, `crash-recovery-local-read`, `crash-recovery-remote-shared`, `crash-recovery-writeback` |
| `crash-diagnostics-all` | `crash-close-only-no-cache`, `crash-close-only-local-read`, `crash-close-only-remote-shared`, `crash-close-only-writeback`, `crash-open-unsynced-no-cache`, `crash-open-unsynced-local-read`, `crash-open-unsynced-remote-shared`, `crash-open-unsynced-writeback` |
| `crash-boundaries-all` | `crash-fdatasync-open-no-cache`, `crash-recovery-no-cache`, `crash-recovery-local-read`, `crash-recovery-remote-shared`, `crash-recovery-writeback` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `crash-fdatasync-open-no-cache` | 单用例。独占或待审核 `data.fdatasync_open_crash_recovery`（客户端生命周期） | 进程故障独占 |
| `crash-recovery-no-cache` | 单用例。独占或待审核 `data.fsync_crash_recovery`（客户端生命周期） | 进程故障独占 |
| `crash-recovery-local-read` | 单用例。独占或待审核 `data.fsync_crash_recovery`（客户端生命周期） | 进程故障独占 |
| `crash-recovery-remote-shared` | 单用例。独占或待审核 `data.fsync_crash_recovery`（客户端生命周期） | 进程故障独占 |
| `crash-recovery-writeback` | 单用例。独占或待审核 `data.fsync_crash_recovery`（客户端生命周期） | 进程故障独占 |
| `crash-close-only-no-cache` | 单用例。独占或待审核 `data.close_only_crash_diagnostic`（客户端生命周期） | 进程故障独占 |
| `crash-close-only-local-read` | 单用例。独占或待审核 `data.close_only_crash_diagnostic`（客户端生命周期） | 进程故障独占 |
| `crash-close-only-remote-shared` | 单用例。独占或待审核 `data.close_only_crash_diagnostic`（客户端生命周期） | 进程故障独占 |
| `crash-close-only-writeback` | 单用例。独占或待审核 `data.close_only_crash_diagnostic`（客户端生命周期） | 进程故障独占 |
| `crash-open-unsynced-no-cache` | 单用例。独占或待审核 `data.open_unsynced_crash_diagnostic`（客户端生命周期） | 进程故障独占 |
| `crash-open-unsynced-local-read` | 单用例。独占或待审核 `data.open_unsynced_crash_diagnostic`（客户端生命周期） | 进程故障独占 |
| `crash-open-unsynced-remote-shared` | 单用例。独占或待审核 `data.open_unsynced_crash_diagnostic`（客户端生命周期） | 进程故障独占 |
| `crash-open-unsynced-writeback` | 单用例。独占或待审核 `data.open_unsynced_crash_diagnostic`（客户端生命周期） | 进程故障独占 |

## managed/cross-client-consistency.yaml

| Suite | Group 顺序 |
|---|---|
| `cross-client-all` | `writer-reader-baseline`, `writer-reader-baseline-chunk-boundary`, `writer-reader-baseline-remount`, `writer-reader-vfs-dentry-off`, `writer-reader-vfs-inode-off`, `writer-reader-fuse-off` |
| `cross-client-regular-all` | `writer-reader-baseline`, `writer-reader-vfs-dentry-off`, `writer-reader-vfs-inode-off`, `writer-reader-fuse-off` |
| `cross-client-restart-all` | `writer-reader-baseline-chunk-boundary`, `writer-reader-baseline-remount` |
| `writer-reader-baseline-all` | `writer-reader-baseline`, `writer-reader-baseline-chunk-boundary`, `writer-reader-baseline-remount` |
| `cross-client-p0-scenarios` | `writer-reader-baseline-open-fd`, `writer-reader-baseline-large-dir` |
| `cross-client-p1-sparse` | `writer-reader-baseline-sparse` |
| `cross-client-p1-disjoint-pwrite` | `writer-reader-baseline-disjoint-pwrite` |
| `cross-client-p1-scenarios` | `writer-reader-baseline-sparse`, `writer-reader-baseline-disjoint-pwrite`, `writer-reader-baseline-readdir-mutation` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `writer-reader-baseline-readdir-mutation` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-baseline-disjoint-pwrite` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-baseline-sparse` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-baseline` | 可并发段 16 条 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-baseline-chunk-boundary` | 单用例。独占或待审核 `data.chunk_boundary_partial_overwrite`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `writer-reader-baseline-large-dir` | 单用例。独占或待审核 `meta.readdir_pagination_large_dir`（待审核） | 未通过跨组审核 `meta.readdir_pagination_large_dir` |
| `writer-reader-baseline-open-fd` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-baseline-remount` | 单用例。独占或待审核 `data.remount_persistence`（客户端生命周期） | 由环境客户端、端口及工作目录决定 |
| `writer-reader-vfs-dentry-off` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-vfs-inode-off` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `writer-reader-fuse-off` | 单用例 | 由环境客户端、端口及工作目录决定 |

## managed/filesystem-features.yaml

| Suite | Group 顺序 |
|---|---|
| `filesystem-features-all` | `subdir-scope`, `subdir-nested`, `quota-control`, `dirstat-control`, `warmup-control`, `trash-control` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `subdir-scope` | `jobs=1`。独占或待审核 `mount_subdir.bidirectional_visibility`（待审核）, `mount_subdir.remount_persistence`（客户端生命周期） | 未通过跨组审核 `mount_subdir.bidirectional_visibility` |
| `subdir-nested` | `jobs=1`。独占或待审核 `mount_subdir.nested_mapping`（待审核）, `mount_subdir.rename_boundary_visibility`（待审核） | 未通过跨组审核 `mount_subdir.nested_mapping`, `mount_subdir.rename_boundary_visibility` |
| `quota-control` | `jobs=1`。独占或待审核 `quota.fs_capacity_boundary`（待审核）, `quota.fs_inode_boundary`（待审核）, `quota.subdir_capacity_inode_matrix`（待审核）, `quota.mutation_reclaim_matrix`（待审核）, `quota.cross_directory_move_accounting`（待审核） | 未通过跨组审核 `quota.fs_capacity_boundary`, `quota.fs_inode_boundary`, `quota.subdir_capacity_inode_matrix`, `quota.mutation_reclaim_matrix`, `quota.cross_directory_move_accounting` |
| `dirstat-control` | `jobs=1`。独占或待审核 `dirstat.basic_delta_matrix`（待审核）, `dirstat.rename_accounting`（待审核）, `dirstat.recursive_reconcile`（待审核） | 未通过跨组审核 `dirstat.basic_delta_matrix`, `dirstat.rename_accounting`, `dirstat.recursive_reconcile` |
| `warmup-control` | 单用例。独占或待审核 `warmup.directory_filelist_matrix`（待审核） | 未通过跨组审核 `warmup.directory_filelist_matrix` |
| `trash-control` | 单用例。独占或待审核 `trash.delete_restore_integrity`（待审核） | 未通过跨组审核 `trash.delete_restore_integrity` |

## managed/inode-metadata-io.yaml

| Suite | Group 顺序 |
|---|---|
| `inode-metadata-io-20` | `inode-data-io`, `inode-metadata`, `inode-xattr`, `cross-client-core`, `xattr-local`, `xattr-cross-client` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `inode-data-io` | `jobs=1`。独占或待审核 `data.write_during_read_consistency`（待审核）, `data.rename_open_fd_persistence`（待审核）, `data.truncate_open_fd_visibility`（待审核）, `data.hardlink_open_fd_lifecycle`（待审核）, `io.block_size_integrity_matrix`（待审核）, `io.random_sequential_pattern_matrix`（待审核） | 未通过跨组审核 `data.write_during_read_consistency`, `data.rename_open_fd_persistence`, `data.truncate_open_fd_visibility`, `data.hardlink_open_fd_lifecycle`, `io.block_size_integrity_matrix`, `io.random_sequential_pattern_matrix` |
| `inode-metadata` | `jobs=1`。独占或待审核 `metadata.ctime_cross_client`（待审核）, `metadata.mtime_cross_client`（待审核）, `metadata.directory_attr_roundtrip`（待审核）, `metadata.rename_overwrite_identity`（待审核）, `metadata.unlink_recreate_identity`（待审核）, `metadata.readdir_stat_manifest_consistency`（待审核）, `metadata.three_client_convergence`（待审核）, `metadata.permission_change_visibility`（待审核） | 未通过跨组审核 `metadata.ctime_cross_client`, `metadata.mtime_cross_client`, `metadata.directory_attr_roundtrip`, `metadata.rename_overwrite_identity`, `metadata.unlink_recreate_identity`, `metadata.readdir_stat_manifest_consistency`, `metadata.three_client_convergence`, `metadata.permission_change_visibility` |
| `inode-xattr` | `jobs=1`。独占或待审核 `xattr.rename_preservation`（待审核）, `xattr.cross_directory_move_preservation`（待审核）, `xattr.truncate_preservation`（待审核）, `xattr.hardlink_inode_sharing`（待审核） | 未通过跨组审核 `xattr.rename_preservation`, `xattr.cross_directory_move_preservation`, `xattr.truncate_preservation`, `xattr.hardlink_inode_sharing` |
| `cross-client-core` | `jobs=1`。独占或待审核 `metadata.cross_client_manifest_10k`（待审核）, `data.hardlink_inode_coherence`（待审核）, `data.symlink_semantics`（待审核） | 未通过跨组审核 `metadata.cross_client_manifest_10k`, `data.hardlink_inode_coherence`, `data.symlink_semantics` |
| `xattr-local` | `jobs=1`。独占或待审核 `xattr.lifecycle_matrix`（待审核）, `xattr.namespace_mutation_matrix`（待审核）, `xattr.unlink_recreate_isolation`（待审核）, `xattr.large_value_boundary`（待审核） | 未通过跨组审核 `xattr.lifecycle_matrix`, `xattr.namespace_mutation_matrix`, `xattr.unlink_recreate_isolation`, `xattr.large_value_boundary` |
| `xattr-cross-client` | 单用例。独占或待审核 `xattr.cross_client_visibility`（待审核） | 未通过跨组审核 `xattr.cross_client_visibility` |

## managed/single-client-cache-modes.yaml

| Suite | Group 顺序 |
|---|---|
| `single-client-all` | `cache-mode-no-cache`, `cache-mode-local-disk-cache-cto`, `cache-mode-local-disk-cache-writeback`, `cache-mode-local-stage-remote-fill-false-cto`, `cache-mode-local-stage-remote-fill-false-writeback`, `cache-mode-local-stage-remote-fill-true-cto`, `cache-mode-local-stage-remote-fill-true-writeback`, `cache-mode-remote-only-fill-false-cto`, `cache-mode-remote-only-fill-false-writeback`, `cache-mode-remote-only-fill-true-cto`, `cache-mode-remote-only-fill-true-writeback` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `cache-mode-local-disk-cache-cto` | 单用例。独占或待审核 `cache.local_disk_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-local-disk-cache-writeback` | 单用例。独占或待审核 `cache.local_disk_writeback_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-local-stage-remote-fill-false-cto` | 单用例。独占或待审核 `cache.local_stage_remote_fill_false_cto_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-local-stage-remote-fill-false-writeback` | 单用例。独占或待审核 `cache.local_stage_remote_fill_false_writeback_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-local-stage-remote-fill-true-cto` | 单用例。独占或待审核 `cache.local_stage_remote_fill_true_cto_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-local-stage-remote-fill-true-writeback` | 单用例。独占或待审核 `cache.local_stage_remote_fill_true_writeback_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-no-cache` | 单用例。独占或待审核 `cache.no_cache_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-remote-only-fill-false-cto` | 单用例。独占或待审核 `cache.remote_read_fill_false`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-remote-only-fill-false-writeback` | 单用例。独占或待审核 `cache.remote_writeback_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-remote-only-fill-true-cto` | 单用例。独占或待审核 `cache.remote_read`（共享观测） | 缓存资源或观测来源 |
| `cache-mode-remote-only-fill-true-writeback` | 单用例。独占或待审核 `cache.remote_writeback_read`（共享观测） | 缓存资源或观测来源 |

## managed/strict-close-to-open.yaml

| Suite | Group 顺序 |
|---|---|
| `strict-cto-all` | `strict-cto-no-cache`, `strict-cto-local-read`, `strict-cto-remote-shared`, `strict-cto-writeback` |

| Group | 组内并发条件 | 跨组限制 |
|---|---|---|
| `strict-cto-no-cache` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `strict-cto-local-read` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `strict-cto-remote-shared` | 单用例 | 由环境客户端、端口及工作目录决定 |
| `strict-cto-writeback` | 单用例 | 由环境客户端、端口及工作目录决定 |


## cluster40 单 Suite 实测

各轮均用一次 `--suite` 选择，固定组内 `jobs=1`。峰值由 Group 执行区间复核，总墙钟时间包括准备和清理。P1 三轮的用例、断言结果及验证字节数一致。

| Suite | group_jobs | 实际峰值 | 总耗时 | 结果 |
|---|---:|---:|---:|---|
| cross-client-p1-scenarios | 1 | 1 | 144.30 秒 | 全部通过 |
| cross-client-p1-scenarios | 2 | 2 | 97.04 秒 | 全部通过 |
| cross-client-p1-scenarios | 3 | 3 | 67.71 秒 | 全部通过 |
| cross-client-regular-all | 4 | 4 | 537.52 秒 | 三条边界断言失败，一组准备时报 file exists |
| 四组短 Suite（临时） | 4 | 4 | 41.80 秒 | 三组准备时报 file exists，剩余一组通过 |

四组达到调度上限，但两轮都未完整通过。报告显示动态端口各自分配，准备失败的根因仍待定位。各轮 Group 均关闭，报告无资源清理错误。正式跨客户端套件文件开启两组并发，组内仍使用现有的 `jobs=2`。本次配对数据来自 `jobs=1`，其他 Suite 和两层同时开启的组合以各自运行结果为准。

[P1 串行](../output/cluster40-suite-group-concurrency/group-jobs-1/35b44ff9251f4ebe9e9a6b77a8f9d872/report.json) · [P1 两组](../output/cluster40-suite-group-concurrency/group-jobs-2/26c14428036947ca53a5b92c18da85ef/report.json) · [P1 三组](../output/cluster40-suite-group-concurrency/group-jobs-3/18f1afe5d449c32a584289d16d23df3b/report.json) · [完整四组](../output/cluster40-suite-group-concurrency/group-jobs-4/580aca4ddd21c425eac3e4ccc9c0bc6b/report.json) · [四组短试验](../output/cluster40-suite-group-concurrency/group-peak-four/c283b84eb1e5e2856744ee319db4342c/report.json)

## 正式默认值复核与健康探测修复

cluster40 的 `cross-client-regular-all` 使用同一 runner，固定 `jobs=2`，分别用 `group_jobs=1` 和 `2` 运行。峰值分别为 1 和 2，总墙钟为 429.64 秒和 303.73 秒，后者约快 29%。两轮均为 17 PASS、2 FAIL，所有用例的断言结果和验证字节数一致。两条失败是 `meta.rename_recreate_old_visibility` 和 `meta.directory_tree_rename_visibility`。它们在逐组执行时也会出现。两轮均无资源清理错误。

[逐组运行](../output/cluster40-suite-concurrency-followup/jobs2-groups1/f57eab3e7639e2f07f42563b5158ddd9/report.json) · [两组并发](../output/cluster40-suite-concurrency-followup/jobs2-groups2/af40c327c12e932b4686c61c12f82c65/report.json)

增加错误上下文后，四组短套件复现了 Managed 客户端的健康探测写入冲突。独立挂载仍访问同一个文件系统根目录，原探测都独占创建文件 `health`。修复后，探测文件名包含会话和客户端角色，收尾按文件身份只清理本探测创建的文件。同一短套件复验实际峰值为 4，四条全部通过，总墙钟 60.97 秒。各 Group 均关闭且无清理错误，环境锁已释放。正式套件默认仍为 `group_jobs=2`。四组通过结论适用于本次短套件。

[修复前诊断](../output/cluster40-suite-concurrency-followup/four-diagnostic/bee765573f918d885d57756e6699d71d/report.json) · [修复后复验](../output/cluster40-suite-concurrency-followup/four-fixed/7703bdf4f4d0809433b5c689906ec476/report.json)

### 两条元数据一致性失败的证据复核

复核使用上述两轮报告和 helper 事件。两轮均为组内 `jobs=2`。并发轮中其他三个 Group 在调度后 128.53 秒内完成，两条失败用例在基线组内的排队耗时分别为 168.63 秒和 205.29 秒。由于组内排队从该 Group 启动后开始，两条用例执行时已经没有其他 Group 重叠。两轮失败表现一致。

| 用例 | 10 秒边界上的直接证据 | 归类 |
|---|---|---|
| `meta.rename_recreate_old_visibility` | 实例根目录只列出 `new`，新路径读回完整 64 KiB 基线内容。对 `old` 的 `stat` 仍成功，inode 与改名前及 `new` 相同。改名阶段就失败，未进入重建，也未对改名后的 `old` 执行读取。 | 文件改名后的旧路径仍可查到 |
| `meta.directory_tree_rename_visibility` | 实例根目录只列出 `new-tree`，新树内容与完整清单正确。旧树六个路径仍可 `stat`，三个旧文件仍可读取，三个旧目录仍可列举。 | 目录树改名后的旧路径及子路径仍可访问 |

当前基线 reader 的配置快照显示 `cache_store=none`、`enable_cache=false`、`enable_stage=true`，未覆盖 FUSE 或 VFS 元数据 TTL。两条用例的历史对照都记录过默认元数据缓存失败、关闭读端元数据缓存通过。现有证据支持按读端元数据缓存失效问题跟踪。当前两轮未单独隔离各元数据缓存层，无法据此确认具体缓存层或实际 TTL。验收继续以现有 10 秒断言记录失败。

[文件改名重建历史对照](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-rename-recreate-validation.md) · [目录树改名历史对照](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-directory-tree-rename-validation.md) · [相关 VFS Lookup 机制分析](40-rename-vfs-cache-root-cause.md)

### 修复后完整常规套件的并发上限

在 cluster40 用同一个修复版 runner 执行 `cross-client-regular-all`，固定 `jobs=2`、环境、Profile 和 seed。三轮配置仅变化 `group_jobs` 和输出目录。

| group_jobs | 实际峰值 | 总墙钟 | 通过 / 失败 | 基线 Group 耗时 | 其他 Group 最晚结束 |
|---|---:|---:|---:|---:|---:|
| 2 | 2 | 299.62 秒 | 16 / 3 | 299.19 秒 | 126.05 秒 |
| 3 | 3 | 304.06 秒 | 17 / 2 | 303.65 秒 | 87.01 秒 |
| 4 | 4 | 296.15 秒 | 16 / 3 | 295.77 秒 | 42.56 秒 |

执行区间复核确认实际峰值。四组轮的八个客户端均完成准备，动态端口各自分配。三轮均无准备或资源清理错误，各 Group 正常关闭，环境锁已释放。

两条改名可见性用例三轮均在 10 秒边界失败。`meta.batch_namespace_visibility` 在两组和四组轮失败，在三组轮通过。两组和四组轮的状态、已记录的检查项及验证字节数完全一致。所有失败用例在基线 Group 中的排队时间都晚于其他 Group 完成的时刻。此对照未隔离组内并发的影响。

总耗时由基线 Group 决定。四组轮比两组轮仅少 3.47 秒，约 1.2%。本次每种配置各运行一次，正式默认保留 `group_jobs=2`。

[两组报告](../output/cluster40-regular-group-capacity/groups-2/f9413efe4a4c4b0733f560f4603cf459/report.json) · [三组报告](../output/cluster40-regular-group-capacity/groups-3/ab17f452e2125c9c5b6318bae09f07a2/report.json) · [四组报告](../output/cluster40-regular-group-capacity/groups-4/099bbc2556716c2e8278900c3b9a762c/report.json)

## cluster40 跨 Suite 常规回归实测

按 `configs/runs/regular.yaml` 拉起三个 Suite，使用同一 runner、环境、Profile 和 seed。三轮均为 19 个 Group、64 个用例实例，固定组内 `jobs=2`。实际并发从 Group 执行区间计算。

| group_jobs | 实际 Group 峰值 | 同时运行的 Suite 来源数峰值 | 总墙钟 | 通过 / 失败 |
|---:|---:|---:|---:|---:|
| 2 | 2 | 2 | 612.07 秒 | 61 / 3 |
| 3 | 3 | 3 | 547.64 秒 | 63 / 1 |
| 4 | 4 | 3 | 528.90 秒 | 61 / 3 |

四组轮比两组轮少 83.17 秒（13.6%），与两组轮的 64 项状态、断言结果和验证字节数一致。三组轮中 `meta.batch_namespace_visibility` 和 `meta.directory_tree_rename_visibility` 通过，`meta.rename_recreate_old_visibility` 三轮均失败。每档只运行一轮，这些结果差异尚不能归因到并发度。三组轮有两份套件源文件哈希变化。报告中的用例清单、资源计划和有效 Profile 一致，排除运行 ID、输出目录及动态分配的端口和工作目录后，有效 Group 配置一致。三轮各 19 个 Group 均正常关闭，报告均无清理错误且各自释放了环境锁。

`writer-reader-remote-reader` 在两组轮第 342.06 秒启动，四组轮提前至第 237.65 秒。它和最终结束的 `writer-reader-remote-shared` 共享缓存观测资源，三轮均依次运行。三组轮相对两组少 64.43 秒（10.5%），四组比三组再少 18.74 秒（3.4%）。本轮使用临时运行文件，正式 `regular.yaml` 仍为两组。

[两组报告](../output/cluster40-cross-suite-capacity/groups-2/10a53645183c7d4461c23dfa3a7eb1f9/report.json) · [三组报告](../output/cluster40-cross-suite-capacity/groups-3/741efbf3f2a68ea5855c240be14d4feb/report.json) · [四组报告](../output/cluster40-cross-suite-capacity/groups-4/9b002680f80c2ce6890d4b3c56126e55/report.json)
