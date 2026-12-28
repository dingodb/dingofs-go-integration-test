// Package regression coordinates independent managed suites. Only runner owns
// case execution, client lifecycles, cache cleanup and environment lock state.
package regression

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/control"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"go.yaml.in/yaml/v3"
)

type manifest struct {
	Release    *releasePolicy `yaml:"release"`
	Context    string         `yaml:"report_context"`
	Version    int
	RequireAll bool `yaml:"require_all_cases"`
	Retries    int  `yaml:"startup_retries"`
	Routes     map[string]route
	Selections []struct {
		CTOMode          string `yaml:"cto_mode,omitempty"`
		Config           string
		Suites, Profiles []string
		Route            string
	}
}
type route struct {
	UseMain                         bool                    `yaml:"use_main"`
	Resources                       *config.WorkerResources `yaml:"resources"`
	snapshot                        []byte
	Environment, Controller, Worker string
	Root                            string `yaml:"work_root"`
	endpoint                        executor.RemoteEndpoint
}
type inventory = config.RoutingInventory

func readInventory(path string) (inventory, error) {
	return config.ReadRoutingInventory(path)
}

func IsManifest(path string) bool {
	if path == "" {
		return false
	}
	b, e := os.ReadFile(path)
	var header struct{ Version int }
	return e == nil && yaml.Unmarshal(b, &header) == nil && header.Version == 3
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func hashFile(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), e
}

type Plan struct {
	MatrixSHA256  string        `json:"matrix_sha256"`
	Release       *ReleaseScope `json:"release,omitempty"`
	annotations   *report.Context
	RunFile       string            `json:"run_file"`
	Environment   string            `json:"environment"`
	EnvironmentID string            `json:"environment_id"`
	Retries       int               `json:"startup_retries"`
	Unique        int               `json:"unique_cases"`
	Scenarios     int               `json:"unique_scenarios"`
	Assertions    int               `json:"assertion_scenarios"`
	Observations  int               `json:"observation_scenarios"`
	Pairs         int               `json:"unique_case_profiles"`
	Tasks         int               `json:"tasks"`
	Unsupported   int               `json:"unsupported"`
	Batches       []Batch           `json:"batches"`
	Hashes        map[string]string `json:"input_sha256"`
	lock          envlock.Spec
}
type Batch struct {
	CTOMode           string                  `json:"cto_mode,omitempty"`
	ResourcePreview   *runner.ResourcePreview `json:"resource_preview,omitempty"`
	Seed              uint64                  `json:"seed"`
	EnvironmentSHA256 string                  `json:"environment_sha256"`
	Timeout           time.Duration           `json:"timeout_ns"`
	DiskFixture       bool                    `json:"privileged_disk_fixture,omitempty"`
	Config            string                  `json:"config"`
	Suite             string                  `json:"suite"`
	Route             string                  `json:"route"`
	Controller        string                  `json:"controller,omitempty"`
	Profile           string                  `json:"profile,omitempty"`
	Jobs              int                     `json:"jobs"`
	GroupJobs         int                     `json:"group_jobs"`
	InitialMounts     int                     `json:"initial_mounts"`
	Fault             bool                    `json:"requires_process_fault,omitempty"`
	Control           bool                    `json:"requires_filesystem_control,omitempty"`
	Digest            string                  `json:"selection_digest,omitempty"`
	Tasks             []Task                  `json:"tasks"`
	target            route
	sources           []report.ProfileSource
}
type Task struct {
	Isolation         runner.Isolation `json:"isolation"`
	ScenarioID        string           `json:"scenario_id"`
	RequiresIsolation bool             `json:"requires_isolation"`
	Contract          string           `json:"contract_sha256"`
	Definition        string           `json:"definition_sha256"`
	Disposition       string           `json:"disposition"`
	runner.TaskRef
	Profile     string `json:"profile"`
	Unsupported string `json:"unsupported,omitempty"`
}

