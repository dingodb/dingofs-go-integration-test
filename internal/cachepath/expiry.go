package cachepath

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// BRPC appends the compiled default to non-default values in its text table.
var tableFlag = regexp.MustCompile(`^([0-9]+)(?: +\(default:[0-9]+\))?$`)
var valueAttribute = regexp.MustCompile(`(?i)\bvalue=["']([0-9]+)["']`)

// ExpireDiskCache is restricted to the local helper's loopback API or a
// leased member whose process identity is checked before each request.
func ExpireDiskCache(ctx context.Context, ip net.IP, port int, guard func() error) (result CacheClearEvidence, err error) {
	if ip == nil || guard == nil {
		return result, fmt.Errorf("managed cache endpoint required")
	}
	if port < 1024 || port > 65535 {
		return result, fmt.Errorf("dedicated cache API port required")
	}
	result.Port = port
	base := "http://" + net.JoinHostPort(ip.String(), strconv.Itoa(port))
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("cache API redirect forbidden") }}
	defer client.CloseIdleConnections()
	get := func(ctx context.Context, path string) (string, error) {
		if e := guard(); e != nil {
			return "", e
		}
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
		if e != nil {
			return "", e
		}
		req.Header.Set("User-Agent", "curl/8.0")
		req.Header.Set("Accept", "text/plain")
		resp, e := client.Do(req)
		if e != nil {
			return "", e
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("cache API %s returned %d", path, resp.StatusCode)
		}
		raw, e := io.ReadAll(io.LimitReader(resp.Body, 16385))
		if e != nil {
			return "", e
		}
		if len(raw) > 16384 {
			return "", fmt.Errorf("cache API response too large")
		}
		return string(raw), nil
	}
	readFlag := func(ctx context.Context, name string) (uint64, error) {
		body, e := get(ctx, "/flags/"+name)
		if e != nil {
			return 0, e
		}
		if m := valueAttribute.FindStringSubmatch(body); len(m) == 2 {
			return strconv.ParseUint(m[1], 10, 64)
		}
		plain := strings.TrimSpace(body)
		if n, e := strconv.ParseUint(plain, 10, 64); e == nil {
			return n, nil
		}
		for _, line := range strings.Split(body, "\n") {
			if !strings.Contains(line, name) {
				continue
			}
			for _, sep := range []string{":", "|", "="} {
				if _, value, ok := strings.Cut(line, sep); ok {
					value = strings.TrimSpace(value)
					if sep == "|" {
						value = strings.TrimSpace(strings.SplitN(value, "|", 2)[0])
						if match := tableFlag.FindStringSubmatch(value); match != nil {
							value = match[1]
						}
					}
					if n, e := strconv.ParseUint(value, 10, 64); e == nil {
						return n, nil
					}
				}
			}
		}
		preview := strings.TrimSpace(body)
		if len(preview) > 300 {
			preview = preview[:300]
		}
		return 0, fmt.Errorf("cannot parse cache flag %s from %q", name, preview)
	}
	usage := func(ctx context.Context) (uint64, error) {
		body, e := get(ctx, "/vars/*disk_cache*used_bytes*")
		if e != nil {
			return 0, e
		}
		var total uint64
		seen := map[string]bool{}
		for _, line := range strings.Split(body, "\n") {
			key, value, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			if !strings.HasPrefix(key, "dingofs_disk_cache_") || !strings.HasSuffix(key, "_used_bytes") {
				continue
			}
			index := strings.TrimSuffix(strings.TrimPrefix(key, "dingofs_disk_cache_"), "_used_bytes")
			if _, e := strconv.ParseUint(index, 10, 32); e != nil || seen[key] {
				return 0, fmt.Errorf("invalid or duplicate used_bytes metric %q", key)
			}
			n, e := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
			if e != nil || total > ^uint64(0)-n {
				return 0, fmt.Errorf("invalid used_bytes metric %q", key)
			}
			total += n
			seen[key] = true
		}
		if len(seen) == 0 {
			return 0, fmt.Errorf("disk cache used_bytes metric missing")
		}
		return total, nil
	}
	originalExpire, e := readFlag(ctx, "cache_expire_s")
	if e != nil {
		return result, e
	}
	originalInterval, e := readFlag(ctx, "cache_cleanup_expire_interval_ms")
	if e != nil {
		return result, e
	}
	result.OriginalExpireS, result.OriginalIntervalMS = originalExpire, originalInterval
	result.BeforeBytes, e = usage(ctx)
	if e != nil {
		return result, e
	}
	// Preserve the last confirmed usage if a later probe fails or is cancelled.
	result.AfterBytes = result.BeforeBytes
	defer func() {
		restoreCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, e1 := get(restoreCtx, fmt.Sprintf("/flags/cache_expire_s?setvalue=%d", originalExpire))
		_, e2 := get(restoreCtx, fmt.Sprintf("/flags/cache_cleanup_expire_interval_ms?setvalue=%d", originalInterval))
		var e3, e4 error
		if e1 == nil {
			var n uint64
			n, e3 = readFlag(restoreCtx, "cache_expire_s")
			result.RestoredExpireS = n
			if e3 == nil && n != originalExpire {
				e3 = fmt.Errorf("cache_expire_s restore mismatch")
			}
		}
		if e2 == nil {
			var n uint64
			n, e4 = readFlag(restoreCtx, "cache_cleanup_expire_interval_ms")
			result.RestoredIntervalMS = n
			if e4 == nil && n != originalInterval {
				e4 = fmt.Errorf("cache_cleanup_expire_interval_ms restore mismatch")
			}
		}
		restoreErr := errors.Join(e1, e2, e3, e4)
		result.FlagsRestored = restoreErr == nil
		err = errors.Join(err, restoreErr)
	}()
	if _, e = get(ctx, "/flags/cache_expire_s?setvalue=1"); e != nil {
		return result, e
	}
	if _, e = get(ctx, "/flags/cache_cleanup_expire_interval_ms?setvalue=10"); e != nil {
		return result, e
	}
	result.ExpireS, e = readFlag(ctx, "cache_expire_s")
	if e != nil {
		return result, e
	}
	result.IntervalMS, e = readFlag(ctx, "cache_cleanup_expire_interval_ms")
	if e != nil {
		return result, e
	}
	if result.ExpireS != 1 || result.IntervalMS != 10 {
		return result, fmt.Errorf("temporary cache expiry flags did not take effect")
	}
	bound, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	for {
		remaining, e := usage(bound)
		if e != nil {
			return result, e
		}
		result.AfterBytes = remaining
		if result.AfterBytes == 0 {
			return result, nil
		}
		timer := time.NewTimer(500 * time.Millisecond)
		select {
		case <-bound.Done():
			timer.Stop()
			return result, fmt.Errorf("disk cache did not clear (remaining=%d): %w", result.AfterBytes, bound.Err())
		case <-timer.C:
		}
	}
}
