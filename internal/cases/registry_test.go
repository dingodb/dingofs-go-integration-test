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
		"cache.layered_read", "cache.joint_remote_node_read", "cache.joint_remote_writeback_pending_restart", "cache.joint_remote_writeback_flushed_restart",
		"cache.joint_remote_fill_write_read", "cache.joint_remote_lazy_fill_read", "cache.joint_remote_repeated_hit", "cache.joint_remote_direct_read", "cache.joint_remote_remount_persistence", "cache.joint_remote_writeback_flush", "cache.joint_remote_overwrite_refresh", "cache.joint_remote_truncate_refresh", "cache.joint_remote_rename_visibility", "cache.joint_remote_delete_recreate",
		"metadata.cross_client_manifest_10k", "data.hardlink_inode_coherence", "data.symlink_semantics", "xattr.lifecycle_matrix", "xattr.cross_client_visibility", "xattr.namespace_mutation_matrix", "xattr.unlink_recreate_isolation", "xattr.large_value_boundary",
		"mount_subdir.bidirectional_visibility", "mount_subdir.remount_persistence",
		"quota.fs_capacity_boundary", "quota.fs_inode_boundary", "quota.subdir_capacity_inode_matrix", "quota.mutation_reclaim_matrix", "quota.cross_directory_move_accounting", "dirstat.basic_delta_matrix", "dirstat.rename_accounting", "dirstat.recursive_reconcile", "warmup.directory_filelist_matrix", "trash.delete_restore_integrity",
		"cache.local_disk_read", "cache.local_disk_writeback_read", "cache.local_stage_remote_fill_false_cto_read", "cache.local_stage_remote_fill_false_writeback_read",
		"cache.local_stage_remote_fill_true_cto_read", "cache.local_stage_remote_fill_true_writeback_read", "cache.no_cache_read", "cache.remote_read",
		"cache.member_outage_overwrite_visibility", "cache.member_outage_read", "cache.remote_read_fill_false", "cache.remote_writeback_read", "cache_node.member_delete", "cache_node.member_leave",
		"cache_node.member_list", "cache_node.member_unlock", "cache_node.member_weight", "cache_node.sigkill_restart",
		"cache_node.sigterm_restart", "cache_node.start_conf", "data.append_visibility", "data.chunk_boundary_partial_overwrite", "data.chunk_cache_matrix",
		"cache_node.multi_cache_dirs_initialization", "cache_node.multi_dir_size_ratio_initialization", "cache_node.multi_dir_independent_status", "cache_node.capacity_ratio_configuration",
		"cache_node.free_space_threshold_10pct", "cache_node.free_space_threshold_5pct",
		"data.close_only_crash_diagnostic", "data.close_to_open_append_visibility", "data.close_to_open_chunk_visibility", "data.close_to_open_extend_visibility",
		"data.close_to_open_overwrite_visibility", "data.close_to_open_shrink_visibility", "data.close_to_open_visibility", "data.disjoint_pwrite",
		"data.fdatasync_open_crash_recovery", "data.fsync_crash_recovery", "data.fsync_visibility", "data.generation_invalidation_matrix", "data.multi_reader_visibility",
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
