package cachegroup

import (
	"context"
	"fmt"
	"io"
	"maps"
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
	return *r.DiskUsage, nil
}

func validateUsageOwner(r NodeResource, u DiskUsageSnapshot) error {
	host := r.Node.ListenIP
	if host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	if u.SessionID == "" || u.SessionID != r.SessionID || u.MemberID == "" || u.MemberID != r.MemberID ||
		u.StartToken == "" || u.StartToken != r.StartToken || u.GroupName == "" || u.GroupName != r.GroupName ||
		u.Endpoint != net.JoinHostPort(host, strconv.Itoa(r.Node.ListenPort)) || u.CapturedAt.IsZero() ||
		len(u.Bytes) != max(1, len(r.DiskLayout.Directories)) {
		return fmt.Errorf("disk usage does not match leased member")
	}
	for i := 0; i < len(u.Bytes); i++ {
		if _, ok := u.Bytes[i]; !ok {
			return fmt.Errorf("missing usage index %d", i)
		}
	}
	return nil
}

// Follows rejects stale, missing or foreign samples before comparing values.
func (b DiskUsageSnapshot) Follows(a DiskUsageSnapshot) bool {
	return a.SessionID != "" && a.MemberID != "" && a.StartToken != "" && a.GroupName != "" && a.Endpoint != "" &&
		a.SessionID == b.SessionID && a.MemberID == b.MemberID && a.StartToken == b.StartToken &&
		a.GroupName == b.GroupName && a.Endpoint == b.Endpoint && len(a.Bytes) > 0 && len(a.Bytes) == len(b.Bytes) &&
		!a.CapturedAt.IsZero() && b.CapturedAt.After(a.CapturedAt)
}

func (b DiskUsageSnapshot) QuietSince(a DiskUsageSnapshot) bool {
	return b.Follows(a) && maps.Equal(a.Bytes, b.Bytes)
}

func (s DiskUsageSnapshot) Empty() bool {
	for _, n := range s.Bytes {
		if n != 0 {
			return false
		}
	}
	return len(s.Bytes) > 0
}

// GrowthSince measures the sum only if every directory can be attributed to
// the same member and no unrelated eviction offsets the fill.
func (b DiskUsageSnapshot) GrowthSince(a DiskUsageSnapshot) (uint64, error) {
	if !b.Follows(a) {
		return 0, fmt.Errorf("cache usage identity changed or missing")
	}
	var growth uint64
	for i, start := range a.Bytes {
		end, ok := b.Bytes[i]
		if !ok || end < start {
			return 0, fmt.Errorf("cache usage decreased or directory missing")
		}
		if end-start > ^uint64(0)-growth {
			return 0, fmt.Errorf("usage overflow")
		}
		growth += end - start
	}
	return growth, nil
}
