package cachegroup

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var errStateWaitDeadline = errors.New("cache state wait budget expired")

type sessionJournal struct {
	Version      int
	Options      SessionOptions
	Evidence     SessionEvidence
	Closed       bool
	SSHPasswords map[string]string `json:",omitempty"`
}
type Session struct {
	mu       sync.Mutex
	options  SessionOptions
	evidence SessionEvidence
	journal  string
	nodes    map[string]nodeConnection
	closed   bool
	query    func(context.Context, Spec, string, bool) (Snapshot, error)
	command  func(context.Context, string, []string) error
}

func validateSessionOptions(o SessionOptions) error {
	if o.RunID == "" || o.CaseID == "" || !plainName(o.Pool.Name) || !plainName(o.Pool.ClusterID) || !plainName(o.Pool.GroupPrefix) || len(o.Pool.GroupPrefix) > 40 || !cleanAbsolute(o.Pool.DingoBinary) || len(o.Members) == 0 || len(o.Members) > len(o.Pool.Nodes) || len(o.MDS) == 0 {
		return fmt.Errorf("incomplete isolated cache session")
	}
	if o.Timeout < 0 || o.CleanupTimeout < 0 {
		return fmt.Errorf("negative cache timeout")
	}
	if len(o.DiskLayout.Directories) > 8 {
		return fmt.Errorf("too many cache disk directories")
	}
	withCapacity := false
	for i, d := range o.DiskLayout.Directories {
		if d.Index != i || d.CapacityBytes < 0 || d.CapacityBytes > 1<<40 {
			return fmt.Errorf("invalid cache disk directory")
		}
		withCapacity = withCapacity || d.CapacityBytes > 0
	}
	if withCapacity {
		for _, d := range o.DiskLayout.Directories {
			if d.CapacityBytes == 0 {
				return fmt.Errorf("mixed sized and unsized cache directories")
			}
		}
	}
	if o.DiskLayout.Fixture {
		if len(o.DiskLayout.Directories) != 1 || o.DiskLayout.FreeSpaceRatio != .05 && o.DiskLayout.FreeSpaceRatio != .10 {
			return fmt.Errorf("invalid cache disk fixture")
		}
	} else if o.DiskLayout.FreeSpaceRatio != 0 {
		return fmt.Errorf("free-space ratio requires fixture")
	}
	for _, m := range o.MDS {
		h, p, e := net.SplitHostPort(m)
		n, pe := strconv.Atoi(p)
		if e != nil || pe != nil || h == "" || n < 1 || n > 65535 {
			return fmt.Errorf("invalid cache MDS endpoint")
		}
	}
	seen := map[string]bool{}
	slots := map[string]bool{}
	for i, role := range o.Members {
		if !plainName(role) || len(role) > 60 || seen[role] {
			return fmt.Errorf("invalid or duplicate cache role")
		}
		seen[role] = true
		n := o.Pool.Nodes[i]
		if e := validateNode(n); e != nil {
			return e
		}
		if o.DiskLayout.Fixture && n.Host != "" {
			return fmt.Errorf("cache disk fixture requires local node")
		}
		if slots[n.ID] {
			return fmt.Errorf("duplicate cache slot")
		}
		slots[n.ID] = true
	}
	online := map[string]bool{}
	for _, role := range o.InitialOnline {
		if !seen[role] || online[role] {
			return fmt.Errorf("invalid initial cache membership")
		}
		online[role] = true
	}
	return nil
}
func uniqueID() (string, error) {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return hex.EncodeToString(b), nil
}

