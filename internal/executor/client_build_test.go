package executor

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestClientBuildRejectsUntrustedPaths(t *testing.T) {
	d := strings.Repeat("a", 64)
	for _, root := range []string{"", "/", "relative", "/tmp/../x", "/tmp/q'bad", "/tmp/x$HOME", "/tmp/\n"} {
		if _, err := ClientBuildPath(root, d); err == nil {
			t.Errorf("accepted %q", root)
		}
	}
	for _, digest := range []string{"", d + "1", strings.ToUpper(d), strings.Repeat("?", 64)} {
		if _, err := ClientBuildPath("/tmp/work", digest); err == nil {
			t.Errorf("accepted %q", digest)
		}
	}
}

func TestClientBuildPublication(t *testing.T) {
	root := filepath.Join(t.TempDir(), "work")
	body := []byte("binary contents")
	hash := fmt.Sprintf("%x", sha256.Sum256(body))
	path, err := ClientBuildPath(root, hash)
	if err != nil {
		t.Fatal(err)
	}
	run := func(upload bool, payload []byte) (string, error) {
		cmd := exec.Command("sh", "-c", buildStoreScript(root, hash, "client", upload))
		cmd.Stdin = bytes.NewReader(payload)
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	if res, err := run(false, nil); err != nil || res != "MISSING" {
		t.Fatalf("probe %q %v", res, err)
	}
	if _, err := run(true, []byte("partial")); err == nil {
		t.Fatal("incomplete upload succeeded")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("broken target visible")
	}
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if res, err := run(true, body); err != nil || res != "READY" {
				t.Errorf("upload %q %v", res, err)
			}
		}()
	}
	wg.Wait()
	if res, err := run(false, nil); err != nil || res != "READY" {
		t.Fatalf("probe %q %v", res, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0500 {
		t.Fatalf("mode %v %v", info, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("modified"), 0500); err != nil {
		t.Fatal(err)
	}
	if _, err := run(false, nil); err == nil {
		t.Fatal("accepted corrupted cache")
	}
	if _, err := run(true, body); err == nil {
		t.Fatal("silently replaced a corrupt file")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/bin/true", path); err != nil {
		t.Fatal(err)
	}
	if _, err := run(false, nil); err == nil {
		t.Fatal("accepted symlink")
	}
	if leak, err := filepath.Glob(filepath.Dir(path) + "/.upload.*"); err != nil || len(leak) > 0 {
		t.Fatalf("remaining uploads %v", leak)
	}
}

func TestClientBuildVerification(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client")
	body, err := os.ReadFile("/bin/true")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0500); err != nil {
		t.Fatal(err)
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(body))
	if err := VerifyBuild(path, hash); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBuild(path, strings.Repeat("a", 64)); err == nil {
		t.Fatal("accepted different binary")
	}
	if err := os.Chmod(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBuild(path, hash); err == nil {
		t.Fatal("accepted mutable binary")
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0500); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBuild(path, hash); err == nil {
		t.Fatal("accepted a shell script")
	}
}

func TestCacheBuildUploadAndReuse(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\nshift 6\nexec sh -c \"$*\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	file, err := os.Open("/bin/true")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	digest, err := HashBuild(file)
	if err != nil {
		t.Fatal(err)
	}
	path, err := BuildPath(filepath.Join(dir, "work"), digest, "cache")
	if err != nil || filepath.Base(path) != "dingo-cache" {
		t.Fatal(path, err)
	}
	ep := RemoteEndpoint{Host: "test@node"}
	for _, want := range []bool{false, true} {
		reused, err := PublishBuild(t.Context(), ep, file, path, digest, "cache")
		if err != nil || reused != want {
			t.Fatal(reused, err)
		}
		if err := VerifyBuild(path, digest); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := PublishBuild(t.Context(), ep, file, path, digest, "client"); err == nil {
		t.Fatal("wrong role accepted")
	}
}
