# DingoFSTest 场景目录

> 自动生成，请勿手工编辑。定义内容以链接的 YAML 为准。

## Cache

| ID | 名称 | Run level | Roles | Tags | 定义 |
| --- | --- | --- | --- | --- | --- |
| `cache.local_disk_read` | 本地磁盘缓存连续直接读取 | nightly | client | single-client, local-cache, cto, path-evidence | [YAML](../../internal/cases/definitions/cache/local_disk_read.yaml) |
| `cache.local_disk_writeback_read` | 本地磁盘缓存 writeback 写入及连续读取 | nightly | client | single-client, local-cache, writeback, path-evidence | [YAML](../../internal/cases/definitions/cache/local_disk_writeback_read.yaml) |
| `cache.local_stage_remote_fill_false_cto_read` | 本地 stage 远程缓存 fill=false CTO 连续读取 | nightly | client | single-client, local-stage, remote-cache, fill-false, cto, path-evidence | [YAML](../../internal/cases/definitions/cache/local_stage_remote_fill_false_cto_read.yaml) |
| `cache.local_stage_remote_fill_false_writeback_read` | 本地 stage 远程缓存 fill=false writeback 路径切换 | nightly | client | single-client, local-stage, remote-cache, fill-false, writeback, cache-clear, path-evidence | [YAML](../../internal/cases/definitions/cache/local_stage_remote_fill_false_writeback_read.yaml) |
| `cache.local_stage_remote_fill_true_cto_read` | 本地 stage 远程缓存 fill=true CTO 连续读取 | nightly | client | single-client, local-stage, remote-cache, fill-true, cto, path-evidence | [YAML](../../internal/cases/definitions/cache/local_stage_remote_fill_true_cto_read.yaml) |
| `cache.local_stage_remote_fill_true_writeback_read` | 本地 stage 远程缓存 fill=true writeback 三次读取 | regression | client | single-client, local-stage, remote-cache, fill-true, writeback, cache-clear, path-evidence | [YAML](../../internal/cases/definitions/cache/local_stage_remote_fill_true_writeback_read.yaml) |
| `cache.no_cache_read` | 无缓存模式直接读取 | nightly | client | single-client, no-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/no_cache_read.yaml) |
| `data.remote_cache_overwrite_visibility` | 远程缓存读端覆盖写可见性 | regression | reader, writer | multi-client, remote-cache, overwrite, visibility | [YAML](../../internal/cases/definitions/data/remote_cache_overwrite_visibility.yaml) |
| `cache.remote_read` | 单客户端远程缓存读取路径 | regression | client | single-client, remote-cache, path-evidence | [YAML](../../internal/cases/definitions/cache/remote_read.yaml) |
| `cache.remote_read_fill_false` | 关闭写入填充时的远程缓存连续读取 | nightly | client | single-client, remote-cache, fill-false, path-evidence | [YAML](../../internal/cases/definitions/cache/remote_read_fill_false.yaml) |
| `data.remote_shared_cache_overwrite_visibility` | 共享远程缓存覆盖写可见性 | regression | reader, writer | multi-client, shared-cache, overwrite, invalidation | [YAML](../../internal/cases/definitions/data/remote_shared_cache_overwrite_visibility.yaml) |
| `cache.remote_writeback_read` | 仅远程缓存 writeback 连续读取 | nightly | client | single-client, remote-cache, writeback, path-evidence | [YAML](../../internal/cases/definitions/cache/remote_writeback_read.yaml) |
| `meta.remote_cache_rename_overwrite_atomicity` | 远程缓存下并发 rename 覆盖原子性 | regression | reader, writer | multi-client, rename, overwrite, atomicity, remote-cache | [YAML](../../internal/cases/definitions/metadata/remote_cache_rename_overwrite_atomicity.yaml) |

## Data consistency

