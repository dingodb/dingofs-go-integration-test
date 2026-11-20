package config

import (
	"bytes"
	"crypto/sha256"
	"dingofs-test/internal/environment"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// decodeDocument is the only run-configuration decoder. Version is an identity,
// not a dispatch to legacy parsers.
func decodeDocument(r io.Reader, target any) ([]byte, error) {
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
	switch target.(type) {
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
	if err = validateIntegerScalars(node.Content[0], reflect.TypeOf(target), "config"); err != nil {
		return nil, err
	}
	d = yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err = d.Decode(target); err != nil {
		return nil, err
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
	var doc document
	var zero environment.Config
	b, err := decodeDocument(r, &doc)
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
		envFile, source, err = readEnvironment(external)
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
		var env environmentFileDocument
		raw, err := decodeDocument(f, &env)
		f.Close()
		if err != nil {
			return zero, doc, err
		}
		if err = adaptEnvironmentLayout(&env); err != nil {
			return zero, doc, err
		}
		if env.Version != nil && *env.Version != 1 {
			return zero, doc, fmt.Errorf("unsupported environment version %d: omit version or use legacy version 1", *env.Version)
		}
		if env.Environment == nil {
			return zero, doc, fmt.Errorf("environment file requires environment")
		}
		envFile = &env
		doc.Environment, doc.CacheGroups = env.Environment, env.CacheGroups
		doc.CacheGroupBindings = env.CacheGroupBindings
		doc.CacheNodes, doc.CachePools = env.CacheNodes, env.CachePools
		source = environment.ProfileSource{Path: ref, SHA256: fmt.Sprintf("%x", sha256.Sum256(raw))}
	}
	if err := expandGroupResourceDefaults(b, &doc); err != nil {
		return zero, doc, err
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
	cfg.GroupCandidates = map[string][]environment.GroupSpec{}
	for _, group := range cfg.Groups {
		cfg.GroupCandidates[group.ID] = []environment.GroupSpec{group}
	}
	if envFile != nil {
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
	}
	cfg.EnvironmentSource = source
	if path != "" {
		cfg.SuiteSource = environment.ProfileSource{Path: path, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))}
	}
	return cfg, doc, nil
}

// LoadSelectionFile validates the entire document before selecting a group or
// suite. Selection does not conceal invalid definitions elsewhere in the file.
func LoadSelectionFile(path, groupName, suiteName string) (environment.Config, error) {
	return LoadSelectionEnvironmentFile(path, groupName, suiteName, "")
}
func LoadSelectionEnvironmentFile(path, groupName, suiteName, external string) (environment.Config, error) {
	var zero environment.Config
	if (groupName == "") == (suiteName == "") {
		return zero, fmt.Errorf("exactly one nonempty --group or --suite is required with --config")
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
	cfg, doc, err := loadResolvedEnvironment(f, real, external)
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
		if suite.Output != "" {
			cfg.OutputDir = suite.Output
		}
	} else {
		cfg.GroupName = groupName
	}
	byName := map[string]environment.GroupSpec{}
	for _, g := range cfg.Groups {
		byName[g.ID] = g
	}
	allCandidates := cfg.GroupCandidates
	cfg.GroupCandidates = map[string][]environment.GroupSpec{}
	cfg.Groups = nil
	cfg.Required = map[string][]string{}
	for _, name := range names {
		g, ok := byName[name]
		if !ok {
			return zero, fmt.Errorf("unknown group %q", name)
		}
		cfg.Groups = append(cfg.Groups, g)
		cfg.GroupCandidates[name] = allCandidates[name]
		cfg.Required[name] = append([]string(nil), g.Cases...)
	}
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
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if node.Tag == "!!null" {
		return nil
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
				if err := validateIntegerScalars(node.Content[i+1], ft, path+"."+name); err != nil {
					return err
				}
			}
		}
	case reflect.Map:
		if node.Kind != yaml.MappingNode {
			return nil
		}
		for i := 0; i < len(node.Content); i += 2 {
			if err := validateIntegerScalars(node.Content[i+1], typ.Elem(), path+"."+node.Content[i].Value); err != nil {
				return err
			}
		}
	case reflect.Slice:
		if node.Kind != yaml.SequenceNode {
			return nil
		}
		for i, child := range node.Content {
			if err := validateIntegerScalars(child, typ.Elem(), fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	}
	return nil
}
