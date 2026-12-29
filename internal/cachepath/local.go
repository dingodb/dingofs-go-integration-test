package cachepath

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const localCacheKey = "dingofs_disk_cache_group_cache_total_bytes"

type LocalCounters struct {
	LoadBytes   uint64 `json:"load_bytes"`
	CacheBytes  uint64 `json:"cache_bytes"`
	RemoteBytes uint64 `json:"remote_bytes"`
}
type LocalSnapshot struct {
	Meter      ReadMeter     `json:"read_meter"`
	Epoch      string        `json:"epoch"`
	Version    string        `json:"version"`
	CapturedAt time.Time     `json:"captured_at"`
	Counters   LocalCounters `json:"counters"`
}
type LocalEvidence struct {
	Status      Status        `json:"status"`
	Reason      string        `json:"reason"`
	QuietBefore LocalSnapshot `json:"quiet_before"`
	QuietAfter  LocalSnapshot `json:"quiet_after"`
	Before      LocalSnapshot `json:"before"`
	After       LocalSnapshot `json:"after"`
	LoadBytes   uint64        `json:"load_bytes"`
	CacheBytes  uint64        `json:"cache_bytes"`
	RemoteBytes uint64        `json:"remote_bytes"`
}

func ParseLocal(raw []byte, epoch string) (LocalSnapshot, error) {
	if epoch == "" || len(raw) > 1<<20 {
		return LocalSnapshot{}, fmt.Errorf("local cache stats require an epoch and at most 1 MiB")
	}
	keys := []string{"dingo_version", localBytesKey, localCacheKey, remoteBytesKey}
	values := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		for _, wanted := range keys {
			if key == wanted {
				if _, found := values[key]; found {
					return LocalSnapshot{}, fmt.Errorf("duplicate local cache metric %s", key)
				}
				values[key] = strings.TrimSpace(value)
			}
		}
	}
	version := strings.Trim(values["dingo_version"], `"`)
	if len(values) != len(keys) || version == "" {
		return LocalSnapshot{}, fmt.Errorf("required local cache metric or version missing")
	}
	parse := func(key string) (uint64, error) {
		n, e := strconv.ParseUint(values[key], 10, 64)
		if e != nil {
			return 0, fmt.Errorf("invalid local cache metric %s: %w", key, e)
		}
		return n, nil
	}
	var s LocalSnapshot
	s.Meter = readMeter(raw)
	s.Epoch, s.Version, s.CapturedAt = epoch, version, time.Now().UTC()
	var err error
	if s.Counters.LoadBytes, err = parse(localBytesKey); err != nil {
		return LocalSnapshot{}, err
	}
	if s.Counters.CacheBytes, err = parse(localCacheKey); err != nil {
		return LocalSnapshot{}, err
	}
	if s.Counters.RemoteBytes, err = parse(remoteBytesKey); err != nil {
		return LocalSnapshot{}, err
	}
	return s, nil
}

func EvaluateLocal(qb, qa, b, a LocalSnapshot, first bool, expectedBytes int) LocalEvidence {
	e := LocalEvidence{Status: Inconclusive, QuietBefore: qb, QuietAfter: qa, Before: b, After: a}
	if qb.Epoch == "" || qb.Version == "" {
		e.Reason = "missing local cache metric identity"
		return e
	}
	for _, s := range []LocalSnapshot{qa, b, a} {
		if s.Epoch != qb.Epoch || s.Version != qb.Version {
			e.Reason = "local cache metric identity changed"
			return e
		}
	}
	less := func(x, y LocalCounters) bool {
		return y.LoadBytes < x.LoadBytes || y.CacheBytes < x.CacheBytes || y.RemoteBytes < x.RemoteBytes
	}
	if less(qb.Counters, qa.Counters) || less(b.Counters, a.Counters) {
		e.Reason = "local cache counter reset"
		return e
	}
	if qa.Counters != qb.Counters || b.Counters != qa.Counters {
		e.Reason = "background cache traffic before measured read"
		return e
	}
	e.LoadBytes = a.Counters.LoadBytes - b.Counters.LoadBytes
	e.CacheBytes = a.Counters.CacheBytes - b.Counters.CacheBytes
	e.RemoteBytes = a.Counters.RemoteBytes - b.Counters.RemoteBytes
	if e.RemoteBytes > 0 {
		e.Status = Fail
		e.Reason = "measured read used remote cache"
		return e
	}
	if first && e.CacheBytes == 0 {
		e.Status = Fail
		e.Reason = "first read did not populate local cache"
		return e
	}
	if !first && e.LoadBytes == 0 {
		e.Status = Fail
		e.Reason = "measured read did not load local cache"
		return e
	}
	measured := e.LoadBytes
	if first {
		measured = e.CacheBytes
	}
	if expectedBytes <= 0 || measured != uint64(expectedBytes) {
		e.Reason = fmt.Sprintf("unattributable local read: measured %d bytes for %d-byte payload", measured, expectedBytes)
		return e
	}
	e.Status = Pass
	e.Reason = "measured read followed local cache path"
	return e
}

// EvaluateLocalRead checks a direct read that should load an already staged
// local block. It applies to both reads in writeback mode.
func EvaluateLocalRead(qb, qa, before, after LocalSnapshot, expectedBytes int) LocalEvidence {
	return EvaluateLocal(qb, qa, before, after, false, expectedBytes)
}
