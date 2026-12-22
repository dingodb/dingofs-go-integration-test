# 正式 Suite 覆盖清单

> 本清单由配置自动生成。v4 矩阵按正式参考环境筛选缓存路径。更新用 `go run ./cmd/dingofs-test-runner-suite-doc`，校验用 `go run ./cmd/dingofs-test-runner-suite-doc --check`。

查 Run 范围、资源和权限，见[入口索引](suite-index.md)。按预设查适用用例，见[客户端预设与 Case 覆盖矩阵](#客户端预设与-case-覆盖矩阵)。按测试目标选择入口，见[套件选择指南](../suite-selection.md)。按用例 ID 查所属 Group，见[Case 覆盖索引](#case-覆盖索引)。

13 份配置定义了 53 个 Suite 和 204 个 Group。按每个 Group 计一次，共 575 个用例实例，选用了 236 个不同 Case（共注册 236 个）。

全部已注册 Case 均被正式 Group 选用。

## Suite 总览

选择 Suite 名称可查看成员 Group。同一 Case 被两个 Group 选用，在该 Suite 中计为两个实例。


### attached

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `attached/filesystem.yaml` | [integration](#suite-1) | 2 | 58 |
| `attached/filesystem.yaml` | [quick](#suite-2) | 1 | 6 |
| `attached/filesystem.yaml` | [smoke](#suite-3) | 1 | 2 |

### managed/client

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `managed/client/cache.yaml` | [cache-refresh](#suite-4) | 5 | 16 |
| `managed/client/cache.yaml` | [integration](#suite-5) | 11 | 33 |
| `managed/client/cache.yaml` | [local-remote-cache](#suite-6) | 1 | 1 |
| `managed/client/consistency.yaml` | [cache-consistency](#suite-7) | 11 | 37 |
| `managed/client/consistency.yaml` | [cache-smoke](#suite-8) | 4 | 12 |
| `managed/client/consistency.yaml` | [close-to-open](#suite-9) | 4 | 28 |
| `managed/client/consistency.yaml` | [data-transitions](#suite-10) | 3 | 47 |
| `managed/client/consistency.yaml` | [integration](#suite-11) | 4 | 26 |
| `managed/client/consistency.yaml` | [metadata-cache](#suite-12) | 13 | 13 |
| `managed/client/consistency.yaml` | [metadata-single](#suite-13) | 6 | 18 |
| `managed/client/consistency.yaml` | [multi-reader](#suite-14) | 1 | 1 |
| `managed/client/consistency.yaml` | [regression](#suite-15) | 1 | 1 |
| `managed/client/consistency.yaml` | [smoke](#suite-16) | 1 | 2 |
| `managed/client/core-matrix.yaml` | [core-matrix](#suite-17) | 6 | 26 |
| `managed/client/recovery.yaml` | [diagnostics](#suite-18) | 8 | 8 |
| `managed/client/recovery.yaml` | [fault](#suite-19) | 5 | 5 |
| `managed/client/recovery.yaml` | [integration](#suite-20) | 3 | 3 |
| `managed/client/recovery.yaml` | [writeback-limited](#suite-21) | 2 | 2 |
| `managed/client/same-host.yaml` | [full](#suite-22) | 4 | 19 |
| `managed/client/same-host.yaml` | [quick](#suite-23) | 1 | 6 |
| `managed/client/same-host.yaml` | [recovery](#suite-24) | 1 | 1 |
| `managed/client/same-host.yaml` | [smoke](#suite-25) | 1 | 2 |
| `managed/client/same-host.yaml` | [standard](#suite-26) | 3 | 16 |

### managed/cluster-specific

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `managed/cluster-specific/16-tikv.yaml` | [integration](#suite-27) | 22 | 32 |
| `managed/cluster-specific/16-tikv.yaml` | [smoke](#suite-28) | 1 | 1 |

### managed/distributed-cache

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `managed/distributed-cache/capacity.yaml` | [integration](#suite-29) | 2 | 4 |
| `managed/distributed-cache/capacity.yaml` | [privileged-integration](#suite-30) | 2 | 2 |
| `managed/distributed-cache/integration.yaml` | [bounded-capacity](#suite-31) | 1 | 1 |
| `managed/distributed-cache/integration.yaml` | [fault](#suite-32) | 2 | 2 |
| `managed/distributed-cache/integration.yaml` | [integration](#suite-33) | 10 | 10 |
| `managed/distributed-cache/integration.yaml` | [isolated-clients](#suite-34) | 7 | 7 |
| `managed/distributed-cache/integration.yaml` | [node-read](#suite-35) | 1 | 1 |
| `managed/distributed-cache/integration.yaml` | [peer-cache](#suite-36) | 4 | 4 |
| `managed/distributed-cache/integration.yaml` | [remote-metadata](#suite-37) | 1 | 1 |
| `managed/distributed-cache/integration.yaml` | [smoke](#suite-38) | 4 | 4 |
| `managed/distributed-cache/integration.yaml` | [writeback-recovery](#suite-39) | 2 | 2 |
| `managed/distributed-cache/member.yaml` | [integration](#suite-40) | 1 | 8 |

### managed/filesystem

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `managed/filesystem/basic-operations.yaml` | [continuous](#suite-41) | 1 | 1 |
| `managed/filesystem/basic-operations.yaml` | [integration](#suite-42) | 3 | 26 |
| `managed/filesystem/basic-operations.yaml` | [metadata-boundaries](#suite-43) | 2 | 4 |
| `managed/filesystem/basic-operations.yaml` | [metadata-p0](#suite-44) | 2 | 9 |
| `managed/filesystem/basic-operations.yaml` | [namespace-integrity](#suite-45) | 3 | 3 |
| `managed/filesystem/basic-operations.yaml` | [namespace-parallel](#suite-46) | 1 | 7 |
| `managed/filesystem/basic-operations.yaml` | [namespace-races](#suite-47) | 1 | 2 |
| `managed/filesystem/basic-operations.yaml` | [regression](#suite-48) | 1 | 2 |
| `managed/filesystem/basic-operations.yaml` | [tools](#suite-49) | 1 | 3 |
| `managed/filesystem/management.yaml` | [accounting](#suite-50) | 1 | 3 |
| `managed/filesystem/management.yaml` | [integration](#suite-51) | 6 | 14 |
| `managed/filesystem/publication.yaml` | [integration](#suite-52) | 14 | 20 |
| `managed/filesystem/publication.yaml` | [joint-publication](#suite-53) | 5 | 13 |

## 客户端预设与 Case 覆盖矩阵

从客户端参数库读取 38 个预设。按参考环境筛选后的 Suite 任务和 Case 实际绑定的角色统计，同一预设下的 Case 按 ID 去重。这里只展示计划覆盖，执行结果和命中路径需查本次报告。

### 远程缓存组合

只统计两份远程参数库中开启暂存的基础组合。括号内为关联的 Case 数，空格表示尚未定义该预设。见[空缺组合评估](../../configs/profiles/clients/README.md#空缺组合评估)。

| 本地模式 | 写时填充 | 写回 | 共享组 | 独立组 |
| --- | --- | --- | --- | --- |
| 分层缓存 | 开 | 关 | [`local-and-remote-cache`](#preset-local-and-remote-cache)（22） | — |
| 分层缓存 | 开 | 开 | — | — |
| 分层缓存 | 关 | 关 | — | — |
| 分层缓存 | 关 | 开 | — | — |
| 仅本地暂存 | 开 | 关 | [`local-stage-shared-remote-fill-on-write`](#preset-local-stage-shared-remote-fill-on-write)（3） | [`local-stage-remote-fill-on-write`](#preset-local-stage-remote-fill-on-write)（1） |
| 仅本地暂存 | 开 | 开 | [`local-stage-shared-remote-writeback-fill-on`](#preset-local-stage-shared-remote-writeback-fill-on)（3） | — |
| 仅本地暂存 | 关 | 关 | [`local-stage-shared-remote-fill-on-read`](#preset-local-stage-shared-remote-fill-on-read)（3） | [`local-stage-remote-fill-on-read`](#preset-local-stage-remote-fill-on-read)（1） |
| 仅本地暂存 | 关 | 开 | [`local-stage-shared-remote-writeback-fill-off`](#preset-local-stage-shared-remote-writeback-fill-off)（3） | — |
| 仅远程组 | 开 | 关 | [`shared-remote-fill-on-write`](#preset-shared-remote-fill-on-write)（36） | [`remote-fill-on-write`](#preset-remote-fill-on-write)（17） |
| 仅远程组 | 开 | 开 | [`shared-remote-writeback-fill-on`](#preset-shared-remote-writeback-fill-on)（3） | [`remote-writeback`](#preset-remote-writeback)（3） |
| 仅远程组 | 关 | 关 | [`shared-remote-fill-on-read`](#preset-shared-remote-fill-on-read)（4） | [`remote-fill-on-read`](#preset-remote-fill-on-read)（6） |
| 仅远程组 | 关 | 开 | [`shared-remote-writeback-fill-off`](#preset-shared-remote-writeback-fill-off)（3） | — |

### 各预设适用的 Case

“默认”表示 YAML 未指定。选择 Suite 链接可查各批次的角色和用例。

| 客户端预设 | 存储 / 本地读 / 暂存 | 缓存组 / 填充 / 写回 | 其他显式设置 | Suite | Case 数 | Case ID |
| --- | --- | --- | --- | --- | ---: | --- |
| <a id="preset-fuse-metadata-off"></a>[`fuse-metadata-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/integration](#suite-11)<br>[managed/filesystem/publication/integration](#suite-52) | 2 | `meta.directory_publish_participant`<br>`meta.negative_dentry_rename_publish` |
| <a id="preset-local-and-remote-cache"></a>[`local-and-remote-cache`](../../configs/profiles/clients/remote-shared.yaml) | disk / 开 / 开 | shared / 开 / 关 | — | [managed/client/cache/cache-refresh](#suite-4)<br>[managed/client/cache/local-remote-cache](#suite-6)<br>[managed/client/consistency/cache-consistency](#suite-7)<br>[managed/client/consistency/data-transitions](#suite-10)<br>[managed/client/core-matrix/core-matrix](#suite-17)<br>[managed/filesystem/publication/integration](#suite-52)<br>[managed/filesystem/publication/joint-publication](#suite-53) | 22 | `cache.layered_path_isolation`<br>`cache.layered_peer_handoff`<br>`cache.layered_read`<br>`cache.refresh_layered_cycles`<br>`cache.refresh_layered_recreate`<br>`cache.refresh_layered_replace`<br>`data.alias_append_after_cut`<br>`data.chunk_cut_regrow`<br>`data.fdatasync_replace`<br>`data.fsync_visibility`<br>`data.generation_invalidation_matrix`<br>`data.held_alias_rename`<br>`data.mixed_tail_handoff`<br>`data.negative_alias_publish`<br>`data.overwrite_visibility`<br>`data.sparse_double_seam`<br>`data.sync_rename_close`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`meta.rename_visibility`<br>`meta.swap_layered`<br>`meta.warm_tree_replacement` |
| <a id="preset-local-read-cache"></a>[`local-read-cache`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 关 | — | [managed/client/cache/cache-refresh](#suite-4)<br>[managed/client/cache/integration](#suite-5)<br>[managed/client/same-host/full](#suite-22)<br>[managed/client/same-host/standard](#suite-26)<br>[managed/cluster-specific/16-tikv/integration](#suite-27)<br>[managed/filesystem/publication/joint-publication](#suite-53) | 7 | `cache.local_disk_read`<br>`cache.refresh_local_cycles`<br>`cache.refresh_local_overwrite`<br>`cache.refresh_local_recreate`<br>`data.overwrite`<br>`fs.smoke`<br>`meta.swap_local` |
| <a id="preset-local-read-cache-stage-off"></a>[`local-read-cache-stage-off`](../../configs/profiles/clients/local.yaml) | disk / 开 / 关 | — / 默认 / 关 | — | [managed/client/consistency/cache-consistency](#suite-7)<br>[managed/client/consistency/cache-smoke](#suite-8)<br>[managed/client/consistency/close-to-open](#suite-9)<br>[managed/client/core-matrix/core-matrix](#suite-17)<br>[managed/client/recovery/diagnostics](#suite-18)<br>[managed/client/recovery/fault](#suite-19)<br>[managed/filesystem/publication/integration](#suite-52) | 24 | `data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.serial_strict_matrix`<br>`data.sparse_seek_write`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`meta.readdir_mutation`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_visibility` |
| <a id="preset-local-stage-remote-fill-on-read"></a>[`local-stage-remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 关 / 关 | — | [managed/cluster-specific/16-tikv/integration](#suite-27)<br>[managed/distributed-cache/integration/isolated-clients](#suite-34) | 1 | `cache.local_stage_remote_fill_false_cto_read` |
| <a id="preset-local-stage-remote-fill-on-write"></a>[`local-stage-remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 开 / 关 | — | [managed/cluster-specific/16-tikv/integration](#suite-27)<br>[managed/distributed-cache/integration/isolated-clients](#suite-34) | 1 | `cache.local_stage_remote_fill_true_cto_read` |
| <a id="preset-local-stage-shared-remote-fill-on-read"></a>[`local-stage-shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 关 | — | [managed/client/cache/integration](#suite-5) | 3 | `cache.local_stage_remote_fill_false_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-fill-on-write"></a>[`local-stage-shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 关 | — | [managed/client/cache/integration](#suite-5) | 3 | `cache.local_stage_remote_fill_true_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-off"></a>[`local-stage-shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-5) | 3 | `cache.local_stage_remote_fill_false_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-on"></a>[`local-stage-shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-5) | 3 | `cache.local_stage_remote_fill_true_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-writeback"></a>[`local-writeback`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""` | [managed/client/cache/cache-refresh](#suite-4)<br>[managed/client/cache/integration](#suite-5)<br>[managed/client/consistency/data-transitions](#suite-10)<br>[managed/client/core-matrix/core-matrix](#suite-17)<br>[managed/client/recovery/integration](#suite-20)<br>[managed/client/recovery/writeback-limited](#suite-21)<br>[managed/cluster-specific/16-tikv/integration](#suite-27)<br>[managed/filesystem/publication/integration](#suite-52)<br>[managed/filesystem/publication/joint-publication](#suite-53) | 38 | `cache.local_disk_writeback_read`<br>`cache.refresh_writeback_replace`<br>`cache.refresh_writeback_shorten`<br>`data.alias_append_after_cut`<br>`data.alias_patch_refresh`<br>`data.chunk_cut_regrow`<br>`data.deep_tree_move`<br>`data.empty_peer_rewrite`<br>`data.fdatasync_replace`<br>`data.fsync_visibility`<br>`data.held_alias_rename`<br>`data.hot_replace`<br>`data.hot_replace_held`<br>`data.mixed_seam_swap`<br>`data.mixed_tail_handoff`<br>`data.negative_alias_publish`<br>`data.overwrite`<br>`data.overwrite_visibility`<br>`data.recreate_dual_write`<br>`data.replace_alias_race`<br>`data.replace_linked_pair`<br>`data.rotate_then_patch`<br>`data.same_page_writes`<br>`data.seam_handoff`<br>`data.shrink_prefix_race`<br>`data.shrink_sparse_patch`<br>`data.sliding_handoff`<br>`data.sparse_double_seam`<br>`data.sync_rename_close`<br>`data.truncate_patch_cycles`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.writeback_remote_persistence`<br>`data.writeback_restart_recovery`<br>`data.writeback_stale_stage_no_replay`<br>`data.writer_return`<br>`fs.smoke`<br>`meta.rename_visibility` |
| <a id="preset-local-writeback-backlog"></a>[`local-writeback-backlog`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s<br>分片 1<br>上传并发 1 | [managed/client/recovery/writeback-limited](#suite-21) | 1 | `data.writeback_restart_recovery` |
| <a id="preset-local-writeback-default-suffix"></a>[`local-writeback-default-suffix`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | — | [managed/client/consistency/cache-consistency](#suite-7)<br>[managed/client/consistency/cache-smoke](#suite-8)<br>[managed/client/consistency/close-to-open](#suite-9)<br>[managed/client/consistency/metadata-cache](#suite-12)<br>[managed/client/consistency/metadata-single](#suite-13)<br>[managed/client/recovery/diagnostics](#suite-18)<br>[managed/client/recovery/fault](#suite-19) | 26 | `data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.generation_invalidation_matrix`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.serial_strict_matrix`<br>`data.size_transition_matrix`<br>`data.sparse_seek_write`<br>`data.two_writer_truncate_append`<br>`data.writeback_recreate_inode`<br>`data.writeback_rename_held_fd`<br>`data.writeback_rename_publish`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.remote_metadata_matrix`<br>`meta.rename_overwrite_atomicity` |
| <a id="preset-local-writeback-fuse-attr-off"></a>[`local-writeback-fuse-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒 | [managed/client/consistency/metadata-cache](#suite-12)<br>[managed/client/consistency/metadata-single](#suite-13) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-entry-off"></a>[`local-writeback-fuse-entry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 目录项 0 秒 | [managed/client/consistency/metadata-cache](#suite-12)<br>[managed/client/consistency/metadata-single](#suite-13) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-off"></a>[`local-writeback-fuse-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-12) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-fuse-readdir-off"></a>[`local-writeback-fuse-readdir-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-12)<br>[managed/client/consistency/metadata-single](#suite-13) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-vfs-off"></a>[`local-writeback-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-12) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-rate-limited"></a>[`local-writeback-rate-limited`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s | [managed/client/recovery/writeback-limited](#suite-21) | 1 | `data.writeback_stale_stage_no_replay` |
| <a id="preset-local-writeback-vfs-dentry-off"></a>[`local-writeback-vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒 | [managed/client/consistency/metadata-single](#suite-13) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-inode-attr-off"></a>[`local-writeback-vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS inode 0 秒 | [managed/client/consistency/metadata-single](#suite-13) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-off"></a>[`local-writeback-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [managed/client/consistency/metadata-cache](#suite-12) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-no-cache"></a>[`no-cache`](../../configs/profiles/clients/local.yaml) | none / 关 / 开 | — / 关 / 关 | — | [managed/client/cache/integration](#suite-5)<br>[managed/client/consistency/cache-consistency](#suite-7)<br>[managed/client/consistency/cache-smoke](#suite-8)<br>[managed/client/consistency/close-to-open](#suite-9)<br>[managed/client/consistency/integration](#suite-11)<br>[managed/client/consistency/smoke](#suite-16)<br>[managed/client/core-matrix/core-matrix](#suite-17)<br>[managed/client/recovery/diagnostics](#suite-18)<br>[managed/client/recovery/fault](#suite-19)<br>[managed/cluster-specific/16-tikv/integration](#suite-27)<br>[managed/cluster-specific/16-tikv/smoke](#suite-28) | 38 | `cache.no_cache_read`<br>`data.append_visibility`<br>`data.chunk_boundary_partial_overwrite`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remount_persistence`<br>`data.sparse_seek_write`<br>`data.truncate_append_visibility`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_open_fd`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`meta.batch_namespace_visibility`<br>`meta.deep_path_functionality`<br>`meta.directory_tree_rename_visibility`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.readdir_pagination_large_dir`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_recreate_old_visibility`<br>`meta.rename_visibility`<br>`meta.single_dir_create_visibility` |
| <a id="preset-no-cache-stage-off"></a>[`no-cache-stage-off`](../../configs/profiles/clients/local.yaml) | none / 关 / 关 | — / 关 / 关 | — | [managed/client/consistency/cache-consistency](#suite-7)<br>[managed/client/consistency/data-transitions](#suite-10)<br>[managed/client/consistency/multi-reader](#suite-14)<br>[managed/client/recovery/fault](#suite-19)<br>[managed/client/same-host/full](#suite-22)<br>[managed/client/same-host/quick](#suite-23)<br>[managed/client/same-host/recovery](#suite-24)<br>[managed/client/same-host/smoke](#suite-25)<br>[managed/client/same-host/standard](#suite-26)<br>[managed/cluster-specific/16-tikv/integration](#suite-27)<br>[managed/filesystem/basic-operations/continuous](#suite-41)<br>[managed/filesystem/basic-operations/integration](#suite-42)<br>[managed/filesystem/basic-operations/metadata-boundaries](#suite-43)<br>[managed/filesystem/basic-operations/metadata-p0](#suite-44)<br>[managed/filesystem/basic-operations/namespace-integrity](#suite-45)<br>[managed/filesystem/basic-operations/namespace-parallel](#suite-46)<br>[managed/filesystem/basic-operations/namespace-races](#suite-47)<br>[managed/filesystem/basic-operations/regression](#suite-48)<br>[managed/filesystem/basic-operations/tools](#suite-49)<br>[managed/filesystem/management/accounting](#suite-50)<br>[managed/filesystem/management/integration](#suite-51)<br>[managed/filesystem/publication/integration](#suite-52)<br>[managed/filesystem/publication/joint-publication](#suite-53) | 137 | `data.alias_append_after_cut`<br>`data.alias_patch_refresh`<br>`data.append_visibility`<br>`data.chunk_cut_regrow`<br>`data.close_to_open_visibility`<br>`data.deep_tree_move`<br>`data.empty_peer_rewrite`<br>`data.fdatasync_open_crash_recovery`<br>`data.fdatasync_replace`<br>`data.fsync_two_readers`<br>`data.fsync_visibility`<br>`data.hardlink_inode_coherence`<br>`data.hardlink_open_fd_lifecycle`<br>`data.held_alias_rename`<br>`data.linked_name_reuse`<br>`data.manifest_first_read`<br>`data.mixed_seam_swap`<br>`data.mixed_tail_handoff`<br>`data.multi_reader_visibility`<br>`data.negative_alias_publish`<br>`data.overlap_ranges`<br>`data.overlap_serial`<br>`data.overwrite`<br>`data.overwrite_read_race`<br>`data.overwrite_visibility`<br>`data.recreate_dual_write`<br>`data.recreate_held_updates`<br>`data.regrow_cycles`<br>`data.remount_persistence`<br>`data.rename_held_write`<br>`data.rename_open_fd_persistence`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.replace_alias_race`<br>`data.replace_held_updates`<br>`data.replace_linked_pair`<br>`data.rotate_then_patch`<br>`data.same_page_writes`<br>`data.seam_handoff`<br>`data.seeded_boundary_patches`<br>`data.shrink_prefix_race`<br>`data.shrink_read_race`<br>`data.shrink_sparse_patch`<br>`data.size_transition_matrix`<br>`data.sliding_handoff`<br>`data.sparse_double_seam`<br>`data.sparse_seek_write`<br>`data.symlink_semantics`<br>`data.sync_rename_close`<br>`data.truncate_append_continuous_visibility`<br>`data.truncate_open_fd_visibility`<br>`data.truncate_patch_cycles`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`data.write_during_read_consistency`<br>`data.writer_return`<br>`dirstat.basic_delta_matrix`<br>`dirstat.recursive_reconcile`<br>`dirstat.rename_accounting`<br>`fs.cross_parent_lifecycle`<br>`fs.directory_failure_integrity`<br>`fs.failed_operations_preserve_state`<br>`fs.name_byte_boundary`<br>`fs.open_offsets_eof`<br>`fs.rename_nonempty_integrity`<br>`fs.smoke`<br>`fs.symlink_failure_lifecycle`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`meta.cross_parent_replace_read`<br>`meta.cross_parent_reuse`<br>`meta.cross_parent_subtree`<br>`meta.directory_publish_cold`<br>`meta.directory_publish_participant`<br>`meta.exclusive_create_race`<br>`meta.file_directory_race`<br>`meta.mkdir_race`<br>`meta.negative_dentry_create_publish`<br>`meta.parallel_create_unlink`<br>`meta.parallel_rename`<br>`meta.publish_add`<br>`meta.publish_delete`<br>`meta.publish_edit`<br>`meta.publish_first`<br>`meta.publish_negative`<br>`meta.publish_peer_changes`<br>`meta.publish_positive`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_unlink_race`<br>`meta.rename_visibility`<br>`meta.replace_open_snapshot`<br>`meta.swap_plain`<br>`meta.unlink_open_race`<br>`meta.warm_exclusive_create`<br>`meta.warm_tree_replacement`<br>`metadata.access_revocation`<br>`metadata.alias_permission`<br>`metadata.creation_mask`<br>`metadata.cross_client_manifest_10k`<br>`metadata.ctime_cross_client`<br>`metadata.denied_mutations`<br>`metadata.directory_access_cycle`<br>`metadata.directory_attr_roundtrip`<br>`metadata.group_mask`<br>`metadata.mtime_cross_client`<br>`metadata.permission_change_visibility`<br>`metadata.readdir_stat_manifest_consistency`<br>`metadata.rename_overwrite_identity`<br>`metadata.replace_permission`<br>`metadata.rsync_directory_mtime`<br>`metadata.rsync_incremental`<br>`metadata.rsync_small_file_dataset`<br>`metadata.setgid_directory`<br>`metadata.tar_backup_restore`<br>`metadata.three_client_convergence`<br>`metadata.unlink_recreate_identity`<br>`mount_subdir.bidirectional_visibility`<br>`mount_subdir.nested_mapping`<br>`mount_subdir.remount_persistence`<br>`mount_subdir.rename_boundary_visibility`<br>`quota.cross_directory_move_accounting`<br>`quota.fs_capacity_boundary`<br>`quota.fs_inode_boundary`<br>`quota.mutation_reclaim_matrix`<br>`quota.subdir_capacity_inode_matrix`<br>`trash.delete_restore_integrity`<br>`warmup.directory_filelist_matrix`<br>`xattr.cross_client_visibility`<br>`xattr.cross_directory_move_preservation`<br>`xattr.hardlink_inode_sharing`<br>`xattr.large_value_boundary`<br>`xattr.lifecycle_matrix`<br>`xattr.namespace_mutation_matrix`<br>`xattr.rename_preservation`<br>`xattr.truncate_preservation`<br>`xattr.unlink_recreate_isolation` |
| <a id="preset-remote-fill-on-read"></a>[`remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 关 / 关 | — | [managed/cluster-specific/16-tikv/integration](#suite-27)<br>[managed/distributed-cache/integration/bounded-capacity](#suite-31)<br>[managed/distributed-cache/integration/integration](#suite-33)<br>[managed/distributed-cache/integration/isolated-clients](#suite-34)<br>[managed/distributed-cache/integration/node-read](#suite-35)<br>[managed/distributed-cache/integration/peer-cache](#suite-36)<br>[managed/distributed-cache/integration/smoke](#suite-38) | 6 | `cache.joint_remote_capacity_cycle`<br>`cache.joint_remote_lazy_fill_read`<br>`cache.joint_remote_node_read`<br>`cache.remote_group_isolation`<br>`cache.remote_node_reuse`<br>`cache.remote_read_fill_false` |
| <a id="preset-remote-fill-on-write"></a>[`remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 关 | — | [managed/cluster-specific/16-tikv/integration](#suite-27)<br>[managed/distributed-cache/integration/fault](#suite-32)<br>[managed/distributed-cache/integration/integration](#suite-33)<br>[managed/distributed-cache/integration/isolated-clients](#suite-34)<br>[managed/distributed-cache/integration/peer-cache](#suite-36)<br>[managed/distributed-cache/integration/remote-metadata](#suite-37)<br>[managed/distributed-cache/integration/smoke](#suite-38) | 17 | `cache.joint_remote_delete_recreate`<br>`cache.joint_remote_direct_read`<br>`cache.joint_remote_fill_write_read`<br>`cache.joint_remote_overwrite_refresh`<br>`cache.joint_remote_remount_persistence`<br>`cache.joint_remote_rename_visibility`<br>`cache.joint_remote_repeated_hit`<br>`cache.joint_remote_truncate_refresh`<br>`cache.member_outage_overwrite_visibility`<br>`cache.member_outage_read`<br>`cache.remote_path_isolation`<br>`cache.remote_peer_handoff`<br>`cache.remote_read`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix` |
| <a id="preset-remote-writeback"></a>[`remote-writeback`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 开 | 写回后缀 `""` | [managed/distributed-cache/integration/integration](#suite-33)<br>[managed/distributed-cache/integration/writeback-recovery](#suite-39) | 3 | `cache.joint_remote_writeback_flush`<br>`cache.joint_remote_writeback_flushed_restart`<br>`cache.joint_remote_writeback_pending_restart` |
| <a id="preset-shared-remote-fill-on-read"></a>[`shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 关 | — | [managed/client/cache/cache-refresh](#suite-4)<br>[managed/client/cache/integration](#suite-5) | 4 | `cache.remote_lazy_reuse`<br>`cache.remote_read_fill_false`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-fill-on-write"></a>[`shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 关 | — | [managed/client/cache/cache-refresh](#suite-4)<br>[managed/client/cache/integration](#suite-5)<br>[managed/client/consistency/cache-consistency](#suite-7)<br>[managed/client/consistency/cache-smoke](#suite-8)<br>[managed/client/consistency/close-to-open](#suite-9)<br>[managed/client/consistency/metadata-cache](#suite-12)<br>[managed/client/consistency/regression](#suite-15)<br>[managed/client/core-matrix/core-matrix](#suite-17)<br>[managed/client/recovery/diagnostics](#suite-18)<br>[managed/client/recovery/fault](#suite-19)<br>[managed/distributed-cache/integration/peer-cache](#suite-36)<br>[managed/filesystem/publication/integration](#suite-52) | 36 | `cache.refresh_remote_cycles`<br>`cache.refresh_remote_replace`<br>`cache.refresh_remote_shorten`<br>`cache.remote_group_isolation`<br>`cache.remote_path_isolation`<br>`cache.remote_peer_handoff`<br>`cache.remote_read`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.serial_strict_matrix`<br>`data.sparse_seek_write`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`meta.directory_tree_rename_visibility`<br>`meta.readdir_mutation`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix`<br>`meta.rename_visibility` |
| <a id="preset-shared-remote-fuse-dentry-off"></a>[`shared-remote-fuse-dentry-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-12) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-inode-off"></a>[`shared-remote-fuse-inode-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-12) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-off"></a>[`shared-remote-fuse-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-12) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-vfs-off"></a>[`shared-remote-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [managed/client/consistency/metadata-cache](#suite-12) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-vfs-off"></a>[`shared-remote-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [managed/client/consistency/metadata-cache](#suite-12) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-writeback-fill-off"></a>[`shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-5) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-writeback-fill-on"></a>[`shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [managed/client/cache/integration](#suite-5) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-vfs-dentry-off"></a>[`vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS 目录项 0 秒 | [managed/client/consistency/integration](#suite-11) | 1 | `meta.negative_dentry_rename_publish` |
| <a id="preset-vfs-inode-attr-off"></a>[`vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS inode 0 秒 | [managed/client/consistency/integration](#suite-11) | 1 | `meta.negative_dentry_rename_publish` |

## Group 明细

客户端角色与 Profile 来自 Group 声明。用 `validate --environment` 校验配置，用 `plan` 检查现场资源和挂载条件。

### attached/filesystem.yaml

[套件 YAML](../../configs/suites/attached/filesystem.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-1"></a>`integration` | [integration--single-client](#group-2)<br>[integration--cross-client](#group-1) |
| <a id="suite-2"></a>`quick` | [quick--dual-client](#group-3) |
| <a id="suite-3"></a>`smoke` | [smoke--single-client](#group-4) |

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

#### quick--dual-client

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.fsync_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_visibility` |
| `meta.rename_visibility` |
| `data.close_to_open_visibility` |

<a id="group-4"></a>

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
| <a id="suite-4"></a>`cache-refresh` | [cache-refresh--dual.local-read.stage-on](#group-6)<br>[cache-refresh--dual.local-writeback.all-suffixes](#group-7)<br>[cache-refresh--dual.shared-remote.fill-on-read](#group-8)<br>[cache-refresh--dual.shared-remote.fill-on-write](#group-9)<br>[cache-refresh--dual.layered-cache](#group-5) |
| <a id="suite-5"></a>`integration` | [integration--single.no-cache.stage-on](#group-16)<br>[integration--single.local-read.stage-on](#group-10)<br>[integration--single.local-writeback.all-suffixes](#group-15)<br>[integration--single.local-stage-shared-remote.fill-on-read](#group-11)<br>[integration--single.local-stage-shared-remote.writeback-fill-off](#group-13)<br>[integration--single.local-stage-shared-remote.fill-on-write](#group-12)<br>[integration--single.local-stage-shared-remote.writeback-fill-on](#group-14)<br>[integration--single.shared-remote.fill-on-read](#group-17)<br>[integration--single.shared-remote.writeback-fill-off](#group-19)<br>[integration--single.shared-remote.fill-on-write](#group-18)<br>[integration--single.shared-remote.writeback-fill-on](#group-20) |
| <a id="suite-6"></a>`local-remote-cache` | [local-remote-cache--single.layered-cache](#group-21) |

<a id="group-5"></a>

#### cache-refresh--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `cache.refresh_layered_recreate` |
| `cache.layered_path_isolation` |
| `cache.layered_peer_handoff` |
| `cache.refresh_layered_cycles` |
| `cache.refresh_layered_replace` |

<a id="group-6"></a>

#### cache-refresh--dual.local-read.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |
| `client2` | local-read-cache |

| Case（展开顺序） |
| --- |
| `cache.refresh_local_cycles` |
| `cache.refresh_local_overwrite` |
| `cache.refresh_local_recreate` |

<a id="group-7"></a>

#### cache-refresh--dual.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `cache.refresh_writeback_shorten` |
| `cache.refresh_writeback_replace` |

<a id="group-8"></a>

#### cache-refresh--dual.shared-remote.fill-on-read

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-read |
| `client2` | shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_lazy_reuse` |

<a id="group-9"></a>

#### cache-refresh--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.refresh_remote_shorten` |
| `cache.remote_peer_handoff` |
| `cache.remote_path_isolation` |
| `cache.refresh_remote_cycles` |
| `cache.refresh_remote_replace` |

<a id="group-10"></a>

#### integration--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_read` |

<a id="group-11"></a>

#### integration--single.local-stage-shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-12"></a>

#### integration--single.local-stage-shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-13"></a>

#### integration--single.local-stage-shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_writeback_read` |

<a id="group-14"></a>

#### integration--single.local-stage-shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-on |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_writeback_read` |

<a id="group-15"></a>

#### integration--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_writeback_read` |

<a id="group-16"></a>

#### integration--single.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.no_cache_read` |

<a id="group-17"></a>

#### integration--single.shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read_fill_false` |

<a id="group-18"></a>

#### integration--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read` |

<a id="group-19"></a>

#### integration--single.shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

<a id="group-20"></a>

#### integration--single.shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-on |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

<a id="group-21"></a>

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
| <a id="suite-7"></a>`cache-consistency` | [cache-consistency--dual.local-read.stage-off](#group-22)<br>[cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-26)<br>[cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[cache-consistency--triple.local-writeback.default-suffix](#group-29)<br>[cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-31)<br>[cache-consistency--triple.local-writeback.default-suffix--block-2](#group-30)<br>[cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-32)<br>[cache-consistency--triple.local-read.stage-off](#group-28)<br>[cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-27)<br>[cache-consistency--dual.no-cache.stage-off](#group-24) |
| <a id="suite-8"></a>`cache-smoke` | [cache-smoke--dual.local-read.stage-off](#group-33)<br>[cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-36)<br>[cache-smoke--dual.shared-remote.fill-on-write](#group-35)<br>[cache-smoke--dual.local-writeback.default-suffix](#group-34) |
| <a id="suite-9"></a>`close-to-open` | [close-to-open--dual.no-cache.stage-on](#group-39)<br>[close-to-open--dual.local-read.stage-off](#group-37)<br>[close-to-open--dual.shared-remote.fill-on-write](#group-40)<br>[close-to-open--dual.local-writeback.default-suffix](#group-38) |
| <a id="suite-10"></a>`data-transitions` | [data-transitions--triple.no-cache.stage-off](#group-42)<br>[data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[data-transitions--triple.writeback-plain-layered](#group-43) |
| <a id="suite-11"></a>`integration` | [integration--dual.no-cache.stage-on](#group-47)<br>[integration--dual.no-cache.reader-vfs-dentry-off](#group-45)<br>[integration--dual.no-cache.reader-vfs-inode-attr-off](#group-46)<br>[integration--dual.no-cache.reader-fuse-metadata-off](#group-44) |
| <a id="suite-12"></a>`metadata-cache` | [metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-60)<br>[metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-56)<br>[metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-59)<br>[metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-58)<br>[metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-54)<br>[metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-55)<br>[metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-57)<br>[metadata-cache--dual.shared-remote.fill-on-write](#group-48)<br>[metadata-cache--dual.shared-remote.reader-fuse-off](#group-51)<br>[metadata-cache--dual.shared-remote.reader-vfs-off](#group-53)<br>[metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-52)<br>[metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-50)<br>[metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-49) |
| <a id="suite-13"></a>`metadata-single` | [metadata-single--dual.local-writeback.default-suffix](#group-61)<br>[metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-65)<br>[metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-66)<br>[metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-62)<br>[metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-63)<br>[metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-64) |
| <a id="suite-14"></a>`multi-reader` | [multi-reader--triple.no-cache.stage-off](#group-67) |
| <a id="suite-15"></a>`regression` | [regression--dual.shared-remote.fill-on-write](#group-68) |
| <a id="suite-16"></a>`smoke` | [smoke--dual.no-cache.stage-on](#group-69) |

<a id="group-22"></a>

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

<a id="group-23"></a>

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

<a id="group-24"></a>

#### cache-consistency--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.size_transition_matrix` |

<a id="group-25"></a>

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

<a id="group-26"></a>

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

<a id="group-27"></a>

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

<a id="group-28"></a>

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

<a id="group-29"></a>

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

<a id="group-30"></a>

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

<a id="group-31"></a>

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

<a id="group-32"></a>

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

<a id="group-33"></a>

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

<a id="group-34"></a>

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

<a id="group-35"></a>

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

<a id="group-36"></a>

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

<a id="group-37"></a>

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

<a id="group-38"></a>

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

<a id="group-39"></a>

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

<a id="group-40"></a>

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

<a id="group-41"></a>

#### data-transitions--triple.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writer_return` |
| `data.seam_handoff` |
| `data.empty_peer_rewrite` |
| `data.shrink_sparse_patch` |
| `data.replace_linked_pair` |
| `data.rotate_then_patch` |
| `data.same_page_writes` |
| `data.truncate_patch_cycles` |
| `data.alias_patch_refresh` |
| `data.shrink_prefix_race` |
| `data.replace_alias_race` |
| `data.recreate_dual_write` |
| `data.sliding_handoff` |
| `data.deep_tree_move` |
| `data.mixed_seam_swap` |

<a id="group-42"></a>

#### data-transitions--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.overlap_ranges` |
| `data.overwrite_read_race` |
| `data.shrink_read_race` |
| `data.regrow_cycles` |
| `data.seeded_boundary_patches` |
| `data.writer_return` |
| `data.deep_tree_move` |
| `data.mixed_seam_swap` |
| `data.shrink_prefix_race` |
| `data.replace_alias_race` |
| `data.recreate_dual_write` |
| `data.sliding_handoff` |
| `data.truncate_patch_cycles` |
| `data.alias_patch_refresh` |
| `data.replace_linked_pair` |
| `data.rotate_then_patch` |
| `data.same_page_writes` |
| `data.shrink_sparse_patch` |
| `data.seam_handoff` |
| `data.empty_peer_rewrite` |
| `data.linked_name_reuse` |
| `data.replace_held_updates` |
| `data.recreate_held_updates` |
| `data.fsync_two_readers` |

<a id="group-43"></a>

#### data-transitions--triple.writeback-plain-layered

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | no-cache-stage-off |
| `client3` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `data.mixed_tail_handoff` |
| `data.sync_rename_close` |
| `data.sparse_double_seam` |
| `data.negative_alias_publish` |
| `data.held_alias_rename` |
| `data.alias_append_after_cut` |
| `data.fdatasync_replace` |
| `data.chunk_cut_regrow` |

<a id="group-44"></a>

#### integration--dual.no-cache.reader-fuse-metadata-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | fuse-metadata-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-45"></a>

#### integration--dual.no-cache.reader-vfs-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-46"></a>

#### integration--dual.no-cache.reader-vfs-inode-attr-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-inode-attr-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-47"></a>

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

<a id="group-48"></a>

#### metadata-cache--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-49"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-50"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-inode-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-inode-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-51"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-52"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-vfs-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-vfs-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-53"></a>

#### metadata-cache--dual.shared-remote.reader-vfs-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-vfs-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-54"></a>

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

<a id="group-55"></a>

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

<a id="group-56"></a>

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

<a id="group-57"></a>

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

<a id="group-58"></a>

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

<a id="group-59"></a>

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

<a id="group-60"></a>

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

<a id="group-61"></a>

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

<a id="group-62"></a>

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

<a id="group-63"></a>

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

<a id="group-64"></a>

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

<a id="group-65"></a>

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

<a id="group-66"></a>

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

<a id="group-67"></a>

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

<a id="group-68"></a>

#### regression--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

<a id="group-69"></a>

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

### managed/client/core-matrix.yaml

[套件 YAML](../../configs/suites/managed/client/core-matrix.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-17"></a>`core-matrix` | [core-matrix--dual.no-cache.stage-on](#group-73)<br>[core-matrix--dual.local-read.stage-off](#group-71)<br>[core-matrix--dual.local-writeback.all-suffixes](#group-72)<br>[core-matrix--dual.shared-remote.fill-on-write](#group-74)<br>[core-matrix--dual.layered-cache](#group-70)<br>[core-matrix--dual.writer-no-cache.reader-shared-remote](#group-75) |

<a id="group-70"></a>

#### core-matrix--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_immediate` |
| `meta.rename_visibility` |
| `data.fsync_visibility` |

<a id="group-71"></a>

#### core-matrix--dual.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_immediate` |
| `meta.rename_visibility` |
| `data.fsync_visibility` |

<a id="group-72"></a>

#### core-matrix--dual.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_immediate` |
| `meta.rename_visibility` |
| `data.fsync_visibility` |

<a id="group-73"></a>

#### core-matrix--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_immediate` |
| `meta.rename_visibility` |
| `data.fsync_visibility` |

<a id="group-74"></a>

#### core-matrix--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_immediate` |
| `meta.rename_visibility` |
| `data.fsync_visibility` |

<a id="group-75"></a>

#### core-matrix--dual.writer-no-cache.reader-shared-remote

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |

### managed/client/recovery.yaml

[套件 YAML](../../configs/suites/managed/client/recovery.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-18"></a>`diagnostics` | [diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-80)<br>[diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-81)<br>[diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-76)<br>[diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-77)<br>[diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-82)<br>[diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-83)<br>[diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-78)<br>[diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-79) |
| <a id="suite-19"></a>`fault` | [fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-86)<br>[fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-87)<br>[fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-84)<br>[fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-88)<br>[fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-85) |
| <a id="suite-20"></a>`integration` | [integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-91)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-90)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-89) |
| <a id="suite-21"></a>`writeback-limited` | [writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-93)<br>[writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-92) |

<a id="group-76"></a>

#### diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-77"></a>

#### diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-78"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-79"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-80"></a>

#### diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-81"></a>

#### diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-82"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-83"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-84"></a>

#### fault--dual.local-read.stage-off--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-85"></a>

#### fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-86"></a>

#### fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fdatasync_open_crash_recovery` |

<a id="group-87"></a>

#### fault--dual.no-cache.stage-on--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-88"></a>

#### fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-89"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_remote_persistence` |

<a id="group-90"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-91"></a>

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

<a id="group-92"></a>

#### writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-backlog |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-93"></a>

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

### managed/client/same-host.yaml

[套件 YAML](../../configs/suites/managed/client/same-host.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-22"></a>`full` | [full--single.no-cache.stage-off](#group-96)<br>[full--dual.no-cache.stage-off](#group-94)<br>[full--triple.no-cache.stage-off](#group-97)<br>[full--single.local-read.stage-on](#group-95) |
| <a id="suite-23"></a>`quick` | [quick--dual.no-cache.stage-off](#group-98) |
| <a id="suite-24"></a>`recovery` | [recovery--dual.no-cache.stage-off](#group-99) |
| <a id="suite-25"></a>`smoke` | [smoke--single.no-cache.stage-off](#group-100) |
| <a id="suite-26"></a>`standard` | [standard--dual.no-cache.stage-off](#group-101)<br>[standard--triple.no-cache.stage-off](#group-103)<br>[standard--single.local-read.stage-on](#group-102) |

<a id="group-94"></a>

#### full--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.fsync_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_visibility` |
| `meta.rename_visibility` |
| `data.close_to_open_visibility` |
| `data.append_visibility` |
| `data.hardlink_inode_coherence` |
| `data.sparse_seek_write` |
| `data.symlink_semantics` |
| `data.remount_persistence` |
| `xattr.cross_client_visibility` |
| `meta.negative_dentry_create_publish` |
| `meta.rename_overwrite_atomicity` |

<a id="group-95"></a>

#### full--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `cache.local_disk_read` |

<a id="group-96"></a>

#### full--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

<a id="group-97"></a>

#### full--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.three_client_convergence` |
| `metadata.rename_overwrite_identity` |

<a id="group-98"></a>

#### quick--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.fsync_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_visibility` |
| `meta.rename_visibility` |
| `data.close_to_open_visibility` |

<a id="group-99"></a>

#### recovery--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.remount_persistence` |

<a id="group-100"></a>

#### smoke--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

<a id="group-101"></a>

#### standard--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.fsync_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_visibility` |
| `meta.rename_visibility` |
| `data.close_to_open_visibility` |
| `data.append_visibility` |
| `data.hardlink_inode_coherence` |
| `data.sparse_seek_write` |
| `data.symlink_semantics` |
| `xattr.cross_client_visibility` |
| `meta.negative_dentry_create_publish` |
| `meta.rename_overwrite_atomicity` |

<a id="group-102"></a>

#### standard--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `cache.local_disk_read` |

<a id="group-103"></a>

#### standard--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.three_client_convergence` |
| `metadata.rename_overwrite_identity` |

### managed/cluster-specific/16-tikv.yaml

[套件 YAML](../../configs/suites/managed/cluster-specific/16-tikv.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-27"></a>`integration` | [integration--remote-reader--cache.remote_read](#group-119)<br>[integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-120)<br>[integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-121)<br>[integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-122)<br>[integration--local-disk-cache-cto](#group-113)<br>[integration--local-disk-cache-writeback](#group-114)<br>[integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-115)<br>[integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-116)<br>[integration--no-cache](#group-117)<br>[integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-118)<br>[integration--joint-fill--cache.joint_remote_fill_write_read](#group-107)<br>[integration--joint-fill--cache.joint_remote_repeated_hit](#group-110)<br>[integration--joint-fill--cache.joint_remote_direct_read](#group-106)<br>[integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-108)<br>[integration--joint-fill--cache.joint_remote_truncate_refresh](#group-111)<br>[integration--joint-fill--cache.joint_remote_rename_visibility](#group-109)<br>[integration--joint-fill--cache.joint_remote_delete_recreate](#group-105)<br>[integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-112)<br>[integration--cache-members](#group-104)<br>[integration--three-clients](#group-125)<br>[integration--subdir-scope](#group-124)<br>[integration--subdir-nested](#group-123) |
| <a id="suite-28"></a>`smoke` | [smoke--no-cache](#group-126) |

<a id="group-104"></a>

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

<a id="group-105"></a>

#### integration--joint-fill--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-106"></a>

#### integration--joint-fill--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-107"></a>

#### integration--joint-fill--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-108"></a>

#### integration--joint-fill--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-109"></a>

#### integration--joint-fill--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-110"></a>

#### integration--joint-fill--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-111"></a>

#### integration--joint-fill--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-112"></a>

#### integration--joint-lazy--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-113"></a>

#### integration--local-disk-cache-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `cache.local_disk_read` |

<a id="group-114"></a>

#### integration--local-disk-cache-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） |
| --- |
| `cache.local_disk_writeback_read` |

<a id="group-115"></a>

#### integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-116"></a>

#### integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-117"></a>

#### integration--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `cache.no_cache_read` |

<a id="group-118"></a>

#### integration--remote-only-fill-false-cto--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-119"></a>

#### integration--remote-reader--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-120"></a>

#### integration--remote-writer-reader--data.remote_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-121"></a>

#### integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-122"></a>

#### integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-123"></a>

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

<a id="group-124"></a>

#### integration--subdir-scope

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `mount_subdir.bidirectional_visibility` |

<a id="group-125"></a>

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

<a id="group-126"></a>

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
| <a id="suite-29"></a>`integration` | [integration--directories](#group-128)<br>[integration--capacity](#group-127) |
| <a id="suite-30"></a>`privileged-integration` | [privileged-integration--threshold-10pct](#group-129)<br>[privileged-integration--threshold-5pct](#group-130) |

<a id="group-127"></a>

#### integration--capacity

| Case（展开顺序） |
| --- |
| `cache_node.multi_dir_size_ratio_initialization` |
| `cache_node.capacity_ratio_configuration` |

<a id="group-128"></a>

#### integration--directories

| Case（展开顺序） |
| --- |
| `cache_node.multi_cache_dirs_initialization` |
| `cache_node.multi_dir_independent_status` |

<a id="group-129"></a>

#### privileged-integration--threshold-10pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_10pct` |

<a id="group-130"></a>

#### privileged-integration--threshold-5pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_5pct` |

### managed/distributed-cache/integration.yaml

[套件 YAML](../../configs/suites/managed/distributed-cache/integration.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-31"></a>`bounded-capacity` | [bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle](#group-131) |
| <a id="suite-32"></a>`fault` | [fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-133)<br>[fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-132) |
| <a id="suite-33"></a>`integration` | [integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-137)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-141)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-136)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-139)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-138)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-142)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-140)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-135)<br>[integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-134)<br>[integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-143) |
| <a id="suite-34"></a>`isolated-clients` | [isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-148)<br>[isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-144)<br>[isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-145)<br>[isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-146)<br>[isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-149)<br>[isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-150)<br>[isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-147) |
| <a id="suite-35"></a>`node-read` | [node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-151) |
| <a id="suite-36"></a>`peer-cache` | [peer-cache--dual.isolated-remote.fill-on-read--cache.remote_node_reuse](#group-152)<br>[peer-cache--dual.split-remote.cto--cache.remote_group_isolation](#group-155)<br>[peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff](#group-154)<br>[peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation](#group-153) |
| <a id="suite-37"></a>`remote-metadata` | [remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-156) |
| <a id="suite-38"></a>`smoke` | [smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-159)<br>[smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-160)<br>[smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-158)<br>[smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-157) |
| <a id="suite-39"></a>`writeback-recovery` | [writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-162)<br>[writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-161) |

<a id="group-131"></a>

#### bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_capacity_cycle` |

<a id="group-132"></a>

#### fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.member_outage_overwrite_visibility` |

<a id="group-133"></a>

#### fault--single.isolated-remote.fill-on-write--cache.member_outage_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.member_outage_read` |

<a id="group-134"></a>

#### integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-135"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-136"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-137"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-138"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-139"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_remount_persistence` |

<a id="group-140"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-141"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-142"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-143"></a>

#### integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flush` |

<a id="group-144"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-145"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-146"></a>

#### isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-147"></a>

#### isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-148"></a>

#### isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-149"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-150"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-151"></a>

#### node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_node_read` |

<a id="group-152"></a>

#### peer-cache--dual.isolated-remote.fill-on-read--cache.remote_node_reuse

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |
| `client2` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_node_reuse` |

<a id="group-153"></a>

#### peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_path_isolation` |

<a id="group-154"></a>

#### peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_peer_handoff` |

<a id="group-155"></a>

#### peer-cache--dual.split-remote.cto--cache.remote_group_isolation

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_group_isolation` |

<a id="group-156"></a>

#### remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-157"></a>

#### smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-158"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-159"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-160"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-161"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flushed_restart` |

<a id="group-162"></a>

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
| <a id="suite-40"></a>`integration` | [integration--members](#group-163) |

<a id="group-163"></a>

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
| <a id="suite-41"></a>`continuous` | [continuous--dual.no-cache.stage-off](#group-164) |
| <a id="suite-42"></a>`integration` | [integration--dual.no-cache.stage-off](#group-165)<br>[integration--triple.no-cache.stage-off](#group-167)<br>[integration--single.no-cache.stage-off](#group-166) |
| <a id="suite-43"></a>`metadata-boundaries` | [metadata-boundaries--single.no-cache.stage-off](#group-169)<br>[metadata-boundaries--dual.no-cache.stage-off](#group-168) |
| <a id="suite-44"></a>`metadata-p0` | [metadata-p0--single.no-cache.stage-off](#group-171)<br>[metadata-p0--dual.no-cache.stage-off](#group-170) |
| <a id="suite-45"></a>`namespace-integrity` | [namespace-integrity--single.no-cache.stage-off](#group-173)<br>[namespace-integrity--triple.no-cache.stage-off](#group-174)<br>[namespace-integrity--dual.no-cache.stage-off](#group-172) |
| <a id="suite-46"></a>`namespace-parallel` | [namespace-parallel--triple.no-cache.stage-off](#group-175) |
| <a id="suite-47"></a>`namespace-races` | [namespace-races--triple.no-cache.stage-off](#group-176) |
| <a id="suite-48"></a>`regression` | [regression--dual.no-cache.stage-off](#group-177) |
| <a id="suite-49"></a>`tools` | [tools--dual.no-cache.stage-off](#group-178) |

<a id="group-164"></a>

#### continuous--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.truncate_append_continuous_visibility` |

<a id="group-165"></a>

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

<a id="group-166"></a>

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

<a id="group-167"></a>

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

<a id="group-168"></a>

#### metadata-boundaries--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.replace_open_snapshot` |
| `metadata.directory_access_cycle` |

<a id="group-169"></a>

#### metadata-boundaries--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.name_byte_boundary` |
| `fs.symlink_failure_lifecycle` |

<a id="group-170"></a>

#### metadata-p0--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.unlink_open_race` |
| `metadata.access_revocation` |
| `metadata.group_mask` |
| `metadata.setgid_directory` |
| `metadata.creation_mask` |
| `metadata.alias_permission` |
| `metadata.replace_permission` |

<a id="group-171"></a>

#### metadata-p0--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.cross_parent_lifecycle` |
| `fs.directory_failure_integrity` |

<a id="group-172"></a>

#### namespace-integrity--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.denied_mutations` |

<a id="group-173"></a>

#### namespace-integrity--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.rename_nonempty_integrity` |

<a id="group-174"></a>

#### namespace-integrity--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.cross_parent_subtree` |

<a id="group-175"></a>

#### namespace-parallel--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.warm_exclusive_create` |
| `meta.mkdir_race` |
| `meta.file_directory_race` |
| `meta.parallel_create_unlink` |
| `meta.parallel_rename` |
| `meta.cross_parent_replace_read` |
| `meta.cross_parent_reuse` |

<a id="group-176"></a>

#### namespace-races--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.exclusive_create_race` |
| `meta.rename_unlink_race` |

<a id="group-177"></a>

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

<a id="group-178"></a>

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
| <a id="suite-50"></a>`accounting` | [accounting--dirstat-control](#group-179) |
| <a id="suite-51"></a>`integration` | [integration--subdir-scope](#group-183)<br>[integration--subdir-nested](#group-182)<br>[integration--quota-control](#group-181)<br>[integration--dirstat-control](#group-180)<br>[integration--warmup-control](#group-185)<br>[integration--trash-control](#group-184) |

<a id="group-179"></a>

#### accounting--dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `dirstat.basic_delta_matrix` |
| `dirstat.rename_accounting` |
| `dirstat.recursive_reconcile` |

<a id="group-180"></a>

#### integration--dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `dirstat.basic_delta_matrix` |
| `dirstat.rename_accounting` |
| `dirstat.recursive_reconcile` |

<a id="group-181"></a>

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

<a id="group-182"></a>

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

<a id="group-183"></a>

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

<a id="group-184"></a>

#### integration--trash-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `trash.delete_restore_integrity` |

<a id="group-185"></a>

#### integration--warmup-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `warmup.directory_filelist_matrix` |

### managed/filesystem/publication.yaml

[套件 YAML](../../configs/suites/managed/filesystem/publication.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-52"></a>`integration` | [integration--single.no-cache.stage-off](#group-198)<br>[integration--dual.no-cache.stage-off](#group-191)<br>[integration--dual.no-cache.stage-off--data.reopen_sample](#group-193)<br>[integration--dual.no-cache.stage-off--data.reopen_quiet](#group-192)<br>[integration--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-194)<br>[integration--dual.local-read.stage-off](#group-187)<br>[integration--dual.local-read.stage-off--data.reopen_sample](#group-189)<br>[integration--dual.local-read.stage-off--data.reopen_quiet](#group-188)<br>[integration--dual.local-writeback.all-suffixes](#group-190)<br>[integration--dual.shared-remote.fill-on-write](#group-195)<br>[integration--dual.shared-remote.fill-on-write--data.reopen_sample](#group-197)<br>[integration--dual.shared-remote.fill-on-write--data.reopen_quiet](#group-196)<br>[integration--dual.layered-cache](#group-186)<br>[integration--triple.no-cache.stage-off](#group-199) |
| <a id="suite-53"></a>`joint-publication` | [joint-publication--triple.no-cache.stage-off](#group-204)<br>[joint-publication--dual.no-cache.stage-off](#group-203)<br>[joint-publication--dual.local-read.stage-on](#group-201)<br>[joint-publication--dual.layered-cache](#group-200)<br>[joint-publication--dual.local-writeback.all-suffixes](#group-202) |

<a id="group-186"></a>

#### integration--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `meta.warm_tree_replacement` |

<a id="group-187"></a>

#### integration--dual.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.unlink_recreate_immediate` |

<a id="group-188"></a>

#### integration--dual.local-read.stage-off--data.reopen_quiet

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.reopen_quiet` |

<a id="group-189"></a>

#### integration--dual.local-read.stage-off--data.reopen_sample

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.reopen_sample` |

<a id="group-190"></a>

#### integration--dual.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.unlink_recreate_immediate` |

<a id="group-191"></a>

#### integration--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.directory_publish_participant` |
| `data.unlink_recreate_immediate` |
| `meta.warm_tree_replacement` |
| `data.rename_held_write` |

<a id="group-192"></a>

#### integration--dual.no-cache.stage-off--data.reopen_quiet

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.reopen_quiet` |

<a id="group-193"></a>

#### integration--dual.no-cache.stage-off--data.reopen_sample

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.reopen_sample` |

<a id="group-194"></a>

#### integration--dual.no-cache.stage-off-reader-fuse-metadata-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | fuse-metadata-off |

| Case（展开顺序） |
| --- |
| `meta.directory_publish_participant` |

<a id="group-195"></a>

#### integration--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.unlink_recreate_immediate` |

<a id="group-196"></a>

#### integration--dual.shared-remote.fill-on-write--data.reopen_quiet

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.reopen_quiet` |

<a id="group-197"></a>

#### integration--dual.shared-remote.fill-on-write--data.reopen_sample

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.reopen_sample` |

<a id="group-198"></a>

#### integration--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.failed_operations_preserve_state` |
| `metadata.rsync_directory_mtime` |
| `fs.open_offsets_eof` |

<a id="group-199"></a>

#### integration--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.directory_publish_cold` |
| `data.manifest_first_read` |

<a id="group-200"></a>

#### joint-publication--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `meta.swap_layered` |

<a id="group-201"></a>

#### joint-publication--dual.local-read.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |
| `client2` | local-read-cache |

| Case（展开顺序） |
| --- |
| `meta.swap_local` |

<a id="group-202"></a>

#### joint-publication--dual.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.hot_replace` |
| `data.hot_replace_held` |

<a id="group-203"></a>

#### joint-publication--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.publish_positive` |
| `meta.publish_negative` |
| `meta.swap_plain` |

<a id="group-204"></a>

#### joint-publication--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.publish_add` |
| `meta.publish_delete` |
| `meta.publish_edit` |
| `meta.publish_first` |
| `data.overlap_serial` |
| `meta.publish_peer_changes` |

## Case 覆盖索引

| Case | 正式 Group 是否选用 | Group |
| --- | --- | --- |
| `cache.joint_remote_capacity_cycle` | 已选择 | [managed/distributed-cache/integration.yaml/bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle](#group-131) |
| `cache.joint_remote_delete_recreate` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_delete_recreate](#group-105)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-135) |
| `cache.joint_remote_direct_read` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_direct_read](#group-106)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-136)<br>[managed/distributed-cache/integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-158) |
| `cache.joint_remote_fill_write_read` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_fill_write_read](#group-107)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-137)<br>[managed/distributed-cache/integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-159) |
| `cache.joint_remote_lazy_fill_read` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-112)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-134)<br>[managed/distributed-cache/integration.yaml/smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-157) |
| `cache.joint_remote_node_read` | 已选择 | [managed/distributed-cache/integration.yaml/node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-151) |
| `cache.joint_remote_overwrite_refresh` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-108)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-138) |
| `cache.joint_remote_remount_persistence` | 已选择 | [managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-139) |
| `cache.joint_remote_rename_visibility` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_rename_visibility](#group-109)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-140) |
| `cache.joint_remote_repeated_hit` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_repeated_hit](#group-110)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-141)<br>[managed/distributed-cache/integration.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-160) |
| `cache.joint_remote_truncate_refresh` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--joint-fill--cache.joint_remote_truncate_refresh](#group-111)<br>[managed/distributed-cache/integration.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-142) |
| `cache.joint_remote_writeback_flush` | 已选择 | [managed/distributed-cache/integration.yaml/integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-143) |
| `cache.joint_remote_writeback_flushed_restart` | 已选择 | [managed/distributed-cache/integration.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-161) |
| `cache.joint_remote_writeback_pending_restart` | 已选择 | [managed/distributed-cache/integration.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-162) |
| `cache.layered_path_isolation` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.layered-cache](#group-5) |
| `cache.layered_peer_handoff` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.layered-cache](#group-5) |
| `cache.layered_read` | 已选择 | [managed/client/cache.yaml/local-remote-cache--single.layered-cache](#group-21) |
| `cache.local_disk_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-read.stage-on](#group-10)<br>[managed/client/same-host.yaml/full--single.local-read.stage-on](#group-95)<br>[managed/client/same-host.yaml/standard--single.local-read.stage-on](#group-102)<br>[managed/cluster-specific/16-tikv.yaml/integration--local-disk-cache-cto](#group-113) |
| `cache.local_disk_writeback_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-writeback.all-suffixes](#group-15)<br>[managed/cluster-specific/16-tikv.yaml/integration--local-disk-cache-writeback](#group-114) |
| `cache.local_stage_remote_fill_false_cto_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-11)<br>[managed/cluster-specific/16-tikv.yaml/integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-115)<br>[managed/distributed-cache/integration.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-149) |
| `cache.local_stage_remote_fill_false_writeback_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-13) |
| `cache.local_stage_remote_fill_true_cto_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-12)<br>[managed/cluster-specific/16-tikv.yaml/integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-116)<br>[managed/distributed-cache/integration.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-150) |
| `cache.local_stage_remote_fill_true_writeback_read` | 已选择 | [managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-14) |
| `cache.member_outage_overwrite_visibility` | 已选择 | [managed/distributed-cache/integration.yaml/fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-132) |
| `cache.member_outage_read` | 已选择 | [managed/distributed-cache/integration.yaml/fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-133) |
| `cache.no_cache_read` | 已选择 | [managed/client/cache.yaml/integration--single.no-cache.stage-on](#group-16)<br>[managed/cluster-specific/16-tikv.yaml/integration--no-cache](#group-117)<br>[managed/cluster-specific/16-tikv.yaml/smoke--no-cache](#group-126) |
| `cache.refresh_layered_cycles` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.layered-cache](#group-5) |
| `cache.refresh_layered_recreate` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.layered-cache](#group-5) |
| `cache.refresh_layered_replace` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.layered-cache](#group-5) |
| `cache.refresh_local_cycles` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.local-read.stage-on](#group-6) |
| `cache.refresh_local_overwrite` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.local-read.stage-on](#group-6) |
| `cache.refresh_local_recreate` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.local-read.stage-on](#group-6) |
| `cache.refresh_remote_cycles` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-9) |
| `cache.refresh_remote_replace` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-9) |
| `cache.refresh_remote_shorten` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-9) |
| `cache.refresh_writeback_replace` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.local-writeback.all-suffixes](#group-7) |
| `cache.refresh_writeback_shorten` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.local-writeback.all-suffixes](#group-7) |
| `cache.remote_group_isolation` | 已选择 | [managed/distributed-cache/integration.yaml/peer-cache--dual.split-remote.cto--cache.remote_group_isolation](#group-155) |
| `cache.remote_lazy_reuse` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.shared-remote.fill-on-read](#group-8) |
| `cache.remote_node_reuse` | 已选择 | [managed/distributed-cache/integration.yaml/peer-cache--dual.isolated-remote.fill-on-read--cache.remote_node_reuse](#group-152) |
| `cache.remote_path_isolation` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-9)<br>[managed/distributed-cache/integration.yaml/peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation](#group-153) |
| `cache.remote_peer_handoff` | 已选择 | [managed/client/cache.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-9)<br>[managed/distributed-cache/integration.yaml/peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff](#group-154) |
| `cache.remote_read` | 已选择 | [managed/client/cache.yaml/integration--single.shared-remote.fill-on-write](#group-18)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-reader--cache.remote_read](#group-119)<br>[managed/distributed-cache/integration.yaml/isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-148) |
| `cache.remote_read_fill_false` | 已选择 | [managed/client/cache.yaml/integration--single.shared-remote.fill-on-read](#group-17)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-118)<br>[managed/distributed-cache/integration.yaml/isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-147) |
| `cache.remote_writeback_read` | 已选择 | [managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-19)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-20) |
| `cache_node.capacity_ratio_configuration` | 已选择 | [managed/distributed-cache/capacity.yaml/integration--capacity](#group-127) |
| `cache_node.free_space_threshold_10pct` | 已选择 | [managed/distributed-cache/capacity.yaml/privileged-integration--threshold-10pct](#group-129) |
| `cache_node.free_space_threshold_5pct` | 已选择 | [managed/distributed-cache/capacity.yaml/privileged-integration--threshold-5pct](#group-130) |
| `cache_node.member_delete` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-104)<br>[managed/distributed-cache/member.yaml/integration--members](#group-163) |
| `cache_node.member_leave` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-104)<br>[managed/distributed-cache/member.yaml/integration--members](#group-163) |
| `cache_node.member_list` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-104)<br>[managed/distributed-cache/member.yaml/integration--members](#group-163) |
| `cache_node.member_unlock` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-104)<br>[managed/distributed-cache/member.yaml/integration--members](#group-163) |
| `cache_node.member_weight` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-104)<br>[managed/distributed-cache/member.yaml/integration--members](#group-163) |
| `cache_node.multi_cache_dirs_initialization` | 已选择 | [managed/distributed-cache/capacity.yaml/integration--directories](#group-128) |
| `cache_node.multi_dir_independent_status` | 已选择 | [managed/distributed-cache/capacity.yaml/integration--directories](#group-128) |
| `cache_node.multi_dir_size_ratio_initialization` | 已选择 | [managed/distributed-cache/capacity.yaml/integration--capacity](#group-127) |
| `cache_node.sigkill_restart` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-104)<br>[managed/distributed-cache/member.yaml/integration--members](#group-163) |
| `cache_node.sigterm_restart` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-104)<br>[managed/distributed-cache/member.yaml/integration--members](#group-163) |
| `cache_node.start_conf` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--cache-members](#group-104)<br>[managed/distributed-cache/member.yaml/integration--members](#group-163) |
| `data.alias_append_after_cut` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.writeback-plain-layered](#group-43) |
| `data.alias_patch_refresh` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.append_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `data.chunk_boundary_partial_overwrite` | 已选择 | [managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `data.chunk_cache_matrix` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.local-read.stage-off](#group-28)<br>[managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix](#group-29) |
| `data.chunk_cut_regrow` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.writeback-plain-layered](#group-43) |
| `data.close_only_crash_diagnostic` | 已选择 | [managed/client/recovery.yaml/diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-76)<br>[managed/client/recovery.yaml/diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-78)<br>[managed/client/recovery.yaml/diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-80)<br>[managed/client/recovery.yaml/diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-82) |
| `data.close_to_open_append_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-37)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-38)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-39)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-40) |
| `data.close_to_open_chunk_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-37)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-38)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-39)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-40) |
| `data.close_to_open_extend_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-37)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-38)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-39)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-40) |
| `data.close_to_open_overwrite_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-37)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-38)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-39)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-40) |
| `data.close_to_open_shrink_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-37)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-38)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-39)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-40) |
| `data.close_to_open_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[attached/filesystem.yaml/quick--dual-client](#group-3)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-33)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-34)<br>[managed/client/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-35)<br>[managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-37)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-38)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-39)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-40)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/quick--dual.no-cache.stage-off](#group-98)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `data.deep_tree_move` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.disjoint_pwrite` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `data.empty_peer_rewrite` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.fdatasync_open_crash_recovery` | 已选择 | [managed/client/recovery.yaml/fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-86) |
| `data.fdatasync_replace` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.writeback-plain-layered](#group-43) |
| `data.fsync_crash_recovery` | 已选择 | [managed/client/recovery.yaml/fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-84)<br>[managed/client/recovery.yaml/fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-85)<br>[managed/client/recovery.yaml/fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-87)<br>[managed/client/recovery.yaml/fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-88) |
| `data.fsync_two_readers` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.fsync_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[attached/filesystem.yaml/quick--dual-client](#group-3)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-34)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/consistency.yaml/smoke--dual.no-cache.stage-on](#group-69)<br>[managed/client/core-matrix.yaml/core-matrix--dual.layered-cache](#group-70)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-read.stage-off](#group-71)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-writeback.all-suffixes](#group-72)<br>[managed/client/core-matrix.yaml/core-matrix--dual.no-cache.stage-on](#group-73)<br>[managed/client/core-matrix.yaml/core-matrix--dual.shared-remote.fill-on-write](#group-74)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/quick--dual.no-cache.stage-off](#group-98)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `data.generation_invalidation_matrix` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-27)<br>[managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-31) |
| `data.hardlink_inode_coherence` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `data.hardlink_open_fd_lifecycle` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `data.held_alias_rename` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.writeback-plain-layered](#group-43) |
| `data.hot_replace` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--dual.local-writeback.all-suffixes](#group-202) |
| `data.hot_replace_held` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--dual.local-writeback.all-suffixes](#group-202) |
| `data.linked_name_reuse` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.manifest_first_read` | 已选择 | [managed/filesystem/publication.yaml/integration--triple.no-cache.stage-off](#group-199) |
| `data.mixed_seam_swap` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.mixed_tail_handoff` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.writeback-plain-layered](#group-43) |
| `data.multi_reader_visibility` | 已选择 | [managed/client/consistency.yaml/multi-reader--triple.no-cache.stage-off](#group-67)<br>[managed/cluster-specific/16-tikv.yaml/integration--three-clients](#group-125) |
| `data.negative_alias_publish` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.writeback-plain-layered](#group-43) |
| `data.open_unsynced_crash_diagnostic` | 已选择 | [managed/client/recovery.yaml/diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-77)<br>[managed/client/recovery.yaml/diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-79)<br>[managed/client/recovery.yaml/diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-81)<br>[managed/client/recovery.yaml/diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-83) |
| `data.overlap_ranges` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.overlap_serial` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-204) |
| `data.overwrite` | 已选择 | [attached/filesystem.yaml/integration--single-client](#group-2)<br>[attached/filesystem.yaml/smoke--single-client](#group-4)<br>[managed/client/cache.yaml/integration--single.local-read.stage-on](#group-10)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-11)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-12)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-13)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-14)<br>[managed/client/cache.yaml/integration--single.local-writeback.all-suffixes](#group-15)<br>[managed/client/cache.yaml/integration--single.no-cache.stage-on](#group-16)<br>[managed/client/cache.yaml/integration--single.shared-remote.fill-on-read](#group-17)<br>[managed/client/cache.yaml/integration--single.shared-remote.fill-on-write](#group-18)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-19)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-20)<br>[managed/client/same-host.yaml/full--single.no-cache.stage-off](#group-96)<br>[managed/client/same-host.yaml/smoke--single.no-cache.stage-off](#group-100) |
| `data.overwrite_read_race` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.overwrite_reopen_visibility` | 已选择 | [managed/client/consistency.yaml/close-to-open--dual.local-read.stage-off](#group-37)<br>[managed/client/consistency.yaml/close-to-open--dual.local-writeback.default-suffix](#group-38)<br>[managed/client/consistency.yaml/close-to-open--dual.no-cache.stage-on](#group-39)<br>[managed/client/consistency.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-40) |
| `data.overwrite_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[attached/filesystem.yaml/quick--dual-client](#group-3)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-26)<br>[managed/client/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-36)<br>[managed/client/core-matrix.yaml/core-matrix--dual.layered-cache](#group-70)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-read.stage-off](#group-71)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-writeback.all-suffixes](#group-72)<br>[managed/client/core-matrix.yaml/core-matrix--dual.no-cache.stage-on](#group-73)<br>[managed/client/core-matrix.yaml/core-matrix--dual.shared-remote.fill-on-write](#group-74)<br>[managed/client/core-matrix.yaml/core-matrix--dual.writer-no-cache.reader-shared-remote](#group-75)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/quick--dual.no-cache.stage-off](#group-98)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `data.recreate_dual_write` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.recreate_held_updates` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.regrow_cycles` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.remote_cache_overwrite_visibility` | 已选择 | [managed/client/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-26)<br>[managed/client/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-36)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-120)<br>[managed/distributed-cache/integration.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-144) |
| `data.remote_shared_cache_overwrite_visibility` | 已选择 | [managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[managed/client/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-35)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-121)<br>[managed/distributed-cache/integration.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-145) |
| `data.remount_persistence` | 已选择 | [managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/recovery--dual.no-cache.stage-off](#group-99) |
| `data.rename_held_write` | 已选择 | [managed/filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-191) |
| `data.rename_open_fd_persistence` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `data.reopen_quiet` | 已选择 | [managed/filesystem/publication.yaml/integration--dual.local-read.stage-off--data.reopen_quiet](#group-188)<br>[managed/filesystem/publication.yaml/integration--dual.no-cache.stage-off--data.reopen_quiet](#group-192)<br>[managed/filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write--data.reopen_quiet](#group-196) |
| `data.reopen_sample` | 已选择 | [managed/filesystem/publication.yaml/integration--dual.local-read.stage-off--data.reopen_sample](#group-189)<br>[managed/filesystem/publication.yaml/integration--dual.no-cache.stage-off--data.reopen_sample](#group-193)<br>[managed/filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write--data.reopen_sample](#group-197) |
| `data.replace_alias_race` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.replace_held_updates` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.replace_linked_pair` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.rotate_then_patch` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.same_page_writes` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.seam_handoff` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.seeded_boundary_patches` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.serial_strict_matrix` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25) |
| `data.shrink_prefix_race` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.shrink_read_race` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.shrink_sparse_patch` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.size_transition_matrix` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[managed/client/consistency.yaml/cache-consistency--dual.no-cache.stage-off](#group-24) |
| `data.sliding_handoff` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.sparse_double_seam` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.writeback-plain-layered](#group-43) |
| `data.sparse_seek_write` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `data.symlink_semantics` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `data.sync_rename_close` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.writeback-plain-layered](#group-43) |
| `data.truncate_append_continuous_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/continuous--dual.no-cache.stage-off](#group-164) |
| `data.truncate_append_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `data.truncate_extend_zero_fill` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `data.truncate_open_fd_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `data.truncate_patch_cycles` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `data.truncate_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[attached/filesystem.yaml/quick--dual-client](#group-3)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/core-matrix.yaml/core-matrix--dual.layered-cache](#group-70)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-read.stage-off](#group-71)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-writeback.all-suffixes](#group-72)<br>[managed/client/core-matrix.yaml/core-matrix--dual.no-cache.stage-on](#group-73)<br>[managed/client/core-matrix.yaml/core-matrix--dual.shared-remote.fill-on-write](#group-74)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/quick--dual.no-cache.stage-off](#group-98)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `data.two_writer_truncate_append` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-32)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-54)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-55)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-56)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-57)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-58)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-59)<br>[managed/client/consistency.yaml/metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-60) |
| `data.unlink_open_fd` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `data.unlink_recreate_immediate` | 已选择 | [managed/client/core-matrix.yaml/core-matrix--dual.layered-cache](#group-70)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-read.stage-off](#group-71)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-writeback.all-suffixes](#group-72)<br>[managed/client/core-matrix.yaml/core-matrix--dual.no-cache.stage-on](#group-73)<br>[managed/client/core-matrix.yaml/core-matrix--dual.shared-remote.fill-on-write](#group-74)<br>[managed/filesystem/publication.yaml/integration--dual.local-read.stage-off](#group-187)<br>[managed/filesystem/publication.yaml/integration--dual.local-writeback.all-suffixes](#group-190)<br>[managed/filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-191)<br>[managed/filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write](#group-195) |
| `data.unlink_recreate_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[attached/filesystem.yaml/quick--dual-client](#group-3)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-26)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-33)<br>[managed/client/consistency.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-36)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/quick--dual.no-cache.stage-off](#group-98)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `data.write_during_read_consistency` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165)<br>[managed/filesystem/basic-operations.yaml/regression--dual.no-cache.stage-off](#group-177) |
| `data.writeback_recreate_inode` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-30) |
| `data.writeback_remote_persistence` | 已选择 | [managed/client/recovery.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-89) |
| `data.writeback_rename_held_fd` | 已选择 | [managed/client/consistency.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-30) |
| `data.writeback_rename_publish` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23) |
| `data.writeback_restart_recovery` | 已选择 | [managed/client/recovery.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-90)<br>[managed/client/recovery.yaml/writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-92) |
| `data.writeback_stale_stage_no_replay` | 已选择 | [managed/client/recovery.yaml/integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-91)<br>[managed/client/recovery.yaml/writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-93) |
| `data.writer_return` | 已选择 | [managed/client/consistency.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-41)<br>[managed/client/consistency.yaml/data-transitions--triple.no-cache.stage-off](#group-42) |
| `dirstat.basic_delta_matrix` | 已选择 | [managed/filesystem/management.yaml/accounting--dirstat-control](#group-179)<br>[managed/filesystem/management.yaml/integration--dirstat-control](#group-180) |
| `dirstat.recursive_reconcile` | 已选择 | [managed/filesystem/management.yaml/accounting--dirstat-control](#group-179)<br>[managed/filesystem/management.yaml/integration--dirstat-control](#group-180) |
| `dirstat.rename_accounting` | 已选择 | [managed/filesystem/management.yaml/accounting--dirstat-control](#group-179)<br>[managed/filesystem/management.yaml/integration--dirstat-control](#group-180) |
| `fs.cross_parent_lifecycle` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--single.no-cache.stage-off](#group-171) |
| `fs.directory_failure_integrity` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--single.no-cache.stage-off](#group-171) |
| `fs.failed_operations_preserve_state` | 已选择 | [managed/filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-198) |
| `fs.name_byte_boundary` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-boundaries--single.no-cache.stage-off](#group-169) |
| `fs.open_offsets_eof` | 已选择 | [managed/filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-198) |
| `fs.rename_nonempty_integrity` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-integrity--single.no-cache.stage-off](#group-173) |
| `fs.smoke` | 已选择 | [attached/filesystem.yaml/integration--single-client](#group-2)<br>[attached/filesystem.yaml/smoke--single-client](#group-4)<br>[managed/client/cache.yaml/integration--single.local-read.stage-on](#group-10)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-read](#group-11)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.fill-on-write](#group-12)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-off](#group-13)<br>[managed/client/cache.yaml/integration--single.local-stage-shared-remote.writeback-fill-on](#group-14)<br>[managed/client/cache.yaml/integration--single.local-writeback.all-suffixes](#group-15)<br>[managed/client/cache.yaml/integration--single.no-cache.stage-on](#group-16)<br>[managed/client/cache.yaml/integration--single.shared-remote.fill-on-read](#group-17)<br>[managed/client/cache.yaml/integration--single.shared-remote.fill-on-write](#group-18)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-off](#group-19)<br>[managed/client/cache.yaml/integration--single.shared-remote.writeback-fill-on](#group-20)<br>[managed/client/same-host.yaml/full--single.no-cache.stage-off](#group-96)<br>[managed/client/same-host.yaml/smoke--single.no-cache.stage-off](#group-100) |
| `fs.symlink_failure_lifecycle` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-boundaries--single.no-cache.stage-off](#group-169) |
| `io.block_size_integrity_matrix` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `io.random_sequential_pattern_matrix` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `meta.batch_namespace_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `meta.cross_parent_replace_read` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-parallel--triple.no-cache.stage-off](#group-175) |
| `meta.cross_parent_reuse` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-parallel--triple.no-cache.stage-off](#group-175) |
| `meta.cross_parent_subtree` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-integrity--triple.no-cache.stage-off](#group-174) |
| `meta.deep_path_functionality` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `meta.directory_publish_cold` | 已选择 | [managed/filesystem/publication.yaml/integration--triple.no-cache.stage-off](#group-199) |
| `meta.directory_publish_participant` | 已选择 | [managed/filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-191)<br>[managed/filesystem/publication.yaml/integration--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-194) |
| `meta.directory_tree_rename_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/consistency.yaml/regression--dual.shared-remote.fill-on-write](#group-68) |
| `meta.exclusive_create_race` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-races--triple.no-cache.stage-off](#group-176) |
| `meta.file_directory_race` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-parallel--triple.no-cache.stage-off](#group-175) |
| `meta.mkdir_race` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-parallel--triple.no-cache.stage-off](#group-175) |
| `meta.negative_dentry_create_publish` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-61)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-62)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-63)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-64)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-65)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-66)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `meta.negative_dentry_rename_publish` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.reader-fuse-metadata-off](#group-44)<br>[managed/client/consistency.yaml/integration--dual.no-cache.reader-vfs-dentry-off](#group-45)<br>[managed/client/consistency.yaml/integration--dual.no-cache.reader-vfs-inode-attr-off](#group-46)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-61)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-62)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-63)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-64)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-65)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-66) |
| `meta.parallel_create_unlink` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-parallel--triple.no-cache.stage-off](#group-175) |
| `meta.parallel_rename` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-parallel--triple.no-cache.stage-off](#group-175) |
| `meta.publish_add` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-204) |
| `meta.publish_delete` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-204) |
| `meta.publish_edit` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-204) |
| `meta.publish_first` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-204) |
| `meta.publish_negative` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-203) |
| `meta.publish_peer_changes` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-204) |
| `meta.publish_positive` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-203) |
| `meta.readdir_mutation` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `meta.readdir_pagination_large_dir` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `meta.remote_cache_rename_overwrite_atomicity` | 已选择 | [managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[managed/client/consistency.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-35)<br>[managed/cluster-specific/16-tikv.yaml/integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-122)<br>[managed/distributed-cache/integration.yaml/isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-146) |
| `meta.remote_metadata_matrix` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-25)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.fill-on-write](#group-48)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-49)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-50)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-off](#group-51)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-52)<br>[managed/client/consistency.yaml/metadata-cache--dual.shared-remote.reader-vfs-off](#group-53)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.default-suffix](#group-61)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-62)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-63)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-64)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-65)<br>[managed/client/consistency.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-66)<br>[managed/distributed-cache/integration.yaml/remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-156) |
| `meta.rename_overwrite_atomicity` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-read.stage-off](#group-22)<br>[managed/client/consistency.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-23)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-read.stage-off](#group-33)<br>[managed/client/consistency.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-34)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `meta.rename_recreate_old_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `meta.rename_unlink_race` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-races--triple.no-cache.stage-off](#group-176) |
| `meta.rename_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[attached/filesystem.yaml/quick--dual-client](#group-3)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47)<br>[managed/client/consistency.yaml/smoke--dual.no-cache.stage-on](#group-69)<br>[managed/client/core-matrix.yaml/core-matrix--dual.layered-cache](#group-70)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-read.stage-off](#group-71)<br>[managed/client/core-matrix.yaml/core-matrix--dual.local-writeback.all-suffixes](#group-72)<br>[managed/client/core-matrix.yaml/core-matrix--dual.no-cache.stage-on](#group-73)<br>[managed/client/core-matrix.yaml/core-matrix--dual.shared-remote.fill-on-write](#group-74)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/quick--dual.no-cache.stage-off](#group-98)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101) |
| `meta.replace_open_snapshot` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-boundaries--dual.no-cache.stage-off](#group-168) |
| `meta.single_dir_create_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/consistency.yaml/integration--dual.no-cache.stage-on](#group-47) |
| `meta.swap_layered` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--dual.layered-cache](#group-200) |
| `meta.swap_local` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--dual.local-read.stage-on](#group-201) |
| `meta.swap_plain` | 已选择 | [managed/filesystem/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-203) |
| `meta.unlink_open_race` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--dual.no-cache.stage-off](#group-170) |
| `meta.warm_exclusive_create` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-parallel--triple.no-cache.stage-off](#group-175) |
| `meta.warm_tree_replacement` | 已选择 | [managed/filesystem/publication.yaml/integration--dual.layered-cache](#group-186)<br>[managed/filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-191) |
| `metadata.access_revocation` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--dual.no-cache.stage-off](#group-170) |
| `metadata.alias_permission` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--dual.no-cache.stage-off](#group-170) |
| `metadata.creation_mask` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--dual.no-cache.stage-off](#group-170) |
| `metadata.cross_client_manifest_10k` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `metadata.ctime_cross_client` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-167) |
| `metadata.denied_mutations` | 已选择 | [managed/filesystem/basic-operations.yaml/namespace-integrity--dual.no-cache.stage-off](#group-172) |
| `metadata.directory_access_cycle` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-boundaries--dual.no-cache.stage-off](#group-168) |
| `metadata.directory_attr_roundtrip` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-167) |
| `metadata.group_mask` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--dual.no-cache.stage-off](#group-170) |
| `metadata.mtime_cross_client` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-167) |
| `metadata.permission_change_visibility` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--three-clients](#group-125)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-167) |
| `metadata.readdir_stat_manifest_consistency` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-167) |
| `metadata.rename_overwrite_identity` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/same-host.yaml/full--triple.no-cache.stage-off](#group-97)<br>[managed/client/same-host.yaml/standard--triple.no-cache.stage-off](#group-103)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-167) |
| `metadata.replace_permission` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--dual.no-cache.stage-off](#group-170) |
| `metadata.rsync_directory_mtime` | 已选择 | [managed/filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-198) |
| `metadata.rsync_incremental` | 已选择 | [managed/filesystem/basic-operations.yaml/tools--dual.no-cache.stage-off](#group-178) |
| `metadata.rsync_small_file_dataset` | 已选择 | [managed/filesystem/basic-operations.yaml/tools--dual.no-cache.stage-off](#group-178) |
| `metadata.setgid_directory` | 已选择 | [managed/filesystem/basic-operations.yaml/metadata-p0--dual.no-cache.stage-off](#group-170) |
| `metadata.tar_backup_restore` | 已选择 | [managed/filesystem/basic-operations.yaml/regression--dual.no-cache.stage-off](#group-177)<br>[managed/filesystem/basic-operations.yaml/tools--dual.no-cache.stage-off](#group-178) |
| `metadata.three_client_convergence` | 已选择 | [managed/client/same-host.yaml/full--triple.no-cache.stage-off](#group-97)<br>[managed/client/same-host.yaml/standard--triple.no-cache.stage-off](#group-103)<br>[managed/cluster-specific/16-tikv.yaml/integration--three-clients](#group-125)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-167) |
| `metadata.unlink_recreate_identity` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--triple.no-cache.stage-off](#group-167) |
| `mount_subdir.bidirectional_visibility` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--subdir-scope](#group-124)<br>[managed/filesystem/management.yaml/integration--subdir-scope](#group-183) |
| `mount_subdir.nested_mapping` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--subdir-nested](#group-123)<br>[managed/filesystem/management.yaml/integration--subdir-nested](#group-182) |
| `mount_subdir.remount_persistence` | 已选择 | [managed/filesystem/management.yaml/integration--subdir-scope](#group-183) |
| `mount_subdir.rename_boundary_visibility` | 已选择 | [managed/cluster-specific/16-tikv.yaml/integration--subdir-nested](#group-123)<br>[managed/filesystem/management.yaml/integration--subdir-nested](#group-182) |
| `quota.cross_directory_move_accounting` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-181) |
| `quota.fs_capacity_boundary` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-181) |
| `quota.fs_inode_boundary` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-181) |
| `quota.mutation_reclaim_matrix` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-181) |
| `quota.subdir_capacity_inode_matrix` | 已选择 | [managed/filesystem/management.yaml/integration--quota-control](#group-181) |
| `trash.delete_restore_integrity` | 已选择 | [managed/filesystem/management.yaml/integration--trash-control](#group-184) |
| `warmup.directory_filelist_matrix` | 已选择 | [managed/filesystem/management.yaml/integration--warmup-control](#group-185) |
| `xattr.cross_client_visibility` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/client/same-host.yaml/full--dual.no-cache.stage-off](#group-94)<br>[managed/client/same-host.yaml/standard--dual.no-cache.stage-off](#group-101)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `xattr.cross_directory_move_preservation` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `xattr.hardlink_inode_sharing` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `xattr.large_value_boundary` | 已选择 | [attached/filesystem.yaml/integration--single-client](#group-2)<br>[managed/filesystem/basic-operations.yaml/integration--single.no-cache.stage-off](#group-166) |
| `xattr.lifecycle_matrix` | 已选择 | [attached/filesystem.yaml/integration--single-client](#group-2)<br>[managed/filesystem/basic-operations.yaml/integration--single.no-cache.stage-off](#group-166) |
| `xattr.namespace_mutation_matrix` | 已选择 | [attached/filesystem.yaml/integration--single-client](#group-2)<br>[managed/filesystem/basic-operations.yaml/integration--single.no-cache.stage-off](#group-166) |
| `xattr.rename_preservation` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `xattr.truncate_preservation` | 已选择 | [attached/filesystem.yaml/integration--cross-client](#group-1)<br>[managed/filesystem/basic-operations.yaml/integration--dual.no-cache.stage-off](#group-165) |
| `xattr.unlink_recreate_isolation` | 已选择 | [attached/filesystem.yaml/integration--single-client](#group-2)<br>[managed/filesystem/basic-operations.yaml/integration--single.no-cache.stage-off](#group-166) |
