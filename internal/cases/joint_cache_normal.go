package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"fmt"
	"time"
)

func jointSnapshot(ctx context.Context, c *CaseContext) (cachepath.JointSnapshot, error) {
	raw, op, err := c.Cache.CacheStats(ctx)
	if err != nil || op.Errno != 0 {
		return cachepath.JointSnapshot{}, &InconclusiveError{Reason: fmt.Sprintf("cache metrics unavailable: %v errno=%d", err, op.Errno)}
	}
	id := c.Cache.Identity()
	s, err := cachepath.ParseJointSnapshot(raw, fmt.Sprintf("%s/%d/%s/%s", id.HostID, id.MountID, id.Source, id.Root))
	if err != nil {
		return s, &InconclusiveError{Reason: err.Error()}
	}
	return s, nil
}

func jointNormalRegistration(scenario string, mode cachepath.JointMode) Registration {
	caps := []string{"cache.observe", "cache.member.observe", "cache.member.control"}
	if scenario == "remount_persistence" || scenario == "writeback_flush" {
		caps = append(caps, "client.remount")
	}
	r := withCacheMembers(singleRegistration(func(ctx context.Context, c *CaseContext) error { return runJointNormal(ctx, c, scenario, mode) }, caps...), "member1")
	r.Execution.JointMode = mode
	return r
}
func jointPause(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func jointQuiet(ctx context.Context, c *CaseContext) (cachepath.JointSnapshot, error) {
	a, err := jointSnapshot(ctx, c)
	if err != nil {
		return a, err
	}
	d := c.CacheQuietPeriod
	if d <= 0 {
		d = time.Second
	}
	if err = jointPause(ctx, d); err != nil {
		return a, err
	}
	b, err := jointSnapshot(ctx, c)
	if err != nil {
		return b, err
	}
	if a.Read.Epoch != b.Read.Epoch || a.Read.Version != b.Read.Version || a.Read.Counters != b.Read.Counters || a.Write != b.Write || a.Object != b.Object {
		return b, &InconclusiveError{Reason: "background traffic or identity change during joint quiet window"}
	}
	return b, nil
}
func jointRecord(c *CaseContext, mode cachepath.JointMode, phase cachepath.JointPhase, a, b cachepath.JointSnapshot) error {
	e := cachepath.EvaluateJointPhase(mode, phase, a, b)
	*c.JointPhases = append(*c.JointPhases, e)
	if e.Status == cachepath.Inconclusive {
		return &InconclusiveError{Reason: e.Reason}
	}
	if e.Status != cachepath.Pass {
		key := "read-path"
		if phase == cachepath.JointWrite {
			key = "write-path"
		}
		return c.Checks.Bool(key, true, false)
	}
	return nil
}

// Keep the write baseline fixed while asynchronous fill settles. Stability is
// an attribution guard, not a proof that every payload block is resident.
func waitJointFill(ctx context.Context, c *CaseContext, before, current cachepath.JointSnapshot) (cachepath.JointSnapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	quiet := c.CacheQuietPeriod
	if quiet <= 0 {
		quiet = time.Second
	}
	stableSince := time.Now()
	steady := false
	for {
		e := cachepath.EvaluateJointPhase(cachepath.JointFillCTO, cachepath.JointWrite, before, current)
		if e.Status == cachepath.Inconclusive {
			return current, &InconclusiveError{Reason: e.Reason}
		}
		if steady && current.Write.RemoteCacheBytes > before.Write.RemoteCacheBytes && time.Since(stableSince) >= quiet {
			return current, nil
		}
		pause := 100 * time.Millisecond
		if quiet < pause {
			pause = quiet
		}
		if err := jointPause(ctx, pause); err != nil {
			return current, &InconclusiveError{Reason: "remote fill did not converge before deadline"}
		}
		next, err := jointSnapshot(ctx, c)
		if err != nil {
			return next, err
		}
		steady = next.Read.Epoch == current.Read.Epoch && next.Read.Version == current.Read.Version && next.Read.Counters == current.Read.Counters && next.Write == current.Write && next.Object == current.Object
		if !steady {
			stableSince = time.Now()
		}
		current = next
	}
}
func jointUsage(ctx context.Context, c *CaseContext) (cachegroup.DiskUsageSnapshot, error) {
	u, ok := c.CacheControl.(cachegroup.UsageController)
	if !ok {
		return cachegroup.DiskUsageSnapshot{}, &InconclusiveError{Reason: "cache usage observation unavailable"}
	}
	s, err := u.DiskUsage(ctx, "member1")
	if err != nil {
		return s, &InconclusiveError{Reason: err.Error()}
	}
	*c.CacheUsage = append(*c.CacheUsage, s)
	return s, nil
}
func waitJointUsage(ctx context.Context, c *CaseContext, before cachegroup.DiskUsageSnapshot) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for {
		after, err := jointUsage(ctx, c)
		if err != nil {
			return err
		}
		if before.SessionID == "" || before.MemberID == "" || before.StartToken == "" || before.SessionID != after.SessionID || before.MemberID != after.MemberID || before.StartToken != after.StartToken || len(before.Bytes) == 0 || len(before.Bytes) != len(after.Bytes) {
			return &InconclusiveError{Reason: "cache usage identity changed or missing"}
		}
		grew := false
		for i, b := range before.Bytes {
			a, ok := after.Bytes[i]
			if !ok || a < b {
				return &InconclusiveError{Reason: "cache usage decreased or directory missing"}
			}
			grew = grew || a > b
		}
		if grew {
			return nil
		}
		if err = jointPause(ctx, 100*time.Millisecond); err != nil {
			return &InconclusiveError{Reason: "cache usage growth not observed before deadline"}
		}
	}
}

