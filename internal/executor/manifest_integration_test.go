package executor

import (
	"context"
	"fmt"
	"testing"
)

func TestBuildManifestUsesBoundedSupervisedResponse(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if result, err := s.Mkdir(ctx, "tree"); err != nil || result.Errno != 0 {
		t.Fatalf("mkdir: %+v %v", result, err)
	}
	for i := 0; i < 40; i++ {
		name := fmt.Sprintf("tree/f-%02d", i)
		if result, err := s.WriteFile(ctx, name, []byte{byte(i)}); err != nil || result.Errno != 0 {
			t.Fatalf("write %s: %+v %v", name, result, err)
		}
	}
	summary, result, err := s.BuildManifest(ctx, "tree")
	if err != nil || result.Errno != 0 {
		t.Fatalf("manifest: %+v %+v %v", summary, result, err)
	}
	if summary.Entries != 40 || summary.Files != 40 || summary.Directories != 0 || len(summary.SHA256) != 64 || len(summary.Samples) != 32 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if summary.Samples[0].Path != "f-00" || summary.Samples[31].Path != "f-31" {
		t.Fatalf("samples not stable: %+v", summary.Samples)
	}
}

func TestBuildManifestRejectsUnsafeRoot(t *testing.T) {
	s, _ := startTestHelper(t)
	if _, _, err := s.BuildManifest(context.Background(), "../escape"); err == nil {
		t.Fatal("unsafe manifest path accepted")
	}
}
