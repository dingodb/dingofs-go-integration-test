package metrics

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// MetricsEvidence preserves raw observations, including unsuccessful requests.
// Shared member counters are not attributable exclusively to this case.
type MetricsEvidence struct {
	RunID, SessionID, CaseID, InstanceID, Phase string
	Kind, Role, HostID, StartToken, CacheDir    string
	PID                                         int
	MountID                                     uint64
	GroupName, MemberID, Endpoint               string
	CapturedAt                                  time.Time
	StageBlocks                                 *uint64 `json:",omitempty"`
	StageError                                  string  `json:",omitempty"`
	Raw                                         string
	Error                                       string `json:",omitempty"`
}

func CollectDiskMetrics(ctx context.Context, e MetricsEvidence) MetricsEvidence {
	e.CapturedAt = time.Now().UTC()
	host, port, err := net.SplitHostPort(e.Endpoint)
	if err != nil || host == "" || port == "" || strings.ContainsAny(host, "/?#@") {
		e.Error = "invalid metrics endpoint"
		return e
	}
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(bounded, http.MethodGet, "http://"+e.Endpoint+"/vars/*disk_cache*", nil)
	if err != nil {
		e.Error = err.Error()
		return e
	}
	req.Header.Set("User-Agent", "curl/8.0")
	req.Header.Set("Accept", "text/plain")
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("metrics redirect refused") }}
	resp, err := client.Do(req)
	if err != nil {
		e.Error = err.Error()
		return e
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	e.Raw = string(raw)
	if err != nil {
		e.Error = err.Error()
	} else if resp.StatusCode != http.StatusOK {
		e.Error = fmt.Sprintf("metrics HTTP status %d", resp.StatusCode)
	} else if len(raw) > 65536 {
		e.Error = "metrics response exceeds limit"
	} else if strings.Contains(strings.ToLower(e.Raw), "<html") || !strings.Contains(e.Raw, "dingofs_disk_cache_") {
		e.Error = "no plain-text disk cache metrics"
	}
	if e.Error == "" {
		n, err := ParseStageBlocks(raw)
		if err != nil {
			e.StageError = err.Error()
		} else {
			e.StageBlocks = &n
		}
	}
	return e
}

func ParseStageBlocks(raw []byte) (uint64, error) {
	const prefix, suffix = "dingofs_disk_cache_", "_stage_blocks"
	var total uint64
	seen := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, suffix) {
			continue
		}
		index := strings.TrimSuffix(strings.TrimPrefix(key, prefix), suffix)
		if _, err := strconv.ParseUint(index, 10, 32); err != nil || seen[key] {
			return 0, fmt.Errorf("invalid or duplicate stage metric %q", key)
		}
		seen[key] = true
		count, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
		if err != nil || total > ^uint64(0)-count {
			return 0, fmt.Errorf("invalid stage count for %q", key)
		}
		total += count
	}
	if len(seen) == 0 {
		return 0, fmt.Errorf("disk cache stage metric missing")
	}
	return total, nil
}
