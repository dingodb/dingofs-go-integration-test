package external

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"dingofs-test/internal/cases"
	env "dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/fault"
)

func (c Case) s3Integrity() bool { return c.Plan == cases.IntegrityS3Plan }
func (c Case) integrity() bool   { return c.s3Integrity() || c.Plan == cases.IntegrityRollingPlan }
func (c Case) staged() bool      { return strings.HasPrefix(c.Scene, "s3_put_drop_") }

func (p Plan) configureS3(g *env.GroupSpec) {
	for i := range g.Clients {
		cl := &g.Clients[i]
		opts := cl.OverrideFlags
		opts["fuse_enable_direct_io"] = "true"
		opts["s3_request_timeout"] = "3000"
		opts["storage_get_max_tries"] = "4"
		opts["storage_put_max_tries"] = "3"
		stage := i == 0 && p.staged()
		if stage || i == 1 && p.Scene == "s3_get_corrupt_middle" {
			profile := g.Profiles["fault"]
			profile.CacheStore = "disk"
			profile.EnableCache = true
			profile.EnableStage = stage
			profile.Writeback = stage
			cl.Profile = "disk"
			g.Profiles["disk"] = profile
			if stage {
				opts["upload_stage_max_tries"] = "2"
				opts["upload_stage_retry_delay_s"] = "1"
			}
		}
	}
}

func (w *workload) restartReader(ctx context.Context) error {
	j := w.record
	g := j.Plan.group(j.OwnerRunID, j.dir)
	if err := w.reader.Close(ctx); err != nil {
		return err
	}
	j.Reader = append(j.Reader, w.reader.Events()...)
	w.reader = nil
	r, err := w.session.RestartRole(ctx, "client2", false)
	if err != nil {
		return err
	}
	cl := g.Clients[1]
	if !r.Owned || r.Host != cl.Host || r.Identity.Source != "DingoFS:"+g.Filesystem || r.Identity.Root != "/" {
		return fmt.Errorf("reader replacement identity mismatch")
	}
	helper, err := os.Executable()
	if err != nil {
		return err
	}
	w.reader, err = executor.StartOnEndpoint(ctx, helper, executor.RemoteEndpoint{Host: r.Host, IdentityFile: cl.SSHIdentityFile, KnownHostsFile: cl.SSHKnownHostsFile}, executor.StartSpec{
		RunID: g.RunID, SessionID: g.SessionID, InstanceID: "fault", ActorID: r.Role, Mount: r.Path, ExpectedMountID: r.MountID, ExpectedIdentity: &r.Identity, CrossHost: true, JoinExisting: true, RequestTimeout: 90 * time.Second})
	return err
}

func (w *workload) writeProbe(ctx context.Context, size int) error {
	r, err := w.writer.WriteSeededSyncOpen(ctx, "probe", 1, size)
	if err = op(r, err); err != nil {
		return err
	}
	if err = op(w.writer.ReleaseFile(ctx)); err != nil {
		return err
	}
	if r.Bytes != int64(size) {
		return fmt.Errorf("short probe write %d/%d", r.Bytes, size)
	}
	return nil
}

func (w *workload) overwriteProbe(ctx context.Context) error {
	// PwriteSync caps a single owned positional write at 4 KiB.
	return op(w.writer.WriteAtSync(ctx, "probe", 0, make([]byte, 4096)))
}

func expectedIO(err error) error {
	if errors.Is(err, syscall.EIO) && !errors.Is(err, executor.ErrMutationUnknown) {
		return nil
	}
	return fmt.Errorf("expected EIO, observed %v", err)
}

func noPartial(ctx context.Context, actor *executor.Supervisor) error {
	m, r, err := actor.Stat(ctx, "probe")
	err = op(r, err)
	if errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.EIO) || err == nil && m.Size == 0 {
		return nil
	}
	return fmt.Errorf("failed upload visible: size=%d err=%v", m.Size, err)
}

