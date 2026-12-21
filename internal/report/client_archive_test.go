package report

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"dingofs-test/internal/configfile"
)

func TestClientArchive(t *testing.T) {
	dir := t.TempDir()
	r := Report{RunID: "run", ClientConfigs: []ClientConfigEvidence{{GroupID: "g", SessionID: "s", Snapshot: &configfile.Snapshot{Flags: map[string]string{"password": "do-not-publish", "log_dir": "/my/log"}}}}, Groups: []GroupResult{{SessionID: "s", Logs: []LogExcerpt{{Text: "message\npassword=do-not-publish"}}}}, Cases: []CaseResult{{ID: "case", InstanceID: "selected", GroupID: "g", SessionID: "s"}, {InstanceID: "unrelated", GroupID: "g", SessionID: "other"}}}
	if err := r.writeClientArchive(dir); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "client-diagnostics.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	raw, err := io.ReadAll(z)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"selected", "/my/log", "message", `"client_indexes":[0]`} {
		if !bytes.Contains(raw, []byte(v)) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"do-not-publish", "unrelated"} {
		if bytes.Contains(raw, []byte(v)) {
			t.Fatal(v)
		}
	}
}
