package cli

import (
	"bytes"
	"dingofs-test/internal/metascale"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestScaleRunner(t *testing.T) {
	var out, stderr bytes.Buffer
	invoke := func(s string) int {
		out.Reset()
		stderr.Reset()
		return Main(t.Context(), strings.Fields("scale "+s), &out, &stderr)
	}
	for domain, n := range map[string]int{"scale": 37, "stability": 4} {
		if invoke("plan --suite ../../configs/specials/"+domain+"/suites/metadata-all.yaml") != 0 {
			t.Fatal(stderr.String())
		}
		var plans []metascale.Plan
		if err := json.Unmarshal(out.Bytes(), &plans); err != nil || len(plans) != n {
			t.Fatal(err, len(plans))
		}
	}
	path := t.TempDir() + "/result.jsonl"
	if invoke("run --offline --case scale.metadata.hot_mixed_1m --output "+path) != 0 {
		t.Fatal(stderr.String())
	}
	data, e := os.ReadFile(path)
	if e != nil || !bytes.Equal(data, out.Bytes()) || !strings.Contains(string(data), `"Status":"OFFLINE_OK"`) || !strings.Contains(string(data), `"Entries":[520]`) {
		t.Fatal(e, string(data))
	}
	for _, args := range []string{
		"plan --case meta.rename", "plan --case scale.metadata.missing", "plan --case scale.metadata.rename_10k --offline",
		"run --case scale.metadata.rename_10k", "run --offline --dedicated --case scale.metadata.rename_10k",
		"run --offline --mounts a,b --case scale.metadata.rename_10k", "run --offline --case scale.metadata.rename_10k --output " + path,
		"run --dedicated --case stability.metadata.mixed_24h --output " + path + ".new",
	} {
		if invoke(args) == 0 {
			t.Fatal(args)
		}
	}
	if after, e := os.ReadFile(path); e != nil || !bytes.Equal(data, after) {
		t.Fatal("overwritten report")
	}
}
