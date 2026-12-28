package config

import (
	"bytes"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// decodeDocument validates one source document before lowering suite syntax.
func decodeDocument(r io.Reader, target any) ([]byte, error) {
	return decodeDocumentAt(r, target, "")
}

func decodeDocumentAt(r io.Reader, target any, path string) ([]byte, error) {
	return decodeWithDefaults(r, target, path, nil)
}

func decodeWithDefaults(r io.Reader, target any, path string, dev *Development) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, (1<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(b) > 1<<20 {
		return nil, fmt.Errorf("config exceeds 1 MiB")
	}
	var node yaml.Node
	d := yaml.NewDecoder(bytes.NewReader(b))
	if err = d.Decode(&node); err != nil {
		return nil, err
	}
	if err = inspect(&node); err != nil {
		return nil, err
	}
	if err = noDuplicateKeys(&node); err != nil {
		return nil, err
	}
	if len(node.Content) != 1 || node.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("config requires a mapping")
	}
	dst := target
	file, inventory := target.(*environmentFileDocument)
	var v3 inventoryV3File
	var v4 inventoryV4File
	if inventory {
		file.origin = mappingValue(node.Content[0], "environment")
		v := mappingValue(node.Content[0], "version")
		var number int
		if v != nil && v.ShortTag() == "!!int" && v.Decode(&number) == nil {
			switch number {
			case 3:
				dst = &v3
			case 4, 5:
				dst = &v4
			}
		}
	}
	switch dst.(type) {
	case *document, *environmentFileDocument:
		if err = rejectLegacyEnvironmentLayout(node.Content[0]); err != nil {
			return nil, err
		}
	}
	if env := mappingValue(node.Content[0], "environment"); env != nil && mappingValue(env, "control_tool") != nil {
		return nil, fmt.Errorf("environment.control_tool is removed; configure environment.dingo_binary with the native dingo executable (custom control adapters are not supported)")
	}
	var extra yaml.Node
	if err = d.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("exactly one YAML document required")
	}
	if dst == &v4 && mappingValue(file.origin, "deployment_ref") != nil {
		if err = expandDeployment(file.origin, path); err != nil {
			return nil, err
		}
		b, err = yaml.Marshal(&node)
		if err != nil {
			return nil, err
		}
	}
	input := b
	if doc, ok := target.(*document); ok {
		doc.clientConfigSources, err = expandClientConfigFile(node.Content[0], path)
		if err != nil {
			return nil, err
		}
		doc.setupNames, err = expandSetupSuites(node.Content[0], path)
		if err != nil {
			return nil, err
		}
		changed, err := expandInlineRuns(node.Content[0])
		if err != nil {
			return nil, err
		}
		if changed || doc.setupNames != nil {
			input, err = yaml.Marshal(&node)
			if err != nil {
				return nil, err
			}
		}
	}
	if err = validateYAMLFields(node.Content[0], reflect.TypeOf(dst), "config", dst == &v3 || dst == &v4); err != nil {
		return nil, err
	}
	d = yaml.NewDecoder(bytes.NewReader(input))
	d.KnownFields(true)
	if err = d.Decode(dst); err != nil {
		return nil, err
	}
	if doc, ok := dst.(*document); ok && doc.ReferenceEnvironment != "" && !validReferenceEnvironment(doc.ReferenceEnvironment) {
		return nil, fmt.Errorf("reference_environment must be a YAML filename in configs/environments")
	}
	if dst == &v4 {
		if err = v4.lower(file, &v3, path); err != nil {
			return nil, err
		}

		file.scenarios = true
		dst = &v3
	}
	if dst == &v3 {
		if dev != nil {
			dev.defaultsFor(v3.Environment)
		}
		if err := v3.normalize(file, path); err != nil {
			return nil, err
		}
	}
	return b, nil
}

