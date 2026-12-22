package regression

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"dingofs-test/internal/report"
)

//go:embed releasehistory/*.yaml
var historicalReleases embed.FS

// MatchesHistoricalRelease trusts only reviewed policies built into the runner.
func (p Plan) MatchesHistoricalRelease() bool {
	policy, err := historicalReleases.ReadFile("releasehistory/" + p.MatrixSHA256 + ".yaml")
	return err == nil && p.CheckReleaseScope(policy) == nil
}

// Keep evidence with new results. These copies never authorize a report import.
func (p Plan) saveReleaseInputs(dir string) error {
	full, release := p.RunFile, filepath.Join(filepath.Dir(p.RunFile), "release.yaml")
	if p.Release != nil {
		full, release = p.Release.Source, p.RunFile
	} else if filepath.Base(full) != "full.yaml" {
		return nil
	}
	policy, err := os.ReadFile(release)
	if p.Release == nil {
		// Full audits can legitimately precede approval of a new release policy.
		if err != nil || p.CheckReleaseScope(policy) != nil {
			return nil
		}
	} else if err != nil {
		return err
	} else if digest(policy) != p.Hashes[release] {
		return fmt.Errorf("release policy changed during planning")
	}
	source, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	if digest(source) != p.Hashes[full] {
		return fmt.Errorf("full manifest changed during planning")
	}
	inputs := filepath.Join(dir, "inputs")
	if err := os.Mkdir(inputs, 0700); err != nil {
		return err
	}
	if err := report.AtomicWrite(inputs, "full.yaml", source); err != nil {
		return err
	}
	return report.AtomicWrite(inputs, "release.yaml", policy)
}
