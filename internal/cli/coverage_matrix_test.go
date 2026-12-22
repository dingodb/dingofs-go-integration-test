package cli

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/matrixrun"
)

func TestMatrixCoverageCLI(t *testing.T) {
	locks := filepath.Join(t.TempDir(), "locks")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", locks)
	run := func(want int, args ...string) string {
		t.Helper()
		var out, log bytes.Buffer
		cmd := append([]string{"coverage", "matrix", "--root", "../.."}, args...)
		if rc := Main(t.Context(), cmd, &out, &log); rc != want {
			t.Fatalf("%v rc=%d log=%s", args, rc, log.String())
		}
		return out.String()
	}
	for _, bad := range [][]string{{"--scope", "x"}, {"--gaps", "other"}, {"--case", "data.append_visibility", "--case", "x"}, {"--module="}, {"--format", "pdf"}, {"--gaps", "full", "--duplicates", "pr"}} {
		run(2, bad...)
	}
	raw := run(0, "--scope", "cache", "--module", "io", "--case", "io.random_sequential_pattern_matrix", "--suite", "cache-file-io", "--profile", "dual.layered-cache", "--format", "json")
	var rows []*matrixrun.Row
	if err := json.Unmarshal([]byte(raw), &rows); err != nil || len(rows) != 1 || rows[0].Plans["daily"].Supplement != 1 {
		t.Fatalf("filter: %v %s", err, raw)
	}
	if _, err := os.Stat(locks); !os.IsNotExist(err) {
		t.Fatal("coverage acquired a lock")
	}
	for _, format := range []string{"text", "markdown", "csv", "html"} {
		var out bytes.Buffer
		if err := writeCoverage(&out, format, rows); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "dual.layered-cache") || !strings.Contains(out.String(), "+") {
			t.Fatal(out.String())
		}
		if format == "csv" {
			records, err := csv.NewReader(&out).ReadAll()
			if err != nil || len(records) != 2 || records[1][9] != rows[0].ID {
				t.Fatalf("csv: %v %v", err, records)
			}
		}
	}
	if coverageMark(matrixrun.Cell{Baseline: 2}) != "Bx2" || coverageMark(matrixrun.Cell{Observations: 1, Unsupported: 1}) != "O/U" {
		t.Fatal("incorrect marks")
	}
}
