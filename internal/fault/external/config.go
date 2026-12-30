// Package external selects fault cases and runs verified dedicated deployments.
package external

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dingofs-test/configs"
	"dingofs-test/internal/cases"
	"go.yaml.in/yaml/v3"
)

var revision = configs.ChaosRevision()

const metadataPlan = cases.MetadataFaultPlan

type Case struct {
	ID, Name, Plan, Scene, RunLevel     string
	Tags                                []string
	HighRisk                            bool
	EnvironmentContract, ContractDigest string
	Steps                               []cases.StepDefinition
	Reference                           *Reference `json:",omitempty"`
}

// Cases returns the original Go suite in ID order.
func Cases() []Case {
	return slices.DeleteFunc(AllCases(), func(c Case) bool { return c.Reference != nil || c.integrity() || c.crashManifest() })
}

func AllCases() []Case {
	catalog := cases.FaultCatalog()
	out := make([]Case, 0, len(catalog))
	for _, item := range catalog {
		d := item.Definition
		var ref *Reference
		if d.Parameters["source"] != "" {
			ref = &Reference{Source: d.Parameters["source"], SHA256: d.Parameters["source_sha256"], Mode: d.Parameters["mode"], FilesystemProfile: d.Parameters["filesystem_profile"], ChaosProfile: d.Parameters["chaos_profile"], Bindings: d.Parameters["bindings"]}
		}
		out = append(out, Case{Reference: ref, ID: d.ID, Name: d.Name, RunLevel: d.RunLevel, Tags: d.Tags, Plan: d.Parameters["plan_file"], Scene: d.Parameters["scene_name"],
			HighRisk: d.Parameters["risk_level"] == "high", EnvironmentContract: d.Parameters["environment_contract"],
			ContractDigest: item.ContractDigest, Steps: d.Steps})
	}
	return out
}

type node struct {
	Host, MDS, Member string
	ClientPort        int `yaml:"client_port"`
	CachePort         int `yaml:"cache_port"`
}
type environment struct {
	Capabilities                             []string
	PlanOnly                                 bool   `yaml:"plan_only"`
	Launcher                                 string `yaml:"launcher,omitempty"`
	identity, knownHosts                     string
	ID, Contract, Cluster, Filesystem, Dingo string
	Minio                                    struct {
		S3 struct {
			Endpoint string `yaml:"s3_endpoint"`
			Bucket   string `yaml:"s3_bucketname"`
		} `yaml:"s3"`
	} `yaml:"minio"`
	SSHUser      string `yaml:"ssh_user"`
	ClientBinary string `yaml:"client_binary"`
	ClientConfig string `yaml:"client_config"`
	WorkRoot     string `yaml:"work_root"`
	CacheGroup   string `yaml:"cache_group"`
	Nodes        []node
	Chaos        struct {
		Environment, Catalog, State, Lock, Runtime string
		Timeout, Lease, Heartbeat                  time.Duration
	}
}

