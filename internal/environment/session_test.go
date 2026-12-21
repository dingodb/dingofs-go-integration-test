package environment

import (
	"context"
	"dingofs-test/internal/executor"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

type recordingDriver struct {
	sources                       []*Resource
	failRole                      string
	failReady, failStop, borrowed bool
	stopped                       []string
	started                       int
	residual                      bool
	reused                        []map[string]string
	workRoots                     []string
}

func (d *recordingDriver) Start(ctx context.Context, g GroupSpec, c ClientSpec) (Resource, error) {
	d.sources = append(d.sources, c.SubdirSource)
	d.started++
	d.workRoots = append(d.workRoots, c.WorkRoot)
	cacheDir := filepath.Join(g.WorkRoot, g.SessionID+"-"+c.Role, "cache")
	if reused := g.RestartCacheDirs[c.Role]; reused != "" {
		cacheDir = reused
	}
	d.reused = append(d.reused, g.RestartCacheDirs)
	r := Resource{Kind: "client", ID: c.Role, Role: c.Role, Path: filepath.Join(g.WorkRoot, c.Role), CacheDir: cacheDir, PID: 1234, Owned: !d.borrowed, StartToken: g.SessionID}
	if c.Role == d.failRole {
		return r, errors.New("failed after start")
	}
	return r, nil
}
func (d *recordingDriver) Ready(ctx context.Context, r Resource) (Resource, error) {
	r.MountID = 1
	if d.residual {
		return r, &executor.ResidualError{PID: 42, StartToken: "boot:42", Namespace: "run/health"}
	}
	if d.failReady {
		return r, errors.New("not ready")
	}
	return r, nil
}
func TestResidualHealthHelperPreventsClientStop(t *testing.T) {
	d := &recordingDriver{residual: true}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err == nil || s.State() != "Quarantined" || len(d.stopped) != 0 {
		t.Fatalf("client stopped despite active helper: state=%s stopped=%v err=%v", s.State(), d.stopped, err)
	}
}
func (d *recordingDriver) Stop(ctx context.Context, r Resource) error {
	d.stopped = append(d.stopped, r.ID)
	if d.failStop {
		return errors.New("stop failed")
	}
	return nil
}
func group(t *testing.T) GroupSpec {
	return GroupSpec{ID: "g", Mode: "managed", RunID: "run", SessionID: "session", WorkRoot: t.TempDir(), OutputDir: t.TempDir(), Filesystem: "testfs", Clients: []ClientSpec{{Role: "client1", Profile: "test:local-read-on"}, {Role: "client2", Profile: "test:local-read-on"}}}
}

func TestManagedSessionDefersSubdirectoryClient(t *testing.T) {
	d := &recordingDriver{}
	g := group(t)
	g.Clients[1].SubdirSourceRole = "client1"
	g.Clients[1].Subdir = "scope"
	s, err := NewManager().Prepare(context.Background(), g, d)
	if err == nil {
		err = s.Running()
	}
	if err != nil {
		t.Fatal(err)
	}
	resources := s.Resources()
	if d.started != 1 || len(resources) != 1 || resources[0].Role != "client1" {
		t.Fatalf("prepared resources=%+v starts=%d", resources, d.started)
	}
	reader, err := s.StartDeferredRole(context.Background(), "client2", ".dingofs-test-cases/run/instance/scope")
	if err != nil || reader.Role != "client2" || d.started != 2 {
		t.Fatalf("start deferred reader=%+v starts=%d err=%v", reader, d.started, err)
	}
	if d.sources[1] == nil || !reflect.DeepEqual(*d.sources[1], resources[0]) {
		t.Fatal("deferred client did not receive ready source identity")
	}
	if err = s.StopRole(context.Background(), "client2"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.StartDeferredRole(context.Background(), "client2", ".dingofs-test-cases/run/instance/scope"); err != nil {
		t.Fatal(err)
	}
	if d.workRoots[1] == d.workRoots[2] {
		t.Fatalf("deferred restart reused work root %q", d.workRoots[1])
	}
}

func TestManagedSessionDoesNotDeferOrdinaryReader(t *testing.T) {
	d := &recordingDriver{}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err != nil || d.started != 2 || len(s.Resources()) != 2 {
		t.Fatalf("ordinary preparation starts=%d resources=%d err=%v", d.started, len(s.Resources()), err)
	}
}
func TestRollbackIncludesResourceReturnedWithError(t *testing.T) {
	d := &recordingDriver{failRole: "client2"}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err == nil {
		t.Fatal("partial start accepted")
	}
	if !reflect.DeepEqual(d.stopped, []string{"client2", "client1"}) {
		t.Fatal(d.stopped)
	}
	if s.State() != "Closed" {
		t.Fatal(s.State())
	}
}
func TestCloseOnceAndBorrowed(t *testing.T) {
	for _, borrowed := range []bool{false, true} {
		d := &recordingDriver{borrowed: borrowed}
		s, err := NewManager().Prepare(context.Background(), group(t), d)
		if err != nil {
			t.Fatal(err)
		}
		if len(s.Resources()) != 2 {
			t.Fatal("missing journal resources")
		}
		r := s.Resources()
		r[0].Owned = false
		if err = s.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		_ = s.Close(context.Background())
		want := 2
		if borrowed {
			want = 0
		}
		if len(d.stopped) != want || s.State() != "Closed" {
			t.Fatal(d.stopped, s.State())
		}
	}
}
func TestReservationAndQuarantine(t *testing.T) {
	m := NewManager()
	g := group(t)
	d := &recordingDriver{failStop: true}
	s, err := m.Prepare(context.Background(), g, d)
	if err != nil {
		t.Fatal(err)
	}
	other := &recordingDriver{}
	if _, err = m.Prepare(context.Background(), g, other); err == nil || other.started != 0 {
		t.Fatal("reservation not held")
	}
	if s.Close(context.Background()) == nil || s.State() != "Quarantined" {
		t.Fatal("unsafe release")
	}
	if _, err = m.Prepare(context.Background(), g, other); err == nil {
		t.Fatal("quarantine released")
	}
}
func TestReadyFailureRecordsMount(t *testing.T) {
	d := &recordingDriver{failReady: true}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err == nil || len(d.stopped) != 1 {
		t.Fatal(err, d.stopped)
	}
	if s.Resources()[0].MountID != 1 {
		t.Fatal("ready identity lost")
	}
}

func TestManagedSessionRestartReplacesOwnedResources(t *testing.T) {
	d := &recordingDriver{}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Running(); err != nil {
		t.Fatal(err)
	}
	before := s.Resources()
	if err := s.Restart(context.Background()); err != nil {
		t.Fatal(err)
	}
	after := s.Resources()
	if len(after) != 2 || d.started != 4 || len(d.stopped) != 2 || after[0].StartToken == before[0].StartToken {
		t.Fatalf("restart did not replace clients: before=%+v after=%+v started=%d stopped=%v", before, after, d.started, d.stopped)
	}
	if err := s.Close(context.Background()); err != nil || len(d.stopped) != 4 {
		t.Fatalf("final cleanup: %v stopped=%v", err, d.stopped)
	}
}

func TestManagedSessionStopRoleKeepsOtherMountAndAvoidsDoubleStop(t *testing.T) {
	d := &recordingDriver{}
	g := group(t)
	g.Clients = append(g.Clients, ClientSpec{Role: "client3", Profile: "test:local-read-on"})
	s, err := NewManager().Prepare(context.Background(), g, d)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Running(); err != nil {
		t.Fatal(err)
	}
	if err := s.StopRole(context.Background(), "client1"); err != nil {
		t.Fatal(err)
	}
	if len(s.Resources()) != 2 || !reflect.DeepEqual(d.stopped, []string{"client1"}) {
		t.Fatalf("resources=%v stopped=%v", s.Resources(), d.stopped)
	}
	if err := s.StopRole(context.Background(), "client1"); err == nil {
		t.Fatal("accepted second stop")
	}
	if err := s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.stopped, []string{"client1", "client3", "client2"}) {
		t.Fatal(d.stopped)
	}
}

func TestWriterStageObservationRunsBetweenStopAndReplacement(t *testing.T) {
	ctx := context.Background()
	d := &recordingDriver{}
	s, err := NewManager().Prepare(ctx, group(t), d)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Running(); err != nil {
		t.Fatal(err)
	}
	calls := 0
	err = s.RestartObservingWriterCache(ctx, func(context.Context) {
		calls++
		if len(d.stopped) != 2 || d.started != 2 {
			t.Errorf("observation outside handoff boundary: stopped=%v started=%d", d.stopped, d.started)
		}
	})
	if err != nil || calls != 1 || d.started != 4 {
		t.Fatalf("restart err=%v calls=%d started=%d", err, calls, d.started)
	}
	if err = s.Close(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestManagedSessionStopRoleFailureQuarantinesResources(t *testing.T) {
	d := &recordingDriver{failStop: true}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Running(); err != nil {
		t.Fatal(err)
	}
	if err := s.StopRole(context.Background(), "client1"); err == nil {
		t.Fatal("stop failure accepted")
	}
	if s.State() != "Quarantined" || len(s.Resources()) != 2 || s.UnsafeReason() == nil {
		t.Fatalf("state=%s resources=%v", s.State(), s.Resources())
	}
	if err := s.Close(context.Background()); err == nil {
		t.Fatal("unsafe cleanup accepted")
	}
	if len(d.stopped) != 1 {
		t.Fatalf("stop retried after unknown result: %v", d.stopped)
	}
}

func TestManagedSessionRestartRolePreservesOtherClientsAndCache(t *testing.T) {
	d := &recordingDriver{}
	g := group(t)
	g.Clients = append(g.Clients, ClientSpec{Role: "client3", Profile: "test:local-read-on"})
	s, e := NewManager().Prepare(context.Background(), g, d)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Running(); e != nil {
		t.Fatal(e)
	}
	before := s.Resources()
	restarted, e := s.RestartRole(context.Background(), "client2", true)
	if e != nil {
		t.Fatal(e)
	}
	after := s.Resources()
	if len(after) != 3 || restarted.Role != "client2" || restarted.StartToken == before[1].StartToken || restarted.CacheDir != before[1].CacheDir || after[0].StartToken != before[0].StartToken || after[2].StartToken != before[2].StartToken {
		t.Fatalf("before=%v after=%v restarted=%v", before, after, restarted)
	}
	if e = s.Close(context.Background()); e != nil {
		t.Fatal(e)
	}
}

func TestManagedSessionRestartCanReuseOnlyWriterCache(t *testing.T) {
	d := &recordingDriver{}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Running(); err != nil {
		t.Fatal(err)
	}
	before := s.Resources()
	if err := s.RestartReusingWriterCache(context.Background()); err != nil {
		t.Fatal(err)
	}
	after := s.Resources()
	if after[0].CacheDir != before[0].CacheDir || after[1].CacheDir == before[1].CacheDir || d.reused[2]["client1"] != before[0].CacheDir || len(d.reused[3]) != 1 {
		t.Fatalf("cache reuse incorrect: before=%+v after=%+v requests=%+v", before, after, d.reused)
	}
	if err := s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestManagedSessionRestartStopFailureDoesNotStartReplacement(t *testing.T) {
	d := &recordingDriver{}
	s, err := NewManager().Prepare(context.Background(), group(t), d)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Running(); err != nil {
		t.Fatal(err)
	}
	d.failStop = true
	if err := s.Restart(context.Background()); err == nil || d.started != 2 || s.State() != "Quarantined" {
		t.Fatalf("unsafe restart: err=%v started=%d state=%s", err, d.started, s.State())
	}
}

func TestPoolReservationIncludesEveryClientHost(t *testing.T) {
	m := NewManager()
	g := group(t)
	g.Mode = "attached"
	g.Clients = []ClientSpec{{Role: "client1", Host: "a", Mount: "/mnt/fs"}, {Role: "client2", Host: "b", Mount: "/mnt/fs"}}
	s, err := m.Prepare(context.Background(), g, &recordingDriver{borrowed: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	g.Clients = []ClientSpec{{Role: "client1", Host: "c", Mount: "/mnt/other"}, {Role: "client2", Host: "b", Mount: "/mnt/fs"}}
	if _, err = m.Prepare(context.Background(), g, &recordingDriver{borrowed: true}); err == nil {
		t.Fatal("overlapping borrowed client allowed")
	}
	g.Clients = []ClientSpec{{Role: "client1", Host: "c", Mount: "/mnt/fs"}, {Role: "client2", Host: "d", Mount: "/mnt/fs"}}
	other, err := m.Prepare(context.Background(), g, &recordingDriver{borrowed: true})
	if err != nil {
		t.Fatal(err)
	}
	other.Close(context.Background())
}

func TestLifecycleEvidenceAfterPartialPreparation(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		driver                           recordingDriver
		mode                             string
		started, ready, released, mounts int
	}{
		{"normal", recordingDriver{}, "managed", 2, 2, 2, 2},
		{"failed readiness", recordingDriver{failReady: true}, "managed", 1, 0, 1, 1},
		{"retained after failure", recordingDriver{failStop: true}, "managed", 2, 2, 0, 0},
		{"attached", recordingDriver{borrowed: true}, "attached", 0, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := group(t)
			g.Mode = tc.mode
			s, _ := NewManager().Prepare(context.Background(), g, &tc.driver)
			_ = s.Close(context.Background())
			got := s.LifecycleEvidence()
			if got.Started != tc.started || got.ReadyMounts != tc.ready || got.Released != tc.released || got.ReleasedMounts != tc.mounts {
				t.Fatalf("unexpected lifecycle evidence: %+v", got)
			}
		})
	}
}

func TestDeferredClientDynamicLaunchSequence(t *testing.T) {
	g := group(t)
	c := &g.Clients[1]
	c.SubdirSourceRole = "client1"
	c.Subdir = "scope"
	c.Workspace.Session = g.SessionID
	d := &recordingDriver{}
	s, err := NewManager().Prepare(t.Context(), g, d)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Running(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"session", "session-r1", "session-r2"} {
		reader, err := s.StartDeferredRole(t.Context(), "client2", "instance/scope")
		if err != nil || reader.StartToken != want {
			t.Fatal(reader.StartToken, err)
		}
		if err = s.StopRole(t.Context(), "client2"); err != nil {
			t.Fatal(err)
		}
	}
	if s.Restarts() != 0 {
		t.Fatal("case launches counted as restarts")
	}
}
