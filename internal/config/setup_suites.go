package config

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"go.yaml.in/yaml/v3"
)

// Save named coverage before incompatible pairs are removed. Profiles in an
// "all" sweep are exploratory unless explicitly listed in required_profiles.
type setupOrigin struct {
	name        string
	suite       string
	description string
	subset      bool
	matrix      []environment.ProfileSource
	limits      suiteLimits
	required    map[string][]string // case ID -> required profiles
}

func (o setupOrigin) requires(id string) bool {
	return slices.Contains(o.required[id], o.name)
}

// Both v4 syntaxes resolve coverage before any session boundaries are chosen.
func expandSetupSuites(root *yaml.Node, source string) (map[string]setupOrigin, error) {
	version := mappingValue(root, "version")
	if version == nil || version.Value != "4" || version.ShortTag() != "!!int" {
		return nil, nil
	}
	singleDescription, err := lowerSingleSuite(root)
	if err != nil {
		return nil, err
	}
	rootSetups, suites := mappingValue(root, "environment_profiles"), mappingValue(root, "suites")
	if rootSetups == nil || rootSetups.Kind != yaml.MappingNode || len(rootSetups.Content) == 0 || suites == nil || suites.Kind != yaml.MappingNode || len(suites.Content) == 0 {
		return nil, fmt.Errorf("version 4 requires nonempty environment_profiles and suites mappings")
	}
	rootDefault, err := validateMatrix(root, rootSetups)
	if err != nil {
		return nil, err
	}
	if mappingValue(root, "groups") != nil || mappingValue(root, "case_sets") != nil {
		return nil, fmt.Errorf("version 4 suites use matrix, case_profiles or legacy case selection; groups and case_sets are not accepted")
	}
	groups := &yaml.Node{Kind: yaml.MappingNode}
	root.Content = append(root.Content, stringNode("groups"), groups)
	origins := map[string]setupOrigin{}
	// Read shared files once per document. Several suites may use the same
	// matrix and must see the same contents and source digest.
	type matrixScope struct {
		setups, defaultProfile *yaml.Node
		source                 []environment.ProfileSource
	}
	matrices := map[string]matrixScope{}

	for i := 0; i < len(suites.Content); i += 2 {
		name, suite := suites.Content[i].Value, suites.Content[i+1]

		description := singleDescription
		if desc := mappingValue(suite, "description"); desc != nil {
			if desc.ShortTag() != "!!str" || strings.TrimSpace(desc.Value) == "" {
				return nil, fmt.Errorf("suite %q: description must be a nonempty string", name)
			}
			description = strings.TrimSpace(desc.Value)
		}
		var subset bool
		if flag := mappingValue(suite, "subset"); flag != nil {
			if flag.ShortTag() != "!!bool" || flag.Decode(&subset) != nil {
				return nil, fmt.Errorf("suite %q: subset must be a boolean", name)
			}
		}

		// A suite may use a different shared matrix. Its "all" and "default"
		// are local to that matrix, including when profile names overlap.
		matrix := matrixScope{setups: rootSetups, defaultProfile: rootDefault}
		refs, err := topologyRefs(suite)
		if err != nil {
			return nil, fmt.Errorf("suite %q: %w", name, err)
		}
		if len(refs) > 0 {
			key := strings.Join(refs, "\x00")
			cached, ok := matrices[key]
			if !ok {
				cached.setups, cached.defaultProfile, cached.source, err = loadTopologies(refs, source)
				if err == nil {
					_, err = validateMatrix(&yaml.Node{Kind: yaml.MappingNode}, cached.setups)
				}
				if err != nil {
					return nil, fmt.Errorf("suite %q: %w", name, err)
				}
				matrices[key] = cached
			}
			matrix = cached
		}
		setups, defaultProfile := matrix.setups, matrix.defaultProfile
		if scope := mappingValue(suite, "profile_scope"); scope != nil {
			names, err := profileNames(scope, setups)
			if err != nil {
				return nil, fmt.Errorf("suite %q profile_scope: %w", name, err)
			}
			scoped := &yaml.Node{Kind: yaml.MappingNode}
			for _, n := range names {
				scoped.Content = append(scoped.Content, stringNode(n), mappingValue(setups, n))
			}
			setups = scoped
			if defaultProfile != nil && mappingValue(setups, defaultProfile.Value) == nil {
				defaultProfile = nil
			}
		}
		limits, err := parseSuiteLimits(mappingValue(suite, "run"))
		if err != nil {
			return nil, fmt.Errorf("suite %q: %w", name, err)
		}
		caseSources, err := expandCaseFiles(suite, source)
		if err != nil {
			return nil, fmt.Errorf("suite %q: %w", name, err)
		}
		matrix.source = append(slices.Clip(matrix.source), caseSources...)
		plan, err := selectCasesByProfile(suite, setups, defaultProfile)
		if err != nil {
			return nil, fmt.Errorf("suite %q: %w", name, err)
		}
		selected := &yaml.Node{Kind: yaml.SequenceNode}
		for _, setup := range plan.order {
			resource, cases := mappingValue(setups, setup), plan.cases[setup]
			id := name + "--" + setup
			sessions, err := setupSessions(id, cases, ownsClientAndCache(resource, mappingValue(root, "group_defaults")))
			if err != nil {
				return nil, err
			}
			for _, session := range sessions {
				if mappingValue(groups, session.id) != nil {
					return nil, fmt.Errorf("duplicate session %q", session.id)
				}
				fields := append([]*yaml.Node(nil), resource.Content...)
				group := &yaml.Node{Kind: yaml.MappingNode, Content: append(fields, stringNode("cases"), session.cases)}
				origins[session.id] = setupOrigin{name: setup, suite: name, description: description, subset: subset, matrix: matrix.source, limits: limits, required: plan.required}
				groups.Content = append(groups.Content, stringNode(session.id), group)
				selected.Content = append(selected.Content, stringNode(session.id))
			}
		}
		suite.Content = []*yaml.Node{stringNode("groups"), selected}
	}
	for i := len(root.Content) - 2; i >= 0; i -= 2 {
		switch root.Content[i].Value {
		case "environment_profiles", "default_profile", "baseline":
			root.Content = append(root.Content[:i], root.Content[i+2:]...)
		}
	}
	version.Value = "3"
	return origins, nil
}

