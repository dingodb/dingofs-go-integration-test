package config

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/report"
	"go.yaml.in/yaml/v3"
)

// DevMount is a borrowed DingoFS mount root. An empty worker means the
// controller itself. Remote workers are aliases, never user-supplied SSH URLs.
type DevMount struct {
	Worker string `yaml:"host"`
	Path   string `yaml:"mount"`
}

// NewDevMountTarget projects only the lock, SSH settings and borrowed mounts.
// In particular, a create-mode inventory must never result in a new volume,
// a managed client, a cache reservation or a credential copied to a report.
func NewDevMountTarget(path string, mounts []DevMount) (*DevTarget, error) {
	if len(mounts) < 1 || len(mounts) > 2 {
		return nil, fmt.Errorf("devtest requires one or two existing mounts")
	}
	return devMountTarget(path, mounts)
}

// NewAttachedPair uses the same inventory snapshot for role selection and SSH.
func NewAttachedPair(path string) (*DevTarget, error) {
	return devMountTarget(path, nil)
}

func devMountTarget(path string, mounts []DevMount) (*DevTarget, error) {
	file, _, err := readEnvironment(path)
	if err != nil {
		return nil, err
	}
	if !file.v3() {
		return nil, fmt.Errorf("devtest requires a v3 environment")
	}
	if mounts == nil {
		mounts = file.devPair
	}
	return projectDevMounts(file.Environment, mounts)
}

// NewDirectMountTarget binds SSH aliases to the controller's SSH configuration.
// The site must supply the same lock namespace as its inventory-based jobs.
func NewDirectMountTarget(lock envlock.Spec, source, root string, mounts []DevMount) (*DevTarget, error) {
	if err := lock.Validate(); err != nil {
		return nil, err
	}
	if len(mounts) < 1 || len(mounts) > 2 {
		return nil, fmt.Errorf("expected one or two mounts")
	}
	if root == "" {
		root = "/"
	}
	e := &environmentDocument{
		ID: lock.ID, Driver: "dingofs", Lock: &lock,
		Hosts:   map[string]hostDocument{},
		Clients: &environmentClientsDocument{ExpectedMount: &mountExpectation{Source: source, Root: root}},
	}
	for _, m := range mounts {
		if m.Worker != "" {
			if !ValidMountHost(m.Worker) {
				return nil, fmt.Errorf("invalid SSH alias")
			}
			e.Hosts[m.Worker] = hostDocument{Address: m.Worker}
		}
	}
	return projectDevMounts(e, mounts)
}

