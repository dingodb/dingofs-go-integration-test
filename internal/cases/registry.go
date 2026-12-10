package cases

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"sort"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
)

type Handler func(context.Context, *CaseContext) error

//go:embed definitions/*/*.yaml
var definitionFiles embed.FS

var registrations = map[string]Registration{
	"cache.joint_remote_fill_write_read":                 jointNormalRegistration("fill_write_read", cachepath.JointFillCTO),
	"cache.joint_remote_lazy_fill_read":                  jointNormalRegistration("lazy_fill_read", cachepath.JointLazyCTO),
	"cache.joint_remote_repeated_hit":                    jointNormalRegistration("repeated_hit", cachepath.JointFillCTO),
	"cache.joint_remote_direct_read":                     jointNormalRegistration("direct_read", cachepath.JointFillCTO),
	"cache.joint_remote_remount_persistence":             jointNormalRegistration("remount_persistence", cachepath.JointFillCTO),
	"cache.joint_remote_writeback_flush":                 jointNormalRegistration("writeback_flush", cachepath.JointWriteback),
	"cache.joint_remote_overwrite_refresh":               jointNormalRegistration("overwrite_refresh", cachepath.JointFillCTO),
	"cache.joint_remote_truncate_refresh":                jointNormalRegistration("truncate_refresh", cachepath.JointFillCTO),
	"cache.joint_remote_rename_visibility":               jointNormalRegistration("rename_visibility", cachepath.JointFillCTO),
	"cache.joint_remote_delete_recreate":                 jointNormalRegistration("delete_recreate", cachepath.JointFillCTO),
	"cache.member_outage_overwrite_visibility":           withCacheMembers(withContracts(pairRegistration(CacheMemberOutageOverwriteVisibility, "cache.member.observe", "cache.member.control"), "final-consistency"), "member1"),
	"cache.member_outage_read":                           withCacheMembers(singleRegistration(CacheMemberOutageRead, "cache.member.observe", "cache.member.control"), "member1"),
	"io.block_size_integrity_matrix":                     pairRegistration(BlockSizeIntegrityMatrix),
	"io.random_sequential_pattern_matrix":                withBehaviorRevision(pairRegistration(RandomSequentialPatternMatrix), 1),
	"mount_subdir.nested_mapping":                        withContracts(pairRegistration(NestedSubdirMapping, "client.subdir-mount"), "final-consistency"),
	"mount_subdir.rename_boundary_visibility":            withContracts(pairRegistration(SubdirRenameBoundaryVisibility, "client.subdir-mount"), "final-consistency"),
	"xattr.rename_preservation":                          withContracts(pairRegistration(XattrRenamePreservation), "final-consistency"),
	"xattr.cross_directory_move_preservation":            withContracts(pairRegistration(XattrCrossDirectoryMovePreservation), "final-consistency"),
	"xattr.truncate_preservation":                        withContracts(pairRegistration(XattrTruncatePreservation), "final-consistency"),
	"xattr.hardlink_inode_sharing":                       withContracts(pairRegistration(XattrHardlinkInodeSharing), "final-consistency"),
	"metadata.readdir_stat_manifest_consistency":         withContracts(pairRegistration(ReaddirStatManifestConsistency), "final-consistency"),
	"metadata.three_client_convergence":                  withContracts(readersRegistration(ThreeClientConvergence), "final-consistency"),
	"metadata.permission_change_visibility":              withContracts(readersRegistration(PermissionChangeVisibility), "final-consistency"),
	"metadata.ctime_cross_client":                        withContracts(pairRegistration(CTimeCrossClient), "final-consistency"),
	"metadata.mtime_cross_client":                        withContracts(pairRegistration(MTimeCrossClient), "final-consistency"),
	"metadata.directory_attr_roundtrip":                  withContracts(pairRegistration(DirectoryAttrRoundtrip), "final-consistency"),
	"metadata.rename_overwrite_identity":                 withContracts(pairRegistration(RenameOverwriteIdentity), "final-consistency"),
	"metadata.unlink_recreate_identity":                  withContracts(pairRegistration(UnlinkRecreateIdentity), "final-consistency"),
	"data.write_during_read_consistency":                 withContracts(pairRegistration(WriteDuringReadConsistency), "final-consistency"),
	"data.rename_open_fd_persistence":                    withContracts(pairRegistration(RenameOpenFDPersistence), "final-consistency"),
	"data.truncate_open_fd_visibility":                   withContracts(pairRegistration(TruncateOpenFDVisibility), "final-consistency"),
	"data.hardlink_open_fd_lifecycle":                    withContracts(pairRegistration(HardlinkOpenFDLifecycle), "final-consistency"),
	"metadata.rsync_small_file_dataset":                  pairRegistration(RsyncSmallFileDataset),
	"metadata.tar_backup_restore":                        pairRegistration(TarBackupRestore),
	"metadata.rsync_incremental":                         pairRegistration(RsyncIncremental),
	"metadata.cross_client_manifest_10k":                 withContracts(pairRegistration(MetadataCrossClientManifest), "final-consistency"),
	"data.hardlink_inode_coherence":                      withContracts(pairRegistration(HardlinkInodeCoherence), "final-consistency"),
	"data.symlink_semantics":                             withContracts(pairRegistration(SymlinkSemantics), "final-consistency"),
	"xattr.lifecycle_matrix":                             singleRegistration(XattrLifecycleMatrix),
	"xattr.cross_client_visibility":                      withContracts(pairRegistration(XattrCrossClientVisibility), "final-consistency"),
	"xattr.namespace_mutation_matrix":                    singleRegistration(XattrNamespaceMutationMatrix),
	"xattr.unlink_recreate_isolation":                    singleRegistration(XattrUnlinkRecreateIsolation),
	"xattr.large_value_boundary":                         singleRegistration(XattrLargeValueBoundary),
	"mount_subdir.bidirectional_visibility":              withContracts(pairRegistration(SubdirBidirectionalVisibility, "client.subdir-mount"), "final-consistency"),
	"mount_subdir.remount_persistence":                   withContracts(pairRegistration(SubdirRemountPersistence, "client.subdir-mount", "client.remount"), "final-consistency"),
	"quota.fs_capacity_boundary":                         singleRegistration(QuotaFilesystemCapacity, "control.quota"),
	"quota.fs_inode_boundary":                            singleRegistration(QuotaFilesystemInodes, "control.quota"),
	"quota.subdir_capacity_inode_matrix":                 singleRegistration(QuotaSubdirMatrix, "control.quota"),
	"quota.mutation_reclaim_matrix":                      singleRegistration(QuotaMutationReclaim, "control.quota"),
	"quota.cross_directory_move_accounting":              singleRegistration(QuotaCrossDirectoryMove, "control.quota"),
	"dirstat.basic_delta_matrix":                         singleRegistration(DirStatBasicDelta, "control.dirstat"),
	"dirstat.rename_accounting":                          singleRegistration(DirStatRenameAccounting, "control.dirstat"),
	"dirstat.recursive_reconcile":                        singleRegistration(DirStatRecursiveReconcile, "control.dirstat"),
	"warmup.directory_filelist_matrix":                   singleRegistration(WarmupDirectoryFilelistMatrix, "control.warmup"),
	"trash.delete_restore_integrity":                     singleRegistration(TrashDeleteRestoreIntegrity, "control.trash"),
	"cache_node.start_conf":                              withCacheMembers(cacheRegistration(CacheNodeStartConf, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.member_list":                             withCacheMembers(cacheRegistration(CacheNodeMemberList, "cache.member.observe", "cache.member.control"), "member1", "member2", "member3"),
	"cache_node.member_weight":                           withCacheMembers(cacheRegistration(CacheNodeMemberWeight, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.member_unlock":                           withCacheMembers(cacheRegistration(CacheNodeMemberUnlock, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.member_leave":                            withCacheMembers(cacheRegistration(CacheNodeMemberLeave, "cache.member.observe", "cache.member.control"), "member1", "member2"),
	"cache_node.member_delete":                           withCacheMembers(cacheRegistration(CacheNodeMemberDelete, "cache.member.observe", "cache.member.control"), "member1", "member2"),
	"cache_node.sigterm_restart":                         withCacheMembers(cacheRegistration(CacheNodeSIGTERMRestart, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.sigkill_restart":                         withCacheMembers(cacheRegistration(CacheNodeSIGKILLRestart, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.multi_cache_dirs_initialization":         withCacheMembers(cacheRegistration(CacheNodeMultiCacheDirsInitialization, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.multi_dir_size_ratio_initialization":     withCacheMembers(cacheRegistration(CacheNodeMultiDirSizeRatioInitialization, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.multi_dir_independent_status":            withCacheMembers(cacheRegistration(CacheNodeMultiDirIndependentStatus, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.capacity_ratio_configuration":            withCacheMembers(cacheRegistration(CacheNodeCapacityRatioConfiguration, "cache.member.observe", "cache.member.control"), "member1"),
	"cache_node.free_space_threshold_10pct":              withCacheMembers(cacheRegistration(CacheNodeFreeSpaceThreshold10Pct, "cache.member.observe", "cache.member.control", "cache.disk-fixture"), "member1"),
	"cache_node.free_space_threshold_5pct":               withCacheMembers(cacheRegistration(CacheNodeFreeSpaceThreshold5Pct, "cache.member.observe", "cache.member.control", "cache.disk-fixture"), "member1"),
	"data.multi_reader_visibility":                       readersRegistration(MultiReaderVisibility),
	"data.writeback_stale_stage_no_replay":               withContracts(readersRegistration(WritebackStaleStageNoReplay, "client.role-stop", "cache.observe"), "final-consistency"),
	"data.serial_strict_matrix":                          withContracts(pairRegistration(SerialStrictMatrix), "final-consistency"),
	"data.size_transition_matrix":                        withContracts(pairRegistration(SizeTransitionMatrix), "final-consistency"),
	"data.generation_invalidation_matrix":                withContracts(readersRegistration(GenerationMatrix, "client.role-restart"), "final-consistency"),
	"data.chunk_cache_matrix":                            withContracts(readersRegistration(ChunkCacheMatrix), "final-consistency"),
	"data.writeback_rename_publish":                      withContracts(pairRegistration(WritebackRenamePublish), "final-consistency"),
	"data.writeback_rename_held_fd":                      withContracts(readersRegistration(WritebackRenameHeldFD), "final-consistency"),
	"data.writeback_recreate_inode":                      withContracts(readersRegistration(WritebackRecreateInode), "final-consistency"),
	"data.two_writer_truncate_append":                    withCrossClientAccess(withContracts(readersRegistration(TwoWriterTruncateAppend, "client.role-stop"), "final-consistency"), CrossClientWrite),
	"meta.remote_metadata_matrix":                        withContracts(pairRegistration(RemoteMetadataMatrix), "final-consistency"),
	"data.unlink_open_fd":                                withContracts(pairRegistration(UnlinkOpenFD), "final-consistency"),
	"data.sparse_seek_write":                             withContracts(pairRegistration(SparseSeekWrite), "final-consistency"),
	"data.disjoint_pwrite":                               withCrossClientAccess(withContracts(pairRegistration(DisjointPwrite), "final-consistency"), CrossClientWrite),
	"meta.readdir_pagination_large_dir":                  withContracts(pairRegistration(ReaddirPagination), "final-consistency"),
	"meta.readdir_mutation":                              withContracts(pairRegistration(ReaddirMutation), "final-consistency"),
	"data.close_only_crash_diagnostic":                   withContracts(pairRegistration(closeOnlyCrashDiagnostic, "client.remount", "client.crash"), "final-consistency"),
	"data.open_unsynced_crash_diagnostic":                withContracts(pairRegistration(openUnsyncedCrashDiagnostic, "client.remount", "client.crash"), "final-consistency"),
	"data.close_to_open_chunk_visibility":                withContracts(pairRegistration(strictCTOMutation("chunk")), "final-consistency"),
	"data.close_to_open_append_visibility":               withContracts(pairRegistration(strictCTOMutation("append")), "final-consistency"),
	"data.close_to_open_extend_visibility":               withContracts(pairRegistration(strictCTOMutation("extend")), "final-consistency"),
	"data.close_to_open_shrink_visibility":               withContracts(pairRegistration(strictCTOMutation("shrink")), "final-consistency"),
	"data.append_visibility":                             pairRegistration(AppendVisibility),
	"data.fsync_visibility":                              pairRegistration(FsyncVisibility),
	"data.fsync_crash_recovery":                          withContracts(pairRegistration(FsyncCrashRecovery, "client.remount", "client.crash"), "final-consistency"),
	"data.fdatasync_open_crash_recovery":                 withContracts(pairRegistration(FdatasyncOpenCrashRecovery, "client.remount", "client.crash"), "final-consistency"),
	"data.close_to_open_visibility":                      pairRegistration(CloseToOpenVisibility),
	"data.close_to_open_overwrite_visibility":            withContracts(pairRegistration(CloseToOpenOverwriteVisibility), "final-consistency"),
	"meta.negative_dentry_create_publish":                pairRegistration(NegativeDentryCreatePublish),
	"meta.single_dir_create_visibility":                  withContracts(pairRegistration(SingleDirCreateVisibility), "final-consistency"),
	"data.remount_persistence":                           pairRegistration(RemountPersistence, "client.remount"),
	"data.chunk_boundary_partial_overwrite":              withContracts(pairRegistration(ChunkBoundaryPartialOverwrite, "client.remount"), "final-consistency"),
	"data.writeback_restart_recovery":                    pairRegistration(WritebackRestartRecovery, "client.remount", "cache.observe"),
	"data.writeback_remote_persistence":                  pairRegistration(WritebackRemotePersistence, "client.remount", "cache.observe"),
	"data.truncate_append_continuous_visibility":         pairRegistration(TruncateAppendContinuousVisibility),
	"data.truncate_append_visibility":                    pairRegistration(TruncateAppendVisibility),
	"meta.directory_tree_rename_visibility":              pairRegistration(DirectoryTreeRenameVisibility),
	"meta.deep_path_functionality":                       pairRegistration(DeepPathFunctionality),
	"fs.smoke":                                           singleRegistration(Smoke),
	"data.overwrite":                                     singleRegistration(Overwrite),
	"data.overwrite_visibility":                          pairRegistration(OverwriteVisibility),
	"data.unlink_recreate_visibility":                    pairRegistration(UnlinkRecreateVisibility),
	"cache.remote_read":                                  singleRegistration(RemoteCacheRead, "cache.observe"),
	"cache.remote_read_fill_false":                       singleRegistration(RemoteCacheFillFalseRead, "cache.observe"),
	"cache.no_cache_read":                                singleRegistration(NoCacheRead, "cache.observe"),
	"cache.remote_writeback_read":                        singleRegistration(RemoteWritebackRead, "cache.observe"),
	"cache.local_disk_read":                              singleRegistration(LocalDiskCacheRead, "cache.observe"),
	"cache.local_disk_writeback_read":                    singleRegistration(LocalDiskWritebackRead, "cache.observe"),
	"cache.local_stage_remote_fill_false_cto_read":       singleRegistration(LocalStageRemoteFillFalseCTORead, "cache.observe"),
	"cache.local_stage_remote_fill_true_cto_read":        singleRegistration(LocalStageRemoteFillTrueCTORead, "cache.observe"),
	"cache.local_stage_remote_fill_false_writeback_read": singleRegistration(LocalStageRemoteFillFalseWritebackRead, "cache.observe"),
	"cache.local_stage_remote_fill_true_writeback_read":  singleRegistration(LocalStageRemoteFillTrueWritebackRead, "cache.observe"),
	"data.remote_cache_overwrite_visibility":             pairRegistration(RemoteCacheOverwriteVisibility, "cache.observe"),
	"data.remote_shared_cache_overwrite_visibility":      pairRegistration(RemoteSharedOverwriteVisibility, "cache.observe"),
	"meta.remote_cache_rename_overwrite_atomicity":       pairRegistration(RemoteCacheRenameOverwriteAtomicity, "cache.observe"),
	"meta.rename_visibility":                             pairRegistration(RenameVisibility),
	"meta.rename_overwrite_atomicity":                    pairRegistration(RenameOverwriteAtomicity),
	"meta.batch_namespace_visibility":                    pairRegistration(BatchNamespaceVisibility),
	"meta.rename_recreate_old_visibility":                pairRegistration(RenameRecreateOldVisibility),
	"meta.negative_dentry_rename_publish":                pairRegistration(NegativeDentryRenamePublish),
	"data.truncate_visibility":                           pairRegistration(TruncateVisibility),
	"data.truncate_extend_zero_fill":                     pairRegistration(TruncateExtendZeroFill),
}

var embeddedCatalog = mustLoadCatalog()

func mustLoadCatalog() []Case {
	catalog, err := LoadCatalog(definitionFiles, registrations)
	if err != nil {
		panic("invalid embedded case catalog: " + err.Error())
	}
	return catalog
}

func LoadCatalog(fsys fs.FS, registered map[string]Registration) ([]Case, error) {
	paths, err := fs.Glob(fsys, "definitions/*/*.yaml")
	if err != nil {
		return nil, fmt.Errorf("list case definitions: %w", err)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no case definitions found")
	}
	sort.Strings(paths)
	seen := map[string]string{}
	catalog := make([]Case, 0, len(paths))
	for _, path := range paths {
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		definition, err := ParseDefinition(path, data)
		if err != nil {
			return nil, err
		}
		if previous, duplicate := seen[definition.ID]; duplicate {
			return nil, fmt.Errorf("duplicate case id %q in %s and %s", definition.ID, previous, path)
		}
		definition.SourcePath = path
		registration, ok := registered[definition.ID]
		if !ok || registration.Handler == nil {
			return nil, fmt.Errorf("case %q has no handler", definition.ID)
		}
		if err := validateRegisteredDefinition(definition, registration.Execution); err != nil {
			return nil, fmt.Errorf("case %s: %w", definition.ID, err)
		}
		required := definition.RequiredChecks()
		contractDigest, err := registration.contractDigest(definition, required)
		if err != nil {
			return nil, fmt.Errorf("case %s: hash execution contract: %w", definition.ID, err)
		}
		seen[definition.ID] = path
		digest := sha256.Sum256(data)
		catalog = append(catalog, Case{
			ID:               definition.ID,
			Execution:        registration.Execution.Clone(),
			Spec:             check.Spec{Required: required},
			Run:              bindParameters(registration.Handler, definition.Parameters),
			Definition:       definition,
			DefinitionDigest: fmt.Sprintf("%x", digest),
			ContractDigest:   contractDigest,
		})
	}
	for id := range registered {
		if _, ok := seen[id]; !ok {
			return nil, fmt.Errorf("handler %q has no case definition", id)
		}
	}
	sort.Slice(catalog, func(i, j int) bool { return catalog[i].ID < catalog[j].ID })
	return catalog, nil
}

func (r Registration) contractDigest(d CaseDefinition, required []string) (string, error) {
	if r.BehaviorRevision == 0 {
		return "", nil
	}
	contract := struct {
		ID         string
		Revision   uint
		Parameters map[string]string
		Checks     []string
		Execution  ExecutionRequirements
	}{d.ID, r.BehaviorRevision, d.Parameters, required, r.Execution}
	b, err := json.Marshal(contract)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

func cloneDefinition(d CaseDefinition) CaseDefinition {
	d.Tags = slices.Clone(d.Tags)
	d.CacheLayers = slices.Clone(d.CacheLayers)
	d.Parameters = cloneMap(d.Parameters)
	d.Design = cloneMap(d.Design)
	d.Steps = slices.Clone(d.Steps)
	for i := range d.Steps {
		d.Steps[i].Checks = slices.Clone(d.Steps[i].Checks)
		d.Steps[i].Expectations = cloneMap(d.Steps[i].Expectations)
	}
	d.Limitations = slices.Clone(d.Limitations)
	return d
}

func cloneMap[K comparable, V any](in map[K]V) map[K]V {
	if in == nil {
		return nil
	}
	out := make(map[K]V, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func bindParameters(handler Handler, parameters map[string]string) Handler {
	bound := cloneMap(parameters)
	return func(ctx context.Context, c *CaseContext) error {
		if c == nil {
			return fmt.Errorf("case context is required")
		}
		local := *c
		local.parameters = cloneMap(bound)
		return handler(ctx, &local)
	}
}
