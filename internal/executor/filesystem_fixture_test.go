package executor_test

import (
	"os"
	"path/filepath"
	"testing"
)

func fixtureDingo(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dingo")
	script := "#!/bin/sh\nif [ \"$1 $2\" = 'fs list' ]; then\n  printf '[{\"fs_name\":\"fixture\"}]'\nelse\n  exit 1\nfi\n"
	if err := os.WriteFile(path, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	return path
}
