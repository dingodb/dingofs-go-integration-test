package cases

// Approval covers one Case definition version. New and changed Cases run
// alone until reviewed, even when the Group has spare capacity.
var parallelVersions = map[string]int{
	"data.append_visibility":                2,
	"data.close_to_open_visibility":         2,
	"data.disjoint_pwrite":                  2,
	"data.fsync_visibility":                 2,
	"data.multi_reader_visibility":          2,
	"data.overwrite":                        2,
	"data.overwrite_visibility":             2,
	"data.sparse_seek_write":                2,
	"data.truncate_append_visibility":       2,
	"data.truncate_extend_zero_fill":        2,
	"data.truncate_visibility":              2,
	"data.unlink_open_fd":                   2,
	"data.unlink_recreate_visibility":       2,
	"fs.smoke":                              2,
	"meta.batch_namespace_visibility":       2,
	"meta.deep_path_functionality":          2,
	"meta.directory_tree_rename_visibility": 2,
	"meta.negative_dentry_create_publish":   2,
	"meta.negative_dentry_rename_publish":   2,
	"meta.readdir_mutation":                 2,
	"meta.rename_overwrite_atomicity":       2,
	"meta.rename_recreate_old_visibility":   2,
	"meta.rename_visibility":                2,
	"meta.single_dir_create_visibility":     2,
}

// AllowsParallel is shared by planning and execution.
func AllowsParallel(c Case) bool {
	// The existing approvals cover private namespace I/O only. A draft
	// inheriting the same ID/version must not inherit permission to observe
	// counters or operate on shared resources.
	e := c.Execution
	return ReviewedParallel(c) && len(e.Capabilities) == 0 && len(e.CacheMembers) == 0 &&
		e.JointMode == "" && e.AttachedMetricsRole == "" && e.CacheReadProfile == "" &&
		!e.SharedCacheGroup && len(e.RoleCaches) == 0 && c.Definition.Isolation != "exclusive" && c.Definition.Isolation != "fresh" && !c.Definition.FreshClientSession
}

// ReviewedParallel checks the reviewed ID and version before applying any
// additional isolation requested by this definition.
func ReviewedParallel(c Case) bool {
	v, ok := parallelVersions[c.ID]
	return ok && v == c.Definition.Version && !c.Execution.ProcessFault()
}
