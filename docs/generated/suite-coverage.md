# 正式 Suite 覆盖清单

> 本清单由配置自动生成。更新用 `go run ./cmd/dingofs-test-runner-suite-doc`，校验用 `go run ./cmd/dingofs-test-runner-suite-doc --check`。

按测试目标选择入口，见[套件选择指南](../suite-selection.md)。按用例 ID 查所属 Group，见[Case 覆盖索引](#case-覆盖索引)。

17 份配置定义了 54 个 Suite 和 146 个 Group。按每个 Group 计一次，共 313 个用例实例，选用了 129 个不同 Case（共注册 131 个）。

**未被正式 Group 选用的 Case（2）**

- `cache.member_outage_overwrite_visibility`
- `cache.member_outage_read`

## Suite 总览

选择 Suite 名称可查看成员 Group。同一 Case 被两个 Group 选用，在该 Suite 中计为两个实例。

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `attached/16-tikv.yaml` | [attached-regression](#suite-1) | 9 | 58 |
| `attached/16-tikv.yaml` | [cross-node-file-operations](#suite-2) | 2 | 13 |
| `attached/16-tikv.yaml` | [cross-node-inode-xattr](#suite-3) | 2 | 10 |
| `attached/16-tikv.yaml` | [cross-node-recheck](#suite-4) | 1 | 17 |
| `attached/16-tikv.yaml` | [tikv-cross-node](#suite-5) | 6 | 35 |
| `attached/16-tikv.yaml` | [tikv-local](#suite-6) | 2 | 6 |
| `managed/16-tikv.yaml` | [cache-members](#suite-7) | 1 | 8 |
| `managed/16-tikv.yaml` | [cache-modes](#suite-8) | 14 | 14 |
| `managed/16-tikv.yaml` | [managed-regression](#suite-9) | 22 | 32 |
| `managed/16-tikv.yaml` | [remote-only](#suite-10) | 2 | 2 |
| `managed/16-tikv.yaml` | [topology](#suite-11) | 5 | 8 |
| `managed/cache-capacity-topology.yaml` | [all](#suite-12) | 4 | 6 |
| `managed/cache-capacity-topology.yaml` | [portable](#suite-13) | 2 | 4 |
| `managed/cache-capacity-topology.yaml` | [privileged](#suite-14) | 2 | 2 |
| `managed/cache-client-lifecycle.yaml` | [all](#suite-15) | 10 | 10 |
| `managed/cache-client-lifecycle.yaml` | [baseline](#suite-16) | 4 | 4 |
| `managed/cache-client-lifecycle.yaml` | [lifecycle](#suite-17) | 2 | 2 |
| `managed/cache-client-lifecycle.yaml` | [mutation](#suite-18) | 4 | 4 |
| `managed/cache-consistency.yaml` | [cache-cross-client-all](#suite-19) | 6 | 14 |
| `managed/cache-consistency.yaml` | [cache-cross-client-p2-cache-matrix](#suite-20) | 3 | 9 |
| `managed/cache-consistency.yaml` | [cache-cross-client-regular-all](#suite-21) | 4 | 12 |
| `managed/cache-consistency.yaml` | [cache-cross-client-restart-all](#suite-22) | 2 | 2 |
| `managed/cache-consistency.yaml` | [cache-writer-reader-writeback-all](#suite-23) | 3 | 5 |
| `managed/cache-consistency.yaml` | [normal-chunk-boundaries](#suite-24) | 2 | 2 |
| `managed/cache-consistency.yaml` | [normal-covered-baseline](#suite-25) | 5 | 5 |
| `managed/cache-consistency.yaml` | [normal-generations](#suite-26) | 2 | 2 |
| `managed/cache-consistency.yaml` | [normal-remaining-publish](#suite-27) | 5 | 5 |
| `managed/cache-consistency.yaml` | [normal-serial-matrix](#suite-28) | 3 | 3 |
| `managed/cache-consistency.yaml` | [normal-size-transitions](#suite-29) | 2 | 2 |
| `managed/cache-consistency.yaml` | [normal-writeback-stale-stage](#suite-30) | 1 | 1 |
| `managed/cache-isolation.yaml` | [cache-isolation-all](#suite-31) | 13 | 13 |
| `managed/cache-isolation.yaml` | [cache-isolation-remote](#suite-32) | 6 | 6 |
| `managed/cache-isolation.yaml` | [cache-isolation-writeback](#suite-33) | 7 | 7 |
| `managed/cache-member-lifecycle.yaml` | [cache-members](#suite-34) | 1 | 8 |
| `managed/cache-observation-regression.yaml` | [all](#suite-35) | 3 | 3 |
| `managed/crash-boundaries.yaml` | [crash-boundaries-all](#suite-36) | 5 | 5 |
| `managed/crash-boundaries.yaml` | [crash-diagnostics-all](#suite-37) | 8 | 8 |
| `managed/crash-boundaries.yaml` | [crash-recovery-all](#suite-38) | 4 | 4 |
| `managed/crash-boundaries.yaml` | [fdatasync-open-no-cache](#suite-39) | 1 | 1 |
| `managed/cross-client-consistency.yaml` | [cross-client-all](#suite-40) | 6 | 21 |
| `managed/cross-client-consistency.yaml` | [cross-client-p0-scenarios](#suite-41) | 2 | 2 |
| `managed/cross-client-consistency.yaml` | [cross-client-p1-disjoint-pwrite](#suite-42) | 1 | 1 |
| `managed/cross-client-consistency.yaml` | [cross-client-p1-scenarios](#suite-43) | 3 | 3 |
| `managed/cross-client-consistency.yaml` | [cross-client-p1-sparse](#suite-44) | 1 | 1 |
| `managed/cross-client-consistency.yaml` | [cross-client-regular-all](#suite-45) | 4 | 19 |
| `managed/cross-client-consistency.yaml` | [cross-client-restart-all](#suite-46) | 2 | 2 |
| `managed/cross-client-consistency.yaml` | [writer-reader-baseline-all](#suite-47) | 3 | 18 |
| `managed/filesystem-features.yaml` | [filesystem-features-all](#suite-48) | 6 | 14 |
| `managed/inode-metadata-io.yaml` | [inode-metadata-io-20](#suite-49) | 6 | 26 |
| `managed/multi-reader-visibility.yaml` | [multi-reader](#suite-50) | 1 | 1 |
| `managed/rsync-regression.yaml` | [rsync-regression](#suite-51) | 2 | 2 |
| `managed/single-client-cache-modes.yaml` | [single-client-all](#suite-52) | 11 | 33 |
| `managed/strict-close-to-open.yaml` | [strict-cto-all](#suite-53) | 4 | 24 |
| `managed/tar-regression.yaml` | [tar-regression](#suite-54) | 1 | 1 |

## Group 明细

客户端角色与 Profile 来自 Group 声明。用 `validate --environment` 校验配置，用 `plan` 检查现场资源和挂载条件。

### attached/16-tikv.yaml

[套件 YAML](../../configs/suites/attached/16-tikv.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-1"></a>`attached-regression` | [local-basic](#group-8)<br>[local-filesystem-features](#group-9)<br>[cross-node-visibility](#group-6)<br>[cross-node-file-operations](#group-1)<br>[cross-node-filesystem-semantics](#group-2)<br>[cross-node-metadata](#group-4)<br>[cross-node-inode-metadata](#group-3)<br>[cross-node-xattr](#group-7)<br>[cross-node-recheck](#group-5) |
| <a id="suite-2"></a>`cross-node-file-operations` | [cross-node-file-operations](#group-1)<br>[cross-node-filesystem-semantics](#group-2) |
| <a id="suite-3"></a>`cross-node-inode-xattr` | [cross-node-inode-metadata](#group-3)<br>[cross-node-xattr](#group-7) |
| <a id="suite-4"></a>`cross-node-recheck` | [cross-node-recheck](#group-5) |
| <a id="suite-5"></a>`tikv-cross-node` | [cross-node-visibility](#group-6)<br>[cross-node-file-operations](#group-1)<br>[cross-node-filesystem-semantics](#group-2)<br>[cross-node-metadata](#group-4)<br>[cross-node-inode-metadata](#group-3)<br>[cross-node-xattr](#group-7) |
| <a id="suite-6"></a>`tikv-local` | [local-basic](#group-8)<br>[local-filesystem-features](#group-9) |

<a id="group-1"></a>

#### cross-node-file-operations

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） |
| --- |
| `data.sparse_seek_write` |
| `data.disjoint_pwrite` |
| `data.unlink_open_fd` |
| `meta.readdir_mutation` |
| `meta.readdir_pagination_large_dir` |
| `meta.single_dir_create_visibility` |

<a id="group-2"></a>

#### cross-node-filesystem-semantics

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.fsync_visibility` |
| `data.truncate_append_visibility` |
| `data.truncate_append_continuous_visibility` |
| `data.truncate_extend_zero_fill` |
| `io.block_size_integrity_matrix` |
| `io.random_sequential_pattern_matrix` |

<a id="group-3"></a>

#### cross-node-inode-metadata

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） |
| --- |
| `metadata.ctime_cross_client` |
| `metadata.mtime_cross_client` |
| `metadata.directory_attr_roundtrip` |
| `metadata.rename_overwrite_identity` |
| `metadata.unlink_recreate_identity` |

<a id="group-4"></a>

#### cross-node-metadata

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） |
| --- |
| `meta.batch_namespace_visibility` |
| `meta.deep_path_functionality` |
| `meta.directory_tree_rename_visibility` |
| `meta.negative_dentry_create_publish` |
| `meta.negative_dentry_rename_publish` |
| `meta.rename_overwrite_atomicity` |
| `meta.rename_recreate_old_visibility` |

<a id="group-5"></a>

#### cross-node-recheck

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） |
| --- |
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

<a id="group-6"></a>

#### cross-node-visibility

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

<a id="group-7"></a>

#### cross-node-xattr

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） |
| --- |
| `xattr.cross_client_visibility` |
| `xattr.rename_preservation` |
| `xattr.cross_directory_move_preservation` |
| `xattr.truncate_preservation` |
| `xattr.hardlink_inode_sharing` |

<a id="group-8"></a>

#### local-basic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

<a id="group-9"></a>

#### local-filesystem-features

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |

| Case（展开顺序） |
| --- |
| `xattr.lifecycle_matrix` |
| `xattr.namespace_mutation_matrix` |
| `xattr.unlink_recreate_isolation` |
| `xattr.large_value_boundary` |

### managed/16-tikv.yaml

[套件 YAML](../../configs/suites/managed/16-tikv.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-7"></a>`cache-members` | [member-lifecycle](#group-24) |
| <a id="suite-8"></a>`cache-modes` | [cache-mode-local-disk-cache-cto](#group-10)<br>[cache-mode-local-disk-cache-writeback](#group-11)<br>[cache-mode-local-stage-remote-fill-false-cto](#group-12)<br>[cache-mode-local-stage-remote-fill-true-cto](#group-13)<br>[cache-mode-no-cache](#group-14)<br>[cache-mode-remote-only-fill-false-cto](#group-15)<br>[joint-fill-write-read](#group-18)<br>[joint-lazy-fill-read](#group-19)<br>[joint-repeated-hit](#group-22)<br>[joint-direct-read](#group-17)<br>[joint-overwrite-refresh](#group-20)<br>[joint-truncate-refresh](#group-23)<br>[joint-rename-visibility](#group-21)<br>[joint-delete-recreate](#group-16) |
| <a id="suite-9"></a>`managed-regression` | [remote-cache-read](#group-26)<br>[remote-cache-overwrite](#group-25)<br>[cache-mode-local-disk-cache-cto](#group-10)<br>[cache-mode-local-disk-cache-writeback](#group-11)<br>[cache-mode-local-stage-remote-fill-false-cto](#group-12)<br>[cache-mode-local-stage-remote-fill-true-cto](#group-13)<br>[cache-mode-no-cache](#group-14)<br>[cache-mode-remote-only-fill-false-cto](#group-15)<br>[joint-fill-write-read](#group-18)<br>[joint-lazy-fill-read](#group-19)<br>[joint-repeated-hit](#group-22)<br>[joint-direct-read](#group-17)<br>[joint-overwrite-refresh](#group-20)<br>[joint-truncate-refresh](#group-23)<br>[joint-rename-visibility](#group-21)<br>[joint-delete-recreate](#group-16)<br>[member-lifecycle](#group-24)<br>[three-client](#group-31)<br>[subdir-scope](#group-30)<br>[subdir-nested](#group-29)<br>[shared-remote-1](#group-27)<br>[shared-remote-2](#group-28) |
| <a id="suite-10"></a>`remote-only` | [remote-cache-read](#group-26)<br>[remote-cache-overwrite](#group-25) |
| <a id="suite-11"></a>`topology` | [three-client](#group-31)<br>[subdir-scope](#group-30)<br>[subdir-nested](#group-29)<br>[shared-remote-1](#group-27)<br>[shared-remote-2](#group-28) |

<a id="group-10"></a>

#### cache-mode-local-disk-cache-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-cto |

| Case（展开顺序） |
| --- |
| `cache.local_disk_read` |

<a id="group-11"></a>

#### cache-mode-local-disk-cache-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback |

| Case（展开顺序） |
| --- |
| `cache.local_disk_writeback_read` |

<a id="group-12"></a>

#### cache-mode-local-stage-remote-fill-false-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-stage-remote-fill-false-cto |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-13"></a>

#### cache-mode-local-stage-remote-fill-true-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-stage-remote-fill-true-cto |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-14"></a>

#### cache-mode-no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `cache.no_cache_read` |

<a id="group-15"></a>

#### cache-mode-remote-only-fill-false-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-false-cto |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-16"></a>

#### joint-delete-recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-17"></a>

#### joint-direct-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-18"></a>

#### joint-fill-write-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-19"></a>

#### joint-lazy-fill-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-lazy |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-20"></a>

#### joint-overwrite-refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-21"></a>

#### joint-rename-visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-22"></a>

#### joint-repeated-hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-23"></a>

#### joint-truncate-refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-24"></a>

#### member-lifecycle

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

<a id="group-25"></a>

#### remote-cache-overwrite

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-only |
| `client2` | remote-only |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-26"></a>

#### remote-cache-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-only |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-27"></a>

#### shared-remote-1

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-only |
| `client2` | remote-only |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-28"></a>

#### shared-remote-2

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-only |
| `client2` | remote-only |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-29"></a>

#### subdir-nested

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.nested_mapping` |
| `mount_subdir.rename_boundary_visibility` |

<a id="group-30"></a>

#### subdir-scope

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.bidirectional_visibility` |

<a id="group-31"></a>

#### three-client

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |
| `client3` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.multi_reader_visibility` |
| `metadata.permission_change_visibility` |
| `metadata.three_client_convergence` |

### managed/cache-capacity-topology.yaml

[套件 YAML](../../configs/suites/managed/cache-capacity-topology.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-12"></a>`all` | [cache-topology-directories](#group-35)<br>[cache-topology-capacity](#group-34)<br>[cache-threshold-10pct](#group-32)<br>[cache-threshold-5pct](#group-33) |
| <a id="suite-13"></a>`portable` | [cache-topology-directories](#group-35)<br>[cache-topology-capacity](#group-34) |
| <a id="suite-14"></a>`privileged` | [cache-threshold-10pct](#group-32)<br>[cache-threshold-5pct](#group-33) |

<a id="group-32"></a>

#### cache-threshold-10pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_10pct` |

<a id="group-33"></a>

#### cache-threshold-5pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_5pct` |

<a id="group-34"></a>

#### cache-topology-capacity

| Case（展开顺序） |
| --- |
| `cache_node.multi_dir_size_ratio_initialization` |
| `cache_node.capacity_ratio_configuration` |

<a id="group-35"></a>

#### cache-topology-directories

| Case（展开顺序） |
| --- |
| `cache_node.multi_cache_dirs_initialization` |
| `cache_node.multi_dir_independent_status` |

### managed/cache-client-lifecycle.yaml

[套件 YAML](../../configs/suites/managed/cache-client-lifecycle.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-15"></a>`all` | [joint-fill-write-read](#group-38)<br>[joint-lazy-fill-read](#group-39)<br>[joint-repeated-hit](#group-43)<br>[joint-direct-read](#group-37)<br>[joint-remount-persistence](#group-41)<br>[joint-writeback-flush](#group-45)<br>[joint-overwrite-refresh](#group-40)<br>[joint-truncate-refresh](#group-44)<br>[joint-rename-visibility](#group-42)<br>[joint-delete-recreate](#group-36) |
| <a id="suite-16"></a>`baseline` | [joint-fill-write-read](#group-38)<br>[joint-lazy-fill-read](#group-39)<br>[joint-repeated-hit](#group-43)<br>[joint-direct-read](#group-37) |
| <a id="suite-17"></a>`lifecycle` | [joint-remount-persistence](#group-41)<br>[joint-writeback-flush](#group-45) |
| <a id="suite-18"></a>`mutation` | [joint-overwrite-refresh](#group-40)<br>[joint-truncate-refresh](#group-44)<br>[joint-rename-visibility](#group-42)<br>[joint-delete-recreate](#group-36) |

<a id="group-36"></a>

#### joint-delete-recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-37"></a>

#### joint-direct-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-38"></a>

#### joint-fill-write-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-39"></a>

#### joint-lazy-fill-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-lazy |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-40"></a>

#### joint-overwrite-refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-41"></a>

#### joint-remount-persistence

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_remount_persistence` |

<a id="group-42"></a>

#### joint-rename-visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-43"></a>

#### joint-repeated-hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-44"></a>

#### joint-truncate-refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-fill |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-45"></a>

#### joint-writeback-flush

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | joint-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flush` |

### managed/cache-consistency.yaml

[套件 YAML](../../configs/suites/managed/cache-consistency.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-19"></a>`cache-cross-client-all` | [writer-reader-local-read-on](#group-66)<br>[writer-reader-remote-reader](#group-70)<br>[writer-reader-remote-shared](#group-71)<br>[writer-reader-writeback](#group-72)<br>[writer-reader-writeback-restart-recovery](#group-74)<br>[writer-reader-writeback-remote-persistence](#group-73) |
| <a id="suite-20"></a>`cache-cross-client-p2-cache-matrix` | [writer-reader-p2-local-read](#group-67)<br>[writer-reader-p2-remote-shared](#group-68)<br>[writer-reader-p2-writeback](#group-69) |
| <a id="suite-21"></a>`cache-cross-client-regular-all` | [writer-reader-local-read-on](#group-66)<br>[writer-reader-remote-reader](#group-70)<br>[writer-reader-remote-shared](#group-71)<br>[writer-reader-writeback](#group-72) |
| <a id="suite-22"></a>`cache-cross-client-restart-all` | [writer-reader-writeback-restart-recovery](#group-74)<br>[writer-reader-writeback-remote-persistence](#group-73) |
| <a id="suite-23"></a>`cache-writer-reader-writeback-all` | [writer-reader-writeback](#group-72)<br>[writer-reader-writeback-restart-recovery](#group-74)<br>[writer-reader-writeback-remote-persistence](#group-73) |
| <a id="suite-24"></a>`normal-chunk-boundaries` | [normal-writeback-chunk-boundary](#group-55)<br>[normal-readcache-chunk-boundary](#group-50) |
| <a id="suite-25"></a>`normal-covered-baseline` | [normal-writeback-fsync](#group-56)<br>[normal-remote-invalidation](#group-51)<br>[normal-remote-tree-rename](#group-54)<br>[normal-writeback-rename-replace](#group-61)<br>[normal-local-read-invalidation](#group-47) |
| <a id="suite-26"></a>`normal-generations` | [normal-writeback-generations](#group-57)<br>[normal-layered-generations](#group-46) |
| <a id="suite-27"></a>`normal-remaining-publish` | [normal-writeback-rename-publish](#group-60)<br>[normal-writeback-rename-held-fd](#group-59)<br>[normal-writeback-recreate-inode](#group-58)<br>[normal-writeback-two-writer](#group-65)<br>[normal-remote-metadata-matrix](#group-52) |
| <a id="suite-28"></a>`normal-serial-matrix` | [normal-writeback-serial-matrix](#group-62)<br>[normal-remote-serial-matrix](#group-53)<br>[normal-local-read-serial-matrix](#group-48) |
| <a id="suite-29"></a>`normal-size-transitions` | [normal-no-cache-size-transitions](#group-49)<br>[normal-writeback-size-transitions](#group-63) |
| <a id="suite-30"></a>`normal-writeback-stale-stage` | [normal-writeback-stale-stage](#group-64) |

<a id="group-46"></a>

#### normal-layered-generations

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-layered-local-remote-cto |
| `client2` | cache-mode-layered-local-remote-cto |
| `client3` | cache-mode-layered-local-remote-cto |

| Case（展开顺序） |
| --- |
| `data.generation_invalidation_matrix` |

<a id="group-47"></a>

#### normal-local-read-invalidation

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |

<a id="group-48"></a>

#### normal-local-read-serial-matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.serial_strict_matrix` |

<a id="group-49"></a>

#### normal-no-cache-size-transitions

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.size_transition_matrix` |

<a id="group-50"></a>

#### normal-readcache-chunk-boundary

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client3` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.chunk_cache_matrix` |

<a id="group-51"></a>

#### normal-remote-invalidation

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-52"></a>

#### normal-remote-metadata-matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-53"></a>

#### normal-remote-serial-matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.serial_strict_matrix` |

<a id="group-54"></a>

#### normal-remote-tree-rename

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

<a id="group-55"></a>

#### normal-writeback-chunk-boundary

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client3` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.chunk_cache_matrix` |

<a id="group-56"></a>

#### normal-writeback-fsync

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.fsync_visibility` |

<a id="group-57"></a>

#### normal-writeback-generations

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client3` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.generation_invalidation_matrix` |

<a id="group-58"></a>

#### normal-writeback-recreate-inode

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client3` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.writeback_recreate_inode` |

<a id="group-59"></a>

#### normal-writeback-rename-held-fd

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client3` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.writeback_rename_held_fd` |

<a id="group-60"></a>

#### normal-writeback-rename-publish

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.writeback_rename_publish` |

<a id="group-61"></a>

#### normal-writeback-rename-replace

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `meta.rename_overwrite_atomicity` |

<a id="group-62"></a>

#### normal-writeback-serial-matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.serial_strict_matrix` |

<a id="group-63"></a>

#### normal-writeback-size-transitions

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.size_transition_matrix` |

<a id="group-64"></a>

#### normal-writeback-stale-stage

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback |
| `client2` | cache-mode-local-disk-cache-writeback |
| `client3` | cache-mode-local-disk-cache-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_stale_stage_no_replay` |

<a id="group-65"></a>

#### normal-writeback-two-writer

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client3` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-66"></a>

#### writer-reader-local-read-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.unlink_recreate_visibility` |
| `data.close_to_open_visibility` |
| `meta.rename_overwrite_atomicity` |

<a id="group-67"></a>

#### writer-reader-p2-local-read

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.sparse_seek_write` |
| `data.disjoint_pwrite` |
| `meta.readdir_mutation` |

<a id="group-68"></a>

#### writer-reader-p2-remote-shared

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.sparse_seek_write` |
| `data.disjoint_pwrite` |
| `meta.readdir_mutation` |

<a id="group-69"></a>

#### writer-reader-p2-writeback

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.sparse_seek_write` |
| `data.disjoint_pwrite` |
| `meta.readdir_mutation` |

<a id="group-70"></a>

#### writer-reader-remote-reader

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.remote_cache_overwrite_visibility` |
| `data.unlink_recreate_visibility` |

<a id="group-71"></a>

#### writer-reader-remote-shared

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |
| `data.close_to_open_visibility` |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-72"></a>

#### writer-reader-writeback

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `meta.rename_overwrite_atomicity` |
| `data.fsync_visibility` |
| `data.close_to_open_visibility` |

<a id="group-73"></a>

#### writer-reader-writeback-remote-persistence

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.writeback_remote_persistence` |

<a id="group-74"></a>

#### writer-reader-writeback-restart-recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback |
| `client2` | cache-mode-local-disk-cache-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

### managed/cache-isolation.yaml

[套件 YAML](../../configs/suites/managed/cache-isolation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-31"></a>`cache-isolation-all` | [cache-isolation-wb-baseline](#group-82)<br>[cache-isolation-wb-fuse](#group-85)<br>[cache-isolation-wb-vfs](#group-87)<br>[cache-isolation-wb-both](#group-83)<br>[cache-isolation-wb-attr](#group-81)<br>[cache-isolation-wb-entry](#group-84)<br>[cache-isolation-wb-readdir](#group-86)<br>[cache-isolation-remote-baseline](#group-75)<br>[cache-isolation-remote-fuse](#group-77)<br>[cache-isolation-remote-vfs](#group-80)<br>[cache-isolation-remote-both](#group-76)<br>[cache-isolation-remote-fuse-inode](#group-79)<br>[cache-isolation-remote-fuse-dentry](#group-78) |
| <a id="suite-32"></a>`cache-isolation-remote` | [cache-isolation-remote-baseline](#group-75)<br>[cache-isolation-remote-fuse](#group-77)<br>[cache-isolation-remote-vfs](#group-80)<br>[cache-isolation-remote-both](#group-76)<br>[cache-isolation-remote-fuse-inode](#group-79)<br>[cache-isolation-remote-fuse-dentry](#group-78) |
| <a id="suite-33"></a>`cache-isolation-writeback` | [cache-isolation-wb-baseline](#group-82)<br>[cache-isolation-wb-fuse](#group-85)<br>[cache-isolation-wb-vfs](#group-87)<br>[cache-isolation-wb-both](#group-83)<br>[cache-isolation-wb-attr](#group-81)<br>[cache-isolation-wb-entry](#group-84)<br>[cache-isolation-wb-readdir](#group-86) |

<a id="group-75"></a>

#### cache-isolation-remote-baseline

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-baseline |
| `client2` | remote-baseline |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-76"></a>

#### cache-isolation-remote-both

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-baseline |
| `client2` | remote-both |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-77"></a>

#### cache-isolation-remote-fuse

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-baseline |
| `client2` | remote-fuse |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-78"></a>

#### cache-isolation-remote-fuse-dentry

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-baseline |
| `client2` | split-remote-fuse-dentry |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-79"></a>

#### cache-isolation-remote-fuse-inode

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-baseline |
| `client2` | split-remote-fuse-inode |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-80"></a>

#### cache-isolation-remote-vfs

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-baseline |
| `client2` | remote-vfs |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-81"></a>

#### cache-isolation-wb-attr

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | wb-baseline |
| `client2` | split-wb-attr |
| `client3` | wb-baseline |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-82"></a>

#### cache-isolation-wb-baseline

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | wb-baseline |
| `client2` | wb-baseline |
| `client3` | wb-baseline |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-83"></a>

#### cache-isolation-wb-both

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | wb-baseline |
| `client2` | wb-both |
| `client3` | wb-baseline |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-84"></a>

#### cache-isolation-wb-entry

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | wb-baseline |
| `client2` | split-wb-entry |
| `client3` | wb-baseline |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-85"></a>

#### cache-isolation-wb-fuse

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | wb-baseline |
| `client2` | wb-fuse |
| `client3` | wb-baseline |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-86"></a>

#### cache-isolation-wb-readdir

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | wb-baseline |
| `client2` | split-wb-readdir |
| `client3` | wb-baseline |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

<a id="group-87"></a>

#### cache-isolation-wb-vfs

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | wb-baseline |
| `client2` | wb-vfs |
| `client3` | wb-baseline |

| Case（展开顺序） |
| --- |
| `data.two_writer_truncate_append` |

### managed/cache-member-lifecycle.yaml

[套件 YAML](../../configs/suites/managed/cache-member-lifecycle.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-34"></a>`cache-members` | [member-lifecycle](#group-88) |

<a id="group-88"></a>

#### member-lifecycle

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

### managed/cache-observation-regression.yaml

[套件 YAML](../../configs/suites/managed/cache-observation-regression.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-35"></a>`all` | [stale-stage](#group-91)<br>[restart-recovery](#group-90)<br>[remote-metadata](#group-89) |

<a id="group-89"></a>

#### remote-metadata

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | metadata-reader-writer |
| `client2` | metadata-reader-writer |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-90"></a>

#### restart-recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | queued-writer |
| `client2` | cache-mode-local-disk-cache-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-91"></a>

#### stale-stage

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | limited-writer |
| `client2` | cache-mode-local-disk-cache-writeback |
| `client3` | cache-mode-local-disk-cache-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_stale_stage_no_replay` |

### managed/crash-boundaries.yaml

[套件 YAML](../../configs/suites/managed/crash-boundaries.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-36"></a>`crash-boundaries-all` | [crash-fdatasync-open-no-cache](#group-96)<br>[crash-recovery-no-cache](#group-102)<br>[crash-recovery-local-read](#group-101)<br>[crash-recovery-remote-shared](#group-103)<br>[crash-recovery-writeback](#group-104) |
| <a id="suite-37"></a>`crash-diagnostics-all` | [crash-close-only-no-cache](#group-93)<br>[crash-close-only-local-read](#group-92)<br>[crash-close-only-remote-shared](#group-94)<br>[crash-close-only-writeback](#group-95)<br>[crash-open-unsynced-no-cache](#group-98)<br>[crash-open-unsynced-local-read](#group-97)<br>[crash-open-unsynced-remote-shared](#group-99)<br>[crash-open-unsynced-writeback](#group-100) |
| <a id="suite-38"></a>`crash-recovery-all` | [crash-recovery-no-cache](#group-102)<br>[crash-recovery-local-read](#group-101)<br>[crash-recovery-remote-shared](#group-103)<br>[crash-recovery-writeback](#group-104) |
| <a id="suite-39"></a>`fdatasync-open-no-cache` | [crash-fdatasync-open-no-cache](#group-96) |

<a id="group-92"></a>

#### crash-close-only-local-read

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-93"></a>

#### crash-close-only-no-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-94"></a>

#### crash-close-only-remote-shared

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-95"></a>

#### crash-close-only-writeback

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-96"></a>

#### crash-fdatasync-open-no-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fdatasync_open_crash_recovery` |

<a id="group-97"></a>

#### crash-open-unsynced-local-read

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-98"></a>

#### crash-open-unsynced-no-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-99"></a>

#### crash-open-unsynced-remote-shared

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-100"></a>

#### crash-open-unsynced-writeback

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-101"></a>

#### crash-recovery-local-read

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-102"></a>

#### crash-recovery-no-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-103"></a>

#### crash-recovery-remote-shared

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-104"></a>

#### crash-recovery-writeback

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

### managed/cross-client-consistency.yaml

[套件 YAML](../../configs/suites/managed/cross-client-consistency.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-40"></a>`cross-client-all` | [writer-reader-baseline](#group-105)<br>[writer-reader-baseline-chunk-boundary](#group-106)<br>[writer-reader-baseline-remount](#group-111)<br>[writer-reader-vfs-dentry-off](#group-114)<br>[writer-reader-vfs-inode-off](#group-115)<br>[writer-reader-fuse-off](#group-113) |
| <a id="suite-41"></a>`cross-client-p0-scenarios` | [writer-reader-baseline-open-fd](#group-109)<br>[writer-reader-baseline-large-dir](#group-108) |
| <a id="suite-42"></a>`cross-client-p1-disjoint-pwrite` | [writer-reader-baseline-disjoint-pwrite](#group-107) |
| <a id="suite-43"></a>`cross-client-p1-scenarios` | [writer-reader-baseline-sparse](#group-112)<br>[writer-reader-baseline-disjoint-pwrite](#group-107)<br>[writer-reader-baseline-readdir-mutation](#group-110) |
| <a id="suite-44"></a>`cross-client-p1-sparse` | [writer-reader-baseline-sparse](#group-112) |
| <a id="suite-45"></a>`cross-client-regular-all` | [writer-reader-baseline](#group-105)<br>[writer-reader-vfs-dentry-off](#group-114)<br>[writer-reader-vfs-inode-off](#group-115)<br>[writer-reader-fuse-off](#group-113) |
| <a id="suite-46"></a>`cross-client-restart-all` | [writer-reader-baseline-chunk-boundary](#group-106)<br>[writer-reader-baseline-remount](#group-111) |
| <a id="suite-47"></a>`writer-reader-baseline-all` | [writer-reader-baseline](#group-105)<br>[writer-reader-baseline-chunk-boundary](#group-106)<br>[writer-reader-baseline-remount](#group-111) |

<a id="group-105"></a>

#### writer-reader-baseline

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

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

<a id="group-106"></a>

#### writer-reader-baseline-chunk-boundary

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.chunk_boundary_partial_overwrite` |

<a id="group-107"></a>

#### writer-reader-baseline-disjoint-pwrite

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.disjoint_pwrite` |

<a id="group-108"></a>

#### writer-reader-baseline-large-dir

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `meta.readdir_pagination_large_dir` |

<a id="group-109"></a>

#### writer-reader-baseline-open-fd

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.unlink_open_fd` |

<a id="group-110"></a>

#### writer-reader-baseline-readdir-mutation

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `meta.readdir_mutation` |

<a id="group-111"></a>

#### writer-reader-baseline-remount

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.remount_persistence` |

<a id="group-112"></a>

#### writer-reader-baseline-sparse

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.sparse_seek_write` |

<a id="group-113"></a>

#### writer-reader-fuse-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | metadata-cache-fuse-attr-entry-ttl-zero-readdir-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-114"></a>

#### writer-reader-vfs-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | metadata-cache-vfs-dentry-ttl-zero |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-115"></a>

#### writer-reader-vfs-inode-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | metadata-cache-vfs-inode-attr-ttl-zero |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

### managed/filesystem-features.yaml

[套件 YAML](../../configs/suites/managed/filesystem-features.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-48"></a>`filesystem-features-all` | [subdir-scope](#group-119)<br>[subdir-nested](#group-118)<br>[quota-control](#group-117)<br>[dirstat-control](#group-116)<br>[warmup-control](#group-121)<br>[trash-control](#group-120) |

<a id="group-116"></a>

#### dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `dirstat.basic_delta_matrix` |
| `dirstat.rename_accounting` |
| `dirstat.recursive_reconcile` |

<a id="group-117"></a>

#### quota-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `quota.fs_capacity_boundary` |
| `quota.fs_inode_boundary` |
| `quota.subdir_capacity_inode_matrix` |
| `quota.mutation_reclaim_matrix` |
| `quota.cross_directory_move_accounting` |

<a id="group-118"></a>

#### subdir-nested

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.nested_mapping` |
| `mount_subdir.rename_boundary_visibility` |

<a id="group-119"></a>

#### subdir-scope

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.bidirectional_visibility` |
| `mount_subdir.remount_persistence` |

<a id="group-120"></a>

#### trash-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `trash.delete_restore_integrity` |

<a id="group-121"></a>

#### warmup-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `warmup.directory_filelist_matrix` |

### managed/inode-metadata-io.yaml

[套件 YAML](../../configs/suites/managed/inode-metadata-io.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-49"></a>`inode-metadata-io-20` | [inode-data-io](#group-123)<br>[inode-metadata](#group-124)<br>[inode-xattr](#group-125)<br>[cross-client-core](#group-122)<br>[xattr-local](#group-127)<br>[xattr-cross-client](#group-126) |

<a id="group-122"></a>

#### cross-client-core

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.cross_client_manifest_10k` |
| `data.hardlink_inode_coherence` |
| `data.symlink_semantics` |

<a id="group-123"></a>

#### inode-data-io

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.write_during_read_consistency` |
| `data.rename_open_fd_persistence` |
| `data.truncate_open_fd_visibility` |
| `data.hardlink_open_fd_lifecycle` |
| `io.block_size_integrity_matrix` |
| `io.random_sequential_pattern_matrix` |

<a id="group-124"></a>

#### inode-metadata

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |
| `client3` | cache-mode-no-cache-stage-off |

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

<a id="group-125"></a>

#### inode-xattr

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `xattr.rename_preservation` |
| `xattr.cross_directory_move_preservation` |
| `xattr.truncate_preservation` |
| `xattr.hardlink_inode_sharing` |

<a id="group-126"></a>

#### xattr-cross-client

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `xattr.cross_client_visibility` |

<a id="group-127"></a>

#### xattr-local

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `xattr.lifecycle_matrix` |
| `xattr.namespace_mutation_matrix` |
| `xattr.unlink_recreate_isolation` |
| `xattr.large_value_boundary` |

### managed/multi-reader-visibility.yaml

[套件 YAML](../../configs/suites/managed/multi-reader-visibility.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-50"></a>`multi-reader` | [multi-reader-visibility](#group-128) |

<a id="group-128"></a>

#### multi-reader-visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |
| `client3` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.multi_reader_visibility` |

### managed/rsync-regression.yaml

[套件 YAML](../../configs/suites/managed/rsync-regression.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-51"></a>`rsync-regression` | [rsync-incremental](#group-129)<br>[rsync-small-file-dataset](#group-130) |

<a id="group-129"></a>

#### rsync-incremental

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.rsync_incremental` |

<a id="group-130"></a>

#### rsync-small-file-dataset

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.rsync_small_file_dataset` |

### managed/single-client-cache-modes.yaml

[套件 YAML](../../configs/suites/managed/single-client-cache-modes.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-52"></a>`single-client-all` | [cache-mode-no-cache](#group-137)<br>[cache-mode-local-disk-cache-cto](#group-131)<br>[cache-mode-local-disk-cache-writeback](#group-132)<br>[cache-mode-local-stage-remote-fill-false-cto](#group-133)<br>[cache-mode-local-stage-remote-fill-false-writeback](#group-134)<br>[cache-mode-local-stage-remote-fill-true-cto](#group-135)<br>[cache-mode-local-stage-remote-fill-true-writeback](#group-136)<br>[cache-mode-remote-only-fill-false-cto](#group-138)<br>[cache-mode-remote-only-fill-false-writeback](#group-139)<br>[cache-mode-remote-only-fill-true-cto](#group-140)<br>[cache-mode-remote-only-fill-true-writeback](#group-141) |

<a id="group-131"></a>

#### cache-mode-local-disk-cache-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-cto |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_read` |

<a id="group-132"></a>

#### cache-mode-local-disk-cache-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_writeback_read` |

<a id="group-133"></a>

#### cache-mode-local-stage-remote-fill-false-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-stage-remote-fill-false-cto |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-134"></a>

#### cache-mode-local-stage-remote-fill-false-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-stage-remote-fill-false-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_writeback_read` |

<a id="group-135"></a>

#### cache-mode-local-stage-remote-fill-true-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-stage-remote-fill-true-cto |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-136"></a>

#### cache-mode-local-stage-remote-fill-true-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-stage-remote-fill-true-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_writeback_read` |

<a id="group-137"></a>

#### cache-mode-no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.no_cache_read` |

<a id="group-138"></a>

#### cache-mode-remote-only-fill-false-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-false-cto |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read_fill_false` |

<a id="group-139"></a>

#### cache-mode-remote-only-fill-false-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-false-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

<a id="group-140"></a>

#### cache-mode-remote-only-fill-true-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read` |

<a id="group-141"></a>

#### cache-mode-remote-only-fill-true-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

### managed/strict-close-to-open.yaml

[套件 YAML](../../configs/suites/managed/strict-close-to-open.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-53"></a>`strict-cto-all` | [strict-cto-no-cache](#group-143)<br>[strict-cto-local-read](#group-142)<br>[strict-cto-remote-shared](#group-144)<br>[strict-cto-writeback](#group-145) |

<a id="group-142"></a>

#### strict-cto-local-read

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-on-stage-off-cto |
| `client2` | cache-mode-local-disk-cache-on-stage-off-cto |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |

<a id="group-143"></a>

#### strict-cto-no-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache |
| `client2` | cache-mode-no-cache |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |

<a id="group-144"></a>

#### strict-cto-remote-shared

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-remote-only-fill-true-cto |
| `client2` | cache-mode-remote-only-fill-true-cto |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |

<a id="group-145"></a>

#### strict-cto-writeback

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-local-disk-cache-writeback-default-suffix |
| `client2` | cache-mode-local-disk-cache-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |

### managed/tar-regression.yaml

[套件 YAML](../../configs/suites/managed/tar-regression.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-54"></a>`tar-regression` | [tar-backup-restore](#group-146) |

<a id="group-146"></a>

#### tar-backup-restore

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cache-mode-no-cache-stage-off |
| `client2` | cache-mode-no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.tar_backup_restore` |

## Case 覆盖索引

| Case | 正式 Group 是否选用 | Group |
| --- | --- | --- |
| `cache.joint_remote_delete_recreate` | 已选择 | [managed/16-tikv.yaml/joint-delete-recreate](#group-16)<br>[managed/cache-client-lifecycle.yaml/joint-delete-recreate](#group-36) |
| `cache.joint_remote_direct_read` | 已选择 | [managed/16-tikv.yaml/joint-direct-read](#group-17)<br>[managed/cache-client-lifecycle.yaml/joint-direct-read](#group-37) |
| `cache.joint_remote_fill_write_read` | 已选择 | [managed/16-tikv.yaml/joint-fill-write-read](#group-18)<br>[managed/cache-client-lifecycle.yaml/joint-fill-write-read](#group-38) |
| `cache.joint_remote_lazy_fill_read` | 已选择 | [managed/16-tikv.yaml/joint-lazy-fill-read](#group-19)<br>[managed/cache-client-lifecycle.yaml/joint-lazy-fill-read](#group-39) |
| `cache.joint_remote_overwrite_refresh` | 已选择 | [managed/16-tikv.yaml/joint-overwrite-refresh](#group-20)<br>[managed/cache-client-lifecycle.yaml/joint-overwrite-refresh](#group-40) |
| `cache.joint_remote_remount_persistence` | 已选择 | [managed/cache-client-lifecycle.yaml/joint-remount-persistence](#group-41) |
| `cache.joint_remote_rename_visibility` | 已选择 | [managed/16-tikv.yaml/joint-rename-visibility](#group-21)<br>[managed/cache-client-lifecycle.yaml/joint-rename-visibility](#group-42) |
| `cache.joint_remote_repeated_hit` | 已选择 | [managed/16-tikv.yaml/joint-repeated-hit](#group-22)<br>[managed/cache-client-lifecycle.yaml/joint-repeated-hit](#group-43) |
| `cache.joint_remote_truncate_refresh` | 已选择 | [managed/16-tikv.yaml/joint-truncate-refresh](#group-23)<br>[managed/cache-client-lifecycle.yaml/joint-truncate-refresh](#group-44) |
| `cache.joint_remote_writeback_flush` | 已选择 | [managed/cache-client-lifecycle.yaml/joint-writeback-flush](#group-45) |
| `cache.local_disk_read` | 已选择 | [managed/16-tikv.yaml/cache-mode-local-disk-cache-cto](#group-10)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-disk-cache-cto](#group-131) |
| `cache.local_disk_writeback_read` | 已选择 | [managed/16-tikv.yaml/cache-mode-local-disk-cache-writeback](#group-11)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-disk-cache-writeback](#group-132) |
| `cache.local_stage_remote_fill_false_cto_read` | 已选择 | [managed/16-tikv.yaml/cache-mode-local-stage-remote-fill-false-cto](#group-12)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-false-cto](#group-133) |
| `cache.local_stage_remote_fill_false_writeback_read` | 已选择 | [managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-false-writeback](#group-134) |
| `cache.local_stage_remote_fill_true_cto_read` | 已选择 | [managed/16-tikv.yaml/cache-mode-local-stage-remote-fill-true-cto](#group-13)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-true-cto](#group-135) |
| `cache.local_stage_remote_fill_true_writeback_read` | 已选择 | [managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-true-writeback](#group-136) |
| `cache.member_outage_overwrite_visibility` | 未选择 |  |
| `cache.member_outage_read` | 未选择 |  |
| `cache.no_cache_read` | 已选择 | [managed/16-tikv.yaml/cache-mode-no-cache](#group-14)<br>[managed/single-client-cache-modes.yaml/cache-mode-no-cache](#group-137) |
| `cache.remote_read` | 已选择 | [managed/16-tikv.yaml/remote-cache-read](#group-26)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-true-cto](#group-140) |
| `cache.remote_read_fill_false` | 已选择 | [managed/16-tikv.yaml/cache-mode-remote-only-fill-false-cto](#group-15)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-false-cto](#group-138) |
| `cache.remote_writeback_read` | 已选择 | [managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-false-writeback](#group-139)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-true-writeback](#group-141) |
| `cache_node.capacity_ratio_configuration` | 已选择 | [managed/cache-capacity-topology.yaml/cache-topology-capacity](#group-34) |
| `cache_node.free_space_threshold_10pct` | 已选择 | [managed/cache-capacity-topology.yaml/cache-threshold-10pct](#group-32) |
| `cache_node.free_space_threshold_5pct` | 已选择 | [managed/cache-capacity-topology.yaml/cache-threshold-5pct](#group-33) |
| `cache_node.member_delete` | 已选择 | [managed/16-tikv.yaml/member-lifecycle](#group-24)<br>[managed/cache-member-lifecycle.yaml/member-lifecycle](#group-88) |
| `cache_node.member_leave` | 已选择 | [managed/16-tikv.yaml/member-lifecycle](#group-24)<br>[managed/cache-member-lifecycle.yaml/member-lifecycle](#group-88) |
| `cache_node.member_list` | 已选择 | [managed/16-tikv.yaml/member-lifecycle](#group-24)<br>[managed/cache-member-lifecycle.yaml/member-lifecycle](#group-88) |
| `cache_node.member_unlock` | 已选择 | [managed/16-tikv.yaml/member-lifecycle](#group-24)<br>[managed/cache-member-lifecycle.yaml/member-lifecycle](#group-88) |
| `cache_node.member_weight` | 已选择 | [managed/16-tikv.yaml/member-lifecycle](#group-24)<br>[managed/cache-member-lifecycle.yaml/member-lifecycle](#group-88) |
| `cache_node.multi_cache_dirs_initialization` | 已选择 | [managed/cache-capacity-topology.yaml/cache-topology-directories](#group-35) |
| `cache_node.multi_dir_independent_status` | 已选择 | [managed/cache-capacity-topology.yaml/cache-topology-directories](#group-35) |
| `cache_node.multi_dir_size_ratio_initialization` | 已选择 | [managed/cache-capacity-topology.yaml/cache-topology-capacity](#group-34) |
| `cache_node.sigkill_restart` | 已选择 | [managed/16-tikv.yaml/member-lifecycle](#group-24)<br>[managed/cache-member-lifecycle.yaml/member-lifecycle](#group-88) |
| `cache_node.sigterm_restart` | 已选择 | [managed/16-tikv.yaml/member-lifecycle](#group-24)<br>[managed/cache-member-lifecycle.yaml/member-lifecycle](#group-88) |
| `cache_node.start_conf` | 已选择 | [managed/16-tikv.yaml/member-lifecycle](#group-24)<br>[managed/cache-member-lifecycle.yaml/member-lifecycle](#group-88) |
| `data.append_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-visibility](#group-6)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `data.chunk_boundary_partial_overwrite` | 已选择 | [managed/cross-client-consistency.yaml/writer-reader-baseline-chunk-boundary](#group-106) |
| `data.chunk_cache_matrix` | 已选择 | [managed/cache-consistency.yaml/normal-readcache-chunk-boundary](#group-50)<br>[managed/cache-consistency.yaml/normal-writeback-chunk-boundary](#group-55) |
| `data.close_only_crash_diagnostic` | 已选择 | [managed/crash-boundaries.yaml/crash-close-only-local-read](#group-92)<br>[managed/crash-boundaries.yaml/crash-close-only-no-cache](#group-93)<br>[managed/crash-boundaries.yaml/crash-close-only-remote-shared](#group-94)<br>[managed/crash-boundaries.yaml/crash-close-only-writeback](#group-95) |
| `data.close_to_open_append_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/strict-close-to-open.yaml/strict-cto-local-read](#group-142)<br>[managed/strict-close-to-open.yaml/strict-cto-no-cache](#group-143)<br>[managed/strict-close-to-open.yaml/strict-cto-remote-shared](#group-144)<br>[managed/strict-close-to-open.yaml/strict-cto-writeback](#group-145) |
| `data.close_to_open_chunk_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/strict-close-to-open.yaml/strict-cto-local-read](#group-142)<br>[managed/strict-close-to-open.yaml/strict-cto-no-cache](#group-143)<br>[managed/strict-close-to-open.yaml/strict-cto-remote-shared](#group-144)<br>[managed/strict-close-to-open.yaml/strict-cto-writeback](#group-145) |
| `data.close_to_open_extend_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/strict-close-to-open.yaml/strict-cto-local-read](#group-142)<br>[managed/strict-close-to-open.yaml/strict-cto-no-cache](#group-143)<br>[managed/strict-close-to-open.yaml/strict-cto-remote-shared](#group-144)<br>[managed/strict-close-to-open.yaml/strict-cto-writeback](#group-145) |
| `data.close_to_open_overwrite_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/strict-close-to-open.yaml/strict-cto-local-read](#group-142)<br>[managed/strict-close-to-open.yaml/strict-cto-no-cache](#group-143)<br>[managed/strict-close-to-open.yaml/strict-cto-remote-shared](#group-144)<br>[managed/strict-close-to-open.yaml/strict-cto-writeback](#group-145) |
| `data.close_to_open_shrink_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/strict-close-to-open.yaml/strict-cto-local-read](#group-142)<br>[managed/strict-close-to-open.yaml/strict-cto-no-cache](#group-143)<br>[managed/strict-close-to-open.yaml/strict-cto-remote-shared](#group-144)<br>[managed/strict-close-to-open.yaml/strict-cto-writeback](#group-145) |
| `data.close_to_open_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-filesystem-semantics](#group-2)<br>[managed/cache-consistency.yaml/writer-reader-local-read-on](#group-66)<br>[managed/cache-consistency.yaml/writer-reader-remote-shared](#group-71)<br>[managed/cache-consistency.yaml/writer-reader-writeback](#group-72)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105)<br>[managed/strict-close-to-open.yaml/strict-cto-local-read](#group-142)<br>[managed/strict-close-to-open.yaml/strict-cto-no-cache](#group-143)<br>[managed/strict-close-to-open.yaml/strict-cto-remote-shared](#group-144)<br>[managed/strict-close-to-open.yaml/strict-cto-writeback](#group-145) |
| `data.disjoint_pwrite` | 已选择 | [attached/16-tikv.yaml/cross-node-file-operations](#group-1)<br>[managed/cache-consistency.yaml/writer-reader-p2-local-read](#group-67)<br>[managed/cache-consistency.yaml/writer-reader-p2-remote-shared](#group-68)<br>[managed/cache-consistency.yaml/writer-reader-p2-writeback](#group-69)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline-disjoint-pwrite](#group-107) |
| `data.fdatasync_open_crash_recovery` | 已选择 | [managed/crash-boundaries.yaml/crash-fdatasync-open-no-cache](#group-96) |
| `data.fsync_crash_recovery` | 已选择 | [managed/crash-boundaries.yaml/crash-recovery-local-read](#group-101)<br>[managed/crash-boundaries.yaml/crash-recovery-no-cache](#group-102)<br>[managed/crash-boundaries.yaml/crash-recovery-remote-shared](#group-103)<br>[managed/crash-boundaries.yaml/crash-recovery-writeback](#group-104) |
| `data.fsync_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-filesystem-semantics](#group-2)<br>[managed/cache-consistency.yaml/normal-writeback-fsync](#group-56)<br>[managed/cache-consistency.yaml/writer-reader-writeback](#group-72)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `data.generation_invalidation_matrix` | 已选择 | [managed/cache-consistency.yaml/normal-layered-generations](#group-46)<br>[managed/cache-consistency.yaml/normal-writeback-generations](#group-57) |
| `data.hardlink_inode_coherence` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/inode-metadata-io.yaml/cross-client-core](#group-122) |
| `data.hardlink_open_fd_lifecycle` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/inode-metadata-io.yaml/inode-data-io](#group-123) |
| `data.multi_reader_visibility` | 已选择 | [managed/16-tikv.yaml/three-client](#group-31)<br>[managed/multi-reader-visibility.yaml/multi-reader-visibility](#group-128) |
| `data.open_unsynced_crash_diagnostic` | 已选择 | [managed/crash-boundaries.yaml/crash-open-unsynced-local-read](#group-97)<br>[managed/crash-boundaries.yaml/crash-open-unsynced-no-cache](#group-98)<br>[managed/crash-boundaries.yaml/crash-open-unsynced-remote-shared](#group-99)<br>[managed/crash-boundaries.yaml/crash-open-unsynced-writeback](#group-100) |
| `data.overwrite` | 已选择 | [attached/16-tikv.yaml/local-basic](#group-8)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-disk-cache-cto](#group-131)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-disk-cache-writeback](#group-132)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-false-cto](#group-133)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-false-writeback](#group-134)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-true-cto](#group-135)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-true-writeback](#group-136)<br>[managed/single-client-cache-modes.yaml/cache-mode-no-cache](#group-137)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-false-cto](#group-138)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-false-writeback](#group-139)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-true-cto](#group-140)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-true-writeback](#group-141) |
| `data.overwrite_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-visibility](#group-6)<br>[managed/cache-consistency.yaml/normal-local-read-invalidation](#group-47)<br>[managed/cache-consistency.yaml/writer-reader-remote-reader](#group-70) |
| `data.remote_cache_overwrite_visibility` | 已选择 | [managed/16-tikv.yaml/remote-cache-overwrite](#group-25)<br>[managed/cache-consistency.yaml/writer-reader-remote-reader](#group-70) |
| `data.remote_shared_cache_overwrite_visibility` | 已选择 | [managed/16-tikv.yaml/shared-remote-1](#group-27)<br>[managed/cache-consistency.yaml/normal-remote-invalidation](#group-51)<br>[managed/cache-consistency.yaml/writer-reader-remote-shared](#group-71) |
| `data.remount_persistence` | 已选择 | [managed/cross-client-consistency.yaml/writer-reader-baseline-remount](#group-111) |
| `data.rename_open_fd_persistence` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/inode-metadata-io.yaml/inode-data-io](#group-123) |
| `data.serial_strict_matrix` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/cache-consistency.yaml/normal-local-read-serial-matrix](#group-48)<br>[managed/cache-consistency.yaml/normal-remote-serial-matrix](#group-53)<br>[managed/cache-consistency.yaml/normal-writeback-serial-matrix](#group-62) |
| `data.size_transition_matrix` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/cache-consistency.yaml/normal-no-cache-size-transitions](#group-49)<br>[managed/cache-consistency.yaml/normal-writeback-size-transitions](#group-63) |
| `data.sparse_seek_write` | 已选择 | [attached/16-tikv.yaml/cross-node-file-operations](#group-1)<br>[managed/cache-consistency.yaml/writer-reader-p2-local-read](#group-67)<br>[managed/cache-consistency.yaml/writer-reader-p2-remote-shared](#group-68)<br>[managed/cache-consistency.yaml/writer-reader-p2-writeback](#group-69)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline-sparse](#group-112) |
| `data.symlink_semantics` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/inode-metadata-io.yaml/cross-client-core](#group-122) |
| `data.truncate_append_continuous_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-filesystem-semantics](#group-2) |
| `data.truncate_append_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-filesystem-semantics](#group-2)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `data.truncate_extend_zero_fill` | 已选择 | [attached/16-tikv.yaml/cross-node-filesystem-semantics](#group-2)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `data.truncate_open_fd_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/inode-metadata-io.yaml/inode-data-io](#group-123) |
| `data.truncate_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-visibility](#group-6)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `data.two_writer_truncate_append` | 已选择 | [managed/cache-consistency.yaml/normal-writeback-two-writer](#group-65)<br>[managed/cache-isolation.yaml/cache-isolation-wb-attr](#group-81)<br>[managed/cache-isolation.yaml/cache-isolation-wb-baseline](#group-82)<br>[managed/cache-isolation.yaml/cache-isolation-wb-both](#group-83)<br>[managed/cache-isolation.yaml/cache-isolation-wb-entry](#group-84)<br>[managed/cache-isolation.yaml/cache-isolation-wb-fuse](#group-85)<br>[managed/cache-isolation.yaml/cache-isolation-wb-readdir](#group-86)<br>[managed/cache-isolation.yaml/cache-isolation-wb-vfs](#group-87) |
| `data.unlink_open_fd` | 已选择 | [attached/16-tikv.yaml/cross-node-file-operations](#group-1)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline-open-fd](#group-109) |
| `data.unlink_recreate_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-visibility](#group-6)<br>[managed/cache-consistency.yaml/writer-reader-local-read-on](#group-66)<br>[managed/cache-consistency.yaml/writer-reader-remote-reader](#group-70)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `data.write_during_read_consistency` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/inode-metadata-io.yaml/inode-data-io](#group-123) |
| `data.writeback_recreate_inode` | 已选择 | [managed/cache-consistency.yaml/normal-writeback-recreate-inode](#group-58) |
| `data.writeback_remote_persistence` | 已选择 | [managed/cache-consistency.yaml/writer-reader-writeback-remote-persistence](#group-73) |
| `data.writeback_rename_held_fd` | 已选择 | [managed/cache-consistency.yaml/normal-writeback-rename-held-fd](#group-59) |
| `data.writeback_rename_publish` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/cache-consistency.yaml/normal-writeback-rename-publish](#group-60) |
| `data.writeback_restart_recovery` | 已选择 | [managed/cache-consistency.yaml/writer-reader-writeback-restart-recovery](#group-74)<br>[managed/cache-observation-regression.yaml/restart-recovery](#group-90) |
| `data.writeback_stale_stage_no_replay` | 已选择 | [managed/cache-consistency.yaml/normal-writeback-stale-stage](#group-64)<br>[managed/cache-observation-regression.yaml/stale-stage](#group-91) |
| `dirstat.basic_delta_matrix` | 已选择 | [managed/filesystem-features.yaml/dirstat-control](#group-116) |
| `dirstat.recursive_reconcile` | 已选择 | [managed/filesystem-features.yaml/dirstat-control](#group-116) |
| `dirstat.rename_accounting` | 已选择 | [managed/filesystem-features.yaml/dirstat-control](#group-116) |
| `fs.smoke` | 已选择 | [attached/16-tikv.yaml/local-basic](#group-8)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-disk-cache-cto](#group-131)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-disk-cache-writeback](#group-132)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-false-cto](#group-133)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-false-writeback](#group-134)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-true-cto](#group-135)<br>[managed/single-client-cache-modes.yaml/cache-mode-local-stage-remote-fill-true-writeback](#group-136)<br>[managed/single-client-cache-modes.yaml/cache-mode-no-cache](#group-137)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-false-cto](#group-138)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-false-writeback](#group-139)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-true-cto](#group-140)<br>[managed/single-client-cache-modes.yaml/cache-mode-remote-only-fill-true-writeback](#group-141) |
| `io.block_size_integrity_matrix` | 已选择 | [attached/16-tikv.yaml/cross-node-filesystem-semantics](#group-2)<br>[managed/inode-metadata-io.yaml/inode-data-io](#group-123) |
| `io.random_sequential_pattern_matrix` | 已选择 | [attached/16-tikv.yaml/cross-node-filesystem-semantics](#group-2)<br>[managed/inode-metadata-io.yaml/inode-data-io](#group-123) |
| `meta.batch_namespace_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-metadata](#group-4)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `meta.deep_path_functionality` | 已选择 | [attached/16-tikv.yaml/cross-node-metadata](#group-4)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `meta.directory_tree_rename_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-metadata](#group-4)<br>[managed/cache-consistency.yaml/normal-remote-tree-rename](#group-54)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `meta.negative_dentry_create_publish` | 已选择 | [attached/16-tikv.yaml/cross-node-metadata](#group-4)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `meta.negative_dentry_rename_publish` | 已选择 | [attached/16-tikv.yaml/cross-node-metadata](#group-4)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105)<br>[managed/cross-client-consistency.yaml/writer-reader-fuse-off](#group-113)<br>[managed/cross-client-consistency.yaml/writer-reader-vfs-dentry-off](#group-114)<br>[managed/cross-client-consistency.yaml/writer-reader-vfs-inode-off](#group-115) |
| `meta.readdir_mutation` | 已选择 | [attached/16-tikv.yaml/cross-node-file-operations](#group-1)<br>[managed/cache-consistency.yaml/writer-reader-p2-local-read](#group-67)<br>[managed/cache-consistency.yaml/writer-reader-p2-remote-shared](#group-68)<br>[managed/cache-consistency.yaml/writer-reader-p2-writeback](#group-69)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline-readdir-mutation](#group-110) |
| `meta.readdir_pagination_large_dir` | 已选择 | [attached/16-tikv.yaml/cross-node-file-operations](#group-1)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline-large-dir](#group-108) |
| `meta.remote_cache_rename_overwrite_atomicity` | 已选择 | [managed/16-tikv.yaml/shared-remote-2](#group-28)<br>[managed/cache-consistency.yaml/writer-reader-remote-shared](#group-71) |
| `meta.remote_metadata_matrix` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/cache-consistency.yaml/normal-remote-metadata-matrix](#group-52)<br>[managed/cache-isolation.yaml/cache-isolation-remote-baseline](#group-75)<br>[managed/cache-isolation.yaml/cache-isolation-remote-both](#group-76)<br>[managed/cache-isolation.yaml/cache-isolation-remote-fuse](#group-77)<br>[managed/cache-isolation.yaml/cache-isolation-remote-fuse-dentry](#group-78)<br>[managed/cache-isolation.yaml/cache-isolation-remote-fuse-inode](#group-79)<br>[managed/cache-isolation.yaml/cache-isolation-remote-vfs](#group-80)<br>[managed/cache-observation-regression.yaml/remote-metadata](#group-89) |
| `meta.rename_overwrite_atomicity` | 已选择 | [attached/16-tikv.yaml/cross-node-metadata](#group-4)<br>[managed/cache-consistency.yaml/normal-writeback-rename-replace](#group-61)<br>[managed/cache-consistency.yaml/writer-reader-local-read-on](#group-66)<br>[managed/cache-consistency.yaml/writer-reader-writeback](#group-72)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `meta.rename_recreate_old_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-metadata](#group-4)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `meta.rename_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-visibility](#group-6)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `meta.single_dir_create_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-file-operations](#group-1)<br>[managed/cross-client-consistency.yaml/writer-reader-baseline](#group-105) |
| `metadata.cross_client_manifest_10k` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/inode-metadata-io.yaml/cross-client-core](#group-122) |
| `metadata.ctime_cross_client` | 已选择 | [attached/16-tikv.yaml/cross-node-inode-metadata](#group-3)<br>[managed/inode-metadata-io.yaml/inode-metadata](#group-124) |
| `metadata.directory_attr_roundtrip` | 已选择 | [attached/16-tikv.yaml/cross-node-inode-metadata](#group-3)<br>[managed/inode-metadata-io.yaml/inode-metadata](#group-124) |
| `metadata.mtime_cross_client` | 已选择 | [attached/16-tikv.yaml/cross-node-inode-metadata](#group-3)<br>[managed/inode-metadata-io.yaml/inode-metadata](#group-124) |
| `metadata.permission_change_visibility` | 已选择 | [managed/16-tikv.yaml/three-client](#group-31)<br>[managed/inode-metadata-io.yaml/inode-metadata](#group-124) |
| `metadata.readdir_stat_manifest_consistency` | 已选择 | [attached/16-tikv.yaml/cross-node-recheck](#group-5)<br>[managed/inode-metadata-io.yaml/inode-metadata](#group-124) |
| `metadata.rename_overwrite_identity` | 已选择 | [attached/16-tikv.yaml/cross-node-inode-metadata](#group-3)<br>[managed/inode-metadata-io.yaml/inode-metadata](#group-124) |
| `metadata.rsync_incremental` | 已选择 | [managed/rsync-regression.yaml/rsync-incremental](#group-129) |
| `metadata.rsync_small_file_dataset` | 已选择 | [managed/rsync-regression.yaml/rsync-small-file-dataset](#group-130) |
| `metadata.tar_backup_restore` | 已选择 | [managed/tar-regression.yaml/tar-backup-restore](#group-146) |
| `metadata.three_client_convergence` | 已选择 | [managed/16-tikv.yaml/three-client](#group-31)<br>[managed/inode-metadata-io.yaml/inode-metadata](#group-124) |
| `metadata.unlink_recreate_identity` | 已选择 | [attached/16-tikv.yaml/cross-node-inode-metadata](#group-3)<br>[managed/inode-metadata-io.yaml/inode-metadata](#group-124) |
| `mount_subdir.bidirectional_visibility` | 已选择 | [managed/16-tikv.yaml/subdir-scope](#group-30)<br>[managed/filesystem-features.yaml/subdir-scope](#group-119) |
| `mount_subdir.nested_mapping` | 已选择 | [managed/16-tikv.yaml/subdir-nested](#group-29)<br>[managed/filesystem-features.yaml/subdir-nested](#group-118) |
| `mount_subdir.remount_persistence` | 已选择 | [managed/filesystem-features.yaml/subdir-scope](#group-119) |
| `mount_subdir.rename_boundary_visibility` | 已选择 | [managed/16-tikv.yaml/subdir-nested](#group-29)<br>[managed/filesystem-features.yaml/subdir-nested](#group-118) |
| `quota.cross_directory_move_accounting` | 已选择 | [managed/filesystem-features.yaml/quota-control](#group-117) |
| `quota.fs_capacity_boundary` | 已选择 | [managed/filesystem-features.yaml/quota-control](#group-117) |
| `quota.fs_inode_boundary` | 已选择 | [managed/filesystem-features.yaml/quota-control](#group-117) |
| `quota.mutation_reclaim_matrix` | 已选择 | [managed/filesystem-features.yaml/quota-control](#group-117) |
| `quota.subdir_capacity_inode_matrix` | 已选择 | [managed/filesystem-features.yaml/quota-control](#group-117) |
| `trash.delete_restore_integrity` | 已选择 | [managed/filesystem-features.yaml/trash-control](#group-120) |
| `warmup.directory_filelist_matrix` | 已选择 | [managed/filesystem-features.yaml/warmup-control](#group-121) |
| `xattr.cross_client_visibility` | 已选择 | [attached/16-tikv.yaml/cross-node-xattr](#group-7)<br>[managed/inode-metadata-io.yaml/xattr-cross-client](#group-126) |
| `xattr.cross_directory_move_preservation` | 已选择 | [attached/16-tikv.yaml/cross-node-xattr](#group-7)<br>[managed/inode-metadata-io.yaml/inode-xattr](#group-125) |
| `xattr.hardlink_inode_sharing` | 已选择 | [attached/16-tikv.yaml/cross-node-xattr](#group-7)<br>[managed/inode-metadata-io.yaml/inode-xattr](#group-125) |
| `xattr.large_value_boundary` | 已选择 | [attached/16-tikv.yaml/local-filesystem-features](#group-9)<br>[managed/inode-metadata-io.yaml/xattr-local](#group-127) |
| `xattr.lifecycle_matrix` | 已选择 | [attached/16-tikv.yaml/local-filesystem-features](#group-9)<br>[managed/inode-metadata-io.yaml/xattr-local](#group-127) |
| `xattr.namespace_mutation_matrix` | 已选择 | [attached/16-tikv.yaml/local-filesystem-features](#group-9)<br>[managed/inode-metadata-io.yaml/xattr-local](#group-127) |
| `xattr.rename_preservation` | 已选择 | [attached/16-tikv.yaml/cross-node-xattr](#group-7)<br>[managed/inode-metadata-io.yaml/inode-xattr](#group-125) |
| `xattr.truncate_preservation` | 已选择 | [attached/16-tikv.yaml/cross-node-xattr](#group-7)<br>[managed/inode-metadata-io.yaml/inode-xattr](#group-125) |
| `xattr.unlink_recreate_isolation` | 已选择 | [attached/16-tikv.yaml/local-filesystem-features](#group-9)<br>[managed/inode-metadata-io.yaml/xattr-local](#group-127) |
