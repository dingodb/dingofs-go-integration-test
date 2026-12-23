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
		{"--dev --client-binary /bin/true --run smoke", "选中 8/11 个 Case", 0},
		{"--dev --client-binary /bin/true --run regular", "选中 16/48 个 Case", 0},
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
	for _, mode := range []string{"--attached", "--dev --client-binary /bin/true"} {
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
