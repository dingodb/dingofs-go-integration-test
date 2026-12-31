package metascale

import (
	"context"
	"dingofs-test/internal/drivers/posix"
	"errors"
	"os"
	"testing"
)

func TestMountProtection(t *testing.T) {
	a := posix.Identity{Source: "volume", Root: "/", FSType: "fuse.dingofs", Device: "1"}
	b := a
	b.Device = "2"
	if e := ValidateMounts([]posix.Identity{a, b}); e != nil {
		t.Fatal(e)
	}
	for _, field := range []string{"Source", "Root", "Device", "FSType"} {
		c := b
		switch field {
		case "Source":
			c.Source = "different"
		case "Root":
			c.Root = "/other"
		case "Device":
			c.Device = a.Device
		case "FSType":
			c.FSType = "xfs"
		}
		if ValidateMounts([]posix.Identity{a, c}) == nil {
			t.Fatal(field)
		}
	}
}
func TestReplacementAndCancellation(t *testing.T) {
	parent := t.TempDir()
	path := parent + "/case"
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	original, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	j := job{opts: Options{Offline: true}, report: &Report{}}
	if e := j.cleanup([]string{path}, original); e == nil || j.report.CleanupConfirmed {
		t.Fatal("deleted replacement")
	}
	if _, e := os.Lstat(path); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r, e := Run(ctx, "scale.metadata.rename_10k", Options{Offline: true})
	if !errors.Is(e, context.Canceled) || len(r.Roots) != 0 || r.Status != "FAIL" {
		t.Fatal(r, e)
	}
}
func TestMonitorFailure(t *testing.T) {
	sentinel := errors.New("progress unavailable")
	r, e := Run(t.Context(), "stability.metadata.recreate_24h", Options{Offline: true, Progress: func(s Snapshot) error {
		if s.Rounds != 2 || s.Operations != 64 || len(s.Processes) != 1 || s.MaxRound <= 0 {
			return errors.New("invalid snapshot")
		}
		return sentinel
	}})
	if !errors.Is(e, sentinel) || r.Status != "FAIL" || !r.CleanupConfirmed {
		t.Fatal(r, e)
	}
	base := Sample{Start: "a", FD: 10, RSSKiB: 20}
	for _, s := range []Sample{{Start: "b"}, {Start: "a", FD: 12}, {Start: "a", RSSKiB: 22}} {
		if s.compare(base, 1, 1) == nil {
			t.Fatal(s)
		}
	}
	if _, e := samples([]int{os.Getpid(), os.Getpid()}, nil); e == nil {
		t.Fatal("duplicate pid")
	}
}

func TestMixedMetrics(t *testing.T) {
	var got Snapshot
	r, err := Run(t.Context(), "stability.metadata.mixed_24h", Options{Offline: true, Progress: func(s Snapshot) error { got = s; return nil }})
	if err != nil || r.Rounds != 2 || got.Operations != 400 {
		t.Fatal(r, err, got)
	}
	for op, count := range map[string]int{"lookup": 30, "create": 20, "unlink": 20, "rename": 10, "readdir": 10, "mkdir": 2, "rmdir": 2, "chmod": 3, "setxattr": 2} {
		v := got.Calls[op]
		if v.Count != count*4 || v.P95 > v.P99 || v.P99 > v.Max {
			t.Fatal(op, v)
		}
	}
}

func TestGenerationWrap(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(root+"/wide", 0700); err != nil {
		t.Fatal(err)
	}
	j := job{ctx: t.Context(), Plan: Plan{Operation: "large_directory"}, opts: Options{Offline: true}, roots: []string{root, root}, size: 20, batch: 10}
	p := manifest{}
	for i := 0; i < 20; i++ {
		name := l6Name("f", i)
		if err := p.add(root+"/wide", name, name); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 5; i++ {
		if err := j.mutate(p, i); err != nil {
			t.Fatal(err)
		}
		if err := j.verify(p, "wide"); err != nil {
			t.Fatal(err)
		}
	}
	if len(p) != 20 || p["g3-000000"].value == "" || p["g2-000019"].value == "" {
		t.Fatal(p)
	}
}

func TestPeerReplacementBlocksCleanup(t *testing.T) {
	root, peer := t.TempDir(), t.TempDir()
	info, e := os.Stat(root)
	if e != nil {
		t.Fatal(e)
	}
	j := job{opts: Options{Offline: true}, report: &Report{}}
	if err := j.cleanup([]string{root, peer}, info); err == nil || j.report.CleanupConfirmed {
		t.Fatal("peer replacement ignored")
	}
	if _, e = os.Stat(root); e != nil {
		t.Fatal(e)
	}
}

func TestRemovedNameOracles(t *testing.T) {
	for _, tc := range []struct{ op, stale string }{
		{"rename", "f000000"}, {"cross_parent_rename", "f000000"}, {"bulk_unlink", "f000519"},
		{"readdir_mutation", "f000003"}, {"hot_unlink", "f000005"},
		{"hot_rename", "b000004"}, {"hot_mixed", "r000005"},
	} {
		t.Run(tc.op, func(t *testing.T) {
			dir := t.TempDir()
			j := job{ctx: t.Context(), Plan: Plan{Operation: tc.op}, size: 520, batch: 2}
			p := manifest{"a000004": {}}
			if err := j.checkRemoved(dir, p); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("missing", dir+"/"+tc.stale); err != nil {
				t.Fatal(err)
			}
			if j.checkRemoved(dir, p) == nil {
				t.Fatal("stale name accepted")
			}
		})
	}
}
