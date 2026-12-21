package runner

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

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

// These workflows only touch the instance namespace and its handles. Keep all
// publication steps, cold reads and first-open checks serial within a session.
// The approval is for independent managed groups only. It does not make the
// case eligible for concurrent use of one mount or for sharing evidence.
var managedNamespaceContracts = map[string]string{
	"data.close_to_open_append_visibility":    "47596004dee969a3509311e276eb2828175fe8caca09284f15783f48e89fa738",
	"data.close_to_open_chunk_visibility":     "be706c5b5e5de6e3265676c689513d71c31e47a35dba2b62b9b61ef0a942f6b4",
	"data.close_to_open_extend_visibility":    "0bfb31f48fcbe0eb7de8b9098427a696438a4d71bb7ecc624ac0a64014a8e838",
	"data.close_to_open_overwrite_visibility": "add4d7c61a939e6b20cf1a3cf6997ca61e7d9001b8306846d6f35cf38aef04e1",
	"data.close_to_open_shrink_visibility":    "606599a77d391368991aa69c8deb20c61b1e39fd6fd0253c94701d08892afdb2",
	"data.overwrite_reopen_visibility":        "9b8c02aa9e2f1b7cb04a20627b69333e88a9aa4e63317f9be9282d9f0899ee31",
	"data.chunk_cache_matrix":                 "474541c7b5d8d75e78c4856bcec4031303e2e4b1fccd5b7db5dcbb5f295bef0c",
	"data.serial_strict_matrix":               "ffc413f9fce82af6ad07587b9bc97d350e791b57f666d7e06a862e83822641ed",
	"data.size_transition_matrix":             "e0153d5f648fc8d0d37fd5d204a4d685137ca5e09ad0aa1179f63aeb37a6c2d7",
	"data.writeback_recreate_inode":           "427b3e80f01505225ea5536b22eccaae7950ce0424405c34bd212345955fd920",
	"data.writeback_rename_held_fd":           "7185d211dad93fccc8f104a0b3912d3751b0c8b06baf5e09e8ae5f92e4b6b6a1",
	"data.writeback_rename_publish":           "3b11b1162711cc9d6ab93f077efc81d92fe3a67a5b73ee3d3719e4fb2289dc38",
	"meta.remote_metadata_matrix":             "70e5ad7233b97cd1d5dae5e59111848887035f51d09f103b58cd934ba7ffb28f",
}

func reviewedManagedGroup(g environment.GroupSpec, c cases.Case) bool {
	if reviewedPrivateWorkflow(g, c) {
		return true
	}
	digest, ok := managedNamespaceContracts[c.ID]
	if !ok || c.Definition.Version != 2 || c.ContractDigest != digest || c.Definition.FreshClientSession ||
		g.Mode != "managed" || g.ConsistencyContract != "final-consistency" || len(g.Clients) < 2 ||
		g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode != "existing" {
		return false
	}
	for _, client := range g.Clients {
		if len(client.PortRange) != 2 || client.SubdirSourceRole != "" {
			return false
		}
	}
	return true
}
