package cases

import (
	"context"
	"fmt"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/check"
)

// Every candidate has a measured warm read before the pressure sweep.
// Do not assume which item the replacement policy chooses.
func capacityCycle(c *CaseContext, begin workflowBegin, name string, initial []byte) error {
	ctx, e := begin("独占节点容量与填充压力")
	if e != nil {
		return e
	}
	metrics, ok := c.CacheControl.(interface {
		CacheVar(context.Context, string, string) (string, error)
	})
	if !ok {
		return &InconclusiveError{Reason: "capacity metric unavailable"}
	}
	value, e := metrics.CacheVar(ctx, "member1", "dingofs_disk_cache_0_capacity")
	if e != nil {
		return &InconclusiveError{Reason: e.Error()}
	}
	const limit = 2 << 20
	if e = c.Checks.Bool("capacity", true, value == "2097152"); e != nil {
		return fmt.Errorf("member capacity %s: %w", value, e)
	}
	base, e := jointUsage(ctx, c)
	if e != nil {
		return e
	}
	if len(base.Bytes) != 1 || base.Bytes[0] != uint64(len(initial)) {
		return &InconclusiveError{Reason: fmt.Sprintf("unexpected warm baseline %v", base.Bytes)}
	}
	observer := c.CacheControl.(cachegroup.NodeReadController)
	last := (*c.NodeReads)[len(*c.NodeReads)-1].After
	read := func(ctx context.Context, f transitionFile, expected string) (bool, error) {
		sample := func() (cachegroup.NodeReadSnapshot, error) { return observer.NodeReadSnapshot(ctx, "member1") }
		q, err := sample()
		if err != nil {
			return false, err
		}
		if !samePressureMember(last, q) {
			return false, &InconclusiveError{Reason: "node changed or concurrent cache reads"}
		}
		pause := c.CacheQuietPeriod
		if pause <= 0 {
			pause = time.Second
		}
		// Each pressure read is bracketed by member snapshots and the previous read is also checked for drift.
		if err = jointPause(ctx, min(pause, 200*time.Millisecond)); err != nil {
			return false, err
		}
		a, err := sample()
		if err != nil {
			return false, err
		}
		got, op, err := c.Cache.ReadFileDirect(ctx, f.name)
		if err = exactTransfer(f.name, op, err, len(f.want)); err != nil {
			return false, err
		}
		if err = transitionDiff(f.name, f.want, got); err != nil {
			return false, err
		}
		b, err := sample()
		if err != nil {
			return false, err
		}
		phase := expected
		if phase == "probe" {
			phase = "warm"
			if b.Misses > a.Misses {
				phase = "cold"
			}
		}
		evidence := cachegroup.EvaluateNodeRead(phase, q, a, b, uint64(len(f.want)))
		*c.NodeReads = append(*c.NodeReads, evidence)
		last = b
		if evidence.Status == "INCONCLUSIVE" {
			return false, &InconclusiveError{Reason: evidence.Reason}
		}
		if evidence.Status != "PASS" {
			return false, fmt.Errorf("%s %s: %s %+v", f.name, phase, evidence.Reason, evidence.Delta)
		}
		return phase == "cold", nil
	}
	files := []transitionFile{{name, initial}}
	for i := 1; i < 72; i++ {
		n := fmt.Sprintf("candidate-%d", i)
		data, err := check.Payload(c.Seed, n, uint64(i+1), 0, len(initial))
		if err != nil {
			return err
		}
		op, err := c.Client.WriteFile(ctx, n, data)
		if err = exactTransfer(n, op, err, len(data)); err != nil {
			return err
		}
		f := transitionFile{n, data}
		if _, err = read(ctx, f, "cold"); err != nil {
			return err
		}
		if _, err = read(ctx, f, "warm"); err != nil {
			return err
		}
		files = append(files, f)
	}
	if e = c.Checks.Bool("admitted", true, len(files)*len(initial) > limit); e != nil {
		return e
	}
	used, e := jointUsage(ctx, c)
	if e != nil {
		return e
	}
	if !used.Follows(base) {
		return &InconclusiveError{Reason: "usage owner changed"}
	}
	if e = c.Checks.Bool("bounded", true, used.Bytes[0] > 0 && used.Bytes[0] <= limit); e != nil {
		return fmt.Errorf("used bytes %v: %w", used.Bytes, e)
	}
	ctx, e = begin("淘汰后回源及再命中")
	if e != nil {
		return e
	}
	evicted := false
	for _, f := range files {
		if evicted, e = read(ctx, f, "probe"); e != nil {
			return e
		}
		if evicted {
			if _, e = read(ctx, f, "warm"); e != nil {
				return e
			}
			break
		}
	}
	if e = c.Checks.Bool("refetched", true, evicted); e != nil {
		return e
	}
	for _, f := range files[1:] {
		r, e := c.Client.Remove(ctx, f.name)
		if e = operation("remove "+f.name, r, e); e != nil {
			return e
		}
	}
	return nil
}

func samePressureMember(a, b cachegroup.NodeReadSnapshot) bool {
	return a.SessionID == b.SessionID && a.MemberID == b.MemberID && a.StartToken == b.StartToken && a.Version == b.Version && a.Hits == b.Hits && a.Misses == b.Misses && a.Errors == b.Errors && a.GetRequests <= b.GetRequests && a.GetBytes <= b.GetBytes
}
