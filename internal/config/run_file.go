package config

import (
	"crypto/sha256"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"time"
)

// Run files select existing suites; they do not copy or redefine Groups.
type runFileDocument struct {
	Version    int `yaml:"version"`
	Selections []struct {
		Config string `yaml:"config"`

		Suite    string   `yaml:"suite"`
		Cases    []string `yaml:"cases"`
		Profiles []string `yaml:"profiles"`
	} `yaml:"selections"`
	Run struct {
		Schedule       string `yaml:"schedule"`
		Type           string `yaml:"type"`
		KeepReport     bool   `yaml:"keep_report"`
		Output         string `yaml:"output"`
		Timeout        string `yaml:"timeout"`
		Seed           uint64 `yaml:"seed"`
		ParallelGroups bool   `yaml:"parallel_groups"`
		GroupJobs      int    `yaml:"group_jobs"`
	} `yaml:"run"`
}

// LoadRunFile resolves all selections against one explicit environment before
// the runner acquires its single environment lease. Paths are manifest-relative.
func LoadRunFile(path, env string) (environment.Config, error) {
	return loadRunFile(path, env, nil)
}

// A dev run uses the same projected inventory for every source suite.
func loadRunFile(path, env string, projected []byte) (environment.Config, error) {
	var out environment.Config
	if env == "" {
		return out, fmt.Errorf("run file requires an explicit environment")
	}
	f, err := os.Open(path)
	if err != nil {
		return out, err
	}
	defer f.Close()
	var d runFileDocument
	raw, err := decodeDocument(f, &d)
	if err != nil {
		return out, err
	}
	if d.Version != 1 || len(d.Selections) == 0 {
		return out, fmt.Errorf("run file requires version 1 and selections")
	}
	timeout, err := time.ParseDuration(d.Run.Timeout)
	if err != nil || timeout <= 0 {
		return out, fmt.Errorf("run file requires a positive run.timeout")
	}
	if d.Run.Type != "" && !report.ValidRunType(d.Run.Type) {
		return out, fmt.Errorf("unknown run.type %q", d.Run.Type)
	}
	if d.Run.GroupJobs < 0 || d.Run.GroupJobs > 4 {
		return out, fmt.Errorf("group_jobs must be within [1, 4]")
	}
	if d.Run.Seed == 0 {
		d.Run.Seed = 1
	}
	seen := map[string]bool{}
	reuse := caseReusePolicies(cases.Catalog())
	for i, selection := range d.Selections {
		if selection.Config == "" || selection.Suite == "" {
			return out, fmt.Errorf("selection %d requires config and a suite", i+1)
		}
		p := selection.Config
		if !filepath.IsAbs(p) {
			p = filepath.Join(filepath.Dir(path), p)
		}
		p, err = filepath.Abs(p)
		if err == nil {
			p, err = filepath.EvalSymlinks(p)
		}
		if err != nil {
			return out, err
		}
		selectionKey := p + "#" + selection.Suite
		if seen[selectionKey] {
			return out, fmt.Errorf("duplicate suite selection %s", selectionKey)
		}
		seen[selectionKey] = true
		var filter BatchFilter
		remaining := map[string]bool{}
		if selection.Profiles != nil {
			if len(selection.Profiles) == 0 || d.Run.Schedule != "" || selection.Cases != nil {
				return out, fmt.Errorf("selection %d requires nonempty profiles without schedule or cases", i+1)
			}
			for _, profile := range selection.Profiles {
				if profile == "" || remaining[profile] {
					return out, fmt.Errorf("selection %d invalid or duplicate profile %q", i+1, profile)
				}
				remaining[profile] = true
			}
			filter = func(profile string, _ map[string]string, _ []string) bool {
				delete(remaining, profile)
				return slices.Contains(selection.Profiles, profile)
			}
		}
		cfg, err := loadScoped(p, "", selection.Suite, env, filter, projected, nil, false)
		if err != nil {
			return out, fmt.Errorf("selection %d: %w", i+1, err)
		}
		if len(remaining) != 0 {
			return out, fmt.Errorf("selection %d unknown profiles %v", i+1, remaining)
		}
		if cfg.ConfigVersion != 4 {
			return out, fmt.Errorf("selection %d requires a version 4 suite", i+1)
		}
		if d.Run.Schedule == "global" {
			if selection.Cases != nil || len(d.Selections) < 2 {
				return out, fmt.Errorf("global schedule needs multiple complete suites")
			}
			for _, g := range cfg.Groups {
				if !managedWorkflow(g) && !(cfg.Jobs == 1 && isolatedLifecycleGroup(g)) {
					return out, fmt.Errorf("global schedule requires managed clients on an existing filesystem or isolated client-free cache groups without fixtures")
				}
			}
			cfg.Schedule = d.Run.Schedule
		} else if d.Run.Schedule != "" || selection.Cases != nil {
			if err := selectReviewed(&cfg, d.Run.Schedule, selection.Cases); err != nil {
				return out, fmt.Errorf("selection %d: %w", i+1, err)
			}
		}
		if i == 0 {
			out = cfg
			out.Groups = nil
			out.Required = map[string][]string{}
			out.GroupCandidates = map[string][]environment.GroupSpec{}
			out.GroupSources = map[string]environment.GroupSource{}
			out.TaskSources = map[string]map[string][]environment.GroupSource{}
			out.ProfileExclusions = nil
			out.ProfileSources = nil
			out.ReservedClientPorts = nil
		} else if !reflect.DeepEqual(out.EnvironmentSource, cfg.EnvironmentSource) || !reflect.DeepEqual(out.Preparation, cfg.Preparation) || !reflect.DeepEqual(out.CacheGroups, cfg.CacheGroups) || !reflect.DeepEqual(out.CachePools, cfg.CachePools) {
			return out, fmt.Errorf("selection %d has incompatible environment, cache inventory or preparation", i+1)
		}
		// Never widen an explicit serial constraint when sessions merge.
		if cfg.CaseLimitExplicit {
			if !out.CaseLimitExplicit || cfg.Jobs < out.Jobs {
				out.Jobs = cfg.Jobs
			}
			out.CaseLimitExplicit = true
		}
		// A merged report contains all selected suites' evidence.
		out.KeepReport = out.KeepReport || cfg.KeepReport || d.Run.KeepReport
		out.ReservedClientPorts = append(out.ReservedClientPorts, cfg.ReservedClientPorts...)
		out.SuiteSources = append(out.SuiteSources, cfg.SuiteSource)
		out.ProfileSources = append(out.ProfileSources, cfg.ProfileSources...)
		if out.Schedule == "ordinary" || out.Schedule == "dedicated" {
			for _, g := range cfg.Groups {
				for _, id := range g.Cases {
					for _, prior := range out.Groups {
						if slices.Contains(prior.Cases, id) {
							return out, fmt.Errorf("duplicate scheduled case %s", id)
						}
					}
				}
			}
		}
		mergeSuiteBatches(&out, cfg, selection.Suite, reuse)
	}
	if err := validatePortBudget(out); err != nil {
		return out, err
	}
	out.RunType = d.Run.Type
	out.SuiteSource = report.NewSource(path, raw)
	out.SuiteName, out.GroupName = "run-file", ""
	out.SuiteDescription = ""
	out.OutputDir, out.Timeout, out.Seed, out.GroupJobs = outputDir(d.Run.Output), timeout, d.Run.Seed, d.Run.GroupJobs
	if out.GroupJobs == 0 {
		out.GroupJobs = 1
		if d.Run.ParallelGroups {
			out.GroupJobs = automaticWidth(out.MaxGroups)
		}
	}
	resolveCaseConcurrency(&out)
	return out, nil
}

