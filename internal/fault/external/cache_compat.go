package external

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const cacheDaemonizeFlag = "--daemonize=true"
const cacheScript = "restart_shrink_expansion_remote_cache.py"
const cacheScriptDigest = "0b384871a8ed2b6e985d966b391173ae2ca906374614d171ab7a19ca5b2c1301"

// Keep the verified recovery command unchanged in the per-call catalog.
func (c *client) cacheCatalog(dir string) error {
	scripts := filepath.Join(c.root, "chaos_scripts")
	raw, err := os.ReadFile(filepath.Join(scripts, cacheScript))
	if err != nil {
		return err
	}
	expected := []byte(`command_parts.append("` + cacheDaemonizeFlag + `")`)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != cacheScriptDigest || bytes.Count(raw, expected) != 1 {
		return fmt.Errorf("unexpected chaos-tool cache script, review daemonize compatibility")
	}
	script := filepath.Join(dir, cacheScript)
	if err = os.WriteFile(script, raw, 0600); err != nil {
		return err
	}
	for _, dep := range []string{"recovery_error.py", "remote_exec.py"} {
		if err = os.Symlink(filepath.Join(scripts, dep), filepath.Join(dir, dep)); err != nil {
			return err
		}
	}
	catalog := filepath.Join(c.root, c.env.Chaos.Catalog)
	data, err := os.ReadFile(filepath.Join(catalog, "dingofs.yaml"))
	if err != nil {
		return err
	}
	entry := []byte("entry: ./chaos_scripts/" + cacheScript)
	if bytes.Count(data, entry) != 2 {
		return fmt.Errorf("unexpected cache catalog bindings")
	}
	data = bytes.ReplaceAll(data, entry, []byte("entry: "+strconv.Quote(script)))
	return os.WriteFile(filepath.Join(dir, "dingofs.yaml"), data, 0600)
}
