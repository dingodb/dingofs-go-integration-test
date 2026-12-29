package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/steptrace"
	"fmt"
	"strings"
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
	if scenario == "remount_persistence" || mode == cachepath.JointWriteback {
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
	if a.Read.Epoch != b.Read.Epoch || a.Read.Version != b.Read.Version || a.Write.Version != b.Write.Version || a.Object.Version != b.Object.Version {
		return b, &InconclusiveError{Reason: "client identity or version changed during joint quiet window"}
	}
	if a.Read.Counters != b.Read.Counters || a.Write != b.Write || a.Object != b.Object {
		return b, &InconclusiveError{Reason: "background traffic during joint quiet window: " + jointCounterChanges(a, b)}
	}
	return b, nil
}

func jointCounterChanges(a, b cachepath.JointSnapshot) string {
	var changed []string
	record := func(name string, before, after uint64) {
		if before != after {
			changed = append(changed, fmt.Sprintf("%s=%d->%d", name, before, after))
		}
	}
	record("remote_bytes", a.Read.Counters.RemoteBytes, b.Read.Counters.RemoteBytes)
	record("hits", a.Read.Counters.Hits, b.Read.Counters.Hits)
	record("misses", a.Read.Counters.Misses, b.Read.Counters.Misses)
	record("local_bytes", a.Read.Counters.LocalBytes, b.Read.Counters.LocalBytes)
	record("stage_bytes", a.Write.StageBytes, b.Write.StageBytes)
	record("cache_bytes", a.Write.CacheBytes, b.Write.CacheBytes)
	record("remote_cache_bytes", a.Write.RemoteCacheBytes, b.Write.RemoteCacheBytes)
	record("remote_put_bytes", a.Write.RemotePutBytes, b.Write.RemotePutBytes)
	record("object_get_bytes", a.Object.GetBytes, b.Object.GetBytes)
	record("object_put_bytes", a.Object.PutBytes, b.Object.PutBytes)
	return strings.Join(changed, ", ")
}

