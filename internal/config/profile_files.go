package config

import (
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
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
		doc, b, err := readProfileFile(configPath, root, ref)
		if err != nil {
			return nil, nil, err
		}
		source := report.NewSource(ref, b)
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

// ReadProfileFile returns the validated bytes of a shared profile for a suite export.
func ReadProfileFile(configPath, ref string) ([]byte, error) {
	abs, err := filepath.Abs(configPath)
	if err != nil {
		return nil, err
	}
	configPath, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	root, err := profileRoot(configPath)
	if err != nil {
		return nil, err
	}
	_, b, err := readProfileFile(configPath, root, ref)
	return b, err
}

func readProfileFile(configPath, root, ref string) (profileFileDocument, []byte, error) {
	var doc profileFileDocument
	path, err := resolveProfilePath(configPath, root, ref)
	if err != nil {
		return doc, nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return doc, nil, err
	}
	b, err := decodeDocument(f, &doc)
	f.Close()
	if err != nil {
		return doc, nil, fmt.Errorf("profile file %q: %w", ref, err)
	}
	if doc.Version != 1 || len(doc.Profiles) == 0 {
		return doc, nil, fmt.Errorf("profile file %q requires version 1 and profiles", ref)
	}
	return doc, b, nil
}

func resolveProfilePath(configPath, root, ref string) (string, error) {
	if ref == "" || filepath.IsAbs(ref) || filepath.Clean(ref) != ref {
		return "", fmt.Errorf("invalid profile file path %q", ref)
	}
	path, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(configPath), ref))
	if err != nil {
		return "", fmt.Errorf("profile file %q: %w", ref, err)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == "." {
		return "", fmt.Errorf("profile file %q escapes profiles directory", ref)
	}
	return path, nil
}
