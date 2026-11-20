# cluster40 组内并发审核

范围包含常规入口引用的三个 Managed 套件文件及文件中的专项 Group。表中从左到右按实际用例顺序列出。每条标为 RunAlone 的用例形成组内屏障。仅包含一条用例的 Group 无法从组内并发获益。

本轮批准 v1 的 `data.sparse_seek_write` 和 `data.unlink_open_fd`。稀疏写的写入、摘要、空洞和 EOF 检查均限定在实例文件。打开后删除用例的旧文件描述符由该实例的 reader helper 持有并关闭，删除和重新打开均限定在同一实例路径。两条用例的判定均使用本实例的内容与元数据。

共享指标观测、客户端生命周期、缓存生命周期分别以 SharedObservation、ClientLifecycle、CacheLifecycle 标记为独占。Unreviewed 也独占，表示仍需审核。分页大目录仍待审核。

## single-client-cache-modes

| Group | 常规入口 | Case 与策略 |
|---|---|---|
| `cache-mode-local-disk-cache-cto` | 是 | `cache.local_disk_read` · RunAlone / SharedObservation |
| `cache-mode-local-disk-cache-writeback` | 是 | `cache.local_disk_writeback_read` · RunAlone / SharedObservation |
| `cache-mode-local-stage-remote-fill-false-cto` | 是 | `cache.local_stage_remote_fill_false_cto_read` · RunAlone / SharedObservation |
| `cache-mode-local-stage-remote-fill-false-writeback` | 是 | `cache.local_stage_remote_fill_false_writeback_read` · RunAlone / SharedObservation |
| `cache-mode-local-stage-remote-fill-true-cto` | 是 | `cache.local_stage_remote_fill_true_cto_read` · RunAlone / SharedObservation |
| `cache-mode-local-stage-remote-fill-true-writeback` | 是 | `cache.local_stage_remote_fill_true_writeback_read` · RunAlone / SharedObservation |
| `cache-mode-no-cache` | 是 | `cache.no_cache_read` · RunAlone / SharedObservation |
| `cache-mode-remote-only-fill-false-cto` | 是 | `cache.remote_read_fill_false` · RunAlone / SharedObservation |
| `cache-mode-remote-only-fill-false-writeback` | 是 | `cache.remote_writeback_read` · RunAlone / SharedObservation |
| `cache-mode-remote-only-fill-true-cto` | 是 | `cache.remote_read` · RunAlone / SharedObservation |
| `cache-mode-remote-only-fill-true-writeback` | 是 | `cache.remote_writeback_read` · RunAlone / SharedObservation |

## cross-client-consistency

| Group | 常规入口 | Case 与策略 |
|---|---|---|
| `writer-reader-baseline-readdir-mutation` | 否 | `meta.readdir_mutation` · Parallel |
| `writer-reader-baseline-disjoint-pwrite` | 否 | `data.disjoint_pwrite` · Parallel |
| `writer-reader-baseline-sparse` | 否 | `data.sparse_seek_write` · Parallel |
| `writer-reader-baseline` | 是 | `meta.rename_visibility` · Parallel<br>`meta.negative_dentry_create_publish` · Parallel<br>`data.truncate_visibility` · Parallel<br>`data.truncate_extend_zero_fill` · Parallel<br>`data.fsync_visibility` · Parallel<br>`data.close_to_open_visibility` · Parallel<br>`meta.single_dir_create_visibility` · Parallel<br>`meta.deep_path_functionality` · Parallel<br>`data.unlink_recreate_visibility` · Parallel<br>`meta.rename_overwrite_atomicity` · Parallel<br>`meta.negative_dentry_rename_publish` · Parallel<br>`meta.rename_recreate_old_visibility` · Parallel<br>`meta.batch_namespace_visibility` · Parallel<br>`meta.directory_tree_rename_visibility` · Parallel<br>`data.append_visibility` · Parallel<br>`data.truncate_append_visibility` · Parallel |
| `writer-reader-baseline-chunk-boundary` | 否 | `data.chunk_boundary_partial_overwrite` · RunAlone / ClientLifecycle |
| `writer-reader-baseline-large-dir` | 否 | `meta.readdir_pagination_large_dir` · RunAlone / Unreviewed |
| `writer-reader-baseline-open-fd` | 否 | `data.unlink_open_fd` · Parallel |
| `writer-reader-baseline-remount` | 否 | `data.remount_persistence` · RunAlone / ClientLifecycle |
| `writer-reader-vfs-dentry-off` | 是 | `meta.negative_dentry_rename_publish` · Parallel |
| `writer-reader-vfs-inode-off` | 是 | `meta.negative_dentry_rename_publish` · Parallel |
| `writer-reader-fuse-off` | 是 | `meta.negative_dentry_rename_publish` · Parallel |

