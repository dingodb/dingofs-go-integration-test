package runner

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

// Approval applies only across independent managed mounts. A handler can
// use several roles, race operations, chmod its own files or retain descriptors
// inside its case directory. Never share that session concurrently.
var privateWorkflows = map[string]struct {
	digest string
	small  bool
}{
	"data.write_during_read_consistency":         {"e38ffa16cb5f36f0ae8b9495554200d510ce7501cdd10b87d1eeef7c80f21346", false},
	"data.rename_open_fd_persistence":            {"8bd85ac33aab575fae22c9b364da1e18399f4f8e0a615812af15d63b8ffff2c1", false},
	"data.truncate_open_fd_visibility":           {"8a12b8165e3f18cc7f148326f939a34eb25308b321f71cb9184bfe39ff7fe9a9", false},
	"data.hardlink_open_fd_lifecycle":            {"808d1d7d99ed41a223c24774e33e14be48b3e5529cef2f83876dfa194dfd8dd9", false},
	"io.block_size_integrity_matrix":             {"eb22e4642614607bd5f9d6444b8040cf6c08e1b2132794e0800815eda8095f8b", false},
	"io.random_sequential_pattern_matrix":        {"901cfbcb6b82efe177e42d43ba61b1ff3c597fe3c8c603eef3735974b8a38833", false},
	"xattr.rename_preservation":                  {"112ebf565662dcd77563b219c97f3f7542e9cba9dfcd3d4de9e3e2831efa0690", false},
	"xattr.cross_directory_move_preservation":    {"1826cf3bff2f90698c1bb6441c886f3a82741a58c6046b158c262d388a1ac8af", false},
	"xattr.truncate_preservation":                {"653a4bef72e0e619847c7b2fb08998faa2d428110ae3462ad7900b35417568f4", false},
	"xattr.hardlink_inode_sharing":               {"8eca1cbf13308feda949ccb7b6141125ad432ac299f4427e94ce1d380a69f9df", false},
	"metadata.cross_client_manifest_10k":         {"9fce74f2f6202d1e2beb872d0e686006fd9dd8c1f275bb3ed636ead2f9bde40a", false},
	"data.hardlink_inode_coherence":              {"b94159dc01619481af859b5a262ddbf0c5492d87519a8b74f0760da12ea8c490", false},
	"data.symlink_semantics":                     {"7a1c822dda1742f9713706704b277ca887ad4be00261d99a22fd5faf4ed7ca81", false},
	"xattr.cross_client_visibility":              {"5e3084dd87f0da53c11d2a4bda5f6b3fa6416cadfbc198d10f4372d41f14edfb", false},
	"metadata.ctime_cross_client":                {"0ff7f84f792f515e8358a9979d64a51c741af4e93c23f703bc42a7bca0d964f7", false},
	"metadata.mtime_cross_client":                {"79ad9bb3480b5e66c75371498de744f2bb141f9ea15146507c9c4bdb2daf5d95", false},
	"metadata.directory_attr_roundtrip":          {"58f354b71cdf82c99ddf48d656ab01a115338e68dd7842c0cba614d72ede9f41", false},
	"metadata.rename_overwrite_identity":         {"674370356e5b4610fe854feac99b50c576cd5eccb557ecd9c7fca37036c48923", false},
	"metadata.unlink_recreate_identity":          {"70f9c482d84ddf6af52f8fcc3bddefd11b0cfe5c829668ab0de69dd1df8c0f0d", false},
	"metadata.readdir_stat_manifest_consistency": {"799516707b917cbac7c6e39a8fd600ae6a1b03b3a1ceca2fad5496afaa946067", false},
	"metadata.three_client_convergence":          {"438e1726047d39729b5083e76b1f738f459bd85d4af3e69444941b22f97343fb", false},
	"metadata.permission_change_visibility":      {"bae4ec18f9441b3b5fd5f8100b368803e6873fef8759bf92b2c26b90f8004342", false},
	"xattr.lifecycle_matrix":                     {"04acee62d8609d78d3444155a3c1be84b0ce9213a45a1677e019fd5aadc158b6", false},
	"xattr.namespace_mutation_matrix":            {"a71523053459b7a7ac65dd83e150f52b46d7d22d638a38bcdf5190dff40e3577", false},
	"xattr.unlink_recreate_isolation":            {"8ed800e4e8d2679426bff93b39736a45adb91cecbf9936c584970dad12942b1b", false},
	"xattr.large_value_boundary":                 {"6902a377c271936b5f36a9895da64c7f7e7199b0f20a259efcfefef5f9d22ea5", false},
	"fs.cross_parent_lifecycle":                  {"cb07d3743a50870cdff3a0adfb89031488232aa0504efebd8b3a314332acc869", true},
	"fs.directory_failure_integrity":             {"480ed4f0a2b27711eea71fde3e4662d2187922241fc81902ae801cea4bcd88ba", true},
	"meta.unlink_open_race":                      {"630817cc1c195f8da61064cb6fae2130d75893e3f5e49d412b8b627342bfe059", true},
	"metadata.group_mask":                        {"35c5cebb0baf4c972a0c8504f4fb422f0853403609ac55f42a62c599416d37f4", true},
	"metadata.setgid_directory":                  {"5e8bf9d460e0370eeda4745b72ed9269eeed25d39d32cd0596a3543a1e79baf9", true},
	"metadata.creation_mask":                     {"000036c5ea6ce7d0e6e8ea6d981a576abc0007a8208b2bf36db6f7747e1c0357", true},
	"metadata.alias_permission":                  {"9dc066f8dfe92547f5d181a0a55b158202f4950a97bb04bc948a1775bea3ccbc", true},
	"metadata.replace_permission":                {"232d12741311571d6e3e9f28f60eaa87ac9a569e9377f800e0d6d2bdc8055ad7", true},
	"metadata.access_revocation":                 {"400fc075bf4a4472c820aa10c72e80a01cba9c8cc1955ac7054b65426d488edc", true},
	"meta.exclusive_create_race":                 {"28dfb84ca7f1ab03482c0374dea2e4461f5f560ac6ddb7fdd02446cdde669f18", true},
	"meta.rename_unlink_race":                    {"96a7bf8b58d121a0ddd1212b988c322c7c5c1f23f77a206c6f10803b0c3794fe", true},
	"fs.rename_nonempty_integrity":               {"3c6f8a532bf7353ff6e025a2a916fe77724d7687d39bb39facc4be94012f68e3", true},
	"meta.cross_parent_subtree":                  {"2319522f743276022fde82d5dbe123b4b00692609e0ff94b70d6626a3698af2e", true},
	"metadata.denied_mutations":                  {"644c8afbedf83b71b5c68d70ba4bc9d00e3777bdae8ea47b364f3d68cf9bb51f", true},
	"fs.name_byte_boundary":                      {"50140e0c64d8d0f872f6f5c6cfc84000b5003e714d3bb39c1a5413b2a723050f", true},
	"fs.symlink_failure_lifecycle":               {"d1996bdb293d22ed1c90f7c0e7a67504212ecdeb9d94181ac949d627520ae74f", true},
	"meta.replace_open_snapshot":                 {"7ba4610b61ea931bbe5b4a67d3579b574d32ac574af5da357f288efba3797fd8", true},
	"metadata.directory_access_cycle":            {"05d2ba000091954523476345c8b09521e3c2ca723fb68f5bbdf4177a10f39e3d", true},
	"meta.warm_exclusive_create":                 {"6303356b1a565768552cdd66384a8cfbb75b842854e9c26b91f21d39adcbd574", false},
	"meta.mkdir_race":                            {"c77a29cbf1ae044e838e95e70b1bb0f211f9f17f53124654e0f3d6f2b89fdb65", false},
	"meta.file_directory_race":                   {"b727d6ce1e9a03035b4ef46198ada39a976b53cb3bfed5b541505e43578bcd63", false},
	"meta.parallel_create_unlink":                {"8d693301abbbcb07a9438f568abc843ce6bc7940d7969e25af7d3e10c4a2d67b", false},
	"meta.parallel_rename":                       {"971e1e71c684636e589cbbff868c2cd26597ed4263d1e805f99cb6a74d5d39e4", false},
	"meta.cross_parent_replace_read":             {"d36427505fe02875839b08ccb248d11a86434db894480b6f5ba6351815fea2e2", false},
	"meta.cross_parent_reuse":                    {"2c583880145ff509dde1132ccfe3f280d38ff23af4f800d08b562b9e587e4602", false},
	"data.overlap_ranges":                        {"5d367cc0a8b8568ddb955f1846ab7b1cd63797ca876901c6e19f5a83571404fe", false},
	"data.overwrite_read_race":                   {"9b7711e3c8a0756515136bb5b543cee35f0348b135bbb7e065b77a070d58fa39", false},
	"data.shrink_read_race":                      {"3bf45f57d0553481a4ba8d1b931b4414a9d9f1f73324d2f4a15c16d448480740", false},
	"data.regrow_cycles":                         {"2fe485f607f1abc1c4981432a8fde2879c569911d422ddc35a88386778af48a1", false},
	"data.seeded_boundary_patches":               {"9d72e5fa85740234c3bf465c25ae97468ee376c2b843bebb0bafe816ba7d3664", false},
	"data.shrink_sparse_patch":                   {"a6318aaa1323157efad68da3a8a53261bc0c324731b527932a3eb0c55ced6f64", false},
	"data.seam_handoff":                          {"406bd49b75eeb0593588bdb1edc10dcc910e7a26be4ad5ccc2c562eca297a4ef", false},
	"data.empty_peer_rewrite":                    {"25ec953bd4ff4d392f2d7747674b53ee1943d6d817f91f2d70b4ce7d6f16f83a", false},
	"data.linked_name_reuse":                     {"723bfe864196577aab67de7b6590872084b3f644f448a2ccb79a7adbb86d4d35", false},
	"data.replace_linked_pair":                   {"99b90f989e05137e937fe5e799af0c66748c6242906653d96aafcf26f7cf7483", false},
	"data.rotate_then_patch":                     {"c8aba48e33b52915f489300bbc89028f6ba1f050032b4262aabfdb501dd92667", false},
	"data.same_page_writes":                      {"c3e331574e7d153fd10cc60177aa3cffa6a42feb0cc863d4feb62b1d9c57e547", false},
	"data.truncate_patch_cycles":                 {"3b3f6070e046143d5dc6cb0f13e446c6804a87f25b1ec6af4dfacd4e2bdabf09", false},
	"data.alias_patch_refresh":                   {"c1084d2cf28726ca5c066dd4d582d6800f6996f93719695cda883c02f6940733", false},
	"data.shrink_prefix_race":                    {"fc7777f29adc073d5e8462f9eda575635a854363a58cba23a4d27d762e7a68e4", false},
	"data.replace_alias_race":                    {"9b18dc08346ed2e330019fd1e50fe3223a09069989b20cefef2e8e84822587b1", false},
	"data.recreate_dual_write":                   {"06613a61970ec1f467a96e4d0a6439ee94625d2927381f6e8af08511e9f2f661", false},
	"data.sliding_handoff":                       {"347d3f48221bae60c6d9ad8985f156a184760db83201ec664ddc3907bffe3a46", false},
	"data.deep_tree_move":                        {"4c801240b2f2accdcc50dde4a24267e7275c070d62b6701ea6f0643c57ab237f", false},
	"data.mixed_seam_swap":                       {"4ef2e65a07adfce2e788e46225a4c2d8443c16eee72c549aeac389e62b11d9fc", false},
	"data.writer_return":                         {"0e76a0798db436097e3d8ab06430165132bb71b02b7741829b7b9f4493c89f1e", false},
	"data.replace_held_updates":                  {"43b2c8e3143884c49ed3f2ccc3845db7a4b7e70a8b82166ea1e6453c88434aa3", false},
	"data.recreate_held_updates":                 {"49f637747935d147dd6e203996684faa282f04d65619597c28b3e56d7ce4cb2a", false},
	"data.fsync_two_readers":                     {"e07705e8f7ac17ff1bedd5e1186bcd397daeb46663565fc165789560afeca062", false},
	"meta.directory_publish_participant":         {"9b7d1006f503b9dd2165c40b5bc76471cf619d73b3e533a58b7da53432a1a5a0", false},
	"data.unlink_recreate_immediate":             {"1028d635f8b1ded508678034bf14b53fd82056ebf76c03505f13540548aac8a4", false},
	"meta.warm_tree_replacement":                 {"f76a994dbfd091a72e3e4010001700fdc96fee8800bf982d2f3c88282aaa70e4", false},
	"meta.directory_publish_cold":                {"cd6586390d4c8a1ef6dd33fc9b66c48bdbbd3fd77b7a6ef08092deabf8386c07", false},
	"data.manifest_first_read":                   {"a97b3fa810037d5137125a50adecd9382a6d787b3d5157bed646611aa984565a", false},
	"data.rename_held_write":                     {"ee5133086618d9f3aec31b7418186413b15d30630909e5396ad1ee7488227874", false},
	"fs.open_offsets_eof":                        {"11ac9af13d8d36929b859072ef2ce481c462ac4db8380e50c47914890e9aa02b", false},
	"meta.publish_peer_changes":                  {"416a5bad1da6144be903905ca13db7390a8c3f8b630e06cc3f1abe9e390cc30c", false},
	"meta.publish_add":                           {"fd770717ed33b5a2cedfe1c2f860412d074d584938ac7499ba0d7b33c4a443a8", false},
	"meta.publish_delete":                        {"2e7dcc16f1189230802b8f043fe481f92066908608e26b2497ca0861f21fad3b", false},
	"meta.publish_edit":                          {"4b8de1b7ffc84f1cfe7c7e0064eae43d4cea791984d7b6bd3206f7cffbc0bb46", false},
	"meta.publish_first":                         {"be2092d65f93e78bc65d39e417da933081ee082bf6fc8c87404df25c0ab6f99f", false},
	"data.pwrite_history":                        {"ce0de2b6f9f1c95ce48ad7f27ce1db5377b5bb97a6253e19306c9b75660d1288", false},
	"meta.rename_overwrite_strict":               {"77e77a6f33c215fe5e1243822351881dbded8f44c696b44b5f3c1ac8bf025ceb", false},
	"data.overlap_serial":                        {"043f22a698f288b98443ab127b89d158389bfb178d27c7752e6c02b867067e92", false},
	"meta.publish_positive":                      {"4b783e6fdee0fbd0e92dec1503ea5e9c2143c89161f199d3aa048b61c9ddfb2d", false},
	"meta.publish_negative":                      {"735dbaee595291dc66e0d66ec090293f23a6ec41832e22138123575bd8f3edfd", false},
	"meta.swap_plain":                            {"b7f11bd465ca5aca22dcace461045346e7ae6dc18fb01de48cfa1b7d51da8101", false},
}