func plannedTask(c cases.Case, group, profile, unsupported string) Task {
	t := Task{TaskRef: runner.TaskRef{Group: group, Case: c.ID}, Profile: profile, Unsupported: unsupported, Contract: c.ContractDigest, Definition: c.DefinitionDigest, Disposition: requiredTask}
	if unsupported != "" {
		t.Disposition = gapTask
	} else if cases.CrashDiagnosticBoundary(c.ID) != "" {
		t.Disposition = diagnosticTask
	}
	return t
}

var workerName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
var rootPattern = regexp.MustCompile(`^/[A-Za-z0-9_./-]+$`)

func (r *route) bind(base inventory) error {
	inv, err := readInventory(r.Environment)
	if err != nil {
		return err
	}
	if inv.ID != base.ID || !slices.Equal(inv.MDS, base.MDS) || inv.Filesystem.Name != "" && inv.Filesystem != base.Filesystem {
		return fmt.Errorf("route %s points to a different environment, filesystem or MDS", r.Environment)
	}
	if r.Controller == "" {
		if inv.Lock != nil && (base.Lock == nil || inv.Lock.Location() != base.Lock.Location()) || inv.Lock == nil && base.Lock != nil && base.Lock.Location() != "" {
			return errors.New("route uses different lock directory")
		}
		if r.Root != "" {
			return errors.New("work_root requires a controller")
		}
		for id, h := range inv.Hosts {
			p, ok := base.Hosts[id]
			if !ok || h.Host != p.Host || h.Port != p.Port {
				return fmt.Errorf("route host %q differs from main environment", id)
			}
		}
		return nil
	}
	if len(inv.Hosts) != 0 || inv.Lock != nil {
		return fmt.Errorf("invalid local controller route %q", r.Controller)
	}
	return r.bindController(base)
}

func (r *route) bindController(base inventory) error {
	h, ok := base.Hosts[r.Controller]
	if !ok || h.Host == "" || r.Root == "/" || !rootPattern.MatchString(r.Root) || filepath.Clean(r.Root) != r.Root {
		return fmt.Errorf("invalid local controller route %q", r.Controller)
	}
	r.endpoint = h
	return nil
}

func (r *route) resolve(base inventory, dir, main string) error {
	if r.Worker != "" {
		if r.Controller != "" || r.UseMain || r.Environment != "" || r.Resources == nil || r.Root != "" || !workerName.MatchString(r.Worker) {
			return errors.New("worker requires resources and excludes explicit controller, environment, work_root and use_main")
		}
		host, err := base.WorkerHost(r.Worker)
		if err != nil {
			return err
		}
		r.Controller = host
	}
	if r.Environment != "" {
		if r.UseMain || r.Resources != nil || filepath.IsAbs(r.Environment) {
			return errors.New("invalid legacy route environment")
		}
		r.Environment = filepath.Join(dir, r.Environment)
		return r.bind(base)
	}
	r.Environment = main
	if r.Root != "" {
		return errors.New("shared inventory owns the worker work_root")
	}
	if r.UseMain {
		if r.Controller != "" || r.Resources != nil {
			return errors.New("use_main excludes controller and resources")
		}
		return nil
	}
	if r.Controller == "" || r.Resources == nil {
		return errors.New("specify use_main or a controller with resources")
	}
	data, root, hash, err := config.ProjectWorker(main, r.Controller, *r.Resources)
	if err != nil {
		return err
	}
	if hash != base.Hash {
		return errors.New("environment changed during worker projection")
	}
	r.Root, r.snapshot = root, data
	return r.bindController(base)
}

func (b Batch) options() runner.Options {
	return runner.Options{CTOMode: b.CTOMode, ConfigPath: b.Config, EnvironmentPath: b.target.Environment, SuiteName: b.Suite, EnvironmentProfile: b.Profile, RequireSuite: true, StrictCoverage: b.Profile == "", KeepReport: true}
}

