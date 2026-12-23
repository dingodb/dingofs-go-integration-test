package config

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"dingofs-test/internal/preparation"
	"go.yaml.in/yaml/v3"
)

// Only public binding data crosses from the deployment tool to the runner.
type deploymentPreset struct {
	Version    int               `yaml:"schema_version"`
	Name       string            `yaml:"name"`
	Nodes      []string          `yaml:"nodes"`
	Access     string            `yaml:"access_user"`
	Services   map[string]string `yaml:"service_hosts"`
	Managed    string            `yaml:"managed_cluster"`
	User       string            `yaml:"deploy_user"`
	Topology   string            `yaml:"topology"`
	MDS        string            `yaml:"mds_addr"`
	Filesystem string            `yaml:"filesystem"`
}

var deploymentName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

func loadDeployment(path, name string) (deploymentPreset, error) {
	var p deploymentPreset
	if !deploymentName.MatchString(name) {
		return p, fmt.Errorf("invalid deployment reference %q", name)
	}
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "managed" {
		dir = filepath.Dir(dir)
	}
	f, err := os.Open(filepath.Join(dir, "..", "deployments", name+".yaml"))
	if err != nil {
		return p, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return p, err
	}
	if len(raw) > 1<<20 {
		return p, fmt.Errorf("deployment exceeds 1 MiB")
	}
	d := yaml.NewDecoder(bytes.NewReader(raw))
	var root yaml.Node
	if err = d.Decode(&root); err != nil {
		return p, err
	}
	if err = inspect(&root); err != nil {
		return p, err
	}
	if err = root.Decode(&p); err != nil {
		return p, err
	}
	if d.Decode(new(yaml.Node)) != io.EOF || p.Version != 1 || p.Name != name || p.Access == "" || p.Filesystem == "" || len(p.Nodes) == 0 {
		return p, fmt.Errorf("invalid deployment %q", name)
	}
	if err = p.binding().Validate(); err != nil {
		return p, err
	}
	services := map[string]bool{}
	for _, node := range p.Nodes {
		host := node
		if p.Services != nil {
			host = p.Services[node]
		}
		if net.ParseIP(node) == nil || net.ParseIP(host) == nil {
			return p, fmt.Errorf("invalid node in deployment %q", name)
		}
		services[host] = false
	}
	for _, addr := range p.binding().Endpoints {
		host, _, err := net.SplitHostPort(addr)
		if _, ok := services[host]; !ok || err != nil || validateCacheMDS([]string{addr}) != nil {
			return p, fmt.Errorf("invalid MDS endpoint in deployment %q", name)
		}
		services[host] = true
	}
	for _, seen := range services {
		if !seen || len(services) != len(p.Nodes) {
			return p, fmt.Errorf("inconsistent service hosts in deployment %q", name)
		}
	}
	return p, nil
}

func (p deploymentPreset) binding() preparation.Deployment {
	return preparation.Deployment{ClusterID: p.Name, Managed: p.Managed, User: p.User, Topology: p.Topology, Endpoints: strings.Split(p.MDS, ",")}
}

// Expand before strict field checking so snapshots, diffs and hashes see the
// same effective inventory as inline v4 configurations.
func expandDeployment(env *yaml.Node, path string) error {
	ref := mappingValue(env, "deployment_ref")
	// Explicit --environment and embedded Run paths must not silently
	// switch to a different registered deployment. Private worker bundles
	// without a same-name preset can still be derived from a public inventory.
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "environments" && filepath.Base(filepath.Dir(dir)) == "configs" {
		name := strings.TrimSuffix(filepath.Base(path), ".yaml")
		if name != ref.Value {
			_, e := os.Stat(filepath.Join(dir, "..", "deployments", name+".yaml"))
			if !os.IsNotExist(e) {
				return fmt.Errorf("environment %s does not match deployment_ref %q", name, ref.Value)
			}
		}
	}
	p, err := loadDeployment(path, ref.Value)
	if err != nil {
		return err
	}
	integration := mappingValue(env, "integration")
	if integration == nil || integration.Kind != yaml.MappingNode {
		return fmt.Errorf("deployment_ref requires integration")
	}
	if mappingValue(env, "id") != nil {
		return fmt.Errorf("deployment_ref conflicts with id")
	}
	for _, key := range []string{"deployment", "mds", "filesystem"} {
		if mappingValue(integration, key) != nil {
			return fmt.Errorf("deployment_ref conflicts with integration.%s", key)
		}
	}
	take := func(m *yaml.Node, k string) *yaml.Node {
		for i := 0; i < len(m.Content); i += 2 {
			if m.Content[i].Value == k {
				v := m.Content[i+1]
				m.Content = append(m.Content[:i], m.Content[i+2:]...)
				return v
			}
		}
		return nil
	}
	put := func(m *yaml.Node, k string, v any) error {
		var n yaml.Node
		if err := n.Encode(v); err != nil {
			return err
		}
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, &n)
		return nil
	}
	take(env, "deployment_ref")
	if err := put(env, "id", p.Name); err != nil {
		return err
	}
	if hosts := mappingValue(env, "hosts"); hosts != nil && hosts.Kind == yaml.MappingNode {
		for i := 1; i < len(hosts.Content); i += 2 {
			h := hosts.Content[i]
			if mappingValue(h, "node") == nil {
				continue
			}
			var index int
			n := take(h, "node")
			if n.ShortTag() != "!!int" || n.Decode(&index) != nil || index < 1 || index > len(p.Nodes) || mappingValue(h, "address") != nil {
				return fmt.Errorf("invalid deployment node for %s", hosts.Content[i-1].Value)
			}
			user := p.Access
			if u := take(h, "user"); u != nil {
				user = u.Value
			}
			if err := put(h, "address", user+"@"+p.Nodes[index-1]); err != nil {
				return err
			}
		}
	}
	b := p.binding()
	entry := 1
	if n := take(integration, "mds_entry"); n != nil && (n.ShortTag() != "!!int" || n.Decode(&entry) != nil || entry < 1 || entry > len(b.Endpoints)) {
		return fmt.Errorf("invalid integration.mds_entry")
	}
	if err := put(integration, "deployment", b); err != nil {
		return err
	}
	if err := put(integration, "mds", []string{b.Endpoints[entry-1]}); err != nil {
		return err
	}
	if err := put(integration, "filesystem", map[string]string{"mode": "existing", "name": p.Filesystem}); err != nil {
		return err
	}
	for _, key := range []string{"remote_cache", "cache"} {
		if c := mappingValue(integration, key); c != nil && c.Kind == yaml.MappingNode {
			if mappingValue(c, "cluster_id") != nil {
				return fmt.Errorf("deployment_ref conflicts with integration.%s.cluster_id", key)
			}
			if err := put(c, "cluster_id", p.Name); err != nil {
				return err
			}
		}
	}
	dev := mappingValue(env, "dev")
	if n := mappingValue(dev, "mds_ref"); n != nil {
		if mappingValue(dev, "mds") != nil {
			return fmt.Errorf("dev.mds_ref conflicts with dev.mds")
		}
		if n.Value != p.Name {
			p, err = loadDeployment(path, n.Value)
			if err != nil {
				return err
			}
		}
		take(dev, "mds_ref")
		return put(dev, "mds", p.binding().Endpoints[0])
	}
	return nil
}
