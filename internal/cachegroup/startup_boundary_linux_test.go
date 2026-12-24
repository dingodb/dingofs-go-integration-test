package cachegroup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
)

// Run explicitly on a dedicated cache host. These inputs intentionally cannot
// pass the normal inventory validator. Keep them out of production launch paths.
type boundaryHost struct {
	CacheBinary, DingoBinary, WorkRoot, ListenIP string
	FirstPort                                    int
	MDS                                          []string
}

func (h boundaryHost) open(t *testing.T, n int, configure ...func(*SessionOptions)) *Session {
	t.Helper()
	opts := SessionOptions{RunID: "cache-boundaries", CaseID: t.Name(), OutputDir: h.WorkRoot, MDS: h.MDS,
		Pool:    Pool{Name: "boundary", ClusterID: "dedicated", GroupPrefix: "go-boundary", DingoBinary: h.DingoBinary},
		Timeout: 60 * time.Second, CleanupTimeout: 2 * time.Minute}
	for i := 0; i < n; i++ {
		role := fmt.Sprintf("member%d", i+1)
		opts.Members = append(opts.Members, role)
		opts.Pool.Nodes = append(opts.Pool.Nodes, Node{ID: role, Binary: h.CacheBinary, WorkRoot: filepath.Join(h.WorkRoot, role), ListenIP: h.ListenIP, ListenPort: h.FirstPort + i})
	}
	for _, apply := range configure {
		apply(&opts)
	}
	s, err := NewSession(t.Context(), opts)
	if s != nil {
		t.Logf("session %s", s.journal)
		t.Cleanup(func() {
			if e := s.Close(context.Background()); e != nil {
				t.Errorf("cleanup failed, retain session journal %s: %v", s.journal, e)
			}
		})
	}
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.Observe(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range snapshot.Members {
		if m.GroupName == s.evidence.GroupName {
			t.Fatal("test group already exists")
		}
		for _, r := range s.evidence.Resources {
			if m.ID == r.MemberID || m.Endpoint == r.Endpoint {
				t.Fatalf("slot %s already registered; use a clean test slot", r.Role)
			}
		}
	}
	return s
}

type startupBoundary struct {
	name     string
	reasons  []string
	conflict bool
}

var startupBoundaries = []startupBoundary{
	{"missing_required_params", []string{"--id must be set", "default value fails validation"}, false},
	{"duplicate_member_id", []string{"elocked", "cache member has locked", "fail to join group"}, true},
	{"listen_port_conflict", []string{"fail to listen", "address already in use"}, true},
	{"group_name_empty", []string{"flag 'group_name'", "group_name must be set"}, false},
	{"cache_dir_permission_denied", []string{"permission denied", "access denied", "operation not permitted"}, false},
	{"listen_ip_trailing_space", nil, false},
	{"listen_ip_whitespace_only", []string{"invalid ip", "invalid listen", "fail to listen", "invalid address", "fail to bind"}, false},
	{"listen_ip_internal_space", []string{"invalid ip", "invalid listen", "fail to listen", "invalid address", "fail to bind"}, false},
}

func readBoundaryHost(t *testing.T, key string) boundaryHost {
	t.Helper()
	file := os.Getenv(key)
	if file == "" {
		t.Skip("dedicated cache host required; see docs/cache-node-p0.md")
	}
	raw, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	var h boundaryHost
	if e = json.Unmarshal(raw, &h); e != nil {
		t.Fatal(e)
	}
	ip := net.ParseIP(h.ListenIP)
	if ip.To4() == nil || ip.IsUnspecified() || !cleanAbsolute(h.WorkRoot) || h.FirstPort < 1024 || h.FirstPort > 65533 {
		t.Fatal("expected a dedicated IPv4 address, absolute work root and three nonprivileged ports")
	}
	if e = privateDir(h.WorkRoot); e != nil {
		t.Fatal(e)
	}
	return h
}

func TestCacheNodeP0(t *testing.T) {
	h := readBoundaryHost(t, "DINGO_CACHE_P0_CONFIG")
	for _, bc := range startupBoundaries {
		t.Run(bc.name, func(t *testing.T) {
			slots := 1
			if bc.conflict {
				slots = 2
			}
			s := h.open(t, slots)
			if bc.conflict {
				if e := s.Start(t.Context(), "member1"); e != nil {
					t.Fatal(e)
				}
			}
			bc.exercise(t, s)
		})
	}
	t.Run("group_list_and_graceful_stop", func(t *testing.T) {
		s := h.open(t, 3)
		for _, role := range s.options.Members {
			if e := s.Start(t.Context(), role); e != nil {
				t.Fatal(e)
			}
		}
		checkGroupSize(t, s, 3)
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		out, err := executor.Command(ctx, h.DingoBinary, []string{"cache", "group", "list", "--mdsaddr", strings.Join(h.MDS, ","), "--format", "json"}, "")
		if err != nil {
			t.Fatal(err)
		}
		if err = checkGroupList(out, s.evidence.GroupName); err != nil {
			t.Fatal(err)
		}
		for i := 2; i > 0; i-- {
			role := s.options.Members[i]
			if err = s.Leave(t.Context(), role); err != nil {
				t.Fatal(err)
			}
			checkGroupSize(t, s, i)
			if err = s.Stop(t.Context(), role); err != nil {
				t.Fatal(err)
			}
			offline := 3
			if _, err = s.Wait(t.Context(), Expectation{Members: map[string]MemberExpectation{role: {State: &offline}}}); err != nil {
				t.Fatal(err)
			}
			checkGroupSize(t, s, i)
		}
	})
}

func checkGroupList(raw, group string) error {
	var reply struct {
		Error  *struct{ Code *int }
		Result struct {
			Names []string `json:"group_names"`
		}
	}
	if json.Unmarshal([]byte(raw), &reply) != nil || reply.Error == nil || reply.Error.Code == nil || *reply.Error.Code != 0 {
		return errors.New("invalid cache group list response")
	}
	count := 0
	for _, name := range reply.Result.Names {
		if name == group {
			count++
		}
	}
	if count != 1 {
		return fmt.Errorf("expected one entry for owned group, got %d", count)
	}
	return nil
}

func checkGroupSize(t *testing.T, s *Session, n int) {
	t.Helper()
	yes, no, online := true, false, 1
	want := Expectation{Count: &n, OnlineCount: &n, Members: map[string]MemberExpectation{}}
	for i, role := range s.options.Members {
		if i < n {
			want.Members[role] = MemberExpectation{InGroup: &yes, State: &online}
		} else {
			want.Members[role] = MemberExpectation{InGroup: &no}
		}
	}
	if _, e := s.Wait(t.Context(), want); e != nil {
		t.Fatal(e)
	}
}

func (bc startupBoundary) arguments(t *testing.T, s *Session, r NodeResource) []string {
	t.Helper()
	flags, _, e := nodeFlags(r, s.options.MDS)
	if e != nil {
		t.Fatal(e)
	}
	first := s.evidence.Resources[0]
	switch bc.name {
	case "missing_required_params":
		delete(flags, "id")
	case "duplicate_member_id":
		flags["id"] = first.MemberID
	case "listen_port_conflict":
		flags["listen_port"] = strconv.Itoa(first.Node.ListenPort)
	case "group_name_empty":
		flags["group_name"] = ""
	case "cache_dir_permission_denied":
		dir := flags["cache_dir"]
		if e = os.Chmod(dir, 0); e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() {
			if e := os.Chmod(dir, 0700); e != nil {
				t.Error(e)
			}
		})
		if syscall.Access(dir, 2) == nil {
			t.Fatal("test needs a nonprivileged user unable to write mode 000")
		}
	case "listen_ip_trailing_space":
		flags["listen_ip"] += " "
	case "listen_ip_whitespace_only":
		flags["listen_ip"] = "   "
	case "listen_ip_internal_space":
		flags["listen_ip"] = strings.Replace(flags["listen_ip"], ".", ". ", 1)
	default:
		t.Fatal("unknown startup boundary")
	}
	if strings.HasPrefix(bc.name, "listen_ip_") {
		// Preserve whitespace. Never modify the managed configuration snapshot.
		path := filepath.Join(r.Directory, "raw.conf")
		if e = os.WriteFile(path, renderNodeFlags(flags), 0600); e != nil {
			t.Fatal(e)
		}
		return []string{"--conf", path, "--daemonize=false"}
	}
	args, e := (configfile.Startup{Mode: "args"}).Command(false, "", flags, nil)
	if e != nil {
		t.Fatal(e)
	}
	return args
}

