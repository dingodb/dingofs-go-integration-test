package posixtools

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const configs = "../../../configs/posix"

func fixture(t *testing.T) config {
	t.Helper()
	c, err := load(configs, "16")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestMigratedInventory(t *testing.T) {
	c := fixture(t)
	if len(c.List.Xfstests.Include) != 269 || len(c.List.Xfstests.Profiles["regression"]) != 148 || len(c.Stress.Allowed) != 18 {
		t.Fatal("missing legacy inventory")
	}
	if err := verify("../../../tools/xfstests/mount.fuse.dingofs", c.Versions.Xfstests.Hash); err != nil {
		t.Fatal(err)
	}
	jobs, err := c.plan(options{tool: "all", profile: "smoke"})
	if err != nil || len(jobs) != 8 {
		t.Fatal(jobs, err)
	}
	for i, id := range []string{"seed-101", "seed-202", "seed-1101", "generic/001", "generic/002", "generic/005", "generic/023", "generic/028"} {
		if jobs[i].ID != id {
			t.Fatal(jobs[i])
		}
	}
	jobs, err = c.plan(options{tool: "all", profile: "nightly"})
	if err != nil || len(jobs) != 14 || jobs[10].Seed <= 0 || jobs[11].Seed != 1101 || jobs[13].Seconds != 900 {
		t.Fatal(jobs, err)
	}
}

func TestReplayAndArgs(t *testing.T) {
	c := fixture(t)
	for _, tool := range []string{"fsx", "fsstress"} {
		jobs, err := c.plan(options{tool: tool, profile: "nightly", seed: 12345})
		if err != nil || len(jobs) != 1 {
			t.Fatal(jobs, err)
		}
		args, err := c.args(jobs[0], t.TempDir(), "/work")
		if err != nil || !slices.Contains(args, "12345") {
			t.Fatal(args, err)
		}
		if tool == "fsstress" && (args[1] != "-z" || !slices.Contains(args, "--duration=900") || !slices.Contains(args, "write=8")) {
			t.Fatal(args)
		}
		if tool == "fsx" && (args[1] != "-u" || !slices.Contains(args, "1073741824")) {
			t.Fatal(args)
		}
	}
	c, err := load(configs, "16-bj-minio")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	jobs, err := c.plan(options{tool: "xfstests", profile: "smoke", id: "generic/002"})
	if err != nil || len(jobs) != 1 {
		t.Fatal(err)
	}
	args, err := c.args(jobs[0], dir, "")
	if err != nil || args[len(args)-1] != "generic/002" {
		t.Fatal(args, err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "host-options.conf"))
	if err != nil || !strings.Contains(string(b), "SCRATCH_DEV=xfscratch-bj-minio\n") {
		t.Fatal(string(b), err)
	}
}

func TestReject(t *testing.T) {
	c := fixture(t)
	for _, o := range []options{{tool: "xfstests", profile: "smoke", id: "generic/476"}, {tool: "xfstests", profile: "nightly"}, {tool: "all", profile: "smoke", seed: 1}, {tool: "fsx", profile: "smoke", id: "generic/001"}, {tool: "fsstress", profile: "smoke", seed: -1}} {
		if _, err := c.plan(o); err == nil {
			t.Fatal(o)
		}
	}
	c.Stress.Allowed["append"] = 1
	if _, err := c.ops(); err == nil {
		t.Fatal("forbidden op")
	}
	c.List.Xfstests.Include[0].Qualification = "candidate"
	if _, err := c.plan(options{tool: "xfstests", profile: "smoke"}); err == nil {
		t.Fatal("candidate accepted")
	}
	if err := c.cleanup(job{Tool: "fsx"}, "/tmp/go-posix-1"); err == nil {
		t.Fatal("unsafe cleanup")
	}
}

func TestResultClassification(t *testing.T) {
	for _, tt := range []struct {
		tool    string
		rc      int
		log     string
		seconds int
		want    string
	}{
		{"fsx", 124, "", 120, "PASS"}, {"fsx", 124, "", 1, "TIMEOUT"}, {"fsx", 124, "READ BAD DATA", 120, "FAIL"},
		{"fsstress", 124, "", 150, "TIMEOUT"}, {"fsstress", 1, "", 1, "FAIL"},
		{"xfstests", 0, "Ran: generic/001\nPassed all 1 tests", 1, "PASS"},
		{"xfstests", 0, "Not run: generic/001", 1, "SKIP"}, {"xfstests", 0, "XPASS", 1, "XPASS"},
		{"xfstests", 0, "Failures: generic/001", 1, "FAIL"}, {"xfstests", 0, "", 1, "ERROR"},
	} {
		if got := classify(job{Tool: tt.tool, Seconds: 120, ID: "generic/001"}, tt.rc, tt.log, time.Duration(tt.seconds)*time.Second); got != tt.want {
			t.Errorf("%+v got %s", tt, got)
		}
	}
}

func TestDryRunOffline(t *testing.T) {
	var buf bytes.Buffer
	if Main(context.Background(), []string{"run", "--dry-run", "--config-dir", configs, "--tool", "fsx", "--seed", "123"}, &buf, &buf) != 0 || !strings.Contains(buf.String(), "seed-123") {
		t.Fatal(buf.String())
	}
}

func TestIsolatedSeed(t *testing.T) {
	c := fixture(t)
	root := t.TempDir()
	c.Env.Root = root
	c.Versions.Results = root
	mount := c.mount("fsx")
	if err := os.Mkdir(mount, 0700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(mount, "prior")
	if err := os.WriteFile(sentinel, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	write := func(name, script string) string {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("findmnt", "echo DingoFS:fsx-test fuse.dingofs")
	write("sudo", "exit 1")
	c.Versions.Fsx.Binary = write("fsx", `for last do :; done
 echo data > "$last"
 echo "completed"`)
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	jobs, err := c.plan(options{tool: "fsx", profile: "smoke", seed: 99})
	if err != nil {
		t.Fatal(err)
	}
	r := result{job: jobs[0], Directory: filepath.Join(root, "out")}
	if err = c.runOne(context.Background(), &r); err != nil || r.Status != "PASS" || r.Cleanup != "PASS" {
		t.Fatal(r, err)
	}
	if _, err = os.Stat(r.Work); !os.IsNotExist(err) {
		t.Fatal("work remains", err)
	}
	if b, err := os.ReadFile(sentinel); err != nil || string(b) != "preserve" {
		t.Fatal("prior data affected", err)
	}
	write("findmnt", "echo DingoFS:other fuse.dingofs")
	if err = c.runOne(context.Background(), &r); err == nil {
		t.Fatal("unsafe mount accepted")
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cmd := command(ctx, "sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := cmd.Wait(); err == nil {
		t.Fatal("unexpected success")
	}
	if classify(job{Tool: "fsx", Seconds: 120}, -1, "", 130*time.Second) != "TIMEOUT" {
		t.Fatal("forced termination incorrectly reported")
	}
}
