package cachegroup

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Node metrics are sampled in the owned node process, independently of FUSE.
type NodeReadController interface {
	NodeReadSnapshot(context.Context, string) (NodeReadSnapshot, error)
}
type NodeReadCounters struct{ Hits, Misses, GetBytes, GetRequests, Errors uint64 }
type DiskReadCounters struct{ Hits, Misses uint64 }
type NodeReadSnapshot struct {
	SessionID, MemberID, StartToken, Version string
	CapturedAt                               time.Time
	NodeReadCounters
	Disks []DiskReadCounters `json:"disks,omitempty"`
}
type NodeReadEvidence struct {
	Phase, Status, Reason string
	Quiet, Before, After  NodeReadSnapshot
	Delta                 NodeReadCounters
}

func (s *Session) NodeReadSnapshot(ctx context.Context, role string) (NodeReadSnapshot, error) {
	r, err := s.diskObservation(ctx, role, "node_read_snapshot", "")
	if err != nil {
		return NodeReadSnapshot{}, err
	}
	if r.NodeRead == nil {
		return NodeReadSnapshot{}, fmt.Errorf("node read metrics unavailable")
	}
	return *r.NodeRead, nil
}

func readNodeSnapshot(ctx context.Context, r NodeResource, version string) (NodeReadSnapshot, error) {
	patterns := []string{"dingofs_cache_hit_count", "dingofs_cache_miss_count", "*block_read_block*"}
	count := 0
	if blockCacheRevision.MatchString(version) {
		// A node without an explicit disk layout uses one default directory.
		count = max(1, len(r.DiskLayout.Directories))
		patterns = []string{"dingofs_disk_cache_*_cache_hits", "dingofs_disk_cache_*_cache_misses", "*block_read_block*"}
	}
	raw, err := readNodeMetrics(ctx, r, patterns)
	if err != nil {
		return NodeReadSnapshot{}, err
	}
	s, err := parseNodeRead(raw, count)
	if err != nil {
		return NodeReadSnapshot{}, err
	}
	s.SessionID, s.MemberID, s.StartToken = r.SessionID, r.MemberID, r.StartToken
	s.Version, s.CapturedAt = strings.TrimSpace(version), time.Now().UTC()
	return s, nil
}

func parseNodeRead(raw []byte, count int) (NodeReadSnapshot, error) {
	var c NodeReadSnapshot
	if count < 0 || count > 8 {
		return c, fmt.Errorf("invalid cache disk count %d", count)
	}
	keys := map[string]*uint64{
		"dingofs_block_read_block_bps_total_count": &c.GetBytes,
		"dingofs_block_read_block_qps_total_count": &c.GetRequests,
		"dingofs_block_read_block_eps_total_count": &c.Errors,
	}
	if count == 0 {
		keys["dingofs_cache_hit_count"], keys["dingofs_cache_miss_count"] = &c.Hits, &c.Misses
	} else {
		c.Disks = make([]DiskReadCounters, count)
		for i := range c.Disks {
			keys[fmt.Sprintf("dingofs_disk_cache_%d_cache_hits", i)] = &c.Disks[i].Hits
			keys[fmt.Sprintf("dingofs_disk_cache_%d_cache_misses", i)] = &c.Disks[i].Misses
		}
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, ":")
		key = strings.TrimSpace(key)
		if count > 0 && strings.HasPrefix(key, "dingofs_disk_cache_") && (strings.HasSuffix(key, "_cache_hits") || strings.HasSuffix(key, "_cache_misses")) && keys[key] == nil {
			return c, fmt.Errorf("unexpected disk metric %s", key)
		}
		if !ok || keys[key] == nil {
			continue
		}
		n, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
		if err != nil || seen[key] {
			return c, fmt.Errorf("invalid or duplicate node metric %s", key)
		}
		seen[key] = true
		*keys[key] = n
	}
	if len(seen) != len(keys) {
		return c, fmt.Errorf("required cache node hit, miss or backend read metric missing")
	}
	for _, d := range c.Disks {
		if d.Hits > math.MaxUint64-c.Hits || d.Misses > math.MaxUint64-c.Misses {
			return c, fmt.Errorf("cache node read counter overflow")
		}
		c.Hits += d.Hits
		c.Misses += d.Misses
	}
	return c, nil
}

func EvaluateNodeRead(phase string, q, a, b NodeReadSnapshot, size uint64) NodeReadEvidence {
	e := NodeReadEvidence{Phase: phase, Status: "INCONCLUSIVE", Reason: "node identity, quiet window or counters invalid", Quiet: q, Before: a, After: b}
	if size == 0 || a.SessionID == "" || a.MemberID == "" || a.StartToken == "" || a.Version == "" || q.NodeReadCounters != a.NodeReadCounters {
		return e
	}
	for _, s := range []NodeReadSnapshot{q, b} {
		if s.SessionID != a.SessionID || s.MemberID != a.MemberID || s.StartToken != a.StartToken || s.Version != a.Version {
			return e
		}
	}
	if !slices.Equal(q.Disks, a.Disks) || len(a.Disks) != len(b.Disks) {
		return e
	}
	for i, disk := range a.Disks {
		if b.Disks[i].Hits < disk.Hits || b.Disks[i].Misses < disk.Misses {
			return e
		}
	}
	if b.Hits < a.Hits || b.Misses < a.Misses || b.GetBytes < a.GetBytes || b.GetRequests < a.GetRequests || b.Errors < a.Errors {
		return e
	}
	d := NodeReadCounters{Hits: b.Hits - a.Hits, Misses: b.Misses - a.Misses, GetBytes: b.GetBytes - a.GetBytes, GetRequests: b.GetRequests - a.GetRequests, Errors: b.Errors - a.Errors}
	e.Delta = d
	if phase != "cold" && phase != "warm" && phase != "refetch" {
		return e
	}
	e.Status, e.Reason = "FAIL", "unexpected node hit/miss or backend GET delta"
	// A multi-block refetch can reuse ranges filled earlier in this same
	// direct read. Require full origin coverage even if the disk reports hits.
	origin := d.Misses > 0 && d.GetBytes >= size && d.GetRequests > 0
	cold := origin && (phase == "refetch" || phase == "cold" && d.Hits == 0)
	warm := phase == "warm" && d.Hits > 0 && d.Misses == 0 && d.GetBytes == 0 && d.GetRequests == 0
	if d.Errors == 0 && (cold || warm) {
		e.Status, e.Reason = "PASS", "node counters match "+phase+" read"
	}
	return e
}
