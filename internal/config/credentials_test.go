package config

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// Scan the tree, including unused routes and example templates, without
// putting a value from the file into test output.
func TestSharedConfigsHaveNoInlineSSHPasswords(t *testing.T) {
	err := filepath.WalkDir("../../configs", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || (!strings.HasSuffix(path, ".yaml") && !strings.HasSuffix(path, ".yml")) {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		decoder := yaml.NewDecoder(f)
		var inspect func(*yaml.Node)
		inspect = func(n *yaml.Node) {
			if n.Kind == yaml.MappingNode {
				for i := 0; i < len(n.Content); i += 2 {
					if n.Content[i].Value == "ssh_password" && n.Content[i+1].Value != "" {
						t.Errorf("%s:%d: inline SSH password in shared configuration", path, n.Content[i].Line)
					}
				}
			}
			for _, child := range n.Content {
				inspect(child)
			}
		}
		for {
			var doc yaml.Node
			err := decoder.Decode(&doc)
			if err == io.EOF {
				return nil
			}
			if err != nil {
				t.Errorf("%s: invalid configuration", path)
				return nil
			}
			inspect(&doc)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
