package cases

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
)

func TestCTOExpiryControlPreservesFirstOpen(t *testing.T) {
	testCase, ok := Lookup("data.close_to_open_overwrite_visibility")
	if !ok {
		t.Fatal("missing overwrite fixture")
	}
	for _, stale := range []int{0, 2, 3} {
		t.Run(fmt.Sprintf("stale-%d", stale), func(t *testing.T) {
			base := localMetadata{localClient{t.TempDir()}}
			writer := &ctoPublishingWriter{localMetadata: base, warmed: map[int]bool{}}
			reader := &ctoWarmedReader{localMetadata: base, writer: writer, stalePhase: stale, seen: map[int][]byte{}, reads: map[int]int{}}
			digest := &serialMatrixReader{localMetadata: base}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			var controls []report.CTOExpiryControl
			c := &CaseContext{Client: writer, Reader: reader, WriterSync: writer, WriterMetadata: writer, ReaderMetadata: reader, ReaderCTO: digest, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", Observations: &observations, CTOExpiryControls: &controls}
			err = testCase.Run(context.Background(), c)
			status := ledger.Finish().Status
			if stale == 0 {
				if err != nil || status != report.Pass || len(controls) != 0 || digest.digests != 0 {
					t.Fatalf("unexpected diagnostics on pass %v %+v", err, controls)
				}
				return
			}
			if err == nil || status != report.Fail || reader.reads[stale] != 1 || len(observations) != stale || len(controls) != 2 || digest.digests != 3 {
				t.Fatalf("err=%v status=%s first reads=%v observations=%d digest reads=%d controls=%+v", err, status, reader.reads, len(observations), digest.digests, controls)
			}
			if controls[0].Published != observations[stale-1].PhaseStartedUnixNano || controls[1].Published <= controls[0].Published {
				t.Fatal("incorrect publication anchors")
			}
			for i, mode := range []string{"same-file", "delayed-only"} {
				r := controls[i]
				if r.Status != report.Pass || r.Mode != mode || r.Phase != fmt.Sprintf("v%d", stale) || r.Version != "current" || r.Digest != r.ExpectedDigest || r.Mtime != r.ExpectedMtime {
					t.Fatalf("control %+v", r)
				}
			}
			if _, err := os.Stat(filepath.Join(base.dir, "cto-expiry-control")); !os.IsNotExist(err) {
				t.Fatal("control file not removed")
			}
		})
	}
}

func TestCTOExpiryControlVersions(t *testing.T) {
	base := localMetadata{localClient{t.TempDir()}}
	c := &CaseContext{ReaderCTO: &serialMatrixReader{localMetadata: base}, ReaderMetadata: base}
	hash := func(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
	for _, v := range []struct {
		data, version string
		status        report.Status
	}{{"old", "previous", report.Fail}, {"mix", "other", report.Fail}, {"new", "current", report.Pass}} {
		ctx := context.Background()
		if _, err := base.WriteFile(ctx, "payload", []byte(v.data)); err != nil {
			t.Fatal(err)
		}
		meta, _, err := base.Stat(ctx, "payload")
		if err != nil {
			t.Fatal(err)
		}
		r := report.CTOExpiryControl{ExpectedMtime: meta.ModTimeUnixNano, ExpectedSize: 3, ExpectedDigest: hash("new"), WindowS: 11}
		if err = c.readExpiredCTO(ctx, "payload", time.Now().Add(-12*time.Second), hash("old"), 3, &r); err != nil || r.Status != v.status || r.Version != v.version || r.Started < 12*time.Second {
			t.Fatalf("err=%v row=%+v", err, r)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.readExpiredCTO(ctx, "payload", time.Now(), "", 0, &report.CTOExpiryControl{WindowS: 11}); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestCTOExpiryControlWindow(t *testing.T) {
	for _, v := range []struct{ inode, dentry, chunk, want int }{{10, 10, 10, 11}, {0, 0, 0, 1}, {17, 7, 9, 17}, {5, 13, 4, 14}, {5, 6, 12, 13}} {
		c := CaseContext{CacheBoundaries: []report.CacheBoundary{
			NewCacheBoundary("client1", InodeTTLFlag, 90, "launch"),
			NewCacheBoundary("client2", InodeTTLFlag, v.inode, "launch"),
			NewCacheBoundary("client2", DentryTTLFlag, v.dentry, "launch"),
			NewCacheBoundary("client2", ChunkTTLFlag, v.chunk, "launch"),
		}}
		if got := c.ctoExpiryWindow(); got != v.want {
			t.Fatalf("%+v got %d", v, got)
		}
	}
}
