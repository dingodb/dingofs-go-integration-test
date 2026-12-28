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
	"data.close_to_open_append_visibility":    "322e586784d7ecbfdbb970b32ccf843510458dac415f19a55260ce022fea9f93",
	"data.close_to_open_chunk_visibility":     "391c0d1beb125c5f2c419dedd00f0bbfe0b6933ff91c9f05fec8b7fb15de5dec",
	"data.close_to_open_extend_visibility":    "dde91b3f3ee81573954ee07c4d8037c13f48c391ad43cf297c07deda54c013a3",
	"data.close_to_open_overwrite_visibility": "a59f0bf7d262c153b81eb0f7b9e881cc8ac7c30cb40d221b7c7e864ed26f37e1",
	"data.close_to_open_shrink_visibility":    "f727ff4c9b237ef9fd2830c65f6001a1394e471daf97e4b47236c3fef70c969c",
	"data.overwrite_reopen_visibility":        "67bed89e0fe62162d0cb06240ddb4239582854c9c73e5883660b30fb9cba9393",
	"data.chunk_cache_matrix":                 "22697cd833690aa2edd1ac35f3e1f62687630cc809b7ff93295dab3a19b8e1ea",
	"data.serial_strict_matrix":               "ffc413f9fce82af6ad07587b9bc97d350e791b57f666d7e06a862e83822641ed",
	"data.size_transition_matrix":             "e0153d5f648fc8d0d37fd5d204a4d685137ca5e09ad0aa1179f63aeb37a6c2d7",
	"data.writeback_recreate_inode":           "427b3e80f01505225ea5536b22eccaae7950ce0424405c34bd212345955fd920",
	"data.writeback_rename_held_fd":           "b23d011f97be9f0f87467630e8ed085386497e4e7e6439881cfb6b273e6aff5f",
	"data.writeback_rename_publish":           "3b11b1162711cc9d6ab93f077efc81d92fe3a67a5b73ee3d3719e4fb2289dc38",
	"meta.remote_metadata_matrix":             "c872817e859d8321efcf8356580705742c57b1d817e333ff4522f514f5b7f901",
}

func reviewedManagedGroup(g environment.GroupSpec, c cases.Case) bool {
	if reviewedPrivateWorkflow(g, c) {
		return true
	}
	digest, ok := managedNamespaceContracts[c.ID]
	if !ok || c.Definition.Version != 2 || c.ContractDigest != digest || c.Definition.FreshClientSession ||
		g.Mode != "managed" || g.ConsistencyContract != "" && g.ConsistencyContract != "final-consistency" || len(g.Clients) < 2 ||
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