func jointRecord(ctx context.Context, c *CaseContext, checkID, path string, mode cachepath.JointMode, phase cachepath.JointPhase, a, b cachepath.JointSnapshot, payloadBytes uint64) error {
	e := cachepath.EvaluateJointPhase(mode, phase, a, b)
	if payloadBytes > 0 && e.Status == cachepath.Pass {
		switch phase {
		case cachepath.JointLocalFillRead, cachepath.JointLocalRefreshRead:
			if b.Read.Meter.VFSBytes-a.Read.Meter.VFSBytes != payloadBytes {
				e.Status, e.Reason = cachepath.Inconclusive, "VFS read bytes differ from payload"
			}
		case cachepath.JointOriginRead:
			if e.ObjectDelta.GetBytes < payloadBytes {
				e.Status, e.Reason = cachepath.Fail, "object read shorter than payload"
			}
		case cachepath.JointWrite:
			if mode == cachepath.JointLocalWriteback && e.WriteDelta.StageBytes < payloadBytes {
				e.Status, e.Reason = cachepath.Fail, "local staging shorter than payload"
			}
			if mode == cachepath.JointWriteback && (e.WriteDelta.RemotePutBytes < payloadBytes || e.ObjectDelta.PutBytes != 0 || e.WriteDelta.RemoteCacheBytes != 0) {
				e.Status, e.Reason = cachepath.Fail, "remote staging does not exclusively cover payload"
			}
		case cachepath.JointLayeredRead, cachepath.JointLayeredPatchRead, cachepath.JointPatchedRead, cachepath.JointLocalRead, cachepath.JointRead, cachepath.JointHitRead:
			if e.ReadDelta.LocalBytes > payloadBytes || e.ReadDelta.RemoteBytes != payloadBytes-e.ReadDelta.LocalBytes {
				e.Status, e.Reason = cachepath.Fail, "measured read bytes differ from payload"
			}
		}
	}
	e.StepID, e.CheckID, e.Path, e.PayloadBytes = steptrace.StepID(ctx), checkID, path, payloadBytes
	*c.JointPhases = append(*c.JointPhases, e)
	if e.Status == cachepath.Inconclusive {
		return &InconclusiveError{Reason: e.Reason}
	}
	if e.Status != cachepath.Pass {
		return c.Checks.Bool(checkID, true, false)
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

// Counter silence at the client cannot rule out work from an earlier
// writer on the member. Bracket the same quiet window with member samples.
func stableUsage(a, b cachegroup.DiskUsageSnapshot) error {
	if !b.QuietSince(a) {
		return &InconclusiveError{Reason: "cache usage changed during quiet window"}
	}
	return nil
}
func waitJointUsage(ctx context.Context, c *CaseContext, before cachegroup.DiskUsageSnapshot, threshold uint64) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for {
		after, err := jointUsage(ctx, c)
		if err != nil {
			return err
		}
		growth, err := after.GrowthSince(before)
		if err != nil {
			return &InconclusiveError{Reason: err.Error()}
		}
		if growth > threshold {
			return nil
		}
		if err = jointPause(ctx, 100*time.Millisecond); err != nil {
			return &InconclusiveError{Reason: "cache usage growth not observed before deadline"}
		}
	}
}

func runJointNormal(ctx context.Context, c *CaseContext, scenario string, mode cachepath.JointMode) error {
	return jointNormalPhases(ctx, c, scenario, mode, func(string) (context.Context, error) { return ctx, nil })
}
func jointNormalWorkflow(c *CaseContext, scenario string, mode cachepath.JointMode) workflowRun {
	return workflowPhases(c, func(ctx context.Context, begin func(string) (context.Context, error)) error {
		return jointNormalPhases(ctx, c, scenario, mode, begin)
	})
}
func jointNormalPhases(ctx context.Context, c *CaseContext, scenario string, mode cachepath.JointMode, begin func(string) (context.Context, error)) error {
	var err error
	if ctx, err = begin("验证成员与缓存组绑定"); err != nil {
		return err
	}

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
	if ctx, err = begin("写入并验证缓存路径"); err != nil {
		return err
	}
	name := c.paramString("filename", "payload")
	measuredFill := scenario == "fill_write_read" || scenario == "expire_refill"
	defaultSize := 65536
	var threshold uint64
	if measuredFill {
		defaultSize = 16 << 20
		threshold = cachegroup.RemoteFillThreshold
	}
	size := c.paramSize("version_size", defaultSize)
	if scenario == "direct_read" {
		size = 1<<20 + 1
	}
	expected, err := check.Payload(c.Seed, name, 1, 0, size)
	if err != nil {
		return err
	}
	var initial cachegroup.DiskUsageSnapshot
	if mode == cachepath.JointFillCTO {
		initial, err = jointUsage(ctx, c)
		if err != nil {
			return err
		}
	}
	before, err := jointQuiet(ctx, c)
	if err != nil {
		return err
	}
	var usage cachegroup.DiskUsageSnapshot
	if mode == cachepath.JointFillCTO {
		usage, err = jointUsage(ctx, c)
		if err == nil {
			err = stableUsage(initial, usage)
			if err == nil && scenario == "expire_refill" && !usage.Empty() {
				return &InconclusiveError{Reason: "remote expiry requires a fresh empty member"}
			}
		}
		if err != nil {
			return err
		}
	}
	var finishFlush func(context.Context) error
	if mode == cachepath.JointWriteback {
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
	var diagnosticBytes uint64
	switch scenario {
	case "expire_refill", "fill_write_read", "node_read", "capacity_cycle", "writeback_pending_restart", "writeback_flushed_restart":
		diagnosticBytes = uint64(len(expected))
	}
	if err = jointRecord(ctx, c, "write-path", name, mode, cachepath.JointWrite, before, after, diagnosticBytes); err != nil {
		return err
	}
	if mode == cachepath.JointFillCTO {
		if err = waitJointUsage(ctx, c, usage, threshold); err != nil {
			return err
		}
	}
	if err = c.Checks.Bool("write-path", true, true); err != nil {
		return err
	}
	read := func(ctx context.Context, key string, hit bool) error {
		a, e := jointQuiet(ctx, c)
		if e != nil {
			return e
		}
		if e = checkDirectPayload(ctx, c, name, expected, key+"-content"); e != nil {
			return e
		}
		b, e := jointSnapshot(ctx, c)
		if e != nil {
			return e
		}
		phase := cachepath.JointRead
		if hit {
			phase = cachepath.JointHitRead
		}
		if e := jointRecord(ctx, c, key+"-path", name, mode, phase, a, b, uint64(len(expected))); e != nil {
			return e
		}
		return c.Checks.Bool(key+"-path", true, true)
	}
	if measuredFill {
		return measuredRemoteFill(c, begin, read, uint64(len(expected)), scenario == "expire_refill")
	}
	switch scenario {
	case "node_read", "capacity_cycle":
		if err = measureNodeReads(c, begin, read, uint64(len(expected))); err != nil {
			return err
		}
		if scenario == "capacity_cycle" {
			if err = capacityCycle(c, begin, name, expected); err != nil {
				return err
			}
		}
		cleanup, e := begin("删除缓存用例文件")
		if e != nil {
			return e
		}
		return remove(cleanup, c)
	case "writeback_pending_restart", "writeback_flushed_restart":
		if err = writebackRestart(c, begin, scenario == "writeback_pending_restart", finishFlush); err != nil {
			return err
		}
		if ctx, err = begin("重新挂载缓存客户端"); err != nil {
			return err
		}
		if err = jointRemount(ctx, c, name, expected); err != nil {
			return err
		}
	}
	if ctx, err = begin("直接读取初始载荷"); err != nil {
		return err
	}
	if err = read(ctx, "initial-read", mode == cachepath.JointFillCTO); err != nil {
		return err
	}
	switch scenario {
	case "overwrite_refresh", "delete_recreate":
		op, key := "覆盖写入第二版", "overwrite-complete"
		if scenario == "delete_recreate" {
			if ctx, err = begin("删除旧文件并确认路径消失"); err != nil {
				return err
			}
			r, e := c.Client.Remove(ctx, name)
			if e = operation("delete old version", r, e); e != nil {
				return e
			}
			exists, r, e := c.Client.Exists(ctx, name)
			if e = operation("old version absent", r, e); e != nil {
				return e
			}
			if err = c.Checks.Bool("old-absent", false, exists); err != nil {
				return err
			}
			size /= 2
			op, key = "在原路径写入较短的新版本", "recreate-complete"
		}
		if ctx, err = begin(op); err != nil {
			return err
		}
		expected, err = check.Payload(c.Seed, name, 2, 0, size)
		if err != nil {
			return err
		}
		r, e := c.Client.WriteFile(ctx, name, expected)
		if e = operation("write new version", r, e); e != nil {
			return e
		}
		if err = c.Checks.Length(key, int64(len(expected)), r.Bytes); err != nil {
			return err
		}
	case "truncate_refresh":
		if ctx, err = begin("将文件截短至原长度的一半"); err != nil {
			return err
		}
		mutation, ok := c.Client.(MutationClient)
		if !ok {
			return fmt.Errorf("truncate interface unavailable")
		}
		expected = expected[:len(expected)/2]
		r, e := mutation.Truncate(ctx, name, int64(len(expected)))
		if e = operation("truncate", r, e); e != nil {
			return e
		}
		if err = c.Checks.Errno("truncate-complete", 0, r.Errno); err != nil {
			return err
		}
	case "rename_visibility":
		if ctx, err = begin("改名并确认旧路径消失"); err != nil {
			return err
		}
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
		if err = c.Checks.Bool("old-absent", false, exists); err != nil {
			return err
		}
		name = next
	case "remount_persistence", "writeback_flush":
		// Establish payload-only upload evidence before the remount marker
		// and replacement mount's health probe can add backend write bytes.
		if finishFlush != nil {
			if ctx, err = begin("等待缓存节点完成后端上传"); err != nil {
				return err
			}
			if err = finishFlush(ctx); err != nil {
				return err
			}
		}
		if ctx, err = begin("重新挂载缓存客户端"); err != nil {
			return err
		}
		if err = jointRemount(ctx, c, name, expected); err != nil {
			return err
		}
	}
	if ctx, err = begin("再次直接读取并核验缓存路径"); err != nil {
		return err
	}
	if err = read(ctx, "read", false); err != nil {
		return err
	}
	for round := 1; round <= jointHitRounds(scenario); round++ {
		op, key := jointHitRound(round)
		if ctx, err = begin(op); err != nil {
			return err
		}
		if err = read(ctx, key, true); err != nil {
			return err
		}
	}
	if ctx, err = begin("删除缓存用例文件"); err != nil {
		return err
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
	return nil
}

func checkDirectPayload(ctx context.Context, c *CaseContext, name string, expected []byte, key string) error {
	actual, r, e := c.Cache.ReadFileDirect(ctx, name)
	if e == nil && directUnsupported(r) {
		return &InconclusiveError{Reason: "direct read unsupported"}
	}
	if e = operation("joint direct read", r, e); e != nil {
		return e
	}
	if r.Bytes != int64(len(actual)) {
		return c.Checks.Length(key, int64(len(actual)), r.Bytes)
	}
	if err := c.Checks.Content(key, expected, actual); err != nil {
		return err
	}
	return nil
}

func jointRemount(ctx context.Context, c *CaseContext, name string, expected []byte) error {
	var err error
	if c.SingleRemount == nil {
		return fmt.Errorf("single remount unavailable")
	}
	c.Client, c.Cache, err = c.SingleRemount(ctx, name, expected)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("remounted", true, c.Client != nil && c.Cache != nil); err != nil {
		return err
	}
	return nil
}
