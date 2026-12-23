package config

import (
	"os"
	"path/filepath"
	"strings"
)

// Only pre-migration names belong here. New targets use their deployment ID
// directly. Preserve case: the historic lower-case 40 alias had a different owner.
var legacyInventories = map[string]string{
	"16-TiKV":               "16-tikv",
	"40-dingofs-DingoStore": "40-dingofs",
	"16-DingoStore":         "16",
	"16-dingofs-DingoStore": "16-dingofs",
	"40-DingoStore":         "40",
	"40-TiKV":               "40-tikv",
	"40-dingofs-TiKV":       "40-dingofs-tikv",
	"79-rocky-DingoStore":   "79-rocky",
	"79-rocky-TiKV":         "79-rocky-tikv",
	"db-dingofs-DingoStore": "db-dingofs",
	"db-dingofs-TiKV":       "db-dingofs-tikv",
}

func InventoryID(name string) string {
	if id, ok := legacyInventories[name]; ok {
		return id
	}
	return name
}

// ResolveInventoryPath only redirects missing, previously published YAML paths.
// Existing snapshots, private inventories and dedicated fault files are untouched.
func ResolveInventoryPath(path string) string {
	stem, ok := strings.CutSuffix(filepath.Base(path), ".yaml")
	id, legacy := legacyInventories[stem]
	if !ok || !legacy {
		return path
	}
	dir := filepath.Dir(path)
	if id != "16-tikv" && id != "40-dingofs" {
		if filepath.Base(dir) != "managed" {
			return path
		}
		dir = filepath.Dir(dir)
	}
	if filepath.Base(dir) != "environments" || filepath.Base(filepath.Dir(dir)) != "configs" {
		return path
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return path
	}
	current := filepath.Join(dir, id+".yaml")
	if st, err := os.Lstat(current); err == nil && st.Mode().IsRegular() {
		return current
	}
	return path
}
