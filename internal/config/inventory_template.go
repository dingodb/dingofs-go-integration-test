package config

import (
	"cmp"
	"fmt"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"dingofs-test/internal/cases"
)

type InventoryInit struct {
	Scope                                     InventoryScope
	ID, Mode, Config, Suite                   string
	CacheHost, CacheIP, CachePorts, CacheRoot string
}

type templateRequirements struct {
	attached, managed int
	pools             map[string]int
	borrowed          map[string]bool
	workers           map[string]bool // true when the worker also needs managed clients
	owners            map[string]string
	fixtures          map[string]bool
	needsLocalWriter  bool
}

// Reuse Suite expansion (including imports and group_defaults) before any
// environment has been selected. Serial batches can reuse the same members.
func (r *templateRequirements) readSuite(sel InventorySuite) error {
	path, suite := sel.Config, sel.Suite
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	f, err := os.Open(real)
	if err != nil {
		return err
	}
	defer f.Close()
	var doc document
	raw, err := decodeDocumentAt(f, &doc, real)
	if err != nil {
		return err
	}
	if err = expandGroupResourceDefaults(raw, &doc, real); err != nil {
		return err
	}
	if _, err = doc.resolveProfileSources(real); err != nil {
		return err
	}
	s, ok := doc.Suites[suite]
	if !ok {
		return fmt.Errorf("unknown suite %q in %s", suite, path)
	}
	matched := false
	for _, name := range s.Groups {
		if sel.Profile != "" && doc.setupNames[name].name != sel.Profile {
			continue
		}
		matched = true
		g := doc.Groups[name]
		n := len(g.Clients)
		if sel.Controller == "" {
			for _, id := range g.Cases {
				if c, ok := cases.Lookup(id); ok && slices.Contains(c.Execution.Capabilities, "client.crash") {
					r.needsLocalWriter = true
				}
			}
		}
		if g.Mode == "attached" {
			r.attached = max(r.attached, n)
		} else if n > 0 {
			if doc.ClientPlacement == "same-host" || sel.Controller != "" {
				n = 1
			}
			r.managed = max(r.managed, n)
		}
		for _, req := range g.Resources.Cache {
			switch req.Mode {
			case "isolated":
				if req.Pool == "" || len(req.Members) == 0 {
					return fmt.Errorf("group %s requires a pool and members", name)
				}
				if req.Pool == "joint" {
					req.Pool = jointPool
				}
				r.pools[req.Pool] = max(r.pools[req.Pool], len(req.Members))
				if req.DiskLayout.Fixture {
					r.fixtures[req.Pool] = true
				}
			case "borrowed":
				r.borrowed[req.Binding] = true
			}
		}
		for _, client := range g.Clients {
			if ref := doc.Profiles[client.Profile].CacheGroupRef; ref != nil && *ref != "" {
				if _, explicit := g.Resources.Cache[*ref]; !explicit {
					r.borrowed[*ref] = true
				}
			}
		}
	}
	if !matched {
		return fmt.Errorf("%s/%s: unknown profile %q", path, suite, sel.Profile)
	}
	return nil
}