func reviewedPrivateWorkflow(g environment.GroupSpec, c cases.Case) bool {
	rule, ok := privateWorkflows[c.ID]
	if !ok || rule.digest != c.ContractDigest || c.Definition.FreshClientSession || c.Execution.ProcessFault() ||
		c.Execution.JointMode != "" || exclusiveCache(c) || caseNeedsFilesystemControl(c) ||
		g.Mode != "managed" || len(g.Clients) == 0 || len(g.CacheResources) != 0 || g.MutableTestFilesystem ||
		(g.FilesystemLifecycle != nil && g.FilesystemLifecycle.Mode != "existing") ||
		(g.ConsistencyContract != "" && g.ConsistencyContract != "final-consistency") {
		return false
	}
	for _, cl := range g.Clients {
		p, ok := g.Profiles[cl.Profile]
		if !ok || len(cl.PortRange) != 2 || cl.SubdirSourceRole != "" || p.CacheGroup != "" || p.EnableStage || p.EnableCache || p.Writeback {
			return false
		}
	}
	return true
}

// A single incompatible case or explicit setting keeps the entire session
// on its configured buffer budget, including all candidate placements.
func lightweightEligible(g environment.GroupSpec) bool {
	if !g.LightweightClients || len(g.Cases) == 0 {
		return false
	}
	for _, cl := range g.Clients {
		if _, ok := cl.OverrideFlags["buffer_pool_mb"]; ok {
			return false
		}
		base := cl.BaseConfig
		if base == "" {
			base = g.ClientBaseConfig
		}
		if base != "templates/client.conf" {
			return false
		}
	}
	for _, id := range g.Cases {
		c, ok := g.LookupCase(id)
		if !ok || !privateWorkflows[id].small || !reviewedPrivateWorkflow(g, c) {
			return false
		}
	}
	return true
}
