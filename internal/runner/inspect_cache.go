package runner

import (
	"context"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"dingofs-test/internal/executor"
)

// AttachedCache describes a running client. Missing evidence is distinct from
// an empty cache_group. enable_cache controls local reads independently.
type AttachedCache struct {
	RemoteCache  string   `json:"remote_cache"`
	CacheGroup   string   `json:"cache_group,omitempty"`
	MDS          string   `json:"mds,omitempty"`
	MDSAddresses []string `json:"mds_addresses,omitempty"`
	CacheNote    string   `json:"cache_note,omitempty"`
}

var runtimeName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,254}$`)

func validMDSEndpoint(s string) bool {
	host, port, err := net.SplitHostPort(s)
	n, e := strconv.ParseUint(port, 10, 16)
	return err == nil && e == nil && n > 0 && (net.ParseIP(host) != nil || runtimeName.MatchString(host))
}

func inspectAttachedCache(ctx context.Context, host string, port int, mount string, id executor.Identity) AttachedCache {
	out := AttachedCache{RemoteCache: "unknown"}
	if port < 1 || port > 65535 {
		out.CacheNote = "cache_metrics_port not configured"
		return out
	}
	if _, addr, ok := strings.Cut(host, "@"); ok {
		host = addr
	}
	if host == "" {
		host = "127.0.0.1"
	}
	endpoint := net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(port))
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	page, err := clientStatPage(ctx, endpoint, mount, id)
	if err != nil {
		out.CacheNote = "client metrics unavailable or mount identity mismatch"
		return out
	}
	if _, tail, ok := strings.Cut(page, ">mds_addr: "); ok {
		addr, _, _ := strings.Cut(tail, "<")
		if validMDSEndpoint(addr) {
			out.MDS = addr
		}
	}
	raw, err := readCacheMetrics(ctx, endpoint, "/flags")
	if err != nil {
		out.CacheNote = "runtime flags unavailable"
		return out
	}
	flags, err := readRuntimeFlags(raw, "cache_group", "mds_addrs")
	if err != nil {
		out.CacheNote = "ambiguous runtime flags"
		return out
	}
	for _, v := range strings.Split(flags["mds_addrs"], ",") {
		addr := strings.TrimSpace(v)
		if validMDSEndpoint(addr) && !slices.Contains(out.MDSAddresses, addr) {
			out.MDSAddresses = append(out.MDSAddresses, addr)
		}
	}
	group, ok := flags["cache_group"]
	switch {
	case !ok:
		out.CacheNote = "cache_group flag missing"
	case group == "":
		out.RemoteCache = "disabled"
	case runtimeName.MatchString(group):
		out.RemoteCache = "enabled"
		out.CacheGroup = group
	default:
		out.CacheNote = "invalid cache_group flag"
	}
	return out
}
