package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"fmt"
	"net"
	"strconv"
	"strings"
)

func collectCaseDiskMetrics(ctx context.Context, cfg environment.Config, g environment.GroupSpec, resources []environment.Resource, caseID, instanceID, phase string) []cachegroup.MetricsEvidence {
	var out []cachegroup.MetricsEvidence
	groups := map[string]bool{}
	for _, r := range resources {
		if r.ConfigFile == nil {
			continue
		} // No runtime configuration: never guess a shared/default port.
		flags := r.ConfigFile.Flags
		if flags["cache_store"] != "disk" && r.CacheGroup == "" {
			continue
		}
		base := cachegroup.MetricsEvidence{RunID: g.RunID, SessionID: g.SessionID, CaseID: caseID, InstanceID: instanceID, Phase: phase, Kind: "client", Role: r.Role, HostID: r.HostID, PID: r.PID, StartToken: r.StartToken, MountID: r.MountID, CacheDir: r.CacheDir, GroupName: r.CacheGroup}
		host := r.Host
		if host == "" {
			host = "127.0.0.1"
		}
		if i := strings.LastIndex(host, "@"); i >= 0 {
			host = host[i+1:]
		}
		port, err := strconv.Atoi(flags["vfs_dummy_server_port"])
		if err != nil || port < 1 || port > 65535 {
			base.Error = "actual client configuration has no valid metrics port"
			out = append(out, base)
		} else {
			base.Endpoint = net.JoinHostPort(host, strconv.Itoa(port))
			out = append(out, cachegroup.CollectDiskMetrics(ctx, base))
		}
		if r.CacheGroup != "" {
			groups[r.CacheGroup] = true
		}
	}
	for name := range groups {
		base := cachegroup.MetricsEvidence{RunID: g.RunID, SessionID: g.SessionID, CaseID: caseID, InstanceID: instanceID, Phase: phase, Kind: "cache_member", GroupName: name}
		query := cachegroup.Spec{Name: name}
		for _, spec := range selectedCacheGroups(cfg, g) {
			if spec.Name == name {
				query = spec
				break
			}
		}
		if resource, joint := jointCacheResource(g); joint {
			query.DingoBinary = resource.Pool.DingoBinary
			query.QueryEndpoint = resource.Pool.QueryEndpoint
		}
		if len(g.MDS) == 0 || query.DingoBinary == "" {
			base.Error = "cache membership query configuration missing"
			out = append(out, base)
			continue
		}
		snapshot, err := cachegroup.Query(ctx, query, g.MDS[0], false)
		if err != nil {
			base.Error = err.Error()
			out = append(out, base)
			continue
		}
		if len(snapshot.Members) == 0 {
			base.Error = fmt.Sprintf("no members in client cache group %s", name)
			out = append(out, base)
		}
		for _, member := range snapshot.Members {
			evidence := base
			evidence.MemberID = member.ID
			evidence.Endpoint = member.Endpoint
			out = append(out, cachegroup.CollectDiskMetrics(ctx, evidence))
		}
	}
	return out
}