// memberUUID uses UUIDv5 with the nil namespace and a session/role name.
// It is stable across restart/recovery and distinct for each owned member.
func memberUUID(session, role string) string {
	h := sha1.New()
	h.Write(make([]byte, 16))
	h.Write([]byte(session + "\x00" + role))
	b := h.Sum(nil)[:16]
	b[6] = (b[6] & 0x0f) | 0x50
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func sessionResources(o SessionOptions, id string) []NodeResource {
	out := make([]NodeResource, 0, len(o.Members))
	for i, role := range o.Members {
		node := o.Pool.Nodes[i]
		dir := filepath.Join(node.WorkRoot, id, role)
		layout := o.DiskLayout
		layout.Directories = append([]DiskDirectory(nil), o.DiskLayout.Directories...)
		for j := range layout.Directories {
			layout.Directories[j].Path = filepath.Join(node.Paths.Root(node.WorkRoot, "cache"), id, role, "data-"+strconv.Itoa(j))
		}
		out = append(out, NodeResource{OverrideFlags: o.Pool.OverrideFlags[node.ID], Role: role, MemberID: memberUUID(id, role), SessionID: id, GroupName: o.Pool.GroupPrefix + "-" + id, Node: node, Directory: dir, ConfigPath: filepath.Join(dir, "cache.conf"), Endpoint: net.JoinHostPort(node.ListenIP, strconv.Itoa(node.ListenPort)), DiskLayout: layout})
	}
	return out
}

// Remote inventory queries can succeed even when the controller cannot
// execute the CLI needed to release an owned member. Check before leasing.
func checkSessionController(o SessionOptions) error {
	if e := validateSessionOptions(o); e != nil {
		return e
	}
	if _, err := exec.LookPath(o.Pool.DingoBinary); err != nil {
		return fmt.Errorf("isolated cache cleanup requires executable dingo_binary on the controller: %w", err)
	}
	return nil
}

func PlanSession(ctx context.Context, o SessionOptions) error {
	if e := checkSessionController(o); e != nil {
		return e
	}
	resources := sessionResources(o, "PLAN-ONLY")
	seen := map[string]bool{}
	for _, r := range resources {
		c, e := openNode(ctx, r.Node)
		if e != nil {
			return e
		}
		observed, e := c.call(ctx, nodeRequest{Version: cacheNodeVersion, Op: "probe", Resource: r, MDS: o.MDS, Timeout: 30 * time.Second})
		c.close()
		if e != nil {
			return fmt.Errorf("cache slot %s: %w", r.Node.ID, e)
		}
		key := observed.HostID + ":" + strconv.Itoa(r.Node.ListenPort)
		root := observed.HostID + ":" + r.Node.WorkRoot
		if seen[key] || seen[root] {
			return fmt.Errorf("cache slots overlap on physical node")
		}
		seen[key] = true
		seen[root] = true
	}
	// MDS access is required even when the test begins with an empty group.
	_, e := queryOwned(ctx, Spec{Name: o.Pool.GroupPrefix + "-PLAN-ONLY", DingoBinary: o.Pool.DingoBinary, QueryEndpoint: o.Pool.QueryEndpoint}, strings.Join(o.MDS, ","), true)
	return e
}
func NewSession(ctx context.Context, o SessionOptions) (*Session, error) {
	if e := checkSessionController(o); e != nil {
		return nil, e
	}
	if !cleanAbsolute(o.OutputDir) {
		return nil, fmt.Errorf("cache session requires absolute output directory")
	}
	if o.Timeout == 0 || o.Timeout > 2*time.Minute {
		o.Timeout = 2 * time.Minute
	}
	if o.CleanupTimeout == 0 {
		o.CleanupTimeout = 2 * time.Minute
	}
	id, e := uniqueID()
	if e != nil {
		return nil, e
	}
	s := &Session{options: o, nodes: map[string]nodeConnection{}, query: queryOwned, command: cacheCLI}
	s.evidence = SessionEvidence{SessionID: id, GroupName: o.Pool.GroupPrefix + "-" + id, Resources: sessionResources(o, id)}
	directory := filepath.Join(o.OutputDir, "cache-sessions")
	if e = privateDir(directory); e != nil {
		return nil, e
	}
	s.journal = filepath.Join(directory, id+".json")
	if e = s.save(); e != nil {
		return s, e
	}
	for i, r := range s.evidence.Resources {
		c, e := openNode(ctx, r.Node)
		if e != nil {
			return s, e
		}
		s.nodes[r.Role] = c
		checked, e := c.call(ctx, nodeRequest{Version: cacheNodeVersion, Op: "probe", Resource: r, MDS: o.MDS, Timeout: 30 * time.Second})
		if e != nil {
			return s, e
		}
		s.evidence.Resources[i] = checked
		if e = s.record(r.Role, "prepare", "intent", nil, nil); e != nil {
			return s, e
		}
		prepared, e := c.call(ctx, nodeRequest{Version: cacheNodeVersion, Op: "init", Resource: checked, MDS: o.MDS, Timeout: 30 * time.Second})
		if prepared.SessionID == id {
			s.evidence.Resources[i] = prepared
		}
		if er := s.record(r.Role, "prepare", "result", nil, e); er != nil {
			return s, errors.Join(e, er)
		}
		if e != nil {
			return s, e
		}
	}
	for _, role := range o.InitialOnline {
		if e = s.Start(ctx, role); e != nil {
			return s, e
		}
	}
	return s, nil
}
func (s *Session) save() error {
	if s.journal == "" {
		return nil
	}
	passwords := map[string]string{}
	for _, n := range s.options.Pool.Nodes {
		if n.SSHPassword != "" {
			passwords[n.ID] = n.SSHPassword
		}
	}
	return durableJSON(s.journal, sessionJournal{Version: 1, Options: s.options, Evidence: s.evidence, Closed: s.closed, SSHPasswords: passwords})
}
func (s *Session) record(role, action, phase string, snapshot *Snapshot, err error) error {
	event := ActionEvidence{At: time.Now().UTC(), Role: role, Action: action, Phase: phase, Snapshot: snapshot}
	if err != nil {
		event.Error = err.Error()
	}
	s.evidence.Actions = append(s.evidence.Actions, event)
	return s.save()
}
func (s *Session) resource(role string) (int, NodeResource, error) {
	for i, r := range s.evidence.Resources {
		if r.Role == role {
			return i, r, nil
		}
	}
	return 0, NodeResource{}, fmt.Errorf("unknown cache member role %q", role)
}
func (s *Session) node(ctx context.Context, role, op string) error {
	i, r, e := s.resource(role)
	if e != nil {
		return e
	}
	c := s.nodes[role]
	if c == nil {
		return fmt.Errorf("cache node connection unavailable")
	}
	if e = s.record(role, op, "intent", nil, nil); e != nil {
		return e
	}
	timeout := s.options.Timeout
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < timeout {
		timeout = time.Until(deadline)
	}
	if timeout <= 0 {
		return ctx.Err()
	}
	got, e := c.call(ctx, nodeRequest{Version: cacheNodeVersion, Op: op, Resource: r, Timeout: timeout})
	if got.SessionID == r.SessionID {
		s.evidence.Resources[i] = got
	}
	return errors.Join(e, s.record(role, op, "result", nil, e))
}
func (s *Session) Start(ctx context.Context, role string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("cache session closed")
	}
	ctx, cancel := context.WithTimeoutCause(ctx, s.options.Timeout, errStateWaitDeadline)
	defer cancel()
	if e := s.node(ctx, role, "start"); e != nil {
		return e
	}
	state := 1
	exists := true
	_, e := s.wait(ctx, Expectation{Members: map[string]MemberExpectation{role: {Exists: &exists, InGroup: &exists, State: &state}}})
	if e != nil {
		return e
	}
	if e = s.node(ctx, role, "status"); e != nil {
		return e
	}
	_, r, _ := s.resource(role)
	if !r.Running {
		return fmt.Errorf("cache process exited during registration")
	}
	return nil
}
func (s *Session) diskObservation(ctx context.Context, role, op, observation string) (NodeResource, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return NodeResource{}, fmt.Errorf("cache session closed")
	}
	i, r, err := s.resource(role)
	if err != nil {
		return NodeResource{}, err
	}
	if op == "expire_cache" && (role != "member1" || s.options.CaseID != "cache.joint_remote_expire_refill" || len(s.evidence.Resources) != 1 || !r.Running || r.StartToken == "" || r.SessionID == "" || r.MemberID == "") {
		return NodeResource{}, fmt.Errorf("cache expiry requires a single owned running member")
	}
	c := s.nodes[role]
	if c == nil {
		return NodeResource{}, fmt.Errorf("cache node connection unavailable")
	}
	if err = s.record(role, op, "intent", nil, nil); err != nil {
		return NodeResource{}, err
	}
	timeout := s.options.Timeout
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < timeout {
		timeout = time.Until(deadline)
	}
	if timeout <= 0 {
		return NodeResource{}, ctx.Err()
	}
	got, callErr := c.call(ctx, nodeRequest{Version: cacheNodeVersion, Op: op, Resource: r, Timeout: timeout, Observation: observation})
	if op == "expire_cache" {
		if got.SessionID != r.SessionID || got.MemberID != r.MemberID || got.GroupName != r.GroupName || got.StartToken != r.StartToken || got.Endpoint != r.Endpoint || got.Expiry == nil || got.Expiry.Port != r.Node.ListenPort {
			callErr = errors.Join(callErr, fmt.Errorf("missing or mismatched cache expiry resource"))
		}
		return got, errors.Join(callErr, s.record(role, op, "result", nil, callErr))
	}
	if op == "disk_usage" && callErr == nil {
		if got.SessionID != r.SessionID || got.GroupName != r.GroupName || got.MemberID != r.MemberID || got.StartToken != r.StartToken || got.Endpoint != r.Endpoint || got.DiskUsage == nil {
			callErr = fmt.Errorf("missing or mismatched disk usage resource")
		} else {
			callErr = validateUsageOwner(r, *got.DiskUsage)
		}
	}
	if got.SessionID == r.SessionID && (op != "disk_usage" || callErr == nil) {
		s.evidence.Resources[i] = got
	}
	return got, errors.Join(callErr, s.record(role, op, "result", nil, callErr))
}
func (s *Session) CacheVar(ctx context.Context, role, name string) (string, error) {
	if !allowedCacheVar(name) {
		return "", fmt.Errorf("cache var not allowed")
	}
	r, err := s.diskObservation(ctx, role, "cache_var", name)
	if err != nil {
		return "", err
	}
	value, ok := r.ObservedVars[name]
	if !ok {
		return "", fmt.Errorf("cache var observation missing")
	}
	return value, nil
}
func (s *Session) CacheLogContains(ctx context.Context, role, marker string) (bool, error) {
	if !allowedCacheLogMarker(marker) {
		return false, fmt.Errorf("cache log marker not allowed")
	}
	r, err := s.diskObservation(ctx, role, "cache_log", marker)
	if err != nil {
		return false, err
	}
	return slices.Contains(r.ObservedLogMarkers, marker), nil
}
func (s *Session) Stop(ctx context.Context, role string) error {
	return s.processAction(ctx, role, "stop")
}
func (s *Session) Kill(ctx context.Context, role string) error {
	return s.processAction(ctx, role, "kill")
}
func (s *Session) processAction(ctx context.Context, role, op string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("cache session closed")
	}
	ctx, cancel := context.WithTimeout(ctx, s.options.Timeout)
	defer cancel()
	return s.node(ctx, role, op)
}
func (s *Session) observe(ctx context.Context, global bool) (Snapshot, error) {
	snap, e := s.query(ctx, Spec{Name: s.evidence.GroupName, DingoBinary: s.options.Pool.DingoBinary, QueryEndpoint: s.options.Pool.QueryEndpoint}, strings.Join(s.options.MDS, ","), global)
	if e == nil {
		for _, r := range s.evidence.Resources {
			for _, m := range snap.Members {
				if m.ID == r.MemberID && (m.Endpoint != r.Endpoint || (m.GroupName != "" && m.GroupName != s.evidence.GroupName)) {
					return snap, fmt.Errorf("owned member identity or group changed")
				}
			}
		}
	}
	return snap, e
}
func (s *Session) Observe(ctx context.Context, global bool) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.observe(ctx, global)
}
func (s *Session) wait(ctx context.Context, want Expectation) (Snapshot, error) {
	if want.GroupName == "" {
		want.GroupName = s.evidence.GroupName
	} else if want.GroupName != s.evidence.GroupName {
		return Snapshot{}, fmt.Errorf("foreign cache group expectation")
	}
	resolved := map[string]MemberExpectation{}
	for role, e := range want.Members {
		_, r, err := s.resource(role)
		if err != nil {
			return Snapshot{}, err
		}
		resolved[r.MemberID] = e
	}
	want.Members = resolved
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	var last Snapshot
	var lastErr error
	retries := 0
	for {
		last, lastErr = s.observe(ctx, true)
		if lastErr != nil {
			// The read-only CLI has its own deadline. Never replay a mutation,
			// retry malformed evidence, or reset the caller's state deadline.
			if retries >= 2 || ctx.Err() != nil || !onlyDeadline(lastErr) {
				return last, lastErr
			}
			if err := s.record("", "list", "retry", nil, lastErr); err != nil {
				return last, errors.Join(lastErr, err)
			}
			retries++
			select {
			case <-ctx.Done():
				return last, ctx.Err()
			case <-time.After(time.Duration(retries) * 100 * time.Millisecond):
			}
			continue
		}
		if lastErr = CheckSnapshot(last, want); lastErr == nil {
			return last, s.record("", "wait", "matched", &last, nil)
		}
		var assertion *StateAssertionError
		if !errors.As(lastErr, &assertion) {
			return last, lastErr
		}
		select {
		case <-ctx.Done():
			var err error = fmt.Errorf("cache state wait canceled: %w; last assertion: %v", ctx.Err(), lastErr)
			if errors.Is(context.Cause(ctx), errStateWaitDeadline) {
				err = &StateAssertionError{Err: fmt.Errorf("cache state deadline: %v", lastErr)}
			}
			return last, errors.Join(err, s.record("", "wait", "timeout", &last, err))
		case <-tick.C:
		}
	}
}
func (s *Session) Wait(ctx context.Context, want Expectation) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx, cancel := context.WithTimeoutCause(ctx, s.options.Timeout, errStateWaitDeadline)
	defer cancel()
	return s.wait(ctx, want)
}
func (s *Session) member(ctx context.Context, r NodeResource) (*Member, error) {
	snap, e := s.observe(ctx, true)
	if e != nil {
		return nil, e
	}
	for _, m := range snap.Members {
		if m.ID == r.MemberID {
			copy := m
			return &copy, nil
		}
	}
	return nil, nil
}

