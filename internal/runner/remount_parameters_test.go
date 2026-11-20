package runner

import (
	"crypto/sha256"
	"dingofs-test/internal/executor"
	"encoding/hex"
	"testing"
)

func TestReclaimUsesConfiguredFilenameAndExpectedContent(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	expected := []byte("input-derived expected content")
	var spec executor.StartSpec
	setReclaimExpected(&spec, "chosen.bin", expected)
	digest := sha256.Sum256(expected)
	if len(spec.ReclaimFiles) != 1 || spec.ReclaimFiles[0].Name != "chosen.bin" || spec.ReclaimFiles[0].Size != 30 || spec.ReclaimFiles[0].SHA256 != hex.EncodeToString(digest[:]) {
		t.Fatalf("wrong reclaim manifest: %+v", spec.ReclaimFiles)
	}
	if spec.ReclaimSHA256 != "" || spec.ReclaimSize != 0 {
		t.Fatal("mixed legacy and manifest claim")
	}
}
