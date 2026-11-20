package runner

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"fmt"
)

// Bind the registered client requirements to this Group's clients and actual
// prepared identities. The Group's existing preparation checks remain in force.
func validateCaseClients(c cases.Case, g environment.GroupSpec, resources map[string]environment.Resource) ([]string, error) {
	available := make([]string, 0, len(g.Clients))
	for _, client := range g.Clients {
		available = append(available, client.Role)
	}
	roles, err := c.Execution.Clients.BindRoles(available)
	if err != nil {
		return nil, fmt.Errorf("case %s: %w", c.ID, err)
	}
	identities := map[string]executor.Identity{}
	for _, role := range roles {
		resource, ok := resources[role]
		if !ok {
			if g.DeferredClient(role) {
				continue
			}
			return nil, fmt.Errorf("case %s: missing prepared role %s", c.ID, role)
		}
		identities[role] = resource.Identity
	}
	if len(identities) == len(roles) && (c.Execution.Clients.IndependentMounts || c.Execution.Clients.SameFilesystem) {
		// Cross-host permissions describe the entire Group; its preflight already
		// validates that scope. A pair selected from it may legitimately share a host.
		if err := validateMountSet(identities, false); err != nil {
			return nil, fmt.Errorf("case %s client requirements: %w", c.ID, err)
		}
	}
	return roles, nil
}
