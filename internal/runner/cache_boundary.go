package runner

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

// Fetch only the flags relevant to this case, and never accept runtime
// evidence before verifying the filesystem and mount served by the endpoint.
func readerCacheBoundaries(ctx context.Context, id string, g environment.GroupSpec, client environment.ClientSpec, reader environment.Resource) ([]report.CacheBoundary, error) {
	return resolveCacheBoundaries(ctx, cases.ObserverFlags(id, client.Role), g, client, reader)
}

func resolveCacheBoundaries(ctx context.Context, names []string, g environment.GroupSpec, client environment.ClientSpec, reader environment.Resource) ([]report.CacheBoundary, error) {
	if len(names) == 0 {
		return nil, nil
	}
	runtime, err := attachedReaderFlags(ctx, names, client, reader, g)
	if err != nil {
		return nil, err
	}
	var result []report.CacheBoundary
	for _, name := range names {
		value, source := readerTTL(name, g, client, reader, runtime)
		ttl, err := strconv.Atoi(value)
		if err != nil || ttl < 0 || ttl > 3600 {
			return nil, fmt.Errorf("%s %s missing or invalid in %s (expected 0..3600 seconds)", client.Role, name, source)
		}
		result = append(result, cases.NewCacheBoundary(client.Role, name, ttl, source))
	}
	return result, nil
}

func readerTTL(name string, g environment.GroupSpec, client environment.ClientSpec, reader environment.Resource, runtime map[string]string) (string, string) {
	if runtime != nil {
		return runtime[name], "runtime"
	}
	// Managed readiness captures the effective flags for this process.
	// A generated file can omit defaults or be superseded by launch flags.
	if proof := reader.Launch; g.Mode == "managed" && proof != nil && reader.PID > 0 && proof.PID == reader.PID && reader.StartToken != "" && proof.Token == reader.StartToken {
		if value, ok := proof.Observed[name]; ok {
			return value, "launch"
		}
	}
	if reader.ConfigFile != nil {
		if value, ok := reader.ConfigFile.Flags[name]; ok {
			return value, "config"
		}
	}
	if g.Mode == "managed" {
		profile := g.Profiles[client.Profile]
		var ttl *int
		switch name {
		case cases.FuseAttrFlag:
			ttl = profile.AttrCacheTimeoutS
		case cases.FuseEntryFlag:
			ttl = profile.EntryCacheTimeoutS
		case cases.InodeTTLFlag:
			ttl = profile.InodeAttrTTLS
		case cases.DentryTTLFlag:
			ttl = profile.DentryCacheTTLS
		case cases.ChunkTTLFlag:
			ttl = profile.ChunkFreshTimeS
		}
		if ttl != nil {
			return strconv.Itoa(*ttl), "profile"
		}
		if value, ok := client.OverrideFlags[name]; ok {
			return value, "override"
		}
	}
	if name == cases.FuseAttrFlag || name == cases.FuseEntryFlag {
		return "1", "default"
	}
	return "10", "default"
}

func attachedReaderFlags(ctx context.Context, names []string, client environment.ClientSpec, reader environment.Resource, g environment.GroupSpec) (map[string]string, error) {
	var runtime map[string]string
	if g.Mode == "attached" && client.CacheMetricsPort > 0 {
		ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		endpoint := clientMetricsEndpoint(client.Host, client.CacheMetricsPort)
		if _, err := clientStatPage(ctx, endpoint, reader.Path, reader.Identity); err != nil {
			return nil, err
		}
		raw, err := readCacheMetrics(ctx, endpoint, "/flags")
		if err != nil {
			return nil, err
		}
		runtime, err = readRuntimeFlags(raw, names...)
		if err != nil {
			return nil, err
		}
	}
	return runtime, nil
}