func (b *Batch) compile(ctx context.Context) error {
	opts := b.options()
	// Inspect control capabilities without granting real execution permissions.
	opts.DryRun = true
	opts.WorkerSnapshot = b.target.snapshot
	opts.AllowFilesystemControl = true
	preview, err := runner.Plan(ctx, opts)
	b.Seed = preview.Seed
	if err != nil {
		// Native control support is checked before Plan emits its item list.
		// Only explicitly unsupported profiles can become preflight BLOCKED.
		listing, e := config.ListFile(b.Config)
		if e != nil {
			return err
		}
		for _, g := range listing.Selections[b.Suite] {
			if b.Profile != "" && b.Profile != g.EnvironmentProfile {
				continue
			}
			for _, id := range g.Cases {
				c, ok := cases.Lookup(id)
				if !ok {
					return err
				}
				var reason string
				for _, cap := range c.Execution.Capabilities {
					if strings.HasPrefix(cap, "control.") {
						if problem := control.CapabilityError(cap); problem != nil {
							reason = problem.Error()
						}
					}
				}
				if reason == "" {
					return err
				}
				b.Control = true
				t := plannedTask(c, g.Session, g.EnvironmentProfile, reason)
				t.Isolation = runner.BlockedControlIsolation()
				t.ScenarioID, t.RequiresIsolation = preview.ScenarioIDs[g.Session][id], true
				if t.ScenarioID == "" {
					return err
				}
				b.Tasks = append(b.Tasks, t)
			}
		}
		if len(b.Tasks) == 0 || !strings.Contains(err.Error(), b.Tasks[0].Unsupported) {
			return err
		}
		return nil
	}
	if preview.RequiresWorker {
		return errors.New("disk fixture requires a node-local worker route")
	}
	b.ResourcePreview = preview.ResourcePreview
	if b.ResourcePreview != nil && b.Controller != "" {
		for _, binding := range b.ResourcePreview.Bindings {
			for i := range binding.Clients {
				binding.Clients[i].Host = b.Controller
			}
			for i := range binding.CacheMembers {
				binding.CacheMembers[i].Host = b.Controller
			}
		}
	}
	b.sources = preview.Sources
	if b.target.snapshot != nil {
		// The projection is derived from the pinned main inventory and route.
		// It has no separate on-disk source and must never be re-opened.
		b.sources = slices.DeleteFunc(b.sources, func(src report.ProfileSource) bool { return src.Path == b.target.Environment })
		b.EnvironmentSHA256 = digest(b.target.snapshot)
	}
	for i, src := range b.sources {
		if !filepath.IsAbs(src.Path) {
			b.sources[i].Path = filepath.Join(filepath.Dir(b.Config), src.Path)
		}
	}
	b.Digest = preview.SelectionDigest
	b.Timeout = preview.EffectiveTimeout
	b.Jobs, b.GroupJobs, b.InitialMounts = preview.Jobs, preview.GroupJobs, preview.DryRun.EstimatedInitialMounts
	b.Fault = len(preview.ProcessFaultCases) > 0
	b.DiskFixture = preview.UsesDiskFixture
	for _, i := range preview.Items {
		if i.Applicability == "SKIP" {
			continue
		}
		if i.Applicability != "PENDING_PROBE" {
			return fmt.Errorf("unexpected plan status %s", i.Applicability)
		}
		c, _ := cases.Lookup(i.CaseID)
		for _, cap := range c.Execution.Capabilities {
			if strings.HasPrefix(cap, "control.") {
				b.Control = true
			}
		}
		t := plannedTask(c, i.GroupID, i.EnvironmentProfile, "")
		t.Isolation = i.Isolation
		t.ScenarioID, t.RequiresIsolation = i.ScenarioID, i.RequiresIsolation
		if t.ScenarioID == "" {
			return fmt.Errorf("missing scenario ID for %s/%s", t.Group, t.Case)
		}
		b.Tasks = append(b.Tasks, t)
	}
	if len(b.Tasks) == 0 {
		return errors.New("empty selection")
	}
	return nil
}

func Build(ctx context.Context, path, environment string) (Plan, error) {
	return build(ctx, path, environment, false)
}