func rejectLegacyEnvironmentLayout(root *yaml.Node) error {
	if mappingValue(root, "client_slots") != nil {
		return fmt.Errorf("client_slots is removed; declare environment.clients.instances and select same-name clients in each group")
	}
	topLevel := map[string]string{
		"hosts": "environment.hosts", "clients": "environment.clients.instances",
		"preparation":  "environment.preparation",
		"remote_cache": "environment.remote_cache", "cache": "environment.remote_cache",
		"cache_groups": "environment.remote_cache", "cache_group_bindings": "environment.remote_cache",
		"cache_nodes": "environment.remote_cache", "cache_pools": "environment.remote_cache",
		"borrowed_groups": "environment.remote_cache.borrowed_groups",
		"isolated_pools":  "environment.remote_cache.isolated_pools",
	}
	for old, destination := range topLevel {
		if mappingValue(root, old) != nil {
			return fmt.Errorf("%s is removed; move it to %s", old, destination)
		}
	}
	env := mappingValue(root, "environment")
	legacyDefaults := map[string]string{
		"client_binary": "binary", "client_base_config": "base_config",
		"work_root": "work_root", "remote_helper": "remote_helper",
		"client_runtime": "runtime", "lifecycle": "lifecycle",
	}
	for old, field := range legacyDefaults {
		if mappingValue(env, old) != nil {
			return fmt.Errorf("environment.%s is removed; move it to environment.clients.settings.%s", old, field)
		}
	}
	clients := mappingValue(env, "clients")
	if mappingValue(clients, "defaults") != nil {
		return fmt.Errorf("environment.clients.defaults is removed; move it to environment.clients.settings")
	}
	if mappingValue(clients, "mounts") != nil {
		return fmt.Errorf("environment.clients.mounts is removed; move it to environment.clients.instances")
	}
	for _, field := range []string{"binary", "base_config", "work_root", "remote_helper", "runtime", "lifecycle"} {
		if mappingValue(clients, field) != nil {
			return fmt.Errorf("environment.clients.%s is removed; move it to environment.clients.settings.%s", field, field)
		}
	}
	return nil
}

func loadResolved(r io.Reader, path string) (environment.Config, document, error) {
	return loadResolvedEnvironment(r, path, "")
}
func loadResolvedEnvironment(r io.Reader, path, external string) (environment.Config, document, error) {
	return loadEnvironmentSelection(r, path, external, "", "", nil, nil, nil, false, nil)
}
func loadEnvironmentSelection(r io.Reader, path, external, groupName, suiteName string, match BatchFilter, projected []byte, dev *Development, borrowed bool, draft *cases.Draft) (environment.Config, document, error) {
	doc := document{draft: draft}
	var zero environment.Config
	b, err := decodeDocumentAt(r, &doc, path)
	if err != nil {
		return zero, doc, err
	}
	inlineEnvironment := &environmentFileDocument{Environment: doc.Environment}
	if err = adaptEnvironmentLayout(inlineEnvironment); err != nil {
		return zero, doc, err
	}
	doc.Environment = inlineEnvironment.Environment
	doc.CacheGroups, doc.CacheGroupBindings = inlineEnvironment.CacheGroups, inlineEnvironment.CacheGroupBindings
	doc.CacheNodes, doc.CachePools = inlineEnvironment.CacheNodes, inlineEnvironment.CachePools
	if doc.Version != 3 {
		return zero, doc, fmt.Errorf("run config requires version 3; migrate legacy groups/scenarios to the unified groups format")
	}
	if external == "" && (doc.Environment == nil) == (doc.EnvironmentFile == "") {
		return zero, doc, fmt.Errorf("exactly one of environment or environment_file is required")
	}
	var source environment.ProfileSource
	var envFile *environmentFileDocument
	if doc.Environment != nil {
		envFile = inlineEnvironment
	}
	if external != "" {
		var err error
		if projected != nil {
			envFile, source, err = decodeEnvironment(bytes.NewReader(projected), external)
		} else {
			envFile, source, err = readWithDefaults(external, dev)
		}
		if err != nil {
			return zero, doc, err
		}
		doc.Environment, doc.CacheGroups, doc.EnvironmentFile = envFile.Environment, envFile.CacheGroups, ""
		doc.CacheGroupBindings = envFile.CacheGroupBindings
		doc.CacheNodes, doc.CachePools = envFile.CacheNodes, envFile.CachePools
	}
	if ref := doc.EnvironmentFile; ref != "" {
		if path == "" || filepath.IsAbs(ref) || filepath.Clean(ref) != ref {
			return zero, doc, fmt.Errorf("environment_file requires a config path and a clean relative reference")
		}
		target, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(path), ref))
		if err != nil {
			return zero, doc, err
		}
		root, err := environmentRoot(path)
		if err != nil {
			return zero, doc, err
		}
		rel, err := filepath.Rel(root, target)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return zero, doc, fmt.Errorf("environment_file escapes configs/environments")
		}
		f, err := os.Open(target)
		if err != nil {
			return zero, doc, err
		}
		env, src, err := decodeEnvironment(f, target)
		f.Close()
		if err != nil {
			return zero, doc, err
		}
		src.Path = ref
		envFile, source = env, src
		doc.Environment, doc.CacheGroups = env.Environment, env.CacheGroups
		doc.CacheGroupBindings = env.CacheGroupBindings
		doc.CacheNodes, doc.CachePools = env.CacheNodes, env.CachePools
	}
	if err := expandGroupResourceDefaults(b, &doc, path); err != nil {
		return zero, doc, err
	}
	if doc.setupNames != nil && (suiteName != "" || groupName != "") {
		if err := doc.selectEnvironmentScope(suiteName, groupName, match); err != nil {
			return zero, doc, err
		}
	}
	// A borrowed mount uses the public case order without the formal site's
	// directory or permission grants. Never change native or regression scopes.
	if borrowed {
		for key, g := range doc.Groups {
			g.TestSubdir = ""
			g.CrossHostPermissions = nil
			doc.Groups[key] = g
		}
	}
	// Resolve shared cache sources before resolving each group's clients.
	if envFile != nil {
		if err := resolveCacheNodeHosts(envFile); err != nil {
			return zero, doc, err
		}
		if err := resolveMemberConfigHosts(envFile); err != nil {
			return zero, doc, err
		}
	}
	if envFile != nil {
		if err := bindEnvironment(&doc, envFile); err != nil {
			return zero, doc, err
		}
	}
	cfg, err := validateDocument(doc, path)
	if err != nil {
		return zero, doc, err
	}
	if envFile != nil && envFile.budget != nil {
		cfg.MaxGroups, cfg.MaxCasesPerGroup = envFile.budget.Groups, envFile.budget.Cases
	}
	limitConcurrency(&cfg)
	cfg.GroupCandidates = map[string][]environment.GroupSpec{}
	for _, group := range cfg.Groups {
		cfg.GroupCandidates[group.ID] = []environment.GroupSpec{group}
	}
	if envFile != nil {
		cfg.Deployment = envFile.deployment
		cfg.Preparation = envFile.Preparation
		if cfg.Preparation != nil {
			for _, pool := range cfg.CachePools {
				if pool.ClusterID != cfg.Preparation.ClusterID {
					return zero, doc, fmt.Errorf("cache pool %s cluster_id differs from preparation", pool.Name)
				}
			}
		}
	}
	if doc.Environment.ClientRuntime != nil {
		reserved := map[int]bool{}
		for _, g := range cfg.Groups {
			for _, c := range g.Clients {
				if c.DummyServerPort > 0 {
					reserved[c.DummyServerPort] = true
				}
			}
		}
		if envFile != nil {
			for _, p := range reservedInventoryPorts(envFile.Environment, "") {
				reserved[p] = true
			}
			for _, c := range envFile.Clients {
				if c.DummyServerPort != nil {
					reserved[*c.DummyServerPort] = true
				}
			}
		}
		for p := range reserved {
			cfg.ReservedClientPorts = append(cfg.ReservedClientPorts, p)
		}
		sort.Ints(cfg.ReservedClientPorts)
		if err := validatePortBudget(cfg); err != nil {
			return zero, doc, err
		}
	}
	cfg.EnvironmentSource = source
	if path != "" {
		cfg.SuiteSource = report.NewSource(path, b)
	}
	if doc.setupNames != nil {
		// Profile filters deliberately retain excluded pairs for the runner's
		// coverage report. A partial matrix cannot satisfy whole-suite checks.
		if match == nil {
			if err := validateMinimumSuiteCoverage(cfg, doc); err != nil {
				return zero, doc, err
			}
		}
		cfg.ConfigVersion = 4
	}
	return cfg, doc, nil
}

