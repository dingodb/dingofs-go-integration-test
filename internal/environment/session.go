package environment

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type Resource struct {
	Launch                                                               *executor.LaunchProof `json:"launch,omitempty"`
	BinaryVersion                                                        string                `json:"binary_version,omitempty"`
	CacheGroup                                                           string                `json:"cache_group,omitempty"`
	ConfigFile                                                           *configfile.Snapshot  `json:",omitempty"`
	BaseConfig                                                           *configfile.Snapshot  `json:",omitempty"`
	ConfigOverrides                                                      []string              `json:",omitempty"`
	Kind, ID, Role, Path, CacheDir, Host, HostID, StartToken, Executable string
	PID                                                                  int
	MountID                                                              uint64
	SubdirInode                                                          uint64 `json:",omitempty"`
	Subdir                                                               string `json:",omitempty"`
	Identity                                                             executor.Identity
	Owned                                                                bool
}
type Driver interface {
	Start(context.Context, GroupSpec, ClientSpec) (Resource, error)
	Ready(context.Context, Resource) (Resource, error)
	Stop(context.Context, Resource) error
}
type Manager struct {
	ClientNotify func(string)
	mu           sync.Mutex
	reserved     map[string]bool
}
type Session struct {
	mu              sync.Mutex
	manager         *Manager
	scopes          []string
	spec            GroupSpec
	driver          Driver
	state           string
	resources       []Resource
	entries         []journalEntry
	closeErr        error
	holdErr         error
	closed, tainted bool
	restarts        int
	deferredStarts  int
	launchSequence  int
	writerCrashed   bool
}
type journalEntry struct {
	Group    string `json:"group_id,omitempty"`
	Profile  string `json:"profile,omitempty"`
	At       time.Time
	Action   string
	Resource Resource
	Error    string `json:"Error,omitempty"`
}

func NewManager() *Manager { return &Manager{reserved: map[string]bool{}} }
func (m *Manager) Prepare(ctx context.Context, g GroupSpec, d Driver) (*Session, error) {
	if d == nil || len(g.Clients) == 0 || !posix.SafeName(g.SessionID) || g.OutputDir == "" {
		return nil, fmt.Errorf("incomplete session spec")
	}
	var scopes []string
	seen := map[string]bool{}
	for _, c := range g.Clients {
		path := g.WorkRoot
		if c.WorkRoot != "" {
			path = c.WorkRoot
		}
		if g.Mode == "attached" {
			path = c.Mount
		}
		scope := fmt.Sprintf("%s:%d:%s", c.Host, c.SSHPort, filepath.Clean(path))
		if !seen[scope] {
			scopes = append(scopes, scope)
			seen[scope] = true
		}
	}
	m.mu.Lock()
	for _, scope := range scopes {
		if m.reserved[scope] {
			m.mu.Unlock()
			return nil, fmt.Errorf("resource scope reserved or quarantined: %s", scope)
		}
	}
	for _, scope := range scopes {
		m.reserved[scope] = true
	}
	m.mu.Unlock()
	s := &Session{manager: m, scopes: scopes, spec: g, driver: d, state: "Preparing"}
	failure := s.prepareClients(ctx)
	if failure != nil {
		var residual *executor.ResidualError
		if errors.As(failure, &residual) {
			s.HoldCleanup(residual)
		}
		cleanup, cancel := context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
		defer cancel()
		return s, errors.Join(failure, s.Close(cleanup))
	}
	s.state = "Ready"
	return s, nil
}

// Only drivers with independent, concurrency-safe remote controllers opt in.
// Runtime ports are already leased and handed off before Prepare is called.
func (s *Session) parallelClients() bool {
	d, ok := s.driver.(interface{ ParallelRemoteStart() bool })
	if !ok || !d.ParallelRemoteStart() || s.spec.Mode != "managed" || len(s.spec.Clients) < 2 {
		return false
	}
	hosts := map[string]bool{}
	for _, c := range s.spec.Clients {
		_, host, _ := strings.Cut(c.Host, "@")
		if host == "" {
			host = c.Host
		}
		if host == "" || hosts[host] || len(c.PortRange) != 2 || c.DummyServerPort == 0 || c.SubdirSourceRole != "" || c.Subdir != "" {
			return false
		}
		hosts[host] = true
	}
	return true
}

