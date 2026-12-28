package configfile

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestCacheDiagnosticOnlyExposesBoolean(t *testing.T) {
	for _, key := range []string{"fuse_enable_keep_cache", "fuse_enable_direct_io", "vfs_meta_warmup_small_file_enable"} {
		for _, v := range []string{"true", "false", "", "true-extra", "arbitrary", "TRUE"} {
			s, err := SnapshotBytes("client.conf", []byte("--"+key+"="+v+"\n--other_keep_cache=true\n"))
			if err != nil {
				t.Fatal(err)
			}
			want := "[REDACTED]"
			if v == "true" || v == "false" {
				want = v
			}
			if s.Flags[key] != want || s.Flags["other_keep_cache"] != "[REDACTED]" || Redact(s.Flags)[key] != want {
				t.Fatalf("unexpected redaction for %q: %v", v, s.Flags)
			}
		}
	}
}

func TestParse(t *testing.T) {
	got, err := Parse([]byte("# comment\n\n--cache_store=disk\n-enable_cache=true\n--secret=top=secret\n"))
	if err != nil || got["cache_store"] != "disk" || got["secret"] != "top=secret" {
		t.Fatalf("parse: %v %v", got, err)
	}
	for _, s := range []string{"--key=one\n--key=secret", "--conf=secret", "--config=secret", "--flagfile=secret", "--fromenv=secret", "--tryfromenv=secret", "--undefok=secret", "--bad..key=secret", "--.bad=secret", "--bad.=secret", "--key secret", "key=secret", "--=secret", "--key=secret\x00", "--key=secret\r--another=value", "--key=secret\nmalformed"} {
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("accepted invalid syntax: %q", s)
		} else if strings.Contains(err.Error(), "secret") {
			t.Errorf("error leaked value: %v", err)
		}
	}
	if _, err := Parse([]byte(strings.Repeat("x", MaxSize+1))); err == nil {
		t.Fatal("accepted oversized data")
	}
}
func TestSnapshot(t *testing.T) {
	data := []byte("--cache_store=disk\n--log_level=INFO\n--log_v=1\n--s3_secret_key=private-secret\n--fuse_unknown=private-secret\n")
	snap, err := SnapshotBytes("/tmp/config", data)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(data)
	if snap.SHA256 != hex.EncodeToString(h[:]) || snap.Kind != "file_snapshot" || snap.Size != int64(len(data)) || snap.CapturedAt.IsZero() {
		t.Fatalf("bad metadata: %+v", snap)
	}
	b, _ := json.Marshal(snap)
	if strings.Contains(string(b), "private-secret") || snap.Flags["cache_store"] != "disk" || len(snap.RedactedKeys) != 2 {
		t.Fatalf("unsafe snapshot: %s", b)
	}
	if snap.Flags["log_level"] != "INFO" || snap.Flags["log_v"] != "1" {
		t.Fatal("missing base logging settings")
	}
	other, _ := SnapshotBytes("/tmp/config", append(data, '\n'))
	if other.SHA256 == snap.SHA256 {
		t.Fatal("hash ignores original bytes")
	}
	if _, err := SnapshotBytes("/tmp/config", []byte("--flagfile=private-secret")); err == nil {
		t.Fatal("snapshot accepted includes")
	}
	original := map[string]string{"token": "secret", "enable_cache": "true"}
	redacted := Redact(original)
	if original["token"] != "secret" || redacted["token"] != "[REDACTED]" || redacted["enable_cache"] != "true" {
		t.Fatal("redaction mutation or leak")
	}
}
func TestRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte("--enable_cache=true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if data, err := Read(path); err != nil || string(data) != "--enable_cache=true\n" {
		t.Fatalf("read failed: %v", err)
	}
	if snap, err := Inspect(path); err != nil || snap.Flags["enable_cache"] != "true" {
		t.Fatalf("inspect failed: %v", err)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{dir, filepath.Join(dir, "missing"), fifo, "relative", dir + "/../config"} {
		if _, err := Read(p); err == nil {
			t.Errorf("accepted %s", p)
		}
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("x", MaxSize+1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path); err == nil {
		t.Fatal("accepted huge file")
	}
}

func TestParseExplicitEmptyValue(t *testing.T) {
	flags, err := Parse([]byte("--cache_group=\n--vfs_data_writeback_suffix=\n"))
	if err != nil {
		t.Fatal(err)
	}
	if value, ok := flags["cache_group"]; !ok || value != "" {
		t.Fatal("explicit empty value lost")
	}
}

func TestRedactAddressCredentials(t *testing.T) {
	flags := Redact(map[string]string{"mds_addrs": "https://user:secret@host"})
	if strings.Contains(flags["mds_addrs"], "secret") {
		t.Fatal("address credentials leaked")
	}
}

func TestDottedFlagNamesRemainRedacted(t *testing.T) {
	for _, value := range []string{"", "private-secret"} {
		data := []byte("--s3.secret_key=" + value + "\n--remote_cache.mds_rpc_addrs=host:1234\n")
		flags, err := Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		if v, ok := flags["s3.secret_key"]; !ok || v != value {
			t.Fatal("dotted key not preserved")
		}
		redacted := Redact(flags)
		if redacted["s3.secret_key"] != "[REDACTED]" || redacted["remote_cache.mds_rpc_addrs"] != "[REDACTED]" {
			t.Fatal("dotted flags leaked")
		}
		snapshot, err := SnapshotBytes("/tmp/config", data)
		if err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(snapshot)
		if strings.Contains(string(encoded), "private-secret") || len(snapshot.RedactedKeys) != 2 {
			t.Fatalf("unsafe dotted snapshot: %s", encoded)
		}
	}
}