func (j *journal) confirmProxy(ctx context.Context, c *client) error {
	minHits, minRetries := 1, 0
	switch j.Plan.Scene {
	case "s3_get_delay_response_once", "s3_put_drop_stage":
		minRetries = 1
	case "s3_get_delay_response_twice", "s3_put_drop_repeat":
		minHits, minRetries = 2, 1
	case "s3_put_drop_distinct":
		minHits, minRetries = 2, 2
	}
	until := time.Now().Add(40 * time.Second)
	for {
		r, err := c.call(ctx, "status")
		if err != nil {
			return err
		}
		if !c.owns(r.execution) || r.ID != c.id || r.Status != "active" || r.Observed != "active" || len(r.Tasks) != 1 {
			return fmt.Errorf("missing owned active S3 task")
		}
		j.ProxyHits = r.Tasks[0].State.Hits
		j.ProxyRetries = r.Tasks[0].State.Retries
		if j.ProxyHits >= minHits && j.ProxyRetries >= minRetries {
			return nil
		}
		if !j.Plan.staged() || time.Now().After(until) {
			return fmt.Errorf("insufficient proxy evidence: hits %d/%d retries %d/%d", j.ProxyHits, minHits, j.ProxyRetries, minRetries)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func (j *journal) s3Scenario(s *fault.Scenario, c *client, w *workload) {
	const size = 16 << 20
	scene := j.Plan.Scene
	get := strings.HasPrefix(scene, "s3_get_")
	partial := scene == "s3_put_internal_error_after_first"
	overwrite := scene == "s3_put_internal_error"
	baseline := s.Precheck
	s.Precheck = func(ctx context.Context) error {
		if err := baseline(ctx); err != nil {
			return err
		}
		// Never read the target on the second mount until the proxy is armed.
		if get || overwrite {
			return w.writeProbe(ctx, size)
		}
		return nil
	}
	s.Workload = func(ctx context.Context) error {
		switch {
		case partial:
			if err := expectedIO(w.writeProbe(ctx, 80<<20)); err != nil {
				return err
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
			return noPartial(ctx, w.reader)
		case overwrite:
			if err := expectedIO(w.overwriteProbe(ctx)); err != nil {
				return err
			}
			return w.verify(ctx, "probe", "probe", size)
		case !get:
			return w.writeProbe(ctx, size)
		}
		start := time.Now()
		err := w.verify(ctx, "probe", "probe", size)
		elapsed := time.Since(start)
		if err != nil && !errors.Is(err, syscall.EIO) {
			// Failed workloads skip Active. Capture hit counts while the rule still exists.
			probe, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			return errors.Join(err, j.confirmProxy(probe, c))
		}
		if elapsed > 45*time.Second {
			return fmt.Errorf("GET exceeded 45s")
		}
		switch scene {
		case "s3_get_stall", "s3_get_internal_error", "s3_get_service_unavailable":
			return expectedIO(err)
		case "s3_get_delay_response_once", "s3_get_delay_response_twice":
			return err
		default:
			if errors.Is(err, syscall.EIO) {
				return nil
			}
			return err
		}
	}
	active := s.Active
	s.Active = func(ctx context.Context) error {
		if j.afterWorkload {
			return j.confirmProxy(ctx, c)
		}
		return active(ctx)
	}
	s.Verify = func(ctx context.Context) error {
		if err := w.verify(ctx, "baseline", "baseline", baselineSize); err != nil {
			return err
		}
		if partial {
			return errors.Join(noPartial(ctx, w.writer), noPartial(ctx, w.reader))
		}
		if err := w.verify(ctx, "probe", "probe", size); err != nil {
			return err
		}
		if get {
			if err := w.restartReader(ctx); err != nil {
				return err
			}
			if err := w.verify(ctx, "probe", "probe", size); err != nil {
				return err
			}
		}
		return w.publish(ctx, "recovered", activeSize)
	}
}

func (j *journal) needsGETDiagnostics() bool {
	if !j.Plan.s3Integrity() || !strings.HasPrefix(j.Plan.Scene, "s3_get_corrupt_") ||
		j.ProxyHits < 1 || len(j.Events) == 0 || len(j.Reads) == 0 {
		return false
	}
	last := j.Events[len(j.Events)-1]
	r := j.Reads[len(j.Reads)-1]
	return last.Phase == fault.Recover && last.Action == "result" && last.Error == "" &&
		r.Name == "probe" && r.ExpectedSize == 16<<20 && r.Size == r.ExpectedSize && r.SHA256 != r.ExpectedSHA256
}

func (j *journal) diagnoseGET(ctx context.Context, verify func(context.Context, string, string, int) error, restart func(context.Context) error) error {
	check := func(label string) error {
		before := len(j.Reads)
		err := verify(ctx, "probe", "probe", 16<<20)
		if len(j.Reads) > before {
			j.Reads[before].Name = label
		}
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		return nil
	}
	same := check("probe-after-recovery")
	if ctx.Err() != nil {
		return errors.Join(same, ctx.Err())
	}
	if err := restart(ctx); err != nil {
		return errors.Join(same, fmt.Errorf("restart diagnostic reader: %w", err))
	}
	return errors.Join(same, check("probe-after-restart"))
}
