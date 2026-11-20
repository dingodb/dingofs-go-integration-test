package runner

import "dingofs-test/internal/cases"

// These namespace handlers require exclusive access to clients within a Group,
// but have no global side effects when Groups lease independent clients. Keep
// this versioned audit separate from the intra-Group case concurrency policy.
var groupNamespaceCases = map[policyKey]bool{
	// Uses only the Group's scoped writer/reader file; does not change service
	// configuration or restart clients. Strict-contract protection is separate.
	{"data.close_to_open_visibility", 1}:         true,
	{"data.multi_reader_visibility", 1}:          true,
	{"data.append_visibility", 1}:                true,
	{"data.fsync_visibility", 1}:                 true,
	{"data.overwrite_visibility", 1}:             true,
	{"data.unlink_recreate_visibility", 1}:       true,
	{"data.truncate_append_visibility", 1}:       true,
	{"data.truncate_visibility", 1}:              true,
	{"data.truncate_extend_zero_fill", 1}:        true,
	{"meta.negative_dentry_create_publish", 1}:   true,
	{"meta.single_dir_create_visibility", 1}:     true,
	{"meta.directory_tree_rename_visibility", 1}: true,
	{"meta.deep_path_functionality", 1}:          true,
	{"meta.rename_visibility", 1}:                true,
	{"meta.rename_overwrite_atomicity", 1}:       true,
	{"meta.batch_namespace_visibility", 1}:       true,
	{"meta.rename_recreate_old_visibility", 1}:   true,
	{"meta.negative_dentry_rename_publish", 1}:   true,
}

func groupCaseIsolated(c cases.Case) bool {
	return policyFor(c) != unreviewedPolicy || groupNamespaceCases[policyKey{c.ID, c.Definition.Version}]
}