// mergeSuiteBatches accepts a fully validated selection.
func mergeSuiteBatches(out *environment.Config, cfg environment.Config, suite string, reuse batchReusePolicies) {
	// Preserve explicit session boundaries within a selection. Each pre-existing
	// batch may accept at most one source session from this selection.
	available := make([]bool, len(out.Groups))
	// A global queue preserves *each* source session, including smoke
	// repetitions, even when its resolved cases match another suite.
	if out.Schedule == "global" {
		available = nil
	}
	for j := range available {
		available[j] = true
	}
	for _, g := range cfg.Groups {
		original := g.ID
		source := cfg.GroupSources[original]
		source.Source, source.Group, source.Suite = cfg.SuiteSource, original, suite
		candidates := cfg.GroupCandidates[original]
		if len(candidates) == 0 {
			candidates = []environment.GroupSpec{g}
		}
		index := -1
		for j, eligible := range available {
			// Overlapping suites may select the exact same source session,
			// including one that owns special resources.
			previous := out.GroupSources[out.Groups[j].ID]
			sameSelectionGroup := previous.Source == source.Source && previous.Group == source.Group
			if eligible && (sameSelectionGroup || reuse.canShare(out.Groups[j], g)) && slices.EqualFunc(out.GroupCandidates[out.Groups[j].ID], candidates, SameBatchEnvironment) {
				index = j
				available[j] = false
				break
			}
		}
		if index < 0 {
			g.ID = fmt.Sprintf("%x-%s", sha256.Sum256([]byte(cfg.SuiteSource.Path+"#"+suite)), original)
			index = len(out.Groups)
			batch := g
			batch.Cases = nil
			out.Groups = append(out.Groups, batch)
			out.GroupSources[g.ID] = source
			out.GroupCandidates[g.ID] = slices.Clone(candidates)
			out.TaskSources[g.ID] = map[string][]environment.GroupSource{}
		}
		batch := &out.Groups[index]
		out.Required[batch.ID] = appendUnique(out.Required[batch.ID], cfg.Required[original])
		for _, caseID := range g.Cases {
			if len(out.TaskSources[batch.ID][caseID]) == 0 {
				batch.Cases = append(batch.Cases, caseID)
			}
			out.TaskSources[batch.ID][caseID] = append(out.TaskSources[batch.ID][caseID], source)
		}
		for i := range out.GroupCandidates[batch.ID] {
			candidate := &out.GroupCandidates[batch.ID][i]
			candidate.ID, candidate.Cases = batch.ID, batch.Cases
		}
		if excluded := cfg.ProfileExclusions[original]; len(excluded) > 0 {
			if out.ProfileExclusions == nil {
				out.ProfileExclusions = map[string][]environment.ProfileExclusion{}
			}
			out.ProfileExclusions[batch.ID] = mergeProfileExclusions(out.ProfileExclusions[batch.ID], excluded, source)
		}
	}
}

