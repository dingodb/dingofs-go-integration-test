package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/control"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Separate the baseline timestamp from the next write even on coarse local
// filesystems. The zero-TTL case must not depend on a sleep or retry.
type mtimeFixture struct{ *heldLocal }

func (f mtimeFixture) WriteFile(ctx context.Context, name string, data []byte) (executor.OpResult, error) {
	op, err := f.heldLocal.WriteFile(ctx, name, data)
	if err == nil && string(data) == "v1" {
		baseline := time.Unix(1000, 0)
		err = os.Chtimes(filepath.Join(f.dir, name), baseline, baseline)
	}
	return op, err
}

type rsyncFixture struct{ Client }

func (rsyncFixture) RsyncIncremental(context.Context, string, string) (string, executor.OpResult, error) {
	return "", executor.OpResult{}, nil
}

type localCacheObserver struct {
	Client
	stats [][]byte
}

func (f *localCacheObserver) ReadFileDirect(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	return f.Client.ReadFile(ctx, path)
}
func (f *localCacheObserver) CacheStats(context.Context) ([]byte, executor.OpResult, error) {
	b := f.stats[0]
	f.stats = f.stats[1:]
	return b, executor.OpResult{Bytes: int64(len(b))}, nil
}
func (*localCacheObserver) Identity() executor.Identity {
	return executor.Identity{HostID: "h", MountID: 42, Source: "DingoFS:fixture"}
}