// Legacy v4 resolves suite defaults and per-case overrides in matrix order.
func (p *suiteCoverage) legacyCases(suite, configs, defaultProfile *yaml.Node) error {
	list, err := suiteCaseList(suite)
	if err != nil {
		return err
	}
	if list == nil || list.Kind != yaml.SequenceNode || len(list.Content) == 0 {
		return fmt.Errorf("cases must be a nonempty list")
	}
	suiteProfiles, err := resolveProfiles(suite, configs, defaultProfile, nil)
	if err != nil {
		return err
	}
	for _, entry := range list.Content {
		id, profiles := entry, suiteProfiles
		if entry.Kind == yaml.MappingNode {
			for i := 0; i < len(entry.Content); i += 2 {
				switch key := entry.Content[i].Value; key {
				case "id", "run_on_profiles", "coverage", "required_profiles":
				default:
					return fmt.Errorf("unknown case field %q at line %d", key, entry.Line)
				}
			}
			id = mappingValue(entry, "id")
			if id == nil {
				return fmt.Errorf("case at line %d must contain id", entry.Line)
			}
			profiles, err = resolveProfiles(entry, configs, defaultProfile, &suiteProfiles)
			if err != nil {
				return fmt.Errorf("case %q: %w", id.Value, err)
			}
		}
		if err := p.addCases([]*yaml.Node{id}, profiles, mappingValue(entry, "required_profiles"), configs); err != nil {
			return fmt.Errorf("case %q: %w", id.Value, err)
		}
	}
	// The order of first appearance was not significant in legacy syntax.
	p.order = nil
	for i := 0; i < len(configs.Content); i += 2 {
		name := configs.Content[i].Value
		if p.cases[name] != nil {
			p.order = append(p.order, name)
		}
	}
	return nil
}

