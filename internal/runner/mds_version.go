package runner

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"dingofs-test/internal/report"
)

// Only query configured host:port pairs. Never accept URL credentials, paths,
// query parameters or redirects as targets or as report metadata.
var mdsHostLabel = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

func validMDSTarget(address string) bool {
	host, port, err := net.SplitHostPort(address)
	n, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || portErr != nil || n == 0 || len(host) > 253 || net.JoinHostPort(host, port) != address {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Zone() == "" && !ip.IsUnspecified() && !ip.IsMulticast()
	}
	if strings.Trim(host, "0123456789.") == "" {
		return false
	}
	for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		if !mdsHostLabel.MatchString(label) {
			return false
		}
	}
	return true
}

// MDS exposes the Git version as a string bvar on its regular brpc endpoint.
// Limit the accepted value to a single version, never a diagnostic response.
var mdsVersionValue = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./+-]{0,159}( \[(local|ci/cd)\])?$`)

func readMDSVersion(ctx context.Context, client *http.Client, address string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+"/vars/dingo_version", nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "curl/8.0")
	req.Header.Set("Accept", "text/plain")
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	const limit = 1024
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return ""
	}
	name, value, ok := strings.Cut(strings.TrimSpace(string(body)), ":")
	if !ok || strings.TrimSpace(name) != "dingo_version" {
		return ""
	}
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, `"`) {
		value, err = strconv.Unquote(value)
		if err != nil {
			return ""
		}
	}
	if !mdsVersionValue.MatchString(value) {
		return ""
	}
	return value
}

// The time budget is shared by all endpoints. Missing observations are
// evidence gaps, never a reason to block or fail a functional test.
func probeMDSVersions(ctx context.Context, endpoints []string) []report.VersionEvidence {
	var out []report.VersionEvidence
	for _, addr := range slices.Sorted(slices.Values(endpoints)) {
		if (len(out) == 0 || out[len(out)-1].Target != addr) && validMDSTarget(addr) {
			out = append(out, report.VersionEvidence{Component: "mds", Target: addr, Source: "MDS 指标未采集"})
		}
	}
	if len(out) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	client := &http.Client{
		Transport:     &http.Transport{DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 16384},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	var wg sync.WaitGroup
	workers := min(len(out), 4)
	for worker := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := worker; i < len(out) && ctx.Err() == nil; i += workers {
				if version := readMDSVersion(ctx, client, out[i].Target); version != "" {
					out[i].Version, out[i].Source = version, "MDS 指标"
				}
			}
		}()
	}
	wg.Wait()
	return out
}