var directHost = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$`)

func projectDevMounts(e *environmentDocument, mounts []DevMount) (*DevTarget, error) {
	var err error
	if mounts == nil {
		if e.Clients == nil || len(e.Clients.Attached) != 2 {
			return nil, fmt.Errorf("--attached requires devtest.attached.writer and reader or exactly two environment.attached.clients (client1, client2)")
		}
		for _, role := range []string{"client1", "client2"} {
			c := e.Clients.Attached[role]
			mounts = append(mounts, DevMount{Worker: c.Host, Path: c.Mount})
		}
	}
	d := &DevTarget{ID: e.ID, access: e.Lock}
	if e.Clients != nil && e.Clients.ExpectedMount != nil {
		m := e.Clients.ExpectedMount
		if !mountSourcePattern.MatchString(m.Source) || (m.Root != "/" && !cleanConfigPath(m.Root)) {
			return nil, fmt.Errorf("invalid attached.expected_mount")
		}
		d.expected = m
	}
	hosts := map[string]hostDocument{}
	instances := map[string]map[string]string{}
	for i, m := range mounts {
		if !cleanConfigPath(m.Path) {
			return nil, fmt.Errorf("mount %d must be a clean absolute mount path other than /", i+1)
		}
		if i > 0 {
			d.sameHost = inventoryHost(e.Hosts[mounts[0].Worker].Address) == inventoryHost(e.Hosts[m.Worker].Address)
		}
		if d.sameHost && mounts[0].Path == m.Path {
			return nil, fmt.Errorf("two clients require distinct mount roots")
		}
		entry := map[string]string{"mount": m.Path}
		if m.Worker != "" {
			h, ok := e.Hosts[m.Worker]
			if !ok || h.Address == "" {
				return nil, fmt.Errorf("worker %q is not registered in environment.hosts", m.Worker)
			}
			entry["host"] = m.Worker
			hosts[m.Worker] = hostDocument{
				Address: h.Address, RemoteHelper: h.RemoteHelper, SSHPort: h.SSHPort,
				SSHConnectTimeout: h.SSHConnectTimeout, SSHPasswordFile: h.SSHPasswordFile, SSHPassword: h.SSHPassword,
			}
		}
		instances[fmt.Sprintf("client%d", i+1)] = entry
		d.mounts = append(d.mounts, m)
		if e.Clients != nil {
			for _, a := range e.Clients.Attached {
				if a.Host == m.Worker && a.Mount == m.Path {
					if i == 0 {
						d.writerMount = a
					} else {
						d.readerMount = a
					}
					break
				}
			}
		}
	}
	// The existing instances layout supports local as well as remote mounts.
	// Keep the projection in memory so that all plan/run phases bind the same
	// endpoints without changing the station inventory.
	clients := map[string]any{"instances": instances}
	if e.Lifecycle.CleanupTimeout != "" {
		clients["settings"] = map[string]any{"lifecycle": lifecycleDocument{CleanupTimeout: e.Lifecycle.CleanupTimeout}}
	}
	env := map[string]any{
		"id": e.ID, "driver": e.Driver, "mode": "attached",
		"lock": e.Lock, "hosts": hosts, "clients": clients,
	}
	d.snapshot, err = yaml.Marshal(map[string]any{"version": 1, "environment": env})
	if err != nil {
		return nil, fmt.Errorf("cannot project devtest mounts")
	}
	return d, nil
}

// BorrowedProfile selects the same ordered cases as the corresponding public suite.
func BorrowedProfile(count int, suite string) string {
	if count == 1 {
		return "single-client"
	}
	if suite == "integration" {
		return "cross-client"
	}
	return "dual-client"
}

func (d *DevTarget) Attached() bool { return len(d.mounts) > 0 }

func (d *DevTarget) checkMounts(g *environment.GroupSpec) error {
	if g.Mode != "attached" || g.AllowNonDingoFS || len(g.Clients) != len(d.mounts) ||
		g.FilesystemLifecycle != nil || g.MutableTestFilesystem || len(g.CacheResources) != 0 ||
		g.ClientBinary != "" || len(g.MDS) != 0 || g.DingoBinary != "" {
		return fmt.Errorf("devtest expected only the requested borrowed mounts")
	}
	for i, c := range g.Clients {
		m := d.mounts[i]
		if c.Role != fmt.Sprintf("client%d", i+1) || c.Mount != m.Path || c.HostName != m.Worker ||
			(c.Host == "") != (m.Worker == "") || c.ClientBinary != "" || len(c.PortRange) != 0 {
			return fmt.Errorf("devtest attached binding mismatch for %s/%s", g.ID, c.Role)
		}
	}
	if len(g.Clients) == 2 && slices.ContainsFunc(g.Cases, func(id string) bool { return len(cases.CacheFlags(id)) > 0 }) {
		g.Clients[1].CacheMetricsPort = d.readerMount.CacheMetricsPort
		if d.readerMount.CacheMetricsPort == 0 {
			g.Clients[1].ConfigFile = d.readerMount.ConfigFile
		}
	}
	if len(g.Clients) == 2 && slices.ContainsFunc(g.Cases, func(id string) bool { c, ok := g.LookupCase(id); return ok && c.Definition.Publication != nil }) {
		g.Clients[0].CacheMetricsPort = d.writerMount.CacheMetricsPort
		g.Clients[1].CacheMetricsPort = d.readerMount.CacheMetricsPort
	}
	if d.expected != nil {
		g.ExpectedMountSource, g.ExpectedMountRoot = d.expected.Source, d.expected.Root
	}
	return nil
}

// MountPair describes configured roles. Observed mount identities are recorded separately.
func (d *DevTarget) MountPair() *report.MountPair {
	if d == nil || len(d.mounts) != 2 {
		return nil
	}
	endpoint := func(m DevMount) report.MountEndpoint {
		host := m.Worker
		if host == "" {
			host = "local"
		}
		return report.MountEndpoint{Host: host, Mount: m.Path}
	}
	p := &report.MountPair{SameHost: d.sameHost, Writer: endpoint(d.mounts[0]), Reader: endpoint(d.mounts[1])}
	if d.expected != nil {
		p.ExpectedSource = d.expected.Source
	}
	return p
}

// ValidMountHost excludes SSH options, users and shell syntax.
func ValidMountHost(host string) bool { return directHost.MatchString(host) }

// BorrowedBinding returns the ordered endpoints and a fingerprint of the
// projected inventory. SSH credentials never leave the in-memory snapshot.
func (d *DevTarget) BorrowedBinding() ([]DevMount, string) {
	h := sha256.New()
	h.Write(d.snapshot)
	if d.access != nil {
		fmt.Fprintf(h, "\x00%s", d.access.Location())
	}
	if d.expected != nil {
		fmt.Fprintf(h, "\x00%s\x00%s", d.expected.Source, d.expected.Root)
	}
	return slices.Clone(d.mounts), fmt.Sprintf("%x", h.Sum(nil))
}

// RequireBorrowedSource pins the actual volume of a failed run even when
// the inventory did not declare an expected source.
func (d *DevTarget) RequireBorrowedSource(source, root string) error {
	if d == nil || !d.Attached() || !mountSourcePattern.MatchString(source) || (root != "/" && !cleanConfigPath(root)) {
		return fmt.Errorf("missing or invalid original DingoFS mount identity")
	}
	m := mountExpectation{Source: source, Root: root}
	if d.expected != nil && *d.expected != m {
		return fmt.Errorf("original volume and configured mount expectation differ")
	}
	d.expected = &m
	return nil
}