// An explicit list requires every named profile even if it happens to name
// the whole matrix. Only "all" allows non-required, incompatible pairs.
type profileSelection struct {
	names []string
	all   bool
}

func resolveProfiles(owner, configs, defaultProfile *yaml.Node, inherited *profileSelection) (profileSelection, error) {
	policy := mappingValue(owner, "run_on_profiles")
	legacy := mappingValue(owner, "coverage")
	if policy != nil && legacy != nil {
		return profileSelection{}, fmt.Errorf("run_on_profiles and coverage cannot both be set")
	}
	if legacy != nil {
		// Keep the original v4 syntax readable without introducing the old
		// mapping or the baseline keyword into run_on_profiles.
		policy = legacy
		if specific := mappingValue(legacy, "specific"); specific != nil && len(legacy.Content) == 2 {
			names, err := profileNames(specific, configs)
			return profileSelection{names: names}, err
		}
		if legacy.ShortTag() == "!!str" && legacy.Value == "baseline" {
			policy = stringNode("default")
		}
	} else if policy == nil {
		if inherited != nil {
			return *inherited, nil
		}
		policy = stringNode("default")
	} else if policy.Kind == yaml.SequenceNode {
		names, err := profileNames(policy, configs)
		return profileSelection{names: names}, err
	}
	if policy.ShortTag() == "!!str" {
		switch policy.Value {
		case "default":
			if defaultProfile == nil {
				return profileSelection{}, fmt.Errorf("run_on_profiles: default requires default_profile")
			}
			return profileSelection{names: []string{defaultProfile.Value}}, nil
		case "all":
			return allProfiles(configs), nil
		}
	}
	return profileSelection{}, fmt.Errorf("run_on_profiles must be default, all, or a nonempty list of environment profile names")
}

func profileNames(list, configs *yaml.Node) ([]string, error) {
	if list.Kind != yaml.SequenceNode || len(list.Content) == 0 {
		return nil, fmt.Errorf("expected a nonempty profile list")
	}
	names := make([]string, 0, len(list.Content))
	seen := map[string]bool{}
	for _, item := range list.Content {
		if item.ShortTag() != "!!str" || mappingValue(configs, item.Value) == nil || seen[item.Value] {
			return nil, fmt.Errorf("unknown or duplicate environment profile %q", item.Value)
		}
		seen[item.Value] = true
		names = append(names, item.Value)
	}
	return names, nil
}

// A client attached to an isolated cache group has the same resource lifetime
// as that cache. The executor initializes and verifies one joint case per batch.
func ownsClientAndCache(config, defaults *yaml.Node) bool {
	clients := mappingValue(config, "clients")
	if clients == nil || len(clients.Content) == 0 {
		return false
	}
	resources := mappingValue(config, "resources")
	if resources == nil {
		resources = mappingValue(defaults, "resources")
	}
	cache := mappingValue(resources, "cache")
	if cache == nil {
		return false
	}
	for i := 1; i < len(cache.Content); i += 2 {
		if mode := mappingValue(cache.Content[i], "mode"); mode != nil && mode.Value == "isolated" {
			return true
		}
	}
	return false
}

type setupSession struct {
	id    string
	cases *yaml.Node
}

// Keep adjacent ordinary cases together. An isolated case always gets its own
// session, and a later ordinary case starts a new contiguous block.
func setupSessions(base string, list *yaml.Node, dedicated bool) ([]setupSession, error) {
	var sessions []setupSession
	var shared *yaml.Node
	blocks := 0
	seen := map[string]bool{}
	for _, id := range list.Content {
		if id.ShortTag() != "!!str" || id.Value == "" || seen[id.Value] {
			return nil, fmt.Errorf("%s: invalid or duplicate case %q", base, id.Value)
		}
		seen[id.Value] = true
		if dedicated || cases.RequiresFreshClientSession(id.Value) {
			sessions = append(sessions, setupSession{base + "--" + id.Value, &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{id}}})
			shared = nil
			continue
		}
		if shared == nil {
			shared = &yaml.Node{Kind: yaml.SequenceNode}
			blocks++
			name := base
			if blocks > 1 {
				name = fmt.Sprintf("%s--block-%d", base, blocks)
			}
			sessions = append(sessions, setupSession{name, shared})
		}
		shared.Content = append(shared.Content, id)
	}
	return sessions, nil
}

