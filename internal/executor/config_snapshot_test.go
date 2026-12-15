package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfigFileLocalAndServe(t *testing.T) {
	p := filepath.Join(t.TempDir(), "client.conf")
	raw := []byte("--foo=bar\n--s3.secret_key=private\n")
	if err := os.WriteFile(p, raw, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadConfigFile(context.Background(), "", RemoteEndpoint{}, p)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("read: %v", err)
	}
	req, _ := json.Marshal(map[string]any{"version": 1, "action": "read", "path": p})
	var out bytes.Buffer
	if err := ServeConfigFile(bytes.NewReader(req), &out); err != nil {
		t.Fatal(err)
	}
	var result struct{ Data []byte }
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || !bytes.Equal(result.Data, raw) {
		t.Fatalf("serve: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadConfigFile(ctx, "", RemoteEndpoint{}, p); err == nil {
		t.Fatal("canceled read succeeded")
	}
}
func TestConfigFileRejectRequests(t *testing.T) {
	for _, s := range []string{`{}`, `null`, `{"version":2,"action":"read","path":"/tmp/x"}`, `{"version":1,"action":"write","path":"/tmp/x"}`, `{"version":1,"action":"read"}`, `{"version":1,"action":"read","path":"/tmp/x","extra":1}`, `{} {}`, strings.Repeat(" ", 2<<20+1)} {
		if err := ServeConfigFile(strings.NewReader(s), &bytes.Buffer{}); err == nil {
			t.Fatal("invalid request accepted")
		}
	}
}
func TestConfigFileTransportRejectAndCancel(t *testing.T) {
	for _, s := range []string{`{}`, `null`, `{"version":1,"action":"read","error":"","data":null}`, `{"version":2,"action":"read","error":"","data":""}`, `{"version":1,"action":"read","error":"private-secret"}`} {
		cmd := exec.Command("printf", "%s", s)
		if _, err := configFileCommand(context.Background(), cmd, configFileRequest{Version: 1, Action: "read", Path: "/tmp/x"}); err == nil || strings.Contains(err.Error(), "private-secret") {
			t.Fatalf("invalid response: %v", err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := configFileCommand(ctx, exec.Command("sh", "-c", "sleep 30 & wait"), configFileRequest{Version: 1, Action: "read", Path: "/tmp/x"})
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("cancel: %v", err)
	}
}

func TestConfigFileTransportRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "client.conf")
	if err := os.WriteFile(p, []byte("--foo=bar\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"read", "inspect"} {
		q := configFileRequest{Version: 1, Action: action, Path: p}
		b, _ := json.Marshal(q)
		var response bytes.Buffer
		if err := ServeConfigFile(bytes.NewReader(b), &response); err != nil {
			t.Fatal(err)
		}
		if _, err := configFileCommand(context.Background(), exec.Command("printf", "%s", response.String()), q); err != nil {
			t.Fatalf("%s: %v", action, err)
		}
	}
}
func TestConfigFileOutputLimitsAndSecretErrors(t *testing.T) {
	for _, script := range []string{"head -c 2097153 /dev/zero", "head -c 65537 /dev/zero >&2", "echo secret-config-value >&2; exit 1"} {
		_, err := configFileCommand(context.Background(), exec.Command("sh", "-c", script), configFileRequest{Version: 1, Action: "read", Path: "/tmp/x"})
		if err == nil || strings.Contains(err.Error(), "secret-config-value") {
			t.Fatalf("unsafe output: %v", err)
		}
	}
}

func TestConfigFileRemoteSnapshotTrustBoundary(t *testing.T) {
	for _, kind := range []string{"file_snapshot", "runtime"} {
		t.Run(kind, func(t *testing.T) {
			response := map[string]any{"version": 1, "action": "inspect", "error": "", "snapshot": map[string]any{
				"path": "/tmp/client.conf", "sha256": strings.Repeat("a", 64), "size": 24, "captured_at": time.Now().UTC(), "kind": kind,
				"flags": map[string]string{"s3.secret_key": "secret-value", "unknown": "unknown-secret"}, "redacted_keys": []string{"forged"},
			}}
			b, _ := json.Marshal(response)
			r, err := configFileCommand(context.Background(), exec.Command("printf", "%s", string(b)), configFileRequest{Version: 1, Action: "inspect", Path: "/tmp/client.conf"})
			if kind != "file_snapshot" {
				if err == nil {
					t.Fatal("incorrect snapshot kind accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			encoded, _ := json.Marshal(r.Snapshot)
			if strings.Contains(string(encoded), "secret-value") || strings.Contains(string(encoded), "unknown-secret") {
				t.Fatal("remote secret escaped redaction")
			}
			if strings.Join(r.Snapshot.RedactedKeys, ",") != "s3.secret_key,unknown" {
				t.Fatalf("incorrect redacted keys: %v", r.Snapshot.RedactedKeys)
			}
		})
	}
}

func TestConfigFileRawDataLimit(t *testing.T) {
	for _, size := range []int{1 << 20, 1<<20 + 1} {
		b, _ := json.Marshal(map[string]any{"version": 1, "action": "read", "error": "", "data": bytes.Repeat([]byte{'x'}, size)})
		p := filepath.Join(t.TempDir(), "response.json")
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
		_, err := configFileCommand(context.Background(), exec.Command("cat", p), configFileRequest{Version: 1, Action: "read", Path: "/tmp/x"})
		if (size == 1<<20) != (err == nil) {
			t.Fatalf("size %d: %v", size, err)
		}
	}
}

func TestConsoleCollectionVerifiesGeneratedConfigurationAndRedactsAtSource(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "client.conf")
	log := filepath.Join(dir, "log")
	if err := os.Mkdir(log, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte("--log_dir="+log+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(log, "console.log"), []byte("password=do-not-copy\nclient timeout\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := InspectConfigFile(t.Context(), "", RemoteEndpoint{}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	q := configFileRequest{Version: 1, Action: "console", Path: cfg, SHA256: s.SHA256}
	serve := func() ([]byte, error) {
		b, _ := json.Marshal(q)
		var out bytes.Buffer
		err := ServeConfigFile(bytes.NewReader(b), &out)
		if err != nil {
			return nil, err
		}
		var res configFileResponse
		if err = json.Unmarshal(out.Bytes(), &res); err != nil || res.Data == nil {
			t.Fatal(err, out.String())
		}
		return *res.Data, nil
	}
	text, err := serve()
	if err != nil || bytes.Contains(text, []byte("do-not-copy")) || !bytes.Contains(text, []byte("client timeout")) {
		t.Fatal(err, string(text))
	}
	q.SHA256 = strings.Repeat("0", 64)
	if _, err := serve(); err == nil {
		t.Fatal("changed launch hash allowed")
	}
	q.Path = filepath.Join(log, "console.log")
	if _, err := serve(); err == nil {
		t.Fatal("allowed a caller-supplied log file")
	}
}