## cache-consistency

| Group | 常规入口 | Case 与策略 |
|---|---|---|
| `normal-writeback-chunk-boundary` | 否 | `data.chunk_cache_matrix` · RunAlone / Unreviewed |
| `normal-readcache-chunk-boundary` | 否 | `data.chunk_cache_matrix` · RunAlone / Unreviewed |
| `normal-writeback-generations` | 否 | `data.generation_invalidation_matrix` · RunAlone / ClientLifecycle |
| `normal-layered-generations` | 否 | `data.generation_invalidation_matrix` · RunAlone / ClientLifecycle |
| `normal-writeback-size-transitions` | 否 | `data.size_transition_matrix` · RunAlone / Unreviewed |
| `normal-no-cache-size-transitions` | 否 | `data.size_transition_matrix` · RunAlone / Unreviewed |
| `normal-writeback-serial-matrix` | 否 | `data.serial_strict_matrix` · RunAlone / Unreviewed |
| `normal-remote-serial-matrix` | 否 | `data.serial_strict_matrix` · RunAlone / Unreviewed |
| `normal-local-read-serial-matrix` | 否 | `data.serial_strict_matrix` · RunAlone / Unreviewed |
| `normal-writeback-fsync` | 否 | `data.fsync_visibility` · Parallel |
| `normal-remote-invalidation` | 否 | `data.remote_shared_cache_overwrite_visibility` · RunAlone / SharedObservation |
| `normal-remote-tree-rename` | 否 | `meta.directory_tree_rename_visibility` · Parallel |
| `normal-writeback-rename-replace` | 否 | `meta.rename_overwrite_atomicity` · Parallel |
| `normal-local-read-invalidation` | 否 | `data.overwrite_visibility` · Parallel |
| `normal-writeback-stale-stage` | 否 | `data.writeback_stale_stage_no_replay` · RunAlone / ClientLifecycle |
| `normal-writeback-rename-publish` | 否 | `data.writeback_rename_publish` · RunAlone / Unreviewed |
| `normal-writeback-rename-held-fd` | 否 | `data.writeback_rename_held_fd` · RunAlone / Unreviewed |
| `normal-writeback-recreate-inode` | 否 | `data.writeback_recreate_inode` · RunAlone / Unreviewed |
| `normal-writeback-two-writer` | 否 | `data.two_writer_truncate_append` · RunAlone / ClientLifecycle |
| `normal-remote-metadata-matrix` | 否 | `meta.remote_metadata_matrix` · RunAlone / Unreviewed |
| `writer-reader-p2-local-read` | 否 | `data.sparse_seek_write` · Parallel<br>`data.disjoint_pwrite` · Parallel<br>`meta.readdir_mutation` · Parallel |
| `writer-reader-p2-remote-shared` | 否 | `data.sparse_seek_write` · Parallel<br>`data.disjoint_pwrite` · Parallel<br>`meta.readdir_mutation` · Parallel |
| `writer-reader-p2-writeback` | 否 | `data.sparse_seek_write` · Parallel<br>`data.disjoint_pwrite` · Parallel<br>`meta.readdir_mutation` · Parallel |
| `writer-reader-local-read-on` | 是 | `data.unlink_recreate_visibility` · Parallel<br>`data.close_to_open_visibility` · Parallel<br>`meta.rename_overwrite_atomicity` · Parallel |
| `writer-reader-remote-reader` | 是 | `data.overwrite_visibility` · Parallel<br>`data.remote_cache_overwrite_visibility` · RunAlone / SharedObservation<br>`data.unlink_recreate_visibility` · Parallel |
| `writer-reader-remote-shared` | 是 | `data.remote_shared_cache_overwrite_visibility` · RunAlone / SharedObservation<br>`data.close_to_open_visibility` · Parallel<br>`meta.remote_cache_rename_overwrite_atomicity` · RunAlone / SharedObservation |
| `writer-reader-writeback` | 是 | `meta.rename_overwrite_atomicity` · Parallel<br>`data.fsync_visibility` · Parallel<br>`data.close_to_open_visibility` · Parallel |
| `writer-reader-writeback-restart-recovery` | 否 | `data.writeback_restart_recovery` · RunAlone / ClientLifecycle |
| `writer-reader-writeback-remote-persistence` | 否 | `data.writeback_remote_persistence` · RunAlone / ClientLifecycle |
## 现场对照

