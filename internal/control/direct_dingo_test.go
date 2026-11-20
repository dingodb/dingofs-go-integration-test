package control

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDirectDingoDirStats(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "dingo")
	script := `#!/bin/sh
printf '%s\n' "$@" >> "` + filepath.Join(dir, "argv") + `"
case "$3" in
 syncdir) printf '{"error":{"code":0},"result":null}';;
 info) printf '{"error":{"code":0},"result":{"path":"/.dingofs-test/run/instance/scope","type":"directory","files":"1","dirs":"2","length":"1024"}}';;
 *) exit 2;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	c, err := New(Config{DingoBinary: bin, Filesystem: "fixture", MDS: "m", OutputDir: dir, SessionID: "s", Namespace: "/.dingofs-test/run/instance", Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.DirSync(context.Background(), "scope")
	if err != nil {
		t.Fatal(err)
	}
	if got.Files != 1 || got.Directories != 2 || got.Inodes != 3 || got.Length != 1024 || got.Path != "scope" {
		t.Fatalf("wrong stats: %+v", got)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "argv"))
	for _, want := range []string{"fs\ndirstats\nsyncdir\n", "--repair", "--fsname\nfixture", "--mdsaddr\nm", "--format\njson", "--path\n/.dingofs-test/run/instance/scope"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("missing %s: %s", want, raw)
		}
	}
	if strings.Contains(string(raw), "--strict") {
		t.Fatal("maintained counters bypassed by strict scan")
	}
	if _, err = c.DirInfoRecursive(context.Background(), "scope"); err != nil {
		t.Fatal(err)
	}
	last := c.journal[len(c.journal)-1].Args
	joined := strings.Join(last, " ")
	if !strings.Contains(joined, "--recursive --strict") {
		t.Fatalf("ground truth must scan recursively: %v", last)
	}
	before := len(c.journal)
	for _, bad := range []string{"../other", "/", "a/../b", ""} {
		if _, err := c.DirInfo(context.Background(), bad); err == nil {
			t.Fatalf("accepted path %q", bad)
		}
	}
	if len(c.journal) != before {
		t.Fatal("unsafe path executed")
	}
}

func TestDingoJSONRejectsRPCErrorAndMissingFields(t *testing.T) {
	for _, raw := range []string{`{}`, `{"error":{"code":1},"result":{}}`, `{"error":{},"result":null}`, `{"error":{"code":0}}`, `{"error":{"code":0},"result":{}} garbage`} {
		if _, err := dingoResult([]byte(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func TestNativeDirStatRPCFailureStopsRepairSequence(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "dingo")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf '{\"error\":{\"code\":5},\"result\":null}'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	c, err := New(Config{DingoBinary: bin, Filesystem: "fixture", MDS: "m", OutputDir: dir, SessionID: "s", Namespace: "/.dingofs-test/run/instance", Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.DirSync(context.Background(), "scope"); err == nil {
		t.Fatal("RPC failure became success")
	}
	if len(c.journal) != 1 {
		t.Fatalf("queries continued after failed repair: %d", len(c.journal))
	}
}

func TestEvidenceKeepsBothOutputStreams(t *testing.T) {
	raw, err := json.Marshal(Evidence{Stdout: []byte("out"), Stderr: []byte("err")})
	if err != nil {
		t.Fatal(err)
	}
	var got Evidence
	if err = json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if string(got.Stdout) != "out" || string(got.Stderr) != "err" {
		t.Fatalf("output lost in journal: %s", raw)
	}
}