func onlyDeadline(err error) bool {
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	return err == context.DeadlineExceeded
}

// The global list has a shorter deadline than teardown. Retry only this
// read, never an unlock, leave or delete. A joined error can also report
// a residual process or truncated evidence and must stop cleanup.
func (s *Session) cleanupMember(ctx context.Context, r NodeResource) (*Member, error) {
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		m, err := s.member(ctx, r)
		if err == nil || ctx.Err() != nil || attempt >= 4 {
			return m, err
		}
		if !onlyDeadline(err) {
			return nil, err
		}
		if saveErr := s.record(r.Role, "list", "retry", nil, err); saveErr != nil {
			return nil, errors.Join(err, saveErr)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond << attempt):
		}
	}
}

func (s *Session) memberAction(ctx context.Context, role, op string, weight float64, lookup func(context.Context, NodeResource) (*Member, error)) error {
	_, r, e := s.resource(role)
	if e != nil {
		return e
	}
	m, e := lookup(ctx, r)
	if e != nil {
		return e
	}
	if op == "delete" {
		if e = s.node(ctx, role, "status"); e != nil {
			return e
		}
		_, current, _ := s.resource(role)
		if current.Running {
			return fmt.Errorf("cache member must be stopped before delete")
		}
	}
	if m == nil {
		if op == "delete" || op == "leave" {
			return nil
		}
		return fmt.Errorf("cache member is absent")
	}
	if op == "unlock" || op == "delete" {
		if e = s.node(ctx, role, "status"); e != nil {
			return e
		}
		_, r, _ = s.resource(role)
		if r.Running {
			return fmt.Errorf("cache member must be stopped")
		}
		if m.State != 3 {
			return fmt.Errorf("cache member must be offline before %s", op)
		}
		if m.Locked == nil {
			return fmt.Errorf("cache member lock state missing")
		}
		if op == "delete" && *m.Locked {
			return fmt.Errorf("cache member must be unlocked before delete")
		}
	}
	if op == "leave" && m.GroupName == "" {
		return nil
	}
	args := []string{"cache", "member", op}
	if op == "delete" {
		args = append(args, r.MemberID)
	} else {
		args = append(args, "--memberid", r.MemberID, "--ip", r.Node.ListenIP, "--port", strconv.Itoa(r.Node.ListenPort))
	}
	if op == "leave" {
		args = append(args, "--group", s.evidence.GroupName)
	}
	if op == "set" {
		args = append(args, "--weight", strconv.FormatFloat(weight, 'f', -1, 64))
	} else {
		args = append(args, "--noconfirm")
	}
	args = append(args, "--mdsaddr", strings.Join(s.options.MDS, ","), "--format", "json")
	if e = s.record(role, op, "intent", nil, nil); e != nil {
		return e
	}
	e = s.command(ctx, s.options.Pool.DingoBinary, args)
	return errors.Join(e, s.record(role, op, "result", nil, e))
}
func (s *Session) action(ctx context.Context, role, op string, w float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("cache session closed")
	}
	ctx, cancel := context.WithTimeout(ctx, s.options.Timeout)
	defer cancel()
	return s.memberAction(ctx, role, op, w, s.member)
}
func (s *Session) Leave(ctx context.Context, role string) error {
	return s.action(ctx, role, "leave", 0)
}
func (s *Session) Unlock(ctx context.Context, role string) error {
	return s.action(ctx, role, "unlock", 0)
}
func (s *Session) Delete(ctx context.Context, role string) error {
	return s.action(ctx, role, "delete", 0)
}
func (s *Session) SetWeight(ctx context.Context, role string, w float64) error {
	if math.IsNaN(w) || math.IsInf(w, 0) || w < 0 {
		return fmt.Errorf("invalid cache member weight")
	}
	return s.action(ctx, role, "set", w)
}
func (s *Session) Evidence() SessionEvidence {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.Marshal(s.evidence)
	var copy SessionEvidence
	json.Unmarshal(b, &copy)
	return copy
}
func (s *Session) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	if s.evidence.Quarantined && len(s.nodes) == 0 {
		return fmt.Errorf("cache session remains quarantined; explicit recovery required: %s", s.evidence.CleanupError)
	}
	ctx, cancel := context.WithTimeout(ctx, s.options.CleanupTimeout)
	defer cancel()
	var problem error
	// Stop all owned processes before waiting for metadata cleanup.
	for _, r := range s.evidence.Resources {
		if s.nodes[r.Role] == nil {
			continue
		}
		if e := s.node(ctx, r.Role, "kill"); e != nil {
			problem = errors.Join(problem, fmt.Errorf("stop %s: %w", r.Role, e))
		}
	}
	if problem == nil {
		for _, r := range s.evidence.Resources {
			if s.nodes[r.Role] == nil {
				continue
			}
			for {
				m, e := s.cleanupMember(ctx, r)
				if e != nil {
					problem = errors.Join(problem, e)
					break
				}
				if m == nil {
					break
				}
				if m.State != 3 {
					select {
					case <-ctx.Done():
						problem = errors.Join(problem, fmt.Errorf("member %s did not become offline: %w", r.Role, ctx.Err()))
					case <-time.After(100 * time.Millisecond):
						continue
					}
					break
				}
				if m.Locked == nil {
					problem = errors.Join(problem, fmt.Errorf("member %s missing lock state", r.Role))
					break
				}
				if *m.Locked {
					if e = s.memberAction(ctx, r.Role, "unlock", 0, s.cleanupMember); e != nil {
						problem = errors.Join(problem, e)
						break
					}
					continue
				}
				if m.GroupName == s.evidence.GroupName {
					if e = s.memberAction(ctx, r.Role, "leave", 0, s.cleanupMember); e != nil {
						problem = errors.Join(problem, e)
						break
					}
				}
				if e = s.memberAction(ctx, r.Role, "delete", 0, s.cleanupMember); e != nil {
					problem = errors.Join(problem, e)
					break
				}
				// Deletion is not considered complete until the global listing agrees.
				select {
				case <-ctx.Done():
					problem = errors.Join(problem, ctx.Err())
				case <-time.After(100 * time.Millisecond):
					continue
				}
				break
			}
		}
	}
	if problem == nil {
		for _, r := range s.evidence.Resources {
			if s.nodes[r.Role] != nil {
				if e := s.node(ctx, r.Role, "release"); e != nil {
					problem = errors.Join(problem, e)
				}
			}
		}
	}
	s.evidence.Quarantined = problem != nil
	if problem != nil {
		s.evidence.CleanupError = problem.Error()
	} else {
		s.evidence.CleanupError = ""
		s.closed = true
	}
	err := s.save()
	if err != nil {
		s.closed = false
		s.evidence.Quarantined = true
		problem = errors.Join(problem, err)
	}
	for _, c := range s.nodes {
		if e := c.close(); e != nil {
			problem = errors.Join(problem, e)
		}
	}
	s.nodes = map[string]nodeConnection{}
	if problem != nil {
		s.closed = false
		s.evidence.Quarantined = true
		s.evidence.CleanupError = problem.Error()
		problem = errors.Join(problem, s.save())
	}
	return problem
}

