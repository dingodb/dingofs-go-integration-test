//go:build linux

package posix

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// OpenView opens an existing mount root as a writable, non-owning operation
// view. Close(true) removes objects created through this view but never removes
// the view root itself.
func OpenView(mount string) (*Root, error) {
	if !filepath.IsAbs(mount) || filepath.Clean(mount) != mount || mount == "/" || strings.ContainsAny(mount, "\x00\r\n") {
		return nil, fmt.Errorf("invalid operation view root")
	}
	root, err := os.OpenRoot(mount)
	if err != nil {
		return nil, err
	}
	run, err := os.OpenRoot(mount)
	if err != nil {
		root.Close()
		return nil, err
	}
	return &Root{root: root, run: run, owned: map[string]os.FileInfo{}, ownedDirs: map[string]os.FileInfo{}, ownedLinks: map[string]os.FileInfo{}, fileMode: 0644, dirMode: 0755}, nil
}
