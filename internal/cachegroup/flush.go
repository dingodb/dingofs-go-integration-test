package cachegroup

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type FlushSnapshot struct {
	UploadModel                              string
	QueueGaugesObserved                      bool
	ServerPort                               int
	SessionID, MemberID, StartToken, Version string
	CapturedAt                               time.Time
	SuccessBytes, SuccessRequests, Errors    uint64
	Async, Sync, Pending, Submitting         uint64
	StageBlocks                              map[int]uint64
}
type FlushEvidence struct {
	Status, Reason string
	ExpectedBytes  uint64
	FaultWindow    string         `json:"fault_window,omitempty"`
	BeforeRestart  *FlushSnapshot `json:"before_restart,omitempty"`
	Samples        []FlushSnapshot
}
type FlushController interface {
	Controller
	FlushSnapshot(context.Context, string) (FlushSnapshot, error)
}

// Only revisions whose callback and stage-release semantics were inspected.
var verifiedFlushRevision = regexp.MustCompile(`(^|[^a-zA-Z0-9])(f018b8dc2|fe4384a0b)($|[^a-zA-Z0-9])`)

// This blockcache revision exposes per-disk reads and reactor-stage uploads.
var blockCacheRevision = regexp.MustCompile(`(^|[^a-zA-Z0-9])1c98d6ee1($|[^a-zA-Z0-9])`)
var reactorPutMetric = regexp.MustCompile(`^rpc_server_([0-9]+)_dingofs_pb_blockcache_cache_service_put_count$`)

