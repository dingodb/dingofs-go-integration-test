package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/config"
)

func TestFlatEnvironmentNames(t *testing.T) {
	attachedWorkspace(t)
	names, err := publicNames()
	if err != nil || len(names) != 11 {
		t.Fatal(names, err)
	}
	for _, name := range names {
		p, e := publicEnvironment(name)
		m, err := config.ReadDevModes(p)
		if e != nil || err != nil || name != m.ID || name != m.Deployment {
			t.Fatal(name, e, err)
		}
		legacy := name + "-DingoStore"
		if prefix, ok := strings.CutSuffix(name, "-tikv"); ok {
			legacy = prefix + "-TiKV"
		}
		if a, err := publicEnvironment(legacy); err != nil || a != p {
			t.Fatal(name, legacy, err)
		}
		dir := devEnvironmentDir
		if name != "16-tikv" && name != "40-dingofs" {
			dir = filepath.Join(dir, "managed")
		}
		old := filepath.Join(dir, legacy+".yaml")
		current := filepath.Join(devEnvironmentDir, name+".yaml")
		if config.ResolveInventoryPath(old) != current {
			t.Fatal(old)
		}
		hash, err := fileFingerprint(p)
		if err != nil {
			t.Fatal(err)
		}
		r := retryRecipe{Environment: old, Inventory: hash}
		if err = r.resolveInventory(); err != nil || r.Environment != p {
			t.Fatal(old, err)
		}
	}
	for _, name := range []string{"40-dingostore", "storage", "dedicated/79-dingostore", "40-DINGOSTORE"} {
		if _, err := publicEnvironment(name); err == nil {
			t.Fatal("accepted", name)
		}
	}
	if targetID("40-dingostore") != "40-dingofs" {
		t.Fatal("historical alias lost")
	}
	data, err := os.ReadFile(devEnvironmentDir + "/40.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(devEnvironmentDir+"/16.yaml", data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := publicEnvironment("16"); err == nil {
		t.Fatal("mismatched deployment accepted")
	}
}

func TestFlatInventoryPathFlags(t *testing.T) {
	attachedWorkspace(t)
	old := "configs/environments/managed/40-TiKV.yaml"
	for _, flags := range [][]string{{"--environment", old}, {"--environment=" + old}} {
		args := append([]string{"plan", "--dry-run", "--run-file", "configs/runs/smoke.yaml"}, flags...)
		var out, log bytes.Buffer
		if c := Main(t.Context(), args, &out, &log); c != 0 || !strings.Contains(out.String(), `"environment_id":"40-tikv"`) {
			t.Fatal(c, log.String())
		}
	}
	args := []string{"guard", "--", "echo", "--environment", old}
	if inventoryPathArgs(args)[4] != old {
		t.Fatal("rewrote subprocess argument")
	}
	if config.ResolveInventoryPath("private/managed/40-TiKV.yaml") != "private/managed/40-TiKV.yaml" {
		t.Fatal("private file redirected")
	}
}

func TestMigratedReferenceFingerprint(t *testing.T) {
	attachedWorkspace(t)
	for _, name := range []string{"filesystem/existing-mounts", "cache/member-lifecycle", "consistency/convergence"} {
		path := "configs/suites/" + name + ".yaml"
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		before := bytes.Replace(raw, []byte("16-tikv.yaml"), []byte("16-TiKV.yaml"), 1)
		if bytes.Equal(raw, before) {
			t.Fatal(path)
		}
		old := filepath.Join(t.TempDir(), "before")
		if err = os.WriteFile(old, before, 0600); err != nil {
			t.Fatal(err)
		}
		hash, err := fileFingerprint(old)
		r := retryRoute{Config: path, Hash: hash}
		if err != nil || !r.matches() {
			t.Fatal(path, err)
		}
		if err = os.WriteFile(path, append(raw, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
		if r.matches() {
			t.Fatal("accepted additional changes", path)
		}
	}
}
