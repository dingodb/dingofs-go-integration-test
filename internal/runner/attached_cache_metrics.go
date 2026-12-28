package runner

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

type attachedCacheMetrics struct {
	Endpoint string              `json:"endpoint"`
	Role     string              `json:"role,omitempty"`
	Snapshot *cachepath.Snapshot `json:"snapshot,omitempty"`
	Flags    map[string]string   `json:"runtime_flags,omitempty"`
	Vars     string              `json:"vars,omitempty"`
	Error    string              `json:"error,omitempty"`
}

var cacheMetricsHTTP = &http.Client{
	Timeout:       5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func readCacheMetrics(ctx context.Context, endpoint, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+endpoint+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/plain")
	// BRPC selects the plain-text vars response from the User-Agent.
	req.Header.Set("User-Agent", "curl/8.0")
	response, err := cacheMetricsHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", response.StatusCode)
	}
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if len(raw) > limit {
		return nil, fmt.Errorf("response exceeds 1 MiB")
	}
	return raw, err
}

func clientMetricsEndpoint(host string, port int) string {
	if _, address, found := strings.Cut(host, "@"); found {
		host = address
	}
	if host == "" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(port))
}

func probeAttachedCacheMetrics(ctx context.Context, g environment.GroupSpec, identities map[string]executor.Identity) ([]attachedCacheMetrics, error) {
	roles := map[string]bool{}
	for _, id := range g.Cases {
		if c, ok := g.LookupCase(id); ok && c.Execution.AttachedMetricsRole != "" {
			roles[c.Execution.AttachedMetricsRole] = true
		}
	}
	var evidence []attachedCacheMetrics
	var problem error
	for _, c := range g.Clients {
		if !roles[c.Role] || c.CacheMetricsPort == 0 {
			continue
		}
		endpoint := clientMetricsEndpoint(c.Host, c.CacheMetricsPort)
		item := attachedCacheMetrics{Endpoint: endpoint, Role: c.Role}
		snapshot, err := probeClientCacheMetrics(ctx, endpoint, c.Mount, identities[c.Role])
		if err == nil {
			item.Snapshot = &snapshot
			var flags []byte
			flags, err = readCacheMetrics(ctx, endpoint, "/flags")
			if err != nil {
				err = fmt.Errorf("client runtime cache flags: %w", err)
			} else {
				item.Flags, err = remoteOnlyCacheFlags(flags)
			}
		}
		if err != nil {
			item.Error = err.Error()
			problem = errors.Join(problem, fmt.Errorf("%s cache.observe (%s): %w", c.Role, endpoint, err))
		}
		evidence = append(evidence, item)
	}
	if len(evidence) == 0 {
		return nil, problem
	}
	for _, endpoint := range g.CacheMetricsServers {
		item := attachedCacheMetrics{Endpoint: endpoint}
		raw, err := readCacheMetrics(ctx, endpoint, "/vars/*disk_cache*")
		if err != nil {
			item.Error = err.Error()
		} else if len(strings.TrimSpace(string(raw))) == 0 {
			item.Error = "disk cache metrics missing"
		} else {
			item.Vars = string(raw)
		}
		evidence = append(evidence, item)
	}
	return evidence, problem
}

func probeClientCacheMetrics(ctx context.Context, endpoint, mount string, identity executor.Identity) (cachepath.Snapshot, error) {
	if _, err := clientStatPage(ctx, endpoint, mount, identity); err != nil {
		return cachepath.Snapshot{}, err
	}
	raw, err := readCacheMetrics(ctx, endpoint, "/vars")
	if err != nil {
		return cachepath.Snapshot{}, fmt.Errorf("client metrics: %w", err)
	}
	epoch := fmt.Sprintf("%s/%d/%s/%s", identity.HostID, identity.MountID, identity.Source, identity.Root)
	return cachepath.Parse(raw, epoch)
}

// remoteOnlyCacheFlags reads only the five effective BRPC flags used by the
// remote-only case contract and excludes unrelated flags from the evidence.
func remoteOnlyCacheFlags(raw []byte) (map[string]string, error) {
	required := []struct{ name, value string }{
		{"cache_store", "none"},
		{"enable_cache", "false"},
		{"enable_stage", "true"},
		{"fill_group_cache", "true"},
		{"cache_group", ""},
	}
	var names []string
	for _, f := range required {
		names = append(names, f.name)
	}
	flags, err := readRuntimeFlags(raw, names...)
	if err != nil {
		return flags, err
	}
	for _, flag := range required {
		value, ok := flags[flag.name]
		if !ok {
			return flags, fmt.Errorf("runtime cache flag %s missing", flag.name)
		}
		if flag.name == "cache_group" && value == "" {
			return flags, fmt.Errorf("runtime cache_group is empty")
		}
		if flag.value != "" && value != flag.value {
			return flags, fmt.Errorf("remote-only reader requires %s=%s; observed %s=%s", flag.name, flag.value, flag.name, value)
		}
	}
	return flags, nil
}

func clientStatPage(ctx context.Context, endpoint, mount string, identity executor.Identity) (string, error) {
	filesystem, ok := strings.CutPrefix(identity.Source, "DingoFS:")
	if !ok || filesystem == "" {
		return "", fmt.Errorf("cannot identify DingoFS mount from %q", identity.Source)
	}
	raw, err := readCacheMetrics(ctx, endpoint, "/ClientStatService")
	if err != nil {
		return "", fmt.Errorf("client identity: %w", err)
	}
	page := html.UnescapeString(string(raw))
	if !strings.Contains(page, ">mountpoint: "+mount+"<br>") {
		return "", fmt.Errorf("ClientStatService does not identify mount %q", mount)
	}
	if !strings.Contains(page, ">name: "+filesystem+"<br>") {
		return "", fmt.Errorf("ClientStatService does not identify filesystem %q", filesystem)
	}
	return page, nil
}

// Never return unrelated flags (some builds include storage credentials).
func readRuntimeFlags(raw []byte, names ...string) (map[string]string, error) {
	flags := make(map[string]string, len(names))
	for _, line := range strings.Split(string(raw), "\n") {
		name, fields, ok := strings.Cut(line, "|")
		name = strings.TrimSuffix(strings.TrimSpace(name), " (R)")
		if !ok || !slices.Contains(names, name) {
			continue
		}
		if _, duplicate := flags[name]; duplicate {
			return flags, fmt.Errorf("runtime cache flag %s appears more than once", name)
		}
		value, _, delimited := strings.Cut(fields, "|")
		if !delimited && strings.TrimSpace(value) == "" {
			return flags, fmt.Errorf("runtime cache flag %s truncated", name)
		}
		value, _, _ = strings.Cut(strings.TrimSpace(value), "(default:")
		flags[name] = strings.TrimSpace(value)
	}
	return flags, nil
}
