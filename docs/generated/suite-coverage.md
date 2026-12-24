# 正式 Suite 覆盖清单

> 本清单由配置自动生成。v4 矩阵按正式参考环境筛选缓存路径。更新用 `go run ./cmd/dingofs-test-runner-suite-doc`，校验用 `go run ./cmd/dingofs-test-runner-suite-doc --check`。

查 Run 范围、资源和权限，见[入口索引](suite-index.md)。按预设查适用用例，见[客户端预设与 Case 覆盖矩阵](#客户端预设与-case-覆盖矩阵)。按测试目标选择入口，见[套件选择指南](../suite-selection.md)。按用例 ID 查所属 Group，见[Case 覆盖索引](#case-覆盖索引)。

48 份配置定义了 73 个 Suite 和 262 个 Group。按每个 Group 计一次，共 688 个用例实例，选用了 240 个不同 Case（共注册 240 个）。

全部已注册 Case 均被正式 Group 选用。

## Suite 总览

选择 Suite 名称可查看成员 Group。同一 Case 被两个 Group 选用，在该 Suite 中计为两个实例。


### application

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `application/tools.yaml` | [tools](#suite-1) | 1 | 3 |

### cache

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `cache/capacity.yaml` | [integration](#suite-2) | 2 | 4 |
| `cache/capacity.yaml` | [privileged-integration](#suite-3) | 2 | 2 |
| `cache/eviction.yaml` | [bounded-capacity](#suite-4) | 1 | 1 |
| `cache/fallback.yaml` | [fault](#suite-5) | 2 | 2 |
| `cache/fill-policy.yaml` | [integration](#suite-6) | 10 | 10 |
| `cache/fill-policy.yaml` | [isolated-clients](#suite-7) | 7 | 7 |
| `cache/fill-policy.yaml` | [node-read](#suite-8) | 1 | 1 |
| `cache/fill-policy.yaml` | [smoke](#suite-9) | 4 | 4 |
| `cache/invalidation.yaml` | [cache-refresh](#suite-10) | 5 | 16 |
| `cache/isolation.yaml` | [peer-cache](#suite-11) | 4 | 4 |
| `cache/layered.yaml` | [cache-layered-read](#suite-12) | 1 | 1 |
| `cache/local-hit.yaml` | [local-read](#suite-13) | 1 | 1 |
| `cache/member-lifecycle.yaml` | [integration](#suite-14) | 19 | 26 |
| `cache/member-lifecycle.yaml` | [smoke](#suite-15) | 1 | 1 |
| `cache/member.yaml` | [integration](#suite-16) | 1 | 8 |
| `cache/node-startup.yaml` | [node-startup](#suite-17) | 3 | 6 |
| `cache/read-path.yaml` | [cache-read-path](#suite-18) | 11 | 33 |
| `cache/startup-compatibility.yaml` | [startup-compatibility](#suite-19) | 12 | 12 |
| `cache/startup-recovery.yaml` | [startup-recovery](#suite-20) | 2 | 3 |

### consistency

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `consistency/client-p0.yaml` | [client-p0](#suite-21) | 5 | 9 |
| `consistency/close-to-open.yaml` | [close-to-open](#suite-22) | 5 | 35 |
| `consistency/concurrent.yaml` | [continuous](#suite-23) | 1 | 1 |
| `consistency/convergence.yaml` | [integration](#suite-24) | 1 | 3 |
| `consistency/links-and-attributes.yaml` | [convergence](#suite-25) | 1 | 2 |
| `consistency/links-and-attributes.yaml` | [links](#suite-26) | 1 | 4 |
| `consistency/links-and-attributes.yaml` | [metadata](#suite-27) | 1 | 3 |
| `consistency/links-and-attributes.yaml` | [quick](#suite-28) | 1 | 6 |
| `consistency/metadata-isolation.yaml` | [remote-metadata](#suite-29) | 1 | 1 |
| `consistency/metadata.yaml` | [diagnostics](#suite-30) | 9 | 18 |
| `consistency/metadata.yaml` | [metadata-cache](#suite-31) | 13 | 13 |
| `consistency/metadata.yaml` | [metadata-single](#suite-32) | 6 | 18 |
| `consistency/multi-reader.yaml` | [multi-reader](#suite-33) | 1 | 1 |
| `consistency/namespace.yaml` | [integration](#suite-34) | 4 | 26 |
| `consistency/namespace.yaml` | [smoke](#suite-35) | 1 | 2 |
| `consistency/namespace.yaml` | [smoke-io](#suite-36) | 1 | 4 |
| `consistency/publication.yaml` | [joint-publication](#suite-37) | 5 | 15 |
| `consistency/visibility.yaml` | [cache-baseline](#suite-38) | 4 | 10 |
| `consistency/visibility.yaml` | [cache-consistency](#suite-39) | 11 | 37 |
| `consistency/visibility.yaml` | [cache-smoke](#suite-40) | 4 | 12 |
| `consistency/visibility.yaml` | [cross-client-visibility](#suite-41) | 6 | 26 |
| `consistency/visibility.yaml` | [regression](#suite-42) | 3 | 3 |
| `consistency/visibility.yaml` | [reopen-and-manifest](#suite-43) | 1 | 2 |
| `consistency/visibility.yaml` | [visibility](#suite-44) | 3 | 7 |

### data

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `data/concurrent-io.yaml` | [data-transitions](#suite-45) | 3 | 47 |
| `data/integrity.yaml` | [integrity](#suite-46) | 2 | 4 |
| `data/overwrite.yaml` | [smoke](#suite-47) | 1 | 2 |
| `data/read-write.yaml` | [cache-file-io](#suite-48) | 10 | 40 |

### filesystem

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `filesystem/attribute.yaml` | [metadata-boundaries](#suite-49) | 2 | 4 |
| `filesystem/existing-mounts.yaml` | [integration](#suite-50) | 2 | 58 |
| `filesystem/existing-mounts.yaml` | [quick](#suite-51) | 1 | 6 |
| `filesystem/existing-mounts.yaml` | [smoke](#suite-52) | 1 | 2 |
| `filesystem/file.yaml` | [integration](#suite-53) | 3 | 27 |
| `filesystem/file.yaml` | [regression](#suite-54) | 2 | 6 |
| `filesystem/namespace.yaml` | [namespace-integrity](#suite-55) | 3 | 3 |
| `filesystem/namespace.yaml` | [namespace-parallel](#suite-56) | 1 | 7 |
| `filesystem/namespace.yaml` | [namespace-races](#suite-57) | 1 | 2 |
| `filesystem/permission.yaml` | [metadata-p0](#suite-58) | 2 | 9 |
| `filesystem/publication.yaml` | [integration](#suite-59) | 14 | 20 |

### management

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `management/client-startup-binary.yaml` | [client-startup-binary](#suite-60) | 2 | 4 |
| `management/client-startup.yaml` | [client-startup](#suite-61) | 3 | 6 |
| `management/dirstat.yaml` | [accounting](#suite-62) | 1 | 3 |
| `management/quota.yaml` | [integration](#suite-63) | 1 | 5 |
| `management/subdir.yaml` | [integration](#suite-64) | 2 | 4 |
| `management/trash.yaml` | [integration](#suite-65) | 1 | 1 |
| `management/warmup.yaml` | [integration](#suite-66) | 1 | 1 |

### recovery

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `recovery/cache-restart.yaml` | [writeback-recovery](#suite-67) | 2 | 2 |
| `recovery/client-crash.yaml` | [fault](#suite-68) | 5 | 5 |
| `recovery/crash-diagnostics.yaml` | [diagnostics](#suite-69) | 8 | 8 |
| `recovery/remount.yaml` | [remount](#suite-70) | 1 | 1 |
| `recovery/writeback.yaml` | [integration](#suite-71) | 3 | 3 |
| `recovery/writeback.yaml` | [recovery](#suite-72) | 3 | 3 |
| `recovery/writeback.yaml` | [writeback-limited](#suite-73) | 2 | 2 |

## 客户端预设与 Case 覆盖矩阵

从客户端参数库读取 44 个预设。按参考环境筛选后的 Suite 任务和 Case 实际绑定的角色统计，同一预设下的 Case 按 ID 去重。这里只展示计划覆盖，执行结果和命中路径需查本次报告。

### 远程缓存组合

只统计两份远程参数库中开启暂存的基础组合。括号内为关联的 Case 数，空格表示尚未定义该预设。见[空缺组合评估](../../configs/profiles/clients/README.md#空缺组合评估)。

| 本地模式 | 写时填充 | 写回 | 共享组 | 独立组 |
| --- | --- | --- | --- | --- |
| 分层缓存 | 开 | 关 | [`local-and-remote-cache`](#preset-local-and-remote-cache)（36） | — |
| 分层缓存 | 开 | 开 | — | — |
| 分层缓存 | 关 | 关 | — | — |
| 分层缓存 | 关 | 开 | — | — |
| 仅本地暂存 | 开 | 关 | [`local-stage-shared-remote-fill-on-write`](#preset-local-stage-shared-remote-fill-on-write)（3） | [`local-stage-remote-fill-on-write`](#preset-local-stage-remote-fill-on-write)（1） |
| 仅本地暂存 | 开 | 开 | [`local-stage-shared-remote-writeback-fill-on`](#preset-local-stage-shared-remote-writeback-fill-on)（3） | — |
| 仅本地暂存 | 关 | 关 | [`local-stage-shared-remote-fill-on-read`](#preset-local-stage-shared-remote-fill-on-read)（3） | [`local-stage-remote-fill-on-read`](#preset-local-stage-remote-fill-on-read)（1） |
| 仅本地暂存 | 关 | 开 | [`local-stage-shared-remote-writeback-fill-off`](#preset-local-stage-shared-remote-writeback-fill-off)（3） | — |
| 仅远程组 | 开 | 关 | [`shared-remote-fill-on-write`](#preset-shared-remote-fill-on-write)（41） | [`remote-fill-on-write`](#preset-remote-fill-on-write)（17） |
| 仅远程组 | 开 | 开 | [`shared-remote-writeback-fill-on`](#preset-shared-remote-writeback-fill-on)（3） | [`remote-writeback`](#preset-remote-writeback)（3） |
| 仅远程组 | 关 | 关 | [`shared-remote-fill-on-read`](#preset-shared-remote-fill-on-read)（4） | [`remote-fill-on-read`](#preset-remote-fill-on-read)（6） |
| 仅远程组 | 关 | 开 | [`shared-remote-writeback-fill-off`](#preset-shared-remote-writeback-fill-off)（3） | — |

### 各预设适用的 Case

“默认”表示 YAML 未指定。选择 Suite 链接可查各批次的角色和用例。

| 客户端预设 | 存储 / 本地读 / 暂存 | 缓存组 / 填充 / 写回 | 其他显式设置 | Suite | Case 数 | Case ID |
| --- | --- | --- | --- | --- | ---: | --- |
| <a id="preset-fuse-metadata-off"></a>[`fuse-metadata-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/namespace/integration](#suite-34)<br>[filesystem/publication/integration](#suite-59) | 2 | `meta.directory_publish_participant`<br>`meta.negative_dentry_rename_publish` |
| <a id="preset-local-and-remote-cache"></a>[`local-and-remote-cache`](../../configs/profiles/clients/remote-shared.yaml) | disk / 开 / 开 | shared / 开 / 关 | — | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/layered/cache-layered-read](#suite-12)<br>[consistency/client-p0/client-p0](#suite-21)<br>[consistency/close-to-open/close-to-open](#suite-22)<br>[consistency/publication/joint-publication](#suite-37)<br>[consistency/visibility/cache-consistency](#suite-39)<br>[consistency/visibility/cross-client-visibility](#suite-41)<br>[consistency/visibility/regression](#suite-42)<br>[data/concurrent-io/data-transitions](#suite-45)<br>[data/read-write/cache-file-io](#suite-48)<br>[filesystem/publication/integration](#suite-59) | 36 | `cache.layered_path_isolation`<br>`cache.layered_peer_handoff`<br>`cache.layered_read`<br>`cache.refresh_layered_cycles`<br>`cache.refresh_layered_recreate`<br>`cache.refresh_layered_replace`<br>`data.alias_append_after_cut`<br>`data.append_visibility`<br>`data.chunk_cut_regrow`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fdatasync_replace`<br>`data.fsync_visibility`<br>`data.generation_invalidation_matrix`<br>`data.held_alias_rename`<br>`data.mixed_tail_handoff`<br>`data.negative_alias_publish`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.sparse_double_seam`<br>`data.sparse_seek_write`<br>`data.sync_rename_close`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`meta.directory_tree_rename_visibility`<br>`meta.rename_visibility`<br>`meta.swap_layered`<br>`meta.warm_tree_replacement` |
| <a id="preset-local-read-cache"></a>[`local-read-cache`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 关 | — | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/local-hit/local-read](#suite-13)<br>[cache/member-lifecycle/integration](#suite-14)<br>[cache/read-path/cache-read-path](#suite-18)<br>[consistency/publication/joint-publication](#suite-37)<br>[consistency/visibility/cache-baseline](#suite-38) | 10 | `cache.local_disk_read`<br>`cache.refresh_local_cycles`<br>`cache.refresh_local_overwrite`<br>`cache.refresh_local_recreate`<br>`data.overwrite`<br>`data.overwrite_visibility`<br>`data.truncate_visibility`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`meta.swap_local` |
| <a id="preset-local-read-cache-stage-off"></a>[`local-read-cache-stage-off`](../../configs/profiles/clients/local.yaml) | disk / 开 / 关 | — / 默认 / 关 | — | [consistency/close-to-open/close-to-open](#suite-22)<br>[consistency/visibility/cache-consistency](#suite-39)<br>[consistency/visibility/cache-smoke](#suite-40)<br>[consistency/visibility/cross-client-visibility](#suite-41)<br>[data/read-write/cache-file-io](#suite-48)<br>[filesystem/publication/integration](#suite-59)<br>[recovery/client-crash/fault](#suite-68)<br>[recovery/crash-diagnostics/diagnostics](#suite-69) | 30 | `data.append_visibility`<br>`data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fdatasync_replace`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.serial_strict_matrix`<br>`data.sparse_seek_write`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`meta.directory_tree_rename_visibility`<br>`meta.readdir_mutation`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_visibility` |
| <a id="preset-local-stage-remote-fill-on-read"></a>[`local-stage-remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 关 / 关 | — | [cache/fill-policy/isolated-clients](#suite-7)<br>[cache/member-lifecycle/integration](#suite-14) | 1 | `cache.local_stage_remote_fill_false_cto_read` |
| <a id="preset-local-stage-remote-fill-on-write"></a>[`local-stage-remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 开 / 关 | — | [cache/fill-policy/isolated-clients](#suite-7)<br>[cache/member-lifecycle/integration](#suite-14) | 1 | `cache.local_stage_remote_fill_true_cto_read` |
| <a id="preset-local-stage-shared-remote-fill-on-read"></a>[`local-stage-shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 关 | — | [cache/read-path/cache-read-path](#suite-18) | 3 | `cache.local_stage_remote_fill_false_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-fill-on-write"></a>[`local-stage-shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 关 | — | [cache/read-path/cache-read-path](#suite-18) | 3 | `cache.local_stage_remote_fill_true_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-off"></a>[`local-stage-shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [cache/read-path/cache-read-path](#suite-18) | 3 | `cache.local_stage_remote_fill_false_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-on"></a>[`local-stage-shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [cache/read-path/cache-read-path](#suite-18) | 3 | `cache.local_stage_remote_fill_true_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-writeback"></a>[`local-writeback`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""` | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/member-lifecycle/integration](#suite-14)<br>[cache/read-path/cache-read-path](#suite-18)<br>[consistency/client-p0/client-p0](#suite-21)<br>[consistency/publication/joint-publication](#suite-37)<br>[consistency/visibility/cache-baseline](#suite-38)<br>[consistency/visibility/cross-client-visibility](#suite-41)<br>[data/concurrent-io/data-transitions](#suite-45)<br>[data/read-write/cache-file-io](#suite-48)<br>[filesystem/publication/integration](#suite-59)<br>[recovery/writeback/integration](#suite-71)<br>[recovery/writeback/recovery](#suite-72)<br>[recovery/writeback/writeback-limited](#suite-73) | 46 | `cache.local_disk_writeback_read`<br>`cache.refresh_writeback_replace`<br>`cache.refresh_writeback_shorten`<br>`data.alias_append_after_cut`<br>`data.alias_patch_refresh`<br>`data.append_visibility`<br>`data.chunk_cut_regrow`<br>`data.deep_tree_move`<br>`data.disjoint_pwrite`<br>`data.empty_peer_rewrite`<br>`data.fdatasync_replace`<br>`data.fsync_visibility`<br>`data.held_alias_rename`<br>`data.hot_replace`<br>`data.hot_replace_held`<br>`data.mixed_seam_swap`<br>`data.mixed_tail_handoff`<br>`data.negative_alias_publish`<br>`data.overwrite`<br>`data.overwrite_visibility`<br>`data.recreate_dual_write`<br>`data.replace_alias_race`<br>`data.replace_linked_pair`<br>`data.rotate_then_patch`<br>`data.same_page_writes`<br>`data.seam_handoff`<br>`data.shrink_prefix_race`<br>`data.shrink_sparse_patch`<br>`data.sliding_handoff`<br>`data.sparse_double_seam`<br>`data.sparse_seek_write`<br>`data.sync_rename_close`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_patch_cycles`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`data.writeback_remote_persistence`<br>`data.writeback_restart_recovery`<br>`data.writeback_stale_stage_no_replay`<br>`data.writer_return`<br>`fs.smoke`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`meta.directory_tree_rename_visibility`<br>`meta.rename_visibility` |
| <a id="preset-local-writeback-backlog"></a>[`local-writeback-backlog`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s<br>分片 1<br>上传并发 1 | [recovery/writeback/recovery](#suite-72)<br>[recovery/writeback/writeback-limited](#suite-73) | 1 | `data.writeback_restart_recovery` |
| <a id="preset-local-writeback-default-suffix"></a>[`local-writeback-default-suffix`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | — | [consistency/close-to-open/close-to-open](#suite-22)<br>[consistency/metadata/metadata-cache](#suite-31)<br>[consistency/metadata/metadata-single](#suite-32)<br>[consistency/visibility/cache-consistency](#suite-39)<br>[consistency/visibility/cache-smoke](#suite-40)<br>[recovery/client-crash/fault](#suite-68)<br>[recovery/crash-diagnostics/diagnostics](#suite-69) | 26 | `data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.generation_invalidation_matrix`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.serial_strict_matrix`<br>`data.size_transition_matrix`<br>`data.sparse_seek_write`<br>`data.two_writer_truncate_append`<br>`data.writeback_recreate_inode`<br>`data.writeback_rename_held_fd`<br>`data.writeback_rename_publish`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.remote_metadata_matrix`<br>`meta.rename_overwrite_atomicity` |
| <a id="preset-local-writeback-fuse-attr-off"></a>[`local-writeback-fuse-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒 | [consistency/metadata/metadata-cache](#suite-31)<br>[consistency/metadata/metadata-single](#suite-32) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-entry-off"></a>[`local-writeback-fuse-entry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 目录项 0 秒 | [consistency/metadata/metadata-cache](#suite-31)<br>[consistency/metadata/metadata-single](#suite-32) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-off"></a>[`local-writeback-fuse-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-31) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-fuse-readdir-off"></a>[`local-writeback-fuse-readdir-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-31)<br>[consistency/metadata/metadata-single](#suite-32) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-vfs-off"></a>[`local-writeback-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-31) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-rate-limited"></a>[`local-writeback-rate-limited`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s | [recovery/writeback/writeback-limited](#suite-73) | 1 | `data.writeback_stale_stage_no_replay` |
| <a id="preset-local-writeback-vfs-dentry-off"></a>[`local-writeback-vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒 | [consistency/metadata/metadata-single](#suite-32) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-inode-attr-off"></a>[`local-writeback-vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS inode 0 秒 | [consistency/metadata/metadata-single](#suite-32) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-off"></a>[`local-writeback-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [consistency/metadata/metadata-cache](#suite-31) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-no-cache"></a>[`no-cache`](../../configs/profiles/clients/local.yaml) | none / 关 / 开 | — / 关 / 关 | — | [cache/member-lifecycle/integration](#suite-14)<br>[cache/member-lifecycle/smoke](#suite-15)<br>[cache/read-path/cache-read-path](#suite-18)<br>[consistency/close-to-open/close-to-open](#suite-22)<br>[consistency/metadata/diagnostics](#suite-30)<br>[consistency/namespace/integration](#suite-34)<br>[consistency/namespace/smoke-io](#suite-36)<br>[consistency/namespace/smoke](#suite-35)<br>[consistency/visibility/cache-baseline](#suite-38)<br>[consistency/visibility/cache-consistency](#suite-39)<br>[consistency/visibility/cache-smoke](#suite-40)<br>[consistency/visibility/cross-client-visibility](#suite-41)<br>[consistency/visibility/visibility](#suite-44)<br>[data/integrity/integrity](#suite-46)<br>[data/read-write/cache-file-io](#suite-48)<br>[management/client-startup-binary/client-startup-binary](#suite-60)<br>[management/client-startup/client-startup](#suite-61)<br>[recovery/client-crash/fault](#suite-68)<br>[recovery/crash-diagnostics/diagnostics](#suite-69) | 40 | `cache.no_cache_read`<br>`data.append_visibility`<br>`data.chunk_boundary_partial_overwrite`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remount_persistence`<br>`data.sparse_seek_write`<br>`data.truncate_append_visibility`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_open_fd`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`meta.batch_namespace_visibility`<br>`meta.deep_path_functionality`<br>`meta.directory_tree_rename_visibility`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.readdir_pagination_large_dir`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_recreate_old_visibility`<br>`meta.rename_visibility`<br>`meta.single_dir_create_visibility` |
| <a id="preset-no-cache-stage-off"></a>[`no-cache-stage-off`](../../configs/profiles/clients/local.yaml) | none / 关 / 关 | — / 关 / 关 | — | [application/tools/tools](#suite-1)<br>[consistency/client-p0/client-p0](#suite-21)<br>[consistency/concurrent/continuous](#suite-23)<br>[consistency/convergence/integration](#suite-24)<br>[consistency/links-and-attributes/convergence](#suite-25)<br>[consistency/links-and-attributes/links](#suite-26)<br>[consistency/links-and-attributes/metadata](#suite-27)<br>[consistency/links-and-attributes/quick](#suite-28)<br>[consistency/metadata/diagnostics](#suite-30)<br>[consistency/multi-reader/multi-reader](#suite-33)<br>[consistency/publication/joint-publication](#suite-37)<br>[consistency/visibility/cache-consistency](#suite-39)<br>[consistency/visibility/reopen-and-manifest](#suite-43)<br>[consistency/visibility/visibility](#suite-44)<br>[data/concurrent-io/data-transitions](#suite-45)<br>[data/integrity/integrity](#suite-46)<br>[data/overwrite/smoke](#suite-47)<br>[data/read-write/cache-file-io](#suite-48)<br>[filesystem/attribute/metadata-boundaries](#suite-49)<br>[filesystem/file/integration](#suite-53)<br>[filesystem/file/regression](#suite-54)<br>[filesystem/namespace/namespace-integrity](#suite-55)<br>[filesystem/namespace/namespace-parallel](#suite-56)<br>[filesystem/namespace/namespace-races](#suite-57)<br>[filesystem/permission/metadata-p0](#suite-58)<br>[filesystem/publication/integration](#suite-59)<br>[management/dirstat/accounting](#suite-62)<br>[management/quota/integration](#suite-63)<br>[management/subdir/integration](#suite-64)<br>[management/trash/integration](#suite-65)<br>[management/warmup/integration](#suite-66)<br>[recovery/client-crash/fault](#suite-68)<br>[recovery/remount/remount](#suite-70) | 140 | `data.alias_append_after_cut`<br>`data.alias_patch_refresh`<br>`data.append_visibility`<br>`data.chunk_cut_regrow`<br>`data.close_to_open_visibility`<br>`data.deep_tree_move`<br>`data.empty_peer_rewrite`<br>`data.fdatasync_open_crash_recovery`<br>`data.fdatasync_replace`<br>`data.fsync_two_readers`<br>`data.fsync_visibility`<br>`data.hardlink_inode_coherence`<br>`data.hardlink_open_fd_lifecycle`<br>`data.held_alias_rename`<br>`data.linked_name_reuse`<br>`data.manifest_first_read`<br>`data.mixed_seam_swap`<br>`data.mixed_tail_handoff`<br>`data.multi_reader_visibility`<br>`data.negative_alias_publish`<br>`data.overlap_ranges`<br>`data.overlap_serial`<br>`data.overwrite`<br>`data.overwrite_read_race`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.pwrite_history`<br>`data.recreate_dual_write`<br>`data.recreate_held_updates`<br>`data.regrow_cycles`<br>`data.remount_persistence`<br>`data.rename_held_write`<br>`data.rename_open_fd_persistence`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.replace_alias_race`<br>`data.replace_held_updates`<br>`data.replace_linked_pair`<br>`data.rotate_then_patch`<br>`data.same_page_writes`<br>`data.seam_handoff`<br>`data.seeded_boundary_patches`<br>`data.shrink_prefix_race`<br>`data.shrink_read_race`<br>`data.shrink_sparse_patch`<br>`data.size_transition_matrix`<br>`data.sliding_handoff`<br>`data.sparse_double_seam`<br>`data.sparse_seek_write`<br>`data.symlink_semantics`<br>`data.sync_rename_close`<br>`data.truncate_append_continuous_visibility`<br>`data.truncate_open_fd_visibility`<br>`data.truncate_patch_cycles`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`data.write_during_read_consistency`<br>`data.writer_return`<br>`dirstat.basic_delta_matrix`<br>`dirstat.recursive_reconcile`<br>`dirstat.rename_accounting`<br>`fs.cross_parent_lifecycle`<br>`fs.directory_failure_integrity`<br>`fs.failed_operations_preserve_state`<br>`fs.name_byte_boundary`<br>`fs.open_offsets_eof`<br>`fs.rename_nonempty_integrity`<br>`fs.smoke`<br>`fs.symlink_failure_lifecycle`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`meta.cross_parent_replace_read`<br>`meta.cross_parent_reuse`<br>`meta.cross_parent_subtree`<br>`meta.directory_publish_cold`<br>`meta.directory_publish_participant`<br>`meta.exclusive_create_race`<br>`meta.file_directory_race`<br>`meta.mkdir_race`<br>`meta.negative_dentry_create_publish`<br>`meta.parallel_create_unlink`<br>`meta.parallel_rename`<br>`meta.publish_add`<br>`meta.publish_delete`<br>`meta.publish_edit`<br>`meta.publish_first`<br>`meta.publish_negative`<br>`meta.publish_peer_changes`<br>`meta.publish_positive`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_overwrite_strict`<br>`meta.rename_unlink_race`<br>`meta.rename_visibility`<br>`meta.replace_open_snapshot`<br>`meta.swap_plain`<br>`meta.unlink_open_race`<br>`meta.warm_exclusive_create`<br>`meta.warm_tree_replacement`<br>`metadata.access_revocation`<br>`metadata.alias_permission`<br>`metadata.creation_mask`<br>`metadata.cross_client_manifest_10k`<br>`metadata.ctime_cross_client`<br>`metadata.denied_mutations`<br>`metadata.directory_access_cycle`<br>`metadata.directory_attr_roundtrip`<br>`metadata.group_mask`<br>`metadata.mtime_cross_client`<br>`metadata.permission_change_visibility`<br>`metadata.readdir_stat_manifest_consistency`<br>`metadata.rename_overwrite_identity`<br>`metadata.replace_permission`<br>`metadata.rsync_directory_mtime`<br>`metadata.rsync_incremental`<br>`metadata.rsync_small_file_dataset`<br>`metadata.setgid_directory`<br>`metadata.tar_backup_restore`<br>`metadata.three_client_convergence`<br>`metadata.unlink_recreate_identity`<br>`mount_subdir.bidirectional_visibility`<br>`mount_subdir.nested_mapping`<br>`mount_subdir.remount_persistence`<br>`mount_subdir.rename_boundary_visibility`<br>`quota.cross_directory_move_accounting`<br>`quota.fs_capacity_boundary`<br>`quota.fs_inode_boundary`<br>`quota.mutation_reclaim_matrix`<br>`quota.subdir_capacity_inode_matrix`<br>`trash.delete_restore_integrity`<br>`warmup.directory_filelist_matrix`<br>`xattr.cross_client_visibility`<br>`xattr.cross_directory_move_preservation`<br>`xattr.hardlink_inode_sharing`<br>`xattr.large_value_boundary`<br>`xattr.lifecycle_matrix`<br>`xattr.namespace_mutation_matrix`<br>`xattr.rename_preservation`<br>`xattr.truncate_preservation`<br>`xattr.unlink_recreate_isolation` |
| <a id="preset-plain-attr-zero"></a>[`plain-attr-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 关 | — / 关 / 关 | FUSE 属性 0 秒 | [consistency/metadata/diagnostics](#suite-30) | 2 | `data.write_during_read_consistency`<br>`metadata.tar_backup_restore` |
| <a id="preset-plain-dentry-zero"></a>[`plain-dentry-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 开 | — / 关 / 关 | VFS 目录项 0 秒 | [consistency/metadata/diagnostics](#suite-30) | 3 | `meta.batch_namespace_visibility`<br>`meta.directory_tree_rename_visibility`<br>`meta.rename_recreate_old_visibility` |
| <a id="preset-plain-entry-zero"></a>[`plain-entry-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 开 | — / 关 / 关 | FUSE 目录项 0 秒 | [consistency/metadata/diagnostics](#suite-30) | 3 | `meta.batch_namespace_visibility`<br>`meta.directory_tree_rename_visibility`<br>`meta.rename_recreate_old_visibility` |
| <a id="preset-plain-inode-zero"></a>[`plain-inode-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 关 | — / 关 / 关 | VFS inode 0 秒 | [consistency/metadata/diagnostics](#suite-30) | 2 | `data.write_during_read_consistency`<br>`metadata.tar_backup_restore` |
| <a id="preset-remote-dentry-zero"></a>[`remote-dentry-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒 | [consistency/metadata/diagnostics](#suite-30) | 1 | `meta.directory_tree_rename_visibility` |
| <a id="preset-remote-entry-zero"></a>[`remote-entry-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | FUSE 目录项 0 秒 | [consistency/metadata/diagnostics](#suite-30) | 1 | `meta.directory_tree_rename_visibility` |
| <a id="preset-remote-fill-on-read"></a>[`remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 关 / 关 | — | [cache/eviction/bounded-capacity](#suite-4)<br>[cache/fill-policy/integration](#suite-6)<br>[cache/fill-policy/isolated-clients](#suite-7)<br>[cache/fill-policy/node-read](#suite-8)<br>[cache/fill-policy/smoke](#suite-9)<br>[cache/isolation/peer-cache](#suite-11)<br>[cache/member-lifecycle/integration](#suite-14) | 6 | `cache.joint_remote_capacity_cycle`<br>`cache.joint_remote_lazy_fill_read`<br>`cache.joint_remote_node_read`<br>`cache.remote_group_isolation`<br>`cache.remote_node_reuse`<br>`cache.remote_read_fill_false` |
| <a id="preset-remote-fill-on-write"></a>[`remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 关 | — | [cache/fallback/fault](#suite-5)<br>[cache/fill-policy/integration](#suite-6)<br>[cache/fill-policy/isolated-clients](#suite-7)<br>[cache/fill-policy/smoke](#suite-9)<br>[cache/isolation/peer-cache](#suite-11)<br>[cache/member-lifecycle/integration](#suite-14)<br>[cache/startup-compatibility/startup-compatibility](#suite-19)<br>[consistency/metadata-isolation/remote-metadata](#suite-29) | 17 | `cache.joint_remote_delete_recreate`<br>`cache.joint_remote_direct_read`<br>`cache.joint_remote_fill_write_read`<br>`cache.joint_remote_overwrite_refresh`<br>`cache.joint_remote_remount_persistence`<br>`cache.joint_remote_rename_visibility`<br>`cache.joint_remote_repeated_hit`<br>`cache.joint_remote_truncate_refresh`<br>`cache.member_outage_overwrite_visibility`<br>`cache.member_outage_read`<br>`cache.remote_path_isolation`<br>`cache.remote_peer_handoff`<br>`cache.remote_read`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix` |
| <a id="preset-remote-writeback"></a>[`remote-writeback`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 开 | 写回后缀 `""` | [cache/fill-policy/integration](#suite-6)<br>[recovery/cache-restart/writeback-recovery](#suite-67) | 3 | `cache.joint_remote_writeback_flush`<br>`cache.joint_remote_writeback_flushed_restart`<br>`cache.joint_remote_writeback_pending_restart` |
| <a id="preset-shared-remote-fill-on-read"></a>[`shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 关 | — | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/read-path/cache-read-path](#suite-18) | 4 | `cache.remote_lazy_reuse`<br>`cache.remote_read_fill_false`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-fill-on-write"></a>[`shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 关 | — | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/isolation/peer-cache](#suite-11)<br>[cache/read-path/cache-read-path](#suite-18)<br>[consistency/close-to-open/close-to-open](#suite-22)<br>[consistency/metadata/diagnostics](#suite-30)<br>[consistency/metadata/metadata-cache](#suite-31)<br>[consistency/visibility/cache-baseline](#suite-38)<br>[consistency/visibility/cache-consistency](#suite-39)<br>[consistency/visibility/cache-smoke](#suite-40)<br>[consistency/visibility/cross-client-visibility](#suite-41)<br>[consistency/visibility/regression](#suite-42)<br>[consistency/visibility/visibility](#suite-44)<br>[data/read-write/cache-file-io](#suite-48)<br>[filesystem/publication/integration](#suite-59)<br>[recovery/client-crash/fault](#suite-68)<br>[recovery/crash-diagnostics/diagnostics](#suite-69) | 41 | `cache.refresh_remote_cycles`<br>`cache.refresh_remote_replace`<br>`cache.refresh_remote_shorten`<br>`cache.remote_group_isolation`<br>`cache.remote_path_isolation`<br>`cache.remote_peer_handoff`<br>`cache.remote_read`<br>`data.append_visibility`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fdatasync_replace`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.serial_strict_matrix`<br>`data.sparse_seek_write`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`meta.directory_tree_rename_visibility`<br>`meta.readdir_mutation`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix`<br>`meta.rename_visibility` |
| <a id="preset-shared-remote-fuse-dentry-off"></a>[`shared-remote-fuse-dentry-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-31) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-inode-off"></a>[`shared-remote-fuse-inode-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-31) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-off"></a>[`shared-remote-fuse-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-31) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-vfs-off"></a>[`shared-remote-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-31) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-vfs-off"></a>[`shared-remote-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [consistency/metadata/metadata-cache](#suite-31) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-writeback-fill-off"></a>[`shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [cache/read-path/cache-read-path](#suite-18) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-writeback-fill-on"></a>[`shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [cache/read-path/cache-read-path](#suite-18) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-vfs-dentry-off"></a>[`vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS 目录项 0 秒 | [consistency/namespace/integration](#suite-34) | 1 | `meta.negative_dentry_rename_publish` |
| <a id="preset-vfs-inode-attr-off"></a>[`vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS inode 0 秒 | [consistency/namespace/integration](#suite-34) | 1 | `meta.negative_dentry_rename_publish` |

## Group 明细

客户端角色与 Profile 来自 Group 声明。用 `validate --environment` 校验配置，用 `plan` 检查现场资源和挂载条件。

### application/tools.yaml

[套件 YAML](../../configs/suites/application/tools.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-1"></a>`tools` | [tools--dual.no-cache.stage-off](#group-1) |

<a id="group-1"></a>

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

### cache/capacity.yaml

[套件 YAML](../../configs/suites/cache/capacity.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-2"></a>`integration` | [integration--directories](#group-3)<br>[integration--capacity](#group-2) |
| <a id="suite-3"></a>`privileged-integration` | [privileged-integration--threshold-10pct](#group-4)<br>[privileged-integration--threshold-5pct](#group-5) |

<a id="group-2"></a>

#### integration--capacity

| Case（展开顺序） |
| --- |
| `cache_node.multi_dir_size_ratio_initialization` |
| `cache_node.capacity_ratio_configuration` |

<a id="group-3"></a>

#### integration--directories

| Case（展开顺序） |
| --- |
| `cache_node.multi_cache_dirs_initialization` |
| `cache_node.multi_dir_independent_status` |

<a id="group-4"></a>

#### privileged-integration--threshold-10pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_10pct` |

<a id="group-5"></a>

#### privileged-integration--threshold-5pct

| Case（展开顺序） |
| --- |
| `cache_node.free_space_threshold_5pct` |

### cache/eviction.yaml

[套件 YAML](../../configs/suites/cache/eviction.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-4"></a>`bounded-capacity` | [bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle](#group-6) |

<a id="group-6"></a>

#### bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_capacity_cycle` |

### cache/fallback.yaml

[套件 YAML](../../configs/suites/cache/fallback.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-5"></a>`fault` | [fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-8)<br>[fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-7) |

<a id="group-7"></a>

#### fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.member_outage_overwrite_visibility` |

<a id="group-8"></a>

#### fault--single.isolated-remote.fill-on-write--cache.member_outage_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.member_outage_read` |

### cache/fill-policy.yaml

[套件 YAML](../../configs/suites/cache/fill-policy.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-6"></a>`integration` | [integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-12)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-16)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-11)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-14)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-13)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-17)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-15)<br>[integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-10)<br>[integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-9)<br>[integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-18) |
| <a id="suite-7"></a>`isolated-clients` | [isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-23)<br>[isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-19)<br>[isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-20)<br>[isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-21)<br>[isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-24)<br>[isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-25)<br>[isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-22) |
| <a id="suite-8"></a>`node-read` | [node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-26) |
| <a id="suite-9"></a>`smoke` | [smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-29)<br>[smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-30)<br>[smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-28)<br>[smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-27) |

<a id="group-9"></a>

#### integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-10"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-11"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-12"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-13"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-14"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_remount_persistence` |

<a id="group-15"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-16"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-17"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-18"></a>

#### integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flush` |

<a id="group-19"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-20"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-21"></a>

#### isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-22"></a>

#### isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-23"></a>

#### isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-24"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-25"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-26"></a>

#### node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_node_read` |

<a id="group-27"></a>

#### smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-28"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-29"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-30"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

### cache/invalidation.yaml

[套件 YAML](../../configs/suites/cache/invalidation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-10"></a>`cache-refresh` | [cache-refresh--dual.local-read.stage-on](#group-32)<br>[cache-refresh--dual.local-writeback.all-suffixes](#group-33)<br>[cache-refresh--dual.shared-remote.fill-on-read](#group-34)<br>[cache-refresh--dual.shared-remote.fill-on-write](#group-35)<br>[cache-refresh--dual.layered-cache](#group-31) |

<a id="group-31"></a>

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

<a id="group-32"></a>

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

<a id="group-33"></a>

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

<a id="group-34"></a>

#### cache-refresh--dual.shared-remote.fill-on-read

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-read |
| `client2` | shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_lazy_reuse` |

<a id="group-35"></a>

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

### cache/isolation.yaml

[套件 YAML](../../configs/suites/cache/isolation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-11"></a>`peer-cache` | [peer-cache--dual.isolated-remote.fill-on-read--cache.remote_node_reuse](#group-36)<br>[peer-cache--dual.split-remote.cto--cache.remote_group_isolation](#group-39)<br>[peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff](#group-38)<br>[peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation](#group-37) |

<a id="group-36"></a>

#### peer-cache--dual.isolated-remote.fill-on-read--cache.remote_node_reuse

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |
| `client2` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_node_reuse` |

<a id="group-37"></a>

#### peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_path_isolation` |

<a id="group-38"></a>

#### peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_peer_handoff` |

<a id="group-39"></a>

#### peer-cache--dual.split-remote.cto--cache.remote_group_isolation

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_group_isolation` |

### cache/layered.yaml

[套件 YAML](../../configs/suites/cache/layered.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-12"></a>`cache-layered-read` | [cache-layered-read--single.layered-cache](#group-40) |

<a id="group-40"></a>

#### cache-layered-read--single.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `cache.layered_read` |

### cache/local-hit.yaml

[套件 YAML](../../configs/suites/cache/local-hit.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-13"></a>`local-read` | [local-read--single.local-read.stage-on](#group-41) |

<a id="group-41"></a>

#### local-read--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `cache.local_disk_read` |

### cache/member-lifecycle.yaml

[套件 YAML](../../configs/suites/cache/member-lifecycle.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-14"></a>`integration` | [integration--remote-reader--cache.remote_read](#group-57)<br>[integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-58)<br>[integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-59)<br>[integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-60)<br>[integration--local-disk-cache-cto](#group-51)<br>[integration--local-disk-cache-writeback](#group-52)<br>[integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-53)<br>[integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-54)<br>[integration--no-cache](#group-55)<br>[integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-56)<br>[integration--joint-fill--cache.joint_remote_fill_write_read](#group-45)<br>[integration--joint-fill--cache.joint_remote_repeated_hit](#group-48)<br>[integration--joint-fill--cache.joint_remote_direct_read](#group-44)<br>[integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-46)<br>[integration--joint-fill--cache.joint_remote_truncate_refresh](#group-49)<br>[integration--joint-fill--cache.joint_remote_rename_visibility](#group-47)<br>[integration--joint-fill--cache.joint_remote_delete_recreate](#group-43)<br>[integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-50)<br>[integration--cache-members](#group-42) |
| <a id="suite-15"></a>`smoke` | [smoke--no-cache](#group-61) |

<a id="group-42"></a>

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

<a id="group-43"></a>

#### integration--joint-fill--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_delete_recreate` |

<a id="group-44"></a>

#### integration--joint-fill--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_direct_read` |

<a id="group-45"></a>

#### integration--joint-fill--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-46"></a>

#### integration--joint-fill--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_overwrite_refresh` |

<a id="group-47"></a>

#### integration--joint-fill--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_rename_visibility` |

<a id="group-48"></a>

#### integration--joint-fill--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-49"></a>

#### integration--joint-fill--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_truncate_refresh` |

<a id="group-50"></a>

#### integration--joint-lazy--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_lazy_fill_read` |

<a id="group-51"></a>

#### integration--local-disk-cache-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `cache.local_disk_read` |

<a id="group-52"></a>

#### integration--local-disk-cache-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） |
| --- |
| `cache.local_disk_writeback_read` |

<a id="group-53"></a>

#### integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-54"></a>

#### integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-55"></a>

#### integration--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `cache.no_cache_read` |

<a id="group-56"></a>

#### integration--remote-only-fill-false-cto--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `cache.remote_read_fill_false` |

<a id="group-57"></a>

#### integration--remote-reader--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.remote_read` |

<a id="group-58"></a>

#### integration--remote-writer-reader--data.remote_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_cache_overwrite_visibility` |

<a id="group-59"></a>

#### integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.remote_shared_cache_overwrite_visibility` |

<a id="group-60"></a>

#### integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_cache_rename_overwrite_atomicity` |

<a id="group-61"></a>

#### smoke--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `cache.no_cache_read` |

### cache/member.yaml

[套件 YAML](../../configs/suites/cache/member.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-16"></a>`integration` | [integration--members](#group-62) |

<a id="group-62"></a>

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

### cache/node-startup.yaml

[套件 YAML](../../configs/suites/cache/node-startup.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-17"></a>`node-startup` | [node-startup--members-startup-dingo-conf](#group-64)<br>[node-startup--members-startup-dingo-args](#group-63)<br>[node-startup--members-startup-dingo-mixed](#group-65) |

<a id="group-63"></a>

#### node-startup--members-startup-dingo-args

| Case（展开顺序） |
| --- |
| `cache_node.start_args` |
| `cache_node.member_list` |

<a id="group-64"></a>

#### node-startup--members-startup-dingo-conf

| Case（展开顺序） |
| --- |
| `cache_node.start_conf` |
| `cache_node.member_list` |

<a id="group-65"></a>

#### node-startup--members-startup-dingo-mixed

| Case（展开顺序） |
| --- |
| `cache_node.start_mixed` |
| `cache_node.member_list` |

### cache/read-path.yaml

[套件 YAML](../../configs/suites/cache/read-path.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-18"></a>`cache-read-path` | [cache-read-path--single.no-cache.stage-on](#group-72)<br>[cache-read-path--single.local-read.stage-on](#group-66)<br>[cache-read-path--single.local-writeback.all-suffixes](#group-71)<br>[cache-read-path--single.local-stage-shared-remote.fill-on-read](#group-67)<br>[cache-read-path--single.local-stage-shared-remote.writeback-fill-off](#group-69)<br>[cache-read-path--single.local-stage-shared-remote.fill-on-write](#group-68)<br>[cache-read-path--single.local-stage-shared-remote.writeback-fill-on](#group-70)<br>[cache-read-path--single.shared-remote.fill-on-read](#group-73)<br>[cache-read-path--single.shared-remote.writeback-fill-off](#group-75)<br>[cache-read-path--single.shared-remote.fill-on-write](#group-74)<br>[cache-read-path--single.shared-remote.writeback-fill-on](#group-76) |

<a id="group-66"></a>

#### cache-read-path--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_read` |

<a id="group-67"></a>

#### cache-read-path--single.local-stage-shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_cto_read` |

<a id="group-68"></a>

#### cache-read-path--single.local-stage-shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_cto_read` |

<a id="group-69"></a>

#### cache-read-path--single.local-stage-shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_false_writeback_read` |

<a id="group-70"></a>

#### cache-read-path--single.local-stage-shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-on |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_stage_remote_fill_true_writeback_read` |

<a id="group-71"></a>

#### cache-read-path--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.local_disk_writeback_read` |

<a id="group-72"></a>

#### cache-read-path--single.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.no_cache_read` |

<a id="group-73"></a>

#### cache-read-path--single.shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-read |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read_fill_false` |

<a id="group-74"></a>

#### cache-read-path--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_read` |

<a id="group-75"></a>

#### cache-read-path--single.shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

<a id="group-76"></a>

#### cache-read-path--single.shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-on |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |
| `cache.remote_writeback_read` |

### cache/startup-compatibility.yaml

[套件 YAML](../../configs/suites/cache/startup-compatibility.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-19"></a>`startup-compatibility` | [startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_fill_write_read](#group-83)<br>[startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_repeated_hit](#group-84)<br>[startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_fill_write_read](#group-79)<br>[startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_repeated_hit](#group-80)<br>[startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_fill_write_read](#group-81)<br>[startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_repeated_hit](#group-82)<br>[startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_fill_write_read](#group-77)<br>[startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_repeated_hit](#group-78)<br>[startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_fill_write_read](#group-87)<br>[startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_repeated_hit](#group-88)<br>[startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_fill_write_read](#group-85)<br>[startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_repeated_hit](#group-86) |

<a id="group-77"></a>

#### startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-78"></a>

#### startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-79"></a>

#### startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-80"></a>

#### startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-81"></a>

#### startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-82"></a>

#### startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-83"></a>

#### startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-84"></a>

#### startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-85"></a>

#### startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-86"></a>

#### startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

<a id="group-87"></a>

#### startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_fill_write_read` |

<a id="group-88"></a>

#### startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_repeated_hit` |

### cache/startup-recovery.yaml

[套件 YAML](../../configs/suites/cache/startup-recovery.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-20"></a>`startup-recovery` | [startup-recovery--members-startup-heterogeneous](#group-90)<br>[startup-recovery--members-startup-dingo-args](#group-89) |

<a id="group-89"></a>

#### startup-recovery--members-startup-dingo-args

| Case（展开顺序） |
| --- |
| `cache_node.sigterm_restart` |
| `cache_node.sigkill_restart` |

<a id="group-90"></a>

#### startup-recovery--members-startup-heterogeneous

| Case（展开顺序） |
| --- |
| `cache_node.member_list` |

### consistency/client-p0.yaml

[套件 YAML](../../configs/suites/consistency/client-p0.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-21"></a>`client-p0` | [client-p0--triple.no-cache.stage-off](#group-95)<br>[client-p0--dual.no-cache.stage-off](#group-93)<br>[client-p0--dual.layered-cache](#group-91)<br>[client-p0--dual.local-writeback.all-suffixes](#group-92)<br>[client-p0--single.no-cache.stage-off](#group-94) |

<a id="group-91"></a>

#### client-p0--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `meta.swap_layered` |

<a id="group-92"></a>

#### client-p0--dual.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.hot_replace_held` |

<a id="group-93"></a>

#### client-p0--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.publish_positive` |
| `meta.publish_negative` |
| `meta.rename_overwrite_strict` |

<a id="group-94"></a>

#### client-p0--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.rsync_directory_mtime` |

<a id="group-95"></a>

#### client-p0--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.publish_edit` |
| `data.manifest_first_read` |
| `data.pwrite_history` |

### consistency/close-to-open.yaml

[套件 YAML](../../configs/suites/consistency/close-to-open.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-22"></a>`close-to-open` | [close-to-open--dual.no-cache.stage-on](#group-99)<br>[close-to-open--dual.local-read.stage-off](#group-97)<br>[close-to-open--dual.shared-remote.fill-on-write](#group-100)<br>[close-to-open--dual.local-writeback.default-suffix](#group-98)<br>[close-to-open--dual.layered-cache](#group-96) |

<a id="group-96"></a>

#### close-to-open--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `data.close_to_open_visibility` |
| `data.close_to_open_overwrite_visibility` |
| `data.close_to_open_shrink_visibility` |
| `data.close_to_open_extend_visibility` |
| `data.close_to_open_append_visibility` |
| `data.close_to_open_chunk_visibility` |
| `data.overwrite_reopen_visibility` |

<a id="group-97"></a>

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

<a id="group-98"></a>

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

<a id="group-99"></a>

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

<a id="group-100"></a>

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

### consistency/concurrent.yaml

[套件 YAML](../../configs/suites/consistency/concurrent.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-23"></a>`continuous` | [continuous--dual.no-cache.stage-off](#group-101) |

<a id="group-101"></a>

#### continuous--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.truncate_append_continuous_visibility` |

### consistency/convergence.yaml

[套件 YAML](../../configs/suites/consistency/convergence.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-24"></a>`integration` | [integration--three-clients](#group-102) |

<a id="group-102"></a>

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

### consistency/links-and-attributes.yaml

[套件 YAML](../../configs/suites/consistency/links-and-attributes.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-25"></a>`convergence` | [convergence--triple.no-cache.stage-off](#group-103) |
| <a id="suite-26"></a>`links` | [links--dual.no-cache.stage-off](#group-104) |
| <a id="suite-27"></a>`metadata` | [metadata--dual.no-cache.stage-off](#group-105) |
| <a id="suite-28"></a>`quick` | [quick--dual.no-cache.stage-off](#group-106) |

<a id="group-103"></a>

#### convergence--triple.no-cache.stage-off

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

<a id="group-104"></a>

#### links--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.append_visibility` |
| `data.hardlink_inode_coherence` |
| `data.sparse_seek_write` |
| `data.symlink_semantics` |

<a id="group-105"></a>

#### metadata--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `xattr.cross_client_visibility` |
| `meta.negative_dentry_create_publish` |
| `meta.rename_overwrite_atomicity` |

<a id="group-106"></a>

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

### consistency/metadata-isolation.yaml

[套件 YAML](../../configs/suites/consistency/metadata-isolation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-29"></a>`remote-metadata` | [remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-107) |

<a id="group-107"></a>

#### remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

### consistency/metadata.yaml

[套件 YAML](../../configs/suites/consistency/metadata.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-30"></a>`diagnostics` | [diagnostics--dual.no-cache.stage-on](#group-113)<br>[diagnostics--dual.no-cache.on-entry-zero](#group-111)<br>[diagnostics--dual.no-cache.on-dentry-zero](#group-110)<br>[diagnostics--dual.shared-remote.fill-on-write](#group-116)<br>[diagnostics--dual.shared-remote.fill-entry-zero](#group-115)<br>[diagnostics--dual.shared-remote.fill-dentry-zero](#group-114)<br>[diagnostics--dual.no-cache.stage-off](#group-112)<br>[diagnostics--dual.no-cache.off-attr-zero](#group-108)<br>[diagnostics--dual.no-cache.off-inode-zero](#group-109) |
| <a id="suite-31"></a>`metadata-cache` | [metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-129)<br>[metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-125)<br>[metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-128)<br>[metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-127)<br>[metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-123)<br>[metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-124)<br>[metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-126)<br>[metadata-cache--dual.shared-remote.fill-on-write](#group-117)<br>[metadata-cache--dual.shared-remote.reader-fuse-off](#group-120)<br>[metadata-cache--dual.shared-remote.reader-vfs-off](#group-122)<br>[metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-121)<br>[metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-119)<br>[metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-118) |
| <a id="suite-32"></a>`metadata-single` | [metadata-single--dual.local-writeback.default-suffix](#group-130)<br>[metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-134)<br>[metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-135)<br>[metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-131)<br>[metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-132)<br>[metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-133) |

<a id="group-108"></a>

#### diagnostics--dual.no-cache.off-attr-zero

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | plain-attr-zero |

| Case（展开顺序） |
| --- |
| `data.write_during_read_consistency` |
| `metadata.tar_backup_restore` |

<a id="group-109"></a>

#### diagnostics--dual.no-cache.off-inode-zero

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | plain-inode-zero |

| Case（展开顺序） |
| --- |
| `data.write_during_read_consistency` |
| `metadata.tar_backup_restore` |

<a id="group-110"></a>

#### diagnostics--dual.no-cache.on-dentry-zero

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | plain-dentry-zero |

| Case（展开顺序） |
| --- |
| `meta.rename_recreate_old_visibility` |
| `meta.batch_namespace_visibility` |
| `meta.directory_tree_rename_visibility` |

<a id="group-111"></a>

#### diagnostics--dual.no-cache.on-entry-zero

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | plain-entry-zero |

| Case（展开顺序） |
| --- |
| `meta.rename_recreate_old_visibility` |
| `meta.batch_namespace_visibility` |
| `meta.directory_tree_rename_visibility` |

<a id="group-112"></a>

#### diagnostics--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.write_during_read_consistency` |
| `metadata.tar_backup_restore` |

<a id="group-113"></a>

#### diagnostics--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `meta.rename_recreate_old_visibility` |
| `meta.batch_namespace_visibility` |
| `meta.directory_tree_rename_visibility` |

<a id="group-114"></a>

#### diagnostics--dual.shared-remote.fill-dentry-zero

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | remote-dentry-zero |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

<a id="group-115"></a>

#### diagnostics--dual.shared-remote.fill-entry-zero

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | remote-entry-zero |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

<a id="group-116"></a>

#### diagnostics--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

<a id="group-117"></a>

#### metadata-cache--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-118"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-119"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-inode-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-inode-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-120"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-121"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-vfs-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-vfs-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-122"></a>

#### metadata-cache--dual.shared-remote.reader-vfs-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-vfs-off |

| Case（展开顺序） |
| --- |
| `meta.remote_metadata_matrix` |

<a id="group-123"></a>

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

<a id="group-124"></a>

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

<a id="group-125"></a>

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

<a id="group-126"></a>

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

<a id="group-127"></a>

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

<a id="group-128"></a>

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

<a id="group-129"></a>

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

<a id="group-130"></a>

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

<a id="group-131"></a>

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

<a id="group-132"></a>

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

<a id="group-133"></a>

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

<a id="group-134"></a>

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

<a id="group-135"></a>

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

### consistency/multi-reader.yaml

[套件 YAML](../../configs/suites/consistency/multi-reader.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-33"></a>`multi-reader` | [multi-reader--triple.no-cache.stage-off](#group-136) |

<a id="group-136"></a>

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

### consistency/namespace.yaml

[套件 YAML](../../configs/suites/consistency/namespace.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-34"></a>`integration` | [integration--dual.no-cache.stage-on](#group-140)<br>[integration--dual.no-cache.reader-vfs-dentry-off](#group-138)<br>[integration--dual.no-cache.reader-vfs-inode-attr-off](#group-139)<br>[integration--dual.no-cache.reader-fuse-metadata-off](#group-137) |
| <a id="suite-35"></a>`smoke` | [smoke--dual.no-cache.stage-on](#group-141) |
| <a id="suite-36"></a>`smoke-io` | [smoke-io--dual.no-cache.stage-on](#group-142) |

<a id="group-137"></a>

#### integration--dual.no-cache.reader-fuse-metadata-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | fuse-metadata-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-138"></a>

#### integration--dual.no-cache.reader-vfs-dentry-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-dentry-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-139"></a>

#### integration--dual.no-cache.reader-vfs-inode-attr-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-inode-attr-off |

| Case（展开顺序） |
| --- |
| `meta.negative_dentry_rename_publish` |

<a id="group-140"></a>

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

<a id="group-141"></a>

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

<a id="group-142"></a>

#### smoke-io--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `meta.rename_visibility` |
| `data.fsync_visibility` |
| `data.append_visibility` |
| `data.truncate_visibility` |

### consistency/publication.yaml

[套件 YAML](../../configs/suites/consistency/publication.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-37"></a>`joint-publication` | [joint-publication--triple.no-cache.stage-off](#group-147)<br>[joint-publication--dual.no-cache.stage-off](#group-146)<br>[joint-publication--dual.local-read.stage-on](#group-144)<br>[joint-publication--dual.layered-cache](#group-143)<br>[joint-publication--dual.local-writeback.all-suffixes](#group-145) |

<a id="group-143"></a>

#### joint-publication--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `meta.swap_layered` |

<a id="group-144"></a>

#### joint-publication--dual.local-read.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |
| `client2` | local-read-cache |

| Case（展开顺序） |
| --- |
| `meta.swap_local` |

<a id="group-145"></a>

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

<a id="group-146"></a>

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
| `meta.rename_overwrite_strict` |

<a id="group-147"></a>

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
| `data.pwrite_history` |
| `meta.publish_peer_changes` |

### consistency/visibility.yaml

[套件 YAML](../../configs/suites/consistency/visibility.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-38"></a>`cache-baseline` | [cache-baseline--dual.no-cache.stage-on](#group-150)<br>[cache-baseline--dual.local-read.stage-on](#group-148)<br>[cache-baseline--dual.shared-remote.fill-on-write](#group-151)<br>[cache-baseline--dual.local-writeback.all-suffixes](#group-149) |
| <a id="suite-39"></a>`cache-consistency` | [cache-consistency--dual.local-read.stage-off](#group-152)<br>[cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-156)<br>[cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[cache-consistency--triple.local-writeback.default-suffix](#group-159)<br>[cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-161)<br>[cache-consistency--triple.local-writeback.default-suffix--block-2](#group-160)<br>[cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-162)<br>[cache-consistency--triple.local-read.stage-off](#group-158)<br>[cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-157)<br>[cache-consistency--dual.no-cache.stage-off](#group-154) |
| <a id="suite-40"></a>`cache-smoke` | [cache-smoke--dual.local-read.stage-off](#group-163)<br>[cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-166)<br>[cache-smoke--dual.shared-remote.fill-on-write](#group-165)<br>[cache-smoke--dual.local-writeback.default-suffix](#group-164) |
| <a id="suite-41"></a>`cross-client-visibility` | [cross-client-visibility--dual.no-cache.stage-on](#group-170)<br>[cross-client-visibility--dual.local-read.stage-off](#group-168)<br>[cross-client-visibility--dual.local-writeback.all-suffixes](#group-169)<br>[cross-client-visibility--dual.shared-remote.fill-on-write](#group-171)<br>[cross-client-visibility--dual.layered-cache](#group-167)<br>[cross-client-visibility--dual.writer-no-cache.reader-shared-remote](#group-172) |
| <a id="suite-42"></a>`regression` | [regression--dual.shared-remote.fill-on-write](#group-174)<br>[regression--single.layered-cache](#group-175)<br>[regression--dual.layered-cache](#group-173) |
| <a id="suite-43"></a>`reopen-and-manifest` | [reopen-and-manifest--dual.no-cache.stage-off](#group-176) |
| <a id="suite-44"></a>`visibility` | [visibility--dual.no-cache.stage-off](#group-177)<br>[visibility--dual.no-cache.stage-on](#group-178)<br>[visibility--dual.shared-remote.fill-on-write](#group-179) |

<a id="group-148"></a>

#### cache-baseline--dual.local-read.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |
| `client2` | local-read-cache |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |
| `data.truncate_visibility` |
| `data.unlink_recreate_visibility` |

<a id="group-149"></a>

#### cache-baseline--dual.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.truncate_visibility` |
| `data.unlink_recreate_visibility` |
| `data.fsync_visibility` |
| `data.truncate_extend_zero_fill` |

<a id="group-150"></a>

#### cache-baseline--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |

<a id="group-151"></a>

#### cache-baseline--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.truncate_visibility` |
| `data.unlink_recreate_visibility` |

<a id="group-152"></a>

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

<a id="group-153"></a>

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

<a id="group-154"></a>

#### cache-consistency--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.size_transition_matrix` |

<a id="group-155"></a>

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

<a id="group-156"></a>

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

<a id="group-157"></a>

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

<a id="group-158"></a>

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

<a id="group-159"></a>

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

<a id="group-160"></a>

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

<a id="group-161"></a>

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

<a id="group-162"></a>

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

<a id="group-163"></a>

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

<a id="group-164"></a>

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

<a id="group-165"></a>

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

<a id="group-166"></a>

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

<a id="group-167"></a>

#### cross-client-visibility--dual.layered-cache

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

<a id="group-168"></a>

#### cross-client-visibility--dual.local-read.stage-off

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

<a id="group-169"></a>

#### cross-client-visibility--dual.local-writeback.all-suffixes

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

<a id="group-170"></a>

#### cross-client-visibility--dual.no-cache.stage-on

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

<a id="group-171"></a>

#### cross-client-visibility--dual.shared-remote.fill-on-write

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

<a id="group-172"></a>

#### cross-client-visibility--dual.writer-no-cache.reader-shared-remote

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.overwrite_visibility` |

<a id="group-173"></a>

#### regression--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `cache.refresh_layered_cycles` |

<a id="group-174"></a>

#### regression--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

<a id="group-175"></a>

#### regression--single.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `cache.layered_read` |

<a id="group-176"></a>

#### reopen-and-manifest--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.overwrite_reopen_visibility` |
| `metadata.cross_client_manifest_10k` |

<a id="group-177"></a>

#### visibility--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.write_during_read_consistency` |
| `data.overwrite_reopen_visibility` |
| `metadata.tar_backup_restore` |

<a id="group-178"></a>

#### visibility--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `meta.rename_recreate_old_visibility` |
| `meta.rename_overwrite_atomicity` |
| `meta.directory_tree_rename_visibility` |

<a id="group-179"></a>

#### visibility--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `meta.directory_tree_rename_visibility` |

### data/concurrent-io.yaml

[套件 YAML](../../configs/suites/data/concurrent-io.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-45"></a>`data-transitions` | [data-transitions--triple.no-cache.stage-off](#group-181)<br>[data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data-transitions--triple.writeback-plain-layered](#group-182) |

<a id="group-180"></a>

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

<a id="group-181"></a>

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

<a id="group-182"></a>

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

### data/integrity.yaml

[套件 YAML](../../configs/suites/data/integrity.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-46"></a>`integrity` | [integrity--dual.no-cache.stage-off](#group-183)<br>[integrity--dual.no-cache.stage-on](#group-184) |

<a id="group-183"></a>

#### integrity--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.cross_client_manifest_10k` |

<a id="group-184"></a>

#### integrity--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.chunk_boundary_partial_overwrite` |
| `data.truncate_extend_zero_fill` |
| `data.sparse_seek_write` |

### data/overwrite.yaml

[套件 YAML](../../configs/suites/data/overwrite.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-47"></a>`smoke` | [smoke--single.no-cache.stage-off](#group-185) |

<a id="group-185"></a>

#### smoke--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

### data/read-write.yaml

[套件 YAML](../../configs/suites/data/read-write.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-48"></a>`cache-file-io` | [cache-file-io--dual.no-cache.stage-on](#group-189)<br>[cache-file-io--dual.local-read.stage-off](#group-187)<br>[cache-file-io--dual.local-writeback.all-suffixes](#group-188)<br>[cache-file-io--dual.shared-remote.fill-on-write](#group-190)<br>[cache-file-io--dual.layered-cache](#group-186)<br>[cache-file-io--triple.no-cache.stage-off](#group-194)<br>[cache-file-io--triple.local-read.stage-off](#group-192)<br>[cache-file-io--triple.local-writeback.all-suffixes](#group-193)<br>[cache-file-io--triple.shared-remote.fill-on-write](#group-195)<br>[cache-file-io--triple.layered-cache](#group-191) |

<a id="group-186"></a>

#### cache-file-io--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `io.random_sequential_pattern_matrix` |
| `io.block_size_integrity_matrix` |
| `data.append_visibility` |
| `data.sparse_seek_write` |
| `data.truncate_extend_zero_fill` |
| `data.disjoint_pwrite` |
| `meta.directory_tree_rename_visibility` |

<a id="group-187"></a>

#### cache-file-io--dual.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `io.random_sequential_pattern_matrix` |
| `io.block_size_integrity_matrix` |
| `data.append_visibility` |
| `data.sparse_seek_write` |
| `data.truncate_extend_zero_fill` |
| `data.disjoint_pwrite` |
| `meta.directory_tree_rename_visibility` |

<a id="group-188"></a>

#### cache-file-io--dual.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `io.random_sequential_pattern_matrix` |
| `io.block_size_integrity_matrix` |
| `data.append_visibility` |
| `data.sparse_seek_write` |
| `data.truncate_extend_zero_fill` |
| `data.disjoint_pwrite` |
| `meta.directory_tree_rename_visibility` |

<a id="group-189"></a>

#### cache-file-io--dual.no-cache.stage-on

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `io.random_sequential_pattern_matrix` |
| `io.block_size_integrity_matrix` |
| `data.append_visibility` |
| `data.sparse_seek_write` |
| `data.truncate_extend_zero_fill` |
| `data.disjoint_pwrite` |
| `meta.directory_tree_rename_visibility` |

<a id="group-190"></a>

#### cache-file-io--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `io.random_sequential_pattern_matrix` |
| `io.block_size_integrity_matrix` |
| `data.append_visibility` |
| `data.sparse_seek_write` |
| `data.truncate_extend_zero_fill` |
| `data.disjoint_pwrite` |
| `meta.directory_tree_rename_visibility` |

<a id="group-191"></a>

#### cache-file-io--triple.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |
| `client3` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `data.fdatasync_replace` |

<a id="group-192"></a>

#### cache-file-io--triple.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |
| `client3` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fdatasync_replace` |

<a id="group-193"></a>

#### cache-file-io--triple.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.fdatasync_replace` |

<a id="group-194"></a>

#### cache-file-io--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fdatasync_replace` |

<a id="group-195"></a>

#### cache-file-io--triple.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |
| `client3` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.fdatasync_replace` |

### filesystem/attribute.yaml

[套件 YAML](../../configs/suites/filesystem/attribute.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-49"></a>`metadata-boundaries` | [metadata-boundaries--single.no-cache.stage-off](#group-197)<br>[metadata-boundaries--dual.no-cache.stage-off](#group-196) |

<a id="group-196"></a>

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

<a id="group-197"></a>

#### metadata-boundaries--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.name_byte_boundary` |
| `fs.symlink_failure_lifecycle` |

### filesystem/existing-mounts.yaml

[套件 YAML](../../configs/suites/filesystem/existing-mounts.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-50"></a>`integration` | [integration--single-client](#group-199)<br>[integration--cross-client](#group-198) |
| <a id="suite-51"></a>`quick` | [quick--dual-client](#group-200) |
| <a id="suite-52"></a>`smoke` | [smoke--single-client](#group-201) |

<a id="group-198"></a>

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

<a id="group-199"></a>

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

<a id="group-200"></a>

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

<a id="group-201"></a>

#### smoke--single-client

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

### filesystem/file.yaml

[套件 YAML](../../configs/suites/filesystem/file.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-53"></a>`integration` | [integration--dual.no-cache.stage-off](#group-202)<br>[integration--triple.no-cache.stage-off](#group-204)<br>[integration--single.no-cache.stage-off](#group-203) |
| <a id="suite-54"></a>`regression` | [regression--dual.no-cache.stage-off](#group-205)<br>[regression--triple.no-cache.stage-off](#group-206) |

<a id="group-202"></a>

#### integration--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.write_during_read_consistency` |
| `data.overwrite_reopen_visibility` |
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

<a id="group-203"></a>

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

<a id="group-204"></a>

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

<a id="group-205"></a>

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
| `data.overwrite_reopen_visibility` |
| `data.hardlink_inode_coherence` |
| `xattr.cross_client_visibility` |

<a id="group-206"></a>

#### regression--triple.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `meta.cross_parent_subtree` |

### filesystem/namespace.yaml

[套件 YAML](../../configs/suites/filesystem/namespace.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-55"></a>`namespace-integrity` | [namespace-integrity--single.no-cache.stage-off](#group-208)<br>[namespace-integrity--triple.no-cache.stage-off](#group-209)<br>[namespace-integrity--dual.no-cache.stage-off](#group-207) |
| <a id="suite-56"></a>`namespace-parallel` | [namespace-parallel--triple.no-cache.stage-off](#group-210) |
| <a id="suite-57"></a>`namespace-races` | [namespace-races--triple.no-cache.stage-off](#group-211) |

<a id="group-207"></a>

#### namespace-integrity--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `metadata.denied_mutations` |

<a id="group-208"></a>

#### namespace-integrity--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.rename_nonempty_integrity` |

<a id="group-209"></a>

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

<a id="group-210"></a>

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

<a id="group-211"></a>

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

### filesystem/permission.yaml

[套件 YAML](../../configs/suites/filesystem/permission.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-58"></a>`metadata-p0` | [metadata-p0--single.no-cache.stage-off](#group-213)<br>[metadata-p0--dual.no-cache.stage-off](#group-212) |

<a id="group-212"></a>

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

<a id="group-213"></a>

#### metadata-p0--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.cross_parent_lifecycle` |
| `fs.directory_failure_integrity` |

### filesystem/publication.yaml

[套件 YAML](../../configs/suites/filesystem/publication.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-59"></a>`integration` | [integration--single.no-cache.stage-off](#group-226)<br>[integration--dual.no-cache.stage-off](#group-219)<br>[integration--dual.no-cache.stage-off--data.reopen_sample](#group-221)<br>[integration--dual.no-cache.stage-off--data.reopen_quiet](#group-220)<br>[integration--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-222)<br>[integration--dual.local-read.stage-off](#group-215)<br>[integration--dual.local-read.stage-off--data.reopen_sample](#group-217)<br>[integration--dual.local-read.stage-off--data.reopen_quiet](#group-216)<br>[integration--dual.local-writeback.all-suffixes](#group-218)<br>[integration--dual.shared-remote.fill-on-write](#group-223)<br>[integration--dual.shared-remote.fill-on-write--data.reopen_sample](#group-225)<br>[integration--dual.shared-remote.fill-on-write--data.reopen_quiet](#group-224)<br>[integration--dual.layered-cache](#group-214)<br>[integration--triple.no-cache.stage-off](#group-227) |

<a id="group-214"></a>

#### integration--dual.layered-cache

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） |
| --- |
| `meta.warm_tree_replacement` |

<a id="group-215"></a>

#### integration--dual.local-read.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.unlink_recreate_immediate` |

<a id="group-216"></a>

#### integration--dual.local-read.stage-off--data.reopen_quiet

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.reopen_quiet` |

<a id="group-217"></a>

#### integration--dual.local-read.stage-off--data.reopen_sample

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.reopen_sample` |

<a id="group-218"></a>

#### integration--dual.local-writeback.all-suffixes

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.unlink_recreate_immediate` |

<a id="group-219"></a>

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

<a id="group-220"></a>

#### integration--dual.no-cache.stage-off--data.reopen_quiet

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.reopen_quiet` |

<a id="group-221"></a>

#### integration--dual.no-cache.stage-off--data.reopen_sample

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.reopen_sample` |

<a id="group-222"></a>

#### integration--dual.no-cache.stage-off-reader-fuse-metadata-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | fuse-metadata-off |

| Case（展开顺序） |
| --- |
| `meta.directory_publish_participant` |

<a id="group-223"></a>

#### integration--dual.shared-remote.fill-on-write

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.unlink_recreate_immediate` |

<a id="group-224"></a>

#### integration--dual.shared-remote.fill-on-write--data.reopen_quiet

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.reopen_quiet` |

<a id="group-225"></a>

#### integration--dual.shared-remote.fill-on-write--data.reopen_sample

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.reopen_sample` |

<a id="group-226"></a>

#### integration--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `fs.failed_operations_preserve_state` |
| `metadata.rsync_directory_mtime` |
| `fs.open_offsets_eof` |

<a id="group-227"></a>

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

### management/client-startup-binary.yaml

[套件 YAML](../../configs/suites/management/client-startup-binary.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-60"></a>`client-startup-binary` | [client-startup-binary--single.startup.binary-conf](#group-229)<br>[client-startup-binary--single.startup.binary-args](#group-228) |

<a id="group-228"></a>

#### client-startup-binary--single.startup.binary-args

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

<a id="group-229"></a>

#### client-startup-binary--single.startup.binary-conf

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

### management/client-startup.yaml

[套件 YAML](../../configs/suites/management/client-startup.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-61"></a>`client-startup` | [client-startup--single.startup.dingo-conf](#group-231)<br>[client-startup--single.startup.dingo-args](#group-230)<br>[client-startup--single.startup.dingo-mixed](#group-232) |

<a id="group-230"></a>

#### client-startup--single.startup.dingo-args

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

<a id="group-231"></a>

#### client-startup--single.startup.dingo-conf

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

<a id="group-232"></a>

#### client-startup--single.startup.dingo-mixed

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） |
| --- |
| `fs.smoke` |
| `data.overwrite` |

### management/dirstat.yaml

[套件 YAML](../../configs/suites/management/dirstat.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-62"></a>`accounting` | [accounting--dirstat-control](#group-233) |

<a id="group-233"></a>

#### accounting--dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `dirstat.basic_delta_matrix` |
| `dirstat.rename_accounting` |
| `dirstat.recursive_reconcile` |

### management/quota.yaml

[套件 YAML](../../configs/suites/management/quota.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-63"></a>`integration` | [integration--quota-control](#group-234) |

<a id="group-234"></a>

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

### management/subdir.yaml

[套件 YAML](../../configs/suites/management/subdir.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-64"></a>`integration` | [integration--subdir-scope](#group-236)<br>[integration--subdir-nested](#group-235) |

<a id="group-235"></a>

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

<a id="group-236"></a>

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

### management/trash.yaml

[套件 YAML](../../configs/suites/management/trash.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-65"></a>`integration` | [integration--trash-control](#group-237) |

<a id="group-237"></a>

#### integration--trash-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `trash.delete_restore_integrity` |

### management/warmup.yaml

[套件 YAML](../../configs/suites/management/warmup.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-66"></a>`integration` | [integration--warmup-control](#group-238) |

<a id="group-238"></a>

#### integration--warmup-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `warmup.directory_filelist_matrix` |

### recovery/cache-restart.yaml

[套件 YAML](../../configs/suites/recovery/cache-restart.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-67"></a>`writeback-recovery` | [writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-240)<br>[writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-239) |

<a id="group-239"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_flushed_restart` |

<a id="group-240"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） |
| --- |
| `cache.joint_remote_writeback_pending_restart` |

### recovery/client-crash.yaml

[套件 YAML](../../configs/suites/recovery/client-crash.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-68"></a>`fault` | [fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-243)<br>[fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-244)<br>[fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-241)<br>[fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-245)<br>[fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-242) |

<a id="group-241"></a>

#### fault--dual.local-read.stage-off--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-242"></a>

#### fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-243"></a>

#### fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.fdatasync_open_crash_recovery` |

<a id="group-244"></a>

#### fault--dual.no-cache.stage-on--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

<a id="group-245"></a>

#### fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.fsync_crash_recovery` |

### recovery/crash-diagnostics.yaml

[套件 YAML](../../configs/suites/recovery/crash-diagnostics.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-69"></a>`diagnostics` | [diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-250)<br>[diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-251)<br>[diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-246)<br>[diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-247)<br>[diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-252)<br>[diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-253)<br>[diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-248)<br>[diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-249) |

<a id="group-246"></a>

#### diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-247"></a>

#### diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-248"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-249"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-250"></a>

#### diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-251"></a>

#### diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

<a id="group-252"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.close_only_crash_diagnostic` |

<a id="group-253"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） |
| --- |
| `data.open_unsynced_crash_diagnostic` |

### recovery/remount.yaml

[套件 YAML](../../configs/suites/recovery/remount.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-70"></a>`remount` | [remount--dual.no-cache.stage-off](#group-254) |

<a id="group-254"></a>

#### remount--dual.no-cache.stage-off

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） |
| --- |
| `data.remount_persistence` |

### recovery/writeback.yaml

[套件 YAML](../../configs/suites/recovery/writeback.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-71"></a>`integration` | [integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-257)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-256)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-255) |
| <a id="suite-72"></a>`recovery` | [recovery--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-259)<br>[recovery--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-258)<br>[recovery--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-260) |
| <a id="suite-73"></a>`writeback-limited` | [writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-262)<br>[writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-261) |

<a id="group-255"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_remote_persistence` |

<a id="group-256"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-257"></a>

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

<a id="group-258"></a>

#### recovery--dual.local-writeback.all-suffixes--data.writeback_remote_persistence

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_remote_persistence` |

<a id="group-259"></a>

#### recovery--dual.local-writeback.all-suffixes--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-260"></a>

#### recovery--dual.local-writeback.writer-backlog--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-backlog |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-261"></a>

#### writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery

跨客户端判定：`final-consistency`，窗口 `10s`。

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-backlog |
| `client2` | local-writeback |

| Case（展开顺序） |
| --- |
| `data.writeback_restart_recovery` |

<a id="group-262"></a>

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
| `cache.joint_remote_capacity_cycle` | 已选择 | [cache/eviction.yaml/bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle](#group-6) |
| `cache.joint_remote_delete_recreate` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-10)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_delete_recreate](#group-43) |
| `cache.joint_remote_direct_read` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-11)<br>[cache/fill-policy.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-28)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_direct_read](#group-44) |
| `cache.joint_remote_fill_write_read` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-12)<br>[cache/fill-policy.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-29)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_fill_write_read](#group-45)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_fill_write_read](#group-77)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_fill_write_read](#group-79)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_fill_write_read](#group-81)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_fill_write_read](#group-83)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_fill_write_read](#group-85)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_fill_write_read](#group-87) |
| `cache.joint_remote_lazy_fill_read` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-9)<br>[cache/fill-policy.yaml/smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-27)<br>[cache/member-lifecycle.yaml/integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-50) |
| `cache.joint_remote_node_read` | 已选择 | [cache/fill-policy.yaml/node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-26) |
| `cache.joint_remote_overwrite_refresh` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-13)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-46) |
| `cache.joint_remote_remount_persistence` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-14) |
| `cache.joint_remote_rename_visibility` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-15)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_rename_visibility](#group-47) |
| `cache.joint_remote_repeated_hit` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-16)<br>[cache/fill-policy.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-30)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_repeated_hit](#group-48)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_repeated_hit](#group-78)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_repeated_hit](#group-80)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_repeated_hit](#group-82)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_repeated_hit](#group-84)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_repeated_hit](#group-86)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_repeated_hit](#group-88) |
| `cache.joint_remote_truncate_refresh` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-17)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_truncate_refresh](#group-49) |
| `cache.joint_remote_writeback_flush` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-18) |
| `cache.joint_remote_writeback_flushed_restart` | 已选择 | [recovery/cache-restart.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-239) |
| `cache.joint_remote_writeback_pending_restart` | 已选择 | [recovery/cache-restart.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-240) |
| `cache.layered_path_isolation` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.layered-cache](#group-31) |
| `cache.layered_peer_handoff` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.layered-cache](#group-31) |
| `cache.layered_read` | 已选择 | [cache/layered.yaml/cache-layered-read--single.layered-cache](#group-40)<br>[consistency/visibility.yaml/regression--single.layered-cache](#group-175) |
| `cache.local_disk_read` | 已选择 | [cache/local-hit.yaml/local-read--single.local-read.stage-on](#group-41)<br>[cache/member-lifecycle.yaml/integration--local-disk-cache-cto](#group-51)<br>[cache/read-path.yaml/cache-read-path--single.local-read.stage-on](#group-66) |
| `cache.local_disk_writeback_read` | 已选择 | [cache/member-lifecycle.yaml/integration--local-disk-cache-writeback](#group-52)<br>[cache/read-path.yaml/cache-read-path--single.local-writeback.all-suffixes](#group-71) |
| `cache.local_stage_remote_fill_false_cto_read` | 已选择 | [cache/fill-policy.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-24)<br>[cache/member-lifecycle.yaml/integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-53)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-read](#group-67) |
| `cache.local_stage_remote_fill_false_writeback_read` | 已选择 | [cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-off](#group-69) |
| `cache.local_stage_remote_fill_true_cto_read` | 已选择 | [cache/fill-policy.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-25)<br>[cache/member-lifecycle.yaml/integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-54)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-write](#group-68) |
| `cache.local_stage_remote_fill_true_writeback_read` | 已选择 | [cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-on](#group-70) |
| `cache.member_outage_overwrite_visibility` | 已选择 | [cache/fallback.yaml/fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-7) |
| `cache.member_outage_read` | 已选择 | [cache/fallback.yaml/fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-8) |
| `cache.no_cache_read` | 已选择 | [cache/member-lifecycle.yaml/integration--no-cache](#group-55)<br>[cache/member-lifecycle.yaml/smoke--no-cache](#group-61)<br>[cache/read-path.yaml/cache-read-path--single.no-cache.stage-on](#group-72) |
| `cache.refresh_layered_cycles` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.layered-cache](#group-31)<br>[consistency/visibility.yaml/regression--dual.layered-cache](#group-173) |
| `cache.refresh_layered_recreate` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.layered-cache](#group-31) |
| `cache.refresh_layered_replace` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.layered-cache](#group-31) |
| `cache.refresh_local_cycles` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.local-read.stage-on](#group-32) |
| `cache.refresh_local_overwrite` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.local-read.stage-on](#group-32) |
| `cache.refresh_local_recreate` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.local-read.stage-on](#group-32) |
| `cache.refresh_remote_cycles` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-35) |
| `cache.refresh_remote_replace` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-35) |
| `cache.refresh_remote_shorten` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-35) |
| `cache.refresh_writeback_replace` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.local-writeback.all-suffixes](#group-33) |
| `cache.refresh_writeback_shorten` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.local-writeback.all-suffixes](#group-33) |
| `cache.remote_group_isolation` | 已选择 | [cache/isolation.yaml/peer-cache--dual.split-remote.cto--cache.remote_group_isolation](#group-39) |
| `cache.remote_lazy_reuse` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.shared-remote.fill-on-read](#group-34) |
| `cache.remote_node_reuse` | 已选择 | [cache/isolation.yaml/peer-cache--dual.isolated-remote.fill-on-read--cache.remote_node_reuse](#group-36) |
| `cache.remote_path_isolation` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-35)<br>[cache/isolation.yaml/peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation](#group-37) |
| `cache.remote_peer_handoff` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.shared-remote.fill-on-write](#group-35)<br>[cache/isolation.yaml/peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff](#group-38) |
| `cache.remote_read` | 已选择 | [cache/fill-policy.yaml/isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-23)<br>[cache/member-lifecycle.yaml/integration--remote-reader--cache.remote_read](#group-57)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-write](#group-74) |
| `cache.remote_read_fill_false` | 已选择 | [cache/fill-policy.yaml/isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-22)<br>[cache/member-lifecycle.yaml/integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-56)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-read](#group-73) |
| `cache.remote_writeback_read` | 已选择 | [cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-off](#group-75)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-on](#group-76) |
| `cache_node.capacity_ratio_configuration` | 已选择 | [cache/capacity.yaml/integration--capacity](#group-2) |
| `cache_node.free_space_threshold_10pct` | 已选择 | [cache/capacity.yaml/privileged-integration--threshold-10pct](#group-4) |
| `cache_node.free_space_threshold_5pct` | 已选择 | [cache/capacity.yaml/privileged-integration--threshold-5pct](#group-5) |
| `cache_node.member_delete` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-42)<br>[cache/member.yaml/integration--members](#group-62) |
| `cache_node.member_leave` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-42)<br>[cache/member.yaml/integration--members](#group-62) |
| `cache_node.member_list` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-42)<br>[cache/member.yaml/integration--members](#group-62)<br>[cache/node-startup.yaml/node-startup--members-startup-dingo-args](#group-63)<br>[cache/node-startup.yaml/node-startup--members-startup-dingo-conf](#group-64)<br>[cache/node-startup.yaml/node-startup--members-startup-dingo-mixed](#group-65)<br>[cache/startup-recovery.yaml/startup-recovery--members-startup-heterogeneous](#group-90) |
| `cache_node.member_unlock` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-42)<br>[cache/member.yaml/integration--members](#group-62) |
| `cache_node.member_weight` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-42)<br>[cache/member.yaml/integration--members](#group-62) |
| `cache_node.multi_cache_dirs_initialization` | 已选择 | [cache/capacity.yaml/integration--directories](#group-3) |
| `cache_node.multi_dir_independent_status` | 已选择 | [cache/capacity.yaml/integration--directories](#group-3) |
| `cache_node.multi_dir_size_ratio_initialization` | 已选择 | [cache/capacity.yaml/integration--capacity](#group-2) |
| `cache_node.sigkill_restart` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-42)<br>[cache/member.yaml/integration--members](#group-62)<br>[cache/startup-recovery.yaml/startup-recovery--members-startup-dingo-args](#group-89) |
| `cache_node.sigterm_restart` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-42)<br>[cache/member.yaml/integration--members](#group-62)<br>[cache/startup-recovery.yaml/startup-recovery--members-startup-dingo-args](#group-89) |
| `cache_node.start_args` | 已选择 | [cache/node-startup.yaml/node-startup--members-startup-dingo-args](#group-63) |
| `cache_node.start_conf` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-42)<br>[cache/member.yaml/integration--members](#group-62)<br>[cache/node-startup.yaml/node-startup--members-startup-dingo-conf](#group-64) |
| `cache_node.start_mixed` | 已选择 | [cache/node-startup.yaml/node-startup--members-startup-dingo-mixed](#group-65) |
| `data.alias_append_after_cut` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-182) |
| `data.alias_patch_refresh` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.append_visibility` | 已选择 | [consistency/links-and-attributes.yaml/links--dual.no-cache.stage-off](#group-104)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/namespace.yaml/smoke-io--dual.no-cache.stage-on](#group-142)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-186)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-187)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-188)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-189)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-190)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.chunk_boundary_partial_overwrite` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[data/integrity.yaml/integrity--dual.no-cache.stage-on](#group-184) |
| `data.chunk_cache_matrix` | 已选择 | [consistency/visibility.yaml/cache-consistency--triple.local-read.stage-off](#group-158)<br>[consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix](#group-159) |
| `data.chunk_cut_regrow` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-182) |
| `data.close_only_crash_diagnostic` | 已选择 | [recovery/crash-diagnostics.yaml/diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-246)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-248)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-250)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-252) |
| `data.close_to_open_append_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-96)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-97)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-98)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-99)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-100)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.close_to_open_chunk_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-96)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-97)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-98)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-99)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-100)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.close_to_open_extend_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-96)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-97)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-98)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-99)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-100)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.close_to_open_overwrite_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-96)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-97)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-98)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-99)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-100)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.close_to_open_shrink_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-96)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-97)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-98)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-99)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-100)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.close_to_open_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-96)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-97)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-98)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-99)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-100)<br>[consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-106)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[consistency/visibility.yaml/cache-smoke--dual.local-read.stage-off](#group-163)<br>[consistency/visibility.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-164)<br>[consistency/visibility.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-165)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-200) |
| `data.deep_tree_move` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.disjoint_pwrite` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-186)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-187)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-188)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-189)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-190)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.empty_peer_rewrite` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.fdatasync_open_crash_recovery` | 已选择 | [recovery/client-crash.yaml/fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-243) |
| `data.fdatasync_replace` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-182)<br>[data/read-write.yaml/cache-file-io--triple.layered-cache](#group-191)<br>[data/read-write.yaml/cache-file-io--triple.local-read.stage-off](#group-192)<br>[data/read-write.yaml/cache-file-io--triple.local-writeback.all-suffixes](#group-193)<br>[data/read-write.yaml/cache-file-io--triple.no-cache.stage-off](#group-194)<br>[data/read-write.yaml/cache-file-io--triple.shared-remote.fill-on-write](#group-195) |
| `data.fsync_crash_recovery` | 已选择 | [recovery/client-crash.yaml/fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-241)<br>[recovery/client-crash.yaml/fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-242)<br>[recovery/client-crash.yaml/fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-244)<br>[recovery/client-crash.yaml/fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-245) |
| `data.fsync_two_readers` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.fsync_visibility` | 已选择 | [consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-106)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/namespace.yaml/smoke--dual.no-cache.stage-on](#group-141)<br>[consistency/namespace.yaml/smoke-io--dual.no-cache.stage-on](#group-142)<br>[consistency/visibility.yaml/cache-baseline--dual.local-writeback.all-suffixes](#group-149)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[consistency/visibility.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-164)<br>[consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-167)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-168)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-169)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-170)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-171)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-200) |
| `data.generation_invalidation_matrix` | 已选择 | [consistency/visibility.yaml/cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-157)<br>[consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-161) |
| `data.hardlink_inode_coherence` | 已选择 | [consistency/links-and-attributes.yaml/links--dual.no-cache.stage-off](#group-104)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-205) |
| `data.hardlink_open_fd_lifecycle` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `data.held_alias_rename` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-182) |
| `data.hot_replace` | 已选择 | [consistency/publication.yaml/joint-publication--dual.local-writeback.all-suffixes](#group-145) |
| `data.hot_replace_held` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.local-writeback.all-suffixes](#group-92)<br>[consistency/publication.yaml/joint-publication--dual.local-writeback.all-suffixes](#group-145) |
| `data.linked_name_reuse` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.manifest_first_read` | 已选择 | [consistency/client-p0.yaml/client-p0--triple.no-cache.stage-off](#group-95)<br>[filesystem/publication.yaml/integration--triple.no-cache.stage-off](#group-227) |
| `data.mixed_seam_swap` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.mixed_tail_handoff` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-182) |
| `data.multi_reader_visibility` | 已选择 | [consistency/convergence.yaml/integration--three-clients](#group-102)<br>[consistency/multi-reader.yaml/multi-reader--triple.no-cache.stage-off](#group-136) |
| `data.negative_alias_publish` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-182) |
| `data.open_unsynced_crash_diagnostic` | 已选择 | [recovery/crash-diagnostics.yaml/diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-247)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-249)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-251)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-253) |
| `data.overlap_ranges` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.overlap_serial` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-147) |
| `data.overwrite` | 已选择 | [cache/read-path.yaml/cache-read-path--single.local-read.stage-on](#group-66)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-read](#group-67)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-write](#group-68)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-off](#group-69)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-on](#group-70)<br>[cache/read-path.yaml/cache-read-path--single.local-writeback.all-suffixes](#group-71)<br>[cache/read-path.yaml/cache-read-path--single.no-cache.stage-on](#group-72)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-read](#group-73)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-write](#group-74)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-off](#group-75)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-on](#group-76)<br>[data/overwrite.yaml/smoke--single.no-cache.stage-off](#group-185)<br>[filesystem/existing-mounts.yaml/integration--single-client](#group-199)<br>[filesystem/existing-mounts.yaml/smoke--single-client](#group-201)<br>[management/client-startup-binary.yaml/client-startup-binary--single.startup.binary-args](#group-228)<br>[management/client-startup-binary.yaml/client-startup-binary--single.startup.binary-conf](#group-229)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-args](#group-230)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-conf](#group-231)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-mixed](#group-232) |
| `data.overwrite_read_race` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.overwrite_reopen_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-96)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-97)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-98)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-99)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-100)<br>[consistency/visibility.yaml/reopen-and-manifest--dual.no-cache.stage-off](#group-176)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-off](#group-177)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-205) |
| `data.overwrite_visibility` | 已选择 | [consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-106)<br>[consistency/visibility.yaml/cache-baseline--dual.local-read.stage-on](#group-148)<br>[consistency/visibility.yaml/cache-baseline--dual.no-cache.stage-on](#group-150)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-156)<br>[consistency/visibility.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-166)<br>[consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-167)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-168)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-169)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-170)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-171)<br>[consistency/visibility.yaml/cross-client-visibility--dual.writer-no-cache.reader-shared-remote](#group-172)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-200) |
| `data.pwrite_history` | 已选择 | [consistency/client-p0.yaml/client-p0--triple.no-cache.stage-off](#group-95)<br>[consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-147) |
| `data.recreate_dual_write` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.recreate_held_updates` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.regrow_cycles` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.remote_cache_overwrite_visibility` | 已选择 | [cache/fill-policy.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-19)<br>[cache/member-lifecycle.yaml/integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-58)<br>[consistency/visibility.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-156)<br>[consistency/visibility.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-166) |
| `data.remote_shared_cache_overwrite_visibility` | 已选择 | [cache/fill-policy.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-20)<br>[cache/member-lifecycle.yaml/integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-59)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[consistency/visibility.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-165) |
| `data.remount_persistence` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[recovery/remount.yaml/remount--dual.no-cache.stage-off](#group-254) |
| `data.rename_held_write` | 已选择 | [filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-219) |
| `data.rename_open_fd_persistence` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `data.reopen_quiet` | 已选择 | [filesystem/publication.yaml/integration--dual.local-read.stage-off--data.reopen_quiet](#group-216)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off--data.reopen_quiet](#group-220)<br>[filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write--data.reopen_quiet](#group-224) |
| `data.reopen_sample` | 已选择 | [filesystem/publication.yaml/integration--dual.local-read.stage-off--data.reopen_sample](#group-217)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off--data.reopen_sample](#group-221)<br>[filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write--data.reopen_sample](#group-225) |
| `data.replace_alias_race` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.replace_held_updates` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.replace_linked_pair` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.rotate_then_patch` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.same_page_writes` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.seam_handoff` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.seeded_boundary_patches` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.serial_strict_matrix` | 已选择 | [consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.shrink_prefix_race` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.shrink_read_race` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.shrink_sparse_patch` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.size_transition_matrix` | 已选择 | [consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[consistency/visibility.yaml/cache-consistency--dual.no-cache.stage-off](#group-154)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.sliding_handoff` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.sparse_double_seam` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-182) |
| `data.sparse_seek_write` | 已选择 | [consistency/links-and-attributes.yaml/links--dual.no-cache.stage-off](#group-104)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[data/integrity.yaml/integrity--dual.no-cache.stage-on](#group-184)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-186)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-187)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-188)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-189)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-190)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.symlink_semantics` | 已选择 | [consistency/links-and-attributes.yaml/links--dual.no-cache.stage-off](#group-104)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `data.sync_rename_close` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-182) |
| `data.truncate_append_continuous_visibility` | 已选择 | [consistency/concurrent.yaml/continuous--dual.no-cache.stage-off](#group-101)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.truncate_append_visibility` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.truncate_extend_zero_fill` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/cache-baseline--dual.local-writeback.all-suffixes](#group-149)<br>[data/integrity.yaml/integrity--dual.no-cache.stage-on](#group-184)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-186)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-187)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-188)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-189)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-190)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.truncate_open_fd_visibility` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `data.truncate_patch_cycles` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `data.truncate_visibility` | 已选择 | [consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-106)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/namespace.yaml/smoke-io--dual.no-cache.stage-on](#group-142)<br>[consistency/visibility.yaml/cache-baseline--dual.local-read.stage-on](#group-148)<br>[consistency/visibility.yaml/cache-baseline--dual.local-writeback.all-suffixes](#group-149)<br>[consistency/visibility.yaml/cache-baseline--dual.shared-remote.fill-on-write](#group-151)<br>[consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-167)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-168)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-169)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-170)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-171)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-200) |
| `data.two_writer_truncate_append` | 已选择 | [consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-123)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-124)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-125)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-126)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-127)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-128)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-129)<br>[consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-162) |
| `data.unlink_open_fd` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.unlink_recreate_immediate` | 已选择 | [consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-167)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-168)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-169)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-170)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-171)<br>[filesystem/publication.yaml/integration--dual.local-read.stage-off](#group-215)<br>[filesystem/publication.yaml/integration--dual.local-writeback.all-suffixes](#group-218)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-219)<br>[filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write](#group-223) |
| `data.unlink_recreate_visibility` | 已选择 | [consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-106)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/cache-baseline--dual.local-read.stage-on](#group-148)<br>[consistency/visibility.yaml/cache-baseline--dual.local-writeback.all-suffixes](#group-149)<br>[consistency/visibility.yaml/cache-baseline--dual.shared-remote.fill-on-write](#group-151)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-156)<br>[consistency/visibility.yaml/cache-smoke--dual.local-read.stage-off](#group-163)<br>[consistency/visibility.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-166)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-200) |
| `data.write_during_read_consistency` | 已选择 | [consistency/metadata.yaml/diagnostics--dual.no-cache.off-attr-zero](#group-108)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.off-inode-zero](#group-109)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-off](#group-112)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-off](#group-177)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-205) |
| `data.writeback_recreate_inode` | 已选择 | [consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-160) |
| `data.writeback_remote_persistence` | 已选择 | [recovery/writeback.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-255)<br>[recovery/writeback.yaml/recovery--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-258) |
| `data.writeback_rename_held_fd` | 已选择 | [consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-160) |
| `data.writeback_rename_publish` | 已选择 | [consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `data.writeback_restart_recovery` | 已选择 | [recovery/writeback.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-256)<br>[recovery/writeback.yaml/recovery--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-259)<br>[recovery/writeback.yaml/recovery--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-260)<br>[recovery/writeback.yaml/writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-261) |
| `data.writeback_stale_stage_no_replay` | 已选择 | [recovery/writeback.yaml/integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-257)<br>[recovery/writeback.yaml/writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-262) |
| `data.writer_return` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-180)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-181) |
| `dirstat.basic_delta_matrix` | 已选择 | [management/dirstat.yaml/accounting--dirstat-control](#group-233) |
| `dirstat.recursive_reconcile` | 已选择 | [management/dirstat.yaml/accounting--dirstat-control](#group-233) |
| `dirstat.rename_accounting` | 已选择 | [management/dirstat.yaml/accounting--dirstat-control](#group-233) |
| `fs.cross_parent_lifecycle` | 已选择 | [filesystem/permission.yaml/metadata-p0--single.no-cache.stage-off](#group-213) |
| `fs.directory_failure_integrity` | 已选择 | [filesystem/permission.yaml/metadata-p0--single.no-cache.stage-off](#group-213) |
| `fs.failed_operations_preserve_state` | 已选择 | [filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-226) |
| `fs.name_byte_boundary` | 已选择 | [filesystem/attribute.yaml/metadata-boundaries--single.no-cache.stage-off](#group-197) |
| `fs.open_offsets_eof` | 已选择 | [filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-226) |
| `fs.rename_nonempty_integrity` | 已选择 | [filesystem/namespace.yaml/namespace-integrity--single.no-cache.stage-off](#group-208) |
| `fs.smoke` | 已选择 | [cache/read-path.yaml/cache-read-path--single.local-read.stage-on](#group-66)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-read](#group-67)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-write](#group-68)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-off](#group-69)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-on](#group-70)<br>[cache/read-path.yaml/cache-read-path--single.local-writeback.all-suffixes](#group-71)<br>[cache/read-path.yaml/cache-read-path--single.no-cache.stage-on](#group-72)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-read](#group-73)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-write](#group-74)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-off](#group-75)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-on](#group-76)<br>[data/overwrite.yaml/smoke--single.no-cache.stage-off](#group-185)<br>[filesystem/existing-mounts.yaml/integration--single-client](#group-199)<br>[filesystem/existing-mounts.yaml/smoke--single-client](#group-201)<br>[management/client-startup-binary.yaml/client-startup-binary--single.startup.binary-args](#group-228)<br>[management/client-startup-binary.yaml/client-startup-binary--single.startup.binary-conf](#group-229)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-args](#group-230)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-conf](#group-231)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-mixed](#group-232) |
| `fs.symlink_failure_lifecycle` | 已选择 | [filesystem/attribute.yaml/metadata-boundaries--single.no-cache.stage-off](#group-197) |
| `io.block_size_integrity_matrix` | 已选择 | [data/read-write.yaml/cache-file-io--dual.layered-cache](#group-186)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-187)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-188)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-189)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-190)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `io.random_sequential_pattern_matrix` | 已选择 | [data/read-write.yaml/cache-file-io--dual.layered-cache](#group-186)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-187)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-188)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-189)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-190)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `meta.batch_namespace_visibility` | 已选择 | [consistency/metadata.yaml/diagnostics--dual.no-cache.on-dentry-zero](#group-110)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-entry-zero](#group-111)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-on](#group-113)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.cross_parent_replace_read` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-210) |
| `meta.cross_parent_reuse` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-210) |
| `meta.cross_parent_subtree` | 已选择 | [filesystem/file.yaml/regression--triple.no-cache.stage-off](#group-206)<br>[filesystem/namespace.yaml/namespace-integrity--triple.no-cache.stage-off](#group-209) |
| `meta.deep_path_functionality` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.directory_publish_cold` | 已选择 | [filesystem/publication.yaml/integration--triple.no-cache.stage-off](#group-227) |
| `meta.directory_publish_participant` | 已选择 | [filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-219)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-222) |
| `meta.directory_tree_rename_visibility` | 已选择 | [consistency/metadata.yaml/diagnostics--dual.no-cache.on-dentry-zero](#group-110)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-entry-zero](#group-111)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-on](#group-113)<br>[consistency/metadata.yaml/diagnostics--dual.shared-remote.fill-dentry-zero](#group-114)<br>[consistency/metadata.yaml/diagnostics--dual.shared-remote.fill-entry-zero](#group-115)<br>[consistency/metadata.yaml/diagnostics--dual.shared-remote.fill-on-write](#group-116)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[consistency/visibility.yaml/regression--dual.shared-remote.fill-on-write](#group-174)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-on](#group-178)<br>[consistency/visibility.yaml/visibility--dual.shared-remote.fill-on-write](#group-179)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-186)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-187)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-188)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-189)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-190)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.exclusive_create_race` | 已选择 | [filesystem/namespace.yaml/namespace-races--triple.no-cache.stage-off](#group-211) |
| `meta.file_directory_race` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-210) |
| `meta.mkdir_race` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-210) |
| `meta.negative_dentry_create_publish` | 已选择 | [consistency/links-and-attributes.yaml/metadata--dual.no-cache.stage-off](#group-105)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.default-suffix](#group-130)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-131)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-132)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-133)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-134)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-135)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.negative_dentry_rename_publish` | 已选择 | [consistency/metadata.yaml/metadata-single--dual.local-writeback.default-suffix](#group-130)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-131)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-132)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-133)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-134)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-135)<br>[consistency/namespace.yaml/integration--dual.no-cache.reader-fuse-metadata-off](#group-137)<br>[consistency/namespace.yaml/integration--dual.no-cache.reader-vfs-dentry-off](#group-138)<br>[consistency/namespace.yaml/integration--dual.no-cache.reader-vfs-inode-attr-off](#group-139)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.parallel_create_unlink` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-210) |
| `meta.parallel_rename` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-210) |
| `meta.publish_add` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-147) |
| `meta.publish_delete` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-147) |
| `meta.publish_edit` | 已选择 | [consistency/client-p0.yaml/client-p0--triple.no-cache.stage-off](#group-95)<br>[consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-147) |
| `meta.publish_first` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-147) |
| `meta.publish_negative` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.no-cache.stage-off](#group-93)<br>[consistency/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-146) |
| `meta.publish_peer_changes` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-147) |
| `meta.publish_positive` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.no-cache.stage-off](#group-93)<br>[consistency/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-146) |
| `meta.readdir_mutation` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.readdir_pagination_large_dir` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.remote_cache_rename_overwrite_atomicity` | 已选择 | [cache/fill-policy.yaml/isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-21)<br>[cache/member-lifecycle.yaml/integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-60)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[consistency/visibility.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-165) |
| `meta.remote_metadata_matrix` | 已选择 | [consistency/metadata-isolation.yaml/remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-107)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.fill-on-write](#group-117)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-118)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-119)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-fuse-off](#group-120)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-121)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-vfs-off](#group-122)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.default-suffix](#group-130)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-131)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-132)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-133)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-134)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-135)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-155)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.rename_overwrite_atomicity` | 已选择 | [consistency/links-and-attributes.yaml/metadata--dual.no-cache.stage-off](#group-105)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-153)<br>[consistency/visibility.yaml/cache-smoke--dual.local-read.stage-off](#group-163)<br>[consistency/visibility.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-164)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-on](#group-178)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.rename_overwrite_strict` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.no-cache.stage-off](#group-93)<br>[consistency/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-146) |
| `meta.rename_recreate_old_visibility` | 已选择 | [consistency/metadata.yaml/diagnostics--dual.no-cache.on-dentry-zero](#group-110)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-entry-zero](#group-111)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-on](#group-113)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-on](#group-178)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.rename_unlink_race` | 已选择 | [filesystem/namespace.yaml/namespace-races--triple.no-cache.stage-off](#group-211) |
| `meta.rename_visibility` | 已选择 | [consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-106)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[consistency/namespace.yaml/smoke--dual.no-cache.stage-on](#group-141)<br>[consistency/namespace.yaml/smoke-io--dual.no-cache.stage-on](#group-142)<br>[consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-167)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-168)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-169)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-170)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-171)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-200) |
| `meta.replace_open_snapshot` | 已选择 | [filesystem/attribute.yaml/metadata-boundaries--dual.no-cache.stage-off](#group-196) |
| `meta.single_dir_create_visibility` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-140)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198) |
| `meta.swap_layered` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.layered-cache](#group-91)<br>[consistency/publication.yaml/joint-publication--dual.layered-cache](#group-143) |
| `meta.swap_local` | 已选择 | [consistency/publication.yaml/joint-publication--dual.local-read.stage-on](#group-144) |
| `meta.swap_plain` | 已选择 | [consistency/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-146) |
| `meta.unlink_open_race` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-212) |
| `meta.warm_exclusive_create` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-210) |
| `meta.warm_tree_replacement` | 已选择 | [filesystem/publication.yaml/integration--dual.layered-cache](#group-214)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-219) |
| `metadata.access_revocation` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-212) |
| `metadata.alias_permission` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-212) |
| `metadata.creation_mask` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-212) |
| `metadata.cross_client_manifest_10k` | 已选择 | [consistency/visibility.yaml/reopen-and-manifest--dual.no-cache.stage-off](#group-176)<br>[data/integrity.yaml/integrity--dual.no-cache.stage-off](#group-183)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `metadata.ctime_cross_client` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-204) |
| `metadata.denied_mutations` | 已选择 | [filesystem/namespace.yaml/namespace-integrity--dual.no-cache.stage-off](#group-207) |
| `metadata.directory_access_cycle` | 已选择 | [filesystem/attribute.yaml/metadata-boundaries--dual.no-cache.stage-off](#group-196) |
| `metadata.directory_attr_roundtrip` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-204) |
| `metadata.group_mask` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-212) |
| `metadata.mtime_cross_client` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-204) |
| `metadata.permission_change_visibility` | 已选择 | [consistency/convergence.yaml/integration--three-clients](#group-102)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-204) |
| `metadata.readdir_stat_manifest_consistency` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-204) |
| `metadata.rename_overwrite_identity` | 已选择 | [consistency/links-and-attributes.yaml/convergence--triple.no-cache.stage-off](#group-103)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-204) |
| `metadata.replace_permission` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-212) |
| `metadata.rsync_directory_mtime` | 已选择 | [consistency/client-p0.yaml/client-p0--single.no-cache.stage-off](#group-94)<br>[filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-226) |
| `metadata.rsync_incremental` | 已选择 | [application/tools.yaml/tools--dual.no-cache.stage-off](#group-1) |
| `metadata.rsync_small_file_dataset` | 已选择 | [application/tools.yaml/tools--dual.no-cache.stage-off](#group-1) |
| `metadata.setgid_directory` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-212) |
| `metadata.tar_backup_restore` | 已选择 | [application/tools.yaml/tools--dual.no-cache.stage-off](#group-1)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.off-attr-zero](#group-108)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.off-inode-zero](#group-109)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-off](#group-112)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-off](#group-177)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-205) |
| `metadata.three_client_convergence` | 已选择 | [consistency/convergence.yaml/integration--three-clients](#group-102)<br>[consistency/links-and-attributes.yaml/convergence--triple.no-cache.stage-off](#group-103)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-204) |
| `metadata.unlink_recreate_identity` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-204) |
| `mount_subdir.bidirectional_visibility` | 已选择 | [management/subdir.yaml/integration--subdir-scope](#group-236) |
| `mount_subdir.nested_mapping` | 已选择 | [management/subdir.yaml/integration--subdir-nested](#group-235) |
| `mount_subdir.remount_persistence` | 已选择 | [management/subdir.yaml/integration--subdir-scope](#group-236) |
| `mount_subdir.rename_boundary_visibility` | 已选择 | [management/subdir.yaml/integration--subdir-nested](#group-235) |
| `quota.cross_directory_move_accounting` | 已选择 | [management/quota.yaml/integration--quota-control](#group-234) |
| `quota.fs_capacity_boundary` | 已选择 | [management/quota.yaml/integration--quota-control](#group-234) |
| `quota.fs_inode_boundary` | 已选择 | [management/quota.yaml/integration--quota-control](#group-234) |
| `quota.mutation_reclaim_matrix` | 已选择 | [management/quota.yaml/integration--quota-control](#group-234) |
| `quota.subdir_capacity_inode_matrix` | 已选择 | [management/quota.yaml/integration--quota-control](#group-234) |
| `trash.delete_restore_integrity` | 已选择 | [management/trash.yaml/integration--trash-control](#group-237) |
| `warmup.directory_filelist_matrix` | 已选择 | [management/warmup.yaml/integration--warmup-control](#group-238) |
| `xattr.cross_client_visibility` | 已选择 | [consistency/links-and-attributes.yaml/metadata--dual.no-cache.stage-off](#group-105)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-205) |
| `xattr.cross_directory_move_preservation` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `xattr.hardlink_inode_sharing` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `xattr.large_value_boundary` | 已选择 | [filesystem/existing-mounts.yaml/integration--single-client](#group-199)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-203) |
| `xattr.lifecycle_matrix` | 已选择 | [filesystem/existing-mounts.yaml/integration--single-client](#group-199)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-203) |
| `xattr.namespace_mutation_matrix` | 已选择 | [filesystem/existing-mounts.yaml/integration--single-client](#group-199)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-203) |
| `xattr.rename_preservation` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `xattr.truncate_preservation` | 已选择 | [filesystem/existing-mounts.yaml/integration--cross-client](#group-198)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-202) |
| `xattr.unlink_recreate_isolation` | 已选择 | [filesystem/existing-mounts.yaml/integration--single-client](#group-199)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-203) |
