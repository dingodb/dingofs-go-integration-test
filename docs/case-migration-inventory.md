# v2 用例迁移清单

仓库内全部 192 个用例均由 v2 YAML 展开并执行。表中列出当前的步骤顺序、必检数和注册的客户端或资源要求。每个用例均按步骤记录动作和检查结果；同一次读回的长度、内容等检查可以共享一个步骤。运行环境与通过状态以各次运行报告为准。

| 用例 | 步骤顺序 | 必检数 | 客户端与资源要求 |
|---|---|---:|---|
| [cache.joint_remote_delete_recreate](../internal/cases/definitions/cache/joint_remote_delete_recreate.yaml) | ownership → write → initial-read → delete-old → recreate → read → hit-1 → cleanup | 13 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_direct_read](../internal/cases/definitions/cache/joint_remote_direct_read.yaml) | ownership → write → initial-read → read → cleanup | 9 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_fill_write_read](../internal/cases/definitions/cache/joint_remote_fill_write_read.yaml) | ownership → write → initial-read → read → cleanup | 9 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_lazy_fill_read](../internal/cases/definitions/cache/joint_remote_lazy_fill_read.yaml) | ownership → write → initial-read → read → cleanup | 9 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_node_read](../internal/cases/definitions/cache/joint_remote_node_read.yaml) | ownership → write → cold → warm → cleanup | 11 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_overwrite_refresh](../internal/cases/definitions/cache/joint_remote_overwrite_refresh.yaml) | ownership → write → initial-read → overwrite → read → hit-1 → cleanup | 12 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_remount_persistence](../internal/cases/definitions/cache/joint_remote_remount_persistence.yaml) | ownership → write → initial-read → remount → read → cleanup | 10 | single, cache.observe, cache.member.observe, cache.member.control, client.remount, member1 |
| [cache.joint_remote_rename_visibility](../internal/cases/definitions/cache/joint_remote_rename_visibility.yaml) | ownership → write → initial-read → rename → read → hit-1 → cleanup | 12 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_repeated_hit](../internal/cases/definitions/cache/joint_remote_repeated_hit.yaml) | ownership → write → initial-read → read → hit-1 → hit-2 → hit-3 → cleanup | 15 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_truncate_refresh](../internal/cases/definitions/cache/joint_remote_truncate_refresh.yaml) | ownership → write → initial-read → truncate → read → hit-1 → cleanup | 12 | single, cache.observe, cache.member.observe, cache.member.control, member1 |
| [cache.joint_remote_writeback_flush](../internal/cases/definitions/cache/joint_remote_writeback_flush.yaml) | ownership → write → initial-read → backend → remount → read → cleanup | 11 | single, cache.observe, cache.member.observe, cache.member.control, client.remount, member1 |
| [cache.joint_remote_writeback_flushed_restart](../internal/cases/definitions/cache/joint_remote_writeback_flushed_restart.yaml) | ownership → write → backend → fault → restart → recovery → remount → initial-read → read → cleanup | 16 | single, cache.observe, cache.member.observe, cache.member.control, member1, client.remount, process-fault |
| [cache.joint_remote_writeback_pending_restart](../internal/cases/definitions/cache/joint_remote_writeback_pending_restart.yaml) | ownership → write → fault → restart → recovery → remount → initial-read → read → cleanup | 15 | single, cache.observe, cache.member.observe, cache.member.control, member1, client.remount, process-fault |
| [cache.layered_read](../internal/cases/definitions/cache/layered_read.yaml) | write → cold → warm → clear → evicted → overwrite → updated → cleanup | 14 | single, cache.observe |
| [cache.local_disk_read](../internal/cases/definitions/cache/local_disk_read.yaml) | write → first-read → second-read → cleanup | 10 | single, cache.observe |
| [cache.local_disk_writeback_read](../internal/cases/definitions/cache/local_disk_writeback_read.yaml) | write → first-read → second-read → cleanup | 11 | single, cache.observe |
| [cache.local_stage_remote_fill_false_cto_read](../internal/cases/definitions/cache/local_stage_remote_fill_false_cto_read.yaml) | write → first-read → second-read → cleanup | 12 | single, cache.observe |
| [cache.local_stage_remote_fill_false_writeback_read](../internal/cases/definitions/cache/local_stage_remote_fill_false_writeback_read.yaml) | write → first-read → clear-cache → second-read → cleanup | 12 | single, cache.observe |
| [cache.local_stage_remote_fill_true_cto_read](../internal/cases/definitions/cache/local_stage_remote_fill_true_cto_read.yaml) | write → first-read → second-read → cleanup | 11 | single, cache.observe |
| [cache.local_stage_remote_fill_true_writeback_read](../internal/cases/definitions/cache/local_stage_remote_fill_true_writeback_read.yaml) | write → first-read → second-local-read → clear-cache → remote-read → cleanup | 15 | single, cache.observe |
| [cache.member_outage_overwrite_visibility](../internal/cases/definitions/cache/member_outage_overwrite_visibility.yaml) | initial → write-v1 → warm-v1 → fault → write-v2 → overwrite-v2 → recover → read-recovered → cleanup | 13 | writer-reader, cache.member.observe, cache.member.control, member1, final-consistency |
| [cache.member_outage_read](../internal/cases/definitions/cache/member_outage_read.yaml) | initial → write → fault → read-offline → recover → read-recovered → cleanup | 12 | single, cache.member.observe, cache.member.control, member1 |
| [cache.no_cache_read](../internal/cases/definitions/cache/no_cache_read.yaml) | write → read → cleanup | 11 | single, cache.observe |
| [cache.refresh_layered_recreate](../internal/cases/definitions/cache/refresh_layered_recreate.yaml) | v1-publish → v1-first → v1-repeat → v2-publish → v2-first → v2-repeat | 10 | writer-reader, cache.observe, final-consistency |
| [cache.refresh_layered_replace](../internal/cases/definitions/cache/refresh_layered_replace.yaml) | v1-publish → v1-first → v1-repeat → v2-publish → v2-first → v2-repeat | 10 | writer-reader, cache.observe, final-consistency |
| [cache.refresh_local_overwrite](../internal/cases/definitions/cache/refresh_local_overwrite.yaml) | v1-publish → v1-first → v1-repeat → v2-publish → v2-first → v2-repeat | 10 | writer-reader, cache.observe, final-consistency |
| [cache.refresh_local_recreate](../internal/cases/definitions/cache/refresh_local_recreate.yaml) | v1-publish → v1-first → v1-repeat → v2-publish → v2-first → v2-repeat | 10 | writer-reader, cache.observe, final-consistency |
| [cache.refresh_remote_replace](../internal/cases/definitions/cache/refresh_remote_replace.yaml) | v1-publish → v1-first → v1-repeat → v2-publish → v2-first → v2-repeat | 10 | writer-reader, cache.observe, final-consistency |
| [cache.refresh_remote_shorten](../internal/cases/definitions/cache/refresh_remote_shorten.yaml) | v1-publish → v1-first → v1-repeat → v2-publish → v2-first → v2-repeat | 10 | writer-reader, cache.observe, final-consistency |
| [cache.refresh_writeback_replace](../internal/cases/definitions/cache/refresh_writeback_replace.yaml) | v1-publish → v1-first → v1-repeat → v2-publish → v2-first → v2-repeat | 12 | writer-reader, cache.observe, final-consistency |
| [cache.refresh_writeback_shorten](../internal/cases/definitions/cache/refresh_writeback_shorten.yaml) | v1-publish → v1-first → v1-repeat → v2-publish → v2-first → v2-repeat | 12 | writer-reader, cache.observe, final-consistency |
| [cache.remote_read](../internal/cases/definitions/cache/remote_read.yaml) | write-and-warmup → measure → cleanup | 7 | single, cache.observe |
| [cache.remote_read_fill_false](../internal/cases/definitions/cache/remote_read_fill_false.yaml) | write → first-read → second-read → cleanup | 10 | single, cache.observe |
| [cache.remote_writeback_read](../internal/cases/definitions/cache/remote_writeback_read.yaml) | write → first-read → second-read → cleanup | 13 | single, cache.observe |
| [cache_node.capacity_ratio_configuration](../internal/cases/definitions/cache_node/capacity_ratio_configuration.yaml) | initial-empty → initial-online → capacity-ratio | 4 | none, cache.member.observe, cache.member.control, member1 |
| [cache_node.free_space_threshold_10pct](../internal/cases/definitions/cache_node/free_space_threshold_10pct.yaml) | initial-empty → initial-online → threshold-observation | 6 | none, cache.member.observe, cache.member.control, cache.disk-fixture, member1 |
| [cache_node.free_space_threshold_5pct](../internal/cases/definitions/cache_node/free_space_threshold_5pct.yaml) | initial-empty → initial-online → threshold-observation | 6 | none, cache.member.observe, cache.member.control, cache.disk-fixture, member1 |
| [cache_node.member_delete](../internal/cases/definitions/cache_node/member_delete.yaml) | initial-empty → two-online → offline → unlocked → globally-deleted | 5 | none, cache.member.observe, cache.member.control, member1, member2 |
| [cache_node.member_leave](../internal/cases/definitions/cache_node/member_leave.yaml) | initial-empty → two-online → left-group | 3 | none, cache.member.observe, cache.member.control, member1, member2 |
| [cache_node.member_list](../internal/cases/definitions/cache_node/member_list.yaml) | initial-empty → two-online → three-online | 3 | none, cache.member.observe, cache.member.control, member1, member2, member3 |
| [cache_node.member_unlock](../internal/cases/definitions/cache_node/member_unlock.yaml) | initial-empty → initial-online → initial-locked → offline → unlocked → restarted-online | 6 | none, cache.member.observe, cache.member.control, member1 |
| [cache_node.member_weight](../internal/cases/definitions/cache_node/member_weight.yaml) | initial-empty → initial-online → weight-50 → weight-200 → weight-restored | 5 | none, cache.member.observe, cache.member.control, member1 |
| [cache_node.multi_cache_dirs_initialization](../internal/cases/definitions/cache_node/multi_cache_dirs_initialization.yaml) | initial-empty → initial-online → disk-layout | 3 | none, cache.member.observe, cache.member.control, member1 |
| [cache_node.multi_dir_independent_status](../internal/cases/definitions/cache_node/multi_dir_independent_status.yaml) | initial-empty → initial-online → independent-status | 5 | none, cache.member.observe, cache.member.control, member1 |
| [cache_node.multi_dir_size_ratio_initialization](../internal/cases/definitions/cache_node/multi_dir_size_ratio_initialization.yaml) | initial-empty → initial-online → sized-layout | 4 | none, cache.member.observe, cache.member.control, member1 |
| [cache_node.sigkill_restart](../internal/cases/definitions/cache_node/sigkill_restart.yaml) | initial-empty → initial-online → after-signal → offline → unlocked → restarted-online | 6 | none, cache.member.observe, cache.member.control, member1 |
| [cache_node.sigterm_restart](../internal/cases/definitions/cache_node/sigterm_restart.yaml) | initial-empty → initial-online → after-signal → offline → unlocked → restarted-online | 6 | none, cache.member.observe, cache.member.control, member1 |
| [cache_node.start_conf](../internal/cases/definitions/cache_node/start_conf.yaml) | initial-empty → initial-online | 2 | none, cache.member.observe, cache.member.control, member1 |
| [data.append_visibility](../internal/cases/definitions/data/append_visibility.yaml) | baseline → append → cleanup | 15 | writer-reader, final-consistency |
| [data.chunk_boundary_partial_overwrite](../internal/cases/definitions/data/chunk_boundary_partial_overwrite.yaml) | publish → baseline → baseline-truncate → remount → verify-new-mount → remount-truncate | 40 | writer-reader, client.remount, final-consistency |
| [data.chunk_cache_matrix](../internal/cases/definitions/data/chunk_cache_matrix.yaml) | baseline → hot-v1 → patch-1 → hot-v2 → patch-2 → hot-v3 → truncate → hot-v4 → cold-v4 → verify-tail | 36 | writer-readers, final-consistency |
| [data.close_only_crash_diagnostic](../internal/cases/definitions/data/close_only_crash_diagnostic.yaml) | ownership → write → crash → observe | 4 | writer-reader, client.remount, client.crash, final-consistency |
| [data.close_to_open_append_visibility](../internal/cases/definitions/data/close_to_open_append_visibility.yaml) | v1 → v2 → v3 | 24 | writer-reader, final-consistency |
| [data.close_to_open_chunk_visibility](../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) | v1 → v2 → v3 | 24 | writer-reader, final-consistency |
| [data.close_to_open_extend_visibility](../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) | v1 → v2 → v3 | 24 | writer-reader, final-consistency |
| [data.close_to_open_overwrite_visibility](../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) | warm-v1 → close-v2 → sync-close-v3 | 21 | writer-reader, final-consistency |
| [data.close_to_open_shrink_visibility](../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) | v1 → v2 → v3 | 24 | writer-reader, final-consistency |
| [data.close_to_open_visibility](../internal/cases/definitions/data/close_to_open_visibility.yaml) | sync-close → reader-open | 7 | writer-reader, final-consistency |
| [data.disjoint_pwrite](../internal/cases/definitions/data/disjoint_pwrite.yaml) | prepare → concurrent-write → verify | 5 | writer-reader, final-consistency |
| [data.fdatasync_open_crash_recovery](../internal/cases/definitions/data/fdatasync_open_crash_recovery.yaml) | ownership → datasync → crash → verify | 9 | writer-reader, client.remount, client.crash, final-consistency |
| [data.fsync_crash_recovery](../internal/cases/definitions/data/fsync_crash_recovery.yaml) | ownership → publish → crash-restart → verify | 11 | writer-reader, client.remount, client.crash, final-consistency |
| [data.fsync_two_readers](../internal/cases/definitions/data/fsync_two_readers.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.fsync_visibility](../internal/cases/definitions/data/fsync_visibility.yaml) | sync-open → reader-open | 4 | writer-reader, final-consistency |
| [data.generation_invalidation_matrix](../internal/cases/definitions/data/generation_invalidation_matrix.yaml) | initial → generations → cold → remount | 5 | writer-readers, client.role-restart, final-consistency |
| [data.hardlink_inode_coherence](../internal/cases/definitions/data/hardlink_inode_coherence.yaml) | publish → verify → unlink | 9 | writer-reader, final-consistency |
| [data.hardlink_open_fd_lifecycle](../internal/cases/definitions/data/hardlink_open_fd_lifecycle.yaml) | create-links → open-alias → unlink-paths → verify-held | 5 | writer-reader, final-consistency |
| [data.hot_replace](../internal/cases/definitions/data/hot_replace.yaml) | warm → publish → verify | 5 | writer-reader, final-consistency |
| [data.hot_replace_held](../internal/cases/definitions/data/hot_replace_held.yaml) | warm → publish → verify | 6 | writer-reader, final-consistency |
| [data.manifest_first_read](../internal/cases/definitions/data/manifest_first_read.yaml) | create → read | 9 | writer-readers, final-consistency |
| [data.multi_reader_visibility](../internal/cases/definitions/data/multi_reader_visibility.yaml) | publish → readers | 4 | writer-readers, final-consistency |
| [data.open_unsynced_crash_diagnostic](../internal/cases/definitions/data/open_unsynced_crash_diagnostic.yaml) | ownership → write → crash → observe | 4 | writer-reader, client.remount, client.crash, final-consistency |
| [data.overlap_ranges](../internal/cases/definitions/data/overlap_ranges.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.overlap_serial](../internal/cases/definitions/data/overlap_serial.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.overwrite](../internal/cases/definitions/data/overwrite.yaml) | write-v1 → read-v1 → write-v2 → read-v2 → cleanup | 7 | single |
| [data.overwrite_read_race](../internal/cases/definitions/data/overwrite_read_race.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.overwrite_reopen_visibility](../internal/cases/definitions/data/overwrite_reopen_visibility.yaml) | open-read-v1 → overwrite-v2 → reopen-after-window → verify-v2 | 5 | writer-reader, final-consistency |
| [data.overwrite_visibility](../internal/cases/definitions/data/overwrite_visibility.yaml) | write-v1 → read-v1 → write-v2 → read-v2 → remove → check-deleted | 10 | writer-reader, final-consistency |
| [data.recreate_held_updates](../internal/cases/definitions/data/recreate_held_updates.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.regrow_cycles](../internal/cases/definitions/data/regrow_cycles.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.remote_cache_overwrite_visibility](../internal/cases/definitions/data/remote_cache_overwrite_visibility.yaml) | version-one → version-two → measure → cleanup | 13 | writer-reader, cache.observe, final-consistency |
| [data.remote_shared_cache_overwrite_visibility](../internal/cases/definitions/data/remote_shared_cache_overwrite_visibility.yaml) | version-one → version-two → cleanup | 16 | writer-reader, cache.observe, final-consistency |
| [data.remount_persistence](../internal/cases/definitions/data/remount_persistence.yaml) | publish → baseline → remount → verify-new-mount | 9 | writer-reader, client.remount, final-consistency |
| [data.rename_open_fd_persistence](../internal/cases/definitions/data/rename_open_fd_persistence.yaml) | open-original → rename-path → verify-held | 4 | writer-reader, final-consistency |
| [data.replace_held_updates](../internal/cases/definitions/data/replace_held_updates.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.seeded_boundary_patches](../internal/cases/definitions/data/seeded_boundary_patches.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.serial_strict_matrix](../internal/cases/definitions/data/serial_strict_matrix.yaml) | create → overwrite → shrink → rename → recreate | 37 | writer-reader, final-consistency |
| [data.shrink_read_race](../internal/cases/definitions/data/shrink_read_race.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [data.size_transition_matrix](../internal/cases/definitions/data/size_transition_matrix.yaml) | create → empty → small → medium → large | 29 | writer-reader, final-consistency |
| [data.sparse_seek_write](../internal/cases/definitions/data/sparse_seek_write.yaml) | sparse-write → reader-verify | 8 | writer-reader, final-consistency |
| [data.symlink_semantics](../internal/cases/definitions/data/symlink_semantics.yaml) | create → verify | 6 | writer-reader, final-consistency |
| [data.truncate_append_continuous_visibility](../internal/cases/definitions/data/truncate_append_continuous_visibility.yaml) | baseline → truncate → rewrite → append → cleanup | 25 | writer-reader, final-consistency |
| [data.truncate_append_visibility](../internal/cases/definitions/data/truncate_append_visibility.yaml) | baseline → truncate → rewrite → append → cleanup | 25 | writer-reader, final-consistency |
| [data.truncate_extend_zero_fill](../internal/cases/definitions/data/truncate_extend_zero_fill.yaml) | baseline → extend → cleanup | 13 | writer-reader, final-consistency |
| [data.truncate_open_fd_visibility](../internal/cases/definitions/data/truncate_open_fd_visibility.yaml) | open-original → truncate → verify-held | 4 | writer-reader, final-consistency |
| [data.truncate_visibility](../internal/cases/definitions/data/truncate_visibility.yaml) | baseline → truncate → cleanup | 11 | writer-reader, final-consistency |
| [data.two_writer_truncate_append](../internal/cases/definitions/data/two_writer_truncate_append.yaml) | initial → transfer → rewrite → append | 9 | writer-readers, final-consistency |
| [data.unlink_open_fd](../internal/cases/definitions/data/unlink_open_fd.yaml) | create-and-open → unlink-and-read | 4 | writer-reader, final-consistency |
| [data.unlink_recreate_immediate](../internal/cases/definitions/data/unlink_recreate_immediate.yaml) | publish-v1 → replace → cleanup | 11 | writer-reader, final-consistency |
| [data.unlink_recreate_visibility](../internal/cases/definitions/data/unlink_recreate_visibility.yaml) | publish-v1 → delete-v1 → recreate-v2 → cleanup | 12 | writer-reader, final-consistency |
| [data.write_during_read_consistency](../internal/cases/definitions/data/write_during_read_consistency.yaml) | open-read-v1 → overwrite-v2 → observe-held → reopen → verify-v2 | 6 | writer-reader, final-consistency |
| [data.writeback_recreate_inode](../internal/cases/definitions/data/writeback_recreate_inode.yaml) | baseline → recreate | 9 | writer-readers, final-consistency |
| [data.writeback_remote_persistence](../internal/cases/definitions/data/writeback_remote_persistence.yaml) | publish → baseline → upload-drain → verify | 9 | writer-reader, client.remount, cache.observe, final-consistency |
| [data.writeback_rename_held_fd](../internal/cases/definitions/data/writeback_rename_held_fd.yaml) | baseline → publish | 7 | writer-readers, final-consistency |
| [data.writeback_rename_publish](../internal/cases/definitions/data/writeback_rename_publish.yaml) | baseline → publish | 6 | writer-reader, final-consistency |
| [data.writeback_restart_recovery](../internal/cases/definitions/data/writeback_restart_recovery.yaml) | publish → baseline → restart-reuse → verify | 9 | writer-reader, client.remount, cache.observe, final-consistency |
| [data.writeback_stale_stage_no_replay](../internal/cases/definitions/data/writeback_stale_stage_no_replay.yaml) | old-version → new-version → drain | 10 | writer-readers, client.role-stop, client.role-restart, cache.observe, final-consistency |
| [data.writer_return](../internal/cases/definitions/data/writer_return.yaml) | baseline → change → reopen | 4 | writer-readers, final-consistency |
| [dirstat.basic_delta_matrix](../internal/cases/definitions/dirstat/basic_delta_matrix.yaml) | baseline → delta → reconcile | 3 | single, control.dirstat |
| [dirstat.recursive_reconcile](../internal/cases/definitions/dirstat/recursive_reconcile.yaml) | baseline → delta → reconcile | 3 | single, control.dirstat |
| [dirstat.rename_accounting](../internal/cases/definitions/dirstat/rename_accounting.yaml) | baseline → delta → reconcile | 3 | single, control.dirstat |
| [fs.cross_parent_lifecycle](../internal/cases/definitions/fs/cross_parent_lifecycle.yaml) | create → move → delete | 7 | single |
| [fs.directory_failure_integrity](../internal/cases/definitions/fs/directory_failure_integrity.yaml) | duplicate → nonempty | 6 | single |
| [fs.failed_operations_preserve_state](../internal/cases/definitions/fs/failed_operations_preserve_state.yaml) | exclusive → missing → nonempty → notdir | 20 | single |
| [fs.name_byte_boundary](../internal/cases/definitions/fs/name_byte_boundary.yaml) | create → reject | 4 | single |
| [fs.rename_nonempty_integrity](../internal/cases/definitions/fs/rename_nonempty_integrity.yaml) | prepare → replace | 4 | single |
| [fs.smoke](../internal/cases/definitions/fs/smoke.yaml) | write-v1 → read-v1 → cleanup | 4 | single |
| [fs.symlink_failure_lifecycle](../internal/cases/definitions/fs/symlink_failure_lifecycle.yaml) | dangling → cycle | 5 | single |
| [io.block_size_integrity_matrix](../internal/cases/definitions/io/block_size_integrity_matrix.yaml) | verify-4kib → verify-128kib → verify-4mib → verify-16mib → verify-64mib → repeat-first | 7 | writer-reader, final-consistency |
| [io.random_sequential_pattern_matrix](../internal/cases/definitions/io/random_sequential_pattern_matrix.yaml) | matrix → repeat-random | 6 | writer-reader, final-consistency |
| [meta.batch_namespace_visibility](../internal/cases/definitions/metadata/batch_namespace_visibility.yaml) | baseline → verify-baseline → mutate → verify-mutate → cleanup → verify-cleanup | 24 | writer-reader, final-consistency |
| [meta.cross_parent_replace_read](../internal/cases/definitions/metadata/cross_parent_replace_read.yaml) | warm → race → final | 6 | writer-readers, final-consistency |
| [meta.cross_parent_reuse](../internal/cases/definitions/metadata/cross_parent_reuse.yaml) | warm → race → final | 6 | writer-readers, final-consistency |
| [meta.cross_parent_subtree](../internal/cases/definitions/metadata/cross_parent_subtree.yaml) | warm → publish | 3 | writer-readers, final-consistency |
| [meta.deep_path_functionality](../internal/cases/definitions/metadata/deep_path_functionality.yaml) | initial → renamed → removed → final | 9 | writer-reader, final-consistency |
| [meta.directory_publish_cold](../internal/cases/definitions/metadata/directory_publish_cold.yaml) | prepare → modify → publish → verify | 10 | writer-readers, final-consistency |
| [meta.directory_publish_participant](../internal/cases/definitions/metadata/directory_publish_participant.yaml) | prepare → modify → publish → verify | 10 | writer-reader, final-consistency |
| [meta.directory_tree_rename_visibility](../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml) | baseline → verify-baseline → rename → verify-rename → cleanup → verify-cleanup | 31 | writer-reader, final-consistency |
| [meta.exclusive_create_race](../internal/cases/definitions/metadata/exclusive_create_race.yaml) | create → verify | 3 | writer-readers, final-consistency |
| [meta.file_directory_race](../internal/cases/definitions/metadata/file_directory_race.yaml) | warm → race → final | 6 | writer-readers, final-consistency |
| [meta.mkdir_race](../internal/cases/definitions/metadata/mkdir_race.yaml) | warm → race → final | 6 | writer-readers, final-consistency |
| [meta.negative_dentry_create_publish](../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) | prime-negative → create → observe → cleanup | 13 | writer-reader, final-consistency |
| [meta.negative_dentry_rename_publish](../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) | prime-negative → stage → publish → verify-publish → cleanup → verify-cleanup | 17 | writer-reader, final-consistency |
| [meta.parallel_create_unlink](../internal/cases/definitions/metadata/parallel_create_unlink.yaml) | warm → race → final | 6 | writer-readers, final-consistency |
| [meta.parallel_rename](../internal/cases/definitions/metadata/parallel_rename.yaml) | warm → race → final | 6 | writer-readers, final-consistency |
| [meta.publish_add](../internal/cases/definitions/metadata/publish_add.yaml) | prepare → rename → verify | 5 | writer-readers, final-consistency |
| [meta.publish_delete](../internal/cases/definitions/metadata/publish_delete.yaml) | prepare → rename → verify | 5 | writer-readers, final-consistency |
| [meta.publish_edit](../internal/cases/definitions/metadata/publish_edit.yaml) | prepare → rename → verify | 5 | writer-readers, final-consistency |
| [meta.publish_first](../internal/cases/definitions/metadata/publish_first.yaml) | prepare → rename → verify | 5 | writer-readers, final-consistency |
| [meta.publish_negative](../internal/cases/definitions/metadata/publish_negative.yaml) | prepare → rename → verify | 5 | writer-reader, final-consistency |
| [meta.publish_positive](../internal/cases/definitions/metadata/publish_positive.yaml) | prepare → rename → verify | 5 | writer-reader, final-consistency |
| [meta.readdir_mutation](../internal/cases/definitions/metadata/readdir_mutation.yaml) | seed → concurrent-scan → final-verify | 5 | writer-reader, final-consistency |
| [meta.readdir_pagination_large_dir](../internal/cases/definitions/metadata/readdir_pagination_large_dir.yaml) | create → scan → sample | 6 | writer-reader, final-consistency |
| [meta.remote_cache_rename_overwrite_atomicity](../internal/cases/definitions/metadata/remote_cache_rename_overwrite_atomicity.yaml) | baseline → concurrent-overwrite → final → remote-cache-path | 11 | writer-reader, cache.observe, final-consistency |
| [meta.remote_metadata_matrix](../internal/cases/definitions/meta/remote_metadata_matrix.yaml) | create → overwrite → truncate → rename | 18 | writer-reader, final-consistency |
| [meta.rename_overwrite_atomicity](../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml) | baseline → concurrent-overwrite → final | 8 | writer-reader, final-consistency |
| [meta.rename_recreate_old_visibility](../internal/cases/definitions/metadata/rename_recreate_old_visibility.yaml) | baseline → verify-baseline → rename → verify-rename → recreate → verify-recreate → cleanup → verify-cleanup | 41 | writer-reader, final-consistency |
| [meta.rename_unlink_race](../internal/cases/definitions/metadata/rename_unlink_race.yaml) | prepare → race → final | 4 | writer-readers, final-consistency |
| [meta.rename_visibility](../internal/cases/definitions/metadata/rename_visibility.yaml) | baseline → rename → cleanup | 17 | writer-reader, final-consistency |
| [meta.replace_open_snapshot](../internal/cases/definitions/metadata/replace_open_snapshot.yaml) | warm → publish → verify | 5 | writer-reader, final-consistency |
| [meta.single_dir_create_visibility](../internal/cases/definitions/metadata/single_dir_create_visibility.yaml) | publish-and-scan → final-manifest | 7 | writer-reader, final-consistency |
| [meta.swap_layered](../internal/cases/definitions/metadata/swap_layered.yaml) | warm → swap → verify | 7 | writer-reader, cache.observe, final-consistency |
| [meta.swap_local](../internal/cases/definitions/metadata/swap_local.yaml) | warm → swap → verify | 7 | writer-reader, cache.observe, final-consistency |
| [meta.swap_plain](../internal/cases/definitions/metadata/swap_plain.yaml) | warm → swap → verify | 5 | writer-reader, final-consistency |
| [meta.unlink_open_race](../internal/cases/definitions/metadata/unlink_open_race.yaml) | warm → race → final | 5 | writer-reader, final-consistency |
| [meta.warm_exclusive_create](../internal/cases/definitions/metadata/warm_exclusive_create.yaml) | warm → race → final | 6 | writer-readers, final-consistency |
| [meta.warm_tree_replacement](../internal/cases/definitions/metadata/warm_tree_replacement.yaml) | warm → publish → verify | 11 | writer-reader, final-consistency |
| [metadata.access_revocation](../internal/cases/definitions/metadata/access_revocation.yaml) | grant → deny → restore | 5 | writer-reader, final-consistency |
| [metadata.cross_client_manifest_10k](../internal/cases/definitions/metadata/cross_client_manifest_10k.yaml) | create → compare | 3 | writer-reader, final-consistency |
| [metadata.ctime_cross_client](../internal/cases/definitions/metadata/ctime_cross_client.yaml) | read-ctime-baseline → chmod → verify-ctime | 5 | writer-reader, final-consistency |
| [metadata.denied_mutations](../internal/cases/definitions/metadata/denied_mutations.yaml) | identity → write → rename → unlink | 7 | writer-reader, final-consistency |
| [metadata.directory_access_cycle](../internal/cases/definitions/metadata/directory_access_cycle.yaml) | grant → deny → restore | 6 | writer-reader, final-consistency |
| [metadata.directory_attr_roundtrip](../internal/cases/definitions/metadata/directory_attr_roundtrip.yaml) | read-directory-baseline → chmod-directory → verify-directory | 5 | writer-reader, final-consistency |
| [metadata.mtime_cross_client](../internal/cases/definitions/metadata/mtime_cross_client.yaml) | read-mtime-baseline → rewrite → verify-mtime | 5 | writer-reader, final-consistency |
| [metadata.permission_change_visibility](../internal/cases/definitions/metadata/permission_change_visibility.yaml) | record-writer-inode → chmod → verify-readers | 5 | writer-readers, final-consistency |
| [metadata.readdir_stat_manifest_consistency](../internal/cases/definitions/metadata/readdir_stat_manifest_consistency.yaml) | publish → list → stat → manifest | 6 | writer-reader, final-consistency |
| [metadata.rename_overwrite_identity](../internal/cases/definitions/metadata/rename_overwrite_identity.yaml) | record-inodes → rename-replace → verify-target | 4 | writer-reader, final-consistency |
| [metadata.rsync_directory_mtime](../internal/cases/definitions/metadata/rsync_directory_mtime.yaml) | import → verify | 4 | single |
| [metadata.rsync_incremental](../internal/cases/definitions/metadata/rsync_incremental.yaml) | initial → incremental | 2 | writer-reader, final-consistency |
| [metadata.rsync_small_file_dataset](../internal/cases/definitions/metadata/rsync_small_file_dataset.yaml) | publish → verify | 2 | writer-reader, final-consistency |
| [metadata.tar_backup_restore](../internal/cases/definitions/metadata/tar_backup_restore.yaml) | publish → verify | 2 | writer-reader, final-consistency |
| [metadata.three_client_convergence](../internal/cases/definitions/metadata/three_client_convergence.yaml) | baseline → list → verify | 4 | writer-readers, final-consistency |
| [metadata.unlink_recreate_identity](../internal/cases/definitions/metadata/unlink_recreate_identity.yaml) | hold-old → unlink → recreate → verify-new-path → verify-old-handle | 7 | writer-reader, final-consistency |
| [mount_subdir.bidirectional_visibility](../internal/cases/definitions/mount_subdir/bidirectional_visibility.yaml) | forward → reverse → overwrite → remove | 8 | writer-reader, client.subdir-mount, final-consistency |
| [mount_subdir.nested_mapping](../internal/cases/definitions/mount_subdir/nested_mapping.yaml) | full-write → sub-read → sub-write → full-read | 5 | writer-reader, client.subdir-mount, final-consistency |
| [mount_subdir.remount_persistence](../internal/cases/definitions/mount_subdir/remount_persistence.yaml) | publish → baseline → remount → verify | 4 | writer-reader, client.subdir-mount, client.remount, final-consistency |
| [mount_subdir.rename_boundary_visibility](../internal/cases/definitions/mount_subdir/rename_boundary_visibility.yaml) | rename-in → rename-out | 3 | writer-reader, client.subdir-mount, final-consistency |
| [quota.cross_directory_move_accounting](../internal/cases/definitions/quota/cross_directory_move_accounting.yaml) | set → move → account → clear | 4 | single, control.quota |
| [quota.fs_capacity_boundary](../internal/cases/definitions/quota/fs_capacity_boundary.yaml) | set → under-limit → at-limit → over-limit → usage → clear | 6 | single, control.quota |
| [quota.fs_inode_boundary](../internal/cases/definitions/quota/fs_inode_boundary.yaml) | set → under-limit → at-limit → over-limit → usage → clear | 6 | single, control.quota |
| [quota.mutation_reclaim_matrix](../internal/cases/definitions/quota/mutation_reclaim_matrix.yaml) | set → account → reclaim → clear | 4 | single, control.quota |
| [quota.subdir_capacity_inode_matrix](../internal/cases/definitions/quota/subdir_capacity_inode_matrix.yaml) | set → account → clear | 3 | single, control.quota |
| [trash.delete_restore_integrity](../internal/cases/definitions/trash/delete_restore_integrity.yaml) | create → delete → restore | 4 | single, control.trash |
| [warmup.directory_filelist_matrix](../internal/cases/definitions/warmup/directory_filelist_matrix.yaml) | prepare → directory → filelist → verify | 7 | single, control.warmup |
| [xattr.cross_client_visibility](../internal/cases/definitions/xattr/cross_client_visibility.yaml) | create → update → remove | 7 | writer-reader, final-consistency |
| [xattr.cross_directory_move_preservation](../internal/cases/definitions/xattr/cross_directory_move_preservation.yaml) | prepare → mutate → observe | 4 | writer-reader, final-consistency |
| [xattr.hardlink_inode_sharing](../internal/cases/definitions/xattr/hardlink_inode_sharing.yaml) | link → read → update | 4 | writer-reader, final-consistency |
| [xattr.large_value_boundary](../internal/cases/definitions/xattr/large_value_boundary.yaml) | create-file → set-large → read-large | 3 | single |
| [xattr.lifecycle_matrix](../internal/cases/definitions/xattr/lifecycle_matrix.yaml) | create → replace → remove | 7 | single |
| [xattr.namespace_mutation_matrix](../internal/cases/definitions/xattr/namespace_mutation_matrix.yaml) | create → replace → remove | 10 | single |
| [xattr.rename_preservation](../internal/cases/definitions/xattr/rename_preservation.yaml) | prepare → mutate → observe | 4 | writer-reader, final-consistency |
| [xattr.truncate_preservation](../internal/cases/definitions/xattr/truncate_preservation.yaml) | prepare → mutate → observe | 5 | writer-reader, final-consistency |
| [xattr.unlink_recreate_isolation](../internal/cases/definitions/xattr/unlink_recreate_isolation.yaml) | old → new | 6 | single |
