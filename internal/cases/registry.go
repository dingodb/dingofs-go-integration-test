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
	"strings"
	"sync"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
)

type Handler func(context.Context, *CaseContext) error

//go:embed actions.yaml definitions/*/*.yaml fragments/*.yaml
var definitionFiles embed.FS

var registrations = map[string]Registration{
	"cache.layered_read":                           cacheReadRegistration(layeredRead, "layered-fill-cto"),
	"cache.joint_remote_capacity_cycle":            jointNormalRegistration("capacity_cycle", cachepath.JointLazyCTO),
	"cache.joint_remote_node_read":                 jointNormalRegistration("node_read", cachepath.JointLazyCTO),
	"cache.joint_remote_writeback_pending_restart": withMemberFault(jointNormalRegistration("writeback_pending_restart", cachepath.JointWriteback), "member1"),
	"cache.joint_remote_writeback_flushed_restart": withMemberFault(jointNormalRegistration("writeback_flushed_restart", cachepath.JointWriteback), "member1"),
	"cache.joint_remote_expire_refill":             jointNormalRegistration("expire_refill", cachepath.JointFillCTO),
	"cache.joint_remote_fill_write_read":           jointNormalRegistration("fill_write_read", cachepath.JointFillCTO),
	"cache.joint_remote_lazy_fill_read":            jointNormalRegistration("lazy_fill_read", cachepath.JointLazyCTO),
	"cache.joint_remote_repeated_hit":              jointNormalRegistration("repeated_hit", cachepath.JointFillCTO),
	"cache.joint_remote_direct_read":               jointNormalRegistration("direct_read", cachepath.JointFillCTO),
	"cache.joint_remote_remount_persistence":       jointNormalRegistration("remount_persistence", cachepath.JointFillCTO),
	"cache.joint_remote_writeback_flush":           jointNormalRegistration("writeback_flush", cachepath.JointWriteback),
	"cache.joint_remote_overwrite_refresh":         jointNormalRegistration("overwrite_refresh", cachepath.JointFillCTO),
	"cache.joint_remote_truncate_refresh":          jointNormalRegistration("truncate_refresh", cachepath.JointFillCTO),
	"cache.joint_remote_rename_visibility":         jointNormalRegistration("rename_visibility", cachepath.JointFillCTO),
	"cache.joint_remote_delete_recreate":           jointNormalRegistration("delete_recreate", cachepath.JointFillCTO),
	"cache.member_outage_overwrite_visibility":     outageRegistration(withContracts(pairRegistration(CacheMemberOutageOverwriteVisibility, "cache.member.observe", "cache.member.control"), "final-consistency")),
	"cache.member_outage_read":                     outageRegistration(singleRegistration(CacheMemberOutageRead, "cache.member.observe", "cache.member.control")),
	"io.block_size_integrity_matrix":               pairRegistration(BlockSizeIntegrityMatrix),
	"io.random_sequential_pattern_matrix":          withBehaviorRevision(pairRegistration(RandomSequentialPatternMatrix), 1),
	"mount_subdir.nested_mapping":                  withContracts(pairRegistration(NestedSubdirMapping, "client.subdir-mount"), "final-consistency"),
	"mount_subdir.rename_boundary_visibility":      withContracts(pairRegistration(SubdirRenameBoundaryVisibility, "client.subdir-mount"), "final-consistency"),

	"xattr.hardlink_inode_sharing":               withContracts(pairRegistration(XattrHardlinkInodeSharing), "final-consistency"),
	"metadata.readdir_stat_manifest_consistency": withContracts(pairRegistration(ReaddirStatManifestConsistency), "final-consistency"),
	"metadata.three_client_convergence":          withContracts(readersRegistration(ThreeClientConvergence), "final-consistency"),
	"metadata.permission_change_visibility":      withContracts(readersRegistration(PermissionChangeVisibility), "final-consistency"),
	"metadata.ctime_cross_client":                withContracts(pairRegistration(CTimeCrossClient), "final-consistency"),
	"metadata.mtime_cross_client":                withContracts(pairRegistration(MTimeCrossClient), "final-consistency"),
	"metadata.directory_attr_roundtrip":          withContracts(pairRegistration(DirectoryAttrRoundtrip), "final-consistency"),
	"metadata.rename_overwrite_identity":         withContracts(pairRegistration(RenameOverwriteIdentity), "final-consistency"),
	"metadata.unlink_recreate_identity":          withContracts(pairRegistration(UnlinkRecreateIdentity), "final-consistency"),
	"data.write_during_read_consistency":         withContracts(pairRegistration(WriteDuringReadConsistency), "final-consistency"),
	"data.overwrite_reopen_visibility":           withContracts(pairRegistration(WriteDuringReadReopenOnly), "final-consistency"),
	"data.rename_open_fd_persistence":            withContracts(pairRegistration(RenameOpenFDPersistence), "final-consistency"),
	"data.truncate_open_fd_visibility":           withContracts(pairRegistration(TruncateOpenFDVisibility), "final-consistency"),
	"data.hardlink_open_fd_lifecycle":            withContracts(pairRegistration(HardlinkOpenFDLifecycle), "final-consistency"),
	"metadata.rsync_small_file_dataset":          pairRegistration(RsyncSmallFileDataset),
	"metadata.tar_backup_restore":                pairRegistration(TarBackupRestore),
	"metadata.rsync_incremental":                 pairRegistration(RsyncIncremental),
	"metadata.cross_client_manifest_10k":         withBehaviorRevision(withContracts(pairRegistration(MetadataCrossClientManifest), "final-consistency"), 2),
	"data.hardlink_inode_coherence":              withContracts(pairRegistration(HardlinkInodeCoherence), "final-consistency"),
	"data.symlink_semantics":                     withContracts(pairRegistration(SymlinkSemantics), "final-consistency"),
	"xattr.lifecycle_matrix":                     singleRegistration(XattrLifecycleMatrix),
	"xattr.cross_client_visibility":              withContracts(pairRegistration(XattrCrossClientVisibility), "final-consistency"),
	"xattr.namespace_mutation_matrix":            singleRegistration(XattrNamespaceMutationMatrix),
	"xattr.unlink_recreate_isolation":            singleRegistration(XattrUnlinkRecreateIsolation),
	"xattr.large_value_boundary":                 singleRegistration(XattrLargeValueBoundary),
	"mount_subdir.bidirectional_visibility":      withContracts(pairRegistration(SubdirBidirectionalVisibility, "client.subdir-mount"), "final-consistency"),
	"mount_subdir.remount_persistence":           withContracts(pairRegistration(SubdirRemountPersistence, "client.subdir-mount", "client.remount"), "final-consistency"),
	"quota.fs_capacity_boundary":                 singleRegistration(QuotaFilesystemCapacity, "control.quota"),
	"quota.fs_inode_boundary":                    singleRegistration(QuotaFilesystemInodes, "control.quota"),
	"quota.subdir_capacity_inode_matrix":         singleRegistration(QuotaSubdirMatrix, "control.quota"),
	"quota.mutation_reclaim_matrix":              singleRegistration(QuotaMutationReclaim, "control.quota"),
	"quota.cross_directory_move_accounting":      singleRegistration(QuotaCrossDirectoryMove, "control.quota"),
	"dirstat.basic_delta_matrix":                 withBehaviorRevision(singleRegistration(DirStatBasicDelta, "control.dirstat"), 2),
	"dirstat.rename_accounting":                  withBehaviorRevision(singleRegistration(DirStatRenameAccounting, "control.dirstat"), 2),
	"dirstat.recursive_reconcile":                withBehaviorRevision(singleRegistration(DirStatRecursiveReconcile, "control.dirstat"), 2),
	"warmup.directory_filelist_matrix":           singleRegistration(WarmupDirectoryFilelistMatrix, "control.warmup"),
	"trash.delete_restore_integrity":             singleRegistration(TrashDeleteRestoreIntegrity, "control.trash"),

	"data.multi_reader_visibility":         readersRegistration(MultiReaderVisibility),
	"data.writeback_stale_stage_no_replay": withContracts(withRoleCache(readersRegistration(WritebackStaleStageNoReplay, "client.role-stop", "client.role-restart", "cache.observe"), "client1", "local-read-writeback"), "final-consistency"),
	"data.serial_strict_matrix":            withContracts(pairRegistration(SerialStrictMatrix), "final-consistency"),
	"data.size_transition_matrix":          withContracts(pairRegistration(SizeTransitionMatrix), "final-consistency"),
	"data.generation_invalidation_matrix":  withContracts(readersRegistration(GenerationMatrix, "client.role-restart"), "final-consistency"),
	"data.generation_first_open": withContracts(readersRegistration(func(ctx context.Context, c *CaseContext) error {
		return generationFirstPhases(ctx, c, directDataPhases(ctx))
	}, "client.role-restart"), "final-consistency"),
	"data.chunk_cache_matrix":                            withContracts(readersRegistration(ChunkCacheMatrix), "final-consistency"),
	"data.writeback_rename_publish":                      withContracts(pairRegistration(WritebackRenamePublish), "final-consistency"),
	"data.writeback_rename_held_fd":                      withContracts(readersRegistration(WritebackRenameHeldFD), "final-consistency"),
	"data.writeback_recreate_inode":                      withContracts(readersRegistration(WritebackRecreateInode), "final-consistency"),
	"data.two_writer_truncate_append":                    withCrossClientAccess(withContracts(readersRegistration(TwoWriterTruncateAppend), "final-consistency"), CrossClientWrite),
	"meta.remote_metadata_matrix":                        withBehaviorRevision(withContracts(pairRegistration(RemoteMetadataMatrix), "final-consistency"), 2),
	"data.unlink_open_fd":                                withContracts(pairRegistration(UnlinkOpenFD), "final-consistency"),
	"data.sparse_seek_write":                             withContracts(pairRegistration(SparseSeekWrite), "final-consistency"),
	"meta.readdir_pagination_large_dir":                  withContracts(pairRegistration(ReaddirPagination), "final-consistency"),
	"meta.readdir_mutation":                              withContracts(pairRegistration(ReaddirMutation), "final-consistency"),
	"data.close_only_crash_diagnostic":                   withContracts(pairRegistration(closeOnlyCrashDiagnostic, "client.remount", "client.crash"), "final-consistency"),
	"data.open_unsynced_crash_diagnostic":                withContracts(pairRegistration(openUnsyncedCrashDiagnostic, "client.remount", "client.crash"), "final-consistency"),
	"data.fsync_visibility":                              withSameNamespaceRoot(pairRegistration(FsyncVisibility)),
	"data.fsync_crash_recovery":                          withContracts(pairRegistration(FsyncCrashRecovery, "client.remount", "client.crash"), "final-consistency"),
	"data.fdatasync_open_crash_recovery":                 withContracts(pairRegistration(FdatasyncOpenCrashRecovery, "client.remount", "client.crash"), "final-consistency"),
	"data.close_to_open_visibility":                      pairRegistration(CloseToOpenVisibility),
	"data.close_to_open_overwrite_visibility":            withContracts(pairRegistration(CloseToOpenOverwriteVisibility), "final-consistency"),
	"meta.negative_dentry_create_publish":                pairRegistration(NegativeDentryCreatePublish),
	"meta.single_dir_create_visibility":                  withContracts(pairRegistration(SingleDirCreateVisibility), "final-consistency"),
	"data.remount_persistence":                           pairRegistration(RemountPersistence, "client.remount"),
	"data.chunk_boundary_partial_overwrite":              withContracts(pairRegistration(ChunkBoundaryPartialOverwrite, "client.remount"), "final-consistency"),
	"data.writeback_restart_recovery":                    withRoleCache(pairRegistration(WritebackRestartRecovery, "client.remount", "cache.observe"), "client1", "local-read-writeback"),
	"data.writeback_remote_persistence":                  withRoleCache(pairRegistration(WritebackRemotePersistence, "client.remount", "cache.observe"), "client1", "local-read-writeback"),
	"data.truncate_append_continuous_visibility":         pairRegistration(TruncateAppendContinuousVisibility),
	"data.truncate_append_visibility":                    pairRegistration(TruncateAppendVisibility),
	"meta.directory_tree_rename_visibility":              withBehaviorRevision(pairRegistration(DirectoryTreeRenameVisibility), 2),
	"meta.deep_path_functionality":                       pairRegistration(DeepPathFunctionality),
	"data.unlink_recreate_visibility":                    pairRegistration(UnlinkRecreateVisibility),
	"cache.remote_read":                                  withBehaviorRevision(withAttachedMetrics(cacheReadRegistration(RemoteCacheRead, "remote-fill"), "client1"), 2),
	"cache.remote_read_fill_false":                       withBehaviorRevision(cacheReadRegistration(RemoteCacheFillFalseRead, "remote-no-fill-cto"), 2),
	"cache.no_cache_read":                                cacheReadRegistration(NoCacheRead, "no-cache-cto"),
	"cache.remote_writeback_read":                        withBehaviorRevision(cacheReadRegistration(RemoteWritebackRead, "remote-writeback"), 2),
	"cache.local_disk_read":                              withBehaviorRevision(cacheReadRegistration(LocalDiskCacheRead, "local-read-cto"), 2),
	"cache.local_disk_writeback_read":                    withBehaviorRevision(cacheReadRegistration(LocalDiskWritebackRead, "local-read-writeback"), 2),
	"cache.local_stage_remote_fill_false_cto_read":       withBehaviorRevision(cacheReadRegistration(LocalStageRemoteFillFalseCTORead, "local-stage-remote-no-fill-cto"), 2),
	"cache.local_stage_remote_fill_true_cto_read":        withBehaviorRevision(cacheReadRegistration(LocalStageRemoteFillTrueCTORead, "local-stage-remote-fill-cto"), 2),
	"cache.local_stage_remote_fill_false_writeback_read": withBehaviorRevision(cacheReadRegistration(LocalStageRemoteFillFalseWritebackRead, "local-stage-remote-no-fill-writeback"), 2),
	"cache.local_stage_remote_fill_true_writeback_read":  withBehaviorRevision(cacheReadRegistration(LocalStageRemoteFillTrueWritebackRead, "local-stage-remote-fill-writeback"), 2),
	"data.remote_cache_overwrite_visibility":             withBehaviorRevision(withAttachedMetrics(withRoleCache(pairRegistration(RemoteCacheOverwriteVisibility, "cache.observe"), "client2", "remote-fill"), "client2"), 2),
	"data.remote_shared_cache_overwrite_visibility":      withBehaviorRevision(sharedRemoteRegistration(pairRegistration(RemoteSharedOverwriteVisibility, "cache.observe"), "remote-fill"), 2),
	"meta.remote_cache_rename_overwrite_atomicity":       withBehaviorRevision(pairRegistration(RemoteCacheRenameOverwriteAtomicity, "cache.observe"), 3),
	"meta.rename_visibility":                             pairRegistration(RenameVisibility),
	"meta.rename_overwrite_atomicity":                    withBehaviorRevision(pairRegistration(RenameOverwriteAtomicity), 2),
	"meta.batch_namespace_visibility":                    withBehaviorRevision(pairRegistration(BatchNamespaceVisibility), 2),
	"meta.rename_recreate_old_visibility":                withBehaviorRevision(pairRegistration(RenameRecreateOldVisibility), 2),
	"meta.negative_dentry_rename_publish":                pairRegistration(NegativeDentryRenamePublish),

	"data.truncate_extend_zero_fill": pairRegistration(TruncateExtendZeroFill),
}