// LoadSelectionFile validates definitions across the file. V4 resolves the
// environment only for the requested suite. ValidateFile binds every suite.
func LoadSelectionFile(path, groupName, suiteName string) (environment.Config, error) {
	return LoadSelectionEnvironmentFile(path, groupName, suiteName, "")
}
func LoadSelectionEnvironmentFile(path, groupName, suiteName, external string) (environment.Config, error) {
	return LoadScopedSelection(path, groupName, suiteName, external, nil)
}

// BatchFilter decides which v4 batches require resources before environment
// binding. The runner still filters individual tasks and records exclusions.
type BatchFilter func(profile string, presets map[string]string, ids []string) bool

func LoadScopedSelection(path, groupName, suiteName, external string, match BatchFilter) (environment.Config, error) {
	return LoadScopedEnvironment(path, groupName, suiteName, external, match, nil)
}

// LoadScopedEnvironment also supports an in-memory snapshot for worker preflight.
func LoadScopedEnvironment(path, groupName, suiteName, external string, match BatchFilter, projected []byte) (environment.Config, error) {
	return loadScoped(path, groupName, suiteName, external, match, projected, nil, false)
}

func loadScoped(path, groupName, suiteName, external string, match BatchFilter, projected []byte, dev *Development, borrowed bool) (environment.Config, error) {
	var zero environment.Config
	if (groupName == "") == (suiteName == "") {
		return zero, fmt.Errorf("exactly one group or suite selection is required")
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return zero, err
	}
	f, err := os.Open(real)
	if err != nil {
		return zero, err
	}
	defer f.Close()
	return loadScopedReader(f, real, groupName, suiteName, external, match, projected, dev, borrowed, nil)
}

