package executor

import (
	"bytes"
	"context"
	"dingofs-test/internal/payload"
	"fmt"
	"reflect"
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
	op, err := s.CreateManifestFiles(ctx, "manifest", 19, 133)
	if err != nil || op.Errno != 0 || op.Bytes != 133*64 {
		t.Fatal(op, err)
	}
	for _, i := range []int{0, 3, 63, 64, 127, 128, 132} {
		name := fmt.Sprintf("manifest/f-%05d", i)
		got, op, err := s.ReadFile(ctx, name)
		var want [64]byte
		payload.Fill(want[:], 19, name, uint64(i+1), 0)
		if err != nil || op.Errno != 0 || !bytes.Equal(got, want[:]) {
			t.Fatal(i, op, err)
		}
	}
	summary, op, err := s.BuildManifest(ctx, "manifest")
	if err != nil || op.Errno != 0 || summary.Files != 133 {
		t.Fatal(summary, op, err)
	}
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestTreeBatchAndStableManifest(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	for _, p := range []string{"dataset", "dataset/level_0001"} {
		if op, err := s.Mkdir(ctx, p); err != nil || op.Errno != 0 {
			t.Fatal(op, err)
		}
	}
	var names []string
	var data []byte
	for i := range TreeBatchSize {
		names = append(names, fmt.Sprintf("dataset/level_0001/f-%04d", i))
		data = append(data, bytes.Repeat([]byte{byte(i)}, treeFileSize)...)
	}
	for _, bad := range [][]string{nil, {"expected.manifest"}, {"dataset/../x"}, {"dataset/z", "dataset/a"}, {"dataset/a", "dataset/a"}, append(append([]string{}, names...), "dataset/z")} {
		if _, err := s.WriteTreeBatch(ctx, bad, make([]byte, len(bad)*treeFileSize)); err == nil {
			t.Fatalf("invalid names accepted: %v", bad)
		}
	}
	if _, err := s.WriteTreeBatch(ctx, names, data[1:]); err == nil {
		t.Fatal("short payload accepted")
	}
	if op, err := s.WriteTreeBatch(ctx, names, data); err != nil || op.Errno != 0 || op.Bytes != int64(len(data)) {
		t.Fatal(op, err)
	}
	for _, i := range []int{0, 7, 9, 88, 127} {
		b, op, err := s.ReadFile(ctx, names[i])
		if err != nil || op.Errno != 0 || !bytes.Equal(b, data[i*treeFileSize:(i+1)*treeFileSize]) {
			t.Fatal(i, op, err)
		}
	}
	a, op, err := s.BuildManifest(ctx, "dataset")
	if err != nil || op.Errno != 0 || a.Files != TreeBatchSize {
		t.Fatal(op, err)
	}
	b, op, err := s.BuildStableManifest(ctx, "dataset")
	if err != nil || op.Errno != 0 || !reflect.DeepEqual(a, b) {
		t.Fatalf("ordered summary differs: %v, %v", op, err)
	}
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestPaginationBatchNamesPayloadAndBounds(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if op, err := s.Mkdir(ctx, "many"); err != nil || op.Errno != 0 {
		t.Fatal(op, err)
	}
	for _, count := range []int{0, 5001} {
		if _, err := s.CreatePaginationFiles(ctx, "many", count); err == nil {
			t.Fatalf("accepted %d", count)
		}
	}
	if op, err := s.CreatePaginationFiles(ctx, "many", 259); err != nil || op.Errno != 0 || op.Bytes != 259 {
		t.Fatal(op, err)
	}
	for _, i := range []int{0, 127, 128, 255, 256, 258} {
		data, op, err := s.ReadFile(ctx, fmt.Sprintf("many/f%05d", i))
		if err != nil || op.Errno != 0 || !bytes.Equal(data, []byte{byte(i)}) {
			t.Fatal(i, data, op, err)
		}
	}
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
}