func (o InventoryInit) requirements(bindings map[string]string) (templateRequirements, error) {
	r := templateRequirements{pools: map[string]int{}, borrowed: map[string]bool{}, workers: map[string]bool{}, owners: map[string]string{}, fixtures: map[string]bool{}}
	if (o.Config == "") != (o.Suite == "") {
		return r, fmt.Errorf("use --config and --suite together")
	}
	selections := o.Scope.Suites
	if o.Config != "" {
		if len(selections) != 0 {
			return r, fmt.Errorf("--config and --run-file are mutually exclusive")
		}
		selections = []InventorySuite{{Config: o.Config, Suite: o.Suite}}
	}
	for _, sel := range selections {
		if err := r.readSuite(sel); err != nil {
			return r, err
		}
	}
	for _, route := range o.Scope.Routes {
		host, res := route.Controller, route.Resources
		if route.Worker != "" {
			host = bindings[route.Worker]
			if host == "" {
				continue
			}
		}
		r.workers[host] = r.workers[host] || len(res.Clients) > 0
		for _, binding := range res.Bindings {
			r.borrowed[binding] = true
		}
		for _, pool := range res.Pools {
			if old := r.owners[pool]; old != "" && old != host {
				return r, fmt.Errorf("pool %s is assigned to different workers", pool)
			}
			r.owners[pool] = host
			r.pools[pool] = max(1, r.pools[pool])
		}
	}
	clients := 0
	for _, needed := range r.workers {
		if needed {
			clients++
		}
	}
	r.managed = max(r.managed, clients)
	if o.Mode != "" || len(selections) == 0 {
		attached := o.Mode == "attached" || o.Mode == "both"
		managed := o.Mode == "managed" || o.Mode == "both"
		if !attached && !managed && o.Mode != "cache" {
			return r, fmt.Errorf("choose --mode attached, managed, both or cache")
		}
		if !attached && r.attached > 0 || !managed && r.managed > 0 {
			return r, fmt.Errorf("suite %s needs %d attached clients and %d managed hosts, omit --mode to infer it", o.Suite, r.attached, r.managed)
		}
		if attached {
			r.attached = max(1, r.attached)
		}
		if managed {
			r.managed = max(1, r.managed)
		}
	}
	requestCache := o.CachePorts != "" || o.CacheHost != "" || o.CacheIP != "" || o.CacheRoot != ""
	if len(r.pools) == 0 && (requestCache || o.Mode == "cache" && len(selections) == 0) {
		r.pools["member-tests"] = 3
		if o.CachePorts != "" {
			r.pools["member-tests"] = len(strings.Split(o.CachePorts, ","))
		}
	}
	return r, nil
}

func (r templateRequirements) ports(value string) (map[string][]string, error) {
	need := 0
	for _, count := range r.pools {
		need += count
	}
	var ports []string
	if value != "" {
		used := map[int]bool{}
		for _, part := range strings.Split(value, ",") {
			p, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil || p < 1024 || p > 65535 || used[p] {
				return nil, fmt.Errorf("--cache-ports requires unique integers in [1024,65535]")
			}
			used[p] = true
			ports = append(ports, strconv.Itoa(p))
		}
		if len(ports) < need || len(r.pools) > 1 && len(ports) != need {
			var details []string
			for _, pool := range r.poolOrder() {
				details = append(details, fmt.Sprintf("%s %d", cmp.Or(purposeOf(pool), pool), r.pools[pool]))
			}
			return nil, fmt.Errorf("--cache-ports 需要 %d 个端口（%s），已提供 %d 个", need, strings.Join(details, "、"), len(ports))
		}
	} else {
		for i := 0; i < need; i++ {
			ports = append(ports, strconv.Itoa(51381+i))
		}
	}
	out := map[string][]string{}
	for _, pool := range r.poolOrder() {
		n := r.pools[pool]
		if len(r.pools) == 1 {
			n = len(ports)
		}
		out[pool], ports = ports[:n], ports[n:]
	}
	return out, nil
}

// Allocate the supplied ports in the same order in which the template
// presents the purposes. Preserve custom pools using the advanced syntax.
func (r templateRequirements) poolOrder() []string {
	names := slices.Sorted(maps.Keys(r.pools))
	slices.SortStableFunc(names, func(a, b string) int {
		rank := func(name string) int {
			if i := slices.Index(cachePurposes, purposeOf(name)); i >= 0 {
				return i
			}
			return len(cachePurposes)
		}
		return rank(a) - rank(b)
	})
	return names
}

func (r templateRequirements) shortPorts() bool {
	for pool := range r.pools {
		if purposeOf(pool) == "" {
			return false
		}
	}
	return r.pools[jointPool] == 0 || r.pools[remoteOnlyPool] == 0
}

func InventoryTemplate(id, mode string) ([]byte, error) {
	return (InventoryInit{ID: id, Mode: mode}).Template()
}