func loadScopedReader(f io.Reader, real, groupName, suiteName, external string, match BatchFilter, projected []byte, dev *Development, borrowed bool, draft *cases.Draft) (environment.Config, error) {
	var zero environment.Config
	cfg, doc, err := loadEnvironmentSelection(f, real, external, groupName, suiteName, match, projected, dev, borrowed, draft)
	if err != nil {
		return zero, err
	}
	names := []string{groupName}
	if suiteName != "" {
		suite, ok := doc.Suites[suiteName]
		if !ok {
			return zero, fmt.Errorf("unknown suite %q", suiteName)
		}
		names = suite.Groups
		cfg.SuiteName = suiteName
		cfg.SuiteDescription = doc.setupNames[names[0]].description
		if suite.Output != "" {
			cfg.OutputDir = suite.Output
		}
	} else {
		cfg.GroupName = groupName
	}
	// Apply validated overrides after checking the file-level defaults.
	if doc.setupNames != nil {
		limits := doc.setupNames[names[0]].limits
		applySuiteConcurrency(&cfg, doc, limits)
		if limits.duration > 0 {
			cfg.Timeout = limits.duration
		}
	}
	byName := map[string]environment.GroupSpec{}
	for _, g := range cfg.Groups {
		byName[g.ID] = g
	}
	allExclusions := cfg.ProfileExclusions
	cfg.ProfileExclusions = nil
	allCandidates := cfg.GroupCandidates
	cfg.GroupCandidates = map[string][]environment.GroupSpec{}
	cfg.Groups = nil
	cfg.Required = map[string][]string{}
	for _, name := range names {
		g, ok := byName[name]
		if !ok {
			return zero, fmt.Errorf("unknown group %q", name)
		}
		if setup := doc.setupNames[name].name; setup != "" {
			if cfg.GroupSources == nil {
				cfg.GroupSources = map[string]environment.GroupSource{}
			}
			cfg.GroupSources[name] = environment.GroupSource{Source: cfg.SuiteSource, Group: name, Suite: suiteName, EnvironmentProfile: setup}
		}
		if exclusions := allExclusions[name]; len(exclusions) > 0 {
			if cfg.ProfileExclusions == nil {
				cfg.ProfileExclusions = map[string][]environment.ProfileExclusion{}
			}
			for _, excluded := range exclusions {
				excluded.Sources = cfg.CaseSources(name, excluded.CaseID)
				cfg.ProfileExclusions[name] = append(cfg.ProfileExclusions[name], excluded)
			}
		}
		cfg.Groups = append(cfg.Groups, g)
		cfg.GroupCandidates[name] = allCandidates[name]
		if doc.setupNames[name].limits.LightweightClients {
			cfg.Groups[len(cfg.Groups)-1].LightweightClients = true
			for i := range cfg.GroupCandidates[name] {
				cfg.GroupCandidates[name][i].LightweightClients = true
			}
		}
		cfg.Required[name] = append([]string(nil), g.Cases...)
	}
	resolveCaseConcurrency(&cfg)
	return cfg, nil
}
func LoadGroupFile(path, name string) (environment.Config, error) {
	return LoadSelectionFile(path, name, "")
}
func LoadSuiteFile(path, name string) (environment.Config, error) {
	return LoadSelectionFile(path, "", name)
}

// yaml.v3 converts floats to integer destinations by truncation. Check the
// original scalar tag before decoding so version, port and budget identities
// cannot silently change. Omitted/null optional fields retain their defaults.
func validateIntegerScalars(node *yaml.Node, typ reflect.Type, path string) error {
	return validateYAMLFields(node, typ, path, false)
}

