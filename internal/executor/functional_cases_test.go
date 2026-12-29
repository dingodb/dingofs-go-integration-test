package executor_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// Use the test binary's identity fixture, but real files, independent helper
// processes, wire protocol, compiled workflows and ledger.
func TestFunctionalCases(t *testing.T) {
	for _, tc := range []struct {
		id      string
		clients int
	}{
		{"metadata.cross_client_manifest_10k", 2}, {"data.writer_return", 3},
		{"data.alias_append_after_cut", 3},
		{"data.fdatasync_replace", 3},
		{"data.chunk_cut_regrow", 3},

		{"data.mixed_tail_handoff", 3},
		{"data.sync_rename_close", 3},
		{"data.sparse_double_seam", 3},
		{"data.negative_alias_publish", 3},
		{"data.held_alias_rename", 3},

		{"data.deep_tree_move", 3},
		{"data.mixed_seam_swap", 3},

		{"data.shrink_prefix_race", 3},
		{"data.replace_alias_race", 3},
		{"data.recreate_dual_write", 3},
		{"data.sliding_handoff", 3},

		{"data.truncate_patch_cycles", 3},
		{"data.alias_patch_refresh", 3},

		{"data.replace_linked_pair", 3},
		{"data.rotate_then_patch", 3},
		{"data.same_page_writes", 3},

		{"data.shrink_sparse_patch", 3},
		{"data.seam_handoff", 3},
		{"data.empty_peer_rewrite", 3},
		{"data.linked_name_reuse", 3},

		{cases.SeededTruncateMix, 2},
		{cases.SizeBoundaryTransitions, 2}, {cases.TruncateAppendHandoff, 2}, {cases.ChunkRemoteFirst, 3},
		{cases.HeldReopenFirst, 2}, {cases.FsyncOpenSample, 2}, {posix.CloseHistory, 3},
		{"io.random_write_sequential_read", 1},
		{"io.mmap_msync", 2}, {"io.mmap_truncate", 2},
		{"io.direct_buffered", 2},
		{"io.fallocate_extend", 2},
		{"io.fallocate_keep_size", 2},
		{"io.punch_hole", 2},
		{"io.zero_range", 2},
		{"io.zero_range_keep_size", 2},
		{"io.random_write_peer_read", 2},
		{"io.parallel_files_single", 1},
		{"io.parallel_files_triple", 3},
		{"io.request_sizes_single", 1},
		{"io.request_sizes_triple", 3},
		{"io.large_requests_single", 1},
		{"io.large_requests_triple", 3},
		{"io.random_reopen_hot", 2},
		{"io.random_reopen_cold", 2},
		{"io.random_reopen_quiet", 2},
		{"io.mixed_files_direct", 3},
		{"io.mixed_partitions", 3},
		{"io.rotate_direct", 3},
		{"io.sequential_write_random_read", 1},
		{"io.random_write_random_read", 1},
		{"io.sequential_mixed", 1},
		{"io.random_mixed", 1},
		{"fs.open_offsets_eof", 1}, {"data.rename_held_write", 2},
		{"data.reopen_sample", 2}, {"data.reopen_quiet", 2}, {"meta.publish_peer_changes", 3},
	} {
		t.Run(tc.id, func(t *testing.T) {
			test, ok := cases.Lookup(tc.id)
			if !ok {
				t.Fatal("not registered")
			}
			l, err := check.New(test.Spec)
			if err != nil {
				t.Fatal(err)
			}
			binary, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			mount := t.TempDir()
			var observations []report.VisibilityObservation
			c := &cases.CaseContext{Clients: map[string]cases.Client{}, Checks: l, Seed: 17,
				ConsistencyContract: "final-consistency", ConsistencyWindow: 40 * time.Millisecond, Observations: &observations}
			for i := 1; i <= tc.clients; i++ {
				actor := fmt.Sprintf("client%d", i)
				spec := executor.StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: actor, Mount: mount, OutputDir: t.TempDir(), RequestTimeout: 45 * time.Second, JoinExisting: i > 1}
				if tc.id == cases.TruncateAppendHandoff || tc.id == posix.RandomWritePeerRead || tc.id == cases.HeldReopenFirst || tc.id == cases.FsyncOpenSample || tc.id == posix.CloseHistory || posix.IsSingleClientIO(tc.id) || posix.IsRangeIO(tc.id) || posix.IsRandomReopen(tc.id) || posix.IsTripleIO(tc.id) || cases.IsBasicIO(tc.id) || tc.id == "meta.publish_peer_changes" || tc.id == "fs.open_offsets_eof" {
					spec.MetadataCase = tc.id
				}
				s, e := executor.Start(t.Context(), binary, spec)
				if e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() {
					ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
					defer cancel()
					if e := s.Close(ctx); e != nil {
						t.Error(e)
					}
				})
				c.Clients[actor] = s
				if i == 1 {
					c.Client = s
					c.WriterMetadata = s
				}
				if i == 2 {
					c.Reader = s
					c.ReaderCTO = s
					c.ReaderMetadata = s
				}
			}
			if tc.id == posix.CloseHistory {
				// Match runMultiCase, which supplies capabilities on the role clients.
				c.WriterMetadata, c.ReaderMetadata, c.ReaderCTO = nil, nil, nil
				c.FreshHistoryRead = func(ctx context.Context, role string, phase int) (executor.HistoryRead, error) {
					v, _, err, clean := c.Clients[role].(*executor.Supervisor).ReadHistoryOnEndpoint(ctx, binary, executor.RemoteEndpoint{}, 10*time.Second)
					if clean != nil {
						t.Error(clean)
					}
					return v, err
				}
			}
			if tc.id == cases.ChunkRemoteFirst {
				// Use the real .stats reader. Only the test helper simulates cache increments.
				for name, data := range map[string]string{".fixture-joint-normal": "cold-digest", ".stats": normalStats} {
					if err := os.WriteFile(filepath.Join(mount, name), []byte(data), 0600); err != nil {
						t.Fatal(err)
					}
				}
				c.CacheEvidence = &cachepath.Evidence{}
				c.CacheQuietPeriod = time.Millisecond
			}
			if err := test.Run(t.Context(), c); err != nil {
				t.Fatal(err)
			}
			if got := l.Finish(); got.Status != report.Pass {
				t.Fatalf("ledger %+v", got)
			}
			if tc.id == posix.CloseHistory {
				want := []struct {
					phase  int
					actor  string
					blocks int
				}{
					{2, "client2", 4}, {4, "client2", 2}, {6, "client2", 3}, {9, "client1", 1}, {12, "client1", 2},
					{14, "client2", 2}, {17, "client1", 2}, {19, "client2", 2}, {20, "client3", 2},
				}
				if len(observations) != len(want) {
					t.Fatalf("got %d history observations", len(observations))
				}
				seen := map[int]bool{}
				for i, o := range observations {
					w := want[i]
					if o.Phase != fmt.Sprintf("phase/%02d", w.phase) || o.ActorID != w.actor || o.HelperPID <= 0 || seen[o.HelperPID] || len(o.BlockSHA256) != w.blocks || o.Length != 4096*w.blocks {
						t.Fatalf("wrong history observation: %+v", o)
					}
					seen[o.HelperPID] = true
				}
			}
			if tc.id == "data.reopen_sample" || tc.id == "data.reopen_quiet" {
				first, final := 0, 0
				for _, o := range observations {
					switch o.Phase {
					case "reopen/first":
						first++
						if o.RoundStartedElapsed >= c.ConsistencyWindow {
							t.Fatal("late first open")
						}
					case "reopen/final":
						final++
						if o.RoundStartedElapsed < c.ConsistencyWindow {
							t.Fatal("early final open")
						}
					}
				}
				if final != 1 || tc.id == "data.reopen_sample" && first != 1 || tc.id == "data.reopen_quiet" && first != 0 {
					t.Fatalf("unexpected reads %+v", observations)
				}
			}
		})
	}
}
