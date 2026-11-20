package report

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func AtomicWrite(dir, name string, b []byte) error {
	f, err := os.CreateTemp(dir, ".artifact-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}
func WriteJSON(dir string, r Report) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWrite(dir, "report.json", append(b, '\n'))
}

// WriteArtifacts saves the authoritative JSON before its human-readable view.
func WriteArtifacts(dir string, r Report) error {
	if err := WriteJSON(dir, r); err != nil {
		return err
	}
	return WriteMarkdown(dir, r)
}