func (s *Session) prepareClients(ctx context.Context) error {
	clients := s.spec.Clients
	resources := make([]Resource, len(clients))
	failures := make([]error, len(clients))
	parallel := s.parallelClients()
	var wg sync.WaitGroup
	for i, c := range clients {
		if parallel {
			wg.Add(1)
			go func() { defer wg.Done(); resources[i], failures[i] = s.prepareClient(ctx, c) }()
		} else {
			resources[i], failures[i] = s.prepareClient(ctx, c)
			if failures[i] != nil {
				break
			}
		}
	}
	// Drain even on failure. Cancelling an in-flight launch can lose its PID.
	wg.Wait()
	for _, r := range resources {
		if r.ID != "" {
			s.resources = append(s.resources, r)
		}
	}
	return errors.Join(failures...)
}

func (s *Session) prepareClient(ctx context.Context, c ClientSpec) (Resource, error) {
	record := func(action string, r Resource, err error) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.recordError(action, r, err)
	}
	if c.SubdirSourceRole != "" {
		return Resource{}, record("deferred", Resource{Role: c.Role}, nil)
	}
	if err := ctx.Err(); err != nil {
		return Resource{}, err
	}
	if err := record("launch-intent", Resource{Role: c.Role, Path: c.Mount}, nil); err != nil {
		return Resource{}, err
	}
	r, err := s.driver.Start(ctx, s.spec, c)
	if r.ID != "" {
		err = errors.Join(err, record("started", r, nil))
	}
	if err != nil {
		return r, err
	}
	if r.ID == "" {
		return r, fmt.Errorf("driver omitted resource identity")
	}
	ready, err := s.driver.Ready(ctx, r)
	if ready.ID != "" {
		r = ready
		err = errors.Join(err, record("ready", ready, err))
	}
	return r, err
}

// StartDeferredRole starts one managed subdirectory client for the current
// Case. effectiveSubdir is relative to the source mount and must end at the
// configured subtree, beneath the Case-owned namespace.
func (s *Session) StartDeferredRole(ctx context.Context, role, effectiveSubdir string) (resource Resource, startErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.state != "Running" || s.spec.Mode != "managed" || s.holdErr != nil {
		return Resource{}, fmt.Errorf("deferred role start requires a running managed session")
	}
	var client ClientSpec
	for _, configured := range s.spec.Clients {
		if configured.Role == role {
			client = configured
			break
		}
	}
	if client.Role == "" || client.SubdirSourceRole == "" || !posix.SafeRelativePath(effectiveSubdir) || effectiveSubdir != client.Subdir && !strings.HasSuffix(effectiveSubdir, "/"+client.Subdir) {
		return Resource{}, fmt.Errorf("invalid deferred role %q subtree", role)
	}
	s.deferredStarts++
	g := s.spec
	if client.Workspace.Session != "" {
		// Deferred roles share the session's launch sequence with restarts.
		if s.deferredStarts > 1 {
			s.launchSequence++
			g.SessionID = fmt.Sprintf("%s-r%d", s.spec.SessionID, s.launchSequence)
		}
	} else {
		baseWorkRoot := client.WorkRoot
		if baseWorkRoot == "" {
			baseWorkRoot = s.spec.WorkRoot
		}
		client.WorkRoot = filepath.Join(baseWorkRoot, fmt.Sprintf("case-%s-%d", role, s.deferredStarts))
	}
	for _, active := range s.resources {
		if active.Role == role {
			return Resource{}, fmt.Errorf("deferred role %q already active", role)
		}
	}
	for _, active := range s.resources {
		if active.Role == client.SubdirSourceRole {
			source := active
			client.SubdirSource = &source
			break
		}
	}
	if client.SubdirSource == nil {
		return Resource{}, fmt.Errorf("subdirectory source role is not ready")
	}
	client.Subdir = effectiveSubdir
	if err := s.record("case-launch-intent", Resource{Role: role, Path: effectiveSubdir}); err != nil {
		return Resource{}, err
	}
	r, err := s.driver.Start(ctx, g, client)
	if r.ID != "" {
		s.resources = append(s.resources, r)
		err = errors.Join(err, s.record("case-started", r))
	}
	if err != nil || r.ID == "" {
		if err == nil {
			err = errors.New("driver omitted resource identity")
		}
		s.state, s.tainted, s.holdErr = "Quarantined", true, err
		return Resource{}, err
	}
	ready, err := s.driver.Ready(ctx, r)
	if ready.ID != "" {
		s.resources[len(s.resources)-1] = ready
		err = errors.Join(err, s.recordError("case-ready", ready, err))
	}
	if err != nil {
		s.state, s.tainted, s.holdErr = "Quarantined", true, err
		return Resource{}, err
	}
	return ready, nil
}
func (s *Session) record(action string, r Resource) error {
	return s.recordError(action, r, nil)
}
func (s *Session) recordError(action string, r Resource, failure error) error {
	entry := journalEntry{Group: s.spec.ID, Profile: s.clientProfile(r.Role), At: time.Now().UTC(), Action: action, Resource: r}
	if failure != nil {
		entry.Error = failure.Error()
	}
	s.entries = append(s.entries, entry)
	b, err := json.MarshalIndent(s.entries, "", "  ")
	if err != nil {
		return err
	}
	if err := report.AtomicWrite(s.spec.OutputDir, s.spec.SessionID+"-resources.json", b); err != nil {
		return err
	}
	if failure == nil && (action == "ready" || strings.HasSuffix(action, "-ready")) && s.manager != nil && s.manager.ClientNotify != nil && r.ConfigFile != nil && r.Owned {
		f := r.ConfigFile
		host := r.Host
		if host == "" {
			host = "本机"
		}
		s.manager.ClientNotify(fmt.Sprintf("客户端就绪  run=%s  group=%s  session=%s\n  %s  host=%s  pid=%d  profile=%s  port=%s\n  配置 %s\n  挂载 %s\n  缓存 %s\n  日志 %s\n  控制台 %s", s.spec.RunID, s.spec.ID, s.spec.SessionID, r.Role, host, r.PID, entry.Profile, f.Flags["vfs_dummy_server_port"], f.Path, r.Path, r.CacheDir, f.Flags["log_dir"], filepath.Join(f.Flags["log_dir"], "console.log")))
	}
	return nil
}
func (s *Session) Journal() string {
	return filepath.Join(s.spec.OutputDir, s.spec.SessionID+"-resources.json")
}

