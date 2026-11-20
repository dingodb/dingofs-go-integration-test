package cachepath

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

const stageBytesKey = "dingofs_disk_cache_group_stage_total_bytes"

type LocalWriteSnapshot struct {
	Version          string `json:"version"`
	StageBytes       uint64 `json:"stage_bytes"`
	CacheBytes       uint64 `json:"cache_bytes"`
	RemoteCacheBytes uint64 `json:"remote_cache_bytes"`
	RemotePutBytes   uint64 `json:"remote_put_bytes"`
}

type LocalWriteEvidence struct {
	Status           Status             `json:"status"`
	Reason           string             `json:"reason"`
	Before           LocalWriteSnapshot `json:"before"`
	After            LocalWriteSnapshot `json:"after"`
	StageBytes       uint64             `json:"stage_bytes"`
	CacheBytes       uint64             `json:"cache_bytes"`
	RemoteCacheBytes uint64             `json:"remote_cache_bytes"`
	RemotePutBytes   uint64             `json:"remote_put_bytes"`
}

// ParseLocalWrite requires all counters needed for the writeback path.
func ParseLocalWrite(raw []byte) (LocalWriteSnapshot, error) {
	const remoteCacheKey = "dingofs_remote_cache_cluster_cache_total_bytes"
	const remotePutKey = "dingofs_remote_cache_cluster_put_total_bytes"
	if len(raw) > 1<<20 {
		return LocalWriteSnapshot{}, fmt.Errorf("cache stats exceed 1 MiB")
	}
	wanted := map[string]bool{"dingo_version": true, stageBytesKey: true, localCacheKey: true, remoteCacheKey: true, remotePutKey: true}
	values := map[string]string{}
	scan := bufio.NewScanner(bytes.NewReader(raw))
	scan.Buffer(make([]byte, 4096), 1<<20)
	for scan.Scan() {
		key, value, ok := strings.Cut(scan.Text(), ":")
		key = strings.TrimSpace(key)
		if !ok || !wanted[key] {
			continue
		}
		if _, exists := values[key]; exists {
			return LocalWriteSnapshot{}, fmt.Errorf("duplicate cache metric %s", key)
		}
		values[key] = strings.TrimSpace(value)
	}
	if err := scan.Err(); err != nil {
		return LocalWriteSnapshot{}, err
	}
	version := strings.Trim(values["dingo_version"], `"`)
	if version == "" || len(values) != len(wanted) {
		return LocalWriteSnapshot{}, fmt.Errorf("required local write metric or version missing")
	}
	parse := func(key string) (uint64, error) {
		n, e := strconv.ParseUint(values[key], 10, 64)
		if e != nil {
			return 0, fmt.Errorf("invalid cache metric %s: %w", key, e)
		}
		return n, nil
	}
	var s LocalWriteSnapshot
	s.Version = version
	var err error
	if s.StageBytes, err = parse(stageBytesKey); err != nil {
		return LocalWriteSnapshot{}, err
	}
	if s.CacheBytes, err = parse(localCacheKey); err != nil {
		return LocalWriteSnapshot{}, err
	}
	if s.RemoteCacheBytes, err = parse(remoteCacheKey); err != nil {
		return LocalWriteSnapshot{}, err
	}
	if s.RemotePutBytes, err = parse(remotePutKey); err != nil {
		return LocalWriteSnapshot{}, err
	}
	return s, nil
}

func EvaluateLocalWrite(before, after LocalWriteSnapshot) LocalWriteEvidence {
	e := LocalWriteEvidence{Status: Inconclusive, Before: before, After: after}
	if before.Version == "" || before.Version != after.Version {
		e.Reason = "local write metric identity changed"
		return e
	}
	if after.StageBytes < before.StageBytes || after.CacheBytes < before.CacheBytes || after.RemoteCacheBytes < before.RemoteCacheBytes || after.RemotePutBytes < before.RemotePutBytes {
		e.Reason = "local write counter reset"
		return e
	}
	e.StageBytes = after.StageBytes - before.StageBytes
	e.CacheBytes = after.CacheBytes - before.CacheBytes
	e.RemoteCacheBytes = after.RemoteCacheBytes - before.RemoteCacheBytes
	e.RemotePutBytes = after.RemotePutBytes - before.RemotePutBytes
	if e.RemoteCacheBytes > 0 || e.RemotePutBytes > 0 {
		e.Status = Fail
		e.Reason = "write filled remote cache group"
		return e
	}
	if e.StageBytes == 0 {
		e.Status = Fail
		e.Reason = "write did not stage local bytes"
		return e
	}
	e.Status = Pass
	e.Reason = "write staged local bytes without remote fill"
	return e
}

