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

// ReweightMember checks member ID, IP and port. The JoinCacheGroup lock
// protects identity, so pin its value throughout the operation and recovery.
func (c *client) weightCatalog(dir string) error {
	const file = "fixed_cache_weight.py"
	scripts := filepath.Join(c.root, "chaos_scripts")
	raw, err := os.ReadFile(filepath.Join(scripts, file))
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "9a8c6a9efb6f6c016a6b9696b9dce73bd64fd60b5113359d9303573d1925d024" {
		return fmt.Errorf("unverified fixed weight script")
	}
	for _, change := range [][2]string{
		{`m["group_name"]`, `m.get("group_name")`},
		{`or member.get("locked") or sum`, `or sum`},
		{`value = member["weight"]`, `locked = member.get("locked", False)
    if not isinstance(locked, bool):
        raise ValueError("invalid member lock")
    value = member.get("weight", 0)`},
		{"return int(value)", "return int(value), locked"},
		{"    current = observe(p)\n    if action", `    current, locked = observe(p)
    identity["locked"] = locked
    if action`},
		{"            current = observe(p)", `            current, observed_lock = observe(p)
            if observed_lock != locked:
                raise RuntimeError("member lock changed")`},
	} {
		if bytes.Count(raw, []byte(change[0])) != 1 {
			return fmt.Errorf("unexpected weight script binding")
		}
		raw = bytes.Replace(raw, []byte(change[0]), []byte(change[1]), 1)
	}
	script := filepath.Join(dir, file)
	if err = os.WriteFile(script, raw, 0600); err != nil {
		return err
	}
	if err = os.Symlink(filepath.Join(scripts, "remote_exec.py"), filepath.Join(dir, "remote_exec.py")); err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(c.root, c.env.Chaos.Catalog, "dingofs.yaml"))
	if err != nil {
		return err
	}
	entry := []byte("entry: ./chaos_scripts/" + file)
	if bytes.Count(data, entry) != 1 {
		return fmt.Errorf("unexpected weight catalog binding")
	}
	data = bytes.Replace(data, entry, []byte("entry: "+strconv.Quote(script)), 1)
	return os.WriteFile(filepath.Join(dir, "dingofs.yaml"), data, 0600)
}
