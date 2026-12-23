package dingofs

import (
	"bytes"
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestManagedFramesBounded(t *testing.T) {
	var b bytes.Buffer
	if err := writeManagedFrame(&b, managedRequest{Op: "probe", Version: 1}); err != nil {
		t.Fatal(err)
	}
	var r managedRequest
	if err := readManagedFrame(&b, &r); err != nil || r.Op != "probe" {
		t.Fatalf("%+v %v", r, err)
	}
	if err := readManagedFrame(bytes.NewReader([]byte{255, 255, 255, 255}), &r); err == nil {
		t.Fatal("oversized frame accepted")
	}
}
func TestRemoteCrashCapability(t *testing.T) {
	d := &Driver{}
	if err := d.CrashWriter(context.Background(), environment.Resource{Host: "host"}); err == nil || !bytes.Contains([]byte(err.Error()), []byte("unsupported")) {
		t.Fatalf("%v", err)
	}
}

func TestManagedServerProcess(t *testing.T) {
	if os.Getenv("DINGO_MANAGED_TEST_SERVER") != "1" {
		return
	}
	if err := ServeManaged(context.Background(), os.Stdin, os.Stdout); err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}
func TestRemoteProbeThroughSSH(t *testing.T) {
	dir := t.TempDir()
	ssh := "#!/bin/sh\nexec '" + os.Args[0] + "' -test.run=TestManagedServerProcess\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(ssh), 0700); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, "client")
	script := "#!/bin/sh\ncase \"$1\" in\n--version) echo v1;;\n--help) echo 'meta-url mountpoint';;\n--tmpl) echo '--foo=bar';;\nesac\n"
	if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("DINGO_MANAGED_TEST_SERVER", "1")
	ev, err := ProbeBinaryOnEndpoint(context.Background(), "", executor.RemoteEndpoint{Host: "host", Helper: "/usr/bin/dingofs-test-runner", Port: 2222}, binary)
	if err != nil || strings.TrimSpace(ev.Version) != "v1" {
		t.Fatalf("%+v %v", ev, err)
	}
}
func TestRemoteLossDoesNotConfirmStop(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\nexit 255\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	_, err := ProbeBinaryOnEndpoint(context.Background(), "", executor.RemoteEndpoint{Host: "host", Helper: "/helper"}, "/client")
	if err == nil || !strings.Contains(err.Error(), "unconfirmed") {
		t.Fatalf("%v", err)
	}
}

func TestRemoteCallDeadlineReportsUnconfirmed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\nexec sleep 10\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := ProbeBinaryOnEndpoint(ctx, "", executor.RemoteEndpoint{Host: "host", Helper: "/helper"}, "/client")
	if err == nil || !strings.Contains(err.Error(), "unconfirmed") || time.Since(start) > time.Second {
		t.Fatalf("%v after %v", err, time.Since(start))
	}
}
func TestManagedOwnershipRejectsChangedPath(t *testing.T) {
	r := environment.Resource{ID: "session-writer", Role: "client1", PID: 2, StartToken: "token", Executable: "/client", Owned: true, Path: "/work/mount", CacheDir: "/work/cache"}
	if !managedOwned(r, r) {
		t.Fatal("owner rejected")
	}
	changed := r
	changed.Path = "/other"
	if managedOwned(r, changed) {
		t.Fatal("changed path accepted")
	}
}
func TestManagedServerCancellation(t *testing.T) {
	in, w := io.Pipe()
	defer in.Close()
	defer w.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ServeManaged(ctx, in, io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
}

func TestRemoteOwnedStartReadyFailureStopAndRestart(t *testing.T) {
	dir := t.TempDir()
	bin, _ := os.Executable()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\nexec '"+bin+"' -test.run=TestManagedServerProcess\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("DINGO_MANAGED_TEST_SERVER", "1")
	g := environment.GroupSpec{ID: "g", Mode: "managed", RunID: "run", Filesystem: "earlyexit", ClientBinary: bin, WorkRoot: t.TempDir(), OutputDir: t.TempDir(), MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{"test:local-read-on": {CacheStore: "disk", EnableCache: true}}}
	base := filepath.Join(t.TempDir(), "base.conf")
	if err := os.WriteFile(base, []byte("--enable_cache=false\n"), 0600); err != nil {
		t.Fatal(err)
	}
	g.ClientBaseConfig = base
	c := environment.ClientSpec{OverrideFlags: map[string]string{"secret_key": "client-roundtrip", "enable_cache": "false"}, Role: "client1", Host: "host", RemoteHelper: "/helper", Profile: "test:local-read-on"}
	d := &Driver{Helper: bin}
	for _, session := range []string{"first", "second", "health-timeout"} {
		g.SessionID = session
		if session == "health-timeout" {
			// Keep the process alive without a mount. Ready must return the
			// health failure while the supervisor can still acknowledge Stop.
			g.Filesystem = "fixture"
			g.Lifecycle.HealthTimeout = 100 * time.Millisecond
		}
		r, err := d.Start(context.Background(), g, c)
		if err != nil {
			t.Fatal(err)
		}
		if r.BaseConfig == nil || r.ConfigFile == nil || r.BaseConfig.Path != base {
			t.Fatal("remote configuration evidence lost", r)
		}
		raw, e := os.ReadFile(r.ConfigFile.Path)
		if e != nil || !strings.Contains(string(raw), "--secret_key=client-roundtrip\n") || !strings.Contains(string(raw), "--enable_cache=true\n") {
			t.Fatal("remote override or profile precedence wrong", e)
		}
		if r.Host != "host" || r.PID == 0 || r.StartToken == "" {
			t.Fatalf("missing remote identity: %+v", r)
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_, err = d.Ready(ctx, r)
		cancel()
		if err == nil {
			t.Fatal("nonmounting client became ready")
		}
		if session == "health-timeout" && (!strings.Contains(err.Error(), "remote managed ready") || !strings.Contains(err.Error(), "deadline exceeded")) {
			t.Fatalf("expected a remote health timeout, got %v", err)
		}
		if err = d.Stop(context.Background(), r); err != nil {
			t.Fatal(err)
		}
		if _, err = processIdentity(r.PID); !os.IsNotExist(err) {
			t.Fatalf("client still alive: %v", err)
		}
	}
}

func TestManagedLifecycleTimeoutLimit(t *testing.T) {
	for _, tc := range []struct {
		op      string
		timeout time.Duration
		accept  bool
	}{
		{"ready", 3 * time.Minute, true},
		{"ready", 10*time.Minute + time.Second, false},
		{"start", 2 * time.Minute, false},
		{"stop", 3 * time.Minute, true},
		{"stop", 10*time.Minute + time.Second, false},
	} {
		var in, out bytes.Buffer
		if err := writeManagedFrame(&in, managedRequest{Op: tc.op, Version: managedVersion, Timeout: tc.timeout}); err != nil {
			t.Fatal(err)
		}
		err := ServeManaged(context.Background(), &in, &out)
		if tc.accept {
			var res managedResponse
			if err != nil || readManagedFrame(&out, &res) != nil || !strings.Contains(res.Error, "ownership mismatch") {
				t.Fatalf("expected ownership validation, got %v %q", err, res.Error)
			}
		} else if err == nil || !strings.Contains(err.Error(), "invalid managed request") {
			t.Fatalf("unexpected result for %s %v: %v", tc.op, tc.timeout, err)
		}
	}
}

func TestRemoteStartTransportLossQuarantinesSession(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\nexit 255\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	g := environment.GroupSpec{ID: "g", Mode: "managed", RunID: "run", SessionID: "session", Filesystem: "fixture", ClientBinary: "/client", WorkRoot: t.TempDir(), OutputDir: t.TempDir(), Clients: []environment.ClientSpec{{Role: "client1", Host: "host", RemoteHelper: "/helper"}}}
	s, err := environment.NewManager().Prepare(context.Background(), g, &Driver{Helper: "/helper"})
	var residual *executor.ResidualError
	if !errors.As(err, &residual) || s == nil || s.State() != "Quarantined" {
		t.Fatalf("session=%v error=%v", s, err)
	}
}

// Inspect the actual wire budget without sleeping through a slow FUSE shutdown.
func TestRemoteStopBudget(t *testing.T) {
	for _, tc := range []struct{ stop, parent, want time.Duration }{
		{30 * time.Second, 5 * time.Minute, time.Minute},
		{3 * time.Minute, 5 * time.Minute, 3 * time.Minute},
		{3 * time.Minute, 20 * time.Second, 20 * time.Second},
		{12 * time.Minute, 15 * time.Minute, 10 * time.Minute},
	} {
		var reply bytes.Buffer
		if err := writeManagedFrame(&reply, managedResponse{Version: managedVersion}); err != nil {
			t.Fatal(err)
		}
		reader, writer := io.Pipe()
		session := remoteManaged{in: writer, out: io.NopCloser(&reply), stopTimeout: tc.stop}
		ctx, cancel := context.WithTimeout(t.Context(), tc.parent)
		done := make(chan error, 1)
		go func() { _, err := session.call(ctx, managedRequest{Op: "stop"}); writer.Close(); done <- err }()
		var req managedRequest
		err := readManagedFrame(reader, &req)
		reader.Close()
		callErr := <-done
		cancel()
		if err != nil || callErr != nil || req.Timeout > tc.want || req.Timeout < tc.want-time.Second {
			t.Fatalf("stop=%v parent=%v got %v, want %v: %v / %v", tc.stop, tc.parent, req.Timeout, tc.want, err, callErr)
		}
	}
}
