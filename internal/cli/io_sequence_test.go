package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"dingofs-test/internal/runner"
)

func TestSequenceEnvironmentProfile(t *testing.T) {
	suite, err := filepath.Abs("../../configs/suites/data/request-size.yaml")
	if err != nil {
		t.Fatal(err)
	}
	env, err := filepath.Abs("../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "profile.yaml")
	for _, profile := range []string{"single.no-cache.stage-off", "triple.no-cache.stage-off", "not-a-profile"} {
		raw := "version: 2\ndefault_environment: " + env + "\nselections:\n  - config: " + suite + "\n    suite: request-size\n    cases: [io.request_sizes_single]\n    environment_profile: " + profile + "\n"
		if err := os.WriteFile(file, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		var out, log bytes.Buffer
		rc := Main(t.Context(), []string{"plan", "--dry-run", "--strict-coverage", "--run-file", file}, &out, &log)
		if profile != "single.no-cache.stage-off" {
			if rc == 0 {
				t.Fatalf("accepted mismatched profile %s", profile)
			}
			continue
		}
		if rc != 0 {
			t.Fatal(log.String())
		}
		var result struct {
			Batches []struct{ Plan runner.PlanReport }
		}
		if e := json.Unmarshal(out.Bytes(), &result); e != nil {
			t.Fatal(e)
		}
		if len(result.Batches) != 1 || len(result.Batches[0].Plan.Items) != 1 || result.Batches[0].Plan.Items[0].EnvironmentProfile != profile {
			t.Fatal(out.String())
		}
	}
}
