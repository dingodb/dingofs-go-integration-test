//go:build linux

package posix

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenViewMutatesOnlyInsideExistingRootAndDoesNotRemoveRoot(t *testing.T) {
	mount := t.TempDir()
	viewPath := filepath.Join(mount, "scope")
	if err := os.Mkdir(viewPath, 0755); err != nil {
		t.Fatal(err)
	}
	view, err := OpenView(viewPath)
	if err != nil {
		t.Fatal(err)
	}
	f, err := view.OpenFile("from-reader", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("payload")); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if err = view.Close(true); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(viewPath); err != nil {
		t.Fatalf("view root removed: %v", err)
	}
	if _, err = os.Stat(filepath.Join(viewPath, "from-reader")); !os.IsNotExist(err) {
		t.Fatalf("owned view file retained: %v", err)
	}
}