// LifecycleEvidence counts observations in this session, including partial
// preparation and later replacements. Attached resources belong to the caller.
func (s *Session) LifecycleEvidence() report.ClientLifecycleCounts {
	s.mu.Lock()
	defer s.mu.Unlock()
	var counts report.ClientLifecycleCounts
	for _, entry := range s.entries {
		if s.spec.Mode != "managed" || !entry.Resource.Owned {
			continue
		}
		switch entry.Action {
		case "started", "case-started", "restart-started", "role-restart-started":
			if entry.Resource.PID > 0 {
				counts.Started++
			}
		case "ready", "case-ready", "restart-ready", "role-restart-ready":
			if entry.Error == "" && entry.Resource.MountID != 0 {
				counts.ReadyMounts++
			}
		case "stopped", "role-stopped", "restart-stopped", "role-restart-stopped":
			counts.Released++
			if entry.Resource.MountID != 0 {
				counts.ReleasedMounts++
			}
		}
	}
	return counts
}

// ClientConfigEvidence returns one pair of file snapshots per managed launch,
// including replacements and clients removed during rollback or cleanup.
func (s *Session) ClientConfigEvidence() []report.ClientConfigEvidence {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.spec.Mode != "managed" {
		return nil
	}
	return clientHistory(s.entries, s.spec.ID, s.spec.SessionID, s.spec.SlotID)
}
func (s *Session) clientProfile(role string) string {
	for _, c := range s.spec.Clients {
		if c.Role == role {
			return c.Profile
		}
	}
	return ""
}

