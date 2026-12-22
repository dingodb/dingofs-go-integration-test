package preparation

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// Deployment is data only. Never load executable paths from a suite or v4 YAML.
type Deployment struct {
	ClusterID string   `yaml:"cluster_id" json:"cluster_id"`
	Managed   string   `yaml:"managed_cluster" json:"managed_cluster"`
	User      string   `yaml:"deploy_user" json:"deploy_user"`
	Topology  string   `yaml:"topology" json:"topology"`
	Endpoints []string `yaml:"endpoints" json:"endpoints"`
}

func (d Deployment) Validate() error {
	if d.ClusterID == "" || d.Managed == "" || d.User == "" || !filepath.IsAbs(d.Topology) || filepath.Clean(d.Topology) != d.Topology || len(d.Endpoints) == 0 {
		return fmt.Errorf("deployment requires cluster_id, managed_cluster, deploy_user, absolute topology and endpoints")
	}
	for i, h := range d.Endpoints {
		if h == "" || slices.Contains(d.Endpoints[:i], h) {
			return fmt.Errorf("invalid or duplicate deployment endpoint")
		}
	}
	return nil
}

// ServerBinding is compared with the independently maintained controller inventory.
type ServerBinding struct {
	Deployment
	Environment string `json:"environment_id"`
	Filesystem  string `json:"filesystem"`
}

// ServerSpec reads only the controller-supplied inventory. The Python adapter
// independently validates the command list and checks the digest before use.
func ServerSpec(path string, binding ServerBinding, upgrade bool) (*Spec, error) {
	if err := binding.Validate(); err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) || binding.Environment == "" || binding.Filesystem == "" {
		return nil, fmt.Errorf("server preparation requires an absolute inventory, environment and existing volume")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil {
		return nil, err
	}
	var inv struct {
		Version    int           `json:"version"`
		ClusterID  string        `json:"cluster_id"`
		Binding    ServerBinding `json:"binding"`
		Adapter    string        `json:"adapter"`
		Components []struct {
			Spec Component `json:"spec"`
		} `json:"components"`
		Steps []json.RawMessage `json:"upgrade_steps"`
	}
	if len(raw) > 1<<20 || json.Unmarshal(raw, &inv) != nil || inv.Version != 1 || !filepath.IsAbs(inv.Adapter) {
		return nil, fmt.Errorf("invalid v1 server inventory or missing absolute Python adapter")
	}
	if inv.ClusterID != binding.ClusterID || !reflect.DeepEqual(inv.Binding, binding) {
		return nil, fmt.Errorf("server inventory does not match integration deployment, environment or volume")
	}
	if upgrade && len(inv.Steps) == 0 {
		return nil, fmt.Errorf("server inventory does not authorize upgrade steps")
	}
	s := &Spec{
		ClusterID: binding.ClusterID, Server: &binding, Timeout: "30m",
		Adapter: []string{"/usr/bin/python3", "-I", "-B", inv.Adapter, "--inventory", path, "--sha256", fmt.Sprintf("%x", sha256.Sum256(raw))},
	}
	remaining := slices.Clone(binding.Endpoints)
	for _, item := range inv.Components {
		c := item.Spec
		i := slices.Index(remaining, c.Host)
		if c.Kind != "server" || i < 0 || c.Binary != "" || c.Mount != "" || strings.TrimSpace(c.TargetVersion) != c.TargetVersion || c.TargetVersion == "latest" || strings.HasSuffix(c.TargetVersion, ":latest") {
			return nil, fmt.Errorf("server inventory requires one exact server target per deployment endpoint")
		}
		if len(s.Components) > 0 && c.TargetVersion != s.Components[0].TargetVersion {
			return nil, fmt.Errorf("mixed MDS target versions")
		}
		remaining = slices.Delete(remaining, i, i+1)
		s.Components = append(s.Components, c)
	}
	if len(remaining) > 0 {
		return nil, fmt.Errorf("incomplete server inventory")
	}
	return s, s.Validate()
}
