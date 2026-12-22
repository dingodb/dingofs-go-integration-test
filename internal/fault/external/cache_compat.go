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
const cacheScriptDigest = "13b4b71f9abcdad89f610d54fa8dd0eb9a39c9a9fc10032e9f8174bfb9e2cb6e"

// The pinned tool passes --daemonize and true as two tokens. The env79
// cache CLI interprets true as an unexpected positional argument. Adapt
// only that flag in a private per-call catalog. Injection can itself invoke
// recovery, so the same catalog must be used before the first side effect.
func (c *client) cacheCatalog(dir string) error {
	scripts := filepath.Join(c.root, "chaos_scripts")
	raw, err := os.ReadFile(filepath.Join(scripts, cacheScript))
	if err != nil {
		return err
	}
	old := []byte(`command_parts.extend(["--daemonize", "true"])`)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != cacheScriptDigest || bytes.Count(raw, old) != 1 {
		return fmt.Errorf("unexpected chaos-tool cache script, review daemonize compatibility")
	}
	patched := bytes.Replace(raw, old, []byte(`command_parts.append("`+cacheDaemonizeFlag+`")`), 1)
	script := filepath.Join(dir, cacheScript)
	if err = os.WriteFile(script, patched, 0600); err != nil {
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
