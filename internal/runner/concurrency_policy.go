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
	unreviewedReason        isolationReason = "Unreviewed"
)

var (
	parallelPolicy          = casePolicy{Mode: parallelMode}
	sharedObservationPolicy = casePolicy{Mode: runAloneMode, Reason: sharedObservationReason}
	clientLifecyclePolicy   = casePolicy{Mode: runAloneMode, Reason: clientLifecycleReason}
	cacheLifecyclePolicy    = casePolicy{Mode: runAloneMode, Reason: cacheLifecycleReason}
	unreviewedPolicy        = casePolicy{Mode: runAloneMode, Reason: unreviewedReason}
)

type policyKey struct {
	id      string
	version int
}

// Every known testCase is explicit. A new or changed definition defaults to exclusive.
var casePolicies = map[policyKey]casePolicy{
	{"data.truncate_append_continuous_visibility", 1}:     unreviewedPolicy,
	{"cache.joint_remote_fill_write_read", 1}:             cacheLifecyclePolicy,
	{"cache.joint_remote_lazy_fill_read", 1}:              cacheLifecyclePolicy,
	{"cache.joint_remote_repeated_hit", 1}:                cacheLifecyclePolicy,
	{"cache.joint_remote_direct_read", 1}:                 cacheLifecyclePolicy,
	{"cache.joint_remote_remount_persistence", 1}:         cacheLifecyclePolicy,
	{"cache.joint_remote_writeback_flush", 1}:             cacheLifecyclePolicy,
	{"cache.joint_remote_overwrite_refresh", 1}:           cacheLifecyclePolicy,
	{"cache.joint_remote_truncate_refresh", 1}:            cacheLifecyclePolicy,
	{"cache.joint_remote_rename_visibility", 1}:           cacheLifecyclePolicy,
	{"cache.joint_remote_delete_recreate", 1}:             cacheLifecyclePolicy,
	{"io.block_size_integrity_matrix", 1}:                 unreviewedPolicy,
	{"io.random_sequential_pattern_matrix", 1}:            unreviewedPolicy,
	{"mount_subdir.nested_mapping", 1}:                    unreviewedPolicy,
	{"mount_subdir.rename_boundary_visibility", 1}:        unreviewedPolicy,
	{"xattr.rename_preservation", 1}:                      unreviewedPolicy,
	{"xattr.cross_directory_move_preservation", 1}:        unreviewedPolicy,
	{"xattr.truncate_preservation", 1}:                    unreviewedPolicy,
	{"xattr.hardlink_inode_sharing", 1}:                   unreviewedPolicy,
	{"metadata.readdir_stat_manifest_consistency", 1}:     unreviewedPolicy,
	{"metadata.three_client_convergence", 1}:              unreviewedPolicy,
	{"metadata.permission_change_visibility", 1}:          unreviewedPolicy,
	{"metadata.ctime_cross_client", 1}:                    unreviewedPolicy,
	{"metadata.mtime_cross_client", 1}:                    unreviewedPolicy,
	{"metadata.directory_attr_roundtrip", 1}:              unreviewedPolicy,
	{"metadata.rename_overwrite_identity", 1}:             unreviewedPolicy,
	{"metadata.unlink_recreate_identity", 1}:              unreviewedPolicy,
	{"data.write_during_read_consistency", 1}:             unreviewedPolicy,
	{"data.rename_open_fd_persistence", 1}:                unreviewedPolicy,
	{"data.truncate_open_fd_visibility", 1}:               unreviewedPolicy,
	{"data.hardlink_open_fd_lifecycle", 1}:                unreviewedPolicy,
	{"metadata.cross_client_manifest_10k", 1}:             unreviewedPolicy,
	{"data.hardlink_inode_coherence", 1}:                  unreviewedPolicy,
	{"data.symlink_semantics", 1}:                         unreviewedPolicy,
	{"xattr.lifecycle_matrix", 1}:                         unreviewedPolicy,
	{"xattr.cross_client_visibility", 1}:                  unreviewedPolicy,
	{"xattr.namespace_mutation_matrix", 1}:                unreviewedPolicy,
	{"xattr.unlink_recreate_isolation", 1}:                unreviewedPolicy,
	{"xattr.large_value_boundary", 1}:                     unreviewedPolicy,
	{"mount_subdir.bidirectional_visibility", 1}:          unreviewedPolicy,
	{"mount_subdir.remount_persistence", 1}:               clientLifecyclePolicy,
	{"quota.fs_capacity_boundary", 1}:                     unreviewedPolicy,
	{"quota.fs_inode_boundary", 1}:                        unreviewedPolicy,
	{"quota.subdir_capacity_inode_matrix", 1}:             unreviewedPolicy,
	{"quota.mutation_reclaim_matrix", 1}:                  unreviewedPolicy,
	{"quota.cross_directory_move_accounting", 1}:          unreviewedPolicy,
	{"dirstat.basic_delta_matrix", 1}:                     unreviewedPolicy,
	{"dirstat.rename_accounting", 1}:                      unreviewedPolicy,
	{"dirstat.recursive_reconcile", 1}:                    unreviewedPolicy,
	{"warmup.directory_filelist_matrix", 1}:               unreviewedPolicy,
	{"trash.delete_restore_integrity", 1}:                 unreviewedPolicy,
	{"cache.member_outage_overwrite_visibility", 1}:       cacheLifecyclePolicy,
	{"cache.member_outage_read", 1}:                       cacheLifecyclePolicy,
	{"cache_node.start_conf", 1}:                          cacheLifecyclePolicy,
	{"cache_node.member_list", 1}:                         cacheLifecyclePolicy,
	{"cache_node.member_weight", 1}:                       cacheLifecyclePolicy,
	{"cache_node.member_unlock", 1}:                       cacheLifecyclePolicy,
	{"cache_node.member_leave", 1}:                        cacheLifecyclePolicy,
	{"cache_node.member_delete", 1}:                       cacheLifecyclePolicy,
	{"cache_node.sigterm_restart", 1}:                     cacheLifecyclePolicy,
	{"cache_node.sigkill_restart", 1}:                     cacheLifecyclePolicy,
	{"cache_node.multi_cache_dirs_initialization", 1}:     cacheLifecyclePolicy,
	{"cache_node.multi_dir_size_ratio_initialization", 1}: cacheLifecyclePolicy,
	{"cache_node.multi_dir_independent_status", 1}:        cacheLifecyclePolicy,
	{"cache_node.capacity_ratio_configuration", 1}:        cacheLifecyclePolicy,
	{"cache_node.free_space_threshold_10pct", 1}:          cacheLifecyclePolicy,
	{"cache_node.free_space_threshold_5pct", 1}:           cacheLifecyclePolicy,

	{"data.multi_reader_visibility", 1}:         parallelPolicy,
	{"data.writeback_stale_stage_no_replay", 1}: clientLifecyclePolicy,
	{"data.serial_strict_matrix", 1}:            unreviewedPolicy,
	{"data.size_transition_matrix", 1}:          unreviewedPolicy,
	{"data.generation_invalidation_matrix", 1}:  clientLifecyclePolicy,
	{"data.chunk_cache_matrix", 1}:              unreviewedPolicy,
	{"data.writeback_rename_publish", 1}:        unreviewedPolicy,
	{"data.writeback_rename_held_fd", 1}:        unreviewedPolicy,
	{"data.writeback_recreate_inode", 1}:        unreviewedPolicy,
	{"data.two_writer_truncate_append", 1}:      clientLifecyclePolicy,
	{"meta.remote_metadata_matrix", 1}:          unreviewedPolicy,
	{"data.unlink_open_fd", 1}:                  parallelPolicy,
	{"data.sparse_seek_write", 1}:               parallelPolicy,
	{"data.disjoint_pwrite", 1}:                 parallelPolicy,
	{"meta.readdir_mutation", 1}:                parallelPolicy,
	{"meta.readdir_pagination_large_dir", 1}:    unreviewedPolicy,
	{"data.close_only_crash_diagnostic", 1}:     clientLifecyclePolicy,
	{"data.open_unsynced_crash_diagnostic", 1}:  clientLifecyclePolicy,
	{"data.close_to_open_shrink_visibility", 1}: unreviewedPolicy,
	{"data.close_to_open_extend_visibility", 1}: unreviewedPolicy,
	{"data.close_to_open_append_visibility", 1}: unreviewedPolicy,
	{"data.close_to_open_chunk_visibility", 1}:  unreviewedPolicy,

	{"fs.smoke", 1}:       parallelPolicy,
	{"data.overwrite", 1}: parallelPolicy,
	// Audited namespace-only handlers use the per-Case InstanceID root and
	// neither observe global metrics nor change client/service lifecycle.
	{"data.append_visibility", 1}:                             parallelPolicy,
	{"data.fsync_visibility", 1}:                              parallelPolicy,
	{"data.close_to_open_visibility", 1}:                      parallelPolicy,
	{"data.close_to_open_overwrite_visibility", 1}:            unreviewedPolicy,
	{"data.overwrite_visibility", 1}:                          parallelPolicy,
	{"data.unlink_recreate_visibility", 1}:                    parallelPolicy,
	{"data.truncate_append_visibility", 1}:                    parallelPolicy,
	{"data.truncate_visibility", 1}:                           parallelPolicy,
	{"data.truncate_extend_zero_fill", 1}:                     parallelPolicy,
	{"data.remount_persistence", 1}:                           clientLifecyclePolicy,
	{"data.fsync_crash_recovery", 1}:                          clientLifecyclePolicy,
	{"data.fdatasync_open_crash_recovery", 1}:                 clientLifecyclePolicy,
	{"data.chunk_boundary_partial_overwrite", 1}:              clientLifecyclePolicy,
	{"data.writeback_restart_recovery", 1}:                    clientLifecyclePolicy,
	{"data.writeback_remote_persistence", 1}:                  clientLifecyclePolicy,
	{"meta.negative_dentry_create_publish", 1}:                parallelPolicy,
	{"meta.single_dir_create_visibility", 1}:                  parallelPolicy,
	{"meta.directory_tree_rename_visibility", 1}:              parallelPolicy,
	{"meta.deep_path_functionality", 1}:                       parallelPolicy,
	{"meta.rename_visibility", 1}:                             parallelPolicy,
	{"meta.rename_overwrite_atomicity", 1}:                    parallelPolicy,
	{"meta.batch_namespace_visibility", 1}:                    parallelPolicy,
	{"meta.rename_recreate_old_visibility", 1}:                parallelPolicy,
	{"meta.negative_dentry_rename_publish", 1}:                parallelPolicy,
	{"cache.remote_read", 1}:                                  sharedObservationPolicy,
	{"cache.remote_read_fill_false", 1}:                       sharedObservationPolicy,
	{"cache.no_cache_read", 1}:                                sharedObservationPolicy,
	{"cache.remote_writeback_read", 1}:                        sharedObservationPolicy,
	{"cache.local_disk_read", 1}:                              sharedObservationPolicy,
	{"cache.local_disk_writeback_read", 1}:                    sharedObservationPolicy,
	{"cache.local_stage_remote_fill_false_cto_read", 1}:       sharedObservationPolicy,
	{"cache.local_stage_remote_fill_true_cto_read", 1}:        sharedObservationPolicy,
	{"cache.local_stage_remote_fill_false_writeback_read", 1}: sharedObservationPolicy,
	{"cache.local_stage_remote_fill_true_writeback_read", 1}:  sharedObservationPolicy,
	{"data.remote_cache_overwrite_visibility", 1}:             sharedObservationPolicy,
	{"data.remote_shared_cache_overwrite_visibility", 1}:      sharedObservationPolicy,
	{"meta.remote_cache_rename_overwrite_atomicity", 1}:       sharedObservationPolicy,
}

func policyFor(s cases.Case) casePolicy {
	if policy, ok := casePolicies[policyKey{s.ID, s.Definition.Version}]; ok {
		if policy.valid() {
			return policy
		}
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
	case sharedObservationReason, clientLifecycleReason, cacheLifecycleReason, unreviewedReason:
		return true
	default:
		return false
	}
}
