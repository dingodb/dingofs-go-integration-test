package control

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestControllerExecutesAllowlistedArgvAndJournals(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	c, err := New(Config{DingoBinary: tool, Filesystem: "fixture", MDS: "127.0.0.1:6700", OutputDir: dir, SessionID: "session", Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	e, err := c.execute(context.Background(), FamilyDirStat, "info", "--path", "a b")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(e.Stdout), "a b") || strings.Contains(string(e.Stdout), "a\nb") {
		t.Fatalf("stdout=%q", e.Stdout)
	}
	if _, err := os.Stat(filepath.Join(dir, "session-control.json")); err != nil {
		t.Fatal(err)
	}
}

func TestControllerRejectsUnknownFamilyAndBoundsOutput(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\nyes x | head -c 70000\n"), 0700); err != nil {
		t.Fatal(err)
	}
	c, err := New(Config{DingoBinary: tool, Filesystem: "fixture", MDS: "m", OutputDir: dir, SessionID: "s", Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.execute(context.Background(), Family("shell")); err == nil {
		t.Fatal("unknown family accepted")
	}
	if _, err = c.execute(context.Background(), FamilyDirStat, "info"); err == nil {
		t.Fatal("oversized output accepted")
	}
}

func TestUnsupportedControlNeverExecutes(t *testing.T) {
	c := &Controller{}
	ctx := context.Background()
	if _, err := c.SetFilesystemQuota(ctx, 8192, 8); err == nil {
		t.Fatal("unsupported quota accepted")
	}
	if _, err := c.WarmupDirectory(ctx, "scope"); err == nil {
		t.Fatal("unsupported warmup accepted")
	}
	if _, err := c.TrashRestore(ctx, TrashEntry{}); err == nil {
		t.Fatal("unsupported trash accepted")
	}
	if len(c.journal) != 0 {
		t.Fatal("unsupported operation executed")
	}
}
