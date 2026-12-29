package external

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/dingofs"
	env "dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/payload"
)

func (p Plan) group(run, dir string) env.GroupSpec {
	e := p.env
	fill := p.Plan != metadataPlan && !p.integrity()
	zero, off := 0, false
	profile := env.ProfileSpec{CacheStore: "none", FillGroupCache: &fill, EnableStage: fill,
		AttrCacheTimeoutS: &zero, EntryCacheTimeoutS: &zero, ReaddirCache: &off}
	if fill {
		profile.CacheGroup = e.CacheGroup
	}
	g := env.GroupSpec{
		ID: "fault79", Mode: "managed", Filesystem: p.Filesystem, ClientBinary: e.ClientBinary, ClientBaseConfig: e.ClientConfig,
		WorkRoot: e.WorkRoot, RunID: run, SessionID: run, OutputDir: dir,
		Profiles:  map[string]env.ProfileSpec{"fault": profile},
		Lifecycle: env.LifecycleSpec{HealthTimeout: time.Minute, UnmountTimeout: 10 * time.Second, StopTimeout: 30 * time.Second, CleanupTimeout: 2 * time.Minute},
	}
	var startup configfile.Startup
	if e.Launcher == "dingo" {
		startup = configfile.Startup{Launcher: "dingo", Mode: "conf", CLI: e.Dingo}
	}
	for _, n := range e.Nodes {
		if n.Host != p.Writer && n.Host != p.Reader {
			continue
		}
		// The managed driver takes one discovery endpoint. Use the writer node's
		// MDS, outside the targeted host for single-instance failures.
		if len(g.MDS) == 0 {
			g.MDS = []string{n.MDS}
		}
		g.Clients = append(g.Clients, env.ClientSpec{Startup: startup, SSHIdentityFile: e.identity, SSHKnownHostsFile: e.knownHosts, Role: fmt.Sprintf("client%d", len(g.Clients)+1), Host: e.SSHUser + "@" + n.Host,
			Profile: "fault", DummyServerPort: n.ClientPort, OverrideFlags: map[string]string{"fuse_enable_keep_cache": "false", "vfs_prefetch_blocks": "0"}})
	}
	if p.s3Integrity() {
		p.configureS3(&g)
	}
	return g
}

type readCheck struct {
	Name, ExpectedSHA256, SHA256 string
	ExpectedSize, Size           int64
}

type workload struct {
	record         *journal
	session        *env.Session
	writer, reader *executor.Supervisor
}

func (w *workload) start(ctx context.Context, g env.GroupSpec) error {
	helper, err := os.Executable()
	if err != nil {
		return err
	}
	driver := &dingofs.Driver{Helper: helper}
	var selected env.Driver = driver
	if w.record.diagnosticsEnabled() {
		selected = &diagnosticDriver{Driver: driver, j: w.record}
	}
	w.session, err = env.NewManager().Prepare(ctx, g, selected)
	if err != nil {
		return err
	}
	if err = w.session.Running(); err != nil {
		return err
	}
	resources := w.session.Resources()
	if len(resources) != 2 || resources[0].HostID == resources[1].HostID {
		return fmt.Errorf("expected two independent env79 mounts")
	}
	for i, r := range resources {
		if !r.Owned || r.HostID == "" || r.Host != g.Clients[i].Host || r.Identity.Source != "DingoFS:"+g.Filesystem || r.Identity.Root != "/" {
			return fmt.Errorf("unexpected env79 mount identity on %s", r.Host)
		}
		spec := executor.StartSpec{RunID: g.RunID, SessionID: g.SessionID, InstanceID: "fault", ActorID: r.Role, Mount: r.Path,
			ExpectedMountID: r.MountID, ExpectedIdentity: &r.Identity, CrossHost: true, JoinExisting: i == 1, RequestTimeout: 90 * time.Second}
		if w.record != nil && w.record.Plan.rolling() {
			spec.MetadataCase = "fault.integrity_race"
		} else if i == 0 && w.record != nil && w.record.Plan.s3Integrity() && w.record.Plan.Scene == "s3_put_internal_error_after_first" {
			spec.MetadataCase = "fault.partial_upload"
		}
		actor, err := executor.StartOnEndpoint(ctx, helper, executor.RemoteEndpoint{Host: r.Host, IdentityFile: g.Clients[i].SSHIdentityFile, KnownHostsFile: g.Clients[i].SSHKnownHostsFile}, spec)
		if err != nil {
			return err
		}
		if i == 0 {
			w.writer = actor
		} else {
			w.reader = actor
		}
	}
	return nil
}

