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
	"data.write_during_read_consistency":         {"904afdaf12199c606dcf136a7cf5dc589013c99a0c4b1f8b6eb1542951fd3e1f", false},
	"data.rename_open_fd_persistence":            {"62a6783ef009241e3e01a693bf2a8b82a3ebc594a57345415376dbb0a433194a", false},
	"data.truncate_open_fd_visibility":           {"b7cdba8220e02996d4f218f4d9adcbd2e5924e2777596c21af7c87061f0d8adc", false},
	"data.hardlink_open_fd_lifecycle":            {"7eabb0322ce40c47f04b6d0333ba58647012cac6d4c60a076545a0e5386f54cc", false},
	"io.sequential_write_random_read":            {"b240fde3bb2e8ba9c82ed44fc634eea6fdff7247c68c427b37483d5cf3770d1f", false},
	"io.random_write_random_read":                {"d8ab9655e45d575a5e6dfc4ea5d18c09332ec2f3b42aa1d3d20f4e6c7ca97b9d", false},
	"io.sequential_mixed":                        {"b609ff75ed215741f18fa96bcd48cbc24c74e70cd5c54639114ef48297fa224f", false},
	"io.random_mixed":                            {"64e717a3e473fd0f8b668ed72da77c27d1fe1e54890d39b4cbab99f18df3e99a", false},
	"io.block_size_integrity_matrix":             {"eb22e4642614607bd5f9d6444b8040cf6c08e1b2132794e0800815eda8095f8b", false},
	"io.random_sequential_pattern_matrix":        {"901cfbcb6b82efe177e42d43ba61b1ff3c597fe3c8c603eef3735974b8a38833", false},
	"xattr.rename_preservation":                  {"112ebf565662dcd77563b219c97f3f7542e9cba9dfcd3d4de9e3e2831efa0690", false},
	"xattr.cross_directory_move_preservation":    {"1826cf3bff2f90698c1bb6441c886f3a82741a58c6046b158c262d388a1ac8af", false},
	"xattr.truncate_preservation":                {"653a4bef72e0e619847c7b2fb08998faa2d428110ae3462ad7900b35417568f4", false},
	"xattr.hardlink_inode_sharing":               {"8eca1cbf13308feda949ccb7b6141125ad432ac299f4427e94ce1d380a69f9df", false},
	"metadata.cross_client_manifest_10k":         {"9fce74f2f6202d1e2beb872d0e686006fd9dd8c1f275bb3ed636ead2f9bde40a", false},
	"data.hardlink_inode_coherence":              {"94ae01eb2c985a772c1edfaa10c1b4af390ff73a1097a9aa0a621ce8a80fa2f7", false},
	"data.symlink_semantics":                     {"7a1c822dda1742f9713706704b277ca887ad4be00261d99a22fd5faf4ed7ca81", false},
	"xattr.cross_client_visibility":              {"5e3084dd87f0da53c11d2a4bda5f6b3fa6416cadfbc198d10f4372d41f14edfb", false},
	"metadata.ctime_cross_client":                {"bb1551dcc6b7e36cbadd506aa78763f3f12e951e6fb07d77e40033c7c67570e1", false},
	"metadata.mtime_cross_client":                {"c5476492971b629386b6f161228d9becc00e03a2deced8811112610456c94f85", false},
	"metadata.directory_attr_roundtrip":          {"1661c531b528e1b8265150fa96cac6ad7d98b7ebd344d6d78cb191c78f0ce44f", false},
	"metadata.rename_overwrite_identity":         {"288ad78e102f3f5f15a85ba5a9dbd685fac256e00dc511253659f043d3335309", false},
	"metadata.unlink_recreate_identity":          {"3ac3bf6be3b5a9d3aca1e1a1d059026fc6415d3ae46261d6ba4124a455bab46a", false},
	"metadata.readdir_stat_manifest_consistency": {"799516707b917cbac7c6e39a8fd600ae6a1b03b3a1ceca2fad5496afaa946067", false},
	"metadata.three_client_convergence":          {"438e1726047d39729b5083e76b1f738f459bd85d4af3e69444941b22f97343fb", false},
	"metadata.permission_change_visibility":      {"bae4ec18f9441b3b5fd5f8100b368803e6873fef8759bf92b2c26b90f8004342", false},
	"xattr.lifecycle_matrix":                     {"04acee62d8609d78d3444155a3c1be84b0ce9213a45a1677e019fd5aadc158b6", false},
	"xattr.namespace_mutation_matrix":            {"cbe234cd60f7fab7ecf5513834182e89d6416033ec05e4ca6ece40b1d837c81d", false},
	"xattr.unlink_recreate_isolation":            {"8ed800e4e8d2679426bff93b39736a45adb91cecbf9936c584970dad12942b1b", false},
	"xattr.large_value_boundary":                 {"6902a377c271936b5f36a9895da64c7f7e7199b0f20a259efcfefef5f9d22ea5", false},
	"fs.cross_parent_lifecycle":                  {"cb07d3743a50870cdff3a0adfb89031488232aa0504efebd8b3a314332acc869", true},
	"fs.directory_failure_integrity":             {"480ed4f0a2b27711eea71fde3e4662d2187922241fc81902ae801cea4bcd88ba", true},
	"meta.unlink_open_race":                      {"eee96ba5d0d5bb633a2f23d8a082e4816b0f300521750595522fb3c6b3c4e8ff", true},
	"metadata.group_mask":                        {"35c5cebb0baf4c972a0c8504f4fb422f0853403609ac55f42a62c599416d37f4", true},
	"metadata.setgid_directory":                  {"5e8bf9d460e0370eeda4745b72ed9269eeed25d39d32cd0596a3543a1e79baf9", true},
	"metadata.creation_mask":                     {"000036c5ea6ce7d0e6e8ea6d981a576abc0007a8208b2bf36db6f7747e1c0357", true},
	"metadata.alias_permission":                  {"9dc066f8dfe92547f5d181a0a55b158202f4950a97bb04bc948a1775bea3ccbc", true},
	"metadata.replace_permission":                {"232d12741311571d6e3e9f28f60eaa87ac9a569e9377f800e0d6d2bdc8055ad7", true},
	"metadata.access_revocation":                 {"400fc075bf4a4472c820aa10c72e80a01cba9c8cc1955ac7054b65426d488edc", true},
	"meta.exclusive_create_race":                 {"19fb2ce79c3c6882f56588251568ded411d22113b4c9b398698c84efecd9db05", true},
	"meta.rename_unlink_race":                    {"9efd2e71f0d0647a955f051ec8c3f1fdd05e43892b0eb9c56448d6c3e0e97454", true},
	"meta.unlink_unlink_race":                    {"84e01932286768df454e1c3f04e34513fea209e89cbf2fd2b5e6710826a4608a", true},
	"meta.rename_rename_race":                    {"bc0bf98582038988ec602313ff2798077cba02b39e0ffe77a09a279cb4654df2", true},
	"meta.rmdir_rmdir_race":                      {"8a7fe230cfff10bcffee84252a4ff59698da8cd3d489f6f129a8e1f8feadf631", true},
	"meta.rename_create_race":                    {"8e1e5854ac57f275b51a0cfe998b258064665f5646c8b8b0c4cfc9438076c221", true},
	"meta.unlink_recreate_race":                  {"17ef5400a6b544f7fcfd2dab3dc57275a7479fe6657b2e77e18c8743321a9f06", true},
	"meta.link_unlink_race":                      {"1f127df6a835cee400f7f59aa6f9e2c240d63e5bf5ff1de1bd2283631b4d1718", true},
	"meta.chmod_access_race":                     {"8c4de1484effe4b8b56f06d344c40f53851b6ddf85a8e01ee222643e41d2b21f", true},
	"meta.xattr_update_race":                     {"d66bbc9af7048522f65078fdf2e82a1bfb10b8173c7a6566c33b234cf234bfa3", true},
	"meta.rmdir_create_race":                     {"7084a7b1a3780bb169550ba70abe35015cdbd6de65f9b702450c626f9b3a6a20", true},
	"fs.metadata_single":                         {"0183ee3bc93f8118ee71c929bb0f24f5d3dd02cfc01b182a8fc5b096c2cf62b2", true},
	"fs.metadata_errno":                          {"b825f9973ea9ddd040b92a2cc5e95eee711da9d956b9722b03f2cb2fa9ef26f9", true},
	"meta.directory_reuse_visibility":            {"11147c2564bfe4efd6a17f14c95d61daddd066be74f263e0f675cfdec2967201", true},
	"fs.hardlink_failure_integrity":              {"0a9054a96691b39b077e0e11cde75cc822fa6162dc14a5ce0c382e6453c81fa0", true},
	"fs.rename_nonempty_integrity":               {"e4298f79ee852c7b85064e78f359e9fac4354e581d8d9085879d146b55f5736c", true},
	"meta.cross_parent_subtree":                  {"2319522f743276022fde82d5dbe123b4b00692609e0ff94b70d6626a3698af2e", true},
	"metadata.denied_mutations":                  {"5f8af1ae85cf4e498e37958e7336184e002f337f06f8f449401f4a21ccaedec3", true},
	"fs.name_byte_boundary":                      {"50140e0c64d8d0f872f6f5c6cfc84000b5003e714d3bb39c1a5413b2a723050f", true},
	"fs.symlink_failure_lifecycle":               {"d1996bdb293d22ed1c90f7c0e7a67504212ecdeb9d94181ac949d627520ae74f", true},
	"meta.replace_open_snapshot":                 {"b2531319c54868aabae87c70f7f7e26a72d8c438ee40cfddd9e806c5352f85c1", true},
	"metadata.directory_access_cycle":            {"05d2ba000091954523476345c8b09521e3c2ca723fb68f5bbdf4177a10f39e3d", true},
	"meta.warm_exclusive_create":                 {"b25df8f74c4a778f84ca1eb376aca7afab7d05cde46efe77e88cc5eb98a8f3be", false},
	"meta.mkdir_race":                            {"29ef6011460468687266256230c393654a197fe904e6465d5237eaf7f25900e6", false},
	"meta.file_directory_race":                   {"16fe2800167214e543eb7b82e0e79bc18c25de9c149e8be0c5247602aa98d6d5", false},
	"meta.parallel_create_unlink":                {"3d6da5c3d3a2186541b0e61152b917382408b636014f03bc7135a7460b1c6ad7", false},
	"meta.parallel_rename":                       {"03dae06eb8ead7ae8fb4101e355f13799300e68d5223d82cddf48344599072e2", false},
	"meta.cross_parent_replace_read":             {"d36427505fe02875839b08ccb248d11a86434db894480b6f5ba6351815fea2e2", false},
	"meta.cross_parent_reuse":                    {"2c583880145ff509dde1132ccfe3f280d38ff23af4f800d08b562b9e587e4602", false},
	"data.overlap_ranges":                        {"f18b29d398a6bae56af5f74bb792ad2a0dabe1a93d57fbe5b45768b74388a533", false},
	"data.overwrite_read_race":                   {"416f95d3df811f351a0cb135bf899b8e65032bc06ae08b15d142a683f513fce0", false},
	"data.shrink_read_race":                      {"cd6642b5883e6a23afe7a19c0131a0d07efc68d59b779943a4ebfdf63d64fb5b", false},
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
	"data.replace_held_updates":                  {"8433bbe39f5075a5c675da2a2291ee168b1e03a8a0ade361119950c9a8d6e65d", false},
	"data.recreate_held_updates":                 {"aa3ce1c7a8fe333df1da9795a6095692e73b09f8ce03aa75857b46652f2ce36f", false},
	"data.fsync_two_readers":                     {"e07705e8f7ac17ff1bedd5e1186bcd397daeb46663565fc165789560afeca062", false},
	"meta.directory_publish_participant":         {"9b7d1006f503b9dd2165c40b5bc76471cf619d73b3e533a58b7da53432a1a5a0", false},
	"data.unlink_recreate_immediate":             {"1028d635f8b1ded508678034bf14b53fd82056ebf76c03505f13540548aac8a4", false},
	"meta.warm_tree_replacement":                 {"f76a994dbfd091a72e3e4010001700fdc96fee8800bf982d2f3c88282aaa70e4", false},
	"meta.directory_publish_cold":                {"cd6586390d4c8a1ef6dd33fc9b66c48bdbbd3fd77b7a6ef08092deabf8386c07", false},
	"data.manifest_first_read":                   {"a97b3fa810037d5137125a50adecd9382a6d787b3d5157bed646611aa984565a", false},
	"data.rename_held_write":                     {"5b13f7a702361331006ae8aa0bc8205484f2814225b7e44350885e1cbc04e7fd", false},
	"fs.open_offsets_eof":                        {"11ac9af13d8d36929b859072ef2ce481c462ac4db8380e50c47914890e9aa02b", false},
	"meta.publish_peer_changes":                  {"416a5bad1da6144be903905ca13db7390a8c3f8b630e06cc3f1abe9e390cc30c", false},
	"meta.publish_add":                           {"fd770717ed33b5a2cedfe1c2f860412d074d584938ac7499ba0d7b33c4a443a8", false},
	"meta.publish_delete":                        {"2e7dcc16f1189230802b8f043fe481f92066908608e26b2497ca0861f21fad3b", false},
	"meta.publish_edit":                          {"4b8de1b7ffc84f1cfe7c7e0064eae43d4cea791984d7b6bd3206f7cffbc0bb46", false},
	"meta.publish_first":                         {"be2092d65f93e78bc65d39e417da933081ee082bf6fc8c87404df25c0ab6f99f", false},
	"data.pwrite_history":                        {"7f01795d27e026bba285ee371b570e89c9107fe153463e8cd0a30a16152cb835", false},
	"meta.rename_overwrite_strict":               {"82448ffdbde735d03b3a9bf03795f442942dd7e828e908cf76c7a22da460173a", false},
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
