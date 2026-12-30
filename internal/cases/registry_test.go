package cases

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func minimalDefinition(id string) []byte {
	return []byte(fmt.Sprintf(`version: 1
id: %s
name: Example
description: Example definition.
category: filesystem-function
run_level: smoke
tags: [example]
parameters: {}
steps:
  - id: read
    actor: client1
    description: Read data.
    checks: [content]
limitations: [No fault coverage.]
`, id))
}

func noopHandler(context.Context, *CaseContext) error { return nil }

func TestContractDigestSeparatesBehaviorFromProse(t *testing.T) {
	r := withBehaviorRevision(singleRegistration(noopHandler), 1)
	const id = "fs.example"
	load := func(raw string, reg Registration) Case {
		t.Helper()
		fsys := fstest.MapFS{"definitions/fs/example.yaml": {Data: []byte(raw)}}
		catalog, err := LoadCatalog(fsys, map[string]Registration{id: reg})
		if err != nil {
			t.Fatal(err)
		}
		return catalog[0]
	}
	original := string(minimalDefinition(id))
	baseline := load(original, r)
	for _, expect := range []string{"完整内容应匹配", "读回的文件应与预期内容一致"} {
		annotated := load(strings.Replace(original, "[content]", "[{id: content, expect: "+expect+"}]", 1), r)
		if annotated.DefinitionDigest == baseline.DefinitionDigest || annotated.ContractDigest != baseline.ContractDigest {
			t.Fatal("changing only the check expectation must change only the YAML digest")
		}
	}
	edited := load(strings.ReplaceAll(original, "Read data.", "Read the file."), r)
	if edited.DefinitionDigest == baseline.DefinitionDigest || baseline.ContractDigest == "" || edited.ContractDigest != baseline.ContractDigest {
		t.Fatal("editing a step description must change only the source digest")
	}
	for _, input := range []struct {
		change       string
		source       string
		registration Registration
	}{
		{"parameter", strings.ReplaceAll(original, "parameters: {}", "parameters: {size: 4MiB}"), r},
		{"required check", strings.ReplaceAll(original, "checks: [content]", "checks: [length]"), r},
		{"handler behavior", original, withBehaviorRevision(r, 2)},
		{"execution requirements", original, withBehaviorRevision(pairRegistration(noopHandler), 1)},
	} {
		if load(input.source, input.registration).ContractDigest == baseline.ContractDigest {
			t.Errorf("%s did not invalidate prior evidence", input.change)
		}
	}
}

func TestLoadCatalogBindsSortedDefinitionsAndDigests(t *testing.T) {
	a, b := minimalDefinition("fs.a"), minimalDefinition("fs.b")
	fsys := fstest.MapFS{"definitions/fs/z.yaml": {Data: b}, "definitions/fs/a.yaml": {Data: a}}
	got, err := LoadCatalog(fsys, map[string]Registration{"fs.a": singleRegistration(noopHandler), "fs.b": singleRegistration(noopHandler)})
	if err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(a))
	if len(got) != 2 || got[0].ID != "fs.a" || got[1].ID != "fs.b" || got[0].DefinitionDigest != digest || got[0].Spec.Required[0] != "content" {
		t.Fatalf("catalog=%+v", got)
	}
}

func TestLoadCatalogRejectsDefinitionHandlerMismatch(t *testing.T) {
	a := minimalDefinition("fs.a")
	tests := map[string]struct {
		fsys     fstest.MapFS
		handlers map[string]Registration
	}{
		"duplicate definition": {fstest.MapFS{"definitions/fs/a.yaml": {Data: a}, "definitions/fs/b.yaml": {Data: a}}, map[string]Registration{"fs.a": singleRegistration(noopHandler)}},
		"missing handler":      {fstest.MapFS{"definitions/fs/a.yaml": {Data: a}}, map[string]Registration{}},
		"orphan handler":       {fstest.MapFS{"definitions/fs/a.yaml": {Data: a}}, map[string]Registration{"fs.a": singleRegistration(noopHandler), "fs.b": singleRegistration(noopHandler)}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadCatalog(tc.fsys, tc.handlers); err == nil {
				t.Fatal("invalid registry accepted")
			}
		})
	}
}