// Preserve independent reasons if two selections exclude the same case.
func mergeProfileExclusions(existing, incoming []environment.ProfileExclusion, source environment.GroupSource) []environment.ProfileExclusion {
	type key struct {
		caseID, reason string
		required       bool
	}
	index := make(map[key]int, len(existing)+len(incoming))
	for i, e := range existing {
		index[key{e.CaseID, e.Reason, e.Required}] = i
	}
	for _, e := range incoming {
		k := key{e.CaseID, e.Reason, e.Required}
		i, exists := index[k]
		if !exists {
			i = len(existing)
			index[k] = i
			existing = append(existing, environment.ProfileExclusion{CaseID: e.CaseID, Reason: e.Reason, Required: e.Required})
		}
		existing[i].Sources = append(existing[i].Sources, source)
	}
	return existing
}

// SameBatchEnvironment compares the resolved physical resources and contract.
// Use the Go values directly: redacted JSON omits overrides and credentials.
func SameBatchEnvironment(a, b environment.GroupSpec) bool {
	normalize := func(g environment.GroupSpec) environment.GroupSpec {
		g.ID, g.Cases = "", nil
		used := map[string]environment.ProfileSpec{}
		g.Clients = slices.Clone(g.Clients)
		for i, c := range g.Clients {
			if p, ok := g.Profiles[c.Profile]; ok {
				// Labels may vary between manifests. The role and its resolved
				// flags identify the launch. Keep the original label in provenance.
				used[c.Role] = p
				g.Clients[i].Profile = ""
			}
		}
		g.Profiles = used
		return g
	}
	return reflect.DeepEqual(normalize(a), normalize(b))
}

// Classify the immutable catalog once per Run, before visiting the matrix.
// Unknown or privileged cases keep their own original session.
type batchReusePolicies struct {
	ordinary map[string]bool
	fresh    map[string]bool
}

func caseReusePolicies(catalog []cases.Case) batchReusePolicies {
	policies := batchReusePolicies{ordinary: map[string]bool{}, fresh: map[string]bool{}}
	for _, c := range catalog {
		e := c.Execution
		policies.fresh[c.ID] = c.Definition.FreshClientSession
		ordinary := !c.Definition.FreshClientSession && e.JointMode == "" && len(e.CacheMembers) == 0
		for _, v := range e.Capabilities {
			if v != "cache.observe" && v != "client.subdir-mount" {
				ordinary = false
				break
			}
		}
		policies.ordinary[c.ID] = ordinary
	}
	return policies
}

func (reuse batchReusePolicies) canShare(a, b environment.GroupSpec) bool {
	if !SameBatchEnvironment(a, b) {
		return false
	}
	if len(a.Clients) == 0 || a.FilesystemLifecycle != nil && a.FilesystemLifecycle.Mode == "create" {
		return false
	}
	for _, r := range a.CacheResources {
		if r.Request.Mode == "isolated" {
			return false
		}
	}
	// A dedicated task selected by two suites still gets one entire session.
	if len(a.Cases) == 1 && slices.Equal(a.Cases, b.Cases) && reuse.fresh[a.Cases[0]] {
		return true
	}
	for _, group := range []environment.GroupSpec{a, b} {
		for _, id := range group.Cases {
			if !reuse.ordinary[id] {
				return false
			}
		}
	}
	return true
}

func appendUnique(dst, src []string) []string {
	seen := make(map[string]bool, len(dst)+len(src))
	for _, id := range dst {
		seen[id] = true
	}
	for _, value := range src {
		if !seen[value] {
			seen[value] = true
			dst = append(dst, value)
		}
	}
	return dst
}