// Helper subprocesses serve filesystem requests without compiling any case YAML.
var embeddedCatalog = sync.OnceValue(mustLoadCatalog)

func mustLoadCatalog() []Case {
	catalog, err := LoadCatalog(definitionFiles, registrations)
	if err == nil {
		err = validateFeatureCoverage(catalog)
	}
	if err != nil {
		panic("invalid embedded case catalog: " + err.Error())
	}
	return catalog
}

func LoadCatalog(fsys fs.FS, registered map[string]Registration) ([]Case, error) {
	return loadCatalog(fsys, registered, false)
}

func loadCatalog(fsys fs.FS, registered map[string]Registration, faults bool) ([]Case, error) {
	paths, err := fs.Glob(fsys, "definitions/*/*.yaml")
	if err != nil {
		return nil, fmt.Errorf("list case definitions: %w", err)
	}
	paths = slices.DeleteFunc(paths, func(path string) bool { return strings.HasPrefix(path, "definitions/fault/") != faults })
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
		definition, err := parseDefinition(fsys, path, data)
		if err != nil {
			return nil, err
		}
		if (definition.Category == FaultCategory) != faults {
			return nil, fmt.Errorf("%s: fault cases must use category fault and live in definitions/fault/", path)
		}
		if previous, duplicate := seen[definition.ID]; duplicate {
			return nil, fmt.Errorf("duplicate case id %q in %s and %s", definition.ID, previous, path)
		}
		definition.SourcePath = path
		item, err := compileCase(definition, data, registered)
		if err != nil {
			return nil, err
		}
		seen[definition.ID] = path
		catalog = append(catalog, item)
	}
	for id := range registered {
		if _, ok := seen[id]; !ok {
			return nil, fmt.Errorf("handler %q has no case definition", id)
		}
	}
	sort.Slice(catalog, func(i, j int) bool { return catalog[i].ID < catalog[j].ID })
	return catalog, nil
}