// RecoverSession reattaches only to durable, identity-matched owned resources.
// It never starts a cache process and never retries a test action.
func RecoverSession(ctx context.Context, journalPath string) error {
	if !cleanAbsolute(journalPath) {
		return fmt.Errorf("invalid cache journal path")
	}
	if e := noSymlinkPath(journalPath); e != nil {
		return e
	}
	info, e := os.Stat(journalPath)
	if e != nil {
		return e
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Geteuid() || !info.Mode().IsRegular() || info.Size() > cacheNodeFrameLimit || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("cache journal must be private")
	}
	b, e := os.ReadFile(journalPath)
	if e != nil {
		return e
	}
	if len(b) > cacheNodeFrameLimit {
		return fmt.Errorf("cache journal too large")
	}
	var j sessionJournal
	if e = json.Unmarshal(b, &j); e != nil {
		return e
	}
	if j.Version != 1 {
		return fmt.Errorf("cache journal version mismatch")
	}
	for i := range j.Options.Pool.Nodes {
		j.Options.Pool.Nodes[i].SSHPassword = j.SSHPasswords[j.Options.Pool.Nodes[i].ID]
	}
	for i := range j.Evidence.Resources {
		j.Evidence.Resources[i].Node.SSHPassword = j.SSHPasswords[j.Evidence.Resources[i].Node.ID]
	}
	if e = validateSessionOptions(j.Options); e != nil {
		return e
	}
	if j.Closed {
		return nil
	}
	expected := sessionResources(j.Options, j.Evidence.SessionID)
	if len(expected) != len(j.Evidence.Resources) {
		return fmt.Errorf("cache recovery resource count mismatch")
	}
	for i, r := range expected {
		got := j.Evidence.Resources[i]
		if got.Role != r.Role || got.MemberID != r.MemberID || got.Directory != r.Directory || got.ConfigPath != r.ConfigPath || got.GroupName != r.GroupName || got.Node != r.Node {
			return fmt.Errorf("cache recovery resource identity mismatch")
		}
	}
	s := &Session{options: j.Options, evidence: j.Evidence, journal: journalPath, nodes: map[string]nodeConnection{}, query: queryOwned, command: cacheCLI}
	var problem error
	for i, r := range s.evidence.Resources {
		c, e := openNode(ctx, r.Node)
		if e != nil {
			problem = errors.Join(problem, e)
			continue
		}
		s.nodes[r.Role] = c
		got, e := c.call(ctx, nodeRequest{Version: cacheNodeVersion, Op: "init", Resource: r, Recover: true, Timeout: 30 * time.Second})
		if e != nil {
			problem = errors.Join(problem, e)
			continue
		}
		s.evidence.Resources[i] = got
	}
	if problem != nil {
		s.evidence.Quarantined = true
		s.evidence.CleanupError = problem.Error()
		_ = s.save()
		for _, c := range s.nodes {
			c.close()
		}
		return problem
	}
	return s.Close(ctx)
}

var _ Controller = (*Session)(nil)

// RetainForRecovery stops owned cache processes (SIGKILL) and closes transports
// without deleting data, members, or durable ownership. Used when dependent
// client cleanup is unverified; it does not keep cache service running.
func (s *Session) RetainForRecovery(reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evidence.Quarantined = true
	s.evidence.CleanupError = reason
	problem := s.save()
	for _, c := range s.nodes {
		problem = errors.Join(problem, c.close())
	}
	s.nodes = map[string]nodeConnection{}
	return errors.Join(problem, s.save())
}

func (r NodeResource) runtimeBase(kind string) string {
	root := r.Node.Paths.Root("", kind)
	if root == "" {
		return r.Directory
	}
	return filepath.Join(root, r.SessionID, r.Role)
}