// ReadClientJournal reads a run-local, atomically published resource journal.
// It never opens paths stored in the evidence.
func ReadClientJournal(data []byte, group, session string) ([]report.ClientConfigEvidence, error) {
	var entries []journalEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	if len(entries) > 0 && entries[0].Group != "" {
		group = entries[0].Group
	}
	return clientHistory(entries, group, session, ""), nil
}
func clientHistory(entries []journalEntry, group, session, slot string) []report.ClientConfigEvidence {
	var configs []report.ClientConfigEvidence
	type launchID struct {
		pid   int
		token string
	}
	ready := map[launchID]*executor.LaunchProof{}
	for _, entry := range entries {
		if p := entry.Resource.Launch; p != nil && p.Observed != nil {
			ready[launchID{p.PID, p.Token}] = p
		}
	}
	generation := map[string]int{}
	last := map[string]int{}
	cache := map[[2]string]bool{}
	for _, entry := range entries {
		switch entry.Action {
		case "role-stopped", "role-restart-stopped", "restart-stopped", "stopped", "crash-writer-exited":
			if i, ok := last[entry.Resource.Role]; ok && configs[i].ResourceID == entry.Resource.ID && configs[i].StoppedAt.IsZero() {
				configs[i].StoppedAt = entry.At
			}
		case "started", "case-started", "role-restart-started", "restart-started":
			r := entry.Resource
			if p := ready[launchID{r.PID, r.StartToken}]; p != nil {
				r.Launch = p
			}
			if r.Owned && r.ConfigFile != nil && r.ConfigFile.Kind == "generated_config" {
				generation[r.Role]++
				last[r.Role] = len(configs)
				key := [2]string{r.Host, r.CacheDir}
				reused := r.CacheDir != "" && cache[key]
				cache[key] = true
				configs = append(configs, report.ClientConfigEvidence{
					ResourceID: r.ID, StartedAt: entry.At, PID: r.PID, Mount: r.Path, Profile: entry.Profile, Generation: generation[r.Role], ReusedCache: reused,
					GroupID: group, SlotID: slot, SessionID: session,
					Launch: r.Launch, Role: r.Role, Host: r.Host, Status: "generated", Version: r.BinaryVersion,
					BaseConfig: r.BaseConfig, Snapshot: r.ConfigFile, ConfigOverrides: r.ConfigOverrides,
				})
			}
		}
	}
	return configs
}

func (s *Session) Running() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != "Ready" {
		return fmt.Errorf("session not ready")
	}
	s.state = "Running"
	return nil
}

// Restart replaces every owned client in a running Managed group. The old
// resources must be stopped before any replacement is started.
func (s *Session) Restart(ctx context.Context) error { return s.restart(ctx, false, nil) }

// RestartReusingWriterCache preserves only the stopped writer's owned disk
// cache. The reader still receives a fresh cache and independent mount.
func (s *Session) RestartReusingWriterCache(ctx context.Context) error {
	return s.restart(ctx, true, nil)
}

// RestartObservingWriterCache runs observe after both clients exit and before
// starting either replacement. The callback must not call back into Session.
func (s *Session) RestartObservingWriterCache(ctx context.Context, observe func(context.Context)) error {
	return s.restart(ctx, true, observe)
}

// StopRole gracefully unmounts one owned client while the other members of a
// Managed group remain active. The stopped resource is removed from final
// cleanup only after the driver confirms that it has exited.
func (s *Session) StopRole(ctx context.Context, role string) (stopErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.state != "Running" || s.spec.Mode != "managed" || s.holdErr != nil {
		return fmt.Errorf("role stop requires a running managed session")
	}
	index := -1
	for i, r := range s.resources {
		if r.Role == role {
			if index >= 0 {
				return fmt.Errorf("ambiguous role %q", role)
			}
			index = i
		}
	}
	if index < 0 {
		return fmt.Errorf("active role %q missing", role)
	}
	r := s.resources[index]
	if !r.Owned {
		return fmt.Errorf("cannot stop borrowed role %q", role)
	}
	defer func() {
		if stopErr != nil {
			s.state, s.tainted, s.holdErr = "Quarantined", true, stopErr
		}
	}()
	if err := s.record("role-stop-intent", r); err != nil {
		return err
	}
	bounded, cancel := context.WithTimeout(ctx, s.spec.Lifecycle.WithDefaults().StopTimeout)
	defer cancel()
	if err := s.driver.Stop(bounded, r); err != nil {
		_ = s.record("role-stop-failed", r)
		return fmt.Errorf("stop role %q: %w", role, err)
	}
	if err := s.record("role-stopped", r); err != nil {
		return err
	}
	s.resources = append(s.resources[:index], s.resources[index+1:]...)
	return nil
}