func readEnvironment(path string) (environment, error) {
	var e environment
	b, err := os.ReadFile(path)
	if err != nil {
		return e, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err = dec.Decode(&e); err != nil {
		return e, err
	}
	if e.Launcher != "" && e.Launcher != "binary" && e.Launcher != "dingo" {
		return e, fmt.Errorf("invalid external launcher")
	}
	if dec.Decode(new(any)) != io.EOF {
		return e, fmt.Errorf("expected one fault environment")
	}
	return e, e.validateSelection()
}

// Selection is portable. Only the reviewed live adapter may open a cluster
// lock or use hosts, credentials, and recovery state.
func load(path string) (environment, error) {
	e, err := readEnvironment(path)
	if err != nil {
		return e, err
	}
	if e.PlanOnly {
		return e, fmt.Errorf("%s is plan-only, live fault operations are disabled", e.ID)
	}
	return loadEnv79(e, path)
}

func loadEnv79(e environment, path string) (environment, error) {
	var err error
	// The endpoint also appears in a remote HEAD command. Only allow
	// reviewed volume/endpoint pairs, never interpolate an arbitrary URL.
	if e.Minio.S3.Bucket != "dingofs" || e.Minio.S3.Endpoint != minio79 || e.Filesystem != "dingofs-minio-bj-79-auto" {
		return e, fmt.Errorf("unexpected env79 filesystem, S3 endpoint or bucket")
	}
	c := e.Chaos
	if e.ID != "env_79_dingofs" || e.Contract != dingoStoreContract || e.Cluster != "rocky-main" || len(e.Nodes) != 3 ||
		c.Environment != "config/environments/cluster_10_220_70_79_dingofs.yaml" || c.Catalog != "config/catalog" || c.State != "var/executions/cluster_10_220_70_79" || c.Lock != "var/locks/cluster_10_220_70_79_external_chaos.lock" {
		return e, fmt.Errorf("expected dedicated env_79_dingofs inventory, state and lock")
	}
	if c.Runtime == "" && os.Getenv("DINGOFS_FAULT_RUNTIME_ROOT") != "" {
		return e, fmt.Errorf("missing shared fault state")
	}
	if c.Runtime != "" {
		if c.Runtime != "../../../.runtime/fault/cluster_10_220_70_79" {
			return e, fmt.Errorf("unexpected env79 runtime directory")
		}
		e.Chaos.Runtime, err = filepath.Abs(filepath.Join(filepath.Dir(path), c.Runtime))
		if err != nil {
			return e, err
		}
		// New Jenkins builds must agree on one canonical execution-state path.
		// Old workspaces retain their saved lexical path when the guard is unset.
		if expected := os.Getenv("DINGOFS_FAULT_RUNTIME_ROOT"); expected != "" {
			actual, err := filepath.EvalSymlinks(e.Chaos.Runtime)
			if err != nil || actual != expected {
				return e, fmt.Errorf("unexpected shared fault state")
			}
			e.Chaos.Runtime = actual
		}
	}
	if c.Timeout < time.Second || c.Heartbeat < time.Second || c.Lease/time.Second < 3 || c.Lease%time.Second != 0 || c.Heartbeat > c.Lease/3 {
		return e, fmt.Errorf("invalid chaos timeout or lease settings")
	}
	for _, p := range []string{e.Dingo, e.ClientConfig, e.ClientBinary, e.WorkRoot} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p || p == "/" {
			return e, fmt.Errorf("invalid fault client path %q", p)
		}
	}
	if key := os.Getenv("DINGOFS_SSH_IDENTITY_FILE"); key != "" {
		if !filepath.IsAbs(key) {
			return e, fmt.Errorf("DINGOFS_SSH_IDENTITY_FILE requires an absolute path")
		}
		e.identity = key
	}
	if hosts := os.Getenv("DINGOFS_SSH_KNOWN_HOSTS_FILE"); hosts != "" {
		if !filepath.IsAbs(hosts) {
			return e, fmt.Errorf("DINGOFS_SSH_KNOWN_HOSTS_FILE requires an absolute path")
		}
		e.knownHosts = hosts
	}
	return e, nil
}

// Apply the env79 overrides to a private copy of the verified inventory.
func (e environment) identityInventory(root string, network, storage bool, caseID string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, e.Chaos.Environment))
	if err != nil {
		return "", err
	}
	var inventory map[string]any
	if err = yaml.Unmarshal(raw, &inventory); err != nil {
		return "", err
	}
	global, ok := inventory["global"].(map[string]any)
	if !ok {
		return "", fmt.Errorf("missing chaos global inventory")
	}
	if e.identity != "" {
		global["ssh_identity_file"] = e.identity
	}
	if network {
		targets, _ := inventory["targets"].(map[string]any)
		agent, ok := targets["chaos_agent_1"].(map[string]any)
		if !ok || agent["host_address"] != e.Nodes[0].Host+":31767" {
			return "", fmt.Errorf("unexpected env79 chaos agent")
		}
		// env79 now runs chaosd v1.5.0 with native Go duration units.
		agent["chaosd_netem_time_scale"] = 1
	}
	if caseID == "FAULT-EXTERNAL-CHAOS-ALIAS-07" {
		targets, _ := inventory["targets"].(map[string]any)
		alias, _ := targets["mds_alias_249"].(map[string]any)
		if alias["host"] != "10.220.70.79" || alias["allowed_host"] != "10.220.70.79" ||
			alias["address"] != "10.225.10.249" || alias["prefix"] != 24 || alias["interface"] != "eth0" || (alias["recovery_seconds"] != 300 && alias["recovery_seconds"] != 600) {
			return "", fmt.Errorf("unexpected env79 alias recovery target")
		}
		// The 7-round workload can last 360s, followed by a status probe
		// and one write. Keep the independent timer active through both.
		if alias["recovery_seconds"] == 300 {
			alias["recovery_seconds"] = 420
		}
	}
	if storage && e.Minio.S3.Endpoint == minio79 {
		targets, _ := inventory["targets"].(map[string]any)
		proxy, _ := targets["s3_fault_proxy"].(map[string]any)
		endpoint, _ := targets["s3_fault_proxy_endpoint"].(map[string]any)
		dns, _ := targets["s3_name_resolution_client_2"].(map[string]any)
		if proxy == nil || endpoint["destination_ip"] != "10.225.10.248" || dns["host"] != "10.220.70.98" {
			return "", fmt.Errorf("unexpected env79 S3 fault targets")
		}
		proxy["endpoint_url"] = minioProfiles["s3_fault"].Endpoint
		proxy["admin_url"] = proxyControl
		endpoint["destination_port"] = 18084
		dns["hostname"] = "minio-bj.dingofs.test"
	}
	raw, err = yaml.Marshal(inventory)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "env79-chaos-*.yaml")
	if err != nil {
		return "", err
	}
	_, err = f.Write(raw)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// Bind the Go clients to the actual targets of the reviewed external inventory.
