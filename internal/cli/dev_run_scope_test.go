package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDevRunModePlans(t *testing.T) {
	moduleWorkspace(t)
	const base = "devtest plan --summary --target 40-dingofs-DingoStore "
	for _, tc := range []struct {
		flags, want string
		code        int
	}{
		{"--integration --run smoke", "16 个测试场景", 0},
		{"--attached --run smoke", "选中 8/11 个 Case", 0},
		{"--mount /a --mount /b --run smoke", "选中 8/11 个 Case", 0},
		{"--mount /a --mount /b --run regular", "选中 29/71 个 Case", 0},
		{"--mount /a --run smoke", "no matching cases", 2},
		{"--mount /a --mount /a --run smoke", "distinct", 2},
		{"--mount /a --mount /b --run smoke --case fs.smoke", "--case", 2},
		{"--mount /a --mount /b --run release", "发布验收", 2},
		{"--mount /a --mount /b --run smoke --dev --client-binary /bin/true", "--mount", 2},
		{"--dev --client-binary /bin/true --run smoke", "选中 8/11 个 Case", 0},
		{"--dev --client-binary /bin/true --run regular", "选中 33/71 个 Case", 0},
		{"--attached --run smoke --require-all", "--require-all", 2},
		{"--dev --client-binary /bin/true --run smoke --require-all", "--require-all", 2},
		{"--attached --run release", "发布验收", 2},
		{"--dev --run release", "发布验收", 2},
		{"--attached --run smoke --case fs.smoke", "--case", 2},
		{"--attached --run smoke --integration", "--integration", 2},
		{"--attached --run smoke --allow-filesystem-control", "--allow-filesystem-control", 2},
		{"--attached --run smoke --run full", "duplicate", 2},
	} {
		var out bytes.Buffer
		code := Main(t.Context(), strings.Fields(base+tc.flags), &out, &out)
		if code != tc.code || !strings.Contains(out.String(), tc.want) {
			t.Errorf("%s: %d %.450s", tc.flags, code, out.String())
		}
	}
}

// The strict guard must fire before a mount probe or a binary upload. This
// workspace has no SSH, and both commands must still report the Case gaps.
func TestDevRunStrictHistory(t *testing.T) {
	for _, mode := range []string{"--attached", "--mount /a --mount /b", "--dev --client-binary /bin/true"} {
		t.Run(mode, func(t *testing.T) {
			moduleWorkspace(t)
			got := directQuery(t, "devtest run --target 40-dingofs-DingoStore --require-all --run smoke "+mode, 2)
			if !strings.Contains(got, "--require-all") {
				t.Fatal(got)
			}
			files, err := filepath.Glob(executionRoot + "/*/*/execution.json")
			if err != nil || len(files) != 1 {
				t.Fatal(err, files, got)
			}
			var x executionRecord
			data, err := os.ReadFile(files[0])
			if err != nil || json.Unmarshal(data, &x) != nil || len(x.Outside) != 3 || len(x.Runs) != 0 || !strings.Contains(x.Name, "smoke") {
				t.Fatal(err, string(data))
			}
			result := directQuery(t, "devtest report --execution "+x.ID, 0)
			if strings.Count(result, "未覆盖 ") != 3 {
				t.Fatalf("missing history gaps: %s", result)
			}
		})
	}
}

func TestDevAndMountRegressionSelection(t *testing.T) {
	moduleWorkspace(t)
	for _, mode := range []string{"--dev --client-binary /bin/true", "--attached", "--mount /a --mount /b"} {
		base := "devtest plan --summary --target 16-tikv " + mode
		for _, q := range []struct {
			flags, want string
			code        int
		}{
			{"--suite regression", "选中 52 项", 0},
			{"--case io.block_size_integrity_matrix --case data.append_visibility --case data.append_visibility", "选中 2 项", 0},
			{"--suite regression --case data.append_visibility --case data.remount_persistence", "data.remount_persistence", 2},
			{"--module io --case io.block_size_integrity_matrix --case data.append_visibility", "data.append_visibility", 2},
		} {
			var out bytes.Buffer
			cmd := base + " " + q.flags
			if code := Main(t.Context(), strings.Fields(cmd), &out, &out); code != q.code || !strings.Contains(out.String(), q.want) {
				t.Errorf("%s: %d %.500s", cmd, code, out.String())
			}
		}
	}
	for _, mode := range []string{"--dev --client-binary /bin/true", "--mount /a --mount /b"} {
		got := directQuery(t, "devtest preflight --target 16-tikv --run smoke --require-all "+mode, 2)
		if !strings.Contains(got, "--require-all") {
			t.Fatal(got)
		}
	}
}
