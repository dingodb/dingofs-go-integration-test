package runner

import "dingofs-test/internal/cases"

type concurrencyMode string
type isolationReason string

type casePolicy struct {
	Mode   concurrencyMode `json:"mode"`
	Reason isolationReason `json:"reason,omitempty"`
}

const (
	parallelMode concurrencyMode = "Parallel"
	runAloneMode concurrencyMode = "RunAlone"

	sharedObservationReason isolationReason = "SharedObservation"
	clientLifecycleReason   isolationReason = "ClientLifecycle"
	cacheLifecycleReason    isolationReason = "CacheLifecycle"
	metadataLoadReason      isolationReason = "MetadataLoad"
	caseExclusiveReason     isolationReason = "CaseExclusive"
	unreviewedReason        isolationReason = "Unreviewed"
)

var (
	parallelPolicy          = casePolicy{Mode: parallelMode}
	sharedObservationPolicy = casePolicy{Mode: runAloneMode, Reason: sharedObservationReason}
	clientLifecyclePolicy   = casePolicy{Mode: runAloneMode, Reason: clientLifecycleReason}
	cacheLifecyclePolicy    = casePolicy{Mode: runAloneMode, Reason: cacheLifecycleReason}
	metadataLoadPolicy      = casePolicy{Mode: runAloneMode, Reason: metadataLoadReason}
	unreviewedPolicy        = casePolicy{Mode: runAloneMode, Reason: unreviewedReason}
)

type policyKey struct {
	id      string
	version int
}

