离线计划共 101 个场景。B 基线必测，+ 缓存补测，O 观察，U 能力缺口，- 未选中，xN 同档执行次数，* 基线另选的缓存场景。

| Case | Profile | PR | Daily | Full | Release | Module | Source | Suite |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| data.append_visibility | dual.layered-cache | - | + | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.append_visibility | dual.local-read.stage-off | - | + | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.append_visibility | dual.local-writeback.all-suffixes | - | + | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.append_visibility | dual.no-cache.stage-on | B* | B | B | B | consistency | cache-file-io | consistency/namespace#integration, consistency/namespace#smoke-io, data/read-write#cache-file-io |
| data.append_visibility | dual.shared-remote.fill-on-write | - | + | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.close_to_open_append_visibility | dual.layered-cache | - | - | + | + | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_append_visibility | dual.local-read.stage-off | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_append_visibility | dual.local-writeback.default-suffix | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_append_visibility | dual.no-cache.stage-on | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_append_visibility | dual.shared-remote.fill-on-write | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_chunk_visibility | dual.layered-cache | - | - | + | + | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_chunk_visibility | dual.local-read.stage-off | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_chunk_visibility | dual.local-writeback.default-suffix | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_chunk_visibility | dual.no-cache.stage-on | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_chunk_visibility | dual.shared-remote.fill-on-write | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_extend_visibility | dual.layered-cache | - | - | + | + | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_extend_visibility | dual.local-read.stage-off | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_extend_visibility | dual.local-writeback.default-suffix | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_extend_visibility | dual.no-cache.stage-on | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_extend_visibility | dual.shared-remote.fill-on-write | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_overwrite_visibility | dual.layered-cache | - | - | + | + | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_overwrite_visibility | dual.local-read.stage-off | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_overwrite_visibility | dual.local-writeback.default-suffix | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_overwrite_visibility | dual.no-cache.stage-on | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_overwrite_visibility | dual.shared-remote.fill-on-write | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_shrink_visibility | dual.layered-cache | - | - | + | + | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_shrink_visibility | dual.local-read.stage-off | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_shrink_visibility | dual.local-writeback.default-suffix | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_shrink_visibility | dual.no-cache.stage-on | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_shrink_visibility | dual.shared-remote.fill-on-write | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_visibility | dual.layered-cache | + | + | + | + | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.close_to_open_visibility | dual.local-read.stage-off | B | B | Bx3 | Bx3 | consistency | close-to-open | consistency/close-to-open#close-to-open, consistency/visibility#cache-consistency, consistency/visibility#cache-smoke |
| data.close_to_open_visibility | dual.local-writeback.default-suffix | B | B | Bx3 | Bx3 | consistency | close-to-open | consistency/close-to-open#close-to-open, consistency/visibility#cache-consistency, consistency/visibility#cache-smoke |
| data.close_to_open_visibility | dual.no-cache.stage-on | - | B | Bx2 | Bx2 | consistency | close-to-open | consistency/close-to-open#close-to-open, consistency/namespace#integration |
| data.close_to_open_visibility | dual.shared-remote.fill-on-write | B | B | Bx3 | Bx3 | consistency | close-to-open | consistency/close-to-open#close-to-open, consistency/visibility#cache-consistency, consistency/visibility#cache-smoke |
| data.disjoint_pwrite | dual.layered-cache | - | - | + | + | io | cache-file-io | data/read-write#cache-file-io |
| data.disjoint_pwrite | dual.local-read.stage-off | - | - | B | B | io | cache-file-io | consistency/visibility#cache-consistency, data/read-write#cache-file-io |
| data.disjoint_pwrite | dual.local-writeback.all-suffixes | - | - | + | + | io | cache-file-io | data/read-write#cache-file-io |
| data.disjoint_pwrite | dual.no-cache.stage-on | - | B* | B | B | io | cache-file-io | consistency/namespace#integration, data/read-write#cache-file-io |
| data.disjoint_pwrite | dual.shared-remote.fill-on-write | - | - | B | B | io | cache-file-io | consistency/visibility#cache-consistency, data/read-write#cache-file-io |
| data.fdatasync_replace | triple.layered-cache | - | - | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.fdatasync_replace | triple.local-read.stage-off | - | - | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.fdatasync_replace | triple.local-writeback.all-suffixes | - | - | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.fdatasync_replace | triple.no-cache.stage-off | - | - | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.fdatasync_replace | triple.shared-remote.fill-on-write | - | - | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.fsync_visibility | dual.layered-cache | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.fsync_visibility | dual.local-read.stage-off | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.fsync_visibility | dual.local-writeback.all-suffixes | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cache-baseline, consistency/visibility#cross-client-visibility |
| data.fsync_visibility | dual.no-cache.stage-on | B | B | Bx2 | Bx2 | consistency | cross-client-visibility | consistency/namespace#integration, consistency/namespace#smoke, consistency/namespace#smoke-io, consistency/visibility#cross-client-visibility |
| data.fsync_visibility | dual.shared-remote.fill-on-write | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.overwrite_reopen_visibility | dual.layered-cache | - | - | + | + | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.overwrite_reopen_visibility | dual.local-read.stage-off | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.overwrite_reopen_visibility | dual.local-writeback.default-suffix | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.overwrite_reopen_visibility | dual.no-cache.stage-on | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.overwrite_reopen_visibility | dual.shared-remote.fill-on-write | - | - | B | B | consistency | close-to-open | consistency/close-to-open#close-to-open |
| data.overwrite_visibility | dual.layered-cache | + | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.overwrite_visibility | dual.local-read.stage-off | - | + | B | B | consistency | cross-client-visibility | consistency/visibility#cache-consistency, consistency/visibility#cross-client-visibility |
| data.overwrite_visibility | dual.local-writeback.all-suffixes | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.overwrite_visibility | dual.no-cache.stage-on | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cache-baseline, consistency/visibility#cross-client-visibility |
| data.overwrite_visibility | dual.shared-remote.fill-on-write | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.overwrite_visibility | dual.writer-no-cache.reader-shared-remote | B | B | Bx2 | Bx2 | consistency | cross-client-visibility | consistency/visibility#cache-consistency, consistency/visibility#cache-smoke, consistency/visibility#cross-client-visibility |
| data.sparse_seek_write | dual.layered-cache | - | + | + | + | io | cache-file-io | data/read-write#cache-file-io |
| data.sparse_seek_write | dual.local-read.stage-off | - | + | B | B | io | cache-file-io | consistency/visibility#cache-consistency, data/read-write#cache-file-io |
| data.sparse_seek_write | dual.local-writeback.all-suffixes | - | + | + | + | io | cache-file-io | data/read-write#cache-file-io |
| data.sparse_seek_write | dual.no-cache.stage-on | - | B | B | B | io | cache-file-io | consistency/namespace#integration, data/integrity#integrity, data/read-write#cache-file-io |
| data.sparse_seek_write | dual.shared-remote.fill-on-write | - | + | B | B | io | cache-file-io | consistency/visibility#cache-consistency, data/read-write#cache-file-io |
| data.truncate_extend_zero_fill | dual.layered-cache | - | - | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.truncate_extend_zero_fill | dual.local-read.stage-off | - | - | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.truncate_extend_zero_fill | dual.local-writeback.all-suffixes | - | - | + | + | consistency | cache-file-io | consistency/visibility#cache-baseline, data/read-write#cache-file-io |
| data.truncate_extend_zero_fill | dual.no-cache.stage-on | - | B* | B | B | consistency | cache-file-io | consistency/namespace#integration, data/integrity#integrity, data/read-write#cache-file-io |
| data.truncate_extend_zero_fill | dual.shared-remote.fill-on-write | - | - | + | + | consistency | cache-file-io | data/read-write#cache-file-io |
| data.truncate_visibility | dual.layered-cache | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.truncate_visibility | dual.local-read.stage-off | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.truncate_visibility | dual.local-writeback.all-suffixes | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cache-baseline, consistency/visibility#cross-client-visibility |
| data.truncate_visibility | dual.no-cache.stage-on | B* | B | B | B | consistency | cross-client-visibility | consistency/namespace#integration, consistency/namespace#smoke-io, consistency/visibility#cross-client-visibility |
| data.truncate_visibility | dual.shared-remote.fill-on-write | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cache-baseline, consistency/visibility#cross-client-visibility |
| data.unlink_recreate_immediate | dual.layered-cache | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.unlink_recreate_immediate | dual.local-read.stage-off | - | + | B | B | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility, filesystem/publication#integration |
| data.unlink_recreate_immediate | dual.local-writeback.all-suffixes | - | + | B | B | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility, filesystem/publication#integration |
| data.unlink_recreate_immediate | dual.no-cache.stage-on | - | + | + | + | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility |
| data.unlink_recreate_immediate | dual.shared-remote.fill-on-write | - | + | B | B | consistency | cross-client-visibility | consistency/visibility#cross-client-visibility, filesystem/publication#integration |
| io.block_size_integrity_matrix | dual.layered-cache | - | - | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.block_size_integrity_matrix | dual.local-read.stage-off | - | - | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.block_size_integrity_matrix | dual.local-writeback.all-suffixes | - | - | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.block_size_integrity_matrix | dual.no-cache.stage-on | - | - | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.block_size_integrity_matrix | dual.shared-remote.fill-on-write | - | - | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.random_sequential_pattern_matrix | dual.layered-cache | - | + | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.random_sequential_pattern_matrix | dual.local-read.stage-off | - | + | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.random_sequential_pattern_matrix | dual.local-writeback.all-suffixes | - | + | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.random_sequential_pattern_matrix | dual.no-cache.stage-on | - | + | + | + | io | cache-file-io | data/read-write#cache-file-io |
| io.random_sequential_pattern_matrix | dual.shared-remote.fill-on-write | - | + | + | + | io | cache-file-io | data/read-write#cache-file-io |
| meta.directory_tree_rename_visibility | dual.layered-cache | - | - | + | + | namespace | cache-file-io | data/read-write#cache-file-io |
| meta.directory_tree_rename_visibility | dual.local-read.stage-off | - | - | + | + | namespace | cache-file-io | data/read-write#cache-file-io |
| meta.directory_tree_rename_visibility | dual.local-writeback.all-suffixes | - | - | + | + | namespace | cache-file-io | data/read-write#cache-file-io |
| meta.directory_tree_rename_visibility | dual.no-cache.stage-on | - | B* | B | B | namespace | cache-file-io | consistency/metadata#diagnostics, consistency/namespace#integration, consistency/visibility#visibility, data/read-write#cache-file-io |
| meta.directory_tree_rename_visibility | dual.shared-remote.fill-on-write | - | B* | B | B | namespace | cache-file-io | consistency/metadata#diagnostics, consistency/visibility#cache-consistency, consistency/visibility#regression, consistency/visibility#visibility, data/read-write#cache-file-io |
| meta.rename_visibility | dual.layered-cache | - | + | + | + | meta-cache | cross-client-visibility | consistency/visibility#cross-client-visibility |
| meta.rename_visibility | dual.local-read.stage-off | - | + | + | + | meta-cache | cross-client-visibility | consistency/visibility#cross-client-visibility |
| meta.rename_visibility | dual.local-writeback.all-suffixes | - | + | + | + | meta-cache | cross-client-visibility | consistency/visibility#cross-client-visibility |
| meta.rename_visibility | dual.no-cache.stage-on | B | B | Bx2 | Bx2 | meta-cache | cross-client-visibility | consistency/namespace#integration, consistency/namespace#smoke, consistency/namespace#smoke-io, consistency/visibility#cross-client-visibility |
| meta.rename_visibility | dual.shared-remote.fill-on-write | - | + | + | + | meta-cache | cross-client-visibility | consistency/visibility#cross-client-visibility |