// In particular the legacy name metadata_host_40 is an alias on this deployment.
func (e environment) checkTargets(root string) error {
	data, err := os.ReadFile(filepath.Join(root, e.Chaos.Environment))
	if err != nil {
		return err
	}
	var inventory struct {
		Global  map[string]string
		Targets map[string]struct {
			Host, MemberID string
			Port           int
			SSHHost        string `yaml:"ssh_host"`
			HostAddress    string `yaml:"host_address"`
			Peer           string `yaml:"ip_address"`
		}
	}
	if err = yaml.Unmarshal(data, &inventory); err != nil {
		return err
	}
	g := inventory.Global
	if e.SSHUser != g["ssh_user"] || e.Cluster != g["cluster_name"] || e.Dingo != g["dingo_bin"] || e.CacheGroup != g["cache_group_name"] {
		return fmt.Errorf("chaos global settings differ from env79")
	}
	if inventory.Targets["chaos_agent_1"].HostAddress != e.Nodes[0].Host+":31767" || inventory.Targets["network_peer_41"].Peer != strings.Split(e.Nodes[1].MDS, ":")[0] {
		return fmt.Errorf("unexpected network fault targets")
	}
	var mds []string
	for i, n := range e.Nodes {
		cache := inventory.Targets[fmt.Sprintf("remote_cache_%d", i+1)]
		host := inventory.Targets[fmt.Sprintf("metadata_host_%d", 40+i)]
		if n.Host == "" || n.Host != cache.Host || n.Host != host.SSHHost || n.CachePort != cache.Port || n.Member != cache.MemberID || n.ClientPort < 1 || n.ClientPort > 65535 {
			return fmt.Errorf("env79 target mismatch at node %d", i+1)
		}
		mds = append(mds, n.MDS)
	}
	if strings.Join(mds, ",") != g["mdsaddr"] {
		return fmt.Errorf("unexpected env79 MDS endpoints")
	}
	return nil
}

type Plan struct {
	Suite                            string
	CacheDaemonizeFlag               string `json:",omitempty"`
	Filesystem, S3Endpoint, S3Bucket string
	Case
	Environment, Revision, PlanSHA256, Target, Writer, Reader, State string
	Blocked                                                          string        `json:",omitempty"`
	Workflow                                                         *WorkflowPlan `json:",omitempty"`
	workflow                                                         *workflow
	referenceRoot                                                    string
	env                                                              environment
	root                                                             string
}

