package cachegroup

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"
)

func testSessionOptions(t *testing.T) SessionOptions {
	t.Helper()
	return SessionOptions{RunID: "run", CaseID: "cache_node.start", OutputDir: t.TempDir(), MDS: []string{"127.0.0.1:6700"}, Pool: Pool{Name: "test", ClusterID: "cluster", DingoBinary: "/bin/true", GroupPrefix: "cache-test", Nodes: []Node{{ID: "a", Binary: "/bin/true", WorkRoot: filepath.Join(t.TempDir(), "cache"), ListenIP: "127.0.0.1", ListenPort: 51020}}}, Members: []string{"one"}, Timeout: 5 * time.Second, CleanupTimeout: 5 * time.Second}
}

func TestSessionRejectsInvalidDiskLayout(t *testing.T) {
	for _, layout := range []DiskLayout{
		{Directories: []DiskDirectory{{Index: 1}}},
		{Directories: []DiskDirectory{{Index: 0, CapacityBytes: -1}}},
		{Directories: []DiskDirectory{{Index: 0}, {Index: 1}}, Fixture: true, FreeSpaceRatio: .10},
		{Directories: []DiskDirectory{{Index: 0}}, Fixture: true, FreeSpaceRatio: .07},
	} {
		o := testSessionOptions(t)
		o.DiskLayout = layout
		if err := validateSessionOptions(o); err == nil {
			t.Fatalf("invalid layout accepted: %+v", layout)
		}
	}
}

type observationNode struct{ resource NodeResource }

func (n *observationNode) call(_ context.Context, q nodeRequest) (NodeResource, error) {
	r := n.resource
	if q.Op == "cache_var" {
		if r.ObservedVars == nil {
			r.ObservedVars = map[string]string{}
		}
		if q.Observation == "dingofs_disk_cache_0_cache_full" {
			r.ObservedVars[q.Observation] = "0"
		} else {
			r.ObservedVars[q.Observation] = "1"
		}
	}
	if q.Op == "cache_log" && q.Observation == "90.00" {
		r.ObservedLogMarkers = []string{"90.00"}
	}
	n.resource = r
	return r, nil
}
func (n *observationNode) close() error { return nil }

func TestSessionDiskObservationsKeepIndexesAndMarkersSeparate(t *testing.T) {
	r := NodeResource{Role: "member1", SessionID: "session", MemberID: "member", ObservedVars: map[string]string{}}
	n := &observationNode{resource: r}
	s := &Session{options: SessionOptions{Timeout: time.Second}, nodes: map[string]nodeConnection{"member1": n}, evidence: SessionEvidence{Resources: []NodeResource{r}}}
	a, err := s.CacheVar(context.Background(), "member1", "dingofs_disk_cache_0_cache_full")
	if err != nil || a != "0" {
		t.Fatalf("index0=%q err=%v", a, err)
	}
	b, err := s.CacheVar(context.Background(), "member1", "dingofs_disk_cache_1_cache_full")
	if err != nil || b != "1" {
		t.Fatalf("index1=%q err=%v", b, err)
	}
	found, err := s.CacheLogContains(context.Background(), "member1", "90.00")
	if err != nil || !found {
		t.Fatalf("marker=%v err=%v", found, err)
	}
	missing, err := s.CacheLogContains(context.Background(), "member1", "95.00")
	if err != nil || missing {
		t.Fatalf("wrong marker=%v err=%v", missing, err)
	}
}

