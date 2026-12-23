package sshcredentials

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `version: 1
hosts:
  192.0.2.1:
    port: 2222
    users:
      one: {password: "marker: #123"}
      two: {identity_file: ~/.ssh/key}
  192.0.2.2:
    users:
      one: {password: other}
`

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestLookup(t *testing.T) {
	home := t.TempDir()
	t.Chdir(home)
	t.Setenv(FileEnv, "")
	t.Setenv("DINGOFS_CREDENTIALS_DIR", "")
	t.Setenv("HOME", home)
	if has, _, _, err := Check(); has || err != nil {
		t.Fatal(err)
	}
	write(t, DefaultFile, sample)
	key := filepath.Join(home, ".ssh/key")
	write(t, key, "fake")
	if has, h, n, err := Check(); !has || h != 2 || n != 3 || err != nil {
		t.Fatal(h, n, err)
	}
	for i, x := range []struct {
		target string
		port   int
		p, k   string
	}{
		{"one@192.0.2.1", 2222, "marker: #123", ""},
		{"two@192.0.2.1", 2222, "", key},
		{"one@192.0.2.2", 0, "other", ""},
		{"one@192.0.2.1", 22, "", ""},
		{"ONE@192.0.2.1", 2222, "", ""},
		{"one@node1", 2222, "", ""},
		{"one@192.0.2.3", 2222, "", ""},
		{"192.0.2.1", 2222, "", ""},
	} {
		p, k, err := Lookup(x.target, x.port)
		if p != x.p || k != x.k || err != nil {
			t.Fatalf("incorrect match %d: %v", i, err)
		}
	}
	if err := os.Chmod(key, 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Lookup("two@192.0.2.1", 2222); err == nil || strings.Contains(err.Error(), home) {
		t.Fatal("unsafe identity accepted or path disclosed")
	}
	if _, _, _, err := Check(); err == nil {
		t.Fatal("unsafe key accepted")
	}
}

func TestPrivateCatalogValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "private-marker")
	t.Setenv(FileEnv, path)
	reject := func() {
		t.Helper()
		_, _, _, err := Check()
		if err == nil || strings.Contains(err.Error(), "marker") {
			t.Fatal("invalid catalog accepted or contents leaked")
		}
	}
	reject()
	for i, s := range []string{
		"version: 1\nhosts: [marker", "version: 2\nhosts: {}", "version: 1\nhosts: {}\n---\nmarker: true",
		sample + "unknown-marker: x", sample + "hosts: {}", strings.Replace(sample, "2222", "65536", 1),
		strings.Replace(sample, "192.0.2.1", "bad-marker", 1), strings.Replace(sample, "password: other", "password: other, identity_file: /marker", 1),
		strings.Replace(sample, "password: other", "password: ''", 1), strings.Replace(sample, "password: other", "password: '<本机填写>'", 1),
		strings.Replace(sample, "~/.ssh/key", "relative-key", 1),
		strings.Replace(sample, "password: other", "marker: other", 1),
	} {
		t.Run(string(rune('a'+i)), func(t *testing.T) { write(t, path, s); reject() })
	}
	write(t, path, sample)
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	reject()
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	write(t, path, "version: 1\nhosts: {}")
	if err := os.Symlink(path, path+".link"); err != nil {
		t.Fatal(err)
	}
	t.Setenv(FileEnv, path+".link")
	reject()
	t.Setenv(FileEnv, "relative")
	reject()
}

func TestCatalogOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	write(t, DefaultFile, sample)
	t.Setenv(FileEnv, "")
	t.Setenv("DINGOFS_CREDENTIALS_DIR", dir)
	if present, _, _, err := Check(); present || err != nil {
		t.Fatal(err)
	}
	write(t, "ssh.yaml", "version: 1\nhosts: {}")
	if present, _, n, err := Check(); !present || n != 0 || err != nil {
		t.Fatal(err)
	}
	t.Setenv(FileEnv, filepath.Join(dir, DefaultFile))
	if p, _, err := Lookup("one@192.0.2.2", 22); p != "other" || err != nil {
		t.Fatal("missing explicit override")
	}
}
