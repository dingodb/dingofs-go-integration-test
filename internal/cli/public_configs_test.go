package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Filter before CopyFS opens files so private credentials never enter test workspaces.
type publicConfigs struct{ fs.FS }

func (p publicConfigs) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(p.FS, name)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(entries, func(e fs.DirEntry) bool {
		return name == "runs" && e.Name() == ".adapted" || (name == "." || name == "environments") && e.Name() == "credentials" || filepath.Ext(e.Name()) == ".password"
	}), nil
}

func copyPublicConfigs(root string) error {
	return os.CopyFS("configs", publicConfigs{os.DirFS(filepath.Join(root, "configs"))})
}

func TestCopyPublicConfigsExcludesCredentials(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "configs/credentials"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "configs/credentials/ssh.yaml"), []byte("not for copying"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "configs", "environments")
	if err := os.MkdirAll(filepath.Join(dir, "credentials", "40-dingofs"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"storage.yaml", "credentials/40-dingofs/private", "other.password"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(t.TempDir())
	if err := copyPublicConfigs(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("configs/credentials"); !os.IsNotExist(err) {
		t.Fatal("copied private controller credentials")
	}
	entries, err := os.ReadDir("configs/environments")
	if err != nil || len(entries) != 1 || entries[0].Name() != "storage.yaml" {
		t.Fatal("unexpected public configuration copy", err)
	}
}