func TestEmbeddedCatalogHasStableCaseIDs(t *testing.T) {
	want := []string{
		"meta.unlink_unlink_race", "meta.rename_rename_race", "meta.rmdir_rmdir_race", "meta.rename_create_race", "meta.unlink_recreate_race", "meta.link_unlink_race", "meta.chmod_access_race", "meta.xattr_update_race",
		"cache.remote_group_isolation", "cache.layered_peer_handoff", "cache.remote_node_reuse", "cache.remote_lazy_reuse", "cache.remote_peer_handoff", "cache.remote_path_isolation", "cache.layered_path_isolation", "cache.refresh_remote_cycles", "cache.refresh_layered_cycles", "cache.refresh_local_cycles", "cache.refresh_local_overwrite", "cache.refresh_local_recreate", "cache.refresh_writeback_shorten", "cache.refresh_writeback_replace", "cache.refresh_remote_shorten", "cache.refresh_remote_replace", "cache.refresh_layered_recreate", "cache.refresh_layered_replace", "cache.layered_read", "cache.joint_remote_capacity_cycle", "cache.joint_remote_node_read", "cache.joint_remote_writeback_pending_restart", "cache.joint_remote_writeback_flushed_restart",
		"cache.joint_remote_fill_write_read", "cache.joint_remote_lazy_fill_read", "cache.joint_remote_repeated_hit", "cache.joint_remote_direct_read", "cache.joint_remote_remount_persistence", "cache.joint_remote_writeback_flush", "cache.joint_remote_overwrite_refresh", "cache.joint_remote_truncate_refresh", "cache.joint_remote_rename_visibility", "cache.joint_remote_delete_recreate",
		"metadata.cross_client_manifest_10k", "data.hardlink_inode_coherence", "data.symlink_semantics", "xattr.lifecycle_matrix", "xattr.cross_client_visibility", "xattr.namespace_mutation_matrix", "xattr.unlink_recreate_isolation", "xattr.large_value_boundary",
		"mount_subdir.bidirectional_visibility", "mount_subdir.remount_persistence",
		"quota.fs_capacity_boundary", "quota.fs_inode_boundary", "quota.subdir_capacity_inode_matrix", "quota.mutation_reclaim_matrix", "quota.cross_directory_move_accounting", "dirstat.basic_delta_matrix", "dirstat.rename_accounting", "dirstat.recursive_reconcile", "warmup.directory_filelist_matrix", "trash.delete_restore_integrity",
		"cache.local_expire_refill", "cache.joint_remote_expire_refill", "cache.local_hot_overwrite", "cache.local_hot_append", "cache.local_hot_truncate", "cache.local_hot_unlink_recreate", "cache.local_hot_rename_recreate",
		"cache.local_disk_read", "cache.local_disk_writeback_read", "cache.local_stage_remote_fill_false_cto_read", "cache.local_stage_remote_fill_false_writeback_read",
		"cache.local_stage_remote_fill_true_cto_read", "cache.local_stage_remote_fill_true_writeback_read", "cache.no_cache_read", "cache.remote_read",
		"cache.member_outage_overwrite_visibility", "cache.member_outage_read", "cache.remote_read_fill_false", "cache.remote_writeback_read", "cache_node.member_delete", "cache_node.member_leave",
		"cache_node.member_list", "cache_node.member_unlock", "cache_node.member_weight", "cache_node.sigkill_restart",
		"cache_node.sigterm_restart", "cache_node.start_args", "cache_node.start_conf", "cache_node.start_mixed", "data.append_visibility", "data.chunk_boundary_partial_overwrite", "data.chunk_remote_first", "data.size_boundary_transitions", "data.truncate_append_handoff", "data.seeded_truncate_mix", "data.random_overwrite_remount", "data.random_overwrite_drained", "data.chunk_cache_matrix",
		"cache_node.multi_cache_dirs_initialization", "cache_node.multi_dir_size_ratio_initialization", "cache_node.multi_dir_independent_status", "cache_node.capacity_ratio_configuration",
		"cache_node.free_space_threshold_10pct", "cache_node.free_space_threshold_5pct",
		"data.close_only_crash_diagnostic", "data.close_to_open_append_visibility", "data.close_to_open_chunk_visibility", "data.close_to_open_extend_visibility",
		"data.close_to_open_overwrite_visibility", "data.close_to_open_shrink_visibility", "data.close_to_open_visibility", "data.disjoint_pwrite",
		"data.fdatasync_open_crash_recovery", "data.fsync_crash_recovery", "data.fsync_visibility", "data.generation_invalidation_matrix", "data.generation_first_open", "cache.writeback_hot_mutation", "cache.writeback_suffix", "data.multi_reader_visibility",
		"data.open_unsynced_crash_diagnostic", "data.overwrite", "data.overwrite_visibility", "data.remote_cache_overwrite_visibility",
		"data.remote_shared_cache_overwrite_visibility", "data.remount_persistence", "data.serial_strict_matrix", "data.size_transition_matrix", "data.sparse_seek_write", "data.truncate_append_continuous_visibility", "data.truncate_append_visibility",
		"data.truncate_extend_zero_fill", "data.truncate_visibility", "data.unlink_open_fd", "data.unlink_recreate_visibility", "data.write_during_read_consistency", "data.overwrite_reopen_visibility", "data.rename_open_fd_persistence", "data.truncate_open_fd_visibility", "data.hardlink_open_fd_lifecycle",
		"data.two_writer_truncate_append", "data.writeback_recreate_inode", "data.writeback_rename_held_fd", "data.writeback_rename_publish", "data.writeback_remote_persistence", "data.writeback_restart_recovery", "data.writeback_stale_stage_no_replay", "fs.smoke", "meta.batch_namespace_visibility",
		"meta.deep_path_functionality", "meta.directory_tree_rename_visibility", "meta.negative_dentry_create_publish", "meta.negative_dentry_rename_publish",
		"meta.readdir_mutation", "meta.remote_metadata_matrix", "meta.readdir_pagination_large_dir", "meta.remote_cache_rename_overwrite_atomicity", "meta.rename_overwrite_atomicity",
		"meta.rename_recreate_old_visibility", "meta.rename_visibility", "meta.single_dir_create_visibility",
		"metadata.ctime_cross_client", "metadata.mtime_cross_client", "metadata.directory_attr_roundtrip", "metadata.rename_overwrite_identity", "metadata.unlink_recreate_identity",
		"metadata.readdir_stat_manifest_consistency", "metadata.three_client_convergence", "metadata.permission_change_visibility",
		"xattr.rename_preservation", "xattr.cross_directory_move_preservation", "xattr.truncate_preservation", "xattr.hardlink_inode_sharing",
		"mount_subdir.nested_mapping", "mount_subdir.rename_boundary_visibility",
		"metadata.rsync_incremental", "metadata.rsync_small_file_dataset", "metadata.tar_backup_restore",
		"data.held_reopen_first", "data.fsync_open_sample", "data.writeback_close_history",
		"io.mmap_msync", "io.mmap_truncate",
		"io.direct_buffered", "io.fallocate_extend", "io.fallocate_keep_size", "io.punch_hole", "io.zero_range", "io.zero_range_keep_size",
		"io.random_write_sequential_read", "io.random_write_peer_read", "io.parallel_files_single", "io.parallel_files_triple",
		"io.request_sizes_single", "io.request_sizes_triple", "io.large_requests_single", "io.large_requests_triple",
		"io.random_reopen_hot", "io.random_reopen_cold", "io.random_reopen_quiet", "io.mixed_files_direct", "io.mixed_partitions", "io.rotate_direct",
		"io.sequential_write_random_read", "io.random_write_random_read", "io.sequential_mixed", "io.random_mixed",
		"meta.exclusive_create_race", "fs.open_offsets_eof", "data.rename_held_write", "data.reopen_sample", "data.reopen_quiet", "meta.publish_peer_changes", "meta.rename_unlink_race", "meta.rmdir_create_race", "fs.hardlink_failure_integrity", "fs.metadata_single", "fs.metadata_errno", "meta.directory_reuse_visibility", "meta.cross_parent_subtree", "metadata.group_mask", "metadata.setgid_directory", "metadata.creation_mask", "metadata.alias_permission", "metadata.replace_permission", "metadata.denied_mutations", "fs.rename_nonempty_integrity", "data.overlap_ranges", "data.overwrite_read_race", "data.shrink_read_race", "data.regrow_cycles", "data.seeded_boundary_patches", "data.shrink_sparse_patch", "data.seam_handoff", "data.empty_peer_rewrite", "data.linked_name_reuse", "data.replace_linked_pair", "data.rotate_then_patch", "data.same_page_writes", "data.truncate_patch_cycles", "data.alias_patch_refresh", "data.shrink_prefix_race", "data.replace_alias_race", "data.recreate_dual_write", "data.sliding_handoff", "data.deep_tree_move", "data.mixed_seam_swap", "data.mixed_tail_handoff", "data.sync_rename_close", "data.sparse_double_seam", "data.negative_alias_publish", "data.held_alias_rename", "data.alias_append_after_cut", "data.fdatasync_replace", "data.chunk_cut_regrow", "data.writer_return", "data.replace_held_updates", "data.recreate_held_updates", "data.fsync_two_readers", "meta.warm_exclusive_create", "meta.mkdir_race", "meta.file_directory_race", "meta.parallel_create_unlink", "meta.parallel_rename", "meta.cross_parent_replace_read", "meta.cross_parent_reuse", "meta.publish_add", "meta.publish_delete", "meta.publish_edit", "meta.publish_positive", "meta.publish_negative", "meta.publish_first", "meta.swap_plain", "meta.swap_local", "meta.swap_layered", "data.hot_replace", "data.hot_replace_held", "data.overlap_serial", "data.pwrite_history", "meta.rename_overwrite_strict", "fs.name_byte_boundary", "fs.symlink_failure_lifecycle", "meta.replace_open_snapshot", "metadata.directory_access_cycle", "fs.cross_parent_lifecycle", "fs.directory_failure_integrity", "meta.unlink_open_race", "metadata.access_revocation",
		"fs.failed_operations_preserve_state", "data.unlink_recreate_immediate", "data.manifest_first_read",
		"meta.directory_publish_cold", "meta.directory_publish_participant", "meta.warm_tree_replacement", "metadata.rsync_directory_mtime",
		"io.block_size_integrity_matrix", "io.random_sequential_pattern_matrix",
	}
	// New reusable cases need no Go registration. Still require every existing
	// ID, a sorted unique catalog, and a fully bound definition for each entry.
	var ids []string
	for _, c := range Catalog() {
		if c.Definition.ID != c.ID || len(c.DefinitionDigest) != 64 || strings.TrimSpace(c.Definition.Description) == "" || c.Run == nil {
			t.Errorf("incomplete definition %s", c.ID)
		}
		if len(ids) > 0 && ids[len(ids)-1] >= c.ID {
			t.Fatalf("unsorted or duplicate case %s", c.ID)
		}
		if !slices.Contains(want, c.ID) && !c.Reusable() {
			t.Errorf("unreviewed custom handler %s", c.ID)
		}
		ids = append(ids, c.ID)
	}
	for _, id := range want {
		if _, ok := slices.BinarySearch(ids, id); !ok {
			t.Errorf("missing case %s", id)
		}
	}
}