// All addresses in generated templates are placeholders. Never copy access
// credentials or assume that the SSH address is a valid storage listener.
func (o InventoryInit) Template() ([]byte, error) {
	bindings := map[string]string{}
	for _, route := range o.Scope.Routes {
		if route.Worker != "" {
			bindings[route.Worker] = cmp.Or(o.CacheHost, "node1")
		}
	}
	r, err := o.requirements(bindings)
	if err != nil {
		return nil, err
	}
	ports, err := r.ports(o.CachePorts)
	if err != nil {
		return nil, err
	}
	host := o.CacheHost
	for _, pool := range r.poolOrder() {
		if owner := r.owners[pool]; owner != "" {
			if host != "" && host != owner {
				return nil, fmt.Errorf("%s需要使用 Worker %s，请核对 --cache-host 和 Run 路由中的 controller", cachePurposeLabel(cmp.Or(purposeOf(pool), pool)), owner)
			}
			host = owner
		}
	}
	if host == "" && len(r.workers) > 0 {
		host = slices.Sorted(maps.Keys(r.workers))[0]
	}
	host = cmp.Or(host, "node1")
	if _, ok := r.workers[host]; !ok && len(r.fixtures) > 0 {
		r.workers[host] = false
	}
	ip := cmp.Or(o.CacheIP, "192.0.2.10")
	root := cmp.Or(o.CacheRoot, "/var/tmp/dingofs-test/cache")
	if !cacheGroupPattern.MatchString(host) || net.ParseIP(ip) == nil || !cleanConfigPath(root) {
		return nil, fmt.Errorf("invalid cache host name, listener IP or absolute work root")
	}
	var b strings.Builder
	if r.needsLocalWriter {
		b.WriteString("# 此选择需要在 Worker 本地控制写端进程。请使用带本地客户端路由的 Run。\n")
	}
	fmt.Fprintf(&b, `# 替换示例主机、MDS、程序及工作目录，核对专用端口。确保所有控制端使用相同的协调节点及 SSH 账号。
version: 4
environment:
  id: %q
  driver: dingofs
  cleanup_timeout: 5m
  hosts:
`, o.ID)
	var names []string
	for _, name := range slices.Sorted(maps.Keys(r.workers)) {
		if r.workers[name] {
			names = append(names, name)
		}
	}
	if !slices.Contains(names, host) {
		names = append(names, host)
	}
	start := 2
	if number, err := strconv.Atoi(strings.TrimPrefix(host, "node")); err == nil && strings.HasPrefix(host, "node") && number >= 1 && number < 1000000 {
		start = number + 1
	}
	for i := start; len(names) < max(r.attached, r.managed); i++ {
		name := "node" + strconv.Itoa(i)
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(r.workers)) {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for i, name := range names {
		fmt.Fprintf(&b, "    %q: {address: tester@192.0.2.%d}\n", name, 10+i)
	}
	if r.attached > 0 {
		b.WriteString(`  attached:
    expected_mount: {source: "DingoFS:demo-fs", root: /}
    clients:
`)
		for i, name := range names[:r.attached] {
			fmt.Fprintf(&b, "      client%d: {host: %q, mount: /mnt/demo-fs}\n", i+1, name)
		}
	}
	if r.managed > 0 || len(r.pools)+len(r.borrowed) > 0 {
		cli, err := exec.LookPath("dingo")
		if err != nil || !filepath.IsAbs(cli) {
			cli = "/opt/dingofs/bin/dingo"
		}
		fmt.Fprintf(&b, `  integration:
    mds: ["192.0.2.10:6910"]
    dingo_binary: %q
`, cli)
	}
	if r.managed > 0 {
		managedHosts := make([]string, r.managed)
		for i, name := range names[:r.managed] {
			managedHosts[i] = strconv.Quote(name)
		}
		fmt.Fprintf(&b, `    filesystem: {mode: existing, name: demo-fs}
    client:
      hosts: [%s]
      binary: /opt/dingofs/bin/dingo-client
      startup: {launcher: dingo, mode: conf}
      paths:
        work_root: /var/tmp/dingofs-test/clients
      conf: {}
      port_range: [12000, 12030]
`, strings.Join(managedHosts, ", "))
	}
	var cache strings.Builder
	r.writeCache(&cache, ports, o.ID, host, ip, root)
	for line := range strings.Lines(cache.String()) {
		b.WriteString("  " + line)
	}
	if len(bindings) > 0 {
		b.WriteString("  worker_bindings:\n")
		for _, role := range slices.Sorted(maps.Keys(bindings)) {
			fmt.Fprintf(&b, "    %q: %q\n", role, bindings[role])
		}
	}
	if len(r.workers) > 0 {
		b.WriteString("  workers:\n")
		for _, name := range slices.Sorted(maps.Keys(r.workers)) {
			fmt.Fprintf(&b, "    %q:\n      work_root: /var/tmp/dingofs-test/worker\n", name)
		}
	}
	data := []byte(b.String())
	file, _, err := decodeEnvironment(strings.NewReader(b.String()), "template")
	if err != nil {
		return nil, err
	}
	if err = validateInventory(file); err != nil {
		return nil, err
	}
	if o.Config != "" || o.Scope.Version == 2 {
		selections := o.Scope.Suites
		if o.Config != "" {
			selections = []InventorySuite{{Config: o.Config, Suite: o.Suite}}
		}
		for _, sel := range selections {
			if _, err = LoadScopedEnvironment(sel.Config, "", sel.Suite, "template.yaml", nil, data); err != nil {
				return nil, fmt.Errorf("template rejected by %s: %w", sel.Suite, err)
			}
		}
	}
	return data, nil
}

func (r templateRequirements) writeCache(b *strings.Builder, ports map[string][]string, id, host, ip, root string) {
	if len(ports)+len(r.borrowed) > 0 {
		b.WriteString("  remote_cache:\n")
	}
	if len(r.borrowed) == 1 && r.borrowed["shared"] {
		// The reference release matrix includes the shared member count.
		b.WriteString(`    # 已部署的共享缓存，仅借用。替换为真实组名和成员端点。
    borrowed:
      group: demo-group-1
      members: ["192.0.2.20:50020", "192.0.2.21:50020", "192.0.2.22:50020"]
`)
	} else if len(r.borrowed) > 0 {
		keys := slices.Sorted(maps.Keys(r.borrowed))
		b.WriteString("    # 替换为真实借用组名称与成员端点。\n    bindings:\n")
		for i, key := range keys {
			fmt.Fprintf(b, "      %q: demo-group-%d\n", key, i+1)
		}
		b.WriteString("    borrowed_groups:\n")
		for i := range keys {
			fmt.Fprintf(b, "      demo-group-%d: {expected_members: [\"192.0.2.20:%d\"]}\n", i+1, 50020+i)
		}
	}
	if len(ports) > 0 {
		if r.shortPorts() {
			fmt.Fprintf(b, `    # 临时缓存只使用下列测试专用端口和目录。
    binary: /opt/dingofs/bin/dingo-cache
    cluster_id: %q
    isolated:
      startup: {launcher: dingo, mode: conf}
      host: %q
      listen_ip: %q
      paths:
        work_root: %q
      conf: {}
      ports:
`, id, host, ip, root)
			for _, pool := range r.poolOrder() {
				purpose := purposeOf(pool)
				fmt.Fprintf(b, "        %s: [%s]  # %s\n", purpose, strings.Join(ports[pool], ", "), cachePurposeLabel(purpose))
			}
		} else {
			fmt.Fprintf(b, `    binary: /opt/dingofs/bin/dingo-cache
    cluster_id: %q
    isolated_defaults:
      host: %q
      listen_ip: %q
      work_root: %q
    isolated_pools:
`, id, host, ip, root)
			for _, pool := range r.poolOrder() {
				fmt.Fprintf(b, "      %q:\n        group_prefix: %q\n        ports: [%s]\n", pool, cachePrefix(id, pool), strings.Join(ports[pool], ", "))
			}
		}
	}
}