func decodeManifest(data []byte, fullSource bool) (manifest, error) {
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	var m manifest
	if err := d.Decode(&m); err != nil {
		return m, err
	}
	if d.Decode(new(any)) != io.EOF || m.Version != 3 {
		return m, errors.New("expected one version 3 manifest")
	}
	if m.Release != nil {
		if fullSource || m.RequireAll || len(m.Selections) != 0 || len(m.Routes) != 0 || m.Context != "" || m.Retries != 0 {
			return m, errors.New("release must reference one complete regression without overriding its selections")
		}
		return m, nil
	}
	if fullSource && !m.RequireAll {
		return m, errors.New("release source requires require_all_cases")
	}
	if m.Retries < 0 || m.Retries > 2 || len(m.Selections) == 0 {
		return m, errors.New("expected one version 3 manifest with selections and 0–2 startup retries")
	}
	return m, nil
}

func build(ctx context.Context, path, environment string, fullSource bool) (Plan, error) {
	var p Plan
	if environment == "" {
		return p, errors.New("version 3 requires --environment")
	}
	resolved, err := filepath.Abs(path)
	if err != nil {
		return p, err
	}
	p.RunFile = resolved
	p.Environment, err = filepath.Abs(environment)
	if err != nil {
		return p, err
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return p, err
	}
	m, err := decodeManifest(data, fullSource)
	if err != nil {
		return p, err
	}
	if m.Release != nil {
		return m.Release.compile(ctx, p, digest(data))
	}
	base, err := readInventory(p.Environment)
	if err != nil {
		return p, err
	}
	p.Retries = m.Retries
	p.EnvironmentID = base.ID
	if base.Lock != nil {
		p.lock = *base.Lock
	}
	p.lock.ID = base.ID
	p.lock = config.ResolveID(p.lock)
	if p.lock.WaitTimeout == "" {
		p.lock.WaitTimeout = "10m"
	}
	p.Hashes = map[string]string{resolved: digest(data)}
	dir := filepath.Dir(resolved)
	var contextFile string
	if m.Context != "" {
		contextFile = filepath.Join(dir, m.Context)
	} else if m.RequireAll {
		contextFile = base.ReportContext
	}
	if contextFile != "" {
		p.annotations, err = report.LoadContext(contextFile)
		if err != nil {
			return p, err
		}
		p.Hashes[p.annotations.Source.Path] = p.annotations.Source.SHA256
	}
	if m.Routes == nil {
		m.Routes = map[string]route{}
	}
	for name, r := range m.Routes {
		if name == "" || name == "main" {
			return p, fmt.Errorf("invalid route %q", name)
		}
		if err = r.resolve(base, dir, p.Environment); err != nil {
			return p, fmt.Errorf("invalid route %q: %w", name, err)
		}
		m.Routes[name] = r
	}
	m.Routes["main"] = route{Environment: p.Environment}
	p.Hashes[p.Environment] = base.Hash
	for _, r := range m.Routes {
		if r.Environment == p.Environment {
			continue
		}
		p.Hashes[r.Environment], err = hashFile(r.Environment)
		if err != nil {
			return p, err
		}
	}
	ids := map[string]bool{}
	pairs := map[[2]string]bool{}
	seen := map[[5]string]bool{}
	for _, s := range m.Selections {
		if s.Route == "" {
			s.Route = "main"
		}
		r, ok := m.Routes[s.Route]
		if !ok || len(s.Suites) == 0 || s.Config == "" || filepath.IsAbs(s.Config) {
			return p, fmt.Errorf("invalid selection %q route %q", s.Config, s.Route)
		}
		if len(s.Profiles) == 0 {
			s.Profiles = []string{""}
		}
		for _, suite := range s.Suites {
			for _, profile := range s.Profiles {
				b := Batch{CTOMode: s.CTOMode, EnvironmentSHA256: p.Hashes[r.Environment], Config: filepath.Join(dir, s.Config), Suite: suite, Route: s.Route, Controller: r.Controller, Profile: profile, target: r}
				if err = b.compile(ctx); err != nil {
					return p, fmt.Errorf("%s/%s/%s: %w", s.Config, suite, profile, err)
				}
				if b.ResourcePreview != nil && b.Controller != "" {
					source := "DINGOFS_ENV_LOCK_DIR"
					if p.lock.Remote != nil {
						source = "ssh:" + p.lock.Remote.Name
					} else if base.Lock != nil && base.Lock.Directory != "" {
						source = "environment.lock.directory"
					} else if p.lock.Directory == "" {
						source += " (unset)"
					}
					b.ResourcePreview.LockSource = source + " + workers." + b.Controller + ".work_root"
				}
				for _, src := range b.sources {
					if old, ok := p.Hashes[src.Path]; ok && old != src.SHA256 {
						return p, fmt.Errorf("source changed during plan: %s", src.Path)
					}
					p.Hashes[src.Path] = src.SHA256
				}
				for _, t := range b.Tasks {
					key := [5]string{b.Config, suite, s.Route, t.Group, t.Case}
					if seen[key] {
						return p, fmt.Errorf("duplicate task %s/%s", t.Group, t.Case)
					}
					seen[key] = true
					ids[t.Case] = true
					pairs[[2]string{t.Case, t.Profile}] = true
					p.Tasks++
					if t.Unsupported != "" {
						p.Unsupported++
					}
				}
				if b.Controller != "" {
					if _, err := (&State{Plan: p}).payload(b, b.options(), "preflight"); err != nil {
						return p, err
					}
				}
				p.Batches = append(p.Batches, b)
			}
		}
	}
	if m.RequireAll {
		for _, c := range cases.Definitions() {
			if !ids[c.ID] {
				return p, fmt.Errorf("full regression is missing %s", c.ID)
			}
		}
	}
	p.Unique, p.Pairs = len(ids), len(pairs)
	p.countScenarios()
	p.MatrixSHA256 = p.matrixDigest()
	return p, nil
}