// Validate external and inline matrices with the same rules, including
// profiles that no case currently selects.
func validateMatrix(root, setups *yaml.Node) (*yaml.Node, error) {
	if setups == nil || setups.Kind != yaml.MappingNode || len(setups.Content) == 0 {
		return nil, fmt.Errorf("environment_profiles requires a nonempty mapping")
	}
	defaultProfile := mappingValue(root, "default_profile")
	// Existing v4 suites and archived matrices used baseline for this field.
	if legacy := mappingValue(root, "baseline"); legacy != nil {
		if defaultProfile != nil {
			return nil, fmt.Errorf("default_profile and baseline cannot both be set")
		}
		defaultProfile = legacy
	}
	if defaultProfile != nil && (defaultProfile.ShortTag() != "!!str" || mappingValue(setups, defaultProfile.Value) == nil) {
		return nil, fmt.Errorf("default_profile must name a declared environment profile, got %q", defaultProfile.Value)
	}
	for i := 0; i < len(setups.Content); i += 2 {
		name, setup := setups.Content[i], setups.Content[i+1]
		if name.ShortTag() != "!!str" || !posix.SafeName(name.Value) || setup.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("invalid client configuration %q", name.Value)
		}
		// Check unused setup definitions too, before expansion drops them.
		if err := validateIntegerScalars(setup, reflect.TypeOf(groupDocument{}), "environment_profiles."+name.Value); err != nil {
			return nil, err
		}
		raw, err := yaml.Marshal(setup)
		if err != nil {
			return nil, err
		}
		decoder := yaml.NewDecoder(bytes.NewReader(raw))
		decoder.KnownFields(true)
		var spec groupDocument
		if err = decoder.Decode(&spec); err != nil {
			return nil, fmt.Errorf("client configuration %s: %w", name.Value, err)
		}
		for j := 0; j < len(setup.Content); j += 2 {
			switch setup.Content[j].Value {
			case "cases", "case_sets", "setup":
				return nil, fmt.Errorf("client configuration %s cannot select cases or another setup", name.Value)
			}
		}
	}
	return defaultProfile, nil
}

// Only scheduling settings vary within a file. Authorization, run type,
// output, seed and retention remain common to the entire document.
type suiteLimits struct {
	LightweightClients bool   `yaml:"lightweight_clients"`
	Timeout            string `yaml:"timeout"`
	duration           time.Duration
	ParallelGroups     *bool `yaml:"parallel_groups"`
	SerialCases        *bool `yaml:"serial_cases"`
	Jobs               *int  `yaml:"jobs"`
	GroupJobs          *int  `yaml:"group_jobs"`
}

func parseSuiteLimits(node *yaml.Node) (suiteLimits, error) {
	var l suiteLimits
	if node == nil {
		return l, nil
	}
	if node.Kind != yaml.MappingNode || len(node.Content) == 0 {
		return l, fmt.Errorf("suite run requires a nonempty mapping")
	}
	raw, err := yaml.Marshal(node)
	if err != nil {
		return l, err
	}
	if _, err = decodeDocument(bytes.NewReader(raw), &l); err != nil {
		return l, err
	}
	if mappingValue(node, "timeout") != nil {
		l.duration, err = time.ParseDuration(l.Timeout)
		if err != nil || l.duration <= 0 {
			return l, fmt.Errorf("suite run.timeout must be positive")
		}
	}
	for key, n := range map[string]*int{"jobs": l.Jobs, "group_jobs": l.GroupJobs} {
		if mappingValue(node, key) != nil && (n == nil || *n < 1 || *n > 4) {
			return l, fmt.Errorf("suite run.%s must be within [1, 4]", key)
		}
	}
	return l, nil
}
