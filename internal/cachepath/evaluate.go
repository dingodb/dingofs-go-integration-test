package cachepath

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Status string

const (
	Pass         Status = "PASS"
	Fail         Status = "FAIL"
	Inconclusive Status = "INCONCLUSIVE"
)

const (
	remoteBytesKey = "dingofs_remote_cache_cluster_range_total_bytes"
	hitsKey        = "dingofs_remote_cache_hit_count"
	missesKey      = "dingofs_remote_cache_miss_count"
	localBytesKey  = "dingofs_disk_cache_group_load_total_bytes"
)

type Counters struct {
	RemoteBytes uint64 `json:"remote_bytes"`
	Hits        uint64 `json:"hits"`
	Misses      uint64 `json:"misses"`
	LocalBytes  uint64 `json:"local_bytes"`
}

type Snapshot struct {
	Meter      ReadMeter `json:"read_meter"`
	Epoch      string    `json:"epoch"`
	Version    string    `json:"version"`
	CapturedAt time.Time `json:"captured_at"`
	Counters   Counters  `json:"counters"`
}

type Evidence struct {
	Status      Status   `json:"status"`
	Reason      string   `json:"reason"`
	QuietBefore Snapshot `json:"quiet_before"`
	QuietAfter  Snapshot `json:"quiet_after"`
	Before      Snapshot `json:"before"`
	After       Snapshot `json:"after"`
	RemoteBytes uint64   `json:"remote_bytes"`
	Hits        uint64   `json:"hits"`
	Misses      uint64   `json:"misses"`
	LocalBytes  uint64   `json:"local_bytes"`
	HitRate     float64  `json:"hit_rate_percent"`
}

// Parse requires every counter used in a path assertion. Unknown bvars are
// ignored; a missing value is never treated as zero.
func Parse(raw []byte, epoch string) (Snapshot, error) {
	if epoch == "" || len(raw) > 1<<20 {
		return Snapshot{}, fmt.Errorf("cache stats require an epoch and at most 1 MiB")
	}
	values := make(map[string]string, 5)
	wanted := map[string]bool{"dingo_version": true, remoteBytesKey: true, hitsKey: true, missesKey: true, localBytesKey: true}
	scan := bufio.NewScanner(bytes.NewReader(raw))
	scan.Buffer(make([]byte, 4096), 1<<20)
	for scan.Scan() {
		key, value, ok := strings.Cut(scan.Text(), ":")
		key = strings.TrimSpace(key)
		if !ok || !wanted[key] {
			continue
		}
		if _, exists := values[key]; exists {
			return Snapshot{}, fmt.Errorf("duplicate cache metric %s", key)
		}
		values[key] = strings.TrimSpace(value)
	}
	if err := scan.Err(); err != nil {
		return Snapshot{}, err
	}
	version := strings.Trim(values["dingo_version"], `"`)
	if version == "" || len(values) != len(wanted) {
		return Snapshot{}, fmt.Errorf("required cache metric or version missing")
	}
	parse := func(key string) (uint64, error) {
		value, err := strconv.ParseUint(values[key], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid cache metric %s: %w", key, err)
		}
		return value, nil
	}
	var s Snapshot
	s.Meter = readMeter(raw)
	s.Epoch, s.Version, s.CapturedAt = epoch, version, time.Now().UTC()
	var err error
	if s.Counters.RemoteBytes, err = parse(remoteBytesKey); err != nil {
		return Snapshot{}, err
	}
	if s.Counters.Hits, err = parse(hitsKey); err != nil {
		return Snapshot{}, err
	}
	if s.Counters.Misses, err = parse(missesKey); err != nil {
		return Snapshot{}, err
	}
	if s.Counters.LocalBytes, err = parse(localBytesKey); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

func delta(before, after Counters) (Counters, bool) {
	if after.RemoteBytes < before.RemoteBytes || after.Hits < before.Hits || after.Misses < before.Misses || after.LocalBytes < before.LocalBytes {
		return Counters{}, false
	}
	return Counters{
		RemoteBytes: after.RemoteBytes - before.RemoteBytes,
		Hits:        after.Hits - before.Hits,
		Misses:      after.Misses - before.Misses,
		LocalBytes:  after.LocalBytes - before.LocalBytes,
	}, true
}

// Evaluate checks a complete direct read. The range counter sums successful
// remote Get lengths, so extra traffic is as ambiguous as a partial hit.
func Evaluate(quietBefore, quietAfter, before, after Snapshot, expectedBytes int) Evidence {
	e := Evidence{Status: Inconclusive, QuietBefore: quietBefore, QuietAfter: quietAfter, Before: before, After: after}
	if quietBefore.Epoch == "" || quietBefore.Version == "" {
		e.Reason = "missing cache metric identity"
		return e
	}
	for _, s := range []Snapshot{quietAfter, before, after} {
		if s.Epoch != quietBefore.Epoch || s.Version != quietBefore.Version {
			e.Reason = "cache metric identity changed"
			return e
		}
	}
	quiet, ok := delta(quietBefore.Counters, quietAfter.Counters)
	if !ok {
		e.Reason = "cache counter reset during quiet window"
		return e
	}
	if quiet != (Counters{}) || quietAfter.Counters != before.Counters {
		e.Reason = "background cache traffic before measured read"
		return e
	}
	measured, ok := delta(before.Counters, after.Counters)
	if !ok {
		e.Reason = "cache counter reset during measured read"
		return e
	}
	e.RemoteBytes, e.Hits, e.Misses, e.LocalBytes = measured.RemoteBytes, measured.Hits, measured.Misses, measured.LocalBytes
	if measured.Hits > 0 || measured.Misses > 0 {
		e.HitRate = 100 * float64(measured.Hits) / (float64(measured.Hits) + float64(measured.Misses))
	}
	if measured.LocalBytes > 0 || measured.Misses > 0 {
		e.Status = Fail
		e.Reason = "measured read used local cache or missed remote cache"
	} else if measured.RemoteBytes == 0 || measured.Hits == 0 {
		e.Reason = "no attributable remote cache read"
	} else if expectedBytes <= 0 || measured.RemoteBytes != uint64(expectedBytes) {
		e.Reason = fmt.Sprintf("unattributable remote read: measured %d bytes for %d-byte payload", measured.RemoteBytes, expectedBytes)
	} else {
		e.Status = Pass
		e.Reason = "measured read served by remote cache"
	}
	return e
}