func runJointNormal(ctx context.Context, c *CaseContext, scenario string, mode cachepath.JointMode) error {
	if c == nil || c.Client == nil || c.Cache == nil || c.CacheControl == nil || c.Checks == nil || c.JointPhases == nil || c.CacheUsage == nil || c.CacheBindings == nil {
		return fmt.Errorf("joint client, controller and evidence required")
	}
	if err := cacheOnline(ctx, c, "initial-online", "member1"); err != nil {
		return err
	}
	bindings := *c.CacheBindings
	valid := len(bindings) > 0 && bindings[len(bindings)-1].RenderedGroup == c.CacheControl.Evidence().GroupName && bindings[len(bindings)-1].ExpectedGroup == bindings[len(bindings)-1].RenderedGroup && bindings[len(bindings)-1].RenderedGroup != ""
	if err := c.Checks.Bool("group-binding", true, valid); err != nil {
		return err
	}
	name := c.paramString("filename", "payload")
	size := c.paramSize("version_size", 65536)
	if scenario == "direct_read" {
		size = 1<<20 + 1
	}
	expected, err := check.Payload(c.Seed, name, 1, 0, size)
	if err != nil {
		return err
	}
	before, err := jointQuiet(ctx, c)
	if err != nil {
		return err
	}
	var usage cachegroup.DiskUsageSnapshot
	if mode == cachepath.JointFillCTO {
		usage, err = jointUsage(ctx, c)
		if err != nil {
			return err
		}
	}
	var finishFlush func() error
	if scenario == "writeback_flush" {
		finishFlush = beginJointFlush(ctx, c, uint64(len(expected)))
	}
	op, err := c.Client.WriteFile(ctx, name, expected)
	if err = operation("joint write", op, err); err != nil {
		return err
	}
	if err = c.Checks.Length("write-complete", int64(len(expected)), op.Bytes); err != nil {
		return err
	}
	after, err := jointSnapshot(ctx, c)
	if err != nil {
		return err
	}
	// Remote fill is asynchronous. Keep the original write baseline throughout.
	if mode == cachepath.JointFillCTO {
		after, err = waitJointFill(ctx, c, before, after)
		if err != nil {
			return err
		}
	}
	if err = jointRecord(c, mode, cachepath.JointWrite, before, after); err != nil {
		return err
	}
	if mode == cachepath.JointFillCTO {
		if err = waitJointUsage(ctx, c, usage); err != nil {
			return err
		}
	}
	if err = c.Checks.Bool("write-path", true, true); err != nil {
		return err
	}
	expectedDigest, actualDigest := sha256.New(), sha256.New()
	var verifiedBytes int64
	read := func(hit bool) error {
		a, e := jointQuiet(ctx, c)
		if e != nil {
			return e
		}
		actual, r, e := c.Cache.ReadFileDirect(ctx, name)
		if e == nil && directUnsupported(r) {
			return &InconclusiveError{Reason: "direct read unsupported"}
		}
		if e = operation("joint direct read", r, e); e != nil {
			return e
		}
		if r.Bytes != int64(len(actual)) {
			return c.Checks.Bool("read-content", true, false)
		}
		if !bytes.Equal(expected, actual) {
			return c.Checks.Content("read-content", expected, actual)
		}
		expectedDigest.Write(expected)
		actualDigest.Write(actual)
		verifiedBytes += int64(len(actual))
		b, e := jointSnapshot(ctx, c)
		if e != nil {
			return e
		}
		phase := cachepath.JointRead
		if hit {
			phase = cachepath.JointHitRead
		}
		return jointRecord(c, mode, phase, a, b)
	}
	if err = read(mode == cachepath.JointFillCTO); err != nil {
		return err
	}
	switch scenario {
	case "overwrite_refresh", "delete_recreate":
		if scenario == "delete_recreate" {
			r, e := c.Client.Remove(ctx, name)
			if e = operation("delete old version", r, e); e != nil {
				return e
			}
			exists, r, e := c.Client.Exists(ctx, name)
			if e = operation("old version absent", r, e); e != nil {
				return e
			}
			if exists {
				return c.Checks.Bool("read-content", true, false)
			}
			size /= 2
		}
		expected, err = check.Payload(c.Seed, name, 2, 0, size)
		if err != nil {
			return err
		}
		r, e := c.Client.WriteFile(ctx, name, expected)
		if e = operation("write new version", r, e); e != nil {
			return e
		}
		if r.Bytes != int64(len(expected)) {
			return c.Checks.Bool("read-content", true, false)
		}
	case "truncate_refresh":
		mutation, ok := c.Client.(MutationClient)
		if !ok {
			return fmt.Errorf("truncate interface unavailable")
		}
		expected = expected[:len(expected)/2]
		r, e := mutation.Truncate(ctx, name, int64(len(expected)))
		if e = operation("truncate", r, e); e != nil {
			return e
		}
	case "rename_visibility":
		metadata, ok := c.Client.(MetadataClient)
		if !ok {
			return fmt.Errorf("rename interface unavailable")
		}
		next := name + "-renamed"
		r, e := metadata.Rename(ctx, name, next)
		if e = operation("rename", r, e); e != nil {
			return e
		}
		exists, r, e := c.Client.Exists(ctx, name)
		if e = operation("old path absent", r, e); e != nil {
			return e
		}
		if exists {
			return c.Checks.Bool("read-content", true, false)
		}
		name = next
	case "remount_persistence", "writeback_flush":
		// Establish payload-only upload evidence before the remount marker
		// and replacement mount's health probe can add backend write bytes.
		if finishFlush != nil {
			if err = finishFlush(); err != nil {
				return err
			}
			finishFlush = nil
		}
		if c.SingleRemount == nil {
			return fmt.Errorf("single remount unavailable")
		}
		c.Client, c.Cache, err = c.SingleRemount(ctx, name, expected)
		if err != nil {
			return err
		}
	}
	if err = read(false); err != nil {
		return err
	}
	if scenario == "repeated_hit" {
		for i := 0; i < 3; i++ {
			if err = read(true); err != nil {
				return err
			}
		}
	}
	if scenario == "overwrite_refresh" || scenario == "truncate_refresh" || scenario == "rename_visibility" || scenario == "delete_recreate" {
		if err = read(true); err != nil {
			return err
		}
	}
	if err = c.Checks.Digest("read-content", fmt.Sprintf("%x", expectedDigest.Sum(nil)), fmt.Sprintf("%x", actualDigest.Sum(nil)), verifiedBytes, verifiedBytes); err != nil {
		return err
	}
	if err = c.Checks.Bool("read-path", true, true); err != nil {
		return err
	}
	var flushErr error
	if finishFlush != nil {
		flushErr = finishFlush()
	}
	r, err := c.Client.Remove(ctx, name)
	if err = operation("joint remove", r, err); err != nil {
		return err
	}
	exists, r, err := c.Client.Exists(ctx, name)
	if err = operation("joint removed", r, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("deleted", false, exists); err != nil {
		return err
	}
	return flushErr
}
