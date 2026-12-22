//go:build juicefs_pilot

package pilot

import (
	"bytes"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
)

// Two views of the same temporary tree, using the paths and generations from
// metadata.cross_client_manifest_10k. Neither view supplies the expected bytes.
func TestIndependentManifest(t *testing.T) {
	const a, b = "manifest/f-05432", "manifest/f-05433"
	wantA, wantB := data(a, 5433, 64), data(b, 5434, 64)
	flip := bytes.Clone(wantA)
	flip[0] ^= 1
	for _, tc := range []struct {
		name             string
		first, second    []byte
		offsetA, offsetB int
	}{
		{"clean", wantA, wantB, -1, -1},
		{"bit-flip", flip, wantB, 0, -1},
		{"stale-generation", data(a, 5432, 64), wantB, 0, -1},
		{"swap", wantB, wantA, 0, 0},
		{"short", wantA[:63], wantB, 63, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			w := newWriter(t, dir)
			must(t, w.Mkdir("manifest"))
			write(t, w, a, bytes.Clone(tc.first))
			write(t, w, b, bytes.Clone(tc.second))
			r, err := posix.OpenShared(dir, "pilot", "sample")
			must(t, err)
			defer func() {
				if err := r.Close(false); err != nil {
					t.Error(err)
				}
			}()
			left, err := w.BuildManifest("manifest")
			must(t, err)
			right, err := r.BuildManifest("manifest")
			must(t, err)
			if left.Files != 2 || right.Files != 2 || left.Entries != 2 || right.Entries != 2 ||
				len(left.SHA256) != 64 || left.SHA256 != right.SHA256 {
				t.Fatal("fixture needs two matching manifests")
			}
			for _, view := range []*posix.Root{w, r} {
				i := check.FirstMismatch(wantA, read(t, view, a))
				j := check.FirstMismatch(wantB, read(t, view, b))
				if i != tc.offsetA || j != tc.offsetB {
					t.Fatalf("unexpected mismatch offsets: %d, %d", i, j)
				}
			}
			t.Logf("equal manifests, independent mismatch offsets: %d, %d (-1 = identical)", tc.offsetA, tc.offsetB)
		})
	}
}
