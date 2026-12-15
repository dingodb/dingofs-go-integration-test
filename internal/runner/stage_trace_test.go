package runner

import (
	"testing"

	"dingofs-test/internal/drivers/dingofs"
)

func TestStageDrainRequiresFreshUpload(t *testing.T) {
	before := []string{"old"}
	for _, s := range []*dingofs.StageFiles{nil, {}, {Uploaded: before}, {Pending: []string{"pending"}, Uploaded: []string{"fresh"}}} {
		if confirmedStageUpload(before, s) {
			t.Fatalf("insufficient evidence accepted: %+v", s)
		}
	}
	if !confirmedStageUpload(before, &dingofs.StageFiles{Uploaded: []string{"old", "fresh"}}) {
		t.Fatal("upload delta not recognized")
	}
}