func (p *Plan) countScenarios() {
	ids := map[string]bool{}
	for _, b := range p.Batches {
		for _, t := range b.Tasks {
			ids[t.ScenarioID] = t.Disposition == diagnosticTask
		}
	}
	p.Scenarios, p.Observations = len(ids), 0
	for _, diagnostic := range ids {
		if diagnostic {
			p.Observations++
		}
	}
	p.Assertions = p.Scenarios - p.Observations
}

func (p Plan) Fingerprint() string { data, _ := json.Marshal(p); return digest(data) }
func (p Plan) Summary(w io.Writer) error {
	var out strings.Builder
	if r := p.Release; r != nil {
		fmt.Fprintf(&out, "发布必测 · 仅验收断言场景 · 另列 %d 项诊断、%d 项能力缺口 · 不计通过\n", r.Diagnostics, r.Gaps)
	}
	fmt.Fprintf(&out, "环境 %s · %d 个套件选择 · %d 个独立用例 · %d 个测试场景（断言 %d，诊断 %d） · %d 个计划执行项 · %d 个能力受限\n", p.EnvironmentID, len(p.Batches), p.Unique, p.Scenarios, p.Assertions, p.Observations, p.Tasks, p.Unsupported)
	previews := make([]*runner.ResourcePreview, len(p.Batches))
	for i, b := range p.Batches {
		needs := ""
		if b.DiskFixture {
			needs += " --allow-disk-fixture（需要 sudo 和专用磁盘夹具）"
		}
		if b.Fault {
			needs += " --allow-process-fault"
		}
		if b.Control {
			needs += " --allow-filesystem-control"
		}
		if reason := b.Tasks[0].Unsupported; reason != "" {
			needs = " BLOCKED " + reason
		}
		fmt.Fprintf(&out, "%02d %-15s %-22s %-23s %s  %d 项  初始挂载 %d  并发上限 %d 组，每组 %d 个用例%s\n", i+1, b.Route, filepath.Base(b.Config), b.Suite, b.Profile, len(b.Tasks), b.InitialMounts, b.GroupJobs, b.Jobs, needs)
		previews[i] = b.ResourcePreview
	}
	out.WriteString(runner.BatchResourceSummary(previews))
	_, err := io.WriteString(w, out.String())
	return err
}
