package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunFileCLIValidationAndConflicts(t *testing.T) {
	base := []string{"validate", "--run-file", "../../configs/runs/regular.yaml", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml"}
	var output bytes.Buffer
	if code := Main(context.Background(), base, &output, &output); code != 0 || !strings.Contains(output.String(), "VALID") {
		t.Fatalf("code=%d %s", code, &output)
	}
	for _, args := range [][]string{
		{"run", "--run-file", "missing", "--environment", "missing", "--suite", "all"},
		{"run", "--run-file", "missing", "--environment", "missing", "--config", "other"},
		{"validate", "--run-file", "missing", "--environment", "missing", "--config", "other"},
	} {
		output.Reset()
		if code := Main(context.Background(), args, &output, &output); code != 2 || strings.Contains(output.String(), "no such file") {
			t.Fatalf("conflict reached loading: %v code=%d %s", args, code, &output)
		}
	}
}

func TestCluster16RunFileUsesPerSelectionEnvironment(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Main(context.Background(), []string{"validate", "--run-file", "../../configs/runs/16-tikv-regression.yaml"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), "4 batches, 90 unique cases") {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	for _, id := range []string{"data.truncate_append_visibility", "data.truncate_append_continuous_visibility"} {
		if strings.Count(stdout.String(), "\n"+id+"\n") != 1 {
			t.Errorf("expected one entry for %s in the cluster 16 regression", id)
		}
	}
}