在 cluster40 使用同一 runner、同一无数据缓存 Profile、同一 seed 和同一个临时双用例 Group。两轮均固定 `group_jobs=1`。

| 指标 | jobs=1 | jobs=2 |
|---|---:|---:|
| 组内并发峰值 | 1 | 2 |
| Group 总耗时 | 55.55 秒 | 54.43 秒 |
| 稀疏写耗时 | 13.47 秒 | 13.48 秒 |
| 打开后删除排队 | 13.47 秒 | 小于 1 毫秒 |

两轮均通过，检查项及通过状态、验证字节数一致。两轮 Group 均关闭，报告无清理错误，环境最终为 ready。本次只验证一个双用例 Group。两条用例确实重叠，总墙钟仅下降约 2%。

[串行报告](../output/cluster40-case-concurrency-audit/jobs-1/a8b773414e6009e2c896c789c4adf760/report.json) · [并发报告](../output/cluster40-case-concurrency-audit/jobs-2/95d45ccd7f730212d8c8e932cb662bd8/report.json)


## 多读端并发补验

`data.multi_reader_visibility` v1 获准组内并发。每次执行为 writer 和两个 reader 分别启动 helper，实例目录由 writer 持有，两个 reader 加入同一实例。用例只读写实例文件。收尾依次关闭两个 reader 和 writer，失败时保留对应实例数据。用例没有调用客户端生命周期操作。

现场验证使用临时三客户端 Group，将该用例与已获准并发的 `data.overwrite_visibility` 配对，共享前两个客户端。两轮均通过，两个读端的内容摘要、检查项、验证字节数相同，Group 均关闭且没有清理错误。并发峰值从 1 达到 2，Group 耗时从 62.82 秒降至 44.80 秒，约下降 29%。这组数据来自一轮配对。常规套件当前没有使用这组组合。

[串行报告](../output/cluster40-multi-reader-concurrency/jobs-1/5a5073e9978c67f0be7db4c137d1402a/report.json) · [并发报告](../output/cluster40-multi-reader-concurrency/jobs-2/47c6c99be313048f2dfe2bd99aa357d1/report.json)


## 双端定位写与并发目录修改补验

`data.disjoint_pwrite` 和 `meta.readdir_mutation` v1 获准组内并发。定位写的两个 helper 只写当前实例文件的交错区块。目录修改和分页扫描使用当前实例的目录，停掉扫描并等待其结束后再做最终清单和内容校验。两条用例均以自身的文件内容及元数据判定。

cluster40 的无数据缓存双用例 Group 在串行和并行两轮均通过。两轮 helper 事件均记录每端四次定位写，并发目录扫描断言及最终清单断言均通过。并发峰值从 1 升到 2，Group 耗时从 95.34 秒降到 67.39 秒，约下降 29%。报告均无清理错误。这是一轮配对的结果。

[串行报告](../output/cluster40-pwrite-readdir-concurrency/jobs-1/53787c89ca0701781c7521dfb35a9ffd/report.json) · [并发报告](../output/cluster40-pwrite-readdir-concurrency/jobs-2/597fbd53651b4ca724ecc7a9865ecbb7/report.json)

使用正式 `writer-reader-p2-local-read` Group 的配置在工作区内生成运行副本并重定向报告目录，稀疏写、双端定位写和目录修改三条均通过。并发峰值为 2，Group 顺利关闭且无清理错误。共享远程缓存和 writeback 组合仍待现场并发配对验证。

[本地读缓存 P2 报告](../output/cluster40-pwrite-readdir-concurrency/p2-local-read/eea8bc983f9836675e2960f052dce2f1/report.json)