// Serial reviews. Shared-client approvals are owned by cases.ReviewedParallel.
var casePolicies = map[policyKey]casePolicy{
	{"data.held_reopen_first", 2}:          clientLifecyclePolicy,
	{"data.fsync_open_sample", 2}:          clientLifecyclePolicy,
	{"data.writeback_close_history", 2}:    clientLifecyclePolicy,
	{"io.random_write_sequential_read", 2}: unreviewedPolicy,
	{"io.mmap_msync", 2}:                   unreviewedPolicy,
	{"io.mmap_truncate", 2}:                unreviewedPolicy,
	{"io.direct_buffered", 2}:              unreviewedPolicy,
	{"io.fallocate_extend", 2}:             unreviewedPolicy,
	{"io.fallocate_keep_size", 2}:          unreviewedPolicy,
	{"io.punch_hole", 2}:                   unreviewedPolicy,
	{"io.zero_range", 2}:                   unreviewedPolicy,
	{"io.zero_range_keep_size", 2}:         unreviewedPolicy,
	{"io.random_write_peer_read", 2}:       unreviewedPolicy,
	{"io.parallel_files_single", 2}:        unreviewedPolicy,
	{"io.parallel_files_triple", 2}:        unreviewedPolicy,
	{"io.request_sizes_single", 2}:         unreviewedPolicy,
	{"io.request_sizes_triple", 2}:         unreviewedPolicy,
	{"io.large_requests_single", 2}:        unreviewedPolicy,
	{"io.large_requests_triple", 2}:        unreviewedPolicy,
	{"io.random_reopen_hot", 2}:            clientLifecyclePolicy,
	{"io.random_reopen_cold", 2}:           clientLifecyclePolicy,
	{"io.random_reopen_quiet", 2}:          clientLifecyclePolicy,
	{"io.mixed_files_direct", 2}:           unreviewedPolicy,
	{"io.mixed_partitions", 2}:             unreviewedPolicy,
	{"io.rotate_direct", 2}:                unreviewedPolicy,
	{"io.sequential_write_random_read", 2}: unreviewedPolicy,
	{"io.random_write_random_read", 2}:     unreviewedPolicy,
	{"io.sequential_mixed", 2}:             unreviewedPolicy,
	{"io.random_mixed", 2}:                 unreviewedPolicy,
	{"fs.open_offsets_eof", 2}:             unreviewedPolicy,
	{"data.rename_held_write", 2}:          unreviewedPolicy,
	{"data.reopen_sample", 2}:              clientLifecyclePolicy,
	{"data.reopen_quiet", 2}:               clientLifecyclePolicy,
	{"meta.publish_peer_changes", 2}:       unreviewedPolicy,
	{"meta.publish_add", 2}:                unreviewedPolicy,
	{"meta.publish_delete", 2}:             unreviewedPolicy,
	{"meta.publish_edit", 2}:               unreviewedPolicy,
	{"meta.publish_positive", 2}:           unreviewedPolicy,
	{"meta.publish_negative", 2}:           unreviewedPolicy,
	{"meta.publish_first", 2}:              unreviewedPolicy,
	{"meta.swap_plain", 2}:                 unreviewedPolicy,
	{"meta.swap_local", 2}:                 sharedObservationPolicy,
	{"meta.swap_layered", 2}:               sharedObservationPolicy,
	{"data.hot_replace", 2}:                unreviewedPolicy,
	{"data.hot_replace_held", 2}:           unreviewedPolicy,
	{"data.pwrite_history", 2}:             unreviewedPolicy,
	{"meta.rename_overwrite_strict", 2}:    unreviewedPolicy,
	{"data.overlap_serial", 2}:             unreviewedPolicy,

	{"cache.refresh_local_cycles", 2}:      sharedObservationPolicy,
	{"cache.refresh_local_overwrite", 2}:   sharedObservationPolicy,
	{"cache.refresh_local_recreate", 2}:    sharedObservationPolicy,
	{"cache.refresh_writeback_shorten", 2}: sharedObservationPolicy,
	{"cache.refresh_writeback_replace", 2}: sharedObservationPolicy,
	{"cache.remote_group_isolation", 2}:    sharedObservationPolicy,
	{"cache.layered_peer_handoff", 2}:      sharedObservationPolicy,
	{"cache.remote_node_reuse", 2}:         sharedObservationPolicy,
	{"cache.remote_lazy_reuse", 2}:         sharedObservationPolicy,
	{"cache.remote_peer_handoff", 2}:       sharedObservationPolicy,
	{"cache.remote_path_isolation", 2}:     sharedObservationPolicy,
	{"cache.layered_path_isolation", 2}:    sharedObservationPolicy,
	{"cache.refresh_remote_cycles", 2}:     sharedObservationPolicy,
	{"cache.refresh_remote_shorten", 2}:    sharedObservationPolicy,
	{"cache.refresh_remote_replace", 2}:    sharedObservationPolicy,
	{"cache.refresh_layered_cycles", 2}:    sharedObservationPolicy,
	{"cache.refresh_layered_recreate", 2}:  sharedObservationPolicy,
	{"cache.refresh_layered_replace", 2}:   sharedObservationPolicy,

	{"meta.warm_exclusive_create", 2}:     unreviewedPolicy,
	{"meta.mkdir_race", 2}:                unreviewedPolicy,
	{"meta.file_directory_race", 2}:       unreviewedPolicy,
	{"meta.parallel_create_unlink", 2}:    unreviewedPolicy,
	{"meta.parallel_rename", 2}:           unreviewedPolicy,
	{"meta.cross_parent_replace_read", 2}: unreviewedPolicy,
	{"meta.cross_parent_reuse", 2}:        unreviewedPolicy,

	{"data.overlap_ranges", 2}:          unreviewedPolicy,
	{"data.overwrite_read_race", 2}:     unreviewedPolicy,
	{"data.shrink_read_race", 2}:        unreviewedPolicy,
	{"data.regrow_cycles", 2}:           unreviewedPolicy,
	{"data.seeded_boundary_patches", 2}: unreviewedPolicy,
	{"data.shrink_sparse_patch", 2}:     unreviewedPolicy,
	{"data.seam_handoff", 2}:            unreviewedPolicy,
	{"data.empty_peer_rewrite", 2}:      unreviewedPolicy,
	{"data.linked_name_reuse", 2}:       unreviewedPolicy,
	{"data.replace_linked_pair", 2}:     unreviewedPolicy,
	{"data.rotate_then_patch", 2}:       unreviewedPolicy,
	{"data.same_page_writes", 2}:        unreviewedPolicy,
	{"data.truncate_patch_cycles", 2}:   unreviewedPolicy,
	{"data.alias_patch_refresh", 2}:     unreviewedPolicy,
	{"data.shrink_prefix_race", 2}:      unreviewedPolicy,
	{"data.replace_alias_race", 2}:      unreviewedPolicy,
	{"data.recreate_dual_write", 2}:     unreviewedPolicy,
	{"data.sliding_handoff", 2}:         unreviewedPolicy,
	{"data.deep_tree_move", 2}:          unreviewedPolicy,
	{"data.mixed_seam_swap", 2}:         unreviewedPolicy,
	{"data.mixed_tail_handoff", 2}:      unreviewedPolicy,
	{"data.sync_rename_close", 2}:       unreviewedPolicy,
	{"data.sparse_double_seam", 2}:      unreviewedPolicy,
	{"data.negative_alias_publish", 2}:  unreviewedPolicy,
	{"data.held_alias_rename", 2}:       unreviewedPolicy,
	{"data.alias_append_after_cut", 2}:  unreviewedPolicy,
	{"data.fdatasync_replace", 2}:       unreviewedPolicy,
	{"data.chunk_cut_regrow", 2}:        unreviewedPolicy,
	{"data.writer_return", 2}:           unreviewedPolicy,
	{"data.replace_held_updates", 2}:    unreviewedPolicy,
	{"data.recreate_held_updates", 2}:   unreviewedPolicy,
	{"data.fsync_two_readers", 2}:       unreviewedPolicy,

	{"fs.name_byte_boundary", 2}:           unreviewedPolicy,
	{"fs.symlink_failure_lifecycle", 2}:    unreviewedPolicy,
	{"meta.replace_open_snapshot", 2}:      unreviewedPolicy,
	{"metadata.directory_access_cycle", 2}: unreviewedPolicy,

	{"meta.exclusive_create_race", 2}:      unreviewedPolicy,
	{"meta.unlink_unlink_race", 2}:         unreviewedPolicy,
	{"meta.rename_rename_race", 2}:         unreviewedPolicy,
	{"meta.rmdir_rmdir_race", 2}:           unreviewedPolicy,
	{"meta.rename_create_race", 2}:         unreviewedPolicy,
	{"meta.unlink_recreate_race", 2}:       unreviewedPolicy,
	{"meta.link_unlink_race", 2}:           unreviewedPolicy,
	{"meta.chmod_access_race", 2}:          unreviewedPolicy,
	{"meta.xattr_update_race", 2}:          unreviewedPolicy,
	{"meta.rmdir_create_race", 2}:          unreviewedPolicy,
	{"fs.metadata_single", 2}:              unreviewedPolicy,
	{"fs.metadata_errno", 2}:               unreviewedPolicy,
	{"meta.directory_reuse_visibility", 2}: unreviewedPolicy,
	{"fs.hardlink_failure_integrity", 2}:   unreviewedPolicy,
	{"meta.rename_unlink_race", 2}:         unreviewedPolicy,
	{"meta.cross_parent_subtree", 2}:       unreviewedPolicy,
	{"metadata.denied_mutations", 2}:       unreviewedPolicy,
	{"fs.rename_nonempty_integrity", 2}:    unreviewedPolicy,

	{"fs.cross_parent_lifecycle", 2}:      unreviewedPolicy,
	{"meta.unlink_open_race", 2}:          unreviewedPolicy,
	{"metadata.group_mask", 2}:            unreviewedPolicy,
	{"metadata.setgid_directory", 2}:      unreviewedPolicy,
	{"metadata.creation_mask", 2}:         unreviewedPolicy,
	{"metadata.alias_permission", 2}:      unreviewedPolicy,
	{"metadata.replace_permission", 2}:    unreviewedPolicy,
	{"metadata.access_revocation", 2}:     unreviewedPolicy,
	{"fs.directory_failure_integrity", 2}: unreviewedPolicy,

	{"data.manifest_first_read", 2}:                       metadataLoadPolicy,
	{"data.unlink_recreate_immediate", 2}:                 unreviewedPolicy,
	{"fs.failed_operations_preserve_state", 2}:            unreviewedPolicy,
	{"meta.directory_publish_cold", 2}:                    unreviewedPolicy,
	{"meta.directory_publish_participant", 2}:             unreviewedPolicy,
	{"meta.warm_tree_replacement", 2}:                     unreviewedPolicy,
	{"metadata.rsync_directory_mtime", 2}:                 unreviewedPolicy,
	{"data.truncate_append_continuous_visibility", 2}:     unreviewedPolicy,
	{"cache.local_expire_refill", 2}:                      sharedObservationPolicy,
	{"cache.joint_remote_expire_refill", 2}:               cacheLifecyclePolicy,
	{"cache.local_hot_overwrite", 2}:                      sharedObservationPolicy,
	{"cache.local_hot_append", 2}:                         sharedObservationPolicy,
	{"cache.local_hot_truncate", 2}:                       sharedObservationPolicy,
	{"cache.local_hot_unlink_recreate", 2}:                sharedObservationPolicy,
	{"cache.local_hot_rename_recreate", 2}:                sharedObservationPolicy,
	{"cache.layered_read", 2}:                             sharedObservationPolicy,
	{"cache.joint_remote_capacity_cycle", 2}:              cacheLifecyclePolicy,
	{"cache.joint_remote_node_read", 2}:                   cacheLifecyclePolicy,
	{"cache.joint_remote_writeback_pending_restart", 2}:   cacheLifecyclePolicy,
	{"cache.joint_remote_writeback_flushed_restart", 2}:   cacheLifecyclePolicy,
	{"cache.joint_remote_fill_write_read", 2}:             cacheLifecyclePolicy,
	{"cache.joint_remote_lazy_fill_read", 2}:              cacheLifecyclePolicy,
	{"cache.joint_remote_repeated_hit", 2}:                cacheLifecyclePolicy,
	{"cache.joint_remote_direct_read", 2}:                 cacheLifecyclePolicy,
	{"cache.joint_remote_remount_persistence", 2}:         cacheLifecyclePolicy,
	{"cache.joint_remote_writeback_flush", 2}:             cacheLifecyclePolicy,
	{"cache.joint_remote_overwrite_refresh", 2}:           cacheLifecyclePolicy,
	{"cache.joint_remote_truncate_refresh", 2}:            cacheLifecyclePolicy,
	{"cache.joint_remote_rename_visibility", 2}:           cacheLifecyclePolicy,
	{"cache.joint_remote_delete_recreate", 2}:             cacheLifecyclePolicy,
	{"metadata.rsync_incremental", 2}:                     unreviewedPolicy,
	{"metadata.rsync_small_file_dataset", 2}:              unreviewedPolicy,
	{"metadata.tar_backup_restore", 2}:                    unreviewedPolicy,
	{"io.block_size_integrity_matrix", 2}:                 unreviewedPolicy,
	{"io.random_sequential_pattern_matrix", 2}:            unreviewedPolicy,
	{"mount_subdir.nested_mapping", 2}:                    unreviewedPolicy,
	{"mount_subdir.rename_boundary_visibility", 2}:        unreviewedPolicy,
	{"xattr.rename_preservation", 2}:                      unreviewedPolicy,
	{"xattr.cross_directory_move_preservation", 2}:        unreviewedPolicy,
	{"xattr.truncate_preservation", 2}:                    unreviewedPolicy,
	{"xattr.hardlink_inode_sharing", 2}:                   unreviewedPolicy,
	{"metadata.readdir_stat_manifest_consistency", 2}:     unreviewedPolicy,
	{"metadata.three_client_convergence", 2}:              unreviewedPolicy,
	{"metadata.permission_change_visibility", 2}:          unreviewedPolicy,
	{"metadata.ctime_cross_client", 2}:                    unreviewedPolicy,
	{"metadata.mtime_cross_client", 2}:                    unreviewedPolicy,
	{"metadata.directory_attr_roundtrip", 2}:              unreviewedPolicy,
	{"metadata.rename_overwrite_identity", 2}:             unreviewedPolicy,
	{"metadata.unlink_recreate_identity", 2}:              unreviewedPolicy,
	{"data.write_during_read_consistency", 2}:             unreviewedPolicy,
	{"data.overwrite_reopen_visibility", 2}:               unreviewedPolicy,
	{"data.rename_open_fd_persistence", 2}:                unreviewedPolicy,
	{"data.truncate_open_fd_visibility", 2}:               unreviewedPolicy,
	{"data.hardlink_open_fd_lifecycle", 2}:                unreviewedPolicy,
	{"metadata.cross_client_manifest_10k", 2}:             unreviewedPolicy,
	{"data.hardlink_inode_coherence", 2}:                  unreviewedPolicy,
	{"data.symlink_semantics", 2}:                         unreviewedPolicy,
	{"xattr.lifecycle_matrix", 2}:                         unreviewedPolicy,
	{"xattr.cross_client_visibility", 2}:                  unreviewedPolicy,
	{"xattr.namespace_mutation_matrix", 2}:                unreviewedPolicy,
	{"xattr.unlink_recreate_isolation", 2}:                unreviewedPolicy,
	{"xattr.large_value_boundary", 2}:                     unreviewedPolicy,
	{"mount_subdir.bidirectional_visibility", 2}:          unreviewedPolicy,
	{"mount_subdir.remount_persistence", 2}:               clientLifecyclePolicy,
	{"quota.fs_capacity_boundary", 2}:                     unreviewedPolicy,
	{"quota.fs_inode_boundary", 2}:                        unreviewedPolicy,
	{"quota.subdir_capacity_inode_matrix", 2}:             unreviewedPolicy,
	{"quota.mutation_reclaim_matrix", 2}:                  unreviewedPolicy,
	{"quota.cross_directory_move_accounting", 2}:          unreviewedPolicy,
	{"dirstat.basic_delta_matrix", 2}:                     unreviewedPolicy,
	{"dirstat.rename_accounting", 2}:                      unreviewedPolicy,
	{"dirstat.recursive_reconcile", 2}:                    unreviewedPolicy,
	{"warmup.directory_filelist_matrix", 2}:               unreviewedPolicy,
	{"trash.delete_restore_integrity", 2}:                 unreviewedPolicy,
	{"cache.member_outage_overwrite_visibility", 2}:       cacheLifecyclePolicy,
	{"cache.member_outage_read", 2}:                       cacheLifecyclePolicy,
	{"cache_node.start_conf", 2}:                          cacheLifecyclePolicy,
	{"cache_node.start_args", 2}:                          cacheLifecyclePolicy,
	{"cache_node.start_mixed", 2}:                         cacheLifecyclePolicy,
	{"cache_node.member_list", 2}:                         cacheLifecyclePolicy,
	{"cache_node.member_weight", 2}:                       cacheLifecyclePolicy,
	{"cache_node.member_unlock", 2}:                       cacheLifecyclePolicy,
	{"cache_node.member_leave", 2}:                        cacheLifecyclePolicy,
	{"cache_node.member_delete", 2}:                       cacheLifecyclePolicy,
	{"cache_node.sigterm_restart", 2}:                     cacheLifecyclePolicy,
	{"cache_node.sigkill_restart", 2}:                     cacheLifecyclePolicy,
	{"cache_node.multi_cache_dirs_initialization", 2}:     cacheLifecyclePolicy,
	{"cache_node.multi_dir_size_ratio_initialization", 2}: cacheLifecyclePolicy,
	{"cache_node.multi_dir_independent_status", 2}:        cacheLifecyclePolicy,
	{"cache_node.capacity_ratio_configuration", 2}:        cacheLifecyclePolicy,
	{"cache_node.free_space_threshold_10pct", 2}:          cacheLifecyclePolicy,
	{"cache_node.free_space_threshold_5pct", 2}:           cacheLifecyclePolicy,
	{"data.writeback_stale_stage_no_replay", 2}:           clientLifecyclePolicy,
	{"data.serial_strict_matrix", 2}:                      unreviewedPolicy,
	{"data.size_transition_matrix", 2}:                    unreviewedPolicy,
	{"data.generation_invalidation_matrix", 2}:            clientLifecyclePolicy,
	{"data.generation_first_open", 2}:                     clientLifecyclePolicy,
	{"cache.writeback_hot_mutation", 2}:                   sharedObservationPolicy,
	{"cache.writeback_suffix", 2}:                         sharedObservationPolicy,
	{"data.chunk_remote_first", 2}:                        sharedObservationPolicy,
	{"data.size_boundary_transitions", 2}:                 unreviewedPolicy,
	{"data.truncate_append_handoff", 2}:                   unreviewedPolicy,
	{"data.seeded_truncate_mix", 2}:                       unreviewedPolicy,
	{"data.random_overwrite_remount", 2}:                  clientLifecyclePolicy,
	{"data.random_overwrite_drained", 2}:                  clientLifecyclePolicy,
	{"data.chunk_cache_matrix", 2}:                        unreviewedPolicy,
	{"data.writeback_rename_publish", 2}:                  unreviewedPolicy,
	{"data.writeback_rename_held_fd", 2}:                  unreviewedPolicy,
	{"data.writeback_recreate_inode", 2}:                  unreviewedPolicy,
	{"data.two_writer_truncate_append", 2}:                clientLifecyclePolicy,
	{"meta.remote_metadata_matrix", 2}:                    unreviewedPolicy,
	// v2 creates up to 5000 files under the instance root and checks both
	// directory handles. Keep the clients quiet during the scan. It neither
	// restarts them nor reads service-wide counters.
	{"meta.readdir_pagination_large_dir", 2}:    metadataLoadPolicy,
	{"data.close_only_crash_diagnostic", 2}:     clientLifecyclePolicy,
	{"data.open_unsynced_crash_diagnostic", 2}:  clientLifecyclePolicy,
	{"data.close_to_open_shrink_visibility", 2}: unreviewedPolicy,
	{"data.close_to_open_extend_visibility", 2}: unreviewedPolicy,
	{"data.close_to_open_append_visibility", 2}: unreviewedPolicy,
	{"data.close_to_open_chunk_visibility", 2}:  unreviewedPolicy,
	// Audited namespace-only handlers use the per-Case InstanceID root and
	// neither observe global metrics nor change client/service lifecycle.
	{"data.close_to_open_overwrite_visibility", 2}:            unreviewedPolicy,
	{"data.remount_persistence", 2}:                           clientLifecyclePolicy,
	{"data.fsync_crash_recovery", 2}:                          clientLifecyclePolicy,
	{"data.fdatasync_open_crash_recovery", 2}:                 clientLifecyclePolicy,
	{"data.chunk_boundary_partial_overwrite", 2}:              clientLifecyclePolicy,
	{"data.writeback_restart_recovery", 2}:                    clientLifecyclePolicy,
	{"data.writeback_remote_persistence", 2}:                  clientLifecyclePolicy,
	{"cache.remote_read", 2}:                                  sharedObservationPolicy,
	{"cache.remote_read_fill_false", 2}:                       sharedObservationPolicy,
	{"cache.no_cache_read", 2}:                                sharedObservationPolicy,
	{"cache.remote_writeback_read", 2}:                        sharedObservationPolicy,
	{"cache.local_disk_read", 2}:                              sharedObservationPolicy,
	{"cache.local_disk_writeback_read", 2}:                    sharedObservationPolicy,
	{"cache.local_stage_remote_fill_false_cto_read", 2}:       sharedObservationPolicy,
	{"cache.local_stage_remote_fill_true_cto_read", 2}:        sharedObservationPolicy,
	{"cache.local_stage_remote_fill_false_writeback_read", 2}: sharedObservationPolicy,
	{"cache.local_stage_remote_fill_true_writeback_read", 2}:  sharedObservationPolicy,
	{"data.remote_cache_overwrite_visibility", 2}:             sharedObservationPolicy,
	{"data.remote_shared_cache_overwrite_visibility", 2}:      sharedObservationPolicy,
	{"meta.remote_cache_rename_overwrite_atomicity", 2}:       sharedObservationPolicy,
}

func registeredPolicy(s cases.Case) (casePolicy, bool) {
	if policy, ok := casePolicies[policyKey{s.ID, s.Definition.Version}]; ok {
		return policy, true
	}
	if cases.AllowsParallel(s) {
		return parallelPolicy, true
	}
	if cases.ReviewedParallel(s) {
		return casePolicy{Mode: runAloneMode, Reason: caseExclusiveReason}, true
	}
	return casePolicy{}, false
}

func policyFor(s cases.Case) casePolicy {
	if policy, ok := registeredPolicy(s); ok && policy.valid() {
		return policy
	}
	return unreviewedPolicy
}

func (p casePolicy) valid() bool {
	if p.Mode == parallelMode {
		return p.Reason == ""
	}
	if p.Mode != runAloneMode {
		return false
	}
	switch p.Reason {
	case caseExclusiveReason, sharedObservationReason, clientLifecycleReason, cacheLifecycleReason, metadataLoadReason, unreviewedReason:
		return true
	default:
		return false
	}
}
