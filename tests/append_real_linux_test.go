//go:build realenv

package tests

import (
	"os"
	"testing"
	"time"

	"dingofs-test/internal/drivers/posix"
)

// D21 is opt-in until the target version promises cross-client atomic append.
func TestCrossMountAppend(t *testing.T) {
	if os.Getenv("DINGOFS_APPEND_A") == "" && os.Getenv("DINGOFS_APPEND_B") == "" && os.Getenv("DINGOFS_APPEND_C") == "" {
		t.Skip("set DINGOFS_APPEND_A, DINGOFS_APPEND_B and DINGOFS_APPEND_C for the D21 experiment")
	}
	var mounts [3]string
	var first posix.Identity
	seen := map[string]bool{}
	for i, key := range []string{"DINGOFS_APPEND_A", "DINGOFS_APPEND_B", "DINGOFS_APPEND_C"} {
		mounts[i] = os.Getenv(key)
		id, e := posix.Probe(mounts[i], "")
		if e != nil {
			t.Fatalf("%s: %v", key, e)
		}
		if i == 0 {
			first = id
		}
		if id.FSType != "fuse.dingofs" || id.Source != first.Source || id.Root != first.Root || seen[id.Device] {
			t.Fatalf("%s requires an independent DingoFS mount of the same filesystem", key)
		}
		seen[id.Device] = true
	}
	runAppendProbe(t, mounts, 10*time.Second)
}
