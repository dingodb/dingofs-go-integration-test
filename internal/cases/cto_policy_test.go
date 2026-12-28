package cases

import (
	"context"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
)

func TestCTOUpdateCheckpoints(t *testing.T) {
	for _, mode := range []string{"ok", "stale", "corrupt-sync"} {
		t.Run(mode, func(t *testing.T) {
			test, _ := Lookup("data.close_to_open_append_visibility")
			ledger, _ := check.New(test.Spec)
			f := &ctoMutationFixture{localMetadata: localMetadata{localClient{t.TempDir()}}, reads: map[int]int{}, seen: map[int][]byte{}, mode: mode}
			var obs []report.VisibilityObservation
			policy := &report.CTOPolicy{Mode: "auto", WindowS: 1, Updates: test.Definition.Publication.Updates}
			err := test.Run(t.Context(), &CaseContext{Client: f, Reader: f, WriterMetadata: f.localMetadata, ReaderMetadata: f, WriterCTOMutation: f, ReaderCTO: f, ReaderBoundary: f, Checks: ledger, Seed: 7, ConsistencyContract: CloseToOpen, CTOPolicy: policy, Observations: &obs})
			n := 3
			if mode == "stale" {
				n = 2
			}
			status := ledger.Finish().Status
			if len(obs) != n || (mode == "ok" && (err != nil || status != report.Pass)) || (mode != "ok" && (err == nil || status != report.Fail)) {
				t.Fatalf("%s, %v, observations=%+v", status, err, obs)
			}
			for i, o := range obs {
				if o.Attempt != 1 || f.reads[i+1] != 1 || (i > 0 && o.RoundStartedElapsed < time.Second) {
					t.Fatalf("incorrect timing or extra read: %+v reads=%v", o, f.reads)
				}
			}
		})
	}
}

func TestCTOUpdateCancellation(t *testing.T) {
	c := &CaseContext{CTOPolicy: &report.CTOPolicy{Mode: "auto", WindowS: 11, Updates: []string{"v2", "v3"}}}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.waitForUpdate(ctx, "v1", time.Now()); err != nil {
		t.Fatal("initial version must bypass the wait", err)
	}
	if err := c.waitForUpdate(ctx, "v2", time.Now()); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestCTOPublicationDefinition(t *testing.T) {
	c, _ := Lookup("data.close_to_open_append_visibility")
	for _, bad := range []*PublicationDefinition{nil, {Updates: []string{"v1", "v2"}, CacheLayers: []string{"inode"}}, {Updates: []string{"v2", "v3"}, CacheLayers: []string{"chunk", "chunk"}}, {Updates: []string{"v2", "v3"}, CacheLayers: []string{"invalid"}}} {
		c.Definition.Publication = bad
		if validateCTOPublication(c.Definition) == nil {
			t.Fatalf("invalid publication accepted %+v", bad)
		}
	}
}
