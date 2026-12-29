# 正式 Suite 覆盖清单

> 本清单由配置自动生成。v4 矩阵按正式参考环境筛选缓存路径。更新用 `go run ./cmd/dingofs-test-runner-suite-doc`，校验用 `go run ./cmd/dingofs-test-runner-suite-doc --check`。

查 Run 范围、资源和权限，见[入口索引](suite-index.md)。按预设查适用用例，见[客户端预设与 Case 覆盖矩阵](#客户端预设与-case-覆盖矩阵)。按测试目标选择入口，见[套件选择指南](../suite-selection.md)。按用例 ID 查所属 Group，见[Case 覆盖索引](#case-覆盖索引)。

60 份配置定义了 91 个 Suite 和 356 个 Group。按每个 Group 计一次，共 904 个用例实例，选用了 283 个不同 Case（共注册 283 个）。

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
| `cache/local-invalidation.yaml` | [cache-local-invalidation](#suite-14) | 3 | 7 |
| `cache/member-lifecycle.yaml` | [integration](#suite-15) | 19 | 26 |
| `cache/member-lifecycle.yaml` | [smoke](#suite-16) | 1 | 1 |
| `cache/member.yaml` | [integration](#suite-17) | 1 | 8 |
| `cache/node-startup.yaml` | [node-startup](#suite-18) | 3 | 6 |
| `cache/read-path.yaml` | [cache-read-path](#suite-19) | 11 | 33 |
| `cache/startup-compatibility.yaml` | [startup-compatibility](#suite-20) | 12 | 12 |
| `cache/startup-recovery.yaml` | [startup-recovery](#suite-21) | 2 | 3 |

### consistency

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `consistency/cache-expiry.yaml` | [cache-expiry](#suite-22) | 2 | 3 |
| `consistency/client-p0.yaml` | [client-p0](#suite-23) | 5 | 9 |
| `consistency/close-to-open.yaml` | [close-to-open](#suite-24) | 5 | 35 |
| `consistency/concurrent.yaml` | [continuous](#suite-25) | 1 | 1 |
| `consistency/convergence.yaml` | [integration](#suite-26) | 1 | 3 |
| `consistency/cto-matrix.yaml` | [cto-baseline](#suite-27) | 1 | 9 |
| `consistency/cto-matrix.yaml` | [cto-matrix](#suite-28) | 4 | 28 |
| `consistency/links-and-attributes.yaml` | [convergence](#suite-29) | 1 | 2 |
| `consistency/links-and-attributes.yaml` | [dual-regression](#suite-30) | 1 | 52 |
| `consistency/links-and-attributes.yaml` | [links](#suite-31) | 1 | 4 |
| `consistency/links-and-attributes.yaml` | [metadata](#suite-32) | 1 | 3 |
| `consistency/links-and-attributes.yaml` | [quick](#suite-33) | 1 | 6 |
| `consistency/links-and-attributes.yaml` | [three-client](#suite-34) | 1 | 1 |
| `consistency/metadata-isolation.yaml` | [remote-metadata](#suite-35) | 1 | 1 |
| `consistency/metadata.yaml` | [diagnostics](#suite-36) | 9 | 18 |
| `consistency/metadata.yaml` | [metadata-cache](#suite-37) | 13 | 13 |
| `consistency/metadata.yaml` | [metadata-single](#suite-38) | 6 | 18 |
| `consistency/multi-reader.yaml` | [multi-reader](#suite-39) | 1 | 1 |
| `consistency/namespace.yaml` | [integration](#suite-40) | 4 | 26 |
| `consistency/namespace.yaml` | [smoke](#suite-41) | 1 | 2 |
| `consistency/namespace.yaml` | [smoke-io](#suite-42) | 1 | 4 |
| `consistency/publication-reads.yaml` | [publication-reads](#suite-43) | 6 | 6 |
| `consistency/publication.yaml` | [joint-publication](#suite-44) | 5 | 15 |
| `consistency/visibility.yaml` | [cache-baseline](#suite-45) | 4 | 10 |
| `consistency/visibility.yaml` | [cache-consistency](#suite-46) | 16 | 42 |
| `consistency/visibility.yaml` | [cache-smoke](#suite-47) | 4 | 12 |
| `consistency/visibility.yaml` | [cross-client-visibility](#suite-48) | 6 | 26 |
| `consistency/visibility.yaml` | [regression](#suite-49) | 3 | 3 |
| `consistency/visibility.yaml` | [reopen-and-manifest](#suite-50) | 1 | 2 |
| `consistency/visibility.yaml` | [visibility](#suite-51) | 3 | 7 |

### data

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `data/basic-io.yaml` | [basic-io](#suite-52) | 5 | 15 |
| `data/boundary-io.yaml` | [boundary-io](#suite-53) | 7 | 11 |
| `data/client-io.yaml` | [client-io](#suite-54) | 19 | 23 |
| `data/client-io.yaml` | [regression](#suite-55) | 4 | 4 |
| `data/concurrent-io.yaml` | [data-transitions](#suite-56) | 3 | 47 |
| `data/file-patterns.yaml` | [file-patterns](#suite-57) | 14 | 18 |
| `data/file-patterns.yaml` | [regression](#suite-58) | 1 | 1 |
| `data/integrity.yaml` | [integrity](#suite-59) | 2 | 4 |
| `data/mapped-io.yaml` | [mapped-io](#suite-60) | 1 | 2 |
| `data/overwrite.yaml` | [smoke](#suite-61) | 1 | 2 |
| `data/random-mutation.yaml` | [random-mutation](#suite-62) | 5 | 5 |
| `data/range-io.yaml` | [range-io](#suite-63) | 2 | 6 |
| `data/read-write.yaml` | [cache-file-io](#suite-64) | 10 | 40 |
| `data/request-size.yaml` | [large-requests](#suite-65) | 6 | 6 |
| `data/request-size.yaml` | [request-size](#suite-66) | 6 | 6 |

### filesystem

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `filesystem/attribute.yaml` | [metadata-boundaries](#suite-67) | 2 | 4 |
| `filesystem/existing-mounts.yaml` | [integration](#suite-68) | 2 | 58 |
| `filesystem/existing-mounts.yaml` | [quick](#suite-69) | 1 | 6 |
| `filesystem/existing-mounts.yaml` | [smoke](#suite-70) | 1 | 2 |
| `filesystem/file.yaml` | [integration](#suite-71) | 3 | 31 |
| `filesystem/file.yaml` | [regression](#suite-72) | 3 | 10 |
| `filesystem/namespace.yaml` | [namespace-integrity](#suite-73) | 3 | 3 |
| `filesystem/namespace.yaml` | [namespace-parallel](#suite-74) | 1 | 7 |
| `filesystem/namespace.yaml` | [namespace-races](#suite-75) | 1 | 2 |
| `filesystem/permission.yaml` | [metadata-p0](#suite-76) | 2 | 9 |
| `filesystem/publication.yaml` | [integration](#suite-77) | 14 | 20 |

### management

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `management/client-startup-binary.yaml` | [client-startup-binary](#suite-78) | 2 | 4 |
| `management/client-startup.yaml` | [client-startup](#suite-79) | 3 | 6 |
| `management/dirstat.yaml` | [accounting](#suite-80) | 1 | 3 |
| `management/quota.yaml` | [integration](#suite-81) | 1 | 5 |
| `management/subdir.yaml` | [integration](#suite-82) | 2 | 4 |
| `management/trash.yaml` | [integration](#suite-83) | 1 | 1 |
| `management/warmup.yaml` | [integration](#suite-84) | 1 | 1 |

### recovery

| 配置文件 | Suite | Group 数 | 用例实例数 |
| --- | --- | ---: | ---: |
| `recovery/cache-restart.yaml` | [writeback-recovery](#suite-85) | 2 | 2 |
| `recovery/client-crash.yaml` | [fault](#suite-86) | 5 | 5 |
| `recovery/crash-diagnostics.yaml` | [diagnostics](#suite-87) | 8 | 8 |
| `recovery/remount.yaml` | [remount](#suite-88) | 1 | 1 |
| `recovery/writeback.yaml` | [integration](#suite-89) | 3 | 3 |
| `recovery/writeback.yaml` | [recovery](#suite-90) | 3 | 3 |
| `recovery/writeback.yaml` | [writeback-limited](#suite-91) | 2 | 2 |

## 客户端预设与 Case 覆盖矩阵

从客户端参数库读取 49 个预设。按参考环境筛选后的 Suite 任务和 Case 实际绑定的角色统计，同一预设下的 Case 按 ID 去重。这里只展示计划覆盖，执行结果和命中路径需查本次报告。

### 远程缓存组合

只统计两份远程参数库中开启暂存的基础组合。括号内为关联的 Case 数，空格表示尚未定义该预设。见[空缺组合评估](../../configs/profiles/clients/README.md#空缺组合评估)。

| 本地模式 | 写时填充 | 写回 | 共享组 | 独立组 |
| --- | --- | --- | --- | --- |
| 分层缓存 | 开 | 关 | [`local-and-remote-cache`](#preset-local-and-remote-cache)（44） | — |
| 分层缓存 | 开 | 开 | — | — |
| 分层缓存 | 关 | 关 | — | — |
| 分层缓存 | 关 | 开 | — | — |
| 仅本地暂存 | 开 | 关 | [`local-stage-shared-remote-fill-on-write`](#preset-local-stage-shared-remote-fill-on-write)（3） | [`local-stage-remote-fill-on-write`](#preset-local-stage-remote-fill-on-write)（1） |
| 仅本地暂存 | 开 | 开 | [`local-stage-shared-remote-writeback-fill-on`](#preset-local-stage-shared-remote-writeback-fill-on)（3） | — |
| 仅本地暂存 | 关 | 关 | [`local-stage-shared-remote-fill-on-read`](#preset-local-stage-shared-remote-fill-on-read)（3） | [`local-stage-remote-fill-on-read`](#preset-local-stage-remote-fill-on-read)（1） |
| 仅本地暂存 | 关 | 开 | [`local-stage-shared-remote-writeback-fill-off`](#preset-local-stage-shared-remote-writeback-fill-off)（3） | — |
| 仅远程组 | 开 | 关 | [`shared-remote-fill-on-write`](#preset-shared-remote-fill-on-write)（60） | [`remote-fill-on-write`](#preset-remote-fill-on-write)（17） |
| 仅远程组 | 开 | 开 | [`shared-remote-writeback-fill-on`](#preset-shared-remote-writeback-fill-on)（3） | [`remote-writeback`](#preset-remote-writeback)（3） |
| 仅远程组 | 关 | 关 | [`shared-remote-fill-on-read`](#preset-shared-remote-fill-on-read)（4） | [`remote-fill-on-read`](#preset-remote-fill-on-read)（6） |
| 仅远程组 | 关 | 开 | [`shared-remote-writeback-fill-off`](#preset-shared-remote-writeback-fill-off)（3） | — |

### 各预设适用的 Case

“默认”表示 YAML 未指定。选择 Suite 链接可查各批次的角色和用例。

| 客户端预设 | 存储 / 本地读 / 暂存 | 缓存组 / 填充 / 写回 | 其他显式设置 | Suite | Case 数 | Case ID |
| --- | --- | --- | --- | --- | ---: | --- |
| <a id="preset-cto-direct"></a>[`cto-direct`](../../configs/profiles/clients/cto.yaml) | none / 关 / 开 | — / 关 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>VFS Chunk 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE 直接 I/O 开<br>FUSE 保留页缓存 关<br>小文件预热 关 | [consistency/cto-matrix/cto-baseline](#suite-27)<br>[consistency/cto-matrix/cto-matrix](#suite-28)<br>[data/boundary-io/boundary-io](#suite-53) | 10 | `data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.overwrite_reopen_visibility`<br>`data.truncate_append_handoff`<br>`data.truncate_open_fd_visibility`<br>`data.write_during_read_consistency` |
| <a id="preset-fuse-metadata-off"></a>[`fuse-metadata-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/cache-expiry/cache-expiry](#suite-22)<br>[consistency/namespace/integration](#suite-40)<br>[filesystem/publication/integration](#suite-77) | 4 | `meta.directory_publish_participant`<br>`meta.negative_dentry_rename_publish`<br>`meta.rename_visibility`<br>`metadata.ctime_cross_client` |
| <a id="preset-local-and-remote-cache"></a>[`local-and-remote-cache`](../../configs/profiles/clients/remote-shared.yaml) | disk / 开 / 开 | shared / 开 / 关 | — | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/layered/cache-layered-read](#suite-12)<br>[consistency/client-p0/client-p0](#suite-23)<br>[consistency/close-to-open/close-to-open](#suite-24)<br>[consistency/publication/joint-publication](#suite-44)<br>[consistency/visibility/cache-consistency](#suite-46)<br>[consistency/visibility/cross-client-visibility](#suite-48)<br>[consistency/visibility/regression](#suite-49)<br>[data/basic-io/basic-io](#suite-52)<br>[data/boundary-io/boundary-io](#suite-53)<br>[data/client-io/client-io](#suite-54)<br>[data/concurrent-io/data-transitions](#suite-56)<br>[data/file-patterns/file-patterns](#suite-57)<br>[data/read-write/cache-file-io](#suite-64)<br>[filesystem/publication/integration](#suite-77) | 44 | `cache.layered_path_isolation`<br>`cache.layered_peer_handoff`<br>`cache.layered_read`<br>`cache.refresh_layered_cycles`<br>`cache.refresh_layered_recreate`<br>`cache.refresh_layered_replace`<br>`data.alias_append_after_cut`<br>`data.append_visibility`<br>`data.chunk_cut_regrow`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fdatasync_replace`<br>`data.fsync_visibility`<br>`data.generation_first_open`<br>`data.generation_invalidation_matrix`<br>`data.held_alias_rename`<br>`data.mixed_tail_handoff`<br>`data.negative_alias_publish`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.size_boundary_transitions`<br>`data.sparse_double_seam`<br>`data.sparse_seek_write`<br>`data.sync_rename_close`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`io.block_size_integrity_matrix`<br>`io.random_mixed`<br>`io.random_reopen_cold`<br>`io.random_reopen_hot`<br>`io.random_reopen_quiet`<br>`io.random_sequential_pattern_matrix`<br>`io.random_write_peer_read`<br>`io.random_write_sequential_read`<br>`meta.directory_tree_rename_visibility`<br>`meta.rename_visibility`<br>`meta.swap_layered`<br>`meta.warm_tree_replacement` |
| <a id="preset-local-read-cache"></a>[`local-read-cache`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 关 | — | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/local-hit/local-read](#suite-13)<br>[cache/local-invalidation/cache-local-invalidation](#suite-14)<br>[cache/member-lifecycle/integration](#suite-15)<br>[cache/read-path/cache-read-path](#suite-19)<br>[consistency/cto-matrix/cto-matrix](#suite-28)<br>[consistency/publication/joint-publication](#suite-44)<br>[consistency/visibility/cache-baseline](#suite-45)<br>[data/basic-io/basic-io](#suite-52)<br>[data/file-patterns/file-patterns](#suite-57) | 28 | `cache.local_disk_read`<br>`cache.local_hot_append`<br>`cache.local_hot_overwrite`<br>`cache.local_hot_rename_recreate`<br>`cache.local_hot_truncate`<br>`cache.local_hot_unlink_recreate`<br>`cache.refresh_local_cycles`<br>`cache.refresh_local_overwrite`<br>`cache.refresh_local_recreate`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.truncate_visibility`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`io.parallel_files_single`<br>`io.random_mixed`<br>`io.random_write_random_read`<br>`io.random_write_sequential_read`<br>`io.sequential_mixed`<br>`io.sequential_write_random_read`<br>`meta.swap_local` |
| <a id="preset-local-read-cache-stage-off"></a>[`local-read-cache-stage-off`](../../configs/profiles/clients/local.yaml) | disk / 开 / 关 | — / 默认 / 关 | — | [consistency/cache-expiry/cache-expiry](#suite-22)<br>[consistency/close-to-open/close-to-open](#suite-24)<br>[consistency/publication-reads/publication-reads](#suite-43)<br>[consistency/visibility/cache-consistency](#suite-46)<br>[consistency/visibility/cache-smoke](#suite-47)<br>[consistency/visibility/cross-client-visibility](#suite-48)<br>[data/boundary-io/boundary-io](#suite-53)<br>[data/client-io/client-io](#suite-54)<br>[data/file-patterns/file-patterns](#suite-57)<br>[data/read-write/cache-file-io](#suite-64)<br>[filesystem/publication/integration](#suite-77)<br>[recovery/client-crash/fault](#suite-86)<br>[recovery/crash-diagnostics/diagnostics](#suite-87) | 40 | `data.append_visibility`<br>`data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fdatasync_replace`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.generation_first_open`<br>`data.held_reopen_first`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.serial_strict_matrix`<br>`data.size_boundary_transitions`<br>`data.sparse_seek_write`<br>`data.truncate_append_handoff`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`io.block_size_integrity_matrix`<br>`io.parallel_files_triple`<br>`io.random_reopen_cold`<br>`io.random_reopen_hot`<br>`io.random_reopen_quiet`<br>`io.random_sequential_pattern_matrix`<br>`io.random_write_peer_read`<br>`io.rotate_direct`<br>`meta.directory_tree_rename_visibility`<br>`meta.readdir_mutation`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_visibility` |
| <a id="preset-local-selective-writeback"></a>[`local-selective-writeback`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 关 | 写回后缀 `".txt:.yaml"` | [cache/local-invalidation/cache-local-invalidation](#suite-14) | 1 | `cache.writeback_suffix` |
| <a id="preset-local-stage-remote-fill-on-read"></a>[`local-stage-remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 关 / 关 | — | [cache/fill-policy/isolated-clients](#suite-7)<br>[cache/member-lifecycle/integration](#suite-15) | 1 | `cache.local_stage_remote_fill_false_cto_read` |
| <a id="preset-local-stage-remote-fill-on-write"></a>[`local-stage-remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | disk / 关 / 开 | subject / 开 / 关 | — | [cache/fill-policy/isolated-clients](#suite-7)<br>[cache/member-lifecycle/integration](#suite-15) | 1 | `cache.local_stage_remote_fill_true_cto_read` |
| <a id="preset-local-stage-shared-remote-fill-on-read"></a>[`local-stage-shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 关 | — | [cache/read-path/cache-read-path](#suite-19) | 3 | `cache.local_stage_remote_fill_false_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-fill-on-write"></a>[`local-stage-shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 关 | — | [cache/read-path/cache-read-path](#suite-19) | 3 | `cache.local_stage_remote_fill_true_cto_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-off"></a>[`local-stage-shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [cache/read-path/cache-read-path](#suite-19) | 3 | `cache.local_stage_remote_fill_false_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-stage-shared-remote-writeback-fill-on"></a>[`local-stage-shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | disk / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [cache/read-path/cache-read-path](#suite-19) | 3 | `cache.local_stage_remote_fill_true_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-local-writeback"></a>[`local-writeback`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""` | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/local-invalidation/cache-local-invalidation](#suite-14)<br>[cache/member-lifecycle/integration](#suite-15)<br>[cache/read-path/cache-read-path](#suite-19)<br>[consistency/client-p0/client-p0](#suite-23)<br>[consistency/publication-reads/publication-reads](#suite-43)<br>[consistency/publication/joint-publication](#suite-44)<br>[consistency/visibility/cache-baseline](#suite-45)<br>[consistency/visibility/cache-consistency](#suite-46)<br>[consistency/visibility/cross-client-visibility](#suite-48)<br>[data/basic-io/basic-io](#suite-52)<br>[data/boundary-io/boundary-io](#suite-53)<br>[data/client-io/client-io](#suite-54)<br>[data/concurrent-io/data-transitions](#suite-56)<br>[data/file-patterns/file-patterns](#suite-57)<br>[data/random-mutation/random-mutation](#suite-62)<br>[data/read-write/cache-file-io](#suite-64)<br>[data/request-size/large-requests](#suite-65)<br>[data/request-size/request-size](#suite-66)<br>[filesystem/publication/integration](#suite-77)<br>[recovery/writeback/integration](#suite-89)<br>[recovery/writeback/recovery](#suite-90)<br>[recovery/writeback/writeback-limited](#suite-91) | 72 | `cache.local_disk_writeback_read`<br>`cache.refresh_writeback_replace`<br>`cache.refresh_writeback_shorten`<br>`cache.writeback_hot_mutation`<br>`data.alias_append_after_cut`<br>`data.alias_patch_refresh`<br>`data.append_visibility`<br>`data.chunk_cut_regrow`<br>`data.deep_tree_move`<br>`data.disjoint_pwrite`<br>`data.empty_peer_rewrite`<br>`data.fdatasync_replace`<br>`data.fsync_open_sample`<br>`data.fsync_visibility`<br>`data.generation_first_open`<br>`data.held_alias_rename`<br>`data.hot_replace`<br>`data.hot_replace_held`<br>`data.mixed_seam_swap`<br>`data.mixed_tail_handoff`<br>`data.negative_alias_publish`<br>`data.overwrite`<br>`data.overwrite_visibility`<br>`data.random_overwrite_drained`<br>`data.random_overwrite_remount`<br>`data.recreate_dual_write`<br>`data.replace_alias_race`<br>`data.replace_linked_pair`<br>`data.rotate_then_patch`<br>`data.same_page_writes`<br>`data.seam_handoff`<br>`data.seeded_truncate_mix`<br>`data.shrink_prefix_race`<br>`data.shrink_sparse_patch`<br>`data.size_boundary_transitions`<br>`data.sliding_handoff`<br>`data.sparse_double_seam`<br>`data.sparse_seek_write`<br>`data.sync_rename_close`<br>`data.truncate_append_handoff`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_patch_cycles`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`data.writeback_remote_persistence`<br>`data.writeback_restart_recovery`<br>`data.writeback_stale_stage_no_replay`<br>`data.writer_return`<br>`fs.smoke`<br>`io.block_size_integrity_matrix`<br>`io.large_requests_single`<br>`io.large_requests_triple`<br>`io.mixed_files_direct`<br>`io.mixed_partitions`<br>`io.parallel_files_single`<br>`io.parallel_files_triple`<br>`io.random_mixed`<br>`io.random_reopen_cold`<br>`io.random_reopen_hot`<br>`io.random_reopen_quiet`<br>`io.random_sequential_pattern_matrix`<br>`io.random_write_peer_read`<br>`io.random_write_random_read`<br>`io.random_write_sequential_read`<br>`io.request_sizes_single`<br>`io.request_sizes_triple`<br>`io.rotate_direct`<br>`io.sequential_mixed`<br>`io.sequential_write_random_read`<br>`meta.directory_tree_rename_visibility`<br>`meta.rename_visibility` |
| <a id="preset-local-writeback-backlog"></a>[`local-writeback-backlog`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s<br>分片 1<br>上传并发 1 | [recovery/writeback/recovery](#suite-90)<br>[recovery/writeback/writeback-limited](#suite-91) | 1 | `data.writeback_restart_recovery` |
| <a id="preset-local-writeback-default-suffix"></a>[`local-writeback-default-suffix`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | — | [consistency/close-to-open/close-to-open](#suite-24)<br>[consistency/metadata/metadata-cache](#suite-37)<br>[consistency/metadata/metadata-single](#suite-38)<br>[consistency/visibility/cache-consistency](#suite-46)<br>[consistency/visibility/cache-smoke](#suite-47)<br>[recovery/client-crash/fault](#suite-86)<br>[recovery/crash-diagnostics/diagnostics](#suite-87) | 26 | `data.chunk_cache_matrix`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.generation_invalidation_matrix`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite_reopen_visibility`<br>`data.serial_strict_matrix`<br>`data.size_transition_matrix`<br>`data.sparse_seek_write`<br>`data.two_writer_truncate_append`<br>`data.writeback_recreate_inode`<br>`data.writeback_rename_held_fd`<br>`data.writeback_rename_publish`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.remote_metadata_matrix`<br>`meta.rename_overwrite_atomicity` |
| <a id="preset-local-writeback-fuse-attr-off"></a>[`local-writeback-fuse-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒 | [consistency/metadata/metadata-cache](#suite-37)<br>[consistency/metadata/metadata-single](#suite-38) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-entry-off"></a>[`local-writeback-fuse-entry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 目录项 0 秒 | [consistency/metadata/metadata-cache](#suite-37)<br>[consistency/metadata/metadata-single](#suite-38) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-off"></a>[`local-writeback-fuse-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-37) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-fuse-readdir-off"></a>[`local-writeback-fuse-readdir-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-37)<br>[consistency/metadata/metadata-single](#suite-38) | 4 | `data.two_writer_truncate_append`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-fuse-vfs-off"></a>[`local-writeback-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-37) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-local-writeback-history"></a>[`local-writeback-history`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE 直接 I/O 关<br>FUSE 保留页缓存 关<br>预取块数 0<br>FUSE readdir 关 | [consistency/publication-reads/publication-reads](#suite-43) | 1 | `data.writeback_close_history` |
| <a id="preset-local-writeback-rate-limited"></a>[`local-writeback-rate-limited`](../../configs/profiles/clients/local.yaml) | disk / 开 / 开 | — / 关 / 开 | 写回后缀 `""`<br>写带宽 1 MB/s | [recovery/writeback/writeback-limited](#suite-91) | 1 | `data.writeback_stale_stage_no_replay` |
| <a id="preset-local-writeback-vfs-dentry-off"></a>[`local-writeback-vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒 | [consistency/metadata/metadata-single](#suite-38) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-inode-attr-off"></a>[`local-writeback-vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS inode 0 秒 | [consistency/metadata/metadata-single](#suite-38) | 3 | `meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.remote_metadata_matrix` |
| <a id="preset-local-writeback-vfs-off"></a>[`local-writeback-vfs-off`](../../configs/profiles/clients/metadata.yaml) | disk / 开 / 开 | — / 关 / 开 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [consistency/metadata/metadata-cache](#suite-37) | 1 | `data.two_writer_truncate_append` |
| <a id="preset-no-cache"></a>[`no-cache`](../../configs/profiles/clients/local.yaml) | none / 关 / 开 | — / 关 / 关 | — | [cache/member-lifecycle/integration](#suite-15)<br>[cache/member-lifecycle/smoke](#suite-16)<br>[cache/read-path/cache-read-path](#suite-19)<br>[consistency/close-to-open/close-to-open](#suite-24)<br>[consistency/metadata/diagnostics](#suite-36)<br>[consistency/namespace/integration](#suite-40)<br>[consistency/namespace/smoke-io](#suite-42)<br>[consistency/namespace/smoke](#suite-41)<br>[consistency/visibility/cache-baseline](#suite-45)<br>[consistency/visibility/cache-consistency](#suite-46)<br>[consistency/visibility/cache-smoke](#suite-47)<br>[consistency/visibility/cross-client-visibility](#suite-48)<br>[consistency/visibility/visibility](#suite-51)<br>[data/integrity/integrity](#suite-59)<br>[data/read-write/cache-file-io](#suite-64)<br>[management/client-startup-binary/client-startup-binary](#suite-78)<br>[management/client-startup/client-startup](#suite-79)<br>[recovery/client-crash/fault](#suite-86)<br>[recovery/crash-diagnostics/diagnostics](#suite-87) | 40 | `cache.no_cache_read`<br>`data.append_visibility`<br>`data.chunk_boundary_partial_overwrite`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remount_persistence`<br>`data.sparse_seek_write`<br>`data.truncate_append_visibility`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_open_fd`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`io.block_size_integrity_matrix`<br>`io.random_sequential_pattern_matrix`<br>`meta.batch_namespace_visibility`<br>`meta.deep_path_functionality`<br>`meta.directory_tree_rename_visibility`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.readdir_mutation`<br>`meta.readdir_pagination_large_dir`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_recreate_old_visibility`<br>`meta.rename_visibility`<br>`meta.single_dir_create_visibility` |
| <a id="preset-no-cache-stage-off"></a>[`no-cache-stage-off`](../../configs/profiles/clients/local.yaml) | none / 关 / 关 | — / 关 / 关 | — | [application/tools/tools](#suite-1)<br>[consistency/cache-expiry/cache-expiry](#suite-22)<br>[consistency/client-p0/client-p0](#suite-23)<br>[consistency/concurrent/continuous](#suite-25)<br>[consistency/convergence/integration](#suite-26)<br>[consistency/links-and-attributes/convergence](#suite-29)<br>[consistency/links-and-attributes/dual-regression](#suite-30)<br>[consistency/links-and-attributes/links](#suite-31)<br>[consistency/links-and-attributes/metadata](#suite-32)<br>[consistency/links-and-attributes/quick](#suite-33)<br>[consistency/links-and-attributes/three-client](#suite-34)<br>[consistency/metadata/diagnostics](#suite-36)<br>[consistency/multi-reader/multi-reader](#suite-39)<br>[consistency/publication-reads/publication-reads](#suite-43)<br>[consistency/publication/joint-publication](#suite-44)<br>[consistency/visibility/cache-consistency](#suite-46)<br>[consistency/visibility/reopen-and-manifest](#suite-50)<br>[consistency/visibility/visibility](#suite-51)<br>[data/basic-io/basic-io](#suite-52)<br>[data/boundary-io/boundary-io](#suite-53)<br>[data/client-io/client-io](#suite-54)<br>[data/client-io/regression](#suite-55)<br>[data/concurrent-io/data-transitions](#suite-56)<br>[data/file-patterns/file-patterns](#suite-57)<br>[data/file-patterns/regression](#suite-58)<br>[data/integrity/integrity](#suite-59)<br>[data/overwrite/smoke](#suite-61)<br>[data/random-mutation/random-mutation](#suite-62)<br>[data/read-write/cache-file-io](#suite-64)<br>[data/request-size/large-requests](#suite-65)<br>[data/request-size/request-size](#suite-66)<br>[filesystem/attribute/metadata-boundaries](#suite-67)<br>[filesystem/file/integration](#suite-71)<br>[filesystem/file/regression](#suite-72)<br>[filesystem/namespace/namespace-integrity](#suite-73)<br>[filesystem/namespace/namespace-parallel](#suite-74)<br>[filesystem/namespace/namespace-races](#suite-75)<br>[filesystem/permission/metadata-p0](#suite-76)<br>[filesystem/publication/integration](#suite-77)<br>[management/dirstat/accounting](#suite-80)<br>[management/quota/integration](#suite-81)<br>[management/subdir/integration](#suite-82)<br>[management/trash/integration](#suite-83)<br>[management/warmup/integration](#suite-84)<br>[recovery/client-crash/fault](#suite-86)<br>[recovery/remount/remount](#suite-88) | 185 | `data.alias_append_after_cut`<br>`data.alias_patch_refresh`<br>`data.append_visibility`<br>`data.chunk_cut_regrow`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.deep_tree_move`<br>`data.disjoint_pwrite`<br>`data.empty_peer_rewrite`<br>`data.fdatasync_open_crash_recovery`<br>`data.fdatasync_replace`<br>`data.fsync_open_sample`<br>`data.fsync_two_readers`<br>`data.fsync_visibility`<br>`data.generation_first_open`<br>`data.hardlink_inode_coherence`<br>`data.hardlink_open_fd_lifecycle`<br>`data.held_alias_rename`<br>`data.held_reopen_first`<br>`data.linked_name_reuse`<br>`data.manifest_first_read`<br>`data.mixed_seam_swap`<br>`data.mixed_tail_handoff`<br>`data.multi_reader_visibility`<br>`data.negative_alias_publish`<br>`data.overlap_ranges`<br>`data.overlap_serial`<br>`data.overwrite`<br>`data.overwrite_read_race`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.pwrite_history`<br>`data.random_overwrite_remount`<br>`data.recreate_dual_write`<br>`data.recreate_held_updates`<br>`data.regrow_cycles`<br>`data.remount_persistence`<br>`data.rename_held_write`<br>`data.rename_open_fd_persistence`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.replace_alias_race`<br>`data.replace_held_updates`<br>`data.replace_linked_pair`<br>`data.rotate_then_patch`<br>`data.same_page_writes`<br>`data.seam_handoff`<br>`data.seeded_boundary_patches`<br>`data.seeded_truncate_mix`<br>`data.serial_strict_matrix`<br>`data.shrink_prefix_race`<br>`data.shrink_read_race`<br>`data.shrink_sparse_patch`<br>`data.size_boundary_transitions`<br>`data.size_transition_matrix`<br>`data.sliding_handoff`<br>`data.sparse_double_seam`<br>`data.sparse_seek_write`<br>`data.symlink_semantics`<br>`data.sync_rename_close`<br>`data.truncate_append_continuous_visibility`<br>`data.truncate_append_handoff`<br>`data.truncate_append_visibility`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_open_fd_visibility`<br>`data.truncate_patch_cycles`<br>`data.truncate_visibility`<br>`data.unlink_open_fd`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`data.write_during_read_consistency`<br>`data.writeback_rename_publish`<br>`data.writer_return`<br>`dirstat.basic_delta_matrix`<br>`dirstat.recursive_reconcile`<br>`dirstat.rename_accounting`<br>`fs.cross_parent_lifecycle`<br>`fs.directory_failure_integrity`<br>`fs.failed_operations_preserve_state`<br>`fs.name_byte_boundary`<br>`fs.open_offsets_eof`<br>`fs.rename_nonempty_integrity`<br>`fs.smoke`<br>`fs.symlink_failure_lifecycle`<br>`io.block_size_integrity_matrix`<br>`io.large_requests_single`<br>`io.large_requests_triple`<br>`io.mixed_files_direct`<br>`io.mixed_partitions`<br>`io.parallel_files_single`<br>`io.parallel_files_triple`<br>`io.random_mixed`<br>`io.random_reopen_cold`<br>`io.random_reopen_hot`<br>`io.random_reopen_quiet`<br>`io.random_sequential_pattern_matrix`<br>`io.random_write_peer_read`<br>`io.random_write_random_read`<br>`io.random_write_sequential_read`<br>`io.request_sizes_single`<br>`io.request_sizes_triple`<br>`io.rotate_direct`<br>`io.sequential_mixed`<br>`io.sequential_write_random_read`<br>`meta.batch_namespace_visibility`<br>`meta.cross_parent_replace_read`<br>`meta.cross_parent_reuse`<br>`meta.cross_parent_subtree`<br>`meta.deep_path_functionality`<br>`meta.directory_publish_cold`<br>`meta.directory_publish_participant`<br>`meta.directory_tree_rename_visibility`<br>`meta.exclusive_create_race`<br>`meta.file_directory_race`<br>`meta.mkdir_race`<br>`meta.negative_dentry_create_publish`<br>`meta.negative_dentry_rename_publish`<br>`meta.parallel_create_unlink`<br>`meta.parallel_rename`<br>`meta.publish_add`<br>`meta.publish_delete`<br>`meta.publish_edit`<br>`meta.publish_first`<br>`meta.publish_negative`<br>`meta.publish_peer_changes`<br>`meta.publish_positive`<br>`meta.readdir_mutation`<br>`meta.readdir_pagination_large_dir`<br>`meta.remote_metadata_matrix`<br>`meta.rename_overwrite_atomicity`<br>`meta.rename_overwrite_strict`<br>`meta.rename_recreate_old_visibility`<br>`meta.rename_unlink_race`<br>`meta.rename_visibility`<br>`meta.replace_open_snapshot`<br>`meta.single_dir_create_visibility`<br>`meta.swap_plain`<br>`meta.unlink_open_race`<br>`meta.warm_exclusive_create`<br>`meta.warm_tree_replacement`<br>`metadata.access_revocation`<br>`metadata.alias_permission`<br>`metadata.creation_mask`<br>`metadata.cross_client_manifest_10k`<br>`metadata.ctime_cross_client`<br>`metadata.denied_mutations`<br>`metadata.directory_access_cycle`<br>`metadata.directory_attr_roundtrip`<br>`metadata.group_mask`<br>`metadata.mtime_cross_client`<br>`metadata.permission_change_visibility`<br>`metadata.readdir_stat_manifest_consistency`<br>`metadata.rename_overwrite_identity`<br>`metadata.replace_permission`<br>`metadata.rsync_directory_mtime`<br>`metadata.rsync_incremental`<br>`metadata.rsync_small_file_dataset`<br>`metadata.setgid_directory`<br>`metadata.tar_backup_restore`<br>`metadata.three_client_convergence`<br>`metadata.unlink_recreate_identity`<br>`mount_subdir.bidirectional_visibility`<br>`mount_subdir.nested_mapping`<br>`mount_subdir.remount_persistence`<br>`mount_subdir.rename_boundary_visibility`<br>`quota.cross_directory_move_accounting`<br>`quota.fs_capacity_boundary`<br>`quota.fs_inode_boundary`<br>`quota.mutation_reclaim_matrix`<br>`quota.subdir_capacity_inode_matrix`<br>`trash.delete_restore_integrity`<br>`warmup.directory_filelist_matrix`<br>`xattr.cross_client_visibility`<br>`xattr.cross_directory_move_preservation`<br>`xattr.hardlink_inode_sharing`<br>`xattr.large_value_boundary`<br>`xattr.lifecycle_matrix`<br>`xattr.namespace_mutation_matrix`<br>`xattr.rename_preservation`<br>`xattr.truncate_preservation`<br>`xattr.unlink_recreate_isolation` |
| <a id="preset-plain-attr-zero"></a>[`plain-attr-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 关 | — / 关 / 关 | FUSE 属性 0 秒 | [consistency/metadata/diagnostics](#suite-36) | 2 | `data.write_during_read_consistency`<br>`metadata.tar_backup_restore` |
| <a id="preset-plain-dentry-zero"></a>[`plain-dentry-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 开 | — / 关 / 关 | VFS 目录项 0 秒 | [consistency/metadata/diagnostics](#suite-36) | 3 | `meta.batch_namespace_visibility`<br>`meta.directory_tree_rename_visibility`<br>`meta.rename_recreate_old_visibility` |
| <a id="preset-plain-entry-zero"></a>[`plain-entry-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 开 | — / 关 / 关 | FUSE 目录项 0 秒 | [consistency/metadata/diagnostics](#suite-36) | 3 | `meta.batch_namespace_visibility`<br>`meta.directory_tree_rename_visibility`<br>`meta.rename_recreate_old_visibility` |
| <a id="preset-plain-inode-zero"></a>[`plain-inode-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 关 | — / 关 / 关 | VFS inode 0 秒 | [consistency/metadata/diagnostics](#suite-36) | 2 | `data.write_during_read_consistency`<br>`metadata.tar_backup_restore` |
| <a id="preset-range-buffered"></a>[`range-buffered`](../../configs/profiles/clients/range-io.yaml) | none / 关 / 关 | — / 关 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>VFS Chunk 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE 直接 I/O 关<br>FUSE 保留页缓存 关<br>小文件预热 关<br>预取块数 0<br>FUSE readdir 关 | [data/mapped-io/mapped-io](#suite-60)<br>[data/range-io/range-io](#suite-63) | 3 | `io.direct_buffered`<br>`io.mmap_msync`<br>`io.mmap_truncate` |
| <a id="preset-range-direct"></a>[`range-direct`](../../configs/profiles/clients/range-io.yaml) | none / 关 / 关 | — / 关 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>VFS Chunk 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE 直接 I/O 开<br>FUSE 保留页缓存 关<br>小文件预热 关<br>预取块数 0<br>FUSE readdir 关 | [data/range-io/range-io](#suite-63) | 6 | `io.direct_buffered`<br>`io.fallocate_extend`<br>`io.fallocate_keep_size`<br>`io.punch_hole`<br>`io.zero_range`<br>`io.zero_range_keep_size` |
| <a id="preset-remote-dentry-zero"></a>[`remote-dentry-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒 | [consistency/metadata/diagnostics](#suite-36) | 1 | `meta.directory_tree_rename_visibility` |
| <a id="preset-remote-entry-zero"></a>[`remote-entry-zero`](../../configs/profiles/clients/reader-metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | FUSE 目录项 0 秒 | [consistency/metadata/diagnostics](#suite-36) | 1 | `meta.directory_tree_rename_visibility` |
| <a id="preset-remote-fill-on-read"></a>[`remote-fill-on-read`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 关 / 关 | — | [cache/eviction/bounded-capacity](#suite-4)<br>[cache/fill-policy/integration](#suite-6)<br>[cache/fill-policy/isolated-clients](#suite-7)<br>[cache/fill-policy/node-read](#suite-8)<br>[cache/fill-policy/smoke](#suite-9)<br>[cache/isolation/peer-cache](#suite-11)<br>[cache/member-lifecycle/integration](#suite-15) | 6 | `cache.joint_remote_capacity_cycle`<br>`cache.joint_remote_lazy_fill_read`<br>`cache.joint_remote_node_read`<br>`cache.remote_group_isolation`<br>`cache.remote_node_reuse`<br>`cache.remote_read_fill_false` |
| <a id="preset-remote-fill-on-write"></a>[`remote-fill-on-write`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 关 | — | [cache/fallback/fault](#suite-5)<br>[cache/fill-policy/integration](#suite-6)<br>[cache/fill-policy/isolated-clients](#suite-7)<br>[cache/fill-policy/smoke](#suite-9)<br>[cache/isolation/peer-cache](#suite-11)<br>[cache/member-lifecycle/integration](#suite-15)<br>[cache/startup-compatibility/startup-compatibility](#suite-20)<br>[consistency/metadata-isolation/remote-metadata](#suite-35) | 17 | `cache.joint_remote_delete_recreate`<br>`cache.joint_remote_direct_read`<br>`cache.joint_remote_fill_write_read`<br>`cache.joint_remote_overwrite_refresh`<br>`cache.joint_remote_remount_persistence`<br>`cache.joint_remote_rename_visibility`<br>`cache.joint_remote_repeated_hit`<br>`cache.joint_remote_truncate_refresh`<br>`cache.member_outage_overwrite_visibility`<br>`cache.member_outage_read`<br>`cache.remote_path_isolation`<br>`cache.remote_peer_handoff`<br>`cache.remote_read`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix` |
| <a id="preset-remote-writeback"></a>[`remote-writeback`](../../configs/profiles/clients/remote-isolated.yaml) | none / 关 / 开 | subject / 开 / 开 | 写回后缀 `""` | [cache/fill-policy/integration](#suite-6)<br>[recovery/cache-restart/writeback-recovery](#suite-85) | 3 | `cache.joint_remote_writeback_flush`<br>`cache.joint_remote_writeback_flushed_restart`<br>`cache.joint_remote_writeback_pending_restart` |
| <a id="preset-shared-remote-fill-on-read"></a>[`shared-remote-fill-on-read`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 关 | — | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/read-path/cache-read-path](#suite-19) | 4 | `cache.remote_lazy_reuse`<br>`cache.remote_read_fill_false`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-fill-on-write"></a>[`shared-remote-fill-on-write`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 关 | — | [cache/invalidation/cache-refresh](#suite-10)<br>[cache/isolation/peer-cache](#suite-11)<br>[cache/read-path/cache-read-path](#suite-19)<br>[consistency/close-to-open/close-to-open](#suite-24)<br>[consistency/metadata/diagnostics](#suite-36)<br>[consistency/metadata/metadata-cache](#suite-37)<br>[consistency/publication-reads/publication-reads](#suite-43)<br>[consistency/visibility/cache-baseline](#suite-45)<br>[consistency/visibility/cache-consistency](#suite-46)<br>[consistency/visibility/cache-smoke](#suite-47)<br>[consistency/visibility/cross-client-visibility](#suite-48)<br>[consistency/visibility/regression](#suite-49)<br>[consistency/visibility/visibility](#suite-51)<br>[data/basic-io/basic-io](#suite-52)<br>[data/boundary-io/boundary-io](#suite-53)<br>[data/client-io/client-io](#suite-54)<br>[data/file-patterns/file-patterns](#suite-57)<br>[data/read-write/cache-file-io](#suite-64)<br>[data/request-size/large-requests](#suite-65)<br>[data/request-size/request-size](#suite-66)<br>[filesystem/publication/integration](#suite-77)<br>[recovery/client-crash/fault](#suite-86)<br>[recovery/crash-diagnostics/diagnostics](#suite-87) | 60 | `cache.refresh_remote_cycles`<br>`cache.refresh_remote_replace`<br>`cache.refresh_remote_shorten`<br>`cache.remote_group_isolation`<br>`cache.remote_path_isolation`<br>`cache.remote_peer_handoff`<br>`cache.remote_read`<br>`data.append_visibility`<br>`data.chunk_remote_first`<br>`data.close_only_crash_diagnostic`<br>`data.close_to_open_append_visibility`<br>`data.close_to_open_chunk_visibility`<br>`data.close_to_open_extend_visibility`<br>`data.close_to_open_overwrite_visibility`<br>`data.close_to_open_shrink_visibility`<br>`data.close_to_open_visibility`<br>`data.disjoint_pwrite`<br>`data.fdatasync_replace`<br>`data.fsync_crash_recovery`<br>`data.fsync_visibility`<br>`data.generation_first_open`<br>`data.held_reopen_first`<br>`data.open_unsynced_crash_diagnostic`<br>`data.overwrite`<br>`data.overwrite_reopen_visibility`<br>`data.overwrite_visibility`<br>`data.remote_cache_overwrite_visibility`<br>`data.remote_shared_cache_overwrite_visibility`<br>`data.reopen_quiet`<br>`data.reopen_sample`<br>`data.serial_strict_matrix`<br>`data.size_boundary_transitions`<br>`data.sparse_seek_write`<br>`data.truncate_append_handoff`<br>`data.truncate_extend_zero_fill`<br>`data.truncate_visibility`<br>`data.unlink_recreate_immediate`<br>`data.unlink_recreate_visibility`<br>`fs.smoke`<br>`io.block_size_integrity_matrix`<br>`io.large_requests_single`<br>`io.large_requests_triple`<br>`io.parallel_files_single`<br>`io.parallel_files_triple`<br>`io.random_mixed`<br>`io.random_reopen_cold`<br>`io.random_reopen_hot`<br>`io.random_reopen_quiet`<br>`io.random_sequential_pattern_matrix`<br>`io.random_write_peer_read`<br>`io.random_write_random_read`<br>`io.random_write_sequential_read`<br>`io.request_sizes_single`<br>`io.request_sizes_triple`<br>`io.rotate_direct`<br>`meta.directory_tree_rename_visibility`<br>`meta.readdir_mutation`<br>`meta.remote_cache_rename_overwrite_atomicity`<br>`meta.remote_metadata_matrix`<br>`meta.rename_visibility` |
| <a id="preset-shared-remote-fuse-dentry-off"></a>[`shared-remote-fuse-dentry-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-37) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-inode-off"></a>[`shared-remote-fuse-inode-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-37) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-off"></a>[`shared-remote-fuse-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-37) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-fuse-vfs-off"></a>[`shared-remote-fuse-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒<br>FUSE 属性 0 秒<br>FUSE 目录项 0 秒<br>FUSE readdir 关 | [consistency/metadata/metadata-cache](#suite-37) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-vfs-off"></a>[`shared-remote-vfs-off`](../../configs/profiles/clients/metadata.yaml) | none / 关 / 开 | shared / 开 / 关 | VFS 目录项 0 秒<br>VFS inode 0 秒 | [consistency/metadata/metadata-cache](#suite-37) | 1 | `meta.remote_metadata_matrix` |
| <a id="preset-shared-remote-writeback-fill-off"></a>[`shared-remote-writeback-fill-off`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 关 / 开 | 写回后缀 `""` | [cache/read-path/cache-read-path](#suite-19) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-shared-remote-writeback-fill-on"></a>[`shared-remote-writeback-fill-on`](../../configs/profiles/clients/remote-shared.yaml) | none / 关 / 开 | shared / 开 / 开 | 写回后缀 `""` | [cache/read-path/cache-read-path](#suite-19) | 3 | `cache.remote_writeback_read`<br>`data.overwrite`<br>`fs.smoke` |
| <a id="preset-vfs-dentry-off"></a>[`vfs-dentry-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS 目录项 0 秒 | [consistency/namespace/integration](#suite-40) | 1 | `meta.negative_dentry_rename_publish` |
| <a id="preset-vfs-inode-attr-off"></a>[`vfs-inode-attr-off`](../../configs/profiles/clients/metadata.yaml) | disk / 关 / 关 | — / 默认 / 关 | VFS inode 0 秒 | [consistency/namespace/integration](#suite-40) | 1 | `meta.negative_dentry_rename_publish` |

## Group 明细

客户端角色与 Profile 来自 Group 声明。用 `validate --environment` 校验配置，用 `plan` 检查现场资源和挂载条件。

### application/tools.yaml

[套件 YAML](../../configs/suites/application/tools.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-1"></a>`tools` | [tools--dual.no-cache.stage-off](#group-1) |

<a id="group-1"></a>

#### tools--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `metadata.rsync_incremental` | final-consistency |
| `metadata.rsync_small_file_dataset` | final-consistency |
| `metadata.tar_backup_restore` | final-consistency |

### cache/capacity.yaml

[套件 YAML](../../configs/suites/cache/capacity.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-2"></a>`integration` | [integration--directories](#group-3)<br>[integration--capacity](#group-2) |
| <a id="suite-3"></a>`privileged-integration` | [privileged-integration--threshold-10pct](#group-4)<br>[privileged-integration--threshold-5pct](#group-5) |

<a id="group-2"></a>

#### integration--capacity

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.multi_dir_size_ratio_initialization` | — |
| `cache_node.capacity_ratio_configuration` | — |

<a id="group-3"></a>

#### integration--directories

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.multi_cache_dirs_initialization` | — |
| `cache_node.multi_dir_independent_status` | — |

<a id="group-4"></a>

#### privileged-integration--threshold-10pct

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.free_space_threshold_10pct` | — |

<a id="group-5"></a>

#### privileged-integration--threshold-5pct

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.free_space_threshold_5pct` | — |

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

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_capacity_cycle` | — |

### cache/fallback.yaml

[套件 YAML](../../configs/suites/cache/fallback.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-5"></a>`fault` | [fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-8)<br>[fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-7) |

<a id="group-7"></a>

#### fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.member_outage_overwrite_visibility` | final-consistency |

<a id="group-8"></a>

#### fault--single.isolated-remote.fill-on-write--cache.member_outage_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.member_outage_read` | — |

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

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_lazy_fill_read` | — |

<a id="group-10"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_delete_recreate` | — |

<a id="group-11"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_direct_read` | — |

<a id="group-12"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-13"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_overwrite_refresh` | — |

<a id="group-14"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_remount_persistence` | — |

<a id="group-15"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_rename_visibility` | — |

<a id="group-16"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

<a id="group-17"></a>

#### integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_truncate_refresh` | — |

<a id="group-18"></a>

#### integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_writeback_flush` | — |

<a id="group-19"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.remote_cache_overwrite_visibility` | final-consistency |

<a id="group-20"></a>

#### isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.remote_shared_cache_overwrite_visibility` | final-consistency |

<a id="group-21"></a>

#### isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_cache_rename_overwrite_atomicity` | atomicity |

<a id="group-22"></a>

#### isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_read_fill_false` | — |

<a id="group-23"></a>

#### isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_read` | — |

<a id="group-24"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.local_stage_remote_fill_false_cto_read` | — |

<a id="group-25"></a>

#### isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.local_stage_remote_fill_true_cto_read` | — |

<a id="group-26"></a>

#### node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_node_read` | — |

<a id="group-27"></a>

#### smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_lazy_fill_read` | — |

<a id="group-28"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_direct_read` | — |

<a id="group-29"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-30"></a>

#### smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

### cache/invalidation.yaml

[套件 YAML](../../configs/suites/cache/invalidation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-10"></a>`cache-refresh` | [cache-refresh--dual.local-read.stage-on](#group-32)<br>[cache-refresh--dual.local-writeback.all-suffixes](#group-33)<br>[cache-refresh--dual.shared-remote.fill-on-read](#group-34)<br>[cache-refresh--dual.shared-remote.fill-on-write](#group-35)<br>[cache-refresh--dual.layered-cache](#group-31) |

<a id="group-31"></a>

#### cache-refresh--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.refresh_layered_recreate` | final-consistency |
| `cache.layered_path_isolation` | final-consistency |
| `cache.layered_peer_handoff` | final-consistency |
| `cache.refresh_layered_cycles` | final-consistency |
| `cache.refresh_layered_replace` | final-consistency |

<a id="group-32"></a>

#### cache-refresh--dual.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |
| `client2` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.refresh_local_cycles` | final-consistency |
| `cache.refresh_local_overwrite` | final-consistency |
| `cache.refresh_local_recreate` | final-consistency |

<a id="group-33"></a>

#### cache-refresh--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.refresh_writeback_shorten` | final-consistency |
| `cache.refresh_writeback_replace` | final-consistency |

<a id="group-34"></a>

#### cache-refresh--dual.shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-read |
| `client2` | shared-remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_lazy_reuse` | final-consistency |

<a id="group-35"></a>

#### cache-refresh--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.refresh_remote_shorten` | final-consistency |
| `cache.remote_peer_handoff` | final-consistency |
| `cache.remote_path_isolation` | final-consistency |
| `cache.refresh_remote_cycles` | final-consistency |
| `cache.refresh_remote_replace` | final-consistency |

### cache/isolation.yaml

[套件 YAML](../../configs/suites/cache/isolation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-11"></a>`peer-cache` | [peer-cache--dual.isolated-remote.fill-on-read--cache.remote_node_reuse](#group-36)<br>[peer-cache--dual.split-remote.cto--cache.remote_group_isolation](#group-39)<br>[peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff](#group-38)<br>[peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation](#group-37) |

<a id="group-36"></a>

#### peer-cache--dual.isolated-remote.fill-on-read--cache.remote_node_reuse

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |
| `client2` | remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_node_reuse` | final-consistency |

<a id="group-37"></a>

#### peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_path_isolation` | final-consistency |

<a id="group-38"></a>

#### peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_peer_handoff` | final-consistency |

<a id="group-39"></a>

#### peer-cache--dual.split-remote.cto--cache.remote_group_isolation

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_group_isolation` | final-consistency |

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

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.layered_read` | — |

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

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.local_disk_read` | — |

### cache/local-invalidation.yaml

[套件 YAML](../../configs/suites/cache/local-invalidation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-14"></a>`cache-local-invalidation` | [cache-local-invalidation--single.local-read.stage-on](#group-42)<br>[cache-local-invalidation--single.local-writeback.all-suffixes](#group-43)<br>[cache-local-invalidation--single.local-writeback.selected-suffixes](#group-44) |

<a id="group-42"></a>

#### cache-local-invalidation--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.local_hot_overwrite` | — |
| `cache.local_hot_append` | — |
| `cache.local_hot_truncate` | — |
| `cache.local_hot_unlink_recreate` | — |
| `cache.local_hot_rename_recreate` | — |

<a id="group-43"></a>

#### cache-local-invalidation--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.writeback_hot_mutation` | — |

<a id="group-44"></a>

#### cache-local-invalidation--single.local-writeback.selected-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-selective-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.writeback_suffix` | — |

### cache/member-lifecycle.yaml

[套件 YAML](../../configs/suites/cache/member-lifecycle.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-15"></a>`integration` | [integration--remote-reader--cache.remote_read](#group-60)<br>[integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-61)<br>[integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-62)<br>[integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-63)<br>[integration--local-disk-cache-cto](#group-54)<br>[integration--local-disk-cache-writeback](#group-55)<br>[integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-56)<br>[integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-57)<br>[integration--no-cache](#group-58)<br>[integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-59)<br>[integration--joint-fill--cache.joint_remote_fill_write_read](#group-48)<br>[integration--joint-fill--cache.joint_remote_repeated_hit](#group-51)<br>[integration--joint-fill--cache.joint_remote_direct_read](#group-47)<br>[integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-49)<br>[integration--joint-fill--cache.joint_remote_truncate_refresh](#group-52)<br>[integration--joint-fill--cache.joint_remote_rename_visibility](#group-50)<br>[integration--joint-fill--cache.joint_remote_delete_recreate](#group-46)<br>[integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-53)<br>[integration--cache-members](#group-45) |
| <a id="suite-16"></a>`smoke` | [smoke--no-cache](#group-64) |

<a id="group-45"></a>

#### integration--cache-members

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.start_conf` | — |
| `cache_node.member_list` | — |
| `cache_node.member_weight` | — |
| `cache_node.member_unlock` | — |
| `cache_node.member_leave` | — |
| `cache_node.member_delete` | — |
| `cache_node.sigterm_restart` | — |
| `cache_node.sigkill_restart` | — |

<a id="group-46"></a>

#### integration--joint-fill--cache.joint_remote_delete_recreate

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_delete_recreate` | — |

<a id="group-47"></a>

#### integration--joint-fill--cache.joint_remote_direct_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_direct_read` | — |

<a id="group-48"></a>

#### integration--joint-fill--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-49"></a>

#### integration--joint-fill--cache.joint_remote_overwrite_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_overwrite_refresh` | — |

<a id="group-50"></a>

#### integration--joint-fill--cache.joint_remote_rename_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_rename_visibility` | — |

<a id="group-51"></a>

#### integration--joint-fill--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

<a id="group-52"></a>

#### integration--joint-fill--cache.joint_remote_truncate_refresh

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_truncate_refresh` | — |

<a id="group-53"></a>

#### integration--joint-lazy--cache.joint_remote_lazy_fill_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_lazy_fill_read` | — |

<a id="group-54"></a>

#### integration--local-disk-cache-cto

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.local_disk_read` | — |

<a id="group-55"></a>

#### integration--local-disk-cache-writeback

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.local_disk_writeback_read` | — |

<a id="group-56"></a>

#### integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.local_stage_remote_fill_false_cto_read` | — |

<a id="group-57"></a>

#### integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.local_stage_remote_fill_true_cto_read` | — |

<a id="group-58"></a>

#### integration--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.no_cache_read` | — |

<a id="group-59"></a>

#### integration--remote-only-fill-false-cto--cache.remote_read_fill_false

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_read_fill_false` | — |

<a id="group-60"></a>

#### integration--remote-reader--cache.remote_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.remote_read` | — |

<a id="group-61"></a>

#### integration--remote-writer-reader--data.remote_cache_overwrite_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.remote_cache_overwrite_visibility` | final-consistency |

<a id="group-62"></a>

#### integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.remote_shared_cache_overwrite_visibility` | final-consistency |

<a id="group-63"></a>

#### integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_cache_rename_overwrite_atomicity` | atomicity |

<a id="group-64"></a>

#### smoke--no-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.no_cache_read` | — |

### cache/member.yaml

[套件 YAML](../../configs/suites/cache/member.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-17"></a>`integration` | [integration--members](#group-65) |

<a id="group-65"></a>

#### integration--members

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.start_conf` | — |
| `cache_node.member_list` | — |
| `cache_node.member_weight` | — |
| `cache_node.member_unlock` | — |
| `cache_node.member_leave` | — |
| `cache_node.member_delete` | — |
| `cache_node.sigterm_restart` | — |
| `cache_node.sigkill_restart` | — |

### cache/node-startup.yaml

[套件 YAML](../../configs/suites/cache/node-startup.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-18"></a>`node-startup` | [node-startup--members-startup-dingo-conf](#group-67)<br>[node-startup--members-startup-dingo-args](#group-66)<br>[node-startup--members-startup-dingo-mixed](#group-68) |

<a id="group-66"></a>

#### node-startup--members-startup-dingo-args

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.start_args` | — |
| `cache_node.member_list` | — |

<a id="group-67"></a>

#### node-startup--members-startup-dingo-conf

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.start_conf` | — |
| `cache_node.member_list` | — |

<a id="group-68"></a>

#### node-startup--members-startup-dingo-mixed

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.start_mixed` | — |
| `cache_node.member_list` | — |

### cache/read-path.yaml

[套件 YAML](../../configs/suites/cache/read-path.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-19"></a>`cache-read-path` | [cache-read-path--single.no-cache.stage-on](#group-75)<br>[cache-read-path--single.local-read.stage-on](#group-69)<br>[cache-read-path--single.local-writeback.all-suffixes](#group-74)<br>[cache-read-path--single.local-stage-shared-remote.fill-on-read](#group-70)<br>[cache-read-path--single.local-stage-shared-remote.writeback-fill-off](#group-72)<br>[cache-read-path--single.local-stage-shared-remote.fill-on-write](#group-71)<br>[cache-read-path--single.local-stage-shared-remote.writeback-fill-on](#group-73)<br>[cache-read-path--single.shared-remote.fill-on-read](#group-76)<br>[cache-read-path--single.shared-remote.writeback-fill-off](#group-78)<br>[cache-read-path--single.shared-remote.fill-on-write](#group-77)<br>[cache-read-path--single.shared-remote.writeback-fill-on](#group-79) |

<a id="group-69"></a>

#### cache-read-path--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.local_disk_read` | — |

<a id="group-70"></a>

#### cache-read-path--single.local-stage-shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.local_stage_remote_fill_false_cto_read` | — |

<a id="group-71"></a>

#### cache-read-path--single.local-stage-shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.local_stage_remote_fill_true_cto_read` | — |

<a id="group-72"></a>

#### cache-read-path--single.local-stage-shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.local_stage_remote_fill_false_writeback_read` | — |

<a id="group-73"></a>

#### cache-read-path--single.local-stage-shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-stage-shared-remote-writeback-fill-on |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.local_stage_remote_fill_true_writeback_read` | — |

<a id="group-74"></a>

#### cache-read-path--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.local_disk_writeback_read` | — |

<a id="group-75"></a>

#### cache-read-path--single.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.no_cache_read` | — |

<a id="group-76"></a>

#### cache-read-path--single.shared-remote.fill-on-read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-read |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.remote_read_fill_false` | — |

<a id="group-77"></a>

#### cache-read-path--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.remote_read` | — |

<a id="group-78"></a>

#### cache-read-path--single.shared-remote.writeback-fill-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.remote_writeback_read` | — |

<a id="group-79"></a>

#### cache-read-path--single.shared-remote.writeback-fill-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-writeback-fill-on |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `cache.remote_writeback_read` | — |

### cache/startup-compatibility.yaml

[套件 YAML](../../configs/suites/cache/startup-compatibility.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-20"></a>`startup-compatibility` | [startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_fill_write_read](#group-86)<br>[startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_repeated_hit](#group-87)<br>[startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_fill_write_read](#group-82)<br>[startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_repeated_hit](#group-83)<br>[startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_fill_write_read](#group-84)<br>[startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_repeated_hit](#group-85)<br>[startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_fill_write_read](#group-80)<br>[startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_repeated_hit](#group-81)<br>[startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_fill_write_read](#group-90)<br>[startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_repeated_hit](#group-91)<br>[startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_fill_write_read](#group-88)<br>[startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_repeated_hit](#group-89) |

<a id="group-80"></a>

#### startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-81"></a>

#### startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

<a id="group-82"></a>

#### startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-83"></a>

#### startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

<a id="group-84"></a>

#### startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-85"></a>

#### startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

<a id="group-86"></a>

#### startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-87"></a>

#### startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

<a id="group-88"></a>

#### startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-89"></a>

#### startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

<a id="group-90"></a>

#### startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_fill_write_read

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_fill_write_read` | — |

<a id="group-91"></a>

#### startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_repeated_hit

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_repeated_hit` | — |

### cache/startup-recovery.yaml

[套件 YAML](../../configs/suites/cache/startup-recovery.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-21"></a>`startup-recovery` | [startup-recovery--members-startup-heterogeneous](#group-93)<br>[startup-recovery--members-startup-dingo-args](#group-92) |

<a id="group-92"></a>

#### startup-recovery--members-startup-dingo-args

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.sigterm_restart` | — |
| `cache_node.sigkill_restart` | — |

<a id="group-93"></a>

#### startup-recovery--members-startup-heterogeneous

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache_node.member_list` | — |

### consistency/cache-expiry.yaml

[套件 YAML](../../configs/suites/consistency/cache-expiry.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-22"></a>`cache-expiry` | [cache-expiry--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-94)<br>[cache-expiry--triple.same-host-local-read.stage-off](#group-95) |

<a id="group-94"></a>

#### cache-expiry--dual.no-cache.stage-off-reader-fuse-metadata-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | fuse-metadata-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `metadata.ctime_cross_client` | cache-expiry |
| `meta.rename_visibility` | cache-expiry |

<a id="group-95"></a>

#### cache-expiry--triple.same-host-local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |
| `client3` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.chunk_cache_matrix` | cache-expiry |

### consistency/client-p0.yaml

[套件 YAML](../../configs/suites/consistency/client-p0.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-23"></a>`client-p0` | [client-p0--triple.no-cache.stage-off](#group-100)<br>[client-p0--dual.no-cache.stage-off](#group-98)<br>[client-p0--dual.layered-cache](#group-96)<br>[client-p0--dual.local-writeback.all-suffixes](#group-97)<br>[client-p0--single.no-cache.stage-off](#group-99) |

<a id="group-96"></a>

#### client-p0--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.swap_layered` | final-consistency |

<a id="group-97"></a>

#### client-p0--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.hot_replace_held` | file-handle |

<a id="group-98"></a>

#### client-p0--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.publish_positive` | final-consistency |
| `meta.publish_negative` | final-consistency |
| `meta.rename_overwrite_strict` | atomicity |

<a id="group-99"></a>

#### client-p0--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `metadata.rsync_directory_mtime` | — |

<a id="group-100"></a>

#### client-p0--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.publish_edit` | final-consistency |
| `data.manifest_first_read` | final-consistency |
| `data.pwrite_history` | atomicity |

### consistency/close-to-open.yaml

[套件 YAML](../../configs/suites/consistency/close-to-open.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-24"></a>`close-to-open` | [close-to-open--dual.no-cache.stage-on](#group-104)<br>[close-to-open--dual.local-read.stage-off](#group-102)<br>[close-to-open--dual.shared-remote.fill-on-write](#group-105)<br>[close-to-open--dual.local-writeback.default-suffix](#group-103)<br>[close-to-open--dual.layered-cache](#group-101) |

<a id="group-101"></a>

#### close-to-open--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.overwrite_reopen_visibility` | close-to-open |

<a id="group-102"></a>

#### close-to-open--dual.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.overwrite_reopen_visibility` | close-to-open |

<a id="group-103"></a>

#### close-to-open--dual.local-writeback.default-suffix

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.overwrite_reopen_visibility` | close-to-open |

<a id="group-104"></a>

#### close-to-open--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.overwrite_reopen_visibility` | close-to-open |

<a id="group-105"></a>

#### close-to-open--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.overwrite_reopen_visibility` | close-to-open |

### consistency/concurrent.yaml

[套件 YAML](../../configs/suites/consistency/concurrent.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-25"></a>`continuous` | [continuous--dual.no-cache.stage-off](#group-106) |

<a id="group-106"></a>

#### continuous--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.truncate_append_continuous_visibility` | final-consistency |

### consistency/convergence.yaml

[套件 YAML](../../configs/suites/consistency/convergence.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-26"></a>`integration` | [integration--three-clients](#group-107) |

<a id="group-107"></a>

#### integration--three-clients

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.multi_reader_visibility` | final-consistency |
| `metadata.permission_change_visibility` | final-consistency |
| `metadata.three_client_convergence` | final-consistency |

### consistency/cto-matrix.yaml

[套件 YAML](../../configs/suites/consistency/cto-matrix.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-27"></a>`cto-baseline` | [cto-baseline--dual.cto.direct](#group-108) |
| <a id="suite-28"></a>`cto-matrix` | [cto-matrix--single.cto.direct](#group-112)<br>[cto-matrix--dual.cto.direct](#group-110)<br>[cto-matrix--single.cto.cached](#group-111)<br>[cto-matrix--dual.cto.cached](#group-109) |

<a id="group-108"></a>

#### cto-baseline--dual.cto.direct

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cto-direct |
| `client2` | cto-direct |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.overwrite_reopen_visibility` | close-to-open |
| `data.truncate_open_fd_visibility` | file-handle |
| `data.write_during_read_consistency` | file-handle |

<a id="group-109"></a>

#### cto-matrix--dual.cto.cached

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |
| `client2` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.overwrite_reopen_visibility` | close-to-open |

<a id="group-110"></a>

#### cto-matrix--dual.cto.direct

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cto-direct |
| `client2` | cto-direct |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.overwrite_reopen_visibility` | close-to-open |

<a id="group-111"></a>

#### cto-matrix--single.cto.cached

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | — |
| `data.close_to_open_overwrite_visibility` | — |
| `data.close_to_open_shrink_visibility` | — |
| `data.close_to_open_extend_visibility` | — |
| `data.close_to_open_append_visibility` | — |
| `data.close_to_open_chunk_visibility` | — |
| `data.overwrite_reopen_visibility` | — |

<a id="group-112"></a>

#### cto-matrix--single.cto.direct

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cto-direct |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_to_open_visibility` | — |
| `data.close_to_open_overwrite_visibility` | — |
| `data.close_to_open_shrink_visibility` | — |
| `data.close_to_open_extend_visibility` | — |
| `data.close_to_open_append_visibility` | — |
| `data.close_to_open_chunk_visibility` | — |
| `data.overwrite_reopen_visibility` | — |

### consistency/links-and-attributes.yaml

[套件 YAML](../../configs/suites/consistency/links-and-attributes.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-29"></a>`convergence` | [convergence--triple.no-cache.stage-off](#group-113) |
| <a id="suite-30"></a>`dual-regression` | [dual-regression--dual.no-cache.stage-off](#group-114) |
| <a id="suite-31"></a>`links` | [links--dual.no-cache.stage-off](#group-115) |
| <a id="suite-32"></a>`metadata` | [metadata--dual.no-cache.stage-off](#group-116) |
| <a id="suite-33"></a>`quick` | [quick--dual.no-cache.stage-off](#group-117) |
| <a id="suite-34"></a>`three-client` | [three-client--triple.no-cache.stage-off](#group-118) |

<a id="group-113"></a>

#### convergence--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `metadata.three_client_convergence` | final-consistency |
| `metadata.rename_overwrite_identity` | cache-expiry |

<a id="group-114"></a>

#### dual-regression--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.append_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.sparse_seek_write` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `data.unlink_open_fd` | file-handle |
| `meta.readdir_mutation` | final-consistency |
| `meta.readdir_pagination_large_dir` | final-consistency |
| `meta.single_dir_create_visibility` | final-consistency |
| `data.close_to_open_visibility` | close-to-open |
| `data.fsync_visibility` | final-consistency |
| `data.truncate_append_visibility` | final-consistency |
| `data.truncate_append_continuous_visibility` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `io.block_size_integrity_matrix` | final-consistency |
| `io.random_sequential_pattern_matrix` | final-consistency |
| `meta.batch_namespace_visibility` | cache-expiry |
| `meta.deep_path_functionality` | final-consistency |
| `meta.directory_tree_rename_visibility` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.negative_dentry_rename_publish` | final-consistency |
| `meta.rename_overwrite_atomicity` | atomicity |
| `meta.rename_recreate_old_visibility` | cache-expiry |
| `metadata.ctime_cross_client` | cache-expiry |
| `metadata.mtime_cross_client` | cache-expiry |
| `metadata.directory_attr_roundtrip` | cache-expiry |
| `metadata.rename_overwrite_identity` | cache-expiry |
| `metadata.unlink_recreate_identity` | cache-expiry |
| `xattr.cross_client_visibility` | final-consistency |
| `xattr.rename_preservation` | final-consistency |
| `xattr.cross_directory_move_preservation` | final-consistency |
| `xattr.truncate_preservation` | final-consistency |
| `xattr.hardlink_inode_sharing` | final-consistency |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.serial_strict_matrix` | final-consistency |
| `data.size_transition_matrix` | final-consistency |
| `data.writeback_rename_publish` | final-consistency |
| `data.hardlink_inode_coherence` | final-consistency |
| `data.hardlink_open_fd_lifecycle` | file-handle |
| `data.rename_open_fd_persistence` | file-handle |
| `data.symlink_semantics` | final-consistency |
| `data.truncate_open_fd_visibility` | file-handle |
| `data.write_during_read_consistency` | file-handle |
| `meta.remote_metadata_matrix` | cache-expiry |
| `metadata.cross_client_manifest_10k` | final-consistency |
| `metadata.readdir_stat_manifest_consistency` | final-consistency |

<a id="group-115"></a>

#### links--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.append_visibility` | final-consistency |
| `data.hardlink_inode_coherence` | final-consistency |
| `data.sparse_seek_write` | final-consistency |
| `data.symlink_semantics` | final-consistency |

<a id="group-116"></a>

#### metadata--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `xattr.cross_client_visibility` | final-consistency |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.rename_overwrite_atomicity` | atomicity |

<a id="group-117"></a>

#### quick--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.fsync_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.close_to_open_visibility` | close-to-open |

<a id="group-118"></a>

#### three-client--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `metadata.three_client_convergence` | final-consistency |

### consistency/metadata-isolation.yaml

[套件 YAML](../../configs/suites/consistency/metadata-isolation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-35"></a>`remote-metadata` | [remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-119) |

<a id="group-119"></a>

#### remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-fill-on-write |
| `client2` | remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |

### consistency/metadata.yaml

[套件 YAML](../../configs/suites/consistency/metadata.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-36"></a>`diagnostics` | [diagnostics--dual.no-cache.stage-on](#group-125)<br>[diagnostics--dual.no-cache.on-entry-zero](#group-123)<br>[diagnostics--dual.no-cache.on-dentry-zero](#group-122)<br>[diagnostics--dual.shared-remote.fill-on-write](#group-128)<br>[diagnostics--dual.shared-remote.fill-entry-zero](#group-127)<br>[diagnostics--dual.shared-remote.fill-dentry-zero](#group-126)<br>[diagnostics--dual.no-cache.stage-off](#group-124)<br>[diagnostics--dual.no-cache.off-attr-zero](#group-120)<br>[diagnostics--dual.no-cache.off-inode-zero](#group-121) |
| <a id="suite-37"></a>`metadata-cache` | [metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-141)<br>[metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-137)<br>[metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-140)<br>[metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-139)<br>[metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-135)<br>[metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-136)<br>[metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-138)<br>[metadata-cache--dual.shared-remote.fill-on-write](#group-129)<br>[metadata-cache--dual.shared-remote.reader-fuse-off](#group-132)<br>[metadata-cache--dual.shared-remote.reader-vfs-off](#group-134)<br>[metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-133)<br>[metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-131)<br>[metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-130) |
| <a id="suite-38"></a>`metadata-single` | [metadata-single--dual.local-writeback.default-suffix](#group-142)<br>[metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-146)<br>[metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-147)<br>[metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-143)<br>[metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-144)<br>[metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-145) |

<a id="group-120"></a>

#### diagnostics--dual.no-cache.off-attr-zero

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | plain-attr-zero |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.write_during_read_consistency` | file-handle |
| `metadata.tar_backup_restore` | final-consistency |

<a id="group-121"></a>

#### diagnostics--dual.no-cache.off-inode-zero

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | plain-inode-zero |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.write_during_read_consistency` | file-handle |
| `metadata.tar_backup_restore` | final-consistency |

<a id="group-122"></a>

#### diagnostics--dual.no-cache.on-dentry-zero

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | plain-dentry-zero |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_recreate_old_visibility` | cache-expiry |
| `meta.batch_namespace_visibility` | cache-expiry |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-123"></a>

#### diagnostics--dual.no-cache.on-entry-zero

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | plain-entry-zero |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_recreate_old_visibility` | cache-expiry |
| `meta.batch_namespace_visibility` | cache-expiry |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-124"></a>

#### diagnostics--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.write_during_read_consistency` | file-handle |
| `metadata.tar_backup_restore` | final-consistency |

<a id="group-125"></a>

#### diagnostics--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_recreate_old_visibility` | cache-expiry |
| `meta.batch_namespace_visibility` | cache-expiry |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-126"></a>

#### diagnostics--dual.shared-remote.fill-dentry-zero

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | remote-dentry-zero |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-127"></a>

#### diagnostics--dual.shared-remote.fill-entry-zero

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | remote-entry-zero |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-128"></a>

#### diagnostics--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-129"></a>

#### metadata-cache--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |

<a id="group-130"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-dentry-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-dentry-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |

<a id="group-131"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-inode-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-inode-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |

<a id="group-132"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |

<a id="group-133"></a>

#### metadata-cache--dual.shared-remote.reader-fuse-vfs-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fuse-vfs-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |

<a id="group-134"></a>

#### metadata-cache--dual.shared-remote.reader-vfs-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-vfs-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |

<a id="group-135"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-attr-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.two_writer_truncate_append` | final-consistency |

<a id="group-136"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-entry-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.two_writer_truncate_append` | final-consistency |

<a id="group-137"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.two_writer_truncate_append` | final-consistency |

<a id="group-138"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-readdir-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.two_writer_truncate_append` | final-consistency |

<a id="group-139"></a>

#### metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-vfs-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.two_writer_truncate_append` | final-consistency |

<a id="group-140"></a>

#### metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-vfs-off |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.two_writer_truncate_append` | final-consistency |

<a id="group-141"></a>

#### metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.two_writer_truncate_append` | final-consistency |

<a id="group-142"></a>

#### metadata-single--dual.local-writeback.default-suffix

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.negative_dentry_rename_publish` | final-consistency |

<a id="group-143"></a>

#### metadata-single--dual.local-writeback.reader-fuse-attr-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-attr-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.negative_dentry_rename_publish` | final-consistency |

<a id="group-144"></a>

#### metadata-single--dual.local-writeback.reader-fuse-entry-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-entry-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.negative_dentry_rename_publish` | final-consistency |

<a id="group-145"></a>

#### metadata-single--dual.local-writeback.reader-fuse-readdir-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-fuse-readdir-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.negative_dentry_rename_publish` | final-consistency |

<a id="group-146"></a>

#### metadata-single--dual.local-writeback.reader-vfs-dentry-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-vfs-dentry-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.negative_dentry_rename_publish` | final-consistency |

<a id="group-147"></a>

#### metadata-single--dual.local-writeback.reader-vfs-inode-attr-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-vfs-inode-attr-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.remote_metadata_matrix` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.negative_dentry_rename_publish` | final-consistency |

### consistency/multi-reader.yaml

[套件 YAML](../../configs/suites/consistency/multi-reader.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-39"></a>`multi-reader` | [multi-reader--triple.no-cache.stage-off](#group-148) |

<a id="group-148"></a>

#### multi-reader--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.multi_reader_visibility` | final-consistency |

### consistency/namespace.yaml

[套件 YAML](../../configs/suites/consistency/namespace.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-40"></a>`integration` | [integration--dual.no-cache.stage-on](#group-152)<br>[integration--dual.no-cache.reader-vfs-dentry-off](#group-150)<br>[integration--dual.no-cache.reader-vfs-inode-attr-off](#group-151)<br>[integration--dual.no-cache.reader-fuse-metadata-off](#group-149) |
| <a id="suite-41"></a>`smoke` | [smoke--dual.no-cache.stage-on](#group-153) |
| <a id="suite-42"></a>`smoke-io` | [smoke-io--dual.no-cache.stage-on](#group-154) |

<a id="group-149"></a>

#### integration--dual.no-cache.reader-fuse-metadata-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | fuse-metadata-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.negative_dentry_rename_publish` | final-consistency |

<a id="group-150"></a>

#### integration--dual.no-cache.reader-vfs-dentry-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-dentry-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.negative_dentry_rename_publish` | final-consistency |

<a id="group-151"></a>

#### integration--dual.no-cache.reader-vfs-inode-attr-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | vfs-inode-attr-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.negative_dentry_rename_publish` | final-consistency |

<a id="group-152"></a>

#### integration--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_visibility` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `data.fsync_visibility` | final-consistency |
| `data.close_to_open_visibility` | close-to-open |
| `meta.single_dir_create_visibility` | final-consistency |
| `meta.deep_path_functionality` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |
| `meta.rename_overwrite_atomicity` | atomicity |
| `meta.negative_dentry_rename_publish` | final-consistency |
| `meta.rename_recreate_old_visibility` | cache-expiry |
| `meta.batch_namespace_visibility` | cache-expiry |
| `meta.directory_tree_rename_visibility` | cache-expiry |
| `data.append_visibility` | final-consistency |
| `data.truncate_append_visibility` | final-consistency |
| `meta.readdir_mutation` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `data.sparse_seek_write` | final-consistency |
| `meta.readdir_pagination_large_dir` | final-consistency |
| `data.unlink_open_fd` | file-handle |
| `data.chunk_boundary_partial_overwrite` | final-consistency |
| `data.remount_persistence` | final-consistency |

<a id="group-153"></a>

#### smoke--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_visibility` | cache-expiry |
| `data.fsync_visibility` | final-consistency |

<a id="group-154"></a>

#### smoke-io--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_visibility` | cache-expiry |
| `data.fsync_visibility` | final-consistency |
| `data.append_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |

### consistency/publication-reads.yaml

[套件 YAML](../../configs/suites/consistency/publication-reads.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-43"></a>`publication-reads` | [publication-reads--dual.no-cache.stage-off--data.held_reopen_first](#group-158)<br>[publication-reads--dual.no-cache.stage-off--data.fsync_open_sample](#group-157)<br>[publication-reads--dual.local-read.stage-off--data.held_reopen_first](#group-155)<br>[publication-reads--dual.shared-remote.fill-on-write--data.held_reopen_first](#group-159)<br>[publication-reads--dual.local-writeback.all-suffixes--data.fsync_open_sample](#group-156)<br>[publication-reads--triple.local-writeback.history--data.writeback_close_history](#group-160) |

<a id="group-155"></a>

#### publication-reads--dual.local-read.stage-off--data.held_reopen_first

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.held_reopen_first` | final-consistency |

<a id="group-156"></a>

#### publication-reads--dual.local-writeback.all-suffixes--data.fsync_open_sample

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fsync_open_sample` | final-consistency |

<a id="group-157"></a>

#### publication-reads--dual.no-cache.stage-off--data.fsync_open_sample

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fsync_open_sample` | final-consistency |

<a id="group-158"></a>

#### publication-reads--dual.no-cache.stage-off--data.held_reopen_first

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.held_reopen_first` | final-consistency |

<a id="group-159"></a>

#### publication-reads--dual.shared-remote.fill-on-write--data.held_reopen_first

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.held_reopen_first` | final-consistency |

<a id="group-160"></a>

#### publication-reads--triple.local-writeback.history--data.writeback_close_history

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-history |
| `client2` | local-writeback-history |
| `client3` | local-writeback-history |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_close_history` | final-consistency |

### consistency/publication.yaml

[套件 YAML](../../configs/suites/consistency/publication.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-44"></a>`joint-publication` | [joint-publication--triple.no-cache.stage-off](#group-165)<br>[joint-publication--dual.no-cache.stage-off](#group-164)<br>[joint-publication--dual.local-read.stage-on](#group-162)<br>[joint-publication--dual.layered-cache](#group-161)<br>[joint-publication--dual.local-writeback.all-suffixes](#group-163) |

<a id="group-161"></a>

#### joint-publication--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.swap_layered` | final-consistency |

<a id="group-162"></a>

#### joint-publication--dual.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |
| `client2` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.swap_local` | final-consistency |

<a id="group-163"></a>

#### joint-publication--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.hot_replace` | final-consistency |
| `data.hot_replace_held` | file-handle |

<a id="group-164"></a>

#### joint-publication--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.publish_positive` | final-consistency |
| `meta.publish_negative` | final-consistency |
| `meta.swap_plain` | final-consistency |
| `meta.rename_overwrite_strict` | atomicity |

<a id="group-165"></a>

#### joint-publication--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.publish_add` | final-consistency |
| `meta.publish_delete` | final-consistency |
| `meta.publish_edit` | final-consistency |
| `meta.publish_first` | final-consistency |
| `data.overlap_serial` | final-consistency |
| `data.pwrite_history` | atomicity |
| `meta.publish_peer_changes` | final-consistency |

### consistency/visibility.yaml

[套件 YAML](../../configs/suites/consistency/visibility.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-45"></a>`cache-baseline` | [cache-baseline--dual.no-cache.stage-on](#group-168)<br>[cache-baseline--dual.local-read.stage-on](#group-166)<br>[cache-baseline--dual.shared-remote.fill-on-write](#group-169)<br>[cache-baseline--dual.local-writeback.all-suffixes](#group-167) |
| <a id="suite-46"></a>`cache-consistency` | [cache-consistency--dual.local-read.stage-off](#group-170)<br>[cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-174)<br>[cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[cache-consistency--triple.local-writeback.default-suffix](#group-180)<br>[cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-182)<br>[cache-consistency--triple.local-writeback.default-suffix--block-2](#group-181)<br>[cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-183)<br>[cache-consistency--triple.local-read.stage-off](#group-177)<br>[cache-consistency--triple.local-read.stage-off--data.generation_first_open](#group-178)<br>[cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-176)<br>[cache-consistency--triple.layered-cache--data.generation_first_open](#group-175)<br>[cache-consistency--triple.no-cache.stage-off--data.generation_first_open](#group-184)<br>[cache-consistency--triple.local-writeback.all-suffixes--data.generation_first_open](#group-179)<br>[cache-consistency--triple.shared-remote.fill-on-write--data.generation_first_open](#group-185)<br>[cache-consistency--dual.no-cache.stage-off](#group-172) |
| <a id="suite-47"></a>`cache-smoke` | [cache-smoke--dual.local-read.stage-off](#group-186)<br>[cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-189)<br>[cache-smoke--dual.shared-remote.fill-on-write](#group-188)<br>[cache-smoke--dual.local-writeback.default-suffix](#group-187) |
| <a id="suite-48"></a>`cross-client-visibility` | [cross-client-visibility--dual.no-cache.stage-on](#group-193)<br>[cross-client-visibility--dual.local-read.stage-off](#group-191)<br>[cross-client-visibility--dual.local-writeback.all-suffixes](#group-192)<br>[cross-client-visibility--dual.shared-remote.fill-on-write](#group-194)<br>[cross-client-visibility--dual.layered-cache](#group-190)<br>[cross-client-visibility--dual.writer-no-cache.reader-shared-remote](#group-195) |
| <a id="suite-49"></a>`regression` | [regression--dual.shared-remote.fill-on-write](#group-197)<br>[regression--single.layered-cache](#group-198)<br>[regression--dual.layered-cache](#group-196) |
| <a id="suite-50"></a>`reopen-and-manifest` | [reopen-and-manifest--dual.no-cache.stage-off](#group-199) |
| <a id="suite-51"></a>`visibility` | [visibility--dual.no-cache.stage-off](#group-200)<br>[visibility--dual.no-cache.stage-on](#group-201)<br>[visibility--dual.shared-remote.fill-on-write](#group-202) |

<a id="group-166"></a>

#### cache-baseline--dual.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |
| `client2` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |

<a id="group-167"></a>

#### cache-baseline--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |
| `data.fsync_visibility` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |

<a id="group-168"></a>

#### cache-baseline--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |

<a id="group-169"></a>

#### cache-baseline--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |

<a id="group-170"></a>

#### cache-consistency--dual.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |
| `meta.rename_overwrite_atomicity` | atomicity |
| `data.close_to_open_visibility` | close-to-open |
| `data.serial_strict_matrix` | final-consistency |
| `data.sparse_seek_write` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `meta.readdir_mutation` | final-consistency |

<a id="group-171"></a>

#### cache-consistency--dual.local-writeback.default-suffix

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_overwrite_atomicity` | atomicity |
| `data.fsync_visibility` | final-consistency |
| `data.close_to_open_visibility` | close-to-open |
| `data.size_transition_matrix` | final-consistency |
| `data.serial_strict_matrix` | final-consistency |
| `data.writeback_rename_publish` | final-consistency |
| `data.sparse_seek_write` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `meta.readdir_mutation` | final-consistency |

<a id="group-172"></a>

#### cache-consistency--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.size_transition_matrix` | final-consistency |

<a id="group-173"></a>

#### cache-consistency--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.remote_shared_cache_overwrite_visibility` | final-consistency |
| `data.close_to_open_visibility` | close-to-open |
| `meta.remote_cache_rename_overwrite_atomicity` | atomicity |
| `data.serial_strict_matrix` | final-consistency |
| `meta.directory_tree_rename_visibility` | cache-expiry |
| `meta.remote_metadata_matrix` | cache-expiry |
| `data.sparse_seek_write` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `meta.readdir_mutation` | final-consistency |

<a id="group-174"></a>

#### cache-consistency--dual.writer-no-cache.reader-shared-remote

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.remote_cache_overwrite_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |

<a id="group-175"></a>

#### cache-consistency--triple.layered-cache--data.generation_first_open

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |
| `client3` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.generation_first_open` | final-consistency |

<a id="group-176"></a>

#### cache-consistency--triple.layered-cache--data.generation_invalidation_matrix

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |
| `client3` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.generation_invalidation_matrix` | final-consistency |

<a id="group-177"></a>

#### cache-consistency--triple.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |
| `client3` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.chunk_cache_matrix` | cache-expiry |

<a id="group-178"></a>

#### cache-consistency--triple.local-read.stage-off--data.generation_first_open

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |
| `client3` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.generation_first_open` | final-consistency |

<a id="group-179"></a>

#### cache-consistency--triple.local-writeback.all-suffixes--data.generation_first_open

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.generation_first_open` | final-consistency |

<a id="group-180"></a>

#### cache-consistency--triple.local-writeback.default-suffix

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.chunk_cache_matrix` | cache-expiry |

<a id="group-181"></a>

#### cache-consistency--triple.local-writeback.default-suffix--block-2

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_rename_held_fd` | file-handle |
| `data.writeback_recreate_inode` | final-consistency |

<a id="group-182"></a>

#### cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.generation_invalidation_matrix` | final-consistency |

<a id="group-183"></a>

#### cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |
| `client3` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.two_writer_truncate_append` | final-consistency |

<a id="group-184"></a>

#### cache-consistency--triple.no-cache.stage-off--data.generation_first_open

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.generation_first_open` | final-consistency |

<a id="group-185"></a>

#### cache-consistency--triple.shared-remote.fill-on-write--data.generation_first_open

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |
| `client3` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.generation_first_open` | final-consistency |

<a id="group-186"></a>

#### cache-smoke--dual.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.unlink_recreate_visibility` | final-consistency |
| `meta.rename_overwrite_atomicity` | atomicity |
| `data.close_to_open_visibility` | close-to-open |

<a id="group-187"></a>

#### cache-smoke--dual.local-writeback.default-suffix

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_overwrite_atomicity` | atomicity |
| `data.fsync_visibility` | final-consistency |
| `data.close_to_open_visibility` | close-to-open |

<a id="group-188"></a>

#### cache-smoke--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.remote_shared_cache_overwrite_visibility` | final-consistency |
| `data.close_to_open_visibility` | close-to-open |
| `meta.remote_cache_rename_overwrite_atomicity` | atomicity |

<a id="group-189"></a>

#### cache-smoke--dual.writer-no-cache.reader-shared-remote

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.remote_cache_overwrite_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |

<a id="group-190"></a>

#### cross-client-visibility--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_immediate` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.fsync_visibility` | final-consistency |

<a id="group-191"></a>

#### cross-client-visibility--dual.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_immediate` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.fsync_visibility` | final-consistency |

<a id="group-192"></a>

#### cross-client-visibility--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_immediate` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.fsync_visibility` | final-consistency |

<a id="group-193"></a>

#### cross-client-visibility--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_immediate` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.fsync_visibility` | final-consistency |

<a id="group-194"></a>

#### cross-client-visibility--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_immediate` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.fsync_visibility` | final-consistency |

<a id="group-195"></a>

#### cross-client-visibility--dual.writer-no-cache.reader-shared-remote

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |

<a id="group-196"></a>

#### regression--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.refresh_layered_cycles` | final-consistency |

<a id="group-197"></a>

#### regression--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-198"></a>

#### regression--single.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.layered_read` | — |

<a id="group-199"></a>

#### reopen-and-manifest--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_reopen_visibility` | close-to-open |
| `metadata.cross_client_manifest_10k` | final-consistency |

<a id="group-200"></a>

#### visibility--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.write_during_read_consistency` | file-handle |
| `data.overwrite_reopen_visibility` | close-to-open |
| `metadata.tar_backup_restore` | final-consistency |

<a id="group-201"></a>

#### visibility--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.rename_recreate_old_visibility` | cache-expiry |
| `meta.rename_overwrite_atomicity` | atomicity |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-202"></a>

#### visibility--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.directory_tree_rename_visibility` | cache-expiry |

### data/basic-io.yaml

[套件 YAML](../../configs/suites/data/basic-io.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-52"></a>`basic-io` | [basic-io--single.no-cache.stage-off](#group-206)<br>[basic-io--single.local-read.stage-on](#group-204)<br>[basic-io--single.local-writeback.all-suffixes](#group-205)<br>[basic-io--single.shared-remote.fill-on-write](#group-207)<br>[basic-io--single.layered-cache](#group-203) |

<a id="group-203"></a>

#### basic-io--single.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_mixed` | — |

<a id="group-204"></a>

#### basic-io--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.sequential_write_random_read` | — |
| `io.random_write_random_read` | — |
| `io.sequential_mixed` | — |
| `io.random_mixed` | — |

<a id="group-205"></a>

#### basic-io--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.sequential_write_random_read` | — |
| `io.random_write_random_read` | — |
| `io.sequential_mixed` | — |
| `io.random_mixed` | — |

<a id="group-206"></a>

#### basic-io--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.sequential_write_random_read` | — |
| `io.random_write_random_read` | — |
| `io.sequential_mixed` | — |
| `io.random_mixed` | — |

<a id="group-207"></a>

#### basic-io--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_random_read` | — |
| `io.random_mixed` | — |

### data/boundary-io.yaml

[套件 YAML](../../configs/suites/data/boundary-io.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-53"></a>`boundary-io` | [boundary-io--triple.shared-remote.fill-on-write](#group-214)<br>[boundary-io--dual.no-cache.stage-off](#group-212)<br>[boundary-io--dual.local-read.stage-off](#group-210)<br>[boundary-io--dual.local-writeback.all-suffixes](#group-211)<br>[boundary-io--dual.shared-remote.fill-on-write](#group-213)<br>[boundary-io--dual.layered-cache](#group-209)<br>[boundary-io--dual.cto.direct](#group-208) |

<a id="group-208"></a>

#### boundary-io--dual.cto.direct

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | cto-direct |
| `client2` | cto-direct |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.truncate_append_handoff` | final-consistency |

<a id="group-209"></a>

#### boundary-io--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.size_boundary_transitions` | final-consistency |

<a id="group-210"></a>

#### boundary-io--dual.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.size_boundary_transitions` | final-consistency |
| `data.truncate_append_handoff` | final-consistency |

<a id="group-211"></a>

#### boundary-io--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.size_boundary_transitions` | final-consistency |
| `data.truncate_append_handoff` | final-consistency |

<a id="group-212"></a>

#### boundary-io--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.size_boundary_transitions` | final-consistency |
| `data.truncate_append_handoff` | final-consistency |

<a id="group-213"></a>

#### boundary-io--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.size_boundary_transitions` | final-consistency |
| `data.truncate_append_handoff` | final-consistency |

<a id="group-214"></a>

#### boundary-io--triple.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |
| `client3` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.chunk_remote_first` | final-consistency |

### data/client-io.yaml

[套件 YAML](../../configs/suites/data/client-io.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-54"></a>`client-io` | [client-io--dual.no-cache.stage-off--io.random_reopen_hot](#group-225)<br>[client-io--dual.no-cache.stage-off--io.random_reopen_cold](#group-224)<br>[client-io--dual.no-cache.stage-off--io.random_reopen_quiet](#group-226)<br>[client-io--dual.local-read.stage-off--io.random_reopen_hot](#group-219)<br>[client-io--dual.local-read.stage-off--io.random_reopen_cold](#group-218)<br>[client-io--dual.local-read.stage-off--io.random_reopen_quiet](#group-220)<br>[client-io--dual.local-writeback.all-suffixes--io.random_reopen_hot](#group-222)<br>[client-io--dual.local-writeback.all-suffixes--io.random_reopen_cold](#group-221)<br>[client-io--dual.local-writeback.all-suffixes--io.random_reopen_quiet](#group-223)<br>[client-io--dual.shared-remote.fill-on-write--io.random_reopen_hot](#group-228)<br>[client-io--dual.shared-remote.fill-on-write--io.random_reopen_cold](#group-227)<br>[client-io--dual.shared-remote.fill-on-write--io.random_reopen_quiet](#group-229)<br>[client-io--dual.layered-cache--io.random_reopen_hot](#group-216)<br>[client-io--dual.layered-cache--io.random_reopen_cold](#group-215)<br>[client-io--dual.layered-cache--io.random_reopen_quiet](#group-217)<br>[client-io--triple.no-cache.stage-off](#group-232)<br>[client-io--triple.local-writeback.all-suffixes](#group-231)<br>[client-io--triple.local-read.stage-off](#group-230)<br>[client-io--triple.shared-remote.fill-on-write](#group-233) |
| <a id="suite-55"></a>`regression` | [regression--dual.no-cache.stage-off--io.random_reopen_hot](#group-235)<br>[regression--dual.no-cache.stage-off--io.random_reopen_cold](#group-234)<br>[regression--dual.no-cache.stage-off--io.random_reopen_quiet](#group-236)<br>[regression--triple.no-cache.stage-off](#group-237) |

<a id="group-215"></a>

#### client-io--dual.layered-cache--io.random_reopen_cold

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_cold` | final-consistency |

<a id="group-216"></a>

#### client-io--dual.layered-cache--io.random_reopen_hot

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_hot` | final-consistency |

<a id="group-217"></a>

#### client-io--dual.layered-cache--io.random_reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_quiet` | final-consistency |

<a id="group-218"></a>

#### client-io--dual.local-read.stage-off--io.random_reopen_cold

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_cold` | final-consistency |

<a id="group-219"></a>

#### client-io--dual.local-read.stage-off--io.random_reopen_hot

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_hot` | final-consistency |

<a id="group-220"></a>

#### client-io--dual.local-read.stage-off--io.random_reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_quiet` | final-consistency |

<a id="group-221"></a>

#### client-io--dual.local-writeback.all-suffixes--io.random_reopen_cold

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_cold` | final-consistency |

<a id="group-222"></a>

#### client-io--dual.local-writeback.all-suffixes--io.random_reopen_hot

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_hot` | final-consistency |

<a id="group-223"></a>

#### client-io--dual.local-writeback.all-suffixes--io.random_reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_quiet` | final-consistency |

<a id="group-224"></a>

#### client-io--dual.no-cache.stage-off--io.random_reopen_cold

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_cold` | final-consistency |

<a id="group-225"></a>

#### client-io--dual.no-cache.stage-off--io.random_reopen_hot

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_hot` | final-consistency |

<a id="group-226"></a>

#### client-io--dual.no-cache.stage-off--io.random_reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_quiet` | final-consistency |

<a id="group-227"></a>

#### client-io--dual.shared-remote.fill-on-write--io.random_reopen_cold

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_cold` | final-consistency |

<a id="group-228"></a>

#### client-io--dual.shared-remote.fill-on-write--io.random_reopen_hot

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_hot` | final-consistency |

<a id="group-229"></a>

#### client-io--dual.shared-remote.fill-on-write--io.random_reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_quiet` | final-consistency |

<a id="group-230"></a>

#### client-io--triple.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |
| `client3` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.rotate_direct` | final-consistency |

<a id="group-231"></a>

#### client-io--triple.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.mixed_files_direct` | final-consistency |
| `io.mixed_partitions` | final-consistency |
| `io.rotate_direct` | final-consistency |

<a id="group-232"></a>

#### client-io--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.mixed_files_direct` | final-consistency |
| `io.mixed_partitions` | final-consistency |
| `io.rotate_direct` | final-consistency |

<a id="group-233"></a>

#### client-io--triple.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |
| `client3` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.rotate_direct` | final-consistency |

<a id="group-234"></a>

#### regression--dual.no-cache.stage-off--io.random_reopen_cold

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_cold` | final-consistency |

<a id="group-235"></a>

#### regression--dual.no-cache.stage-off--io.random_reopen_hot

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_hot` | final-consistency |

<a id="group-236"></a>

#### regression--dual.no-cache.stage-off--io.random_reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_reopen_quiet` | final-consistency |

<a id="group-237"></a>

#### regression--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.mixed_files_direct` | final-consistency |

### data/concurrent-io.yaml

[套件 YAML](../../configs/suites/data/concurrent-io.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-56"></a>`data-transitions` | [data-transitions--triple.no-cache.stage-off](#group-239)<br>[data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data-transitions--triple.writeback-plain-layered](#group-240) |

<a id="group-238"></a>

#### data-transitions--triple.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writer_return` | final-consistency |
| `data.seam_handoff` | final-consistency |
| `data.empty_peer_rewrite` | final-consistency |
| `data.shrink_sparse_patch` | final-consistency |
| `data.replace_linked_pair` | final-consistency |
| `data.rotate_then_patch` | final-consistency |
| `data.same_page_writes` | final-consistency |
| `data.truncate_patch_cycles` | final-consistency |
| `data.alias_patch_refresh` | final-consistency |
| `data.shrink_prefix_race` | final-consistency |
| `data.replace_alias_race` | final-consistency |
| `data.recreate_dual_write` | final-consistency |
| `data.sliding_handoff` | final-consistency |
| `data.deep_tree_move` | final-consistency |
| `data.mixed_seam_swap` | final-consistency |

<a id="group-239"></a>

#### data-transitions--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overlap_ranges` | atomicity |
| `data.overwrite_read_race` | atomicity |
| `data.shrink_read_race` | atomicity |
| `data.regrow_cycles` | final-consistency |
| `data.seeded_boundary_patches` | final-consistency |
| `data.writer_return` | final-consistency |
| `data.deep_tree_move` | final-consistency |
| `data.mixed_seam_swap` | final-consistency |
| `data.shrink_prefix_race` | final-consistency |
| `data.replace_alias_race` | final-consistency |
| `data.recreate_dual_write` | final-consistency |
| `data.sliding_handoff` | final-consistency |
| `data.truncate_patch_cycles` | final-consistency |
| `data.alias_patch_refresh` | final-consistency |
| `data.replace_linked_pair` | final-consistency |
| `data.rotate_then_patch` | final-consistency |
| `data.same_page_writes` | final-consistency |
| `data.shrink_sparse_patch` | final-consistency |
| `data.seam_handoff` | final-consistency |
| `data.empty_peer_rewrite` | final-consistency |
| `data.linked_name_reuse` | final-consistency |
| `data.replace_held_updates` | file-handle |
| `data.recreate_held_updates` | file-handle |
| `data.fsync_two_readers` | final-consistency |

<a id="group-240"></a>

#### data-transitions--triple.writeback-plain-layered

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | no-cache-stage-off |
| `client3` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.mixed_tail_handoff` | final-consistency |
| `data.sync_rename_close` | final-consistency |
| `data.sparse_double_seam` | final-consistency |
| `data.negative_alias_publish` | final-consistency |
| `data.held_alias_rename` | file-handle |
| `data.alias_append_after_cut` | final-consistency |
| `data.fdatasync_replace` | final-consistency |
| `data.chunk_cut_regrow` | final-consistency |

### data/file-patterns.yaml

[套件 YAML](../../configs/suites/data/file-patterns.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-57"></a>`file-patterns` | [file-patterns--single.no-cache.stage-off](#group-249)<br>[file-patterns--single.local-read.stage-on](#group-247)<br>[file-patterns--single.local-writeback.all-suffixes](#group-248)<br>[file-patterns--single.shared-remote.fill-on-write](#group-250)<br>[file-patterns--single.layered-cache](#group-246)<br>[file-patterns--dual.no-cache.stage-off](#group-244)<br>[file-patterns--dual.local-read.stage-off](#group-242)<br>[file-patterns--dual.local-writeback.all-suffixes](#group-243)<br>[file-patterns--dual.shared-remote.fill-on-write](#group-245)<br>[file-patterns--dual.layered-cache](#group-241)<br>[file-patterns--triple.no-cache.stage-off](#group-253)<br>[file-patterns--triple.local-read.stage-off](#group-251)<br>[file-patterns--triple.local-writeback.all-suffixes](#group-252)<br>[file-patterns--triple.shared-remote.fill-on-write](#group-254) |
| <a id="suite-58"></a>`regression` | [regression--single.no-cache.stage-off](#group-255) |

<a id="group-241"></a>

#### file-patterns--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_peer_read` | final-consistency |

<a id="group-242"></a>

#### file-patterns--dual.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_peer_read` | final-consistency |

<a id="group-243"></a>

#### file-patterns--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_peer_read` | final-consistency |

<a id="group-244"></a>

#### file-patterns--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_peer_read` | final-consistency |

<a id="group-245"></a>

#### file-patterns--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_peer_read` | final-consistency |

<a id="group-246"></a>

#### file-patterns--single.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_sequential_read` | — |

<a id="group-247"></a>

#### file-patterns--single.local-read.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_sequential_read` | — |
| `io.parallel_files_single` | — |

<a id="group-248"></a>

#### file-patterns--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_sequential_read` | — |
| `io.parallel_files_single` | — |

<a id="group-249"></a>

#### file-patterns--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_sequential_read` | — |
| `io.parallel_files_single` | — |

<a id="group-250"></a>

#### file-patterns--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_sequential_read` | — |
| `io.parallel_files_single` | — |

<a id="group-251"></a>

#### file-patterns--triple.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |
| `client3` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.parallel_files_triple` | final-consistency |

<a id="group-252"></a>

#### file-patterns--triple.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.parallel_files_triple` | final-consistency |

<a id="group-253"></a>

#### file-patterns--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.parallel_files_triple` | final-consistency |

<a id="group-254"></a>

#### file-patterns--triple.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |
| `client3` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.parallel_files_triple` | final-consistency |

<a id="group-255"></a>

#### regression--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_write_sequential_read` | — |

### data/integrity.yaml

[套件 YAML](../../configs/suites/data/integrity.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-59"></a>`integrity` | [integrity--dual.no-cache.stage-off](#group-256)<br>[integrity--dual.no-cache.stage-on](#group-257) |

<a id="group-256"></a>

#### integrity--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `metadata.cross_client_manifest_10k` | final-consistency |

<a id="group-257"></a>

#### integrity--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.chunk_boundary_partial_overwrite` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `data.sparse_seek_write` | final-consistency |

### data/mapped-io.yaml

[套件 YAML](../../configs/suites/data/mapped-io.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-60"></a>`mapped-io` | [mapped-io--dual.no-cache.mapped](#group-258) |

<a id="group-258"></a>

#### mapped-io--dual.no-cache.mapped

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | range-buffered |
| `client2` | range-buffered |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.mmap_msync` | close-to-open |
| `io.mmap_truncate` | close-to-open |

### data/overwrite.yaml

[套件 YAML](../../configs/suites/data/overwrite.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-61"></a>`smoke` | [smoke--single.no-cache.stage-off](#group-259) |

<a id="group-259"></a>

#### smoke--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |

### data/random-mutation.yaml

[套件 YAML](../../configs/suites/data/random-mutation.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-62"></a>`random-mutation` | [random-mutation--dual.no-cache.stage-off](#group-263)<br>[random-mutation--dual.no-cache.stage-off--data.random_overwrite_remount](#group-264)<br>[random-mutation--dual.local-writeback.all-suffixes](#group-260)<br>[random-mutation--dual.local-writeback.all-suffixes--data.random_overwrite_remount](#group-262)<br>[random-mutation--dual.local-writeback.all-suffixes--data.random_overwrite_drained](#group-261) |

<a id="group-260"></a>

#### random-mutation--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.seeded_truncate_mix` | final-consistency |

<a id="group-261"></a>

#### random-mutation--dual.local-writeback.all-suffixes--data.random_overwrite_drained

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.random_overwrite_drained` | final-consistency |

<a id="group-262"></a>

#### random-mutation--dual.local-writeback.all-suffixes--data.random_overwrite_remount

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.random_overwrite_remount` | final-consistency |

<a id="group-263"></a>

#### random-mutation--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.seeded_truncate_mix` | final-consistency |

<a id="group-264"></a>

#### random-mutation--dual.no-cache.stage-off--data.random_overwrite_remount

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.random_overwrite_remount` | final-consistency |

### data/range-io.yaml

[套件 YAML](../../configs/suites/data/range-io.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-63"></a>`range-io` | [range-io--dual.no-cache.direct-buffered](#group-265)<br>[range-io--dual.no-cache.range-direct](#group-266) |

<a id="group-265"></a>

#### range-io--dual.no-cache.direct-buffered

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | range-direct |
| `client2` | range-buffered |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.direct_buffered` | close-to-open |

<a id="group-266"></a>

#### range-io--dual.no-cache.range-direct

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | range-direct |
| `client2` | range-direct |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.fallocate_extend` | close-to-open |
| `io.fallocate_keep_size` | close-to-open |
| `io.punch_hole` | close-to-open |
| `io.zero_range` | close-to-open |
| `io.zero_range_keep_size` | close-to-open |

### data/read-write.yaml

[套件 YAML](../../configs/suites/data/read-write.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-64"></a>`cache-file-io` | [cache-file-io--dual.no-cache.stage-on](#group-270)<br>[cache-file-io--dual.local-read.stage-off](#group-268)<br>[cache-file-io--dual.local-writeback.all-suffixes](#group-269)<br>[cache-file-io--dual.shared-remote.fill-on-write](#group-271)<br>[cache-file-io--dual.layered-cache](#group-267)<br>[cache-file-io--triple.no-cache.stage-off](#group-275)<br>[cache-file-io--triple.local-read.stage-off](#group-273)<br>[cache-file-io--triple.local-writeback.all-suffixes](#group-274)<br>[cache-file-io--triple.shared-remote.fill-on-write](#group-276)<br>[cache-file-io--triple.layered-cache](#group-272) |

<a id="group-267"></a>

#### cache-file-io--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_sequential_pattern_matrix` | final-consistency |
| `io.block_size_integrity_matrix` | final-consistency |
| `data.append_visibility` | final-consistency |
| `data.sparse_seek_write` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-268"></a>

#### cache-file-io--dual.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_sequential_pattern_matrix` | final-consistency |
| `io.block_size_integrity_matrix` | final-consistency |
| `data.append_visibility` | final-consistency |
| `data.sparse_seek_write` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-269"></a>

#### cache-file-io--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_sequential_pattern_matrix` | final-consistency |
| `io.block_size_integrity_matrix` | final-consistency |
| `data.append_visibility` | final-consistency |
| `data.sparse_seek_write` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-270"></a>

#### cache-file-io--dual.no-cache.stage-on

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_sequential_pattern_matrix` | final-consistency |
| `io.block_size_integrity_matrix` | final-consistency |
| `data.append_visibility` | final-consistency |
| `data.sparse_seek_write` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-271"></a>

#### cache-file-io--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.random_sequential_pattern_matrix` | final-consistency |
| `io.block_size_integrity_matrix` | final-consistency |
| `data.append_visibility` | final-consistency |
| `data.sparse_seek_write` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `meta.directory_tree_rename_visibility` | cache-expiry |

<a id="group-272"></a>

#### cache-file-io--triple.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |
| `client3` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fdatasync_replace` | final-consistency |

<a id="group-273"></a>

#### cache-file-io--triple.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |
| `client3` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fdatasync_replace` | final-consistency |

<a id="group-274"></a>

#### cache-file-io--triple.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fdatasync_replace` | final-consistency |

<a id="group-275"></a>

#### cache-file-io--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fdatasync_replace` | final-consistency |

<a id="group-276"></a>

#### cache-file-io--triple.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |
| `client3` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fdatasync_replace` | final-consistency |

### data/request-size.yaml

[套件 YAML](../../configs/suites/data/request-size.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-65"></a>`large-requests` | [large-requests--single.no-cache.stage-off](#group-278)<br>[large-requests--single.local-writeback.all-suffixes](#group-277)<br>[large-requests--single.shared-remote.fill-on-write](#group-279)<br>[large-requests--triple.no-cache.stage-off](#group-281)<br>[large-requests--triple.local-writeback.all-suffixes](#group-280)<br>[large-requests--triple.shared-remote.fill-on-write](#group-282) |
| <a id="suite-66"></a>`request-size` | [request-size--single.no-cache.stage-off](#group-284)<br>[request-size--single.local-writeback.all-suffixes](#group-283)<br>[request-size--single.shared-remote.fill-on-write](#group-285)<br>[request-size--triple.no-cache.stage-off](#group-287)<br>[request-size--triple.local-writeback.all-suffixes](#group-286)<br>[request-size--triple.shared-remote.fill-on-write](#group-288) |

<a id="group-277"></a>

#### large-requests--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.large_requests_single` | — |

<a id="group-278"></a>

#### large-requests--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.large_requests_single` | — |

<a id="group-279"></a>

#### large-requests--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.large_requests_single` | — |

<a id="group-280"></a>

#### large-requests--triple.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.large_requests_triple` | final-consistency |

<a id="group-281"></a>

#### large-requests--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.large_requests_triple` | final-consistency |

<a id="group-282"></a>

#### large-requests--triple.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |
| `client3` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.large_requests_triple` | final-consistency |

<a id="group-283"></a>

#### request-size--single.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.request_sizes_single` | — |

<a id="group-284"></a>

#### request-size--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.request_sizes_single` | — |

<a id="group-285"></a>

#### request-size--single.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.request_sizes_single` | — |

<a id="group-286"></a>

#### request-size--triple.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.request_sizes_triple` | final-consistency |

<a id="group-287"></a>

#### request-size--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.request_sizes_triple` | final-consistency |

<a id="group-288"></a>

#### request-size--triple.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |
| `client3` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.request_sizes_triple` | final-consistency |

### filesystem/attribute.yaml

[套件 YAML](../../configs/suites/filesystem/attribute.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-67"></a>`metadata-boundaries` | [metadata-boundaries--single.no-cache.stage-off](#group-290)<br>[metadata-boundaries--dual.no-cache.stage-off](#group-289) |

<a id="group-289"></a>

#### metadata-boundaries--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.replace_open_snapshot` | file-handle |
| `metadata.directory_access_cycle` | final-consistency |

<a id="group-290"></a>

#### metadata-boundaries--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.name_byte_boundary` | — |
| `fs.symlink_failure_lifecycle` | — |

### filesystem/existing-mounts.yaml

[套件 YAML](../../configs/suites/filesystem/existing-mounts.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-68"></a>`integration` | [integration--single-client](#group-292)<br>[integration--cross-client](#group-291) |
| <a id="suite-69"></a>`quick` | [quick--dual-client](#group-293) |
| <a id="suite-70"></a>`smoke` | [smoke--single-client](#group-294) |

<a id="group-291"></a>

#### integration--cross-client

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.append_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.sparse_seek_write` | final-consistency |
| `data.disjoint_pwrite` | atomicity |
| `data.unlink_open_fd` | file-handle |
| `meta.readdir_mutation` | final-consistency |
| `meta.readdir_pagination_large_dir` | final-consistency |
| `meta.single_dir_create_visibility` | final-consistency |
| `data.close_to_open_visibility` | close-to-open |
| `data.fsync_visibility` | final-consistency |
| `data.truncate_append_visibility` | final-consistency |
| `data.truncate_append_continuous_visibility` | final-consistency |
| `data.truncate_extend_zero_fill` | final-consistency |
| `io.block_size_integrity_matrix` | final-consistency |
| `io.random_sequential_pattern_matrix` | final-consistency |
| `meta.batch_namespace_visibility` | cache-expiry |
| `meta.deep_path_functionality` | final-consistency |
| `meta.directory_tree_rename_visibility` | cache-expiry |
| `meta.negative_dentry_create_publish` | final-consistency |
| `meta.negative_dentry_rename_publish` | final-consistency |
| `meta.rename_overwrite_atomicity` | atomicity |
| `meta.rename_recreate_old_visibility` | cache-expiry |
| `metadata.ctime_cross_client` | cache-expiry |
| `metadata.mtime_cross_client` | cache-expiry |
| `metadata.directory_attr_roundtrip` | cache-expiry |
| `metadata.rename_overwrite_identity` | cache-expiry |
| `metadata.unlink_recreate_identity` | cache-expiry |
| `xattr.cross_client_visibility` | final-consistency |
| `xattr.rename_preservation` | final-consistency |
| `xattr.cross_directory_move_preservation` | final-consistency |
| `xattr.truncate_preservation` | final-consistency |
| `xattr.hardlink_inode_sharing` | final-consistency |
| `data.close_to_open_append_visibility` | close-to-open |
| `data.close_to_open_chunk_visibility` | close-to-open |
| `data.close_to_open_extend_visibility` | close-to-open |
| `data.close_to_open_overwrite_visibility` | close-to-open |
| `data.close_to_open_shrink_visibility` | close-to-open |
| `data.serial_strict_matrix` | final-consistency |
| `data.size_transition_matrix` | final-consistency |
| `data.writeback_rename_publish` | final-consistency |
| `data.hardlink_inode_coherence` | final-consistency |
| `data.hardlink_open_fd_lifecycle` | file-handle |
| `data.rename_open_fd_persistence` | file-handle |
| `data.symlink_semantics` | final-consistency |
| `data.truncate_open_fd_visibility` | file-handle |
| `data.write_during_read_consistency` | file-handle |
| `meta.remote_metadata_matrix` | cache-expiry |
| `metadata.cross_client_manifest_10k` | final-consistency |
| `metadata.readdir_stat_manifest_consistency` | final-consistency |

<a id="group-292"></a>

#### integration--single-client

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |
| `xattr.lifecycle_matrix` | — |
| `xattr.namespace_mutation_matrix` | — |
| `xattr.unlink_recreate_isolation` | — |
| `xattr.large_value_boundary` | — |

<a id="group-293"></a>

#### quick--dual-client

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |
| `client2` | — |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.overwrite_visibility` | final-consistency |
| `data.fsync_visibility` | final-consistency |
| `data.truncate_visibility` | final-consistency |
| `data.unlink_recreate_visibility` | final-consistency |
| `meta.rename_visibility` | cache-expiry |
| `data.close_to_open_visibility` | close-to-open |

<a id="group-294"></a>

#### smoke--single-client

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | — |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |

### filesystem/file.yaml

[套件 YAML](../../configs/suites/filesystem/file.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-71"></a>`integration` | [integration--dual.no-cache.stage-off](#group-295)<br>[integration--triple.no-cache.stage-off](#group-297)<br>[integration--single.no-cache.stage-off](#group-296) |
| <a id="suite-72"></a>`regression` | [regression--single.no-cache.stage-off](#group-299)<br>[regression--dual.no-cache.stage-off](#group-298)<br>[regression--triple.no-cache.stage-off](#group-300) |

<a id="group-295"></a>

#### integration--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.write_during_read_consistency` | file-handle |
| `data.overwrite_reopen_visibility` | close-to-open |
| `data.rename_open_fd_persistence` | file-handle |
| `data.truncate_open_fd_visibility` | file-handle |
| `data.hardlink_open_fd_lifecycle` | file-handle |
| `io.block_size_integrity_matrix` | final-consistency |
| `io.random_sequential_pattern_matrix` | final-consistency |
| `xattr.rename_preservation` | final-consistency |
| `xattr.cross_directory_move_preservation` | final-consistency |
| `xattr.truncate_preservation` | final-consistency |
| `xattr.hardlink_inode_sharing` | final-consistency |
| `metadata.cross_client_manifest_10k` | final-consistency |
| `data.hardlink_inode_coherence` | final-consistency |
| `data.symlink_semantics` | final-consistency |
| `xattr.cross_client_visibility` | final-consistency |

<a id="group-296"></a>

#### integration--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.sequential_write_random_read` | — |
| `io.random_write_random_read` | — |
| `io.sequential_mixed` | — |
| `io.random_mixed` | — |
| `xattr.lifecycle_matrix` | — |
| `xattr.namespace_mutation_matrix` | — |
| `xattr.unlink_recreate_isolation` | — |
| `xattr.large_value_boundary` | — |

<a id="group-297"></a>

#### integration--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `metadata.ctime_cross_client` | cache-expiry |
| `metadata.mtime_cross_client` | cache-expiry |
| `metadata.directory_attr_roundtrip` | cache-expiry |
| `metadata.rename_overwrite_identity` | cache-expiry |
| `metadata.unlink_recreate_identity` | cache-expiry |
| `metadata.readdir_stat_manifest_consistency` | final-consistency |
| `metadata.three_client_convergence` | final-consistency |
| `metadata.permission_change_visibility` | final-consistency |

<a id="group-298"></a>

#### regression--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.write_during_read_consistency` | file-handle |
| `metadata.tar_backup_restore` | final-consistency |
| `data.overwrite_reopen_visibility` | close-to-open |
| `data.hardlink_inode_coherence` | final-consistency |
| `xattr.cross_client_visibility` | final-consistency |

<a id="group-299"></a>

#### regression--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `io.sequential_write_random_read` | — |
| `io.random_write_random_read` | — |
| `io.sequential_mixed` | — |
| `io.random_mixed` | — |

<a id="group-300"></a>

#### regression--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.cross_parent_subtree` | final-consistency |

### filesystem/namespace.yaml

[套件 YAML](../../configs/suites/filesystem/namespace.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-73"></a>`namespace-integrity` | [namespace-integrity--single.no-cache.stage-off](#group-302)<br>[namespace-integrity--triple.no-cache.stage-off](#group-303)<br>[namespace-integrity--dual.no-cache.stage-off](#group-301) |
| <a id="suite-74"></a>`namespace-parallel` | [namespace-parallel--triple.no-cache.stage-off](#group-304) |
| <a id="suite-75"></a>`namespace-races` | [namespace-races--triple.no-cache.stage-off](#group-305) |

<a id="group-301"></a>

#### namespace-integrity--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `metadata.denied_mutations` | final-consistency |

<a id="group-302"></a>

#### namespace-integrity--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.rename_nonempty_integrity` | — |

<a id="group-303"></a>

#### namespace-integrity--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.cross_parent_subtree` | final-consistency |

<a id="group-304"></a>

#### namespace-parallel--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.warm_exclusive_create` | atomicity |
| `meta.mkdir_race` | atomicity |
| `meta.file_directory_race` | atomicity |
| `meta.parallel_create_unlink` | atomicity |
| `meta.parallel_rename` | atomicity |
| `meta.cross_parent_replace_read` | final-consistency |
| `meta.cross_parent_reuse` | final-consistency |

<a id="group-305"></a>

#### namespace-races--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.exclusive_create_race` | atomicity |
| `meta.rename_unlink_race` | atomicity |

### filesystem/permission.yaml

[套件 YAML](../../configs/suites/filesystem/permission.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-76"></a>`metadata-p0` | [metadata-p0--single.no-cache.stage-off](#group-307)<br>[metadata-p0--dual.no-cache.stage-off](#group-306) |

<a id="group-306"></a>

#### metadata-p0--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.unlink_open_race` | atomicity |
| `metadata.access_revocation` | final-consistency |
| `metadata.group_mask` | final-consistency |
| `metadata.setgid_directory` | final-consistency |
| `metadata.creation_mask` | final-consistency |
| `metadata.alias_permission` | final-consistency |
| `metadata.replace_permission` | final-consistency |

<a id="group-307"></a>

#### metadata-p0--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.cross_parent_lifecycle` | — |
| `fs.directory_failure_integrity` | — |

### filesystem/publication.yaml

[套件 YAML](../../configs/suites/filesystem/publication.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-77"></a>`integration` | [integration--single.no-cache.stage-off](#group-320)<br>[integration--dual.no-cache.stage-off](#group-313)<br>[integration--dual.no-cache.stage-off--data.reopen_sample](#group-315)<br>[integration--dual.no-cache.stage-off--data.reopen_quiet](#group-314)<br>[integration--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-316)<br>[integration--dual.local-read.stage-off](#group-309)<br>[integration--dual.local-read.stage-off--data.reopen_sample](#group-311)<br>[integration--dual.local-read.stage-off--data.reopen_quiet](#group-310)<br>[integration--dual.local-writeback.all-suffixes](#group-312)<br>[integration--dual.shared-remote.fill-on-write](#group-317)<br>[integration--dual.shared-remote.fill-on-write--data.reopen_sample](#group-319)<br>[integration--dual.shared-remote.fill-on-write--data.reopen_quiet](#group-318)<br>[integration--dual.layered-cache](#group-308)<br>[integration--triple.no-cache.stage-off](#group-321) |

<a id="group-308"></a>

#### integration--dual.layered-cache

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-and-remote-cache |
| `client2` | local-and-remote-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.warm_tree_replacement` | final-consistency |

<a id="group-309"></a>

#### integration--dual.local-read.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.unlink_recreate_immediate` | final-consistency |

<a id="group-310"></a>

#### integration--dual.local-read.stage-off--data.reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.reopen_quiet` | final-consistency |

<a id="group-311"></a>

#### integration--dual.local-read.stage-off--data.reopen_sample

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.reopen_sample` | final-consistency |

<a id="group-312"></a>

#### integration--dual.local-writeback.all-suffixes

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.unlink_recreate_immediate` | final-consistency |

<a id="group-313"></a>

#### integration--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.directory_publish_participant` | final-consistency |
| `data.unlink_recreate_immediate` | final-consistency |
| `meta.warm_tree_replacement` | final-consistency |
| `data.rename_held_write` | file-handle |

<a id="group-314"></a>

#### integration--dual.no-cache.stage-off--data.reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.reopen_quiet` | final-consistency |

<a id="group-315"></a>

#### integration--dual.no-cache.stage-off--data.reopen_sample

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.reopen_sample` | final-consistency |

<a id="group-316"></a>

#### integration--dual.no-cache.stage-off-reader-fuse-metadata-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | fuse-metadata-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.directory_publish_participant` | final-consistency |

<a id="group-317"></a>

#### integration--dual.shared-remote.fill-on-write

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.unlink_recreate_immediate` | final-consistency |

<a id="group-318"></a>

#### integration--dual.shared-remote.fill-on-write--data.reopen_quiet

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.reopen_quiet` | final-consistency |

<a id="group-319"></a>

#### integration--dual.shared-remote.fill-on-write--data.reopen_sample

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.reopen_sample` | final-consistency |

<a id="group-320"></a>

#### integration--single.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.failed_operations_preserve_state` | — |
| `metadata.rsync_directory_mtime` | — |
| `fs.open_offsets_eof` | — |

<a id="group-321"></a>

#### integration--triple.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |
| `client3` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `meta.directory_publish_cold` | final-consistency |
| `data.manifest_first_read` | final-consistency |

### management/client-startup-binary.yaml

[套件 YAML](../../configs/suites/management/client-startup-binary.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-78"></a>`client-startup-binary` | [client-startup-binary--single.startup.binary-conf](#group-323)<br>[client-startup-binary--single.startup.binary-args](#group-322) |

<a id="group-322"></a>

#### client-startup-binary--single.startup.binary-args

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |

<a id="group-323"></a>

#### client-startup-binary--single.startup.binary-conf

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |

### management/client-startup.yaml

[套件 YAML](../../configs/suites/management/client-startup.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-79"></a>`client-startup` | [client-startup--single.startup.dingo-conf](#group-325)<br>[client-startup--single.startup.dingo-args](#group-324)<br>[client-startup--single.startup.dingo-mixed](#group-326) |

<a id="group-324"></a>

#### client-startup--single.startup.dingo-args

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |

<a id="group-325"></a>

#### client-startup--single.startup.dingo-conf

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |

<a id="group-326"></a>

#### client-startup--single.startup.dingo-mixed

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `fs.smoke` | — |
| `data.overwrite` | — |

### management/dirstat.yaml

[套件 YAML](../../configs/suites/management/dirstat.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-80"></a>`accounting` | [accounting--dirstat-control](#group-327) |

<a id="group-327"></a>

#### accounting--dirstat-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `dirstat.basic_delta_matrix` | — |
| `dirstat.rename_accounting` | — |
| `dirstat.recursive_reconcile` | — |

### management/quota.yaml

[套件 YAML](../../configs/suites/management/quota.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-81"></a>`integration` | [integration--quota-control](#group-328) |

<a id="group-328"></a>

#### integration--quota-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `quota.fs_capacity_boundary` | — |
| `quota.fs_inode_boundary` | — |
| `quota.subdir_capacity_inode_matrix` | — |
| `quota.mutation_reclaim_matrix` | — |
| `quota.cross_directory_move_accounting` | — |

### management/subdir.yaml

[套件 YAML](../../configs/suites/management/subdir.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-82"></a>`integration` | [integration--subdir-scope](#group-330)<br>[integration--subdir-nested](#group-329) |

<a id="group-329"></a>

#### integration--subdir-nested

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `mount_subdir.nested_mapping` | final-consistency |
| `mount_subdir.rename_boundary_visibility` | final-consistency |

<a id="group-330"></a>

#### integration--subdir-scope

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `mount_subdir.bidirectional_visibility` | final-consistency |
| `mount_subdir.remount_persistence` | final-consistency |

### management/trash.yaml

[套件 YAML](../../configs/suites/management/trash.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-83"></a>`integration` | [integration--trash-control](#group-331) |

<a id="group-331"></a>

#### integration--trash-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `trash.delete_restore_integrity` | — |

### management/warmup.yaml

[套件 YAML](../../configs/suites/management/warmup.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-84"></a>`integration` | [integration--warmup-control](#group-332) |

<a id="group-332"></a>

#### integration--warmup-control

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `warmup.directory_filelist_matrix` | — |

### recovery/cache-restart.yaml

[套件 YAML](../../configs/suites/recovery/cache-restart.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-85"></a>`writeback-recovery` | [writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-334)<br>[writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-333) |

<a id="group-333"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_writeback_flushed_restart` | — |

<a id="group-334"></a>

#### writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | remote-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `cache.joint_remote_writeback_pending_restart` | — |

### recovery/client-crash.yaml

[套件 YAML](../../configs/suites/recovery/client-crash.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-86"></a>`fault` | [fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-337)<br>[fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-338)<br>[fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-335)<br>[fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-339)<br>[fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-336) |

<a id="group-335"></a>

#### fault--dual.local-read.stage-off--data.fsync_crash_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fsync_crash_recovery` | final-consistency |

<a id="group-336"></a>

#### fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fsync_crash_recovery` | final-consistency |

<a id="group-337"></a>

#### fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fdatasync_open_crash_recovery` | final-consistency |

<a id="group-338"></a>

#### fault--dual.no-cache.stage-on--data.fsync_crash_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fsync_crash_recovery` | final-consistency |

<a id="group-339"></a>

#### fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.fsync_crash_recovery` | final-consistency |

### recovery/crash-diagnostics.yaml

[套件 YAML](../../configs/suites/recovery/crash-diagnostics.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-87"></a>`diagnostics` | [diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-344)<br>[diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-345)<br>[diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-340)<br>[diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-341)<br>[diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-346)<br>[diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-347)<br>[diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-342)<br>[diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-343) |

<a id="group-340"></a>

#### diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_only_crash_diagnostic` | final-consistency |

<a id="group-341"></a>

#### diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-read-cache-stage-off |
| `client2` | local-read-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.open_unsynced_crash_diagnostic` | final-consistency |

<a id="group-342"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_only_crash_diagnostic` | final-consistency |

<a id="group-343"></a>

#### diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-default-suffix |
| `client2` | local-writeback-default-suffix |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.open_unsynced_crash_diagnostic` | final-consistency |

<a id="group-344"></a>

#### diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_only_crash_diagnostic` | final-consistency |

<a id="group-345"></a>

#### diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache |
| `client2` | no-cache |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.open_unsynced_crash_diagnostic` | final-consistency |

<a id="group-346"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.close_only_crash_diagnostic` | final-consistency |

<a id="group-347"></a>

#### diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | shared-remote-fill-on-write |
| `client2` | shared-remote-fill-on-write |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.open_unsynced_crash_diagnostic` | final-consistency |

### recovery/remount.yaml

[套件 YAML](../../configs/suites/recovery/remount.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-88"></a>`remount` | [remount--dual.no-cache.stage-off](#group-348) |

<a id="group-348"></a>

#### remount--dual.no-cache.stage-off

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | no-cache-stage-off |
| `client2` | no-cache-stage-off |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.remount_persistence` | final-consistency |

### recovery/writeback.yaml

[套件 YAML](../../configs/suites/recovery/writeback.yaml)

| Suite | 按配置顺序选择的 Group |
| --- | --- |
| <a id="suite-89"></a>`integration` | [integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-351)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-350)<br>[integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-349) |
| <a id="suite-90"></a>`recovery` | [recovery--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-353)<br>[recovery--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-352)<br>[recovery--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-354) |
| <a id="suite-91"></a>`writeback-limited` | [writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-356)<br>[writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-355) |

<a id="group-349"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_remote_persistence` | final-consistency |

<a id="group-350"></a>

#### integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_restart_recovery` | final-consistency |

<a id="group-351"></a>

#### integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_stale_stage_no_replay` | final-consistency |

<a id="group-352"></a>

#### recovery--dual.local-writeback.all-suffixes--data.writeback_remote_persistence

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_remote_persistence` | final-consistency |

<a id="group-353"></a>

#### recovery--dual.local-writeback.all-suffixes--data.writeback_restart_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_restart_recovery` | final-consistency |

<a id="group-354"></a>

#### recovery--dual.local-writeback.writer-backlog--data.writeback_restart_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-backlog |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_restart_recovery` | final-consistency |

<a id="group-355"></a>

#### writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-backlog |
| `client2` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_restart_recovery` | final-consistency |

<a id="group-356"></a>

#### writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay

| 客户端角色 | Group 声明的 Profile |
| --- | --- |
| `client1` | local-writeback-rate-limited |
| `client2` | local-writeback |
| `client3` | local-writeback |

| Case（展开顺序） | 判定契约 |
| --- | --- |
| `data.writeback_stale_stage_no_replay` | final-consistency |

## Case 覆盖索引

| Case | 正式 Group 是否选用 | Group |
| --- | --- | --- |
| `cache.joint_remote_capacity_cycle` | 已选择 | [cache/eviction.yaml/bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle](#group-6) |
| `cache.joint_remote_delete_recreate` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_delete_recreate](#group-10)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_delete_recreate](#group-46) |
| `cache.joint_remote_direct_read` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-11)<br>[cache/fill-policy.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_direct_read](#group-28)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_direct_read](#group-47) |
| `cache.joint_remote_fill_write_read` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-12)<br>[cache/fill-policy.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_fill_write_read](#group-29)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_fill_write_read](#group-48)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_fill_write_read](#group-80)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_fill_write_read](#group-82)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_fill_write_read](#group-84)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_fill_write_read](#group-86)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_fill_write_read](#group-88)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_fill_write_read](#group-90) |
| `cache.joint_remote_lazy_fill_read` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-9)<br>[cache/fill-policy.yaml/smoke--single.isolated-remote.fill-on-read--cache.joint_remote_lazy_fill_read](#group-27)<br>[cache/member-lifecycle.yaml/integration--joint-lazy--cache.joint_remote_lazy_fill_read](#group-53) |
| `cache.joint_remote_node_read` | 已选择 | [cache/fill-policy.yaml/node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read](#group-26) |
| `cache.joint_remote_overwrite_refresh` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_overwrite_refresh](#group-13)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_overwrite_refresh](#group-49) |
| `cache.joint_remote_remount_persistence` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_remount_persistence](#group-14) |
| `cache.joint_remote_rename_visibility` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_rename_visibility](#group-15)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_rename_visibility](#group-50) |
| `cache.joint_remote_repeated_hit` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-16)<br>[cache/fill-policy.yaml/smoke--single.isolated-remote.fill-on-write--cache.joint_remote_repeated_hit](#group-30)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_repeated_hit](#group-51)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-args-cache-args--cache.joint_remote_repeated_hit](#group-81)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-args-cache-conf--cache.joint_remote_repeated_hit](#group-83)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-args--cache.joint_remote_repeated_hit](#group-85)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-conf--cache.joint_remote_repeated_hit](#group-87)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-conf-cache-mixed--cache.joint_remote_repeated_hit](#group-89)<br>[cache/startup-compatibility.yaml/startup-compatibility--single.startup.client-mixed-cache-conf--cache.joint_remote_repeated_hit](#group-91) |
| `cache.joint_remote_truncate_refresh` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.fill-on-write--cache.joint_remote_truncate_refresh](#group-17)<br>[cache/member-lifecycle.yaml/integration--joint-fill--cache.joint_remote_truncate_refresh](#group-52) |
| `cache.joint_remote_writeback_flush` | 已选择 | [cache/fill-policy.yaml/integration--single.isolated-remote.writeback--cache.joint_remote_writeback_flush](#group-18) |
| `cache.joint_remote_writeback_flushed_restart` | 已选择 | [recovery/cache-restart.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_flushed_restart](#group-333) |
| `cache.joint_remote_writeback_pending_restart` | 已选择 | [recovery/cache-restart.yaml/writeback-recovery--single.isolated-remote.writeback--cache.joint_remote_writeback_pending_restart](#group-334) |
| `cache.layered_path_isolation` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.layered-cache](#group-31) |
| `cache.layered_peer_handoff` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.layered-cache](#group-31) |
| `cache.layered_read` | 已选择 | [cache/layered.yaml/cache-layered-read--single.layered-cache](#group-40)<br>[consistency/visibility.yaml/regression--single.layered-cache](#group-198) |
| `cache.local_disk_read` | 已选择 | [cache/local-hit.yaml/local-read--single.local-read.stage-on](#group-41)<br>[cache/member-lifecycle.yaml/integration--local-disk-cache-cto](#group-54)<br>[cache/read-path.yaml/cache-read-path--single.local-read.stage-on](#group-69) |
| `cache.local_disk_writeback_read` | 已选择 | [cache/member-lifecycle.yaml/integration--local-disk-cache-writeback](#group-55)<br>[cache/read-path.yaml/cache-read-path--single.local-writeback.all-suffixes](#group-74) |
| `cache.local_hot_append` | 已选择 | [cache/local-invalidation.yaml/cache-local-invalidation--single.local-read.stage-on](#group-42) |
| `cache.local_hot_overwrite` | 已选择 | [cache/local-invalidation.yaml/cache-local-invalidation--single.local-read.stage-on](#group-42) |
| `cache.local_hot_rename_recreate` | 已选择 | [cache/local-invalidation.yaml/cache-local-invalidation--single.local-read.stage-on](#group-42) |
| `cache.local_hot_truncate` | 已选择 | [cache/local-invalidation.yaml/cache-local-invalidation--single.local-read.stage-on](#group-42) |
| `cache.local_hot_unlink_recreate` | 已选择 | [cache/local-invalidation.yaml/cache-local-invalidation--single.local-read.stage-on](#group-42) |
| `cache.local_stage_remote_fill_false_cto_read` | 已选择 | [cache/fill-policy.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-read--cache.local_stage_remote_fill_false_cto_read](#group-24)<br>[cache/member-lifecycle.yaml/integration--local-stage-remote-fill-false-cto--cache.local_stage_remote_fill_false_cto_read](#group-56)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-read](#group-70) |
| `cache.local_stage_remote_fill_false_writeback_read` | 已选择 | [cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-off](#group-72) |
| `cache.local_stage_remote_fill_true_cto_read` | 已选择 | [cache/fill-policy.yaml/isolated-clients--single.local-stage-isolated-remote.fill-on-write--cache.local_stage_remote_fill_true_cto_read](#group-25)<br>[cache/member-lifecycle.yaml/integration--local-stage-remote-fill-true-cto--cache.local_stage_remote_fill_true_cto_read](#group-57)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-write](#group-71) |
| `cache.local_stage_remote_fill_true_writeback_read` | 已选择 | [cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-on](#group-73) |
| `cache.member_outage_overwrite_visibility` | 已选择 | [cache/fallback.yaml/fault--dual.isolated-remote.fill-on-write--cache.member_outage_overwrite_visibility](#group-7) |
| `cache.member_outage_read` | 已选择 | [cache/fallback.yaml/fault--single.isolated-remote.fill-on-write--cache.member_outage_read](#group-8) |
| `cache.no_cache_read` | 已选择 | [cache/member-lifecycle.yaml/integration--no-cache](#group-58)<br>[cache/member-lifecycle.yaml/smoke--no-cache](#group-64)<br>[cache/read-path.yaml/cache-read-path--single.no-cache.stage-on](#group-75) |
| `cache.refresh_layered_cycles` | 已选择 | [cache/invalidation.yaml/cache-refresh--dual.layered-cache](#group-31)<br>[consistency/visibility.yaml/regression--dual.layered-cache](#group-196) |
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
| `cache.remote_read` | 已选择 | [cache/fill-policy.yaml/isolated-clients--single.isolated-remote.fill-on-write--cache.remote_read](#group-23)<br>[cache/member-lifecycle.yaml/integration--remote-reader--cache.remote_read](#group-60)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-write](#group-77) |
| `cache.remote_read_fill_false` | 已选择 | [cache/fill-policy.yaml/isolated-clients--single.isolated-remote.fill-on-read--cache.remote_read_fill_false](#group-22)<br>[cache/member-lifecycle.yaml/integration--remote-only-fill-false-cto--cache.remote_read_fill_false](#group-59)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-read](#group-76) |
| `cache.remote_writeback_read` | 已选择 | [cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-off](#group-78)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-on](#group-79) |
| `cache.writeback_hot_mutation` | 已选择 | [cache/local-invalidation.yaml/cache-local-invalidation--single.local-writeback.all-suffixes](#group-43) |
| `cache.writeback_suffix` | 已选择 | [cache/local-invalidation.yaml/cache-local-invalidation--single.local-writeback.selected-suffixes](#group-44) |
| `cache_node.capacity_ratio_configuration` | 已选择 | [cache/capacity.yaml/integration--capacity](#group-2) |
| `cache_node.free_space_threshold_10pct` | 已选择 | [cache/capacity.yaml/privileged-integration--threshold-10pct](#group-4) |
| `cache_node.free_space_threshold_5pct` | 已选择 | [cache/capacity.yaml/privileged-integration--threshold-5pct](#group-5) |
| `cache_node.member_delete` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-45)<br>[cache/member.yaml/integration--members](#group-65) |
| `cache_node.member_leave` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-45)<br>[cache/member.yaml/integration--members](#group-65) |
| `cache_node.member_list` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-45)<br>[cache/member.yaml/integration--members](#group-65)<br>[cache/node-startup.yaml/node-startup--members-startup-dingo-args](#group-66)<br>[cache/node-startup.yaml/node-startup--members-startup-dingo-conf](#group-67)<br>[cache/node-startup.yaml/node-startup--members-startup-dingo-mixed](#group-68)<br>[cache/startup-recovery.yaml/startup-recovery--members-startup-heterogeneous](#group-93) |
| `cache_node.member_unlock` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-45)<br>[cache/member.yaml/integration--members](#group-65) |
| `cache_node.member_weight` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-45)<br>[cache/member.yaml/integration--members](#group-65) |
| `cache_node.multi_cache_dirs_initialization` | 已选择 | [cache/capacity.yaml/integration--directories](#group-3) |
| `cache_node.multi_dir_independent_status` | 已选择 | [cache/capacity.yaml/integration--directories](#group-3) |
| `cache_node.multi_dir_size_ratio_initialization` | 已选择 | [cache/capacity.yaml/integration--capacity](#group-2) |
| `cache_node.sigkill_restart` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-45)<br>[cache/member.yaml/integration--members](#group-65)<br>[cache/startup-recovery.yaml/startup-recovery--members-startup-dingo-args](#group-92) |
| `cache_node.sigterm_restart` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-45)<br>[cache/member.yaml/integration--members](#group-65)<br>[cache/startup-recovery.yaml/startup-recovery--members-startup-dingo-args](#group-92) |
| `cache_node.start_args` | 已选择 | [cache/node-startup.yaml/node-startup--members-startup-dingo-args](#group-66) |
| `cache_node.start_conf` | 已选择 | [cache/member-lifecycle.yaml/integration--cache-members](#group-45)<br>[cache/member.yaml/integration--members](#group-65)<br>[cache/node-startup.yaml/node-startup--members-startup-dingo-conf](#group-67) |
| `cache_node.start_mixed` | 已选择 | [cache/node-startup.yaml/node-startup--members-startup-dingo-mixed](#group-68) |
| `data.alias_append_after_cut` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-240) |
| `data.alias_patch_refresh` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.append_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/links--dual.no-cache.stage-off](#group-115)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/namespace.yaml/smoke-io--dual.no-cache.stage-on](#group-154)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-267)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-268)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-269)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-270)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-271)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.chunk_boundary_partial_overwrite` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[data/integrity.yaml/integrity--dual.no-cache.stage-on](#group-257) |
| `data.chunk_cache_matrix` | 已选择 | [consistency/cache-expiry.yaml/cache-expiry--triple.same-host-local-read.stage-off](#group-95)<br>[consistency/visibility.yaml/cache-consistency--triple.local-read.stage-off](#group-177)<br>[consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix](#group-180) |
| `data.chunk_cut_regrow` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-240) |
| `data.chunk_remote_first` | 已选择 | [data/boundary-io.yaml/boundary-io--triple.shared-remote.fill-on-write](#group-214) |
| `data.close_only_crash_diagnostic` | 已选择 | [recovery/crash-diagnostics.yaml/diagnostics--dual.local-read.stage-off--data.close_only_crash_diagnostic](#group-340)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.local-writeback.default-suffix--data.close_only_crash_diagnostic](#group-342)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.no-cache.stage-on--data.close_only_crash_diagnostic](#group-344)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.shared-remote.fill-on-write--data.close_only_crash_diagnostic](#group-346) |
| `data.close_to_open_append_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-101)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-102)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-103)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-104)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-105)<br>[consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.cached](#group-109)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.direct](#group-110)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.cached](#group-111)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.direct](#group-112)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.close_to_open_chunk_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-101)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-102)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-103)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-104)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-105)<br>[consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.cached](#group-109)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.direct](#group-110)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.cached](#group-111)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.direct](#group-112)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.close_to_open_extend_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-101)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-102)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-103)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-104)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-105)<br>[consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.cached](#group-109)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.direct](#group-110)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.cached](#group-111)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.direct](#group-112)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.close_to_open_overwrite_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-101)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-102)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-103)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-104)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-105)<br>[consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.cached](#group-109)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.direct](#group-110)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.cached](#group-111)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.direct](#group-112)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.close_to_open_shrink_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-101)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-102)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-103)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-104)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-105)<br>[consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.cached](#group-109)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.direct](#group-110)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.cached](#group-111)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.direct](#group-112)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.close_to_open_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-101)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-102)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-103)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-104)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-105)<br>[consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.cached](#group-109)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.direct](#group-110)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.cached](#group-111)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.direct](#group-112)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-117)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-170)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[consistency/visibility.yaml/cache-smoke--dual.local-read.stage-off](#group-186)<br>[consistency/visibility.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-187)<br>[consistency/visibility.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-188)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-293) |
| `data.deep_tree_move` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.disjoint_pwrite` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-170)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-267)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-268)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-269)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-270)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-271)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.empty_peer_rewrite` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.fdatasync_open_crash_recovery` | 已选择 | [recovery/client-crash.yaml/fault--dual.no-cache.stage-off--data.fdatasync_open_crash_recovery](#group-337) |
| `data.fdatasync_replace` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-240)<br>[data/read-write.yaml/cache-file-io--triple.layered-cache](#group-272)<br>[data/read-write.yaml/cache-file-io--triple.local-read.stage-off](#group-273)<br>[data/read-write.yaml/cache-file-io--triple.local-writeback.all-suffixes](#group-274)<br>[data/read-write.yaml/cache-file-io--triple.no-cache.stage-off](#group-275)<br>[data/read-write.yaml/cache-file-io--triple.shared-remote.fill-on-write](#group-276) |
| `data.fsync_crash_recovery` | 已选择 | [recovery/client-crash.yaml/fault--dual.local-read.stage-off--data.fsync_crash_recovery](#group-335)<br>[recovery/client-crash.yaml/fault--dual.local-writeback.default-suffix--data.fsync_crash_recovery](#group-336)<br>[recovery/client-crash.yaml/fault--dual.no-cache.stage-on--data.fsync_crash_recovery](#group-338)<br>[recovery/client-crash.yaml/fault--dual.shared-remote.fill-on-write--data.fsync_crash_recovery](#group-339) |
| `data.fsync_open_sample` | 已选择 | [consistency/publication-reads.yaml/publication-reads--dual.local-writeback.all-suffixes--data.fsync_open_sample](#group-156)<br>[consistency/publication-reads.yaml/publication-reads--dual.no-cache.stage-off--data.fsync_open_sample](#group-157) |
| `data.fsync_two_readers` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.fsync_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-117)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/namespace.yaml/smoke--dual.no-cache.stage-on](#group-153)<br>[consistency/namespace.yaml/smoke-io--dual.no-cache.stage-on](#group-154)<br>[consistency/visibility.yaml/cache-baseline--dual.local-writeback.all-suffixes](#group-167)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[consistency/visibility.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-187)<br>[consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-190)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-191)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-192)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-193)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-194)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-293) |
| `data.generation_first_open` | 已选择 | [consistency/visibility.yaml/cache-consistency--triple.layered-cache--data.generation_first_open](#group-175)<br>[consistency/visibility.yaml/cache-consistency--triple.local-read.stage-off--data.generation_first_open](#group-178)<br>[consistency/visibility.yaml/cache-consistency--triple.local-writeback.all-suffixes--data.generation_first_open](#group-179)<br>[consistency/visibility.yaml/cache-consistency--triple.no-cache.stage-off--data.generation_first_open](#group-184)<br>[consistency/visibility.yaml/cache-consistency--triple.shared-remote.fill-on-write--data.generation_first_open](#group-185) |
| `data.generation_invalidation_matrix` | 已选择 | [consistency/visibility.yaml/cache-consistency--triple.layered-cache--data.generation_invalidation_matrix](#group-176)<br>[consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix--data.generation_invalidation_matrix](#group-182) |
| `data.hardlink_inode_coherence` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/links--dual.no-cache.stage-off](#group-115)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-298) |
| `data.hardlink_open_fd_lifecycle` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `data.held_alias_rename` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-240) |
| `data.held_reopen_first` | 已选择 | [consistency/publication-reads.yaml/publication-reads--dual.local-read.stage-off--data.held_reopen_first](#group-155)<br>[consistency/publication-reads.yaml/publication-reads--dual.no-cache.stage-off--data.held_reopen_first](#group-158)<br>[consistency/publication-reads.yaml/publication-reads--dual.shared-remote.fill-on-write--data.held_reopen_first](#group-159) |
| `data.hot_replace` | 已选择 | [consistency/publication.yaml/joint-publication--dual.local-writeback.all-suffixes](#group-163) |
| `data.hot_replace_held` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.local-writeback.all-suffixes](#group-97)<br>[consistency/publication.yaml/joint-publication--dual.local-writeback.all-suffixes](#group-163) |
| `data.linked_name_reuse` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.manifest_first_read` | 已选择 | [consistency/client-p0.yaml/client-p0--triple.no-cache.stage-off](#group-100)<br>[filesystem/publication.yaml/integration--triple.no-cache.stage-off](#group-321) |
| `data.mixed_seam_swap` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.mixed_tail_handoff` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-240) |
| `data.multi_reader_visibility` | 已选择 | [consistency/convergence.yaml/integration--three-clients](#group-107)<br>[consistency/multi-reader.yaml/multi-reader--triple.no-cache.stage-off](#group-148) |
| `data.negative_alias_publish` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-240) |
| `data.open_unsynced_crash_diagnostic` | 已选择 | [recovery/crash-diagnostics.yaml/diagnostics--dual.local-read.stage-off--data.open_unsynced_crash_diagnostic](#group-341)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.local-writeback.default-suffix--data.open_unsynced_crash_diagnostic](#group-343)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.no-cache.stage-on--data.open_unsynced_crash_diagnostic](#group-345)<br>[recovery/crash-diagnostics.yaml/diagnostics--dual.shared-remote.fill-on-write--data.open_unsynced_crash_diagnostic](#group-347) |
| `data.overlap_ranges` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.overlap_serial` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-165) |
| `data.overwrite` | 已选择 | [cache/read-path.yaml/cache-read-path--single.local-read.stage-on](#group-69)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-read](#group-70)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-write](#group-71)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-off](#group-72)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-on](#group-73)<br>[cache/read-path.yaml/cache-read-path--single.local-writeback.all-suffixes](#group-74)<br>[cache/read-path.yaml/cache-read-path--single.no-cache.stage-on](#group-75)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-read](#group-76)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-write](#group-77)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-off](#group-78)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-on](#group-79)<br>[data/overwrite.yaml/smoke--single.no-cache.stage-off](#group-259)<br>[filesystem/existing-mounts.yaml/integration--single-client](#group-292)<br>[filesystem/existing-mounts.yaml/smoke--single-client](#group-294)<br>[management/client-startup-binary.yaml/client-startup-binary--single.startup.binary-args](#group-322)<br>[management/client-startup-binary.yaml/client-startup-binary--single.startup.binary-conf](#group-323)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-args](#group-324)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-conf](#group-325)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-mixed](#group-326) |
| `data.overwrite_read_race` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.overwrite_reopen_visibility` | 已选择 | [consistency/close-to-open.yaml/close-to-open--dual.layered-cache](#group-101)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-read.stage-off](#group-102)<br>[consistency/close-to-open.yaml/close-to-open--dual.local-writeback.default-suffix](#group-103)<br>[consistency/close-to-open.yaml/close-to-open--dual.no-cache.stage-on](#group-104)<br>[consistency/close-to-open.yaml/close-to-open--dual.shared-remote.fill-on-write](#group-105)<br>[consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.cached](#group-109)<br>[consistency/cto-matrix.yaml/cto-matrix--dual.cto.direct](#group-110)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.cached](#group-111)<br>[consistency/cto-matrix.yaml/cto-matrix--single.cto.direct](#group-112)<br>[consistency/visibility.yaml/reopen-and-manifest--dual.no-cache.stage-off](#group-199)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-off](#group-200)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-298) |
| `data.overwrite_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-117)<br>[consistency/visibility.yaml/cache-baseline--dual.local-read.stage-on](#group-166)<br>[consistency/visibility.yaml/cache-baseline--dual.no-cache.stage-on](#group-168)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-170)<br>[consistency/visibility.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-174)<br>[consistency/visibility.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-189)<br>[consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-190)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-191)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-192)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-193)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-194)<br>[consistency/visibility.yaml/cross-client-visibility--dual.writer-no-cache.reader-shared-remote](#group-195)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-293) |
| `data.pwrite_history` | 已选择 | [consistency/client-p0.yaml/client-p0--triple.no-cache.stage-off](#group-100)<br>[consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-165) |
| `data.random_overwrite_drained` | 已选择 | [data/random-mutation.yaml/random-mutation--dual.local-writeback.all-suffixes--data.random_overwrite_drained](#group-261) |
| `data.random_overwrite_remount` | 已选择 | [data/random-mutation.yaml/random-mutation--dual.local-writeback.all-suffixes--data.random_overwrite_remount](#group-262)<br>[data/random-mutation.yaml/random-mutation--dual.no-cache.stage-off--data.random_overwrite_remount](#group-264) |
| `data.recreate_dual_write` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.recreate_held_updates` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.regrow_cycles` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.remote_cache_overwrite_visibility` | 已选择 | [cache/fill-policy.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_cache_overwrite_visibility](#group-19)<br>[cache/member-lifecycle.yaml/integration--remote-writer-reader--data.remote_cache_overwrite_visibility](#group-61)<br>[consistency/visibility.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-174)<br>[consistency/visibility.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-189) |
| `data.remote_shared_cache_overwrite_visibility` | 已选择 | [cache/fill-policy.yaml/isolated-clients--dual.isolated-remote.cto--data.remote_shared_cache_overwrite_visibility](#group-20)<br>[cache/member-lifecycle.yaml/integration--remote-writer-reader--data.remote_shared_cache_overwrite_visibility](#group-62)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[consistency/visibility.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-188) |
| `data.remount_persistence` | 已选择 | [consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[recovery/remount.yaml/remount--dual.no-cache.stage-off](#group-348) |
| `data.rename_held_write` | 已选择 | [filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-313) |
| `data.rename_open_fd_persistence` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `data.reopen_quiet` | 已选择 | [filesystem/publication.yaml/integration--dual.local-read.stage-off--data.reopen_quiet](#group-310)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off--data.reopen_quiet](#group-314)<br>[filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write--data.reopen_quiet](#group-318) |
| `data.reopen_sample` | 已选择 | [filesystem/publication.yaml/integration--dual.local-read.stage-off--data.reopen_sample](#group-311)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off--data.reopen_sample](#group-315)<br>[filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write--data.reopen_sample](#group-319) |
| `data.replace_alias_race` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.replace_held_updates` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.replace_linked_pair` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.rotate_then_patch` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.same_page_writes` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.seam_handoff` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.seeded_boundary_patches` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.seeded_truncate_mix` | 已选择 | [data/random-mutation.yaml/random-mutation--dual.local-writeback.all-suffixes](#group-260)<br>[data/random-mutation.yaml/random-mutation--dual.no-cache.stage-off](#group-263) |
| `data.serial_strict_matrix` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-170)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.shrink_prefix_race` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.shrink_read_race` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.shrink_sparse_patch` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.size_boundary_transitions` | 已选择 | [data/boundary-io.yaml/boundary-io--dual.layered-cache](#group-209)<br>[data/boundary-io.yaml/boundary-io--dual.local-read.stage-off](#group-210)<br>[data/boundary-io.yaml/boundary-io--dual.local-writeback.all-suffixes](#group-211)<br>[data/boundary-io.yaml/boundary-io--dual.no-cache.stage-off](#group-212)<br>[data/boundary-io.yaml/boundary-io--dual.shared-remote.fill-on-write](#group-213) |
| `data.size_transition_matrix` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[consistency/visibility.yaml/cache-consistency--dual.no-cache.stage-off](#group-172)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.sliding_handoff` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.sparse_double_seam` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-240) |
| `data.sparse_seek_write` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/links--dual.no-cache.stage-off](#group-115)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-170)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[data/integrity.yaml/integrity--dual.no-cache.stage-on](#group-257)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-267)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-268)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-269)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-270)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-271)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.symlink_semantics` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/links--dual.no-cache.stage-off](#group-115)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `data.sync_rename_close` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.writeback-plain-layered](#group-240) |
| `data.truncate_append_continuous_visibility` | 已选择 | [consistency/concurrent.yaml/continuous--dual.no-cache.stage-off](#group-106)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.truncate_append_handoff` | 已选择 | [data/boundary-io.yaml/boundary-io--dual.cto.direct](#group-208)<br>[data/boundary-io.yaml/boundary-io--dual.local-read.stage-off](#group-210)<br>[data/boundary-io.yaml/boundary-io--dual.local-writeback.all-suffixes](#group-211)<br>[data/boundary-io.yaml/boundary-io--dual.no-cache.stage-off](#group-212)<br>[data/boundary-io.yaml/boundary-io--dual.shared-remote.fill-on-write](#group-213) |
| `data.truncate_append_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.truncate_extend_zero_fill` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/cache-baseline--dual.local-writeback.all-suffixes](#group-167)<br>[data/integrity.yaml/integrity--dual.no-cache.stage-on](#group-257)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-267)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-268)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-269)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-270)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-271)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.truncate_open_fd_visibility` | 已选择 | [consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `data.truncate_patch_cycles` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `data.truncate_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-117)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/namespace.yaml/smoke-io--dual.no-cache.stage-on](#group-154)<br>[consistency/visibility.yaml/cache-baseline--dual.local-read.stage-on](#group-166)<br>[consistency/visibility.yaml/cache-baseline--dual.local-writeback.all-suffixes](#group-167)<br>[consistency/visibility.yaml/cache-baseline--dual.shared-remote.fill-on-write](#group-169)<br>[consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-190)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-191)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-192)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-193)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-194)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-293) |
| `data.two_writer_truncate_append` | 已选择 | [consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-attr-off--data.two_writer_truncate_append](#group-135)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-entry-off--data.two_writer_truncate_append](#group-136)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-off--data.two_writer_truncate_append](#group-137)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-readdir-off--data.two_writer_truncate_append](#group-138)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-fuse-vfs-off--data.two_writer_truncate_append](#group-139)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.client2-vfs-off--data.two_writer_truncate_append](#group-140)<br>[consistency/metadata.yaml/metadata-cache--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-141)<br>[consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix--data.two_writer_truncate_append](#group-183) |
| `data.unlink_open_fd` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.unlink_recreate_immediate` | 已选择 | [consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-190)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-191)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-192)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-193)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-194)<br>[filesystem/publication.yaml/integration--dual.local-read.stage-off](#group-309)<br>[filesystem/publication.yaml/integration--dual.local-writeback.all-suffixes](#group-312)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-313)<br>[filesystem/publication.yaml/integration--dual.shared-remote.fill-on-write](#group-317) |
| `data.unlink_recreate_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-117)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/cache-baseline--dual.local-read.stage-on](#group-166)<br>[consistency/visibility.yaml/cache-baseline--dual.local-writeback.all-suffixes](#group-167)<br>[consistency/visibility.yaml/cache-baseline--dual.shared-remote.fill-on-write](#group-169)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-170)<br>[consistency/visibility.yaml/cache-consistency--dual.writer-no-cache.reader-shared-remote](#group-174)<br>[consistency/visibility.yaml/cache-smoke--dual.local-read.stage-off](#group-186)<br>[consistency/visibility.yaml/cache-smoke--dual.writer-no-cache.reader-shared-remote](#group-189)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-293) |
| `data.write_during_read_consistency` | 已选择 | [consistency/cto-matrix.yaml/cto-baseline--dual.cto.direct](#group-108)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.off-attr-zero](#group-120)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.off-inode-zero](#group-121)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-off](#group-124)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-off](#group-200)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-298) |
| `data.writeback_close_history` | 已选择 | [consistency/publication-reads.yaml/publication-reads--triple.local-writeback.history--data.writeback_close_history](#group-160) |
| `data.writeback_recreate_inode` | 已选择 | [consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-181) |
| `data.writeback_remote_persistence` | 已选择 | [recovery/writeback.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-349)<br>[recovery/writeback.yaml/recovery--dual.local-writeback.all-suffixes--data.writeback_remote_persistence](#group-352) |
| `data.writeback_rename_held_fd` | 已选择 | [consistency/visibility.yaml/cache-consistency--triple.local-writeback.default-suffix--block-2](#group-181) |
| `data.writeback_rename_publish` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `data.writeback_restart_recovery` | 已选择 | [recovery/writeback.yaml/integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-350)<br>[recovery/writeback.yaml/recovery--dual.local-writeback.all-suffixes--data.writeback_restart_recovery](#group-353)<br>[recovery/writeback.yaml/recovery--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-354)<br>[recovery/writeback.yaml/writeback-limited--dual.local-writeback.writer-backlog--data.writeback_restart_recovery](#group-355) |
| `data.writeback_stale_stage_no_replay` | 已选择 | [recovery/writeback.yaml/integration--triple.local-writeback.all-suffixes--data.writeback_stale_stage_no_replay](#group-351)<br>[recovery/writeback.yaml/writeback-limited--triple.local-writeback.writer-rate-limited--data.writeback_stale_stage_no_replay](#group-356) |
| `data.writer_return` | 已选择 | [data/concurrent-io.yaml/data-transitions--triple.local-writeback.all-suffixes](#group-238)<br>[data/concurrent-io.yaml/data-transitions--triple.no-cache.stage-off](#group-239) |
| `dirstat.basic_delta_matrix` | 已选择 | [management/dirstat.yaml/accounting--dirstat-control](#group-327) |
| `dirstat.recursive_reconcile` | 已选择 | [management/dirstat.yaml/accounting--dirstat-control](#group-327) |
| `dirstat.rename_accounting` | 已选择 | [management/dirstat.yaml/accounting--dirstat-control](#group-327) |
| `fs.cross_parent_lifecycle` | 已选择 | [filesystem/permission.yaml/metadata-p0--single.no-cache.stage-off](#group-307) |
| `fs.directory_failure_integrity` | 已选择 | [filesystem/permission.yaml/metadata-p0--single.no-cache.stage-off](#group-307) |
| `fs.failed_operations_preserve_state` | 已选择 | [filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-320) |
| `fs.name_byte_boundary` | 已选择 | [filesystem/attribute.yaml/metadata-boundaries--single.no-cache.stage-off](#group-290) |
| `fs.open_offsets_eof` | 已选择 | [filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-320) |
| `fs.rename_nonempty_integrity` | 已选择 | [filesystem/namespace.yaml/namespace-integrity--single.no-cache.stage-off](#group-302) |
| `fs.smoke` | 已选择 | [cache/read-path.yaml/cache-read-path--single.local-read.stage-on](#group-69)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-read](#group-70)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.fill-on-write](#group-71)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-off](#group-72)<br>[cache/read-path.yaml/cache-read-path--single.local-stage-shared-remote.writeback-fill-on](#group-73)<br>[cache/read-path.yaml/cache-read-path--single.local-writeback.all-suffixes](#group-74)<br>[cache/read-path.yaml/cache-read-path--single.no-cache.stage-on](#group-75)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-read](#group-76)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.fill-on-write](#group-77)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-off](#group-78)<br>[cache/read-path.yaml/cache-read-path--single.shared-remote.writeback-fill-on](#group-79)<br>[data/overwrite.yaml/smoke--single.no-cache.stage-off](#group-259)<br>[filesystem/existing-mounts.yaml/integration--single-client](#group-292)<br>[filesystem/existing-mounts.yaml/smoke--single-client](#group-294)<br>[management/client-startup-binary.yaml/client-startup-binary--single.startup.binary-args](#group-322)<br>[management/client-startup-binary.yaml/client-startup-binary--single.startup.binary-conf](#group-323)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-args](#group-324)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-conf](#group-325)<br>[management/client-startup.yaml/client-startup--single.startup.dingo-mixed](#group-326) |
| `fs.symlink_failure_lifecycle` | 已选择 | [filesystem/attribute.yaml/metadata-boundaries--single.no-cache.stage-off](#group-290) |
| `io.block_size_integrity_matrix` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-267)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-268)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-269)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-270)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-271)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `io.direct_buffered` | 已选择 | [data/range-io.yaml/range-io--dual.no-cache.direct-buffered](#group-265) |
| `io.fallocate_extend` | 已选择 | [data/range-io.yaml/range-io--dual.no-cache.range-direct](#group-266) |
| `io.fallocate_keep_size` | 已选择 | [data/range-io.yaml/range-io--dual.no-cache.range-direct](#group-266) |
| `io.large_requests_single` | 已选择 | [data/request-size.yaml/large-requests--single.local-writeback.all-suffixes](#group-277)<br>[data/request-size.yaml/large-requests--single.no-cache.stage-off](#group-278)<br>[data/request-size.yaml/large-requests--single.shared-remote.fill-on-write](#group-279) |
| `io.large_requests_triple` | 已选择 | [data/request-size.yaml/large-requests--triple.local-writeback.all-suffixes](#group-280)<br>[data/request-size.yaml/large-requests--triple.no-cache.stage-off](#group-281)<br>[data/request-size.yaml/large-requests--triple.shared-remote.fill-on-write](#group-282) |
| `io.mixed_files_direct` | 已选择 | [data/client-io.yaml/client-io--triple.local-writeback.all-suffixes](#group-231)<br>[data/client-io.yaml/client-io--triple.no-cache.stage-off](#group-232)<br>[data/client-io.yaml/regression--triple.no-cache.stage-off](#group-237) |
| `io.mixed_partitions` | 已选择 | [data/client-io.yaml/client-io--triple.local-writeback.all-suffixes](#group-231)<br>[data/client-io.yaml/client-io--triple.no-cache.stage-off](#group-232) |
| `io.mmap_msync` | 已选择 | [data/mapped-io.yaml/mapped-io--dual.no-cache.mapped](#group-258) |
| `io.mmap_truncate` | 已选择 | [data/mapped-io.yaml/mapped-io--dual.no-cache.mapped](#group-258) |
| `io.parallel_files_single` | 已选择 | [data/file-patterns.yaml/file-patterns--single.local-read.stage-on](#group-247)<br>[data/file-patterns.yaml/file-patterns--single.local-writeback.all-suffixes](#group-248)<br>[data/file-patterns.yaml/file-patterns--single.no-cache.stage-off](#group-249)<br>[data/file-patterns.yaml/file-patterns--single.shared-remote.fill-on-write](#group-250) |
| `io.parallel_files_triple` | 已选择 | [data/file-patterns.yaml/file-patterns--triple.local-read.stage-off](#group-251)<br>[data/file-patterns.yaml/file-patterns--triple.local-writeback.all-suffixes](#group-252)<br>[data/file-patterns.yaml/file-patterns--triple.no-cache.stage-off](#group-253)<br>[data/file-patterns.yaml/file-patterns--triple.shared-remote.fill-on-write](#group-254) |
| `io.punch_hole` | 已选择 | [data/range-io.yaml/range-io--dual.no-cache.range-direct](#group-266) |
| `io.random_mixed` | 已选择 | [data/basic-io.yaml/basic-io--single.layered-cache](#group-203)<br>[data/basic-io.yaml/basic-io--single.local-read.stage-on](#group-204)<br>[data/basic-io.yaml/basic-io--single.local-writeback.all-suffixes](#group-205)<br>[data/basic-io.yaml/basic-io--single.no-cache.stage-off](#group-206)<br>[data/basic-io.yaml/basic-io--single.shared-remote.fill-on-write](#group-207)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-296)<br>[filesystem/file.yaml/regression--single.no-cache.stage-off](#group-299) |
| `io.random_reopen_cold` | 已选择 | [data/client-io.yaml/client-io--dual.layered-cache--io.random_reopen_cold](#group-215)<br>[data/client-io.yaml/client-io--dual.local-read.stage-off--io.random_reopen_cold](#group-218)<br>[data/client-io.yaml/client-io--dual.local-writeback.all-suffixes--io.random_reopen_cold](#group-221)<br>[data/client-io.yaml/client-io--dual.no-cache.stage-off--io.random_reopen_cold](#group-224)<br>[data/client-io.yaml/client-io--dual.shared-remote.fill-on-write--io.random_reopen_cold](#group-227)<br>[data/client-io.yaml/regression--dual.no-cache.stage-off--io.random_reopen_cold](#group-234) |
| `io.random_reopen_hot` | 已选择 | [data/client-io.yaml/client-io--dual.layered-cache--io.random_reopen_hot](#group-216)<br>[data/client-io.yaml/client-io--dual.local-read.stage-off--io.random_reopen_hot](#group-219)<br>[data/client-io.yaml/client-io--dual.local-writeback.all-suffixes--io.random_reopen_hot](#group-222)<br>[data/client-io.yaml/client-io--dual.no-cache.stage-off--io.random_reopen_hot](#group-225)<br>[data/client-io.yaml/client-io--dual.shared-remote.fill-on-write--io.random_reopen_hot](#group-228)<br>[data/client-io.yaml/regression--dual.no-cache.stage-off--io.random_reopen_hot](#group-235) |
| `io.random_reopen_quiet` | 已选择 | [data/client-io.yaml/client-io--dual.layered-cache--io.random_reopen_quiet](#group-217)<br>[data/client-io.yaml/client-io--dual.local-read.stage-off--io.random_reopen_quiet](#group-220)<br>[data/client-io.yaml/client-io--dual.local-writeback.all-suffixes--io.random_reopen_quiet](#group-223)<br>[data/client-io.yaml/client-io--dual.no-cache.stage-off--io.random_reopen_quiet](#group-226)<br>[data/client-io.yaml/client-io--dual.shared-remote.fill-on-write--io.random_reopen_quiet](#group-229)<br>[data/client-io.yaml/regression--dual.no-cache.stage-off--io.random_reopen_quiet](#group-236) |
| `io.random_sequential_pattern_matrix` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-267)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-268)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-269)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-270)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-271)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `io.random_write_peer_read` | 已选择 | [data/file-patterns.yaml/file-patterns--dual.layered-cache](#group-241)<br>[data/file-patterns.yaml/file-patterns--dual.local-read.stage-off](#group-242)<br>[data/file-patterns.yaml/file-patterns--dual.local-writeback.all-suffixes](#group-243)<br>[data/file-patterns.yaml/file-patterns--dual.no-cache.stage-off](#group-244)<br>[data/file-patterns.yaml/file-patterns--dual.shared-remote.fill-on-write](#group-245) |
| `io.random_write_random_read` | 已选择 | [data/basic-io.yaml/basic-io--single.local-read.stage-on](#group-204)<br>[data/basic-io.yaml/basic-io--single.local-writeback.all-suffixes](#group-205)<br>[data/basic-io.yaml/basic-io--single.no-cache.stage-off](#group-206)<br>[data/basic-io.yaml/basic-io--single.shared-remote.fill-on-write](#group-207)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-296)<br>[filesystem/file.yaml/regression--single.no-cache.stage-off](#group-299) |
| `io.random_write_sequential_read` | 已选择 | [data/file-patterns.yaml/file-patterns--single.layered-cache](#group-246)<br>[data/file-patterns.yaml/file-patterns--single.local-read.stage-on](#group-247)<br>[data/file-patterns.yaml/file-patterns--single.local-writeback.all-suffixes](#group-248)<br>[data/file-patterns.yaml/file-patterns--single.no-cache.stage-off](#group-249)<br>[data/file-patterns.yaml/file-patterns--single.shared-remote.fill-on-write](#group-250)<br>[data/file-patterns.yaml/regression--single.no-cache.stage-off](#group-255) |
| `io.request_sizes_single` | 已选择 | [data/request-size.yaml/request-size--single.local-writeback.all-suffixes](#group-283)<br>[data/request-size.yaml/request-size--single.no-cache.stage-off](#group-284)<br>[data/request-size.yaml/request-size--single.shared-remote.fill-on-write](#group-285) |
| `io.request_sizes_triple` | 已选择 | [data/request-size.yaml/request-size--triple.local-writeback.all-suffixes](#group-286)<br>[data/request-size.yaml/request-size--triple.no-cache.stage-off](#group-287)<br>[data/request-size.yaml/request-size--triple.shared-remote.fill-on-write](#group-288) |
| `io.rotate_direct` | 已选择 | [data/client-io.yaml/client-io--triple.local-read.stage-off](#group-230)<br>[data/client-io.yaml/client-io--triple.local-writeback.all-suffixes](#group-231)<br>[data/client-io.yaml/client-io--triple.no-cache.stage-off](#group-232)<br>[data/client-io.yaml/client-io--triple.shared-remote.fill-on-write](#group-233) |
| `io.sequential_mixed` | 已选择 | [data/basic-io.yaml/basic-io--single.local-read.stage-on](#group-204)<br>[data/basic-io.yaml/basic-io--single.local-writeback.all-suffixes](#group-205)<br>[data/basic-io.yaml/basic-io--single.no-cache.stage-off](#group-206)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-296)<br>[filesystem/file.yaml/regression--single.no-cache.stage-off](#group-299) |
| `io.sequential_write_random_read` | 已选择 | [data/basic-io.yaml/basic-io--single.local-read.stage-on](#group-204)<br>[data/basic-io.yaml/basic-io--single.local-writeback.all-suffixes](#group-205)<br>[data/basic-io.yaml/basic-io--single.no-cache.stage-off](#group-206)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-296)<br>[filesystem/file.yaml/regression--single.no-cache.stage-off](#group-299) |
| `io.zero_range` | 已选择 | [data/range-io.yaml/range-io--dual.no-cache.range-direct](#group-266) |
| `io.zero_range_keep_size` | 已选择 | [data/range-io.yaml/range-io--dual.no-cache.range-direct](#group-266) |
| `meta.batch_namespace_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-dentry-zero](#group-122)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-entry-zero](#group-123)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-on](#group-125)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.cross_parent_replace_read` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-304) |
| `meta.cross_parent_reuse` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-304) |
| `meta.cross_parent_subtree` | 已选择 | [filesystem/file.yaml/regression--triple.no-cache.stage-off](#group-300)<br>[filesystem/namespace.yaml/namespace-integrity--triple.no-cache.stage-off](#group-303) |
| `meta.deep_path_functionality` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.directory_publish_cold` | 已选择 | [filesystem/publication.yaml/integration--triple.no-cache.stage-off](#group-321) |
| `meta.directory_publish_participant` | 已选择 | [filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-313)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-316) |
| `meta.directory_tree_rename_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-dentry-zero](#group-122)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-entry-zero](#group-123)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-on](#group-125)<br>[consistency/metadata.yaml/diagnostics--dual.shared-remote.fill-dentry-zero](#group-126)<br>[consistency/metadata.yaml/diagnostics--dual.shared-remote.fill-entry-zero](#group-127)<br>[consistency/metadata.yaml/diagnostics--dual.shared-remote.fill-on-write](#group-128)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[consistency/visibility.yaml/regression--dual.shared-remote.fill-on-write](#group-197)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-on](#group-201)<br>[consistency/visibility.yaml/visibility--dual.shared-remote.fill-on-write](#group-202)<br>[data/read-write.yaml/cache-file-io--dual.layered-cache](#group-267)<br>[data/read-write.yaml/cache-file-io--dual.local-read.stage-off](#group-268)<br>[data/read-write.yaml/cache-file-io--dual.local-writeback.all-suffixes](#group-269)<br>[data/read-write.yaml/cache-file-io--dual.no-cache.stage-on](#group-270)<br>[data/read-write.yaml/cache-file-io--dual.shared-remote.fill-on-write](#group-271)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.exclusive_create_race` | 已选择 | [filesystem/namespace.yaml/namespace-races--triple.no-cache.stage-off](#group-305) |
| `meta.file_directory_race` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-304) |
| `meta.mkdir_race` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-304) |
| `meta.negative_dentry_create_publish` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/metadata--dual.no-cache.stage-off](#group-116)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.default-suffix](#group-142)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-143)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-144)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-145)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-146)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-147)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.negative_dentry_rename_publish` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.default-suffix](#group-142)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-143)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-144)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-145)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-146)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-147)<br>[consistency/namespace.yaml/integration--dual.no-cache.reader-fuse-metadata-off](#group-149)<br>[consistency/namespace.yaml/integration--dual.no-cache.reader-vfs-dentry-off](#group-150)<br>[consistency/namespace.yaml/integration--dual.no-cache.reader-vfs-inode-attr-off](#group-151)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.parallel_create_unlink` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-304) |
| `meta.parallel_rename` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-304) |
| `meta.publish_add` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-165) |
| `meta.publish_delete` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-165) |
| `meta.publish_edit` | 已选择 | [consistency/client-p0.yaml/client-p0--triple.no-cache.stage-off](#group-100)<br>[consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-165) |
| `meta.publish_first` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-165) |
| `meta.publish_negative` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.no-cache.stage-off](#group-98)<br>[consistency/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-164) |
| `meta.publish_peer_changes` | 已选择 | [consistency/publication.yaml/joint-publication--triple.no-cache.stage-off](#group-165) |
| `meta.publish_positive` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.no-cache.stage-off](#group-98)<br>[consistency/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-164) |
| `meta.readdir_mutation` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-170)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.readdir_pagination_large_dir` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.remote_cache_rename_overwrite_atomicity` | 已选择 | [cache/fill-policy.yaml/isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity](#group-21)<br>[cache/member-lifecycle.yaml/integration--remote-writer-reader--meta.remote_cache_rename_overwrite_atomicity](#group-63)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[consistency/visibility.yaml/cache-smoke--dual.shared-remote.fill-on-write](#group-188) |
| `meta.remote_metadata_matrix` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/metadata-isolation.yaml/remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix](#group-119)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.fill-on-write](#group-129)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-fuse-dentry-off](#group-130)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-fuse-inode-off](#group-131)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-fuse-off](#group-132)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-fuse-vfs-off](#group-133)<br>[consistency/metadata.yaml/metadata-cache--dual.shared-remote.reader-vfs-off](#group-134)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.default-suffix](#group-142)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-attr-off](#group-143)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-entry-off](#group-144)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-fuse-readdir-off](#group-145)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-dentry-off](#group-146)<br>[consistency/metadata.yaml/metadata-single--dual.local-writeback.reader-vfs-inode-attr-off](#group-147)<br>[consistency/visibility.yaml/cache-consistency--dual.shared-remote.fill-on-write](#group-173)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.rename_overwrite_atomicity` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/metadata--dual.no-cache.stage-off](#group-116)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/cache-consistency--dual.local-read.stage-off](#group-170)<br>[consistency/visibility.yaml/cache-consistency--dual.local-writeback.default-suffix](#group-171)<br>[consistency/visibility.yaml/cache-smoke--dual.local-read.stage-off](#group-186)<br>[consistency/visibility.yaml/cache-smoke--dual.local-writeback.default-suffix](#group-187)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-on](#group-201)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.rename_overwrite_strict` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.no-cache.stage-off](#group-98)<br>[consistency/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-164) |
| `meta.rename_recreate_old_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-dentry-zero](#group-122)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.on-entry-zero](#group-123)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-on](#group-125)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-on](#group-201)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.rename_unlink_race` | 已选择 | [filesystem/namespace.yaml/namespace-races--triple.no-cache.stage-off](#group-305) |
| `meta.rename_visibility` | 已选择 | [consistency/cache-expiry.yaml/cache-expiry--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-94)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/quick--dual.no-cache.stage-off](#group-117)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[consistency/namespace.yaml/smoke--dual.no-cache.stage-on](#group-153)<br>[consistency/namespace.yaml/smoke-io--dual.no-cache.stage-on](#group-154)<br>[consistency/visibility.yaml/cross-client-visibility--dual.layered-cache](#group-190)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-read.stage-off](#group-191)<br>[consistency/visibility.yaml/cross-client-visibility--dual.local-writeback.all-suffixes](#group-192)<br>[consistency/visibility.yaml/cross-client-visibility--dual.no-cache.stage-on](#group-193)<br>[consistency/visibility.yaml/cross-client-visibility--dual.shared-remote.fill-on-write](#group-194)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/existing-mounts.yaml/quick--dual-client](#group-293) |
| `meta.replace_open_snapshot` | 已选择 | [filesystem/attribute.yaml/metadata-boundaries--dual.no-cache.stage-off](#group-289) |
| `meta.single_dir_create_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/namespace.yaml/integration--dual.no-cache.stage-on](#group-152)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291) |
| `meta.swap_layered` | 已选择 | [consistency/client-p0.yaml/client-p0--dual.layered-cache](#group-96)<br>[consistency/publication.yaml/joint-publication--dual.layered-cache](#group-161) |
| `meta.swap_local` | 已选择 | [consistency/publication.yaml/joint-publication--dual.local-read.stage-on](#group-162) |
| `meta.swap_plain` | 已选择 | [consistency/publication.yaml/joint-publication--dual.no-cache.stage-off](#group-164) |
| `meta.unlink_open_race` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-306) |
| `meta.warm_exclusive_create` | 已选择 | [filesystem/namespace.yaml/namespace-parallel--triple.no-cache.stage-off](#group-304) |
| `meta.warm_tree_replacement` | 已选择 | [filesystem/publication.yaml/integration--dual.layered-cache](#group-308)<br>[filesystem/publication.yaml/integration--dual.no-cache.stage-off](#group-313) |
| `metadata.access_revocation` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-306) |
| `metadata.alias_permission` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-306) |
| `metadata.creation_mask` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-306) |
| `metadata.cross_client_manifest_10k` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/visibility.yaml/reopen-and-manifest--dual.no-cache.stage-off](#group-199)<br>[data/integrity.yaml/integrity--dual.no-cache.stage-off](#group-256)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `metadata.ctime_cross_client` | 已选择 | [consistency/cache-expiry.yaml/cache-expiry--dual.no-cache.stage-off-reader-fuse-metadata-off](#group-94)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-297) |
| `metadata.denied_mutations` | 已选择 | [filesystem/namespace.yaml/namespace-integrity--dual.no-cache.stage-off](#group-301) |
| `metadata.directory_access_cycle` | 已选择 | [filesystem/attribute.yaml/metadata-boundaries--dual.no-cache.stage-off](#group-289) |
| `metadata.directory_attr_roundtrip` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-297) |
| `metadata.group_mask` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-306) |
| `metadata.mtime_cross_client` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-297) |
| `metadata.permission_change_visibility` | 已选择 | [consistency/convergence.yaml/integration--three-clients](#group-107)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-297) |
| `metadata.readdir_stat_manifest_consistency` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-297) |
| `metadata.rename_overwrite_identity` | 已选择 | [consistency/links-and-attributes.yaml/convergence--triple.no-cache.stage-off](#group-113)<br>[consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-297) |
| `metadata.replace_permission` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-306) |
| `metadata.rsync_directory_mtime` | 已选择 | [consistency/client-p0.yaml/client-p0--single.no-cache.stage-off](#group-99)<br>[filesystem/publication.yaml/integration--single.no-cache.stage-off](#group-320) |
| `metadata.rsync_incremental` | 已选择 | [application/tools.yaml/tools--dual.no-cache.stage-off](#group-1) |
| `metadata.rsync_small_file_dataset` | 已选择 | [application/tools.yaml/tools--dual.no-cache.stage-off](#group-1) |
| `metadata.setgid_directory` | 已选择 | [filesystem/permission.yaml/metadata-p0--dual.no-cache.stage-off](#group-306) |
| `metadata.tar_backup_restore` | 已选择 | [application/tools.yaml/tools--dual.no-cache.stage-off](#group-1)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.off-attr-zero](#group-120)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.off-inode-zero](#group-121)<br>[consistency/metadata.yaml/diagnostics--dual.no-cache.stage-off](#group-124)<br>[consistency/visibility.yaml/visibility--dual.no-cache.stage-off](#group-200)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-298) |
| `metadata.three_client_convergence` | 已选择 | [consistency/convergence.yaml/integration--three-clients](#group-107)<br>[consistency/links-and-attributes.yaml/convergence--triple.no-cache.stage-off](#group-113)<br>[consistency/links-and-attributes.yaml/three-client--triple.no-cache.stage-off](#group-118)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-297) |
| `metadata.unlink_recreate_identity` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--triple.no-cache.stage-off](#group-297) |
| `mount_subdir.bidirectional_visibility` | 已选择 | [management/subdir.yaml/integration--subdir-scope](#group-330) |
| `mount_subdir.nested_mapping` | 已选择 | [management/subdir.yaml/integration--subdir-nested](#group-329) |
| `mount_subdir.remount_persistence` | 已选择 | [management/subdir.yaml/integration--subdir-scope](#group-330) |
| `mount_subdir.rename_boundary_visibility` | 已选择 | [management/subdir.yaml/integration--subdir-nested](#group-329) |
| `quota.cross_directory_move_accounting` | 已选择 | [management/quota.yaml/integration--quota-control](#group-328) |
| `quota.fs_capacity_boundary` | 已选择 | [management/quota.yaml/integration--quota-control](#group-328) |
| `quota.fs_inode_boundary` | 已选择 | [management/quota.yaml/integration--quota-control](#group-328) |
| `quota.mutation_reclaim_matrix` | 已选择 | [management/quota.yaml/integration--quota-control](#group-328) |
| `quota.subdir_capacity_inode_matrix` | 已选择 | [management/quota.yaml/integration--quota-control](#group-328) |
| `trash.delete_restore_integrity` | 已选择 | [management/trash.yaml/integration--trash-control](#group-331) |
| `warmup.directory_filelist_matrix` | 已选择 | [management/warmup.yaml/integration--warmup-control](#group-332) |
| `xattr.cross_client_visibility` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[consistency/links-and-attributes.yaml/metadata--dual.no-cache.stage-off](#group-116)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295)<br>[filesystem/file.yaml/regression--dual.no-cache.stage-off](#group-298) |
| `xattr.cross_directory_move_preservation` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `xattr.hardlink_inode_sharing` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `xattr.large_value_boundary` | 已选择 | [filesystem/existing-mounts.yaml/integration--single-client](#group-292)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-296) |
| `xattr.lifecycle_matrix` | 已选择 | [filesystem/existing-mounts.yaml/integration--single-client](#group-292)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-296) |
| `xattr.namespace_mutation_matrix` | 已选择 | [filesystem/existing-mounts.yaml/integration--single-client](#group-292)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-296) |
| `xattr.rename_preservation` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `xattr.truncate_preservation` | 已选择 | [consistency/links-and-attributes.yaml/dual-regression--dual.no-cache.stage-off](#group-114)<br>[filesystem/existing-mounts.yaml/integration--cross-client](#group-291)<br>[filesystem/file.yaml/integration--dual.no-cache.stage-off](#group-295) |
| `xattr.unlink_recreate_isolation` | 已选择 | [filesystem/existing-mounts.yaml/integration--single-client](#group-292)<br>[filesystem/file.yaml/integration--single.no-cache.stage-off](#group-296) |
