package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"dingofs-test/internal/configfile"
	"go.yaml.in/yaml/v3"
)

type ArchivedFile struct {
	Path   string         `json:"path"`
	SHA256 string         `json:"sha256"`
	Source *ProfileSource `json:"source,omitempty"`
}

var confidential = regexp.MustCompile(`(?i)password|passwd|secret|credential|token|authorization|cookie|access[_-]?key|s3[._-](ak|sk)\b|api[_-]?key|private[_-]?key|ssh[_-]?key|base_config_overrides|^adapter$|^env$|://|-----BEGIN`)

// Only explicitly public numeric and logging values can cross a worker boundary.
func publicTuningMap(value any) bool {
	flags, ok := value.(map[string]any)
	if !ok {
		return false
	}
	for key, v := range flags {
		if !configfile.PublicTuning(key, fmt.Sprint(v)) {
			return false
		}
	}
	return true
}

// YAML is parsed a second time from the exact bytes that were validated,
// never reopened via a path. Drop comments, aliases and arbitrary commands.
func scrub(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			if k == "conf" || k == "base_config_overrides" {
				if !publicTuningMap(child) {
					x[k] = "[REDACTED]"
				}
				continue
			}
			if confidential.MatchString(k) {
				x[k] = "[REDACTED]"
			} else {
				x[k] = scrub(child)
			}
		}
	case map[any]any:
		// Numeric map keys are permitted in some topology declarations.
		for k, child := range x {
			if k == "conf" || confidential.MatchString(fmt.Sprint(k)) {
				x[k] = "[REDACTED]"
			} else {
				x[k] = scrub(child)
			}
		}
	case []any:
		for i, child := range x {
			x[i] = scrub(child)
		}
	case string:
		if confidential.MatchString(x) {
			return "[REDACTED]"
		}
	}
	return v
}

func NewSource(path string, raw []byte) ProfileSource {
	src := ProfileSource{Path: path, SHA256: fmt.Sprintf("%x", sha256.Sum256(raw))}
	var doc any
	if yaml.Unmarshal(raw, &doc) == nil {
		if b, err := yaml.Marshal(scrub(doc)); err == nil {
			src.archive = string(b)
		}
	}
	return src
}

// CommandLine retains only the runner's parsed CLI arguments. Never append
// environment variables, secret file contents or transport credentials.
func CommandLine(args []string) string {
	words := []string{"dingofs-test-runner"}
	for _, arg := range args {
		if confidential.MatchString(arg) || strings.ContainsAny(arg, "\r\n") {
			arg = "[REDACTED]"
		}
		words = append(words, "'"+strings.ReplaceAll(arg, "'", "'\\''")+"'")
	}
	return strings.Join(words, " ")
}

func (r *Report) ArchiveInputs(dir, command string, sources map[string][]ProfileSource) error {
	if command != "" {
		if err := AtomicWrite(dir, "command.txt", []byte(command+"\n")); err != nil {
			return err
		}
	}
	save := func(path string, data []byte, src *ProfileSource) error {
		parent := filepath.Join(dir, filepath.Dir(path))
		if err := os.MkdirAll(parent, 0700); err != nil {
			return err
		}
		if err := AtomicWrite(parent, filepath.Base(path), data); err != nil {
			return err
		}
		r.ConfigFiles = append(r.ConfigFiles, ArchivedFile{Path: path, SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), Source: src})
		return nil
	}
	for _, kind := range []string{"environment", "run", "suites", "profiles", "context"} {
		files := sources[kind]
		sort.Slice(files, func(i, j int) bool {
			if files[i].Path == files[j].Path {
				return files[i].SHA256 < files[j].SHA256
			}
			return files[i].Path < files[j].Path
		})
		n := 0
		for i, src := range files {
			if src.Path == "" || i > 0 && src == files[i-1] {
				continue
			}
			if src.archive == "" {
				return fmt.Errorf("cannot archive validated %s configuration", kind)
			}
			n++
			name := "configs/" + kind + ".yaml"
			if kind == "suites" || kind == "profiles" {
				name = fmt.Sprintf("configs/%s/%02d-%s.yaml", kind, n, component(strings.TrimSuffix(filepath.Base(src.Path), filepath.Ext(src.Path))))
			}
			if err := save(name, []byte(src.archive), &src); err != nil {
				return err
			}
		}
	}
	// These are compiled case definitions from the running binary. The
	// checkout on disk may differ from that binary.
	seen := map[string]bool{}
	for _, c := range r.Cases {
		if seen[c.ID] || c.DefinitionSnapshot == nil {
			continue
		}
		seen[c.ID] = true
		doc := map[string]any{"id": c.ID, "version": c.CaseDefinitionVersion, "definition_sha256": c.CaseDefinitionSHA256, "contract_sha256": c.CaseContractSHA256, "definition": c.DefinitionSnapshot}
		data, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		if err = save("configs/cases/"+component(c.ID)+".json", data, nil); err != nil {
			return err
		}
	}
	data, err := json.Marshal(map[string]any{"groups": r.EffectiveGroups, "profiles": r.EffectiveProfiles, "seed": r.Seed, "selection_digest": r.SelectionDigest})
	if err != nil {
		return err
	}
	var doc any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err = decoder.Decode(&doc); err != nil {
		return err
	}
	data, err = json.MarshalIndent(scrub(doc), "", "  ")
	if err != nil {
		return err
	}
	return save("configs/effective-config.json", data, nil)
}

// PortableYAML returns the parsed, comment-free source only when it contains
// no confidential fields. Credential-bearing inventories stay on the controller.
func (s ProfileSource) PortableYAML() ([]byte, error) {
	if s.archive == "" || strings.Contains(s.archive, "[REDACTED]") {
		return nil, fmt.Errorf("cannot transfer confidential or unavailable input %s", s.Path)
	}
	return []byte(s.archive), nil
}
