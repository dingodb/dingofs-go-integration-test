package dingofs

import (
	"bufio"
	"context"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestReusedPIDDoesNotMatchOwnedProcess(t *testing.T) {
	want := environment.Resource{PID: 1234, StartToken: "boot-a:100", Owned: true}
	other := want
	other.StartToken = "boot-a:200"
	if sameProcess(want, other) {
		t.Fatal("reused pid matched")
	}
}
func TestStopRejectsUntrackedLiveProcess(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	d := &Driver{}
	err := d.Stop(context.Background(), environment.Resource{ID: "untracked", PID: cmd.Process.Pid, StartToken: "wrong-token", Owned: true})
	if err == nil {
		t.Fatal("accepted untracked process")
	}
	if err = cmd.Process.Signal(syscall.Signal(0)); err != nil {
		t.Fatal("unrelated process killed")
	}
}
func TestManagedRefusesIncompleteConfiguration(t *testing.T) {
	d := &Driver{}
	if _, err := d.Start(context.Background(), environment.GroupSpec{WorkRoot: t.TempDir()}, environment.ClientSpec{}); err == nil {
		t.Fatal("unsafe start accepted")
	}
}
func TestMain(m *testing.M) {
	probeExit, _ := strconv.Atoi(os.Getenv("DINGOFS_TEST_PROBE_EXIT"))
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "--help" || os.Args[1] == "--tmpl") {
		if diagnostic := os.Getenv("DINGOFS_TEST_PROBE_STDERR"); diagnostic != "" {
			fmt.Fprintln(os.Stderr, diagnostic)
		}
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--internal-prepare-local":
			if err := executor.ServePrepareLocal(os.Stdin, os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			os.Exit(0)
		case "--version":
			fmt.Println("fixture-client-1")
			os.Exit(probeExit)
		case "--help":
			fmt.Println("dingo-client [OPTIONS] <meta-url> <mountpoint>")
			os.Exit(probeExit)
		case "--tmpl":
			for _, k := range []string{"cache_store", "enable_cache", "enable_stage", "cache_group", "vfs_data_writeback", "cache_dir", "log_dir", "daemonize", "secret_key"} {
				fmt.Printf("--%s=\n", k)
			}
			os.Exit(probeExit)
		case "--conf":
			conf, err := os.ReadFile(os.Args[2])
			if err != nil {
				os.Exit(2)
			}
			if strings.Contains(os.Args[len(os.Args)-2], "earlyexit") {
				os.Exit(7)
			}
			ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM)
			defer cancel()
			fmt.Printf("Current flags:\n%s", conf)
			<-ctx.Done()
			os.Exit(0)
		case "--slow-stop":
			ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM)
			defer cancel()
			fmt.Println("ready")
			<-ctx.Done()
			time.Sleep(2500 * time.Millisecond)
			os.Exit(0)
		}
	}
	_ = os.Setenv("GORACE", os.Getenv("GORACE")+" atexit_sleep_ms=0")
	os.Exit(m.Run())
}

