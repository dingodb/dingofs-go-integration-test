package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"dingofs-test/internal/config"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/runner"
)

type developmentFlags struct {
	root          string
	client, cache componentFlags
}

type componentFlags struct {
	binary string
	flags  []string
}

func (d *developmentFlags) bind(f *flag.FlagSet) {
	f.StringVar(&d.root, "work-root", "", "parent of private development directories (default /tmp/dingofs-test/<uid>)")
	for role, c := range map[string]*componentFlags{"client": &d.client, "cache": &d.cache} {
		f.StringVar(&c.binary, role+"-binary", "", "local:PATH or relative build, node:/PATH or absolute node executable")
		f.Func(role+"-flag", "temporary KEY=VALUE for managed "+role+" processes (repeatable)", func(v string) error { c.flags = append(c.flags, v); return nil })
	}
}

func developmentOption(key string) bool {
	return oneOf(key, "work-root", "client-binary", "cache-binary", "client-flag", "cache-flag")
}

func cleanNodePath(path string) bool {
	return filepath.IsAbs(path) && path != "/" && filepath.Clean(path) == path && !strings.ContainsAny(path, "\r\n\x00")
}

func (c componentFlags) resolve(role, root string, out *config.Component) error {
	for _, a := range c.flags {
		if err := out.Flags.AddLiteral(role, a); err != nil {
			return err
		}
	}
	if c.binary == "" {
		return nil
	}
	path, local := strings.CutPrefix(c.binary, "local:")
	if !local {
		node, explicit := strings.CutPrefix(path, "node:")
		if explicit || filepath.IsAbs(path) {
			if !cleanNodePath(node) {
				return fmt.Errorf("--%s-binary requires a clean absolute node path", role)
			}
			out.Binary = node
			return nil
		}
	}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return fmt.Errorf("--%s-binary: missing or non-regular local build %q", role, path)
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	digest, err := executor.HashBuild(file)
	if err != nil {
		return fmt.Errorf("--%s-binary: %w", role, err)
	}
	out.Binary, err = executor.BuildPath(root, digest, role)
	out.SHA256 = digest
	out.LocalPath = path
	return err
}

func (d developmentFlags) resolve(o *runner.Options) error {
	root := d.root
	if root == "" {
		root = filepath.Join("/tmp", "dingofs-test", strconv.Itoa(os.Getuid()))
	}
	if !cleanNodePath(root) {
		return fmt.Errorf("--work-root requires a clean absolute parent other than /")
	}
	if o.ExecutionID == "" {
		o.ExecutionID = runner.ID()
	}
	dev := &config.Development{Root: filepath.Join(root, o.ExecutionID)}
	if err := d.client.resolve("client", dev.Root, &dev.Client); err != nil {
		return err
	}
	if err := d.cache.resolve("cache", dev.Root, &dev.Cache); err != nil {
		return err
	}
	o.Development = dev
	// Keep untrusted flag values out of archived command lines, including
	// --role-flag=KEY=VALUE and separate argument forms.
	args := append([]string(nil), o.CommandArgs...)
	for i := 0; i < len(args); i++ {
		key, _, joined := strings.Cut(strings.TrimLeft(args[i], "-"), "=")
		if key == "cache-flag" || key == "client-flag" {
			if joined {
				args[i] = "--" + key + "=[REDACTED]"
			} else if i+1 < len(args) {
				i++
				args[i] = "[REDACTED]"
			}
		}
	}
	o.CommandArgs = args
	return nil
}

// Only publish after every selection has passed offline planning. A borrowed
// group never supplies a target, even if the inventory has an unused pool.
func prepareDevelopment(ctx context.Context, d *config.Development, targets []runner.DevelopmentTarget, run bool, log io.Writer) error {
	if d == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, t := range targets {
		seen[t.Component] = true
	}
	if d.Cache.Requested() && !seen["cache"] {
		return fmt.Errorf("no isolated cache target selected for --cache-binary/--cache-flag; borrowed caches are unchanged")
	}
	if d.Client.Requested() && !seen["client"] {
		return fmt.Errorf("no managed client selected for --client-binary/--client-flag")
	}
	fmt.Fprintf(log, "本次选测工作目录 %s\n", d.Root)
	if d.Cache.Requested() {
		fmt.Fprintln(log, "缓存覆盖仅应用于独立缓存节点，共享缓存场景不验证本次覆盖")
	}
	type key struct {
		role     string
		endpoint executor.RemoteEndpoint
	}
	published := map[key]bool{}
	shown := map[[3]string]bool{}
	for _, t := range targets {
		k := key{t.Component, t.Endpoint}
		display := [3]string{t.Host, t.Role, t.Root}
		if !shown[display] {
			shown[display] = true
			fmt.Fprintf(log, "%s %s/%s binary=%s work_root=%s overrides=%v\n", t.Component, t.Host, t.Role, t.Binary, t.Root, t.Flags)
		}
		if !run || t.SHA256 == "" || published[k] {
			continue
		}
		published[k] = true
		c := d.Client
		if t.Component == "cache" {
			c = d.Cache
		}
		file, err := os.Open(c.LocalPath)
		if err != nil {
			return err
		}
		_, err = executor.PublishBuild(ctx, t.Endpoint, file, t.Binary, t.SHA256, t.Component)
		file.Close()
		if err != nil {
			return fmt.Errorf("%s %s build publication: %w", t.Component, t.Host, err)
		}
	}
	return nil
}
