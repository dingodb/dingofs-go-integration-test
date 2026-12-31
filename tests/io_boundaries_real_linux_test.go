//go:build realenv

package tests

import (
	"os"
	"testing"
	"time"

	"dingofs-test/internal/drivers/posix"
)

func ioMount(t *testing.T, key string) (string, posix.Identity) {
	t.Helper()
	if os.Getenv("DINGOFS_IO_A") == "" && os.Getenv("DINGOFS_IO_B") == "" {
		t.Skip("set DINGOFS_IO_A for single-mount tests and also DINGOFS_IO_B for visibility")
	}
	path := os.Getenv(key)
	id, err := posix.Probe(path, "")
	if err != nil || id.FSType != "fuse.dingofs" {
		t.Fatalf("%s must name an explicit DingoFS mount: %v", key, err)
	}
	return path, id
}

func TestIOWriteResults(t *testing.T) {
	mount, _ := ioMount(t, "DINGOFS_IO_A")
	t.Run("full", func(t *testing.T) { runIOFullWrite(t, mount) })
	t.Run("short", func(t *testing.T) { runIOShortWrite(t, mount, mount, 0) })
}

func TestIOAppendBoundaries(t *testing.T) {
	mount, _ := ioMount(t, "DINGOFS_IO_A")
	runIOAppendBoundaries(t, mount)
}

func TestIOShortWriteVisibility(t *testing.T) {
	a, writer := ioMount(t, "DINGOFS_IO_A")
	b, reader := ioMount(t, "DINGOFS_IO_B")
	if writer.Source != reader.Source || writer.Root != reader.Root || writer.Device == reader.Device {
		t.Fatal("require two independent mounts of the same DingoFS filesystem")
	}
	runIOShortWrite(t, a, b, 10*time.Second)
}
