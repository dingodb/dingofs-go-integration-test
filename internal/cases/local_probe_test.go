package cases

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// Keep an unlinked file alive in the local fixture to prevent immediate
// numerical inode reuse on the host filesystem.
type probeFixture struct {
	*transitionFixture
	fill, gets                  uint64
	t                           *testing.T
	staged, put, get, load, vfs uint64
	cold                        bool
	faultAt                     string
	reads                       int
}

func (f *probeFixture) WriteAtSync(ctx context.Context, path string, offset int64, data []byte) (executor.OpResult, error) {
	if len(data) > 4096 {
		return executor.OpResult{}, os.ErrInvalid
	}
	return f.transitionFixture.WriteAtSync(ctx, path, offset, data)
}
func (f *probeFixture) Remove(ctx context.Context, p string) (executor.OpResult, error) {
	file, e := os.Open(filepath.Join(f.dir, p))
	if e != nil {
		return executor.OpResult{}, e
	}
	f.t.Cleanup(func() { file.Close() })
	return f.localClient.Remove(ctx, p)
}
func (f *probeFixture) RenameReplace(ctx context.Context, p, q string) (executor.OpResult, error) {
	return f.heldLocal.RenameReplace(ctx, p, q)
}
func (f *probeFixture) WriteFile(ctx context.Context, p string, data []byte) (executor.OpResult, error) {
	f.cold = strings.HasSuffix(p, ".dat")
	if f.faultAt == "suffix" && strings.HasSuffix(p, ".yaml") {
		f.cold = true
	}
	if f.cold {
		f.put += uint64(len(data))
	} else {
		f.staged += uint64(len(data))
	}
	return f.localClient.WriteFile(ctx, p, data)
}
func (f *probeFixture) Identity() executor.Identity {
	return executor.Identity{HostID: "local", MountID: 123, Source: "test"}
}
func (f *probeFixture) ReadFileDirect(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	b, r, e := f.localClient.ReadFile(ctx, p)
	n := uint64(len(b))
	f.reads++
	if f.cold {
		f.get += 2 * n
		f.gets += 3
		f.fill += n
		if f.faultAt == "extra-get" {
			f.get += n
		}
		if f.faultAt == "missing-fill" {
			f.fill = 0
		}
		f.cold = false
	} else {
		f.load += n
	}
	f.vfs += n
	if f.faultAt == "noise" && f.reads == 2 {
		f.vfs++
	}
	if f.faultAt == "stale" && f.reads == 3 || f.faultAt == "saved" && f.reads == 21 {
		b[0] ^= 1
	}
	return b, r, e
}
func (f *probeFixture) CacheStats(context.Context) ([]byte, executor.OpResult, error) {
	raw := withObjectMetrics(localStageRemoteMetrics(f.staged, f.fill, 0, 0, 0, f.load, 0, 0), f.get, f.put)
	return withLayeredMeters(raw, f.vfs, f.gets), executor.OpResult{}, nil
}
func localProbeContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	c := transitionContext(t, l, id)
	f := &probeFixture{transitionFixture: c.Client.(*transitionFixture), t: t}
	c.Client, c.Cache = f, f
	c.JointPhases = &[]cachepath.JointPhaseEvidence{}
	c.CacheQuietPeriod = time.Nanosecond
	return c
}
func TestLocalProbeRejectsFalsePass(t *testing.T) {
	for _, fault := range []string{"suffix", "noise", "stale", "saved", "extra-get", "missing-fill"} {
		t.Run(fault, func(t *testing.T) {
			id := "cache.writeback_hot_mutation"
			if fault != "stale" && fault != "saved" {
				id = "cache.writeback_suffix"
			}
			tc, _ := Lookup(id)
			l, _ := check.New(tc.Spec)
			c := localProbeContext(t, l, id)
			c.Client.(*probeFixture).faultAt = fault
			if e := tc.Run(t.Context(), c); e == nil || l.Finish().Status == report.Pass {
				t.Fatal("false pass")
			}
		})
	}
}

type generationReader struct {
	*sizeTransitionReader
	calls, damage int
}

func (f *generationReader) DigestFirstOpen(ctx context.Context, path string) (string, int64, executor.OpResult, error) {
	f.calls++
	d, n, r, e := f.sizeTransitionReader.DigestFirstOpen(ctx, path)
	if f.calls == f.damage {
		d = "wrong"
	}
	return d, n, r, e
}
func generationSampleContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := localProbeContext(t, l, "data.generation_first_open")
	f := c.Client.(*probeFixture)
	f.SyncClient = &stageSyncClient{localClient: f.localClient}
	reader := func() *generationReader {
		return &generationReader{sizeTransitionReader: &sizeTransitionReader{serialMatrixReader: &serialMatrixReader{localMetadata: localMetadata{f.localClient}}}}
	}
	c.Reader = reader()
	c.Clients = map[string]Client{"client1": f, "client2": c.Reader, "client3": reader()}
	c.Observations = &[]report.VisibilityObservation{}
	c.RestartClient = func(context.Context, string) (Client, error) { return reader(), nil }
	return c
}
func TestGenerationSampleEvidence(t *testing.T) {
	for _, damage := range []int{2, 3} {
		tc, _ := Lookup("data.generation_first_open")
		l, _ := check.New(tc.Spec)
		c := generationSampleContext(t, l)
		c.Reader.(*generationReader).damage = damage
		e := tc.Run(t.Context(), c)
		obs := *c.Observations
		if damage == 2 {
			if e != nil || len(obs) != 13 || obs[1].Phase != "g01-first" || len(obs[1].PathMismatches) != 1 || obs[2].RoundStartedElapsed < c.ConsistencyWindow || obs[1].PhaseStartedUnixNano != obs[2].PhaseStartedUnixNano {
				t.Fatalf("lost early mismatch: %v, observations=%d", e, len(obs))
			}
		} else if e == nil || len(obs) != 3 || l.Finish().Status == report.Pass {
			t.Fatal("late damage accepted")
		}
	}
}

func TestGenerationAuditDoesNotLoseFirstRead(t *testing.T) {
	tc, _ := Lookup("data.generation_first_open")
	ledger, _ := check.New(tc.Spec)
	c := generationSampleContext(t, ledger)
	c.Reader.(*generationReader).damage = 2
	if err := tc.Run(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	tc.Execution.ConsistencyWindow = c.ConsistencyWindow
	r := report.CaseResult{WorkloadSeed: c.Seed, PublicationWindow: c.ConsistencyWindow, Observations: *c.Observations}
	if err := VerifyGenerationSamples(tc, r); err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func([]report.VisibilityObservation){
		func(o []report.VisibilityObservation) { o[1].PathMismatches = nil },
		func(o []report.VisibilityObservation) { o[1] = o[2] },
		func(o []report.VisibilityObservation) { o[2].ExpectedInode++ },
		func(o []report.VisibilityObservation) { o[4].Digest = "bad" },
		func(o []report.VisibilityObservation) { o[12].Length++ },
	} {
		corrupt := r
		corrupt.Observations = append([]report.VisibilityObservation{}, r.Observations...)
		edit(corrupt.Observations)
		if VerifyGenerationSamples(tc, corrupt) == nil {
			t.Fatal("accepted damaged generation evidence")
		}
	}
}
