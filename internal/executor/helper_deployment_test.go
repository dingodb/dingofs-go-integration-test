package executor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestAutomaticHelperUploadAndReuse(t *testing.T) {
	dir := t.TempDir()
	home := filepath.Join(dir, "remote")
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	// Execute the remote shell locally, preserving the SSH command boundary.
	script := "#!/bin/sh\nshift 6\nexec sh -c \"$*\"\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("HOME", home)
	endpoint := RemoteEndpoint{Host: "test@node"}
	first, err := RemoteCommand(context.Background(), endpoint, "--internal-helper")
	if err != nil {
		t.Fatal(err)
	}
	path := first.Args[len(first.Args)-2]
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := RemoteCommand(context.Background(), endpoint, "--internal-helper")
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil || !info.ModTime().Equal(after.ModTime()) || second.Args[len(second.Args)-2] != path {
		t.Fatalf("cache not reused: %v", err)
	}
	if !strings.HasPrefix(path, home+"/.cache/dingofs-test-runner/helpers/") || filepath.Base(path) != "dingofs-test-runner" {
		t.Fatal(path)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := RemoteCommand(context.Background(), endpoint, "--internal-helper"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RemoteCommand(ctx, endpoint, "--internal-helper"); err == nil {
		t.Fatal("canceled deployment accepted")
	}
}

func TestProtocolMismatchPrecedesUnknownField(t *testing.T) {
	_, err := decode([]byte(`{"Version":1,"Build":"old","future_field":true}`))
	if err == nil || !strings.Contains(err.Error(), "helper protocol mismatch") {
		t.Fatal(err)
	}
}

func TestAutomaticHelperValidationDoesNotConnect(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := SSHCommand(RemoteEndpoint{Host: "test@node"}, "--internal-helper"); err != nil {
		t.Fatal(err)
	}
}
