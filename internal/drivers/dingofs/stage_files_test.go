package dingofs

import (
	"context"
	"dingofs-test/internal/environment"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestStageFilesTracksFinalBlocksAndSameWriterSuccessfulUploads(t *testing.T) {
	dir := t.TempDir()
	r := environment.Resource{ID: "session-client1", Owned: true, Role: "client1", PID: 123, Path: filepath.Join(dir, "mount"), CacheDir: filepath.Join(dir, "cache")}
	s, err := inspectWriterStage(context.Background(), r)
	if err == nil || s != nil {
		t.Fatal("missing stage path misreported as empty")
	}
	key := "blocks/0/1/1000_0_16"
	stage := filepath.Join(r.CacheDir, "uuid", "stage", "42", key)
	logdir := filepath.Join(dir, "log")
	for _, path := range []string{filepath.Dir(stage), logdir} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{stage, stage + ".123.tmp"} {
		if err := os.WriteFile(path, []byte("0123456789abcdef"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	lines := "async_put_block (fs/" + key + ", 16) : OK <0.1>\nasync_put_block (fs/blocks/0/1/1001_0_16, 16) : failed <0.1>\n"
	for name, data := range map[string]string{"block_access_123_date.log": lines, "block_access_321_date.log": "async_put_block (fs/blocks/0/1/1002_0_16, 16) : OK <0.1>\n"} {
		if err := os.WriteFile(filepath.Join(logdir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s, err = inspectWriterStage(context.Background(), r)
	if err != nil || !slices.Equal(s.Pending, []string{key}) || !slices.Equal(s.Uploaded, []string{key}) {
		t.Fatalf("snapshot=%+v err=%v", s, err)
	}
}