// Only this session's own regular files can establish the failure reason.
// Do not mix in earlier launches or logs reached via symlinks.
func (bc startupBoundary) diagnosed(r NodeResource) bool {
	paths := []string{filepath.Join(r.Directory, "candidate.log")}
	dir := filepath.Join(r.Directory, "log")
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Type().IsRegular() {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	for _, path := range paths {
		f, e := os.Open(path)
		if e != nil {
			continue
		}
		b, e := io.ReadAll(io.LimitReader(f, 2<<20))
		f.Close()
		if e == nil {
			log := strings.ToLower(string(b))
			if strings.HasPrefix(bc.name, "listen_ip_") {
				for _, line := range strings.Split(log, "\n") {
					if strings.Contains(line, "failed validation of new value") && strings.Contains(line, "for flag 'listen_ip'") {
						return true
					}
				}
			}
			if slices.ContainsFunc(bc.reasons, func(reason string) bool { return strings.Contains(log, reason) }) {
				return true
			}
		}
	}
	return false
}

func (bc startupBoundary) exercise(t *testing.T, s *Session) {
	t.Helper()
	r := s.evidence.Resources[len(s.evidence.Resources)-1]
	args := bc.arguments(t, s, r)
	log, e := os.OpenFile(filepath.Join(r.Directory, "candidate.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer log.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.Node.Binary, args...)
	cmd.Dir = r.Directory
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	done := make(chan struct{})
	var exit error
	go func() { exit = cmd.Wait(); close(done) }()
	defer func() { cancel(); <-done }()
	if bc.name == "listen_ip_trailing_space" {
		checkGroupSize(t, s, 1) // Session.Observe also enforces exact endpoint identity.
		select {
		case <-done:
			t.Fatalf("accepted configuration exited: %v", exit)
		default:
		}
		return
	}
	// An inaccessible directory may leave a live but unregistered process.
	if bc.name == "cache_dir_permission_denied" {
		for !bc.diagnosed(r) {
			select {
			case <-done:
				if !bc.diagnosed(r) {
					t.Fatal("missing cache directory permission diagnostic")
				}
			case <-ctx.Done():
				t.Fatal("timed out waiting for permission diagnostic")
			case <-time.After(100 * time.Millisecond):
			}
		}
	} else {
		select {
		case <-done:
			var status *exec.ExitError
			if !errors.As(exit, &status) || status.ExitCode() <= 0 || ctx.Err() != nil {
				t.Fatalf("expected startup rejection, got %v", exit)
			}
		case <-ctx.Done():
			t.Fatal("candidate did not exit on its own")
		}
		if !bc.diagnosed(r) {
			t.Fatal("startup failed without the expected diagnostic")
		}
	}
	for sample := 0; sample < 2; sample++ {
		if sample > 0 {
			time.Sleep(500 * time.Millisecond)
		}
		snap, e := s.Observe(ctx, true)
		if e != nil {
			t.Fatal(e)
		}
		if e = bc.checkAbsence(snap, s.evidence.Resources); e != nil {
			t.Fatal(e)
		}
	}
}

func (bc startupBoundary) checkAbsence(snap Snapshot, resources []NodeResource) error {
	if !snap.Global {
		return errors.New("global member list required")
	}
	candidate := resources[len(resources)-1]
	live := 0
	for _, m := range snap.Members {
		if bc.conflict && m.ID == resources[0].MemberID {
			live++
			if m.State != 1 || m.Endpoint != resources[0].Endpoint || m.GroupName != candidate.GroupName {
				return errors.New("existing member changed")
			}
			continue
		}
		if m.GroupName == candidate.GroupName || m.ID == candidate.MemberID || m.Endpoint == candidate.Endpoint {
			return errors.New("unexpected registration after rejected startup")
		}
	}
	if bc.conflict && live != 1 {
		return fmt.Errorf("expected exactly one original online member, got %d", live)
	}
	return nil
}

func TestCacheGroupListRequiresExactNameAndSuccess(t *testing.T) {
	for _, raw := range []string{
		`{"error":{"code":1},"result":{"group_names":["ours"]}}`,
		`{"error":{},"result":{"group_names":["ours"]}}`,
		`{"error":{"code":0},"result":{"group_names":["ours-extra"]}}`,
		`{"error":{"code":0},"result":{"group_names":["ours","ours"]}}`,
		`{"error":{"code":0},"result":{"members":[]}}`,
		"invalid",
	} {
		if checkGroupList(raw, "ours") == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	if e := checkGroupList(`{"error":{"code":0},"result":{"group_names":["other","ours"]}}`, "ours"); e != nil {
		t.Fatal(e)
	}
}

func TestCacheBoundaryRequiresGlobalAbsenceAndHealthyOriginal(t *testing.T) {
	slots := []NodeResource{{MemberID: "original", Endpoint: "127.0.0.1:1001", GroupName: "ours"}, {MemberID: "candidate", Endpoint: "127.0.0.1:1002", GroupName: "ours"}}
	base := Member{ID: "original", GroupName: "ours", Endpoint: slots[0].Endpoint, State: 1}
	foreign := Member{ID: "foreign", GroupName: "other", Endpoint: "127.0.0.1:1010", State: 1}
	bc := startupBoundary{conflict: true}
	if e := bc.checkAbsence(Snapshot{Global: true, Members: []Member{base, foreign}}, slots); e != nil {
		t.Fatal(e)
	}
	for _, snap := range []Snapshot{
		{Global: false, Members: []Member{base}},
		{Global: true},
		{Global: true, Members: []Member{base, base}},
		{Global: true, Members: []Member{{ID: base.ID, GroupName: "ours", Endpoint: base.Endpoint, State: 3}}},
		{Global: true, Members: []Member{base, {ID: "candidate", GroupName: "other"}}},
		{Global: true, Members: []Member{base, {ID: "another", Endpoint: slots[1].Endpoint}}},
		{Global: true, Members: []Member{base, {ID: "another", GroupName: "ours"}}},
	} {
		if bc.checkAbsence(snap, slots) == nil {
			t.Fatalf("accepted %+v", snap)
		}
	}
}

func TestCacheBoundaryRawIP(t *testing.T) {
	for name, suffix := range map[string]string{"listen_ip_trailing_space": "127.0.0.1 ", "listen_ip_whitespace_only": "   ", "listen_ip_internal_space": "127. 0.0.1"} {
		t.Run(name, func(t *testing.T) {
			opts := testSessionOptions(t)
			evt := sessionResources(opts, "test-session")
			r := evt[0]
			r.Directory = t.TempDir()
			s := &Session{options: opts, evidence: SessionEvidence{Resources: evt}}
			args := (startupBoundary{name: name}).arguments(t, s, r)
			raw, err := os.ReadFile(args[1])
			if err != nil || !strings.Contains(string(raw), "--listen_ip="+suffix+"\n") {
				t.Fatalf("raw bytes lost: %q, %v", raw, err)
			}
		})
	}
}

func TestCacheBoundaryIPDiagnostic(t *testing.T) {
	r := NodeResource{Directory: t.TempDir()}
	bc := startupBoundary{name: "listen_ip_internal_space"}
	for line, want := range map[string]bool{
		"ERROR: failed validation of new value '10. 0.0.1' for flag 'listen_ip'": true,
		"unknown value for flag 'listen_ip'":                                     false,
		"failed validation of new value for flag 'listen_port'":                  false,
	} {
		if err := os.WriteFile(filepath.Join(r.Directory, "candidate.log"), []byte(line), 0600); err != nil {
			t.Fatal(err)
		}
		if bc.diagnosed(r) != want {
			t.Errorf("unexpected diagnostic match for %q", line)
		}
	}
}
