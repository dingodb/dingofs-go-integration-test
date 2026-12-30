package cases

import (
	"context"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func TestCaseContractBoundaries(t *testing.T) {
	for _, tc := range []struct {
		id, phase string
		rule      string
		seconds   int
	}{
		{"data.close_to_open_append_visibility", "v2", CloseToOpen, 0},
		{"meta.rename_overwrite_atomicity", "final", Atomicity, 6},
		{"data.rename_open_fd_persistence", "rename", FileHandle, 0},
		{"data.truncate_open_fd_visibility", "truncate", CacheExpiry, 0},
		{"metadata.ctime_cross_client", "created", CacheExpiry, 0},
		{"meta.remote_metadata_matrix", "overwritten", CacheExpiry, 0},
		{"meta.remote_metadata_matrix", "renamed", CacheExpiry, 6},
		{"metadata.unlink_recreate_identity", "unlink", CacheExpiry, 6},
		{"meta.negative_dentry_create_publish", "created", FinalConsistency, 30},
	} {
		c, ok := Lookup(tc.id)
		if !ok || c.Execution.Contract() != tc.rule {
			t.Errorf("%s: %v", tc.id, c.Execution)
			continue
		}
		ctx := CaseContext{caseID: tc.id, rule: tc.rule, ConsistencyWindow: 30 * time.Second, CacheBoundaries: []report.CacheBoundary{
			NewCacheBoundary("client2", InodeTTLFlag, 0, "test"), NewCacheBoundary("client2", DentryTTLFlag, 5, "test"),
		}}
		if w, err := ctx.observationWindow(tc.phase); err != nil || w != time.Duration(tc.seconds)*time.Second {
			t.Errorf("%s/%s: %v %v", tc.id, tc.phase, w, err)
		}
	}
	c := CaseContext{CacheBoundaries: []report.CacheBoundary{NewCacheBoundary("client2", ChunkTTLFlag, 0, "config"), NewCacheBoundary("client3", ChunkTTLFlag, 30, "config")}}
	if c.cacheWindow("client2", ChunkTTLFlag) != time.Second || c.cacheWindow("client3", ChunkTTLFlag) != 31*time.Second {
		t.Fatal("hot and cold reader TTLs were not kept separate")
	}
}

func TestCaseLocalConsistencyWindow(t *testing.T) {
	for _, tc := range []struct {
		id, window string
		want       time.Duration
	}{
		{"data.overwrite_visibility", "5s", 5 * time.Second},
		{"data.overwrite_visibility", "0s", 0},
		{"data.overwrite_visibility", "61s", 0},
		{"data.disjoint_pwrite", "1s", 0},
		{"data.close_to_open_append_visibility", "30s", 0},
		{"fs.smoke", "1s", 0},
	} {
		original, _ := Lookup(tc.id)
		raw, err := definitionFiles.ReadFile(original.Definition.SourcePath)
		if err != nil {
			t.Fatal(err)
		}
		src := "consistency_window: " + tc.window + "\n" + strings.Replace(string(raw), "id: "+tc.id, "id: data.copy", 1)
		c, err := CompileDefinition("copy.yaml", []byte(src))
		if tc.want == 0 {
			if err == nil || !strings.Contains(err.Error(), "consistency_window") {
				t.Errorf("%s %s: %v", tc.id, tc.window, err)
			}
		} else if err != nil || c.PublicationWindow() != tc.want || original.PublicationWindow() != 10*time.Second {
			t.Errorf("%s %s: %v %v", tc.id, tc.window, c.PublicationWindow(), err)
		}
	}
}

func TestContractsImmediateWithLongLegacyWindow(t *testing.T) {
	for _, id := range []string{"data.rename_open_fd_persistence", "data.disjoint_pwrite", "metadata.ctime_cross_client", "data.close_to_open_visibility"} {
		t.Run(id, func(t *testing.T) {
			s, _ := Lookup(id)
			ledger, _ := check.New(s.Spec)
			c := successfulCaseContext(t, id, ledger)
			c.ConsistencyContract = s.Execution.Contract()
			c.ConsistencyWindow = 30 * time.Second
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			if err := s.Run(ctx, c); err != nil || ledger.Finish().Status != report.Pass {
				t.Fatalf("unexpected wait or check failure: %v", err)
			}
		})
	}
}

type truncateTTLReader struct {
	*heldLocal
	staleSize    bool
	reads, stats int
	firstRead    time.Time
}

func (h *truncateTTLReader) ReadHeldAt(ctx context.Context, off int64, size int) ([]byte, executor.OpResult, error) {
	if h.reads == 0 {
		h.firstRead = time.Now()
	}
	h.reads++
	return h.heldLocal.ReadHeldAt(ctx, off, size)
}

func (h *truncateTTLReader) StatHeld(ctx context.Context) (executor.FileMetadata, executor.OpResult, error) {
	h.stats++
	m, r, err := h.heldLocal.StatHeld(ctx)
	if h.staleSize {
		m.Size = 8
	}
	return m, r, err
}

func TestTruncateHeldInodeTTL(t *testing.T) {
	const id = "data.truncate_open_fd_visibility"
	test, _ := Lookup(id)
	if flags := CacheFlags(id); len(flags) != 1 || flags[0] != InodeTTLFlag {
		t.Fatal(flags)
	}
	for _, tc := range []struct {
		name     string
		ttl      int
		badCheck string
	}{
		{"reader TTL", 1, ""},
		{"immediate", 0, ""},
		{"stale content", 0, "truncated-content"},
		{"stale size", 0, "truncated-size"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, _ := check.New(test.Spec)
			c := successfulCaseContext(t, id, l)
			h := &truncateTTLReader{heldLocal: c.Reader.(*heldLocal), staleSize: tc.badCheck == "truncated-size"}
			h.snapshotReads = tc.badCheck == "truncated-content"
			c.Reader = h
			c.CacheBoundaries = []report.CacheBoundary{NewCacheBoundary("client1", InodeTTLFlag, 20, "test"), NewCacheBoundary("client2", DentryTTLFlag, 20, "test"), NewCacheBoundary("client2", InodeTTLFlag, tc.ttl, "test")}
			var obs []report.VisibilityObservation
			c.Observations = &obs
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			err := test.Run(ctx, c)
			status := l.Finish().Status
			if tc.badCheck == "" {
				if err != nil || status != report.Pass {
					t.Fatalf("run failed: %v %s", err, status)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.badCheck) || status != report.Fail {
				t.Fatalf("missing failure for %s: %v %s", tc.badCheck, err, status)
			}
			if len(obs) != 1 || obs[0].Phase != "truncate/final-boundary" || h.reads != 1 || h.stats != 1 ||
				h.firstRead.Before(time.Unix(0, obs[0].PhaseStartedUnixNano).Add(time.Duration(tc.ttl)*time.Second)) {
				t.Fatalf("unexpected observation: %+v reads=%d stats=%d first=%v", obs, h.reads, h.stats, h.firstRead)
			}
		})
	}
}

func TestCrossClientTerminalWindows(t *testing.T) {
	for _, tc := range []struct {
		id, phase string
		seconds   int
	}{
		{"data.shrink_read_race", "final", 4},
		{"data.writeback_rename_held_fd", "new", 7},
		{"meta.rename_overwrite_strict", "final", 0},
		{"meta.rename_overwrite_atomicity", "final", 7},
		{"meta.remote_cache_rename_overwrite_atomicity", "final", 7},
		{"meta.unlink_open_race", "unlink", 7},
		{"meta.parallel_create_unlink", "published", 9},
		{"meta.parallel_rename", "published", 9},
		{"meta.rename_unlink_race", "final", 9},
		{"meta.rmdir_create_race", "final", 9},
		{"meta.remote_metadata_matrix", "overwritten", 4},
		{"meta.remote_metadata_matrix", "truncated", 4},
		{"meta.remote_metadata_matrix", "renamed", 7},
	} {
		t.Run(tc.id+"/"+tc.phase, func(t *testing.T) {
			c := CaseContext{caseID: tc.id, rule: CaseContract(tc.id), ConsistencyWindow: 30 * time.Second}
			for role, dentry := range map[string]int{"client1": 8, "client2": 6, "client3": 30} {
				for _, flag := range ObserverFlags(tc.id, role) {
					ttl := map[string]int{FuseEntryFlag: 4, FuseAttrFlag: 2, InodeTTLFlag: 0, DentryTTLFlag: dentry}[flag]
					c.CacheBoundaries = append(c.CacheBoundaries, NewCacheBoundary(role, flag, ttl, "launch"))
				}
			}
			for phase, seconds := range map[string]int{tc.phase: tc.seconds, "baseline": 0, "race": 0, "initial": 0, "old": 0} {
				if d, err := c.observationWindow(phase); err != nil || d != time.Duration(seconds)*time.Second {
					t.Errorf("%s window=%s want=%ds err=%v", phase, d, seconds, err)
				}
			}
		})
	}
}

func TestMetadataIsolationZeroInodeAndFuse(t *testing.T) {
	c := CaseContext{caseID: "meta.remote_metadata_matrix", rule: CacheExpiry}
	for _, flag := range ObserverFlags(c.caseID, "client2") {
		c.CacheBoundaries = append(c.CacheBoundaries, NewCacheBoundary("client2", flag, 0, "launch"))
	}
	for phase, want := range map[string]time.Duration{"overwritten": 0, "truncated": 0, "renamed": time.Second} {
		if got, err := c.observationWindow(phase); err != nil || got != want {
			t.Fatalf("%s got %v %v", phase, got, err)
		}
	}
}

func TestWritebackRejectsStaleFirstOpenAfterExpiry(t *testing.T) {
	tc, _ := Lookup("data.writeback_rename_held_fd")
	l, _ := check.New(tc.Spec)
	c := successfulCaseContext(t, tc.ID, l)
	r := &staleNthReader{serialMatrixReader: c.Reader.(*serialMatrixReader), nth: 2}
	c.Reader = r
	c.Clients["client2"] = r
	var observations []report.VisibilityObservation
	c.Observations = &observations
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	err := tc.Run(ctx, c)
	if err == nil || !strings.Contains(err.Error(), "new-first-open") || r.calls != 2 || l.Finish().Status != report.Fail {
		t.Fatalf("incorrect first-open result: %v, calls=%d", err, r.calls)
	}
	if len(observations) != 3 || observations[1].Phase != "new/final-boundary" || observations[1].RoundStartedElapsed < time.Second || observations[2].Phase != "new" {
		t.Fatalf("bad evidence: %+v", observations)
	}
}

type badPublishedSize struct{ normalWriterLocal }

func (w badPublishedSize) Stat(ctx context.Context, path string) (executor.FileMetadata, executor.OpResult, error) {
	m, r, err := w.normalWriterLocal.Stat(ctx, path)
	m.Size++
	return m, r, err
}

func TestMetadataMatrixRejectsWrongWriterBeforeWaiting(t *testing.T) {
	tc, _ := Lookup("meta.remote_metadata_matrix")
	l, _ := check.New(tc.Spec)
	c := successfulCaseContext(t, tc.ID, l)
	c.Client = badPublishedSize{c.Client.(normalWriterLocal)}
	c.Clients["client1"] = c.Client
	c.CacheBoundaries = []report.CacheBoundary{NewCacheBoundary("client2", InodeTTLFlag, 30, "launch")}
	var obs []report.VisibilityObservation
	c.Observations = &obs
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	err := tc.Run(ctx, c)
	if err == nil || !strings.Contains(err.Error(), "created-stat") || l.Finish().Status != report.Fail || len(obs) != 0 {
		t.Fatalf("writer mismatch must fail before the remote window: %v %+v", err, obs)
	}
}