| ID | 名称 | Run level | Roles | Tags | 定义 |
| --- | --- | --- | --- | --- | --- |
| `data.append_visibility` | 跨客户端追加写入可见性 | regression | reader, writer | multi-client, append, content, metadata | [YAML](../../internal/cases/definitions/data/append_visibility.yaml) |
| `data.chunk_boundary_partial_overwrite` | 64 MiB chunk 边界局部覆盖与截断 | regression | reader, writer | multi-client, chunk-boundary, pwrite, truncate, remount | [YAML](../../internal/cases/definitions/data/chunk_boundary_partial_overwrite.yaml) |
| `data.close_to_open_append_visibility` | Strict CTO append publication | regression | reader, writer | multi-client, close-to-open, append, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_append_visibility.yaml) |
| `data.close_to_open_chunk_visibility` | Strict CTO chunk publication | regression | reader, writer | multi-client, close-to-open, chunk, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_chunk_visibility.yaml) |
| `data.close_to_open_extend_visibility` | Strict CTO extend publication | regression | reader, writer | multi-client, close-to-open, extend, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_extend_visibility.yaml) |
| `data.close_to_open_overwrite_visibility` | 预热后 close 与 fsync+close 覆盖写一致性 | regression | reader, writer | multi-client, close-to-open, overwrite, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_overwrite_visibility.yaml) |
| `data.close_to_open_shrink_visibility` | Strict CTO shrink publication | regression | reader, writer | multi-client, close-to-open, shrink, fsync, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_shrink_visibility.yaml) |
| `data.close_to_open_visibility` | close-to-open 跨客户端一致性 | regression | reader, writer | multi-client, fsync, close-to-open, metadata | [YAML](../../internal/cases/definitions/data/close_to_open_visibility.yaml) |
| `data.fsync_crash_recovery` | fsync 已确认数据的 writer 崩溃恢复 | regression | reader, writer | multi-client, fsync, crash, persistence | [YAML](../../internal/cases/definitions/data/fsync_crash_recovery.yaml) |
| `data.fsync_visibility` | fsync 后跨客户端可见性 | regression | reader, writer | multi-client, fsync, visibility, open-fd | [YAML](../../internal/cases/definitions/data/fsync_visibility.yaml) |
| `data.overwrite` | 单客户端同路径覆盖写 | regression | client | single-client, overwrite, data-integrity | [YAML](../../internal/cases/definitions/data/overwrite.yaml) |
| `data.overwrite_visibility` | 跨客户端覆盖写可见性 | regression | reader, writer | multi-client, overwrite, visibility | [YAML](../../internal/cases/definitions/data/overwrite_visibility.yaml) |
| `data.remount_persistence` | fsync 后重挂载持久性 | regression | reader, writer | multi-client, fsync, remount, persistence | [YAML](../../internal/cases/definitions/data/remount_persistence.yaml) |
| `data.truncate_append_visibility` | 截断重写后追加的跨客户端可见性 | regression | reader, writer | multi-client, truncate, append, content, metadata | [YAML](../../internal/cases/definitions/data/truncate_append_visibility.yaml) |
| `data.truncate_extend_zero_fill` | 跨客户端扩展零填充 | regression | reader, writer | multi-client, truncate, zero-fill | [YAML](../../internal/cases/definitions/data/truncate_extend_zero_fill.yaml) |
| `data.truncate_visibility` | 跨客户端截断缩小可见性 | regression | reader, writer | multi-client, truncate, eof | [YAML](../../internal/cases/definitions/data/truncate_visibility.yaml) |
| `data.unlink_recreate_visibility` | 删除后同路径重建可见性 | regression | reader, writer | multi-client, cache-invalidation, unlink, recreate | [YAML](../../internal/cases/definitions/data/unlink_recreate_visibility.yaml) |
| `data.writeback_remote_persistence` | writeback 上传完成后全新缓存重挂载 | regression | reader, writer | multi-client, writeback, stage, remount, persistence | [YAML](../../internal/cases/definitions/data/writeback_remote_persistence.yaml) |
| `data.writeback_restart_recovery` | 本地 writeback stage 重启恢复 | regression | reader, writer | multi-client, writeback, stage, remount, recovery | [YAML](../../internal/cases/definitions/data/writeback_restart_recovery.yaml) |

## Filesystem function

| ID | 名称 | Run level | Roles | Tags | 定义 |
| --- | --- | --- | --- | --- | --- |
| `fs.smoke` | 基本文件读写 | smoke | client | single-client, read-write, delete | [YAML](../../internal/cases/definitions/fs/smoke.yaml) |

## Metadata consistency

| ID | 名称 | Run level | Roles | Tags | 定义 |
| --- | --- | --- | --- | --- | --- |
| `meta.batch_namespace_visibility` | 批量创建改名删除后的目录集合一致性 | regression | reader, writer | multi-client, batch, readdir, rename, unlink, metadata | [YAML](../../internal/cases/definitions/metadata/batch_namespace_visibility.yaml) |
| `meta.deep_path_functionality` | 100 层深目录路径、改名与重建可见性 | regression | reader, writer | multi-client, deep-path, directory-tree, rename, metadata | [YAML](../../internal/cases/definitions/metadata/deep_path_functionality.yaml) |
| `meta.directory_tree_rename_visibility` | 跨客户端目录树改名与子路径可见性 | regression | reader, writer | multi-client, directory-tree, rename, metadata, content | [YAML](../../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml) |
| `meta.negative_dentry_create_publish` | 负目录项预热后的跨客户端直接创建 | regression | reader, writer | multi-client, negative-dentry, create, publish, metadata | [YAML](../../internal/cases/definitions/metadata/negative_dentry_create_publish.yaml) |
| `meta.negative_dentry_rename_publish` | 负目录项预热后的跨客户端改名发布 | regression | reader, writer | multi-client, negative-dentry, rename, publish, metadata | [YAML](../../internal/cases/definitions/metadata/negative_dentry_rename_publish.yaml) |
| `meta.rename_overwrite_atomicity` | 并发 rename 覆盖原子性 | regression | reader, writer | multi-client, rename, overwrite, atomicity | [YAML](../../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml) |
| `meta.rename_recreate_old_visibility` | 改名后旧路径重建的双路径可见性 | regression | reader, writer | multi-client, rename, recreate, metadata, cache-invalidation | [YAML](../../internal/cases/definitions/metadata/rename_recreate_old_visibility.yaml) |
| `meta.rename_visibility` | 跨客户端改名与元数据可见性 | regression | reader, writer | multi-client, rename, readdir, metadata | [YAML](../../internal/cases/definitions/metadata/rename_visibility.yaml) |
| `meta.single_dir_create_visibility` | 单目录创建过程跨客户端可见性 | regression | reader, writer | multi-client, directory, create, concurrent-visibility | [YAML](../../internal/cases/definitions/metadata/single_dir_create_visibility.yaml) |