func TestDefinitionContractDetectsMissingHandlerCheck(t *testing.T) {
	ledger, err := check.New(check.Spec{Required: []string{"emitted", "not-emitted"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := ledger.Bool("emitted", true, true); err != nil {
		t.Fatal(err)
	}
	if got := ledger.Finish(); got.Status != report.Inconclusive {
		t.Fatalf("missing yaml check was not detected: %+v", got)
	}
}

func TestEmbeddedDefinitionsMatchSuccessfulHandlers(t *testing.T) {
	for _, testCase := range Catalog() {
		t.Run(testCase.ID, func(t *testing.T) {
			d := testCase.Definition
			if d.Version != 2 || d.Tags != nil || d.Limitations != nil || d.CacheLayers != nil {
				t.Fatalf("expected v2 case without author-facing catalog annotations: %s", d.ID)
			}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			ctx := successfulCaseContext(t, testCase.ID, ledger)
			recorder := &steptrace.Recorder{Checks: ledger.StepChecks}
			runCtx := steptrace.WithRecorder(context.Background(), recorder)
			if err := testCase.Run(runCtx, ctx); err != nil {
				t.Fatalf("handler rejected success fixture: %v", err)
			}
			var completed []string
			for _, step := range recorder.Snapshot() {
				if step.ParentID == "" {
					if step.Status != "PASS" {
						t.Fatalf("step %s: %s", step.ID, step.Status)
					}
					completed = append(completed, step.ID)
				}
			}
			var expected []string
			for _, step := range testCase.Definition.Steps {
				expected = append(expected, step.ID)
			}
			if !slices.Equal(completed, expected) {
				t.Fatalf("completed steps %v; expected %v", completed, expected)
			}
			result := ledger.Finish()
			if result.Status != report.Pass || len(result.Checks) != len(testCase.Definition.RequiredChecks()) {
				t.Fatalf("yaml contract not satisfied: %+v", result)
			}
		})
	}
}

func TestWriteDuringReadRequiresReopenChecks(t *testing.T) {
	for _, testCase := range Catalog() {
		if testCase.ID == "data.write_during_read_consistency" {
			got := strings.Join(testCase.Definition.RequiredChecks(), ",")
			if got != "v1-prefix-content,overwrite-length,held-read,reopened,reopen-length,reopen-content" {
				t.Fatalf("required checks = %s", got)
			}
			return
		}
	}
	t.Fatal("data.write_during_read_consistency not found")
}

func successfulCaseContext(t *testing.T, id string, ledger *check.Ledger) *CaseContext {
	t.Helper()
	return sizedCaseContext(t, id, ledger, 65536)
}

func sizedCaseContext(t *testing.T, id string, ledger *check.Ledger, size uint64) *CaseContext {
	t.Helper()
	common := caseFixture(t, id, ledger, size)
	if rule := CaseContract(id); rule != FinalConsistency {
		common.ConsistencyContract = rule
		for _, flag := range CacheFlags(id) {
			common.CacheBoundaries = append(common.CacheBoundaries, NewCacheBoundary("client2", flag, 0, "test"))
			if flag == ChunkTTLFlag {
				common.CacheBoundaries = append(common.CacheBoundaries, NewCacheBoundary("client3", flag, 0, "test"))
			}
		}
	}
	return common
}

func caseFixture(t *testing.T, id string, ledger *check.Ledger, size uint64) *CaseContext {
	t.Helper()
	if id == "fs.metadata_single" || id == "fs.metadata_errno" || id == "meta.directory_reuse_visibility" {
		return singleContext(t, ledger)
	}
	if posix.IsAtomicRace(id) {
		return atomicContext(t, id, ledger)
	}
	if id == "cache.local_expire_refill" {
		return expiryContext(t, ledger)
	}
	if IsLocalHotCase(id) {
		return hotContext(t, ledger)
	}
	switch id {
	case "cache.remote_group_isolation", "cache.layered_peer_handoff", "cache.remote_node_reuse", "cache.remote_lazy_reuse", "cache.remote_peer_handoff", "cache.remote_path_isolation", "cache.layered_path_isolation":
		return peerCacheContext(t, ledger, id)
	case "metadata.group_mask", "metadata.setgid_directory", "metadata.creation_mask", "metadata.alias_permission", "metadata.replace_permission":
		return maskContext(t, ledger, id)
	case "data.seeded_truncate_mix", "data.random_overwrite_remount", "data.random_overwrite_drained":
		return randomMutationContext(t, ledger)
	case "data.chunk_remote_first", "data.size_boundary_transitions", "data.truncate_append_handoff":
		return boundaryIOContext(t, ledger)
	case "data.held_reopen_first", "data.fsync_open_sample", "data.writeback_close_history":
		return publicationReadContext(t, ledger, id)
	case "io.mmap_msync", "io.mmap_truncate",
		"io.direct_buffered", "io.fallocate_extend", "io.fallocate_keep_size", "io.punch_hole", "io.zero_range", "io.zero_range_keep_size",
		"io.random_write_sequential_read", "io.random_write_peer_read", "io.parallel_files_single", "io.parallel_files_triple",
		"io.request_sizes_single", "io.request_sizes_triple", "io.large_requests_single", "io.large_requests_triple",
		"io.random_reopen_hot", "io.random_reopen_cold", "io.random_reopen_quiet", "io.mixed_files_direct", "io.mixed_partitions", "io.rotate_direct":
		return clientIOContext(t, ledger)
	case "io.sequential_write_random_read", "io.random_write_random_read", "io.sequential_mixed", "io.random_mixed",
		"fs.open_offsets_eof", "data.rename_held_write", "meta.publish_peer_changes", "data.reopen_quiet", "data.reopen_sample":
		return functionalContext(t, ledger, id)
	case "meta.publish_add", "meta.publish_delete", "meta.publish_edit", "meta.publish_positive", "meta.publish_negative", "meta.publish_first", "meta.swap_plain", "meta.swap_local", "meta.swap_layered", "data.hot_replace", "data.hot_replace_held", "data.overlap_serial":
		return jointPublicationContext(t, ledger, id)
	case "data.pwrite_history", "data.overlap_ranges", "data.overwrite_read_race", "data.shrink_read_race", "data.regrow_cycles", "data.seeded_boundary_patches", "data.shrink_sparse_patch", "data.seam_handoff", "data.empty_peer_rewrite", "data.linked_name_reuse", "data.replace_linked_pair", "data.rotate_then_patch", "data.same_page_writes", "data.truncate_patch_cycles", "data.alias_patch_refresh", "data.shrink_prefix_race", "data.replace_alias_race", "data.recreate_dual_write", "data.sliding_handoff", "data.deep_tree_move", "data.mixed_seam_swap", "data.mixed_tail_handoff", "data.sync_rename_close", "data.sparse_double_seam", "data.negative_alias_publish", "data.held_alias_rename", "data.alias_append_after_cut", "data.fdatasync_replace", "data.chunk_cut_regrow", "data.writer_return", "data.replace_held_updates", "data.recreate_held_updates", "data.fsync_two_readers":
		return transitionContext(t, ledger, id)
	case "meta.warm_exclusive_create", "meta.mkdir_race", "meta.file_directory_race", "meta.parallel_create_unlink", "meta.parallel_rename", "meta.cross_parent_replace_read", "meta.cross_parent_reuse":
		return parallelContext(t, ledger, id)
	case "fs.name_byte_boundary", "fs.symlink_failure_lifecycle", "meta.replace_open_snapshot", "metadata.directory_access_cycle":
		return boundaryContext(t, ledger)
	case "meta.exclusive_create_race", "meta.rename_unlink_race", "meta.rmdir_create_race", "fs.hardlink_failure_integrity", "meta.cross_parent_subtree", "metadata.denied_mutations", "fs.rename_nonempty_integrity", "fs.cross_parent_lifecycle", "meta.unlink_open_race", "metadata.access_revocation", "fs.directory_failure_integrity":
		return metadataP0Context(t, ledger)
	case "fs.failed_operations_preserve_state", "data.unlink_recreate_immediate", "metadata.rsync_directory_mtime",
		"meta.directory_publish_cold", "meta.directory_publish_participant", "meta.warm_tree_replacement", "data.manifest_first_read":
		return publicationContext(t, ledger)
	}
	if strings.HasPrefix(id, "cache.refresh_") {
		return refreshContext(t, ledger, id)
	}
	if id == "cache.layered_read" {
		return layeredSuccessContext(t, ledger)
	}
	if strings.HasPrefix(id, "cache.joint_remote_") {
		return jointSuccessContext(t, id, ledger)
	}
	if strings.HasPrefix(id, "cache_node.") {
		fixture := newCacheNodeFixture()
		if id == "cache_node.free_space_threshold_10pct" || id == "cache_node.free_space_threshold_5pct" {
			fixture.vars["dingofs_disk_cache_0_cache_full"] = "1"
		}
		return &CaseContext{CacheControl: fixture, Checks: ledger}
	}
	baseClient := localClient{t.TempDir()}
	baseMetadata := localMetadata{baseClient}
	common := &CaseContext{Client: baseClient, Reader: baseClient, WriterMetadata: baseMetadata, WriterRenameReplace: baseMetadata, ReaderMetadata: baseMetadata, WriterMutation: baseMetadata, Checks: ledger, Seed: 11, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"}
	switch id {
	case "cache.member_outage_overwrite_visibility", "cache.member_outage_read":
		f := newCacheNodeFixture()
		_ = f.Start(context.Background(), "member1")
		common.CacheControl = f
		return common
	case "io.block_size_integrity_matrix", "io.random_sequential_pattern_matrix":
		f := &ioPatternFixture{localClient: baseClient, digests: map[string]string{}, sizes: map[string]int64{}}
		common.Client, common.Reader = f, f
		common.WriterBoundary, common.ReaderBoundary = f, f
		return common
	case "mount_subdir.nested_mapping", "mount_subdir.rename_boundary_visibility":
		shared := newSemanticsClient()
		full, sub := subdirView{shared, ""}, subdirView{shared, "nested/scope"}
		common.Client, common.Reader = full, sub
		common.WriterMetadata = shared
		return common
	case "xattr.rename_preservation", "xattr.cross_directory_move_preservation", "xattr.truncate_preservation", "xattr.hardlink_inode_sharing":
		client := newSemanticsClient()
		common.Client, common.Reader = client, client
		common.WriterMetadata, common.ReaderMetadata = client, client
		common.WriterMutation, common.WriterDirectory = client, client
		return common
	case "meta.negative_dentry_rename_publish":
		common.Reader = &negativePublishReader{localMetadata: baseMetadata}
		return common
	case "metadata.readdir_stat_manifest_consistency":
		client := newIdentityManifestClient(t)
		common.Client, common.Reader = client, client
		common.WriterDirectory, common.ReaderDirectory, common.ReaderMetadata = client, client, client
		return common
	case "metadata.three_client_convergence", "metadata.permission_change_visibility":
		h := &heldLocal{localClient: baseClient}
		common.Client, common.Reader = h, h
		common.Clients = map[string]Client{"client1": h, "client2": h, "client3": h}
		common.WriterMetadata, common.ReaderMetadata, common.WriterMode = h, h, h
		common.WriterDirectory, common.ReaderDirectory = h, h
		return common
	case "metadata.ctime_cross_client", "metadata.mtime_cross_client", "metadata.directory_attr_roundtrip", "metadata.rename_overwrite_identity", "metadata.unlink_recreate_identity":
		h := &heldLocal{localClient: baseClient}
		common.Client, common.Reader = h, h
		common.WriterMetadata, common.ReaderMetadata, common.WriterRenameReplace, common.WriterMutation = h, h, h, h
		common.WriterMode, common.WriterDirectory = h, h
		if id == "metadata.mtime_cross_client" {
			common.Client = mtimeFixture{h}
		}
		return common
	case "data.write_during_read_consistency", "data.overwrite_reopen_visibility", "data.rename_open_fd_persistence", "data.truncate_open_fd_visibility", "data.hardlink_open_fd_lifecycle":
		h := &heldLocal{localClient: baseClient}
		if id == "data.write_during_read_consistency" || id == "data.overwrite_reopen_visibility" {
			h.snapshotReads = true
			common.ConsistencyContract = "final-consistency"
		}
		common.Client, common.Reader = h, h
		common.WriterMetadata, common.ReaderMetadata, common.WriterMutation = h, h, h
		return common
	case "metadata.rsync_incremental", "metadata.rsync_small_file_dataset", "metadata.tar_backup_restore":
		client := rsyncFixture{baseClient}
		common.Client, common.Reader = client, client
		return common
	case "metadata.cross_client_manifest_10k":
		manifest, _ := plannedManifest(common.Seed, "manifest", 10000)
		manifest.SHA256 = strings.Repeat("a", 64)
		client := newSemanticsClient()
		client.manifest = manifest
		common.Client, common.Reader = client, client
		return common
	case "data.hardlink_inode_coherence", "data.symlink_semantics", "xattr.lifecycle_matrix", "xattr.cross_client_visibility", "xattr.namespace_mutation_matrix", "xattr.unlink_recreate_isolation", "xattr.large_value_boundary":
		client := newSemanticsClient()
		common.Client, common.Reader = client, client
		return common
	case "mount_subdir.bidirectional_visibility", "mount_subdir.remount_persistence":
		shared := newSemanticsClient()
		full, sub := subdirView{shared, ""}, subdirView{shared, "scope"}
		common.Client, common.Reader = full, sub
		common.Remount = func(context.Context, []byte) (Client, bool, error) { return sub, true, nil }
		return common
	case "quota.fs_capacity_boundary", "quota.fs_inode_boundary", "quota.subdir_capacity_inode_matrix", "quota.mutation_reclaim_matrix", "quota.cross_directory_move_accounting", "dirstat.basic_delta_matrix", "dirstat.rename_accounting", "dirstat.recursive_reconcile", "warmup.directory_filelist_matrix", "trash.delete_restore_integrity":
		client := newSemanticsClient()
		controlFixture := &semanticsControl{client: client, quotas: map[string]control.Quota{}}
		common.Client, common.Reader = client, client
		common.Quota, common.DirStat, common.Warmup, common.Trash = controlFixture, controlFixture, controlFixture, controlFixture
		return common
	case "data.writeback_rename_publish", "data.writeback_rename_held_fd", "data.writeback_recreate_inode", "data.two_writer_truncate_append", "meta.remote_metadata_matrix":
		writer := normalWriterLocal{serialMatrixWriter{&stageSyncClient{localClient: baseClient}}}
		reader := &serialMatrixReader{localMetadata: baseMetadata}
		common.Client, common.Reader = writer, reader
		common.Clients = map[string]Client{"client1": writer, "client2": reader, "client3": &heldLocal{localClient: baseClient}}
		common.WriterMetadata, common.ReaderMetadata = baseMetadata, reader
		common.WriterRenameReplace = baseMetadata
		if id == "data.two_writer_truncate_append" {
			second := &twoWriterLocal{serialMatrixWriter: serialMatrixWriter{&stageSyncClient{localClient: baseClient}}}
			common.Clients["client3"] = second
			common.TransferOwner = func(context.Context, string, string, string, []byte) (Client, error) { return second, nil }
		}
		return common
	case "data.chunk_cache_matrix":
		writer := &ctoMutationFixture{localMetadata: baseMetadata, reads: map[int]int{}, seen: map[int][]byte{}, mode: "ok"}
		hot := &countingChunkReader{Client: writer, CTOReader: writer, MetadataClient: writer, BoundaryClient: writer}
		cold := &countingChunkReader{Client: writer, CTOReader: writer, MetadataClient: writer, BoundaryClient: writer}
		common.Client, common.Reader = writer, hot
		common.Clients = map[string]Client{"client1": writer, "client2": hot, "client3": cold}
		common.ConsistencyWindow = 10 * time.Second
		return common
	case "data.generation_first_open":
		return generationSampleContext(t, ledger)
	case "cache.writeback_hot_mutation", "cache.writeback_suffix":
		return localProbeContext(t, ledger, id)
	case "data.generation_invalidation_matrix":
		writer := serialMatrixWriter{&stageSyncClient{localClient: baseClient}}
		hot := &sizeTransitionReader{serialMatrixReader: &serialMatrixReader{localMetadata: baseMetadata}}
		cold := &sizeTransitionReader{serialMatrixReader: &serialMatrixReader{localMetadata: baseMetadata}}
		common.Client, common.Reader = writer, hot
		common.Clients = map[string]Client{"client1": writer, "client2": hot, "client3": cold}
		common.RestartClient = func(context.Context, string) (Client, error) { return hot, nil }
		return common
	case "data.size_transition_matrix":
		writer := serialMatrixWriter{&stageSyncClient{localClient: baseClient}}
		reader := &sizeTransitionReader{serialMatrixReader: &serialMatrixReader{localMetadata: baseMetadata}}
		common.Client, common.Reader = writer, reader
		common.WriterSync, common.WriterBoundary = writer, writer
		common.ReaderCTO, common.ReaderMetadata, common.ReaderBoundary = reader, reader, reader
		return common
	case "data.serial_strict_matrix":
		writer := serialMatrixWriter{&stageSyncClient{localClient: baseClient}}
		reader := &serialMatrixReader{localMetadata: baseMetadata}
		common.Client, common.Reader = writer, reader
		common.WriterSync, common.WriterBoundary, common.WriterMetadata = writer, writer, baseMetadata
		common.ReaderCTO, common.ReaderMetadata, common.ReaderBoundary = reader, reader, reader
		return common
	case "data.writeback_stale_stage_no_replay":
		a := &stageSyncClient{localClient: baseClient}
		b := &stageSyncClient{localClient: baseClient}
		common.Client, common.Reader = a, baseClient
		common.Clients = map[string]Client{"client1": a, "client2": baseClient, "client3": b}
		common.PrepareOwnerTransfer = func(context.Context, string, []byte) error { return nil }
		common.StageFileCheckpoint = func(context.Context, string) (uint64, error) { return 1, nil }
		common.TransferOwner = func(context.Context, string, string, string, []byte) (Client, error) { return b, nil }
		common.StopClient = func(context.Context, string) error { return nil }
		common.RestartClient = func(context.Context, string) (Client, error) { return baseClient, nil }
		return common
	case "data.fdatasync_open_crash_recovery":
		writer := &heldDataSyncClient{localClient: baseClient}
		reader := &ctoMutationFixture{localMetadata: baseMetadata, reads: map[int]int{}, seen: map[int][]byte{}, mode: "ok"}
		common.Client, common.Reader, common.WriterDataSync = writer, reader, writer
		common.PrepareRecovery = func(context.Context) error { return nil }
		common.Remount = func(context.Context, []byte) (Client, bool, error) { return reader, true, nil }
		return common
	case "data.disjoint_pwrite":
		writer := sparseLocal{localMetadata: baseMetadata}
		common.WriterBoundary = &disjointLocal{sparseLocal: writer}
		common.ReaderBoundary = &disjointLocal{sparseLocal: writer}
		return common
	case "meta.readdir_mutation":
		paged := &mutationPagesFixture{pagedLocal: pagedLocal{treeLocal: treeLocal{baseMetadata}}, firstPair: make(chan struct{})}
		common.Client, common.Reader = paged, paged
		common.WriterMetadata, common.ReaderMetadata = paged, paged
		common.WriterDirectory, common.ReaderDirectory = paged, paged
		common.ConsistencyWindow = 10 * time.Second
		return common
	case "data.sparse_seek_write":
		writer := sparseLocal{localMetadata: baseMetadata}
		common.ReaderBoundary, common.WriterBoundary = writer, writer
		common.ReaderMetadata = writer
		return common
	case "data.unlink_open_fd":
		common.Reader = &heldLocal{localClient: baseClient}
		return common
	case "meta.readdir_pagination_large_dir":
		tree := treeLocal{baseMetadata}
		paged := pagedLocal{treeLocal: tree}
		common.Reader, common.ReaderMetadata = paged, paged
		common.WriterDirectory, common.ReaderDirectory = paged, paged
		common.ConsistencyWindow = 10 * time.Second
		return common
	case "data.multi_reader_visibility":
		common.Clients = map[string]Client{"client1": baseClient, "client2": baseClient, "client3": baseClient}
		return common
	case "data.close_to_open_shrink_visibility", "data.close_to_open_extend_visibility", "data.close_to_open_append_visibility", "data.close_to_open_chunk_visibility":
		f := &ctoMutationFixture{localMetadata: baseMetadata, reads: map[int]int{}, seen: map[int][]byte{}, mode: "ok"}
		common.Client, common.Reader = f, f
		common.WriterCTOMutation, common.ReaderCTO, common.ReaderBoundary = f, f, f
		common.ConsistencyWindow = 10 * time.Second
		return common

	case "data.close_to_open_overwrite_visibility":
		writer := &ctoPublishingWriter{localMetadata: baseMetadata, warmed: map[int]bool{}}
		common.Client, common.WriterSync = writer, writer
		return common
	case "meta.single_dir_create_visibility":
		tree := treeLocal{baseMetadata}
		common.Reader, common.WriterMetadata, common.ReaderMetadata = tree, tree, tree
		common.WriterDirectory, common.ReaderDirectory = tree, tree
		common.WriterSync = &heldSyncClient{localClient: baseClient}
		common.ConsistencyWindow = 10 * time.Second
		return common
	case "data.chunk_boundary_partial_overwrite":
		virtual := virtualBoundaryClient{baseMetadata}
		common.Client, common.Reader, common.WriterSync = virtual, virtual, virtual
		common.WriterBoundary, common.ReaderBoundary = virtual, virtual
		common.RemountFiles = func(context.Context, []ExpectedFile) (Client, bool, error) { return virtual, true, nil }
		return common
	case "meta.remote_cache_rename_overwrite_atomicity":
		common.Cache = &localCacheObserver{Client: baseClient, stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(1048676, 2, 0, 0)}}
		common.CacheQuietPeriod = time.Millisecond
		common.CacheEvidence = &cachepath.Evidence{}
		return common
	case "data.close_only_crash_diagnostic", "data.open_unsynced_crash_diagnostic":
		writer := &diagnosticWriter{localClient: baseClient}
		reader := &diagnosticReader{localMetadata: baseMetadata, mode: "full"}
		common.Client, common.Reader, common.WriterUnsynced = writer, reader, writer
		common.Diagnostic = &report.CrashDiagnostic{}
		common.PrepareRecovery = func(context.Context) error { return nil }
		common.Remount = func(context.Context, []byte) (Client, bool, error) {
			if writer.file != nil {
				_ = writer.file.Close()
				writer.file = nil
			}
			return reader, true, nil
		}
		return common
	case "data.fsync_crash_recovery":
		writer := &heldSyncClient{localClient: baseClient}
		reader := &ctoMutationFixture{localMetadata: baseMetadata, reads: map[int]int{}, seen: map[int][]byte{}, mode: "ok"}
		common.Client, common.Reader, common.WriterSync = writer, reader, writer
		common.PrepareRecovery = func(context.Context) error { return nil }
		common.Remount = func(context.Context, []byte) (Client, bool, error) { return reader, true, nil }
		return common
	case "data.remount_persistence", "data.writeback_restart_recovery", "data.writeback_remote_persistence":
		writer := &heldSyncClient{localClient: baseClient}
		common.Client, common.Reader, common.WriterSync = writer, baseClient, writer
		common.Remount = func(context.Context, []byte) (Client, bool, error) { return baseClient, true, nil }
		return common
	case "data.fsync_visibility", "data.close_to_open_visibility":
		writer := &heldSyncClient{localClient: baseClient}
		common.Client, common.Reader, common.WriterSync = writer, baseClient, writer
		common.WriterMetadata, common.ReaderMetadata = baseMetadata, baseMetadata
		return common
	case "data.truncate_append_visibility", "data.truncate_append_continuous_visibility":
		writer := appendLocal{treeLocal{baseMetadata}}
		common.Client, common.Reader = writer, writer
		common.WriterMutation, common.WriterAppend = writer, writer
		return common
	case "data.append_visibility":
		appender := appendLocal{treeLocal{baseMetadata}}
		common.Client, common.Reader = appender, appender
		common.WriterAppend = appender
		return common
	case "meta.directory_tree_rename_visibility":
		tree := treeLocal{baseMetadata}
		common.Client, common.Reader = tree, tree
		common.WriterDirectory, common.ReaderDirectory = tree, tree
		return common
	case "meta.deep_path_functionality":
		writer := appendLocal{treeLocal{baseMetadata}}
		reader := treeLocal{baseMetadata}
		common.Client, common.Reader = writer, reader
		common.WriterMetadata, common.ReaderMetadata = writer, reader
		common.WriterDirectory, common.ReaderDirectory = writer, reader
		common.WriterAppend = writer
		return common
	case "cache.remote_read":
		fixture := &cacheFixture{stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(100+size, 3, 0, 0)}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, CacheEvidence: &cachepath.Evidence{}}
	case "cache.remote_read_fill_false":
		initial := cacheMetrics(100, 1, 0, 0)
		first := cacheMetrics(100+size, 3, 0, 0)
		fixture := &cacheFixture{stats: [][]byte{initial, initial, initial, initial, first, first, first, cacheMetrics(100+2*size, 5, 0, 0)}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, BaselineCacheEvidence: &cachepath.Evidence{}, CacheEvidence: &cachepath.Evidence{}}
	case "cache.no_cache_read":
		initial := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 0)
		written := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, size)
		read := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), size, size)
		fixture := &cacheFixture{stats: [][]byte{initial, initial, written, written, written, read}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cachepath.LocalWriteEvidence{}, CacheEvidence: &cachepath.Evidence{}, ObjectWriteEvidence: &cachepath.ObjectEvidence{}, ObjectReadEvidence: &cachepath.ObjectEvidence{}}
	case "cache.remote_writeback_read":
		initial := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 0)
		written := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, size), 0, 0)
		first := withObjectMetrics(localStageRemoteMetrics(0, 0, 100+size, 3, 0, 0, 0, size), 0, 0)
		second := withObjectMetrics(localStageRemoteMetrics(0, 0, 100+2*size, 5, 0, 0, 0, size), 0, 0)
		fixture := &cacheFixture{stats: [][]byte{initial, written, written, written, first, first, first, second, second}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cachepath.LocalWriteEvidence{}, BaselineCacheEvidence: &cachepath.Evidence{}, CacheEvidence: &cachepath.Evidence{}, ObjectWriteEvidence: &cachepath.ObjectEvidence{}, ObjectReadEvidence: &cachepath.ObjectEvidence{}}
	case "cache.local_stage_remote_fill_false_cto_read":
		initial := localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0)
		first := localStageRemoteMetrics(0, 0, 100+size, 3, 0, 0, 0, 0)
		fixture := &cacheFixture{stats: [][]byte{initial, initial, initial, initial, first, first, first, localStageRemoteMetrics(0, 0, 100+2*size, 5, 0, 0, 0, 0)}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cachepath.LocalWriteEvidence{}, BaselineCacheEvidence: &cachepath.Evidence{}, CacheEvidence: &cachepath.Evidence{}}
	case "cache.local_stage_remote_fill_true_cto_read":
		initial := localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0)
		written := localStageRemoteMetrics(0, 0, 100, 1, 0, 0, size, 0)
		first := localStageRemoteMetrics(0, 0, 100+size, 3, 0, 0, size, 0)
		fixture := &cacheFixture{stats: [][]byte{initial, written, written, written, first, first, first, localStageRemoteMetrics(0, 0, 100+2*size, 5, 0, 0, size, 0)}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cachepath.LocalWriteEvidence{}, BaselineCacheEvidence: &cachepath.Evidence{}, CacheEvidence: &cachepath.Evidence{}}
	case "cache.local_stage_remote_fill_false_writeback_read":
		initial := withStageBlocks(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0)
		staged := withStageBlocks(localStageRemoteMetrics(size, 0, 100, 1, 0, 0, 0, 0), 1)
		first := withStageBlocks(localStageRemoteMetrics(size, 0, 100, 1, 0, size, 0, 0), 1)
		drained := withStageBlocks(localStageRemoteMetrics(size, size, 100, 1, 0, size, 0, 0), 0)
		latest := withStageBlocks(localStageRemoteMetrics(size, size, 100+size, 3, 0, size, 0, 0), 0)
		fixture := &cacheFixture{stats: [][]byte{initial, staged, staged, staged, first, drained, drained, drained, drained, latest}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cachepath.LocalWriteEvidence{}, BaselineLocalEvidence: &cachepath.LocalEvidence{}, CacheEvidence: &cachepath.Evidence{}, ClearLocalCache: func(context.Context) (cachepath.CacheClearEvidence, error) {
			return cachepath.CacheClearEvidence{Port: 11505, BeforeBytes: size, AfterBytes: 0, FlagsRestored: true}, nil
		}, ClearEvidence: &cachepath.CacheClearEvidence{}}
	case "cache.local_stage_remote_fill_true_writeback_read":
		initial := withStageBlocks(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0)
		staged := withStageBlocks(localStageRemoteMetrics(size, 0, 100, 1, 0, 0, 0, 0), 1)
		first := withStageBlocks(localStageRemoteMetrics(size, 0, 100, 1, 0, size, 0, 0), 1)
		second := withStageBlocks(localStageRemoteMetrics(size, 0, 100, 1, 0, 2*size, 0, 0), 1)
		drained := withStageBlocks(localStageRemoteMetrics(size, size, 100, 1, 0, 2*size, 0, 0), 0)
		latest := withStageBlocks(localStageRemoteMetrics(size, size, 100+size, 3, 0, 2*size, 0, 0), 0)
		fixture := &cacheFixture{stats: [][]byte{initial, staged, staged, staged, first, first, first, second, drained, drained, drained, drained, latest}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cachepath.LocalWriteEvidence{}, BaselineLocalEvidence: &cachepath.LocalEvidence{}, LocalEvidence: &cachepath.LocalEvidence{}, CacheEvidence: &cachepath.Evidence{}, ClearLocalCache: func(context.Context) (cachepath.CacheClearEvidence, error) {
			return cachepath.CacheClearEvidence{Port: 11506, BeforeBytes: size, AfterBytes: 0, FlagsRestored: true}, nil
		}, ClearEvidence: &cachepath.CacheClearEvidence{}}
	case "cache.local_disk_read":
		initial := localCaseMetrics(0, 0, 0)
		first := localCaseMetrics(0, size, 0)
		fixture := &cacheFixture{stats: [][]byte{initial, initial, initial, initial, first, first, first, localCaseMetrics(size, size, 0)}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, BaselineLocalEvidence: &cachepath.LocalEvidence{}, LocalEvidence: &cachepath.LocalEvidence{}}
	case "cache.local_disk_writeback_read":
		initial := localWritebackMetrics(0, 0, 0, 0, 0)
		staged := localWritebackMetrics(size, 0, 0, 0, 0)
		first := localWritebackMetrics(size, size, 0, 0, 0)
		fixture := &cacheFixture{stats: [][]byte{initial, staged, staged, staged, first, first, first, localWritebackMetrics(size, 2*size, 0, 0, 0)}}
		return &CaseContext{Client: fixture, Cache: fixture, Checks: ledger, Seed: 11, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cachepath.LocalWriteEvidence{}, BaselineLocalEvidence: &cachepath.LocalEvidence{}, LocalEvidence: &cachepath.LocalEvidence{}}
	case "data.remote_cache_overwrite_visibility":
		shared := &visibilityData{}
		writer := &visibilityClient{data: shared}
		reader := &visibilityClient{data: shared, stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(65636, 3, 0, 0)}}
		return &CaseContext{Client: writer, Reader: reader, Cache: reader, Checks: ledger, Seed: 11, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open", CacheQuietPeriod: time.Millisecond, CacheEvidence: &cachepath.Evidence{}}
	case "data.remote_shared_cache_overwrite_visibility":
		shared := &visibilityData{}
		writer := &visibilityClient{data: shared}
		reader := &visibilityClient{data: shared, stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(65636, 3, 0, 0), cacheMetrics(65636, 3, 0, 0), cacheMetrics(65636, 3, 0, 0), cacheMetrics(131172, 5, 0, 0)}}
		return &CaseContext{Client: writer, Reader: reader, Cache: reader, Checks: ledger, Seed: 11, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open", CacheQuietPeriod: time.Millisecond, BaselineCacheEvidence: &cachepath.Evidence{}, CacheEvidence: &cachepath.Evidence{}}
	default:
		return common
	}
}
