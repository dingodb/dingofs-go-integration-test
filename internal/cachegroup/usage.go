package cachegroup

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

type DiskUsageSnapshot struct {
	Endpoint, GroupName, Raw string
	SessionID                string
	MemberID                 string
	StartToken               string
	CapturedAt               time.Time
	Bytes                    map[int]uint64
}
type UsageController interface {
	Controller
	DiskUsage(context.Context, string) (DiskUsageSnapshot, error)
}

func parseDiskUsage(raw []byte, count int) (map[int]uint64, error) {
	if count < 1 || count > 8 || len(raw) > 65536 {
		return nil, fmt.Errorf("invalid usage response size or directory count")
	}
	values := map[int]uint64{}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		for i := 0; i < count; i++ {
			if strings.TrimSpace(key) != fmt.Sprintf("dingofs_disk_cache_%d_used_bytes", i) {
				continue
			}
			if _, exists := values[i]; exists {
				return nil, fmt.Errorf("duplicate disk usage index %d", i)
			}
			n, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
			if err != nil {
				return nil, err
			}
			values[i] = n
		}
	}
	if len(values) != count {
		return nil, fmt.Errorf("missing disk usage indexes")
	}
	return values, nil
}

func readDiskUsage(ctx context.Context, r NodeResource) (DiskUsageSnapshot, error) {
	var s DiskUsageSnapshot
	host := r.Node.ListenIP
	if host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, strconv.Itoa(r.Node.ListenPort))+"/vars/*disk_cache*", nil)
	if err != nil {
		return s, err
	}
	req.Header.Set("User-Agent", "curl/8.0")
	req.Header.Set("Accept", "text/plain")
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("usage redirect refused") }}
	resp, err := client.Do(req)
	if err != nil {
		return s, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return s, fmt.Errorf("usage status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil {
		return s, err
	}
	count := len(r.DiskLayout.Directories)
	if count == 0 {
		count = 1
	}
	values, err := parseDiskUsage(raw, count)
	if err != nil {
		return s, err
	}
	return DiskUsageSnapshot{Endpoint: net.JoinHostPort(host, strconv.Itoa(r.Node.ListenPort)), GroupName: r.GroupName, Raw: string(raw), SessionID: r.SessionID, MemberID: r.MemberID, StartToken: r.StartToken, CapturedAt: time.Now().UTC(), Bytes: values}, nil
}

func (s *Session) DiskUsage(ctx context.Context, role string) (DiskUsageSnapshot, error) {
	r, err := s.diskObservation(ctx, role, "disk_usage", "")
	if err != nil {
		return DiskUsageSnapshot{}, err
	}
	if r.DiskUsage == nil {
		return DiskUsageSnapshot{}, fmt.Errorf("disk usage observation missing")
	}
	return *r.DiskUsage, nil
}
