package cases

import (
	"dingofs-test/internal/drivers/posix"
	"fmt"
	"strconv"
	"strings"
)

func validateFilesystemSemanticsParameters(d CaseDefinition) (bool, error) {
	if posix.IsAtomicRace(d.ID) || d.ID == posix.RandomWritePeerRead || posix.IsSingleClientIO(d.ID) || IsBasicIO(d.ID) || posix.IsRangeIO(d.ID) || posix.IsRandomReopen(d.ID) || posix.IsTripleIO(d.ID) {
		return true, validateParameterKeys(d)
	}
	switch d.ID {
	case "fs.metadata_single", "fs.metadata_errno", "meta.directory_reuse_visibility", "meta.rmdir_create_race", "fs.hardlink_failure_integrity", "meta.exclusive_create_race", "fs.open_offsets_eof", "data.rename_held_write", "data.reopen_sample", "data.reopen_quiet", "meta.publish_peer_changes", "meta.rename_unlink_race", "meta.cross_parent_subtree", "metadata.group_mask", "metadata.setgid_directory", "metadata.creation_mask", "metadata.alias_permission", "metadata.replace_permission", "metadata.denied_mutations", "fs.rename_nonempty_integrity", "meta.warm_exclusive_create", "meta.mkdir_race", "meta.file_directory_race", "meta.parallel_create_unlink", "meta.parallel_rename", "meta.cross_parent_replace_read", "meta.cross_parent_reuse", "meta.publish_add", "meta.publish_delete", "meta.publish_edit", "meta.publish_positive", "meta.publish_negative", "meta.publish_first", "meta.swap_plain", "meta.swap_local", "meta.swap_layered", "data.hot_replace", "data.hot_replace_held", "data.overlap_serial", "data.pwrite_history", "fs.name_byte_boundary", "fs.symlink_failure_lifecycle", "meta.replace_open_snapshot", "metadata.directory_access_cycle", "fs.cross_parent_lifecycle", "meta.unlink_open_race", "metadata.access_revocation", "fs.directory_failure_integrity", "fs.failed_operations_preserve_state", "metadata.rsync_directory_mtime", "data.manifest_first_read", "meta.directory_publish_cold", "meta.directory_publish_participant", "meta.warm_tree_replacement":
		return true, validateParameterKeys(d)
	case "quota.fs_capacity_boundary", "quota.fs_inode_boundary", "quota.subdir_capacity_inode_matrix", "quota.mutation_reclaim_matrix", "quota.cross_directory_move_accounting", "dirstat.basic_delta_matrix", "dirstat.rename_accounting", "dirstat.recursive_reconcile", "warmup.directory_filelist_matrix", "trash.delete_restore_integrity":
		return true, validateParameterKeys(d)
	case "mount_subdir.bidirectional_visibility", "mount_subdir.remount_persistence", "mount_subdir.nested_mapping", "mount_subdir.rename_boundary_visibility":
		if err := validateParameterKeys(d, "subdir", "version_size"); err != nil {
			return true, err
		}
		if !posix.SafeRelativePath(d.Parameters["subdir"]) {
			return true, fmt.Errorf("invalid safe relative subdir")
		}
		size, err := parseParameterSize(d.Parameters["version_size"])
		if err != nil || size < 1 || size > 16<<20 {
			return true, fmt.Errorf("version_size must be in 1B..16MiB")
		}
		return true, nil
	case "metadata.cross_client_manifest_10k":
		if err := validateParameterKeys(d, "directory", "entry_count"); err != nil {
			return true, err
		}
		if err := validateParameterName(d.Parameters["directory"]); err != nil {
			return true, err
		}
		count, err := strconv.Atoi(d.Parameters["entry_count"])
		if err != nil || count < 1 || count > 10000 {
			return true, fmt.Errorf("entry_count must be in 1..10000")
		}
		return true, nil
	case "data.hardlink_inode_coherence":
		if err := validateParameterKeys(d, "version_size"); err != nil {
			return true, err
		}
		size, err := parseParameterSize(d.Parameters["version_size"])
		if err != nil || size < 1 || size > 16<<20 {
			return true, fmt.Errorf("version_size must be in 1B..16MiB")
		}
		return true, nil
	case "data.symlink_semantics", "xattr.lifecycle_matrix", "xattr.namespace_mutation_matrix", "xattr.unlink_recreate_isolation", "xattr.rename_preservation", "xattr.cross_directory_move_preservation", "xattr.truncate_preservation", "xattr.hardlink_inode_sharing":
		return true, validateParameterKeys(d)
	case "xattr.cross_client_visibility":
		if err := validateParameterKeys(d, "filename", "key"); err != nil {
			return true, err
		}
		if err := validateParameterName(d.Parameters["filename"]); err != nil {
			return true, err
		}
		key := d.Parameters["key"]
		if !strings.HasPrefix(key, "user.") || len(key) <= len("user.") || len(key) > 255 {
			return true, fmt.Errorf("invalid user xattr key")
		}
		return true, nil
	case "xattr.large_value_boundary":
		if err := validateParameterKeys(d, "value_size"); err != nil {
			return true, err
		}
		size, err := parseParameterSize(d.Parameters["value_size"])
		if err != nil || size < 1 || size > 65535 {
			return true, fmt.Errorf("value_size must be in 1..65535 bytes")
		}
		return true, nil
	default:
		return false, nil
	}
}