func (s Selection) Preview(ctx context.Context, path, root string) ([]Plan, error) {
	e, err := load(path)
	if err != nil {
		return nil, err
	}
	name, selected, err := s.selectForEnvironment(e)
	if err != nil {
		return nil, err
	}
	var plans []Plan
	for _, c := range selected {
		if (c.Reference != nil || c.integrity() || c.crashManifest()) && s.Suite == "" && len(s.IDs) == 0 && s.Category == "" && s.RunLevel == "" {
			continue
		}
		if c.Reference == nil && c.EnvironmentContract != e.Contract {
			return nil, fmt.Errorf("case %s requires environment contract %s", c.ID, c.EnvironmentContract)
		}
		writer := 0
		if c.Plan == metadataPlan {
			writer = 1
		}
		target := e.Nodes[0].Host
		if strings.HasPrefix(c.Scene, "host1_to_host2_") {
			target += " -> " + strings.Split(e.Nodes[1].MDS, ":")[0]
		}
		plans = append(plans, Plan{Suite: name, Filesystem: e.Filesystem, S3Endpoint: e.Minio.S3.Endpoint, S3Bucket: e.Minio.S3.Bucket, Case: c, Environment: e.ID, Revision: revision, Target: target, Writer: e.Nodes[writer].Host, Reader: e.Nodes[writer+1].Host, State: e.executionState(), env: e})
	}
	tool, err := verifiedTool(ctx, e, root)
	if err != nil {
		return nil, err
	}
	root = tool.root
	if s.WorkflowGo {
		err = prepareWorkflowPlans(plans, root, s)
	} else {
		err = prepareReferences(ctx, plans, root)
	}
	if err != nil {
		return nil, err
	}
	for i := range plans {
		p := &plans[i]
		p.root = root
		if p.Reference != nil {
			continue
		}
		if p.crashManifest() {
			if err := p.prepareCrashManifest(); err != nil {
				return nil, err
			}
			if !p.mdsCrash() {
				continue
			}
		}
		if p.s3Integrity() {
			profile, ok := p.storage()
			if !ok {
				return nil, fmt.Errorf("%s requires isolated MinIO proxy", p.ID)
			}
			p.Filesystem, p.S3Endpoint, p.S3Bucket = profile.Name, profile.Endpoint, profile.Bucket
			p.Target = profile.Endpoint
		} else if p.rolling() {
			var endpoints []string
			for _, n := range e.Nodes {
				endpoints = append(endpoints, n.MDS)
			}
			p.Target = strings.Join(endpoints, ", ")
		}
		if p.Scene == "remote_cache_shrink_1" {
			p.CacheDaemonizeFlag = cacheDaemonizeFlag
		}
		b, err := os.ReadFile(filepath.Join(root, p.Plan))
		if err != nil {
			return nil, err
		}
		p.PlanSHA256 = fmt.Sprintf("%x", sha256.Sum256(b))
		tool.scenario = p.Case
		for _, action := range []string{"validate", "dry-run"} {
			if _, err := tool.call(ctx, action); err != nil {
				return nil, err
			}
		}
	}
	return plans, nil
}

func verifiedTool(ctx context.Context, e environment, root string) (*client, error) {
	if root == "" {
		return nil, fmt.Errorf("set DINGOFS_CHAOS_TOOL_PATH or --chaos-tool-path")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	head, err := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil || strings.TrimSpace(string(head)) != revision {
		return nil, fmt.Errorf("expected dingofs-chaos-tool checkout %s at %s", revision, root)
	}
	if err := exec.CommandContext(ctx, "git", "-C", root, "diff", "--quiet", "HEAD", "--", "config", "chaos_clients", "chaos_scripts", "common").Run(); err != nil {
		return nil, fmt.Errorf("unverified chaos-tool changes: %w", err)
	}
	if os.Getenv("DINGOFS_FAULT_RUNTIME_ROOT") != "" {
		extra, err := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "--others", "--", "config", "chaos_clients", "chaos_scripts", "common").Output()
		if err != nil || len(extra) != 0 {
			return nil, fmt.Errorf("unexpected untracked chaos-tool source")
		}
	}
	if err := e.checkTargets(root); err != nil {
		return nil, err
	}
	tool := &client{root: root, env: e}
	caps, err := tool.call(ctx, "capabilities")
	if err != nil {
		return nil, err
	}
	if caps.Status != "ok" || caps.Protocol != 2 {
		return nil, fmt.Errorf("expected chaos-tool protocol 2")
	}
	for _, name := range []string{"check-executions", "precheck", "inject", "heartbeat", "status", "recover", "list-executions"} {
		if !slices.Contains(caps.Commands, name) {
			return nil, fmt.Errorf("chaos-tool lacks %s", name)
		}
	}
	return tool, nil
}
