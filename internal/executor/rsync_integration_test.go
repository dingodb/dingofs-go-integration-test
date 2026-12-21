package executor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRsyncIncrementalHelper(t *testing.T) {
	testRsyncHelper(t, "initial", "incremental")
}

func TestRsyncDatasetHelper(t *testing.T) {
	testRsyncHelper(t, "dataset")
}

func TestTarBackupRestoreHelper(t *testing.T) {
	testRsyncHelper(t, "archive")
}

func testRsyncHelper(t *testing.T, phases ...string) {
	t.Helper()
	command := "rsync"
	if phases[0] == "archive" {
		command = "tar"
	}
	for _, command := range []string{command, "python3"} {
		if _, err := exec.LookPath(command); err != nil {
			t.Skipf("%s required", command)
		}
	}

	timeout := time.Second
	if phases[0] == "dataset" {
		// Each helper request builds and checks 1,024 files on real storage.
		timeout = 10 * time.Second
	}
	supervisor, mount := startTestHelperWithTimeout(t, timeout)
	ctx := context.Background()
	for _, phase := range phases {
		for _, action := range []string{"write", "read"} {
			difference, result, err := supervisor.RsyncIncremental(ctx, action, phase)
			if err != nil || result.Errno != 0 || difference != "" {
				t.Fatalf("%s %s: %q %+v %v", phase, action, difference, result, err)
			}
		}
	}
	if err := supervisor.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err := filepath.WalkDir(mount, func(path string, entry os.DirEntry, err error) error {
		if err == nil && entry.Name() == "rsync-tree" {
			t.Errorf("rsync tree remains at %s", path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