func parseFlush(raw []byte, count int) (FlushSnapshot, error) {
	s := FlushSnapshot{StageBlocks: map[int]uint64{}}
	if len(raw) > 262144 || count < 1 || count > 8 {
		return s, fmt.Errorf("invalid flush metrics size or disk count")
	}
	keys := map[string]*uint64{
		"dingofs_block_write_block_bps_total_count": &s.SuccessBytes,
		"dingofs_block_write_block_qps_total_count": &s.SuccessRequests,
		"dingofs_block_write_block_eps_total_count": &s.Errors,
		"block_put_async_num":                       &s.Async, "block_put_sync_num": &s.Sync,
		"dingofs_storage_pending_async_put": &s.Pending, "dingofs_storage_num_async_put": &s.Submitting,
	}
	values := make([]uint64, count)
	for i := range values {
		keys[fmt.Sprintf("dingofs_disk_cache_%d_stage_blocks", i)] = &values[i]
	}
	seen := map[string]bool{}
	reactor := false
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, ":")
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if match := reactorPutMetric.FindStringSubmatch(key); ok && match != nil {
			if reactor {
				return s, fmt.Errorf("ambiguous reactor cache metrics")
			}
			if _, err := strconv.ParseUint(value, 10, 64); err != nil {
				return s, fmt.Errorf("invalid reactor cache metric")
			}
			s.ServerPort, _ = strconv.Atoi(match[1])
			reactor = true
			continue
		}
		target, wanted := keys[key]
		if !ok || !wanted && key != "dingo_version" {
			continue
		}
		if seen[key] {
			return s, fmt.Errorf("duplicate flush metric %s", key)
		}
		seen[key] = true
		if key == "dingo_version" {
			s.Version = strings.Trim(value, "\"")
			continue
		}
		n, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return s, fmt.Errorf("invalid flush metric %s", key)
		}
		*target = n
	}
	s.UploadModel = "storage-client"
	s.QueueGaugesObserved = seen["dingofs_storage_pending_async_put"] && seen["dingofs_storage_num_async_put"]
	if reactor {
		s.UploadModel = "reactor-stage"
		// This engine retains every queued/retrying block in stage until its
		// successful backend Put. It does not export StorageClient gauges.
		if !seen["dingofs_storage_pending_async_put"] && !seen["dingofs_storage_num_async_put"] {
			delete(keys, "dingofs_storage_pending_async_put")
			delete(keys, "dingofs_storage_num_async_put")
		}
	}
	if len(seen) != len(keys)+1 || s.Version == "" {
		var missing []string
		for key := range keys {
			if !seen[key] {
				missing = append(missing, key)
			}
		}
		if s.Version == "" {
			missing = append(missing, "dingo_version")
		}
		sort.Strings(missing)
		return s, fmt.Errorf("required server upload-completion metric not available: %s", strings.Join(missing, ", "))
	}
	for i, n := range values {
		s.StageBlocks[i] = n
	}
	return s, nil
}
func (s FlushSnapshot) Drained() bool {
	if len(s.StageBlocks) == 0 || s.Async != 0 || s.Sync != 0 || s.Pending != 0 || s.Submitting != 0 {
		return false
	}
	for _, n := range s.StageBlocks {
		if n != 0 {
			return false
		}
	}
	return true
}
func EvaluateFlush(a, b FlushSnapshot, expected uint64) FlushEvidence {
	e := FlushEvidence{Status: "INCONCLUSIVE", Reason: "missing or changed server identity, busy baseline, or counter reset", ExpectedBytes: expected, Samples: []FlushSnapshot{a, b}}
	if !verifiedFlushRevision.MatchString(a.Version) && !(blockCacheRevision.MatchString(a.Version) && a.UploadModel == "reactor-stage") {
		e.Reason = "server revision has no verified upload metric semantics"
		return e
	}
	if (a.UploadModel != "storage-client" && a.UploadModel != "reactor-stage") || a.UploadModel != b.UploadModel || a.ServerPort != b.ServerPort || a.QueueGaugesObserved != b.QueueGaugesObserved || a.UploadModel == "storage-client" && !a.QueueGaugesObserved {
		return e
	}
	if expected == 0 || a.SessionID == "" || a.MemberID == "" || a.StartToken == "" || a.Version == "" || a.SessionID != b.SessionID || a.MemberID != b.MemberID || a.StartToken != b.StartToken || a.Version != b.Version || !a.Drained() || len(a.StageBlocks) != len(b.StageBlocks) || b.SuccessBytes < a.SuccessBytes || b.SuccessRequests < a.SuccessRequests || b.Errors < a.Errors {
		return e
	}
	for i := range a.StageBlocks {
		if _, ok := b.StageBlocks[i]; !ok {
			return e
		}
	}
	if b.Errors != a.Errors {
		e.Status, e.Reason = "FAIL", "server backend write error observed"
		return e
	}
	e.Status, e.Reason = "WAIT", "successful upload bytes or drained staging not yet observed"
	if b.SuccessBytes-a.SuccessBytes >= expected && b.SuccessRequests > a.SuccessRequests && b.Drained() {
		e.Status, e.Reason = "PASS", "server successful backend writes cover payload and staging/inflight work drained"
	}
	return e
}
func readFlush(ctx context.Context, r NodeResource, version string) (FlushSnapshot, error) {
	var s FlushSnapshot
	body, err := readNodeMetrics(ctx, r, []string{"*block_write_block*", "*put*", "*stage_blocks*"})
	if err != nil {
		return s, err
	}
	raw := append([]byte("dingo_version: "+strconv.Quote(strings.TrimSpace(version))+"\n"), body...)
	count := len(r.DiskLayout.Directories)
	if count == 0 {
		count = 1
	}
	s, err = parseFlush(raw, count)
	if err != nil {
		return s, err
	}
	if s.UploadModel == "reactor-stage" && s.ServerPort != r.Node.ListenPort {
		return s, fmt.Errorf("reactor metric port differs from owned endpoint")
	}
	s.SessionID, s.MemberID, s.StartToken = r.SessionID, r.MemberID, r.StartToken
	s.CapturedAt = time.Now().UTC()
	return s, nil
}
func (s *Session) FlushSnapshot(ctx context.Context, role string) (FlushSnapshot, error) {
	r, err := s.diskObservation(ctx, role, "flush_snapshot", "")
	if err != nil {
		return FlushSnapshot{}, err
	}
	if r.Flush == nil {
		return FlushSnapshot{}, fmt.Errorf("server upload-completion metric not available")
	}
	return *r.Flush, nil
}

func readNodeMetrics(ctx context.Context, r NodeResource, patterns []string) ([]byte, error) {
	host := r.Node.ListenIP
	if host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("metrics redirect refused") }}
	var raw []byte
	// Fixed bounded queries only; no caller-provided URL, path or pattern.
	for _, pattern := range patterns {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, strconv.Itoa(r.Node.ListenPort))+"/vars/"+pattern, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "curl/8.0")
		req.Header.Set("Accept", "text/plain")
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 65537))
		resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		if resp.StatusCode != 200 || len(body) > 65536 {
			return nil, fmt.Errorf("invalid bounded metrics response for %s: status=%d", pattern, resp.StatusCode)
		}
		raw = append(raw, body...)
		raw = append(raw, '\n')
	}
	return raw, nil
}
