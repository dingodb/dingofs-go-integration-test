package cachepath

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

type WriteFillCounters struct {
	Version    string
	CacheBytes uint64
	PutBytes   uint64
}

// ParseWriteFillCounters reads the client counters for writes to the remote
// cache group. Missing metrics cannot be interpreted as zero.
func ParseWriteFillCounters(raw []byte) (WriteFillCounters, error) {
	const cacheKey = "dingofs_remote_cache_cluster_cache_total_bytes"
	const putKey = "dingofs_remote_cache_cluster_put_total_bytes"
	if len(raw) > 1<<20 {
		return WriteFillCounters{}, fmt.Errorf("cache stats exceed 1 MiB")
	}
	wanted := map[string]bool{"dingo_version": true, cacheKey: true, putKey: true}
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
			return WriteFillCounters{}, fmt.Errorf("duplicate cache metric %s", key)
		}
		values[key] = strings.TrimSpace(value)
	}
	if err := scan.Err(); err != nil {
		return WriteFillCounters{}, err
	}
	version := strings.Trim(values["dingo_version"], `"`)
	if len(values) != len(wanted) || version == "" {
		return WriteFillCounters{}, fmt.Errorf("required write fill metric or version missing")
	}
	cache, err := strconv.ParseUint(values[cacheKey], 10, 64)
	if err != nil {
		return WriteFillCounters{}, fmt.Errorf("invalid %s: %w", cacheKey, err)
	}
	put, err := strconv.ParseUint(values[putKey], 10, 64)
	if err != nil {
		return WriteFillCounters{}, fmt.Errorf("invalid %s: %w", putKey, err)
	}
	return WriteFillCounters{Version: version, CacheBytes: cache, PutBytes: put}, nil
}
