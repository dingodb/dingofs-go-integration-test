package executor

import (
	"bytes"
	"context"
	"dingofs-test/internal/payload"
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

func TestManifestBatchPayloadAndBounds(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if op, err := s.Mkdir(ctx, "manifest"); err != nil || op.Errno != 0 {
		t.Fatal(op, err)
	}
	for _, count := range []int{0, 10001} {
		if _, err := s.CreateManifestFiles(ctx, "manifest", 1, count); err == nil {
			t.Fatal("unsafe count", count)
		}
	}
	if _, err := s.CreateManifestFiles(ctx, "../root", 1, 1); err == nil {
		t.Fatal("unsafe path")
	}
	op, err := s.CreateManifestFiles(ctx, "manifest", 19, 69)
	if err != nil || op.Errno != 0 || op.Bytes != 69*64 {
		t.Fatal(op, err)
	}
	for _, i := range []int{0, 3, 63, 64, 68} {
		name := fmt.Sprintf("manifest/f-%05d", i)
		got, op, err := s.ReadFile(ctx, name)
		var want [64]byte
		payload.Fill(want[:], 19, name, uint64(i+1), 0)
		if err != nil || op.Errno != 0 || !bytes.Equal(got, want[:]) {
			t.Fatal(i, op, err)
		}
	}
	summary, op, err := s.BuildManifest(ctx, "manifest")
	if err != nil || op.Errno != 0 || summary.Files != 69 {
		t.Fatal(summary, op, err)
	}
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
}
