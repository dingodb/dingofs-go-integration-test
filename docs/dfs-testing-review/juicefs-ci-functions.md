# JuiceFS 缓存与 CLI 用例函数索引

[返回分析](./juicefs-ci.md) · 从工作流直接引用的 cache.sh 和 command 目录 Shell 文件中提取 test_ 函数定义。点击函数跳到实现。是否运行取决于矩阵、脚本参数和前置条件。


## scripts/cache.sh（35）

- [`test_warmup_in_background`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L13)
- [`test_batch_warmup`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L25)
- [`test_kernel_writeback_cache`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L53)
- [`test_o_tmpfile`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L67)
- [`test_cache_items`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L108)
- [`test_cache_items_lru`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L112)
- [`test_evict_on_writeback`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L129)
- [`test_remount_on_writeback`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L143)
- [`test_writeback_threshold_size_stage_small_file`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L158)
- [`test_writeback_threshold_size_bypass_large_file`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L174)
- [`test_memory_cache_none`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L192)
- [`test_memory_cache_2_random`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L196)
- [`test_memory_cache_lru_fallback`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L200)
- [`test_cache_eviction_invalid_fallback`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L214)
- [`test_cache_expired`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L242)
- [`test_cache_expired_memory`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L246)
- [`test_cache_expired_lru`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L250)
- [`test_cache_large_write`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L271)
- [`test_cache_mode`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L286)
- [`test_cache_compressed`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L301)
- [`test_cache_checksum_none`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L315)
- [`test_cache_checksum_full`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L319)
- [`test_cache_checksum_shrink`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L323)
- [`test_cache_checksum_extend`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L327)
- [`test_disk_full_2_random`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L341)
- [`test_disk_full_lru`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L345)
- [`test_disk_full_none`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L349)
- [`test_lru_hotset_prefer_recent`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L375)
- [`test_inode_full`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L416)
- [`test_disk_full_with_writeback`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L429)
- [`test_disk_failover`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L445)
- [`test_disk_failover_lru`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L471)
- [`test_manual_delete_cache_data_lru`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L497)
- [`test_disk_failure_on_writeback`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L524)
- [`test_rename_overwrite_stale_cache_with_trash`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh#L752)

## scripts/command/acl.sh（3）

- [`test_acl_with_kernel_check`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/acl.sh#L18)
- [`test_acl_with_user_space_check`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/acl.sh#L26)
- [`test_modify_acl_config`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/acl.sh#L34)

## scripts/command/changelog.sh（4）

- [`test_changelog_requires_enable`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/changelog.sh#L199)
- [`test_changelog_config_flags`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/changelog.sh#L209)
- [`test_changelog_records_are_correct`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/changelog.sh#L243)
- [`test_changelog_from_parameter`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/changelog.sh#L277)

## scripts/command/clone.sh（25）

- [`test_clone_preserve_with_file`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L9)
- [`test_clone_preserve_with_dir`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L24)
- [`test_clone_with_jfs_source`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L39)
- [`test_clone_with_big_file`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L74)
- [`test_clone_with_big_file2`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L85)
- [`test_clone_with_random_write`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L98)
- [`test_clone_with_sparse_file`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L108)
- [`test_clone_with_sparse_file2`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L118)
- [`test_clone_with_small_files`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L127)
- [`test_batch_clone_with_small_files`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L184)
- [`test_batched_clone_with_mdtest`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L250)
- [`test_batched_clone_with_random_test`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L268)
- [`test_batch_clone_mixed_entries`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L291)
- [`test_batch_clone_with_threads`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L311)
- [`test_batch_clone_preserve_attrs`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L332)
- [`test_batch_clone_dest_exists`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L370)
- [`test_batch_clone_concurrent_same_dest`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L391)
- [`test_batch_clone_file_atomicity`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L430)
- [`test_batch_clone_dir_consistency_under_mutation`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L455)
- [`test_batch_clone_interrupt_cleanup`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L489)
- [`test_batch_clone_xattr`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L519)
- [`test_batch_clone_empty_dir`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L544)
- [`test_batch_clone_hardlinks`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L564)
- [`test_batch_clone_consistency_with_cp`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L594)
- [`test_clone_during_random_test_stress`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh#L615)

## scripts/command/config.sh（3）

- [`test_config_min_client_version`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/config.sh#L26)
- [`test_config_max_client_version`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/config.sh#L39)
- [`test_config_secret_key`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/config.sh#L55)

## scripts/command/crash_consistency.sh（2）

- [`test_crash_default`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_consistency.sh#L110)
- [`test_crash_writeback`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_consistency.sh#L138)

## scripts/command/debug.sh（2）

- [`test_debug_juicefs`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/debug.sh#L32)
- [`test_debug_abnormal_juicefs`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/debug.sh#L42)

## scripts/command/dump_load.sh（8）

- [`test_dump_load_sustained_file`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh#L50)
- [`test_dump_load_with_copy_file_range`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh#L81)
- [`test_dump_load_with_quota`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh#L97)
- [`test_dump_load_with_iflag`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh#L115)
- [`test_dump_load_with_keep_secret_key`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh#L132)
- [`test_load_encrypted_meta_backup`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh#L155)
- [`test_dump_load_with_random_test`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh#L177)
- [`test_dump_load_with_fsrand`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh#L196)

## scripts/command/dump_load_bench.sh（3）

- [`test_dump_load`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_bench.sh#L29)
- [`test_dump_load_fast`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_bench.sh#L33)
- [`test_dump_load_in_binary`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_bench.sh#L37)

## scripts/command/dump_load_cross_meta.sh（1）

- [`test_dump_load_with_rmr`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_cross_meta.sh#L33)

## scripts/command/format.sh（6）

- [`test_format_sftp_object`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/format.sh#L162)
- [`test_format_cifs_objbench_matrix`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/format.sh#L197)
- [`test_format_smb_object_alias`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/format.sh#L235)
- [`test_format_cifs_sync_consistency`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/format.sh#L261)
- [`test_format_cifs_object_recovery`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/format.sh#L306)
- [`test_format_cifs_gateway_read_write`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/format.sh#L347)

## scripts/command/fsck.sh（5）

- [`test_fix_nlink`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/fsck.sh#L9)
- [`test_sync_dir_stat`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/fsck.sh#L30)
- [`test_fsck_with_random_test`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/fsck.sh#L52)
- [`test_fsck_delete_object`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/fsck.sh#L64)
- [`test_sync_dir_df`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/fsck.sh#L83)

## scripts/command/gateway-random.sh（2）

- [`test_run_example`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway-random.sh#L50)
- [`test_run_all`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway-random.sh#L56)

## scripts/command/gateway.sh（10）

- [`test_user_management`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L47)
- [`test_group_management`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L88)
- [`test_mult_gateways_set_group`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L127)
- [`test_user_svcacct_add`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L157)
- [`test_user_admin_svcacct_add`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L180)
- [`test_user_sts`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L202)
- [`test_ro_gateway`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L244)
- [`test_bucket_name`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L262)
- [`test_bucket_name_ignored_with_multi_buckets`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L294)
- [`test_bucket_name_validation`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh#L316)

## scripts/command/gc.sh（3）

- [`test_delay_delete_slice_after_compaction`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gc.sh#L13)
- [`test_gc_trash_slices`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gc.sh#L31)
- [`test_gc_trash_files`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gc.sh#L43)

## scripts/command/graceful_upgrade.sh（7）

- [`test_kill_mount_process`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/graceful_upgrade.sh#L28)
- [`test_update_non_fuse_option`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/graceful_upgrade.sh#L68)
- [`test_update_on_failure`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/graceful_upgrade.sh#L86)
- [`test_update_on_fio`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/graceful_upgrade.sh#L102)
- [`test_update_fuse_option`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/graceful_upgrade.sh#L123)
- [`test_update_from_old_version`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/graceful_upgrade.sh#L145)
- [`test_update_on_fstab`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/graceful_upgrade.sh#L167)

## scripts/command/info.sh（1）

- [`test_info_big_file`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/info.sh#L11)

## scripts/command/interface.sh（2）

- [`test_list_large_dir`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/interface.sh#L9)
- [`test_deep_nested_dirs`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/interface.sh#L29)

## scripts/command/mount.sh（41）

- [`test_sort_dir`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L10)
- [`test_negative_dir`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L47)
- [`test_redis_client_cache`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L83)
- [`test_check_storage`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L108)
- [`test_capabilities`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L123)
- [`test_all_squash`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L160)
- [`test_umask`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L213)
- [`test_close_to_open1`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L240)
- [`test_colse_to_open2`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L263)
- [`test_redis_attr_consistency_chmod`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L300)
- [`test_redis_attr_consistency_chown`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L341)
- [`test_redis_attr_consistency_mtime`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L375)
- [`test_redis_attr_consistency_xattr`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L405)
- [`test_redis_attr_consistency_truncate`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L443)
- [`test_redis_attr_consistency_multipoint`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L473)
- [`test_redis_attr_consistency_heavy`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L529)
- [`test_sm4gcm_encrypt_basic`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L689)
- [`test_sm4gcm_encrypt_with_passphrase`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L709)
- [`test_sm4gcm_encrypt_large_files`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L732)
- [`test_sm4gcm_overwrite_and_truncate`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L757)
- [`test_sm4gcm_encrypt_with_compress`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L791)
- [`test_sm4gcm_two_mounts_consistency`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L820)
- [`test_encrypt_algo_comparison`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L849)
- [`test_sm4gcm_wrong_passphrase`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L893)
- [`test_sm4gcm_missing_passphrase`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L910)
- [`test_sm4gcm_invalid_algo`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L928)
- [`test_sm4gcm_rsa_key_with_sm4gcm_algo`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L942)
- [`test_sm4gcm_sm2_key_with_aes_algo`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L958)
- [`test_sm4gcm_data_not_plaintext_in_storage`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L982)
- [`test_skip_trash_basic`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1011)
- [`test_skip_trash_inherit`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1049)
- [`test_skip_trash_rename_overwrite`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1106)
- [`test_skip_trash_remove_flag`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1150)
- [`test_skip_trash_without_ioctl`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1206)
- [`test_hide_internal`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1225)
- [`test_network_interfaces`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1273)
- [`test_meta_password_file`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1326)
- [`test_meta_password_file_precedence`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1360)
- [`test_meta_password_file_nonexistent`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1394)
- [`test_readdir_plus_auto`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1419)
- [`test_sort_dir_readdirplus`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh#L1473)

## scripts/command/quota.sh（22）

- [`test_total_capacity`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L14)
- [`test_total_inodes`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L44)
- [`test_nested_dir`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L76)
- [`test_remove_and_restore`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L102)
- [`test_dir_capacity`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L140)
- [`test_dir_inodes`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L171)
- [`test_sub_dir`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L205)
- [`test_dump_load`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L236)
- [`test_hard_link`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L266)
- [`test_check_and_repair_quota`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L285)
- [`test_user_group_quota_set_get_list_delete`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L477)
- [`test_uid_quota_check_on_write_and_truncate`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L502)
- [`test_gid_quota_check_on_write`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L528)
- [`test_gid_quota_usage_after_chown_then_set`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L544)
- [`test_gid_quota_transfer_by_chgrp_only`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L577)
- [`test_uid_gid_quota_same_file_interaction`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L603)
- [`test_quota_list_gid_filter_regression`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L646)
- [`test_chown_transfer_user_group_quota`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L671)
- [`test_set_quota_by_username`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L697)
- [`test_quota_list_uid_filter_regression`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L711)
- [`test_quota_uid_path_global_combo`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L1024)
- [`test_user_group_membership_quota`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L1130)

## scripts/command/random.sh（2）

- [`test_run_examples`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/random.sh#L31)
- [`test_run_all`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/random.sh#L38)

## scripts/command/tier.sh（34）

- [`test_tier_delete_bucket_after_cleanup_exit`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L686)
- [`test_tier_list_and_file_set_conversion`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L706)
- [`test_tier_config_all_storage_classes`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L736)
- [`test_tier_dir_recursive_and_non_recursive`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L762)
- [`test_tier_clone_after_dir_set`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L842)
- [`test_tier_change_mapping_after_set`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L862)
- [`test_tier_invalid_mapping_reapply`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L886)
- [`test_tier_invalid_storage_class`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L921)
- [`test_tier_config_change_then_set`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L948)
- [`test_tier_mixed_tree_reapply_after_mapping_change`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L978)
- [`test_tier_glacier_deep_archive_restore`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1007)
- [`test_tier_overwrite_after_recursive_set`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1043)
- [`test_tier_reset_to_zero`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1089)
- [`test_tier_overwrite_roundtrip`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1131)
- [`test_tier_truncate_and_append_after_set`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1185)
- [`test_tier_kernel_writeback_cache_setattr`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1225)
- [`test_tier_mixed_tree_partial_overwrite`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1262)
- [`test_tier_writeback_set_before_upload`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1319)
- [`test_tier_writeback_write_then_set`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1360)
- [`test_tier_writeback_mixed_ops`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1384)
- [`test_tier_remount_during_large_write`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1480)
- [`test_tier_tag_config`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1551)
- [`test_tier_tag_list`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1585)
- [`test_tier_tag_info`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1610)
- [`test_tier_tag_format_validation`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1647)
- [`test_tier_tag_object_tagging`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1674)
- [`test_tier_tag_force_update`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1709)
- [`test_tier_tag_recursive_set`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1744)
- [`test_tier_tag_inherit_on_write`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1776)
- [`test_tier_tag_change_mapping`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1812)
- [`test_tier_reload_no_churn_with_tags`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1841)
- [`test_tier_reload_no_churn_without_tags`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1864)
- [`test_tier_reload_no_churn_on_file_ops`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1872)
- [`test_tier_reload_no_churn_after_remount`](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh#L1894)
