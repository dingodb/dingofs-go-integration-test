package runner

import (
	"dingofs-test/internal/applicability"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/control"
	"dingofs-test/internal/environment"
	"fmt"
	"os"
	"slices"
	"strings"
)

func caseNeedsFilesystemControl(c cases.Case) bool {
	for _, capability := range c.Execution.Capabilities {
		if strings.HasPrefix(capability, "control.") {
			return true
		}
	}
	return false
}

// Inventory is not permission: even legacy YAML opt-ins require a per-run grant.
// Apply to candidates as well as representative groups before any preparation.
func authorizeFilesystemControl(cfg *environment.Config, allow, offline bool) error {
	authorize := func(g *environment.GroupSpec) error {
		needs := false
		for _, id := range g.Cases {
			c, _ := g.LookupCase(id)
			needs = needs || caseNeedsFilesystemControl(c)
		}
		g.MutableTestFilesystem = false
		if !needs {
			g.DingoBinary = ""
			return nil
		}
		if !allow {
			return fmt.Errorf("group %s requires --allow-filesystem-control for filesystem management cases", g.ID)
		}
		if g.Mode != "managed" || g.DingoBinary == "" {
			return fmt.Errorf("group %s requires managed mode and dingo_binary", g.ID)
		}
		if !offline {
			info, err := os.Stat(g.DingoBinary)
			if err != nil {
				return fmt.Errorf("group %s dingo_binary: %w", g.ID, err)
			}
			if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
				return fmt.Errorf("group %s dingo_binary must be an executable regular file", g.ID)
			}
		}
		if len(g.MDS) != 1 {
			return fmt.Errorf("group %s filesystem management requires one MDS", g.ID)
		}
		for _, client := range g.Clients {
			if client.Subdir != "" || client.SubdirSourceRole != "" {
				return fmt.Errorf("group %s filesystem management requires a full filesystem mount", g.ID)
			}
		}
		for _, id := range g.Cases {
			c, _ := g.LookupCase(id)
			for _, capability := range c.Execution.Capabilities {
				if strings.HasPrefix(capability, "control.") {
					if err := control.CapabilityError(capability); err != nil {
						return fmt.Errorf("group %s case %s: %w", g.ID, id, err)
					}
				}
			}
		}
		g.MutableTestFilesystem = true
		return nil
	}
	for i := range cfg.Groups {
		if err := authorize(&cfg.Groups[i]); err != nil {
			return err
		}
	}
	for _, candidates := range cfg.GroupCandidates {
		for i := range candidates {
			if err := authorize(&candidates[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

// Preview and execution inspect the same post-filter selection. A skipped
// Attached crash case cannot trigger an authorization requirement.
func processFaultCases(cfg environment.Config) []string {
	var ids []string
	for _, g := range cfg.Groups {
		for _, id := range g.Cases {
			if c, ok := g.LookupCase(id); ok && c.Execution.ProcessFault() && len(applicability.Missing(c, g)) == 0 && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids
}
