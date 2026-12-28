package external

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

//go:embed block_eviction.py
var evictionCheck []byte

func (c *client) blockCatalog(dir string) error {
	scripts := filepath.Join(c.root, "chaos_scripts")
	for name, expected := range map[string]string{
		"managed_process.py": "e54af5dfa2edaa0001efd12d8e6451ebe7f99b43bb0055d77fee91cce6d0d5c6",
		"isolated_block.py":  "e4f535e12a5240474b8462f4b9b285f1cbfa46adac450b5afae55dab1db65507",
	} {
		raw, err := os.ReadFile(filepath.Join(scripts, name))
		if err != nil {
			return err
		}
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != expected {
			return fmt.Errorf("unexpected disposable block script %s", name)
		}
		if name == "isolated_block.py" {
			anchor := []byte("    if block.resolve(strict=True)")
			if bytes.Count(raw, anchor) != 1 {
				return fmt.Errorf("unexpected block path guard")
			}
			branch := []byte(`    if action == "recover" and (not os.path.lexists(block) or block.lstat().st_ino != state["inode"]):
        return recover_eviction(root, cache, block, backup, state)
`)
			raw = bytes.Replace(raw, anchor, append(branch, anchor...), 1)
			raw = bytes.Join([][]byte{evictionCheck, raw}, []byte("\n\n"))
		}
		if err = os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			return err
		}
	}
	if err := os.Symlink(filepath.Join(scripts, "remote_exec.py"), filepath.Join(dir, "remote_exec.py")); err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(c.root, c.env.Chaos.Catalog, "dingofs.yaml"))
	if err != nil {
		return err
	}
	entry := []byte("  dingofs_truncate_cache_block:\n    runner: python\n    entry: ")
	old := append(bytes.Clone(entry), []byte("./chaos_scripts/managed_process.py")...)
	if bytes.Count(data, old) != 1 {
		return fmt.Errorf("unexpected block binding")
	}
	data = bytes.Replace(data, old, append(entry, []byte(strconv.Quote(filepath.Join(dir, "managed_process.py")))...), 1)
	return os.WriteFile(filepath.Join(dir, "dingofs.yaml"), data, 0600)
}