func TestSSHPasswordExcludedFromEvidenceAndSavedForRecovery(t *testing.T) {
	opts := testSessionOptions(t)
	opts.Pool.Nodes[0].SSHPassword = "secret-value"
	s := &Session{options: opts, journal: filepath.Join(t.TempDir(), "session.json")}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(s.journal)
	if err != nil {
		t.Fatal(err)
	}
	var journal sessionJournal
	if err := json.Unmarshal(b, &journal); err != nil || journal.SSHPasswords["a"] != "secret-value" {
		t.Fatal("password missing from private recovery journal")
	}
	if info, err := os.Stat(s.journal); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("recovery journal permissions: %v, %v", info, err)
	}
	public, err := json.Marshal(opts)
	if err != nil || bytes.Contains(public, []byte("secret-value")) {
		t.Fatal("SSH password leaked through session options JSON")
	}
}
func TestSessionOptionsRejectUnsafeOwnership(t *testing.T) {
	for _, mutate := range []func(*SessionOptions){func(o *SessionOptions) { o.Pool.Nodes[0].WorkRoot = "/" }, func(o *SessionOptions) { o.Members = []string{"../escape"} }, func(o *SessionOptions) { o.InitialOnline = []string{"missing"} }, func(o *SessionOptions) { o.Pool.Nodes[0].ListenPort = 0 }, func(o *SessionOptions) { o.Pool.ClusterID = "" }} {
		o := testSessionOptions(t)
		mutate(&o)
		if err := validateSessionOptions(o); err == nil {
			t.Fatal("unsafe options accepted")
		}
	}
}
func TestRemoteQueryCannotMaskUnavailableCleanupCLI(t *testing.T) {
	o := testSessionOptions(t)
	o.Pool.QueryEndpoint.Host = "controller@example.invalid"
	o.Pool.DingoBinary = filepath.Join(t.TempDir(), "dingo")
	if err := os.WriteFile(o.Pool.DingoBinary, []byte("not executable"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := PlanSession(context.Background(), o); err == nil || !strings.Contains(err.Error(), "on the controller") {
		t.Fatalf("plan should reject inaccessible cleanup CLI before probing: %v", err)
	}
	if s, err := NewSession(context.Background(), o); s != nil || err == nil || !strings.Contains(err.Error(), "on the controller") {
		t.Fatalf("session should fail before leasing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(o.OutputDir, "cache-sessions")); !os.IsNotExist(err) {
		t.Fatal("unexpected session journal directory")
	}
}

func TestPlanSessionNeverCreatesWorkRoot(t *testing.T) {
	o := testSessionOptions(t)
	// Unsupported binary must block without preparing filesystem resources.
	if err := PlanSession(context.Background(), o); err == nil {
		t.Fatal("unsupported template accepted")
	}
	if _, err := os.Stat(o.Pool.Nodes[0].WorkRoot); !os.IsNotExist(err) {
		t.Fatalf("plan created work root: %v", err)
	}
}

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(os.Getenv("CACHE_TEST_VERSION_REPLY"))
		os.Exit(1) // DingoFS returns 1 after printing --version.
	}
	if len(os.Args) > 1 && os.Args[1] == "--internal-cache-node" {
		if e := ServeCacheNode(context.Background(), os.Stdin, os.Stdout); e != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	if len(os.Args) > 1 && os.Args[1] == "cache" {
		fmt.Println(`{"error":{"code":0},"result":{"members":[]}}`)
		os.Exit(0)
	}
	if len(os.Args) > 1 && os.Args[1] == "--tmpl" {
		tmpl := "--id=\n--group_name=\n--listen_ip=\n--listen_port=\n--mds_addrs=\n--cache_dir=\n--log_dir=\n--daemonize=false\n--secret_key=\n"
		if os.Getenv("CACHE_TEST_COMMENT_TEMPLATE") == "1" {
			tmpl = strings.Replace(tmpl, "--listen_ip=", "# --listen_ip=", 1)
		}
		fmt.Print(tmpl)
		os.Exit(0)
	}
	if len(os.Args) > 1 && os.Args[1] == "--conf" {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGTERM)
		<-ch
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func liveSession(t *testing.T) *Session {
	t.Helper()
	o := testSessionOptions(t)
	o.Pool.Nodes[0].Binary, _ = os.Executable()
	o.Pool.DingoBinary = o.Pool.Nodes[0].Binary
	o.Pool.Nodes[0].ListenPort = 53000 + int(time.Now().UnixNano()%10000)
	s, e := NewSession(context.Background(), o)
	if e != nil {
		if s != nil {
			s.Close(context.Background())
		}
		t.Fatal(e)
	}
	s.query = func(ctx context.Context, spec Spec, mds string, global bool) (Snapshot, error) {
		return Snapshot{Global: global, GroupName: spec.Name}, nil
	}
	t.Cleanup(func() { s.Close(context.Background()) })
	return s
}
func TestCleanupMemberRetriesOnlyIsolatedListDeadline(t *testing.T) {
	deadline := fmt.Errorf("cache member query failed: %w", context.DeadlineExceeded)
	for _, tc := range []struct {
		name            string
		err             error
		failures, calls int
		wantErr         bool
	}{
		{"recovered", deadline, 3, 4, false},
		{"bounded", deadline, 10, 5, true},
		{"mixed", errors.Join(deadline, errors.New("residual command")), 1, 1, true},
		{"invalid", errors.New("member identity mismatch"), 1, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s Session
			calls := 0
			s.query = func(_ context.Context, _ Spec, _ string, global bool) (Snapshot, error) {
				if !global {
					t.Fatal("expected global member lookup")
				}
				calls++
				if calls <= tc.failures {
					return Snapshot{}, tc.err
				}
				return Snapshot{Global: true}, nil
			}
			_, err := s.cleanupMember(context.Background(), NodeResource{Role: "member1"})
			if (err != nil) != tc.wantErr || calls != tc.calls || len(s.evidence.Actions) != calls-1 {
				t.Fatalf("err=%v calls=%d actions=%v", err, calls, s.evidence.Actions)
			}
		})
	}
}

func TestCleanupMemberStopsOnParentCancellation(t *testing.T) {
	var s Session
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	s.query = func(context.Context, Spec, string, bool) (Snapshot, error) {
		calls++
		cancel()
		return Snapshot{}, context.DeadlineExceeded
	}
	if _, err := s.cleanupMember(ctx, NodeResource{Role: "member1"}); err == nil || calls != 1 || len(s.evidence.Actions) != 0 {
		t.Fatalf("err=%v calls=%d actions=%v", err, calls, s.evidence.Actions)
	}
}

func TestCacheSessionPrivateConfigAndLease(t *testing.T) {
	s := liveSession(t)
	r := s.Evidence().Resources[0]
	st, e := os.Stat(r.ConfigPath)
	if e != nil || st.Mode().Perm() != 0600 {
		t.Fatalf("private config: %v %v", st, e)
	}
	var b []byte
	b, e = os.ReadFile(r.ConfigPath)
	if e != nil || !bytes.Contains(b, []byte("--group_name="+s.Evidence().GroupName)) {
		t.Fatal("missing owned group")
	}
	other := &localNode{}
	defer other.close()
	copy := r
	copy.SessionID = "another"
	copy.Directory = filepath.Join(r.Node.WorkRoot, copy.SessionID, copy.Role)
	copy.ConfigPath = filepath.Join(copy.Directory, "cache.conf")
	if _, e = other.call(context.Background(), nodeRequest{Version: 1, Op: "init", Resource: copy, MDS: s.options.MDS}); e == nil {
		t.Fatal("concurrent slot accepted")
	}
	if e = s.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(r.Directory); !os.IsNotExist(e) {
		t.Fatalf("owned runtime remains: %v", e)
	}
}
func TestCacheSessionStartStopIdentityAndRoleWait(t *testing.T) {
	s := liveSession(t)
	var registered bool
	locked := true
	s.query = func(ctx context.Context, spec Spec, mds string, global bool) (Snapshot, error) {
		snap := Snapshot{Global: global, GroupName: spec.Name}
		r := s.evidence.Resources[0]
		if r.PID > 0 {
			registered = true
		}
		if registered {
			state := 3
			if r.Running {
				state = 1
			}
			snap.Members = []Member{{ID: r.MemberID, Endpoint: r.Endpoint, GroupName: r.GroupName, State: state, Locked: &locked, Weight: 100}}
		}
		return snap, nil
	}
	s.command = func(ctx context.Context, b string, args []string) error {
		switch args[2] {
		case "unlock":
			locked = false
		case "delete":
			registered = false
			s.evidence.Resources[0].PID = 0
		case "leave":
		}
		return nil
	}
	if e := s.Start(context.Background(), "one"); e != nil {
		t.Fatal(e)
	}
	if e := s.Start(context.Background(), "unknown"); e == nil {
		t.Fatal("unknown role accepted")
	}
	if e := s.Unlock(context.Background(), "one"); e == nil {
		t.Fatal("running member unlocked")
	}
	if e := s.Stop(context.Background(), "one"); e != nil {
		t.Fatal(e)
	}
	if e := s.Unlock(context.Background(), "one"); e != nil {
		t.Fatal(e)
	}
	if e := s.Delete(context.Background(), "one"); e != nil {
		t.Fatal(e)
	}
	if e := s.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
}
func TestCacheSessionFailedCleanupRetainsLease(t *testing.T) {
	s := liveSession(t)
	s.query = func(context.Context, Spec, string, bool) (Snapshot, error) {
		return Snapshot{}, errors.New("MDS unavailable")
	}
	if e := s.Close(context.Background()); e == nil {
		t.Fatal("cleanup passed without metadata evidence")
	}
	if !s.Evidence().Quarantined {
		t.Fatal("not quarantined")
	}
	other := &localNode{}
	defer other.close()
	r := s.Evidence().Resources[0]
	if _, e := other.call(context.Background(), nodeRequest{Version: 1, Op: "init", Resource: r, MDS: s.options.MDS}); e == nil {
		t.Fatal("stale owner silently reused")
	}
	// Explicit recovery can reacquire the same durable owner and release after verification.
	recovered := &localNode{}
	got, e := recovered.call(context.Background(), nodeRequest{Version: 1, Op: "init", Resource: r, Recover: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = recovered.call(context.Background(), nodeRequest{Version: 1, Op: "release", Resource: got}); e != nil {
		t.Fatal(e)
	}
	recovered.close()
}
func TestCacheSessionCancellationStillCleans(t *testing.T) {
	s := liveSession(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := s.Start(ctx, "one"); e == nil {
		t.Fatal("canceled start accepted")
	}
	if e := s.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
}
func TestCacheNodeRejectsChangedProcessIdentity(t *testing.T) {
	s := liveSession(t)
	n := s.nodes["one"].(*localNode)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, e := n.call(ctx, nodeRequest{Version: 1, Op: "start", Resource: s.evidence.Resources[0]})
	if e != nil {
		t.Fatal(e)
	}
	s.evidence.Resources[0] = r
	n.mu.Lock()
	original := n.resource.StartToken
	n.resource.StartToken = "wrong"
	n.mu.Unlock()
	if _, e = n.call(ctx, nodeRequest{Version: 1, Op: "kill", Resource: r}); e == nil {
		t.Fatal("changed process identity accepted")
	}
	n.mu.Lock()
	n.resource.StartToken = original
	n.mu.Unlock()
	if e = s.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
}

func TestCacheSessionRecoveryAfterDisconnect(t *testing.T) {
	s := liveSession(t)
	r := s.evidence.Resources[0]
	// Simulate controller interruption: helper stops its child but leaves owner marker.
	if _, e := s.nodes[r.Role].call(context.Background(), nodeRequest{Version: 1, Op: "start", Resource: r}); e != nil {
		t.Fatal(e)
	}
	if e := RecoverSession(context.Background(), s.journal); e == nil {
		t.Fatal("active owner stolen")
	}
	s.nodes[r.Role].close()
	s.nodes = map[string]nodeConnection{}
	if e := RecoverSession(context.Background(), s.journal); e != nil {
		t.Fatal(e)
	}
	if e := RecoverSession(context.Background(), s.journal); e != nil {
		t.Fatalf("idempotent recovery: %v", e)
	}
	if _, e := os.Stat(r.Directory); !os.IsNotExist(e) {
		t.Fatalf("recovered directory remains: %v", e)
	}
	s.closed = true // Original disconnected controller is no longer an owner.
}
func TestCachePlanReadOnlySuccess(t *testing.T) {
	o := testSessionOptions(t)
	o.Pool.Nodes[0].Binary, _ = os.Executable()
	o.Pool.DingoBinary = o.Pool.Nodes[0].Binary
	if e := PlanSession(context.Background(), o); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(o.Pool.Nodes[0].WorkRoot); !os.IsNotExist(e) {
		t.Fatalf("plan wrote runtime resources: %v", e)
	}
}

func TestCacheBaseConfigRedactedAndImmutable(t *testing.T) {
	o := testSessionOptions(t)
	o.Pool.Nodes[0].Binary, _ = os.Executable()
	o.Pool.DingoBinary = o.Pool.Nodes[0].Binary
	base := filepath.Join(t.TempDir(), "base.conf")
	raw := []byte("--secret_key=very-private-value\n--group_name=shared-must-not-use\n")
	if e := os.WriteFile(base, raw, 0600); e != nil {
		t.Fatal(e)
	}
	o.Pool.Nodes[0].BaseConfig = base
	s, e := NewSession(context.Background(), o)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close(context.Background())
	s.query = func(context.Context, Spec, string, bool) (Snapshot, error) { return Snapshot{Global: true}, nil }
	evidence, _ := json.Marshal(s.Evidence())
	if bytes.Contains(evidence, []byte("very-private-value")) {
		t.Fatal("secret in report")
	}
	got, _ := os.ReadFile(base)
	if !bytes.Equal(got, raw) {
		t.Fatal("base modified")
	}
	generated, _ := os.ReadFile(s.Evidence().Resources[0].ConfigPath)
	if !bytes.Contains(generated, []byte("very-private-value")) || bytes.Contains(generated, []byte("shared-must-not-use")) {
		t.Fatal("private merge/identity ownership wrong")
	}
}
func TestCacheNodeFramesBounded(t *testing.T) {
	var b bytes.Buffer
	binary.Write(&b, binary.BigEndian, uint32(cacheNodeFrameLimit+1))
	var q nodeRequest
	if e := decodeNodeFrame(&b, &q); e == nil {
		t.Fatal("oversize frame accepted")
	}
	n := &localNode{}
	defer n.close()
	if _, e := n.call(context.Background(), nodeRequest{Version: 99, Op: "probe"}); e == nil {
		t.Fatal("version accepted")
	}
}
func TestCacheSessionRemoteHelperRoundTrip(t *testing.T) {
	exe, _ := os.Executable()
	cmd := exec.Command(exe, "--internal-cache-node")
	in, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	remote := &remoteNode{cmd: cmd, in: in, out: out, done: make(chan struct{})}
	go func() { cmd.Wait(); close(remote.done) }()
	defer remote.close()
	o := testSessionOptions(t)
	o.Pool.Nodes[0].Binary = exe
	o.Pool.Nodes[0].HostName = "node40"
	o.Pool.OverrideFlags = map[string]map[string]string{o.Pool.Nodes[0].ID: {"secret_key": "roundtrip"}}
	r := sessionResources(o, "remote-test")[0]
	r, e = remote.call(context.Background(), nodeRequest{Op: "probe", Resource: r, MDS: o.MDS, Timeout: 5 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	if r.Node.HostName != "node40" || r.HostID == "" {
		t.Fatal("missing controller alias or verified host identity")
	}
	r, e = remote.call(context.Background(), nodeRequest{Op: "init", Resource: r, MDS: o.MDS, Timeout: 5 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	data, readErr := os.ReadFile(r.ConfigPath)
	if readErr != nil || !bytes.Contains(data, []byte("--secret_key=roundtrip\n")) {
		t.Fatal("remote override missing", readErr)
	}
	r, e = remote.call(context.Background(), nodeRequest{Op: "start", Resource: r, Timeout: 5 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	if !r.Running || r.PID <= 0 || r.StartToken == "" {
		t.Fatal("missing remote identity")
	}
	r, e = remote.call(context.Background(), nodeRequest{Op: "stop", Resource: r, Timeout: 5 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	if r.Running {
		t.Fatal("stale remote Running")
	}
	if _, e = remote.call(context.Background(), nodeRequest{Op: "release", Resource: r, Timeout: 5 * time.Second}); e != nil {
		t.Fatal(e)
	}
}

func TestCacheSessionCleanupFailureCannotBeClearedByRetry(t *testing.T) {
	s := liveSession(t)
	s.query = func(context.Context, Spec, string, bool) (Snapshot, error) {
		return Snapshot{}, errors.New("metadata unavailable")
	}
	if e := s.Close(context.Background()); e == nil {
		t.Fatal("first cleanup unexpectedly passed")
	}
	if e := s.Close(context.Background()); e == nil {
		t.Fatal("retry silently cleared quarantine")
	}
	if !s.Evidence().Quarantined || s.Evidence().CleanupError == "" {
		t.Fatal("cleanup evidence lost")
	}
	r := s.evidence.Resources[0]
	n := &localNode{}
	got, e := n.call(context.Background(), nodeRequest{Version: 1, Op: "init", Resource: r, Recover: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = n.call(context.Background(), nodeRequest{Version: 1, Op: "release", Resource: got}); e != nil {
		t.Fatal(e)
	}
	n.close()
}

func TestCacheGlobalLeaseRegistryAndDiagnostics(t *testing.T) {
	s := liveSession(t)
	n := s.nodes["one"].(*localNode)
	r := s.evidence.Resources[0]
	if len(n.locks) == 0 {
		t.Fatal("no lease")
	}
	for _, f := range n.locks {
		if filepath.Dir(f.Name()) != "/tmp/dingofs-test-cache-leases-v1" {
			t.Fatal("lease namespace depends on execution user")
		}
		st, e := f.Stat()
		if e != nil || st.Mode().Perm() != 0666 {
			t.Fatal("cross-user flock unavailable")
		}
	}
	if e := os.WriteFile(filepath.Join(r.Directory, "process.log"), []byte("private-diagnostic"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := s.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
	got := s.Evidence().Resources[0]
	if got.ArtifactDir == "" {
		t.Fatal("missing retained diagnostic path")
	}
	b, e := os.ReadFile(filepath.Join(got.ArtifactDir, "process.log"))
	if e != nil || string(b) != "private-diagnostic" {
		t.Fatal("diagnostic lost")
	}
	st, e := os.Stat(got.ArtifactDir)
	if e != nil || st.Mode().Perm() != 0700 {
		t.Fatal("diagnostic not private")
	}
	if _, e = os.Stat(filepath.Join(r.Directory, "data")); !os.IsNotExist(e) {
		t.Fatal("cache data retained")
	}
}

func TestCacheWaitDistinguishesMismatchFromCancellation(t *testing.T) {
	s := liveSession(t)
	s.options.Timeout = 30 * time.Millisecond
	one := 1
	_, err := s.Wait(context.Background(), Expectation{Count: &one})
	var assertion *StateAssertionError
	if !errors.As(err, &assertion) {
		t.Fatalf("missing assertion classification: %v", err)
	}
	s.options.Timeout = time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err = s.Wait(ctx, Expectation{Count: &one})
	if errors.As(err, &assertion) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("caller cancellation misclassified: %v", err)
	}
	s.query = func(context.Context, Spec, string, bool) (Snapshot, error) {
		return Snapshot{}, errors.New("transport unavailable")
	}
	_, err = s.Wait(context.Background(), Expectation{Count: &one})
	if errors.As(err, &assertion) {
		t.Fatal("transport classified as product mismatch")
	}
	s.query = func(context.Context, Spec, string, bool) (Snapshot, error) { return Snapshot{Global: true}, nil }
}

func TestProbeCacheTemplateAcceptsCommentedEmptyFlag(t *testing.T) {
	t.Setenv("CACHE_TEST_COMMENT_TEMPLATE", "1")
	o := testSessionOptions(t)
	o.Pool.Nodes[0].Binary, _ = os.Executable()
	r := sessionResources(o, "test-session")[0]
	if _, err := probeNode(context.Background(), r, o.MDS); err != nil {
		t.Fatalf("supported optional flag rejected: %v", err)
	}
}

func TestSessionMembersUseStableDistinctUUIDs(t *testing.T) {
	o := testSessionOptions(t)
	o.Members = []string{"member1", "member2"}
	o.Pool.Nodes = append(o.Pool.Nodes, o.Pool.Nodes[0])
	a := sessionResources(o, "session-a")
	again := sessionResources(o, "session-a")
	b := sessionResources(o, "session-b")
	valid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	for i, r := range a {
		if !valid.MatchString(r.MemberID) {
			t.Fatalf("MDS requires UUID, got %q", r.MemberID)
		}
		if r.MemberID != again[i].MemberID || r.MemberID == b[i].MemberID {
			t.Fatal("identity not stable or isolated")
		}
	}
	if a[0].MemberID == a[1].MemberID {
		t.Fatal("member roles collide")
	}
}

func TestRetainForRecoveryKeepsSessionUnrecoverableByOrdinaryClose(t *testing.T) {
	s := &Session{options: testSessionOptions(t), nodes: map[string]nodeConnection{"member1": &observationNode{}}, evidence: SessionEvidence{SessionID: "owned"}}
	if err := s.RetainForRecovery("client stop unverified"); err != nil {
		t.Fatal(err)
	}
	if !s.Evidence().Quarantined || len(s.nodes) != 0 || s.closed {
		t.Fatal("ownership not retained")
	}
	if err := s.Close(context.Background()); err == nil {
		t.Fatal("ordinary close bypassed recovery")
	}
}

func TestCacheWaitRetriesOnlyReadDeadline(t *testing.T) {
	deadline := fmt.Errorf("list: %w", context.DeadlineExceeded)
	for _, tc := range []struct {
		name            string
		failure         error
		failures, calls int
		wantErr         bool
	}{
		{"recovered", deadline, 1, 2, false},
		{"bounded", deadline, 4, 3, true},
		{"joined", errors.Join(deadline, errors.New("residual process")), 1, 1, true},
		{"identity", errors.New("bad identity"), 1, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := Session{options: SessionOptions{Timeout: time.Second}, evidence: SessionEvidence{GroupName: "owned"}}
			n := 0
			s.query = func(ctx context.Context, spec Spec, mds string, global bool) (Snapshot, error) {
				n++
				if n <= tc.failures {
					return Snapshot{}, tc.failure
				}
				return Snapshot{Global: true, GroupName: spec.Name}, nil
			}
			zero := 0
			_, err := s.Wait(context.Background(), Expectation{Count: &zero})
			if n != tc.calls || (err != nil) != tc.wantErr {
				t.Fatalf("calls=%d err=%v", n, err)
			}
			for _, a := range s.evidence.Actions[:n-1] {
				if a.Action != "list" || a.Phase != "retry" {
					t.Fatal(a)
				}
			}
		})
	}
}
