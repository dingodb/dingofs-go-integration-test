package report

import (
	"encoding/json"
	"errors"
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
	r.Efficiency = r.ObservedEfficiency()
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := AtomicWrite(dir, "report.json", append(b, '\n')); err != nil {
		return err
	}
	return r.WriteManifest(dir)
}

// WriteArtifacts saves the authoritative JSON before its human-readable view.
func WriteArtifacts(dir string, r Report) error {
	if err := WriteJSON(dir, r); err != nil {
		return err
	}
	summary, err := r.Summary().JSON()
	if err != nil {
		return err
	}
	var diagnosticErr error
	if r.HasDiagnostics() {
		data, e := r.DiagnosticsJSON()
		if e == nil {
			e = AtomicWrite(dir, "diagnostics.json", data)
		}
		diagnosticErr = e
	}
	resources, resourceErr := r.ResourcesJSON()
	if resourceErr == nil {
		resourceErr = AtomicWrite(dir, "resources.json", resources)
	}
	return errors.Join(resourceErr, diagnosticErr, r.writeClientArchive(dir), AtomicWrite(dir, "summary.json", summary), WriteMarkdown(dir, r), WriteHTML(dir, r))
}

// WriteFinal publishes results only after resource release. If an artifact
// cannot be written, propagate that failure into the remaining views and CI.
func WriteFinal(dir string, r *Report) error {
	err := errors.Join(WriteArtifacts(dir, *r), WriteJUnit(dir, *r))
	if err == nil {
		return nil
	}
	r.Errors = append(r.Errors, err.Error())
	r.SuiteComplete = false
	// Retry the independent writers once with the failed outcome.
	return errors.Join(err, WriteArtifacts(dir, *r), WriteJUnit(dir, *r))
}
