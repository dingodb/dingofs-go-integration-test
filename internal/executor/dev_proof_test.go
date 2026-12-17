package executor

import (
	"context"
	"dingofs-test/internal/steptrace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDevBuildProof(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	digest, _, e := InspectDevBuild(t.Context(), RemoteEndpoint{}, exe, nil)
	if e != nil {
		t.Fatal(e)
	}
	p, e := ConfirmLaunch(os.Getpid(), "t", exe, digest, nil)
	if e != nil || p.ActualSHA256 != digest {
		t.Fatal(p, e)
	}
	if _, e = ConfirmLaunch(os.Getpid(), "t", exe, strings.Repeat("0", 64), nil); e == nil {
		t.Fatal("digest mismatch accepted")
	}
	if _, e = ConfirmLaunch(os.Getpid(), "t", "/bin/true", digest, nil); e == nil {
		t.Fatal("other inode accepted")
	}
}
func TestDevTemplateChecks(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "dummy")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho --log_v=0\necho '# --empty='\necho --secret=abc\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := InspectDevBuild(t.Context(), RemoteEndpoint{}, bin, nil); err == nil {
		t.Fatal("non-ELF accepted")
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_DEV_TEMPLATE", "1")
	_, v, err := InspectDevBuild(t.Context(), RemoteEndpoint{}, bin, []string{"log_v", "empty", "secret"})
	if err != nil || v["log_v"] != "0" || v["secret"] != "[REDACTED]" {
		t.Fatal(v, err)
	}
	for _, k := range []string{"wrong", "bad'arg"} {
		if _, _, e := InspectDevBuild(t.Context(), RemoteEndpoint{}, bin, []string{k}); e == nil {
			t.Fatal(k)
		}
	}
}
func TestDevWorkspaceOwnership(t *testing.T) {
	ep := RemoteEndpoint{}
	dir := t.TempDir()
	p := filepath.Join(dir, strings.Repeat("b", 32))
	id, err := DevWorkspace(t.Context(), ep, p, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = DevWorkspace(t.Context(), ep, p, ""); err == nil {
		t.Fatal("reused occupied root")
	}
	if _, err = DevWorkspace(t.Context(), ep, p, "1:2"); err == nil {
		t.Fatal("deleted wrong root")
	}
	sibling := filepath.Join(dir, "keep")
	if err = os.WriteFile(sibling, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(sibling, filepath.Join(p, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err = DevWorkspace(t.Context(), ep, p, id); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(p); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err = os.Stat(sibling); err != nil {
		t.Fatal(err)
	}
}

func TestDevHeldAndAppendEvidence(t *testing.T) {
	w, _ := startTestHelper(t)
	rec := &steptrace.Recorder{}
	ctx := steptrace.WithRecorder(t.Context(), rec)
	err := steptrace.Run(ctx, steptrace.Info{ID: "io"}, func(ctx context.Context) error {
		if _, err := w.WriteFile(ctx, "payload", []byte("abc")); err != nil {
			return err
		}
		if _, err := w.AppendFile(ctx, "payload", []byte("d")); err != nil {
			return err
		}
		if _, err := w.OpenHeld(ctx, "payload", false); err != nil {
			return err
		}
		if _, _, err := w.ReadHeldAt(ctx, 4, 1); err != nil {
			return err
		}
		_, err := w.CloseHeld(ctx)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]steptrace.FileCall{}
	for _, e := range rec.Snapshot()[0].HelperEvents {
		for _, c := range e.Calls {
			seen[c.API] = c
		}
	}
	a, h, r := seen["Root.AppendFile"], seen["Root.OpenHeld"], seen["HeldFile.ReadAt"]
	if a.Flags == nil || *a.Flags&os.O_APPEND == 0 || h.Flags == nil || r.FD != h.FD || r.Count == nil || *r.Count != 1 || r.Returned == nil || *r.Returned != 0 || r.Error != "" || seen["HeldFile.Close"].FD != h.FD {
		t.Fatalf("calls %+v", seen)
	}
}