// CompileDefinition checks a standalone draft with the same compiler used by LoadCatalog.
func CompileDefinition(name string, data []byte) (Case, error) {
	d, err := ParseDefinition(name, data)
	if err != nil {
		return Case{}, err
	}
	d.SourcePath = name
	c, err := compileCase(d, data, registrations)
	if err != nil {
		return Case{}, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}

// CompileDraft admits only ordinary reusable actions. Reusing an embedded ID
// would also inherit its ID-based concurrency approvals and reporting identity.
func CompileDraft(name string, data []byte) (*Draft, error) {
	c, err := CompileDefinition(name, data)
	if err != nil {
		return nil, err
	}
	if !c.Reusable() {
		return nil, fmt.Errorf("%s: draft execution requires reusable actions, not a dedicated workflow or fault case", c.ID)
	}
	if _, exists := lookupRegistered(c.ID); exists {
		return nil, fmt.Errorf("%s: already registered, choose a new draft ID", c.ID)
	}
	// A future registration of exactly this file must not turn development
	// results into formal evidence. Keep the real source SHA for diagnostics.
	c.ContractDigest = fmt.Sprintf("%x", sha256.Sum256([]byte("draft:"+c.ContractDigest)))
	return &Draft{item: c}, nil
}

// Reusable reports whether the actions select the implementation independently of the case ID.
func (c Case) Reusable() bool {
	_, native := workflows[c.ID]
	_, member := memberRecipes[c.ID]
	return c.Definition.Version == 2 && c.Definition.Category != FaultCategory && !native && !member
}

func compileCase(definition CaseDefinition, data []byte, registered map[string]Registration) (Case, error) {
	registration, ok := registered[definition.ID]
	if definition.Category == FaultCategory {
		// External operations require the dedicated runner's lock and recovery context.
		registration = pairRegistration(func(context.Context, *CaseContext) error { return fmt.Errorf("external faults require fault run") })
		if definition.Parameters["source"] == "" && definition.Parameters["plan_file"] != MetadataFaultPlan && definition.Parameters["plan_file"] != CrashManifestPlan {
			registration = sharedRemoteRegistration(registration, "remote-fill")
		}
	} else if definition.Version == 2 {
		if _, native := workflows[definition.ID]; native {
			if !ok || registration.Handler == nil {
				return Case{}, fmt.Errorf("case %s missing registered execution requirements", definition.ID)
			}
			registration.Handler = executableRegistration(definition).Handler
		} else {
			if registration.Handler != nil {
				return Case{}, fmt.Errorf("case %q has both executable steps and a registered handler", definition.ID)
			}
			registration = executableRegistration(definition)
		}
	} else if !ok || registration.Handler == nil {
		return Case{}, fmt.Errorf("case %q has no handler", definition.ID)
	}
	if contract := CaseContract(definition.ID); contract != FinalConsistency {
		registration = withContracts(registration, contract)
	}
	if err := validateCTOPublication(definition); err != nil {
		return Case{}, fmt.Errorf("case %s: %w", definition.ID, err)
	}
	if definition.ConsistencyWindow != "" {
		window, err := time.ParseDuration(definition.ConsistencyWindow)
		if err != nil || window <= 0 || window > maxConsistencyWindow || len(registration.Execution.ConsistencyContracts) != 1 || registration.Execution.ConsistencyContracts[0] != FinalConsistency {
			return Case{}, fmt.Errorf("case %s: consistency_window requires a final-consistency case and a duration in (0,60s]", definition.ID)
		}
		registration.Execution.ConsistencyWindow = window
	}
	if err := validateRegisteredDefinition(definition, registration.Execution); err != nil {
		return Case{}, fmt.Errorf("case %s: %w", definition.ID, err)
	}
	required := definition.RequiredChecks()
	contractDigest, err := registration.contractDigest(definition, required)
	if err != nil {
		return Case{}, fmt.Errorf("case %s: hash execution contract: %w", definition.ID, err)
	}
	digest := sha256.Sum256(data)
	return Case{
		ID:               definition.ID,
		Execution:        registration.Execution.Clone(),
		Spec:             check.Spec{Required: required},
		Run:              bindParameters(definition.ID, registration.Execution, registration.Handler, definition.Parameters),
		Definition:       definition,
		DefinitionDigest: fmt.Sprintf("%x", digest),
		ContractDigest:   contractDigest,
	}, nil
}

func (r Registration) contractDigest(d CaseDefinition, required []string) (string, error) {
	if d.Version == 2 {
		type action struct {
			ID, Actor, Operation, After, Boundary string
			Generation, Revision                  int
			Checks                                []string
		}
		contract := struct {
			Publication *PublicationDefinition `json:",omitempty"`
			Version     int
			ID          string
			Parameters  map[string]string
			Execution   ExecutionRequirements
			Steps       []action
		}{Publication: d.Publication, Version: d.Version, ID: d.ID, Parameters: d.Parameters, Execution: r.Execution}
		for _, step := range d.Steps {
			revision := operations[step.Operation].revision
			if _, ok := workflows[d.ID]; ok || d.Category == FaultCategory {
				revision = int(r.BehaviorRevision) + 1
			}
			if _, ok := memberRecipes[d.ID]; ok || publicationKind(d) != "" || isOverwritePlan(d) {
				revision = 1
			}
			contract.Steps = append(contract.Steps, action{
				ID: step.ID, Actor: step.Actor, Operation: step.Operation, After: step.After, Boundary: step.Boundary,
				Generation: step.Generation, Revision: revision, Checks: step.Checks,
			})
		}
		return hashContract(contract)
	}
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
	return hashContract(contract)
}

func hashContract(contract any) (string, error) {
	b, err := json.Marshal(contract)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

func cloneDefinition(d CaseDefinition) CaseDefinition {
	if p := d.Publication; p != nil {
		d.Publication = &PublicationDefinition{CacheLayers: slices.Clone(p.CacheLayers), Updates: slices.Clone(p.Updates)}
	}
	d.Tags = slices.Clone(d.Tags)
	d.Features = slices.Clone(d.Features)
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

func bindParameters(id string, execution ExecutionRequirements, handler Handler, parameters map[string]string) Handler {
	bound := cloneMap(parameters)
	window, contract := execution.ConsistencyWindow, execution.Contract()
	return func(ctx context.Context, c *CaseContext) error {
		if c == nil {
			return fmt.Errorf("case context is required")
		}
		local := *c
		local.parameters = cloneMap(bound)
		local.caseID = id
		if window > 0 {
			local.ConsistencyWindow = window
		}
		// The existing final-consistency engine performs a single round at
		// the supplied boundary, including a zero-delay round. Preserve the
		// legacy polling modes used by direct, unbound compatibility tests.
		if contract != "" && (local.ConsistencyContract == FinalConsistency || local.ConsistencyContract == contract || (local.ConsistencyContract == "" && contract != FinalConsistency)) {
			local.rule = contract
			local.ConsistencyContract = FinalConsistency
		}
		return handler(ctx, &local)
	}
}