// RestartRole gracefully replaces one owned client while preserving every
// other mount. The optional cache reuse is restricted to that same role.
func (s *Session) RestartRole(ctx context.Context, role string, reuseCache bool) (replacement Resource, restartErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.state != "Running" || s.spec.Mode != "managed" || s.holdErr != nil {
		return Resource{}, fmt.Errorf("role restart requires a running managed session")
	}
	index := -1
	var client ClientSpec
	for i, r := range s.resources {
		if r.Role == role {
			if index >= 0 {
				return Resource{}, fmt.Errorf("ambiguous role %q", role)
			}
			index = i
		}
	}
	for _, c := range s.spec.Clients {
		if c.Role == role {
			client = c
			break
		}
	}
	if index < 0 || client.Role == "" {
		return Resource{}, fmt.Errorf("active role %q missing", role)
	}
	old := s.resources[index]
	if !old.Owned {
		return Resource{}, fmt.Errorf("cannot restart borrowed role %q", role)
	}
	defer func() {
		if restartErr != nil {
			s.state, s.tainted, s.holdErr = "Quarantined", true, restartErr
		}
	}()
	if err := s.record("role-restart-stop-intent", old); err != nil {
		return Resource{}, err
	}
	bound, cancel := context.WithTimeout(ctx, s.spec.Lifecycle.WithDefaults().StopTimeout)
	err := s.driver.Stop(bound, old)
	cancel()
	if err != nil {
		_ = s.record("role-restart-stop-failed", old)
		return Resource{}, fmt.Errorf("stop role %q for restart: %w", role, err)
	}
	if err = s.record("role-restart-stopped", old); err != nil {
		return Resource{}, err
	}
	s.resources = append(s.resources[:index], s.resources[index+1:]...)
	s.restarts++
	s.launchSequence++
	g := s.spec
	g.SessionID = fmt.Sprintf("%s-r%d", s.spec.SessionID, s.launchSequence)
	if reuseCache {
		if old.CacheDir == "" {
			return Resource{}, fmt.Errorf("cache directory unavailable for %q", role)
		}
		g.RestartCacheDirs = map[string]string{role: old.CacheDir}
	}
	if err = s.record("role-restart-launch-intent", Resource{Role: role}); err != nil {
		return Resource{}, err
	}
	r, err := s.driver.Start(ctx, g, client)
	if r.ID != "" {
		s.resources = slices.Insert(s.resources, index, r)
		err = errors.Join(err, s.record("role-restart-started", r))
	}
	if r.ID == "" && err == nil {
		err = fmt.Errorf("driver omitted replacement identity")
	}
	if err != nil {
		return Resource{}, fmt.Errorf("start role %q: %w", role, err)
	}
	ready, err := s.driver.Ready(ctx, r)
	if ready.ID != "" {
		s.resources[index] = ready
		err = errors.Join(err, s.recordError("role-restart-ready", ready, err))
	}
	if err != nil {
		return Resource{}, fmt.Errorf("ready role %q: %w", role, err)
	}
	return ready, nil
}

// CrashWriter is an explicit fault, separate from graceful Stop. Only drivers
// that can prove ownership and confirm exit may implement this capability.
func (s *Session) CrashWriter(ctx context.Context) (faultErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.state != "Running" || s.spec.Mode != "managed" || s.holdErr != nil || s.writerCrashed {
		return fmt.Errorf("writer crash requires an unfaulted running managed session")
	}
	d, ok := s.driver.(interface {
		CrashWriter(context.Context, Resource) error
	})
	if !ok {
		return fmt.Errorf("driver does not support controlled writer crash")
	}
	var writer Resource
	for _, r := range s.resources {
		if !r.Owned {
			return fmt.Errorf("cannot fault session containing borrowed resources")
		}
		if r.Role == "client1" {
			if writer.ID != "" {
				return fmt.Errorf("ambiguous writer resource")
			}
			writer = r
		}
	}
	if writer.ID == "" {
		return fmt.Errorf("owned writer missing")
	}
	defer func() {
		if faultErr != nil {
			s.state = "Quarantined"
			s.tainted = true
			s.holdErr = faultErr
		}
	}()
	if err := s.record("crash-writer-intent", writer); err != nil {
		return err
	}
	bounded, cancel := context.WithTimeout(ctx, s.spec.Lifecycle.WithDefaults().StopTimeout)
	defer cancel()
	if err := d.CrashWriter(bounded, writer); err != nil {
		_ = s.record("crash-writer-failed", writer)
		return err
	}
	s.writerCrashed = true
	return s.record("crash-writer-exited", writer)
}

