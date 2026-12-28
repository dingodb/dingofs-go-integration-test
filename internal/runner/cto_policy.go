package runner

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

const (
	ctoStrict = "strict_cto"
	ctoAuto   = "auto"
)

type readerPolicy struct {
	boundaries    []report.CacheBoundary
	cto           *report.CTOPolicy
	diagnose      bool
	diagnosticErr error
}

// Resolve once per instance. No mutable state is shared between groups or
// between immediate and delayed runs of the same catalog entry.
func resolveReaderPolicy(ctx context.Context, o Options, test cases.Case, g environment.GroupSpec, client environment.ClientSpec, reader environment.Resource) (*readerPolicy, error) {
	p := &readerPolicy{}
	def := test.Definition.Publication
	if def == nil {
		var err error
		p.boundaries, err = readerCacheBoundaries(ctx, test.ID, g, client, reader)
		return p, err
	}
	mode := o.CTOMode
	if mode == "" {
		mode = ctoStrict
	}
	p.cto = &report.CTOPolicy{Mode: mode, Updates: def.Updates}
	switch {
	case test.Execution.Clients.Mode == cases.SameMountCTO:
		p.cto.Reason = "同一挂载"
	case len(def.Updates) == 0:
		p.cto.Reason = "首次创建"
	case mode == ctoStrict:
		p.cto.Reason = "严格 CTO"
		if o.CTOExpiryControl && cases.SupportsCTOExpiryControl(test.ID) {
			flags := []string{cases.InodeTTLFlag, cases.DentryTTLFlag, cases.ChunkTTLFlag}
			p.boundaries, p.diagnosticErr = resolveCacheBoundaries(ctx, flags, g, client, reader)
			for _, b := range p.boundaries {
				if b.Source == "default" {
					p.diagnosticErr = fmt.Errorf("missing reader TTL evidence for %s", b.Flag)
					p.boundaries = nil
					break
				}
			}
			p.diagnose = p.diagnosticErr == nil
		}
	default:
		if err := p.resolveUpdateWindow(ctx, def.CacheLayers, g, client, reader); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func (p *readerPolicy) resolveUpdateWindow(ctx context.Context, layers []string, g environment.GroupSpec, client environment.ClientSpec, reader environment.Resource) error {
	names := make([]string, 0, len(layers)+2)
	for _, layer := range layers {
		names = append(names, cases.PublicationFlag(layer))
	}
	fuse := []string{"fuse_attr_cache_timeout_s", "fuse_entry_cache_timeout_s"}
	flags, err := attachedReaderFlags(ctx, append(names, fuse...), client, reader, g)
	if err != nil {
		return err
	}
	// A missing or stale launch proof must not silently select default TTLs.
	effective := func(name string) (string, string, error) {
		value, source := readerTTL(name, g, client, reader, flags)
		if (source != "launch" && source != "runtime") || value == "" {
			return "", "", fmt.Errorf("auto CTO requires verified reader flag %s (%s)", name, client.Role)
		}
		return value, source, nil
	}
	for _, name := range names {
		value, source, err := effective(name)
		if err != nil {
			return err
		}
		ttl, err := strconv.Atoi(value)
		if err != nil || ttl < 0 || ttl > 3600 {
			return fmt.Errorf("invalid reader %s=%q", name, value)
		}
		b := cases.NewCacheBoundary(client.Role, name, ttl, source)
		if ttl == 0 {
			b.WindowS = 0
		}
		p.boundaries = append(p.boundaries, b)
		p.cto.WindowS = max(p.cto.WindowS, b.WindowS)
	}
	for _, name := range fuse {
		value, _, err := effective(name)
		if err != nil {
			return err
		}
		seconds, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(seconds) || seconds < 0 || seconds > float64(p.cto.WindowS) {
			return fmt.Errorf("reader %s=%q invalid or exceeds the %ds VFS boundary", name, value, p.cto.WindowS)
		}
	}
	p.cto.Reason = "读端相关 TTL 均为零"
	if p.cto.WindowS > 0 {
		p.cto.Reason = "跨客户端缓存更新"
	}
	return nil
}