func TestStopWaitsForConfirmedGracefulExit(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--slow-stop")
	cmd.Env = append(os.Environ(), "GORACE=atexit_sleep_ms=0")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill() }()
	if line, e := bufio.NewReader(stdout).ReadString('\n'); e != nil || line != "ready\n" {
		t.Fatalf("fixture did not become ready: %q %v", line, e)
	}
	r, err := processIdentity(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	r.ID = "slow-stop"
	r.Path = t.TempDir()
	done := make(chan struct{})
	p := &process{cmd: cmd, done: done, resource: r}
	go func() { p.err = cmd.Wait(); close(done) }()
	d := &Driver{processes: map[string]*process{r.ID: p}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := d.Stop(ctx, r); err != nil {
		t.Fatalf("graceful exit was reported as residual: %v", err)
	}
}
func TestStopHonorsConfiguredTimeout(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--slow-stop")
	cmd.Env = append(os.Environ(), "GORACE=atexit_sleep_ms=0")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill() }()
	if line, e := bufio.NewReader(stdout).ReadString('\n'); e != nil || line != "ready\n" {
		t.Fatalf("fixture did not become ready: %q %v", line, e)
	}
	r, err := processIdentity(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	r.ID = "configured-stop"
	r.Path = t.TempDir()
	done := make(chan struct{})
	p := &process{cmd: cmd, done: done, resource: r, group: environment.GroupSpec{Lifecycle: environment.LifecycleSpec{StopTimeout: time.Second}}}
	go func() { p.err = cmd.Wait(); close(done) }()
	d := &Driver{processes: map[string]*process{r.ID: p}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := d.Stop(ctx, r); err == nil || !strings.Contains(err.Error(), "client did not stop") {
		t.Fatalf("configured stop timeout ignored: %v", err)
	}
	<-done
}
func TestProbeBinaryAcceptsInformationalExitOne(t *testing.T) {
	t.Setenv("DINGOFS_TEST_PROBE_EXIT", "1")
	bin, _ := os.Executable()
	e, err := ProbeBinary(context.Background(), bin)
	if err != nil || !strings.Contains(e.Version, "fixture-client-1") || !strings.Contains(e.Template, "--enable_cache=") {
		t.Fatalf("valid informational output rejected: %+v %v", e, err)
	}
}
func TestProbeBinaryRejectsOtherFailures(t *testing.T) {
	for _, tc := range []struct{ code, diagnostic string }{{"2", ""}, {"1", "invalid configuration"}} {
		t.Run(tc.code+tc.diagnostic, func(t *testing.T) {
			t.Setenv("DINGOFS_TEST_PROBE_EXIT", tc.code)
			t.Setenv("DINGOFS_TEST_PROBE_STDERR", tc.diagnostic)
			bin, _ := os.Executable()
			if _, err := ProbeBinary(context.Background(), bin); err == nil {
				t.Fatal("real failure accepted")
			}
		})
	}
}

// Bound the readiness phase itself. Instrumented child startup, CLI probes
// and workspace preparation can consume a short end-to-end deadline before
// the fixture has even started a process.
type readinessFixture struct {
	*Driver
	attempted bool
}

func (d *readinessFixture) Ready(ctx context.Context, r environment.Resource) (environment.Resource, error) {
	d.attempted = true
	bounded, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()
	return d.Driver.Ready(bounded, r)
}

func TestManagedRealSubprocessReadinessFailureRollsBack(t *testing.T) {
	for _, fs := range []string{"fixture", "earlyexit"} {
		t.Run(fs, func(t *testing.T) {
			bin, _ := os.Executable()
			g := environment.GroupSpec{ID: "g", Mode: "managed", RunID: "run", SessionID: "session", Filesystem: fs, ClientBinary: bin, WorkRoot: t.TempDir(), OutputDir: t.TempDir(), MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{"test:local-read-on": {CacheStore: "disk", EnableCache: true}}, Clients: []environment.ClientSpec{{Role: "client1", Profile: "test:local-read-on"}}}
			d := &readinessFixture{Driver: &Driver{Helper: bin}}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			s, err := environment.NewManager().Prepare(ctx, g, d)
			if err == nil || s == nil || s.State() != "Closed" {
				t.Fatalf("session=%v error=%v", s, err)
			}
			if !d.attempted || len(s.Resources()) != 1 {
				t.Fatalf("missing readiness attempt or resource journal during preparation: %v", err)
			}
			r := s.Resources()[0]
			if r.PID == 0 || r.StartToken == "" {
				t.Fatal("missing actual identity", r)
			}
			p, _ := d.lookup(r)
			select {
			case <-p.done:
			default:
				t.Fatal("owned process leaked")
			}
		})
	}
}
func TestStopRejectsReusedTrackedIdentity(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	id, err := processIdentity(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	id.ID = "tracked"
	id.StartToken += "-other"
	id.Path = filepath.Join(t.TempDir(), "mount")
	d := &Driver{processes: map[string]*process{id.ID: {cmd: cmd, done: make(chan struct{}), resource: id}}}
	if err = d.Stop(context.Background(), id); err == nil {
		t.Fatal("reused identity accepted")
	}
	if err = cmd.Process.Signal(syscall.Signal(0)); err != nil {
		t.Fatal("wrong process signalled")
	}
}

func TestHealthFilesIsolateConcurrentGroupSessions(t *testing.T) {
	mount := t.TempDir()
	a := healthStartSpec(environment.GroupSpec{RunID: "same-run", SessionID: "session-a"}, environment.Resource{Role: "client2", Path: mount})
	b := healthStartSpec(environment.GroupSpec{RunID: "same-run", SessionID: "session-b"}, environment.Resource{Role: "client2", Path: mount})
	first, err := posix.OpenView(a.Mount)
	if err != nil {
		t.Fatal(err)
	}
	second, err := posix.OpenView(b.Mount)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close(true)
	for _, probe := range []struct {
		root *posix.Root
		name string
	}{
		{first, healthProbeFile(a)},
		{second, healthProbeFile(b)},
	} {
		f, err := probe.root.OpenFile(probe.name, true)
		if err != nil {
			t.Fatalf("create health file %q: %v", probe.name, err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err = first.Close(true); err != nil {
		t.Fatal(err)
	}
	f, err := second.OpenFile(healthProbeFile(b), false)
	if err != nil {
		t.Fatalf("first health cleanup affected second probe: %v", err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestHealthSpecPinsObservedMountID(t *testing.T) {
	identity := posix.Identity{MountID: 42, Root: "/scope", FSType: "fuse.dingofs", Source: "DingoFS:test", Device: "0:42", HostID: "host-a"}
	spec := healthStartSpec(environment.GroupSpec{RunID: "run", SessionID: "session"}, environment.Resource{Role: "client2", Path: "/mnt/test", Identity: identity})
	if spec.ExpectedIdentity != nil || spec.ExpectedMountID != identity.MountID {
		t.Fatalf("health helper did not pin observed mount id: identity=%+v mount_id=%d", spec.ExpectedIdentity, spec.ExpectedMountID)
	}
	if !spec.OperationViewRoot {
		t.Fatal("health probe created a persistent test namespace")
	}
}

func TestManagedSubdirIdentityKeepsFuseMountRoot(t *testing.T) {
	identity := posix.Identity{MountID: 42, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:test", Device: "0:42", HostID: "host-a"}
	if err := validateManagedMountIdentity(identity, 42, "test"); err != nil {
		t.Fatalf("valid subdir-backed FUSE mount rejected: %v", err)
	}
	identity.Root = "/scope"
	if err := validateManagedMountIdentity(identity, 42, "test"); err == nil {
		t.Fatal("non-root FUSE mount identity accepted")
	}
}

func TestSubdirMountRootRequiresDirectory(t *testing.T) {
	if err := validateSubdirMountMode(os.ModeDir | 0700); err != nil {
		t.Fatalf("directory mount root rejected: %v", err)
	}
	if err := validateSubdirMountMode(0600); err == nil {
		t.Fatal("regular file accepted as subdirectory mount root")
	}
}