func (s *Session) restart(ctx context.Context, reuseWriterCache bool, observe func(context.Context)) (restartErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.state != "Running" || s.spec.Mode != "managed" || s.holdErr != nil {
		return fmt.Errorf("restart requires a running managed session")
	}
	defer func() {
		if restartErr != nil {
			s.state = "Quarantined"
			s.tainted = true
			s.holdErr = restartErr
		}
	}()
	s.state = "Restarting"
	for i := len(s.resources) - 1; i >= 0; i-- {
		r := s.resources[i]
		if !r.Owned {
			s.state = "Quarantined"
			s.tainted = true
			return fmt.Errorf("cannot restart borrowed resource %s", r.ID)
		}
		bounded, cancel := context.WithTimeout(ctx, s.spec.Lifecycle.WithDefaults().CleanupTimeout)
		err := s.driver.Stop(bounded, r)
		cancel()
		if err != nil {
			s.state = "Quarantined"
			s.tainted = true
			_ = s.record("restart-stop-failed", r)
			return fmt.Errorf("stop %s for restart: %w", r.ID, err)
		}
		if err = s.record("restart-stopped", r); err != nil {
			s.state = "Quarantined"
			s.tainted = true
			return err
		}
	}
	var writerCacheDir string
	if observe != nil {
		observe(ctx)
	}
	if reuseWriterCache {
		for _, resource := range s.resources {
			if resource.Role == "client1" {
				writerCacheDir = resource.CacheDir
			}
		}
		if writerCacheDir == "" {
			return fmt.Errorf("writer cache directory unavailable for restart")
		}
	}
	s.resources = nil
	s.restarts++
	s.launchSequence++
	g := s.spec
	g.SessionID = fmt.Sprintf("%s-r%d", s.spec.SessionID, s.launchSequence)
	if reuseWriterCache {
		g.RestartCacheDirs = map[string]string{"client1": writerCacheDir}
	}
	for _, client := range g.Clients {
		if err := ctx.Err(); err != nil {
			s.state = "Quarantined"
			s.tainted = true
			return err
		}
		if err := s.record("restart-launch-intent", Resource{Role: client.Role}); err != nil {
			s.state = "Quarantined"
			s.tainted = true
			return err
		}
		r, err := s.driver.Start(ctx, g, client)
		if r.ID != "" {
			s.resources = append(s.resources, r)
			err = errors.Join(err, s.record("restart-started", r))
		}
		if r.ID == "" && err == nil {
			err = errors.New("driver omitted resource identity")
		}
		if err != nil {
			s.state = "Quarantined"
			s.tainted = true
			var residual *executor.ResidualError
			if errors.As(err, &residual) {
				s.holdErr = err
			}
			return fmt.Errorf("restart start %s: %w", client.Role, err)
		}
		ready, err := s.driver.Ready(ctx, r)
		if ready.ID != "" {
			s.resources[len(s.resources)-1] = ready
			err = errors.Join(err, s.recordError("restart-ready", ready, err))
		}
		if err != nil {
			var residual *executor.ResidualError
			if errors.As(err, &residual) {
				s.holdErr = err
			}
			s.state = "Quarantined"
			s.tainted = true
			return fmt.Errorf("restart ready %s: %w", client.Role, err)
		}
	}
	s.state = "Running"
	s.writerCrashed = false
	return nil
}

func (s *Session) Quarantine() { s.mu.Lock(); defer s.mu.Unlock(); s.tainted = true }
func (s *Session) HoldCleanup(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.holdErr = err
	s.tainted = true
}

// UnsafeReason reports whether this session may no longer run another case.
func (s *Session) UnsafeReason() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.holdErr != nil {
		return s.holdErr
	}
	if s.tainted {
		return fmt.Errorf("session quarantined")
	}
	return nil
}
func (s *Session) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.closeErr
	}
	s.closed = true
	s.state = "Draining"
	s.state = "Closing"
	var errs []error
	if s.holdErr != nil {
		errs = append(errs, fmt.Errorf("client cleanup withheld after unsafe session state: %w", s.holdErr))
	}
	for i := len(s.resources) - 1; i >= 0; i-- {
		r := s.resources[i]
		if !r.Owned {
			continue
		}
		if s.holdErr != nil {
			_ = s.record("retained-active-helper", r)
			continue
		}
		if err := s.driver.Stop(ctx, r); err != nil {
			errs = append(errs, err)
			_ = s.record("residual", r)
		} else if err = s.record("stopped", r); err != nil {
			errs = append(errs, err)
		}
	}
	s.closeErr = errors.Join(errs...)
	if s.closeErr != nil || s.tainted {
		s.state = "Quarantined"
	} else {
		s.state = "Closed"
		s.manager.mu.Lock()
		for _, scope := range s.scopes {
			delete(s.manager.reserved, scope)
		}
		s.manager.mu.Unlock()
	}
	return s.closeErr
}
func (s *Session) State() string { s.mu.Lock(); defer s.mu.Unlock(); return s.state }
func (s *Session) Restarts() int { s.mu.Lock(); defer s.mu.Unlock(); return s.restarts }
func (s *Session) Resources() []Resource {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.resources)
}