func (w *workload) close() error {
	var err error
	for _, actor := range []*executor.Supervisor{w.reader, w.writer} {
		if actor != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			err = errors.Join(err, actor.Close(ctx))
			cancel()
		}
	}
	if w.session != nil {
		var residual *executor.ResidualError
		if errors.As(err, &residual) {
			w.session.HoldCleanup(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		err = errors.Join(err, w.session.Close(ctx))
	}
	return err
}

func op(r executor.OpResult, err error) error {
	if r.Errno != 0 {
		return errors.Join(err, syscall.Errno(r.Errno))
	}
	return err
}

const baselineSize = 4 << 20
const activeSize = 1 << 20

func (w *workload) publish(ctx context.Context, name string, size int) error {
	r, err := w.writer.WriteSeededSyncOpen(ctx, name, 1, size)
	if err = op(r, err); err != nil {
		return fmt.Errorf("write and fsync %s: %w", name, err)
	}
	if err = op(w.writer.ReleaseFile(ctx)); err != nil {
		return err
	}
	if r.Bytes != int64(size) {
		return fmt.Errorf("short write %s: %d/%d", name, r.Bytes, size)
	}
	return w.verify(ctx, name, name, size)
}

func (w *workload) verify(ctx context.Context, name, original string, size int) error {
	b := make([]byte, size)
	payload.Fill(b, 1, original, 1, 0)
	want := fmt.Sprintf("%x", sha256.Sum256(b))
	got, n, r, err := w.reader.DigestFile(ctx, name)
	if err = op(r, err); err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}
	w.record.Reads = append(w.record.Reads, readCheck{name, want, got, int64(size), n})
	if got != want || n != int64(size) {
		return fmt.Errorf("%s: got %d bytes sha256=%s, expected %d bytes sha256=%s", name, n, got, size, want)
	}
	return nil
}

func (w *workload) active(ctx context.Context) error {
	if err := w.publish(ctx, "active", activeSize); err != nil {
		return err
	}
	if err := op(w.writer.TruncateSync(ctx, "active", activeSize/4)); err != nil {
		return err
	}
	if err := w.verify(ctx, "active", "active", activeSize/4); err != nil {
		return err
	}
	if err := op(w.writer.Rename(ctx, "active", "renamed")); err != nil {
		return err
	}
	exists, r, err := w.reader.Exists(ctx, "active")
	if err = op(r, err); err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("old name still visible after rename")
	}
	return w.verify(ctx, "renamed", "active", activeSize/4)
}

func (w *workload) verifyRecovery(ctx context.Context) error {
	if err := w.verify(ctx, "baseline", "baseline", baselineSize); err != nil {
		return err
	}
	if err := w.verify(ctx, "renamed", "active", activeSize/4); err != nil {
		return err
	}
	return w.publish(ctx, "recovered", activeSize)
}

func (e environment) membersReady(members []cachegroup.Member, shrunk bool) bool {
	online := 0
	seen := make(map[string]bool, len(members))
	for _, m := range members {
		if seen[m.ID] {
			return false
		}
		seen[m.ID] = true
		match := false
		for i, n := range e.Nodes {
			if m.ID != n.Member || m.Endpoint != fmt.Sprintf("%s:%d", n.Host, n.CachePort) {
				continue
			}
			match = true
			if shrunk && i == 0 {
				if m.State == 1 {
					return false
				}
			} else if m.State == 1 && m.Weight > 0 {
				online++
			} else {
				return false
			}
		}
		if !match {
			return false
		}
	}
	return shrunk && online == 2 || !shrunk && online == 3
}

func (j *journal) waitCache(ctx context.Context, shrunk bool) error {
	p := j.Plan
	if p.Plan == metadataPlan || p.integrity() {
		return nil
	}
	e := p.env
	spec := cachegroup.Spec{Name: e.CacheGroup, DingoBinary: e.Dingo, QueryEndpoint: e.endpoint(e.Nodes[2].Host)}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	for {
		snap, err := cachegroup.Query(ctx, spec, e.Nodes[1].MDS, false)
		if err == nil && e.membersReady(snap.Members, shrunk) {
			j.Cache = append(j.Cache, snap)
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("cache %s shrunk=%t members=%v: %w", e.CacheGroup, shrunk, snap.Members, errors.Join(ctx.Err(), err))
		case <-time.After(3 * time.Second):
		}
	}
}
