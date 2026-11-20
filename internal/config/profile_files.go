package config

import (
	"crypto/sha256"
	"dingofs-test/internal/environment"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type profileFileDocument struct {
	Version  int                        `yaml:"version"`
	Profiles map[string]profileDocument `yaml:"profiles"`
}

func LoadFile(path string) (environment.Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return environment.Config{}, err
	}
	defer f.Close()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return environment.Config{}, err
	}
	return load(f, real)
}

func profileRoot(configPath string) (string, error) {
	dir := filepath.Dir(configPath)
	for {
		candidate := filepath.Join(dir, "profiles")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return filepath.EvalSymlinks(candidate)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("profiles directory not found above %s", configPath)
}

func loadProfiles(configPath string, refs []string) (map[string]profileDocument, map[string]environment.ProfileSource, error) {
	root, err := profileRoot(configPath)
	if err != nil {
		return nil, nil, err
	}
	profiles := make(map[string]profileDocument)
	sources := make(map[string]environment.ProfileSource)
	for _, ref := range refs {
		if ref == "" || filepath.IsAbs(ref) || filepath.Clean(ref) != ref {
			return nil, nil, fmt.Errorf("invalid profile file path %q", ref)
		}
		path, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(configPath), ref))
		if err != nil {
			return nil, nil, fmt.Errorf("profile file %q: %w", ref, err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == "." {
			return nil, nil, fmt.Errorf("profile file %q escapes profiles directory", ref)
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, nil, err
		}
		var doc profileFileDocument
		b, err := decodeDocument(f, &doc)
		f.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("profile file %q: %w", ref, err)
		}
		if doc.Version != 1 || len(doc.Profiles) == 0 {
			return nil, nil, fmt.Errorf("profile file %q requires version 1 and profiles", ref)
		}
		source := environment.ProfileSource{Path: ref, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))}
		for name, p := range doc.Profiles {
			if prior, ok := sources[name]; ok {
				return nil, nil, fmt.Errorf("duplicate profile %q in %s and %s", name, prior.Path, ref)
			}
			profiles[name] = p
			sources[name] = source
		}
	}
	return profiles, sources, nil
}
