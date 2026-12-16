package config

import (
	"fmt"
	"go.yaml.in/yaml/v3"
	"os"
	"path/filepath"
)

func noDuplicateKeys(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i].Value
			if seen[k] {
				return fmt.Errorf("duplicate YAML key %q (line %d)", k, n.Content[i].Line)
			}
			seen[k] = true
		}
	}
	for _, child := range n.Content {
		if err := noDuplicateKeys(child); err != nil {
			return err
		}
	}
	return nil
}

func environmentRoot(path string) (string, error) {
	dir := filepath.Dir(path)
	for {
		candidate := filepath.Join(dir, "configs", "environments")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return filepath.EvalSymlinks(candidate)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("configs/environments directory not found above %s", path)
}