// EvaluateNoLocalWrite checks the CTO write path of a local-stage profile:
// no local stage or cache data, and no remote cache group fill.
func EvaluateNoLocalWrite(before, after LocalWriteSnapshot) LocalWriteEvidence {
	e := LocalWriteEvidence{Status: Inconclusive, Before: before, After: after}
	if before.Version == "" || before.Version != after.Version {
		e.Reason = "write metric identity changed"
		return e
	}
	if after.StageBytes < before.StageBytes || after.CacheBytes < before.CacheBytes || after.RemoteCacheBytes < before.RemoteCacheBytes || after.RemotePutBytes < before.RemotePutBytes {
		e.Reason = "write counter reset"
		return e
	}
	e.StageBytes = after.StageBytes - before.StageBytes
	e.CacheBytes = after.CacheBytes - before.CacheBytes
	e.RemoteCacheBytes = after.RemoteCacheBytes - before.RemoteCacheBytes
	e.RemotePutBytes = after.RemotePutBytes - before.RemotePutBytes
	if e.StageBytes > 0 || e.CacheBytes > 0 || e.RemoteCacheBytes > 0 || e.RemotePutBytes > 0 {
		e.Status = Fail
		e.Reason = "write used local or remote cache"
		return e
	}
	e.Status = Pass
	e.Reason = "write bypassed local and remote cache"
	return e
}

// EvaluateRemoteStageWrite checks writeback placement for cache_store=none.
// Remote cache bytes may rise as the cache service promotes staged data.
func EvaluateRemoteStageWrite(before, after LocalWriteSnapshot) LocalWriteEvidence {
	e := LocalWriteEvidence{Status: Inconclusive, Before: before, After: after}
	if before.Version == "" || before.Version != after.Version {
		e.Reason = "remote stage write metric identity changed"
		return e
	}
	if after.StageBytes < before.StageBytes || after.CacheBytes < before.CacheBytes || after.RemoteCacheBytes < before.RemoteCacheBytes || after.RemotePutBytes < before.RemotePutBytes {
		e.Reason = "remote stage write counter reset"
		return e
	}
	e.StageBytes = after.StageBytes - before.StageBytes
	e.CacheBytes = after.CacheBytes - before.CacheBytes
	e.RemoteCacheBytes = after.RemoteCacheBytes - before.RemoteCacheBytes
	e.RemotePutBytes = after.RemotePutBytes - before.RemotePutBytes
	if e.StageBytes != 0 || e.CacheBytes != 0 || e.RemotePutBytes == 0 {
		e.Status = Fail
		e.Reason = "write did not use remote stage exclusively"
		return e
	}
	e.Status = Pass
	e.Reason = "write used remote stage without local stage or cache"
	return e
}

// EvaluateRemoteFillWrite checks CTO writes that fill the remote group.
func EvaluateRemoteFillWrite(before, after LocalWriteSnapshot) LocalWriteEvidence {
	e := LocalWriteEvidence{Status: Inconclusive, Before: before, After: after}
	if before.Version == "" || before.Version != after.Version {
		e.Reason = "write metric identity changed"
		return e
	}
	if after.StageBytes < before.StageBytes || after.CacheBytes < before.CacheBytes || after.RemoteCacheBytes < before.RemoteCacheBytes || after.RemotePutBytes < before.RemotePutBytes {
		e.Reason = "write counter reset"
		return e
	}
	e.StageBytes = after.StageBytes - before.StageBytes
	e.CacheBytes = after.CacheBytes - before.CacheBytes
	e.RemoteCacheBytes = after.RemoteCacheBytes - before.RemoteCacheBytes
	e.RemotePutBytes = after.RemotePutBytes - before.RemotePutBytes
	if e.StageBytes != 0 || e.CacheBytes != 0 {
		e.Status = Fail
		e.Reason = "CTO write used local stage or cache"
		return e
	}
	if e.RemoteCacheBytes == 0 {
		e.Status = Fail
		e.Reason = "CTO write did not fill remote cache group"
		return e
	}
	if e.RemotePutBytes != 0 {
		e.Status = Fail
		e.Reason = "CTO write unexpectedly used remote stage"
		return e
	}
	e.Status = Pass
	e.Reason = "CTO write filled remote cache group without local cache or stage"
	return e
}
