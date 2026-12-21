package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"strings"
)

func collectAttachedClientConfigs(ctx context.Context, helper string, g environment.GroupSpec) []report.ClientConfigEvidence {
	result := make([]report.ClientConfigEvidence, 0, len(g.Clients))
	for _, client := range g.Clients {
		evidence := report.ClientConfigEvidence{Mount: client.Mount, SessionID: g.SessionID, GroupID: g.ID, SlotID: g.SlotID, Role: client.Role, Host: client.Host, Status: "unknown"}
		if client.ConfigFile == "" {
			evidence.Reason = "config_file is not declared"
			result = append(result, evidence)
			continue
		}
		snapshot, err := executor.InspectConfigFile(ctx, helper, remoteEndpoint(g, client), client.ConfigFile)
		if err != nil {
			evidence.Reason = "configured client file could not be inspected"
		} else {
			evidence.Status = "observed"
			evidence.Snapshot = &snapshot
		}
		result = append(result, evidence)
	}
	return result
}

func attachedMountEvidence(g environment.GroupSpec, identities map[string]executor.Identity, processes map[string]executor.ProcessIdentity) []report.AttachedMount {
	var result []report.AttachedMount
	for _, c := range g.Clients {
		id, ok := identities[c.Role]
		if !ok {
			continue
		}
		name := ""
		if id.FSType == "fuse.dingofs" && strings.HasPrefix(id.Source, "DingoFS:") {
			name = strings.TrimPrefix(id.Source, "DingoFS:")
		}
		var process *executor.ProcessIdentity
		if observed, found := processes[c.Role]; found {
			copy := observed
			process = &copy
		}
		result = append(result, report.AttachedMount{GroupID: g.ID, SlotID: g.SlotID, Role: c.Role, Mount: c.Mount, Host: c.Host, Filesystem: name, Identity: id, ProcessIdentity: process})
	}
	return result
}