// Locate invalid inventory input on the original tree. A typed decoder may
// include literal values in shape errors, so report paths before decoding.
func validateYAMLFields(node *yaml.Node, typ reflect.Type, path string, strict bool) error {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if node.Tag == "!!null" {
		// An omitted Run filter selects every existing pair. An explicit null
		// must never expand the selection by bypassing UnmarshalYAML.
		if strict || typ == reflect.TypeFor[MatrixNames]() {
			return fmt.Errorf("%s (line %d) cannot be null, omit unused fields", path, node.Line)
		}
		return nil
	}
	if strict && reflect.PointerTo(typ).Implements(reflect.TypeFor[yaml.Unmarshaler]()) {
		return nil // The custom decoder owns this subtree, e.g. base_config_overrides.
	}
	if strict {
		switch typ.Kind() {
		case reflect.Struct, reflect.Map:
			if node.Kind != yaml.MappingNode {
				return fmt.Errorf("%s (line %d) requires a mapping", path, node.Line)
			}
		case reflect.Slice:
			if node.Kind != yaml.SequenceNode {
				return fmt.Errorf("%s (line %d) requires a sequence", path, node.Line)
			}
		case reflect.String:
			if node.Kind != yaml.ScalarNode {
				return fmt.Errorf("%s (line %d) requires a scalar", path, node.Line)
			}
		}
	}
	switch typ.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!int" {
			return fmt.Errorf("%s (line %d) requires an integer", path, node.Line)
		}
	case reflect.Struct:
		if node.Kind != yaml.MappingNode {
			return nil
		} // The typed decoder reports shape errors.
		fields := map[string]reflect.Type{}
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			tag := strings.Split(f.Tag.Get("yaml"), ",")[0]
			if tag != "-" {
				fields[tag] = f.Type
			}
		}
		for i := 0; i < len(node.Content); i += 2 {
			name := node.Content[i].Value
			if ft, ok := fields[name]; ok {
				if err := validateYAMLFields(node.Content[i+1], ft, path+"."+name, strict); err != nil {
					return err
				}
			} else if strict {
				return fmt.Errorf("%s.%s (line %d): unknown field in environment v3/v4/v5", path, name, node.Content[i].Line)
			}
		}
	case reflect.Map:
		if node.Kind != yaml.MappingNode {
			return nil
		}
		for i := 0; i < len(node.Content); i += 2 {
			if err := validateYAMLFields(node.Content[i+1], typ.Elem(), path+"."+node.Content[i].Value, strict); err != nil {
				return err
			}
		}
	case reflect.Slice:
		if node.Kind != yaml.SequenceNode {
			return nil
		}
		for i, child := range node.Content {
			if err := validateYAMLFields(child, typ.Elem(), fmt.Sprintf("%s[%d]", path, i), strict); err != nil {
				return err
			}
		}
	}
	return nil
}

// Keep references strict, but do not require a third client, a borrowed cache
// or a fault pool just because a sibling suite happens to use it.
func (doc *document) selectEnvironmentScope(suite, group string, match BatchFilter) error {
	if err := doc.validateSelectionReferences(); err != nil {
		return err
	}
	if group != "" {
		origin, ok := doc.setupNames[group]
		if !ok {
			return fmt.Errorf("unknown group %q", group)
		}
		suite = origin.suite
	}
	selection, ok := doc.Suites[suite]
	if !ok {
		return fmt.Errorf("unknown suite %q", suite)
	}
	doc.referencedPresets = map[string]bool{}
	hasManaged := false
	for name, g := range doc.Groups {
		if _, err := doc.groupCases(name); err != nil {
			return fmt.Errorf("group %s: %w", name, err)
		}
		if len(g.Clients) > 0 && (g.Mode == "managed" || g.Mode == "" && doc.Environment.Mode == "managed") {
			hasManaged = true
		}
		for _, client := range g.Clients {
			if client.Profile != "" {
				doc.referencedPresets[client.Profile] = true
			}
		}
	}
	groups := make(map[string]groupDocument, len(selection.Groups))
	var selected []string
	attachedOnly := true
	for _, name := range selection.Groups {
		g := doc.Groups[name]
		if match != nil {
			presets := make(map[string]string, len(g.Clients))
			for role, client := range g.Clients {
				presets[role] = client.Profile
			}
			if !match(doc.setupNames[name].name, presets, g.Cases) {
				continue
			}
		}
		selected = append(selected, name)
		// Once the managed sibling has been filtered out, an inherited
		// attached mode still needs the same projection as an explicit one.
		if hasManaged && g.Mode == "" && doc.Environment.Mode == "attached" {
			g.Mode = "attached"
		}
		groups[name] = g
		attachedOnly = attachedOnly && g.Mode == "attached"
	}
	if len(selected) == 0 {
		return fmt.Errorf("suite %q has no tasks matching the requested filters", suite)
	}
	// A mixed inventory may declare resources exclusively for the unselected
	// managed batches. A purely attached document must still reject them.
	if attachedOnly && hasManaged {
		doc.Environment.Filesystem = nil
		doc.Environment.ClientRuntime = nil
	}
	selection.Groups = selected
	doc.Groups = groups
	doc.Suites = map[string]suiteDocument{suite: selection}
	return nil
}
