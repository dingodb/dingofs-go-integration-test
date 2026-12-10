package cases

import (
	"dingofs-test/internal/cachepath"
	"fmt"
	"slices"
)

type ClientMode string
type CrossClientAccess string

const (
	NoClients        ClientMode        = "none"
	SingleClient     ClientMode        = "single"
	WriterReader     ClientMode        = "writer-reader"
	WriterReaders    ClientMode        = "writer-readers"
	CrossClientRead  CrossClientAccess = "read"
	CrossClientWrite CrossClientAccess = "write"
)

type ClientRequirements struct {
	Mode              ClientMode `json:"mode"`
	MinReaders        int        `json:"min_readers,omitempty"`
	IndependentMounts bool       `json:"independent_mounts"`
	SameFilesystem    bool       `json:"same_filesystem"`
}
type ExecutionRequirements struct {
	JointMode            cachepath.JointMode `json:"joint_mode,omitempty"`
	Clients              ClientRequirements  `json:"clients"`
	Capabilities         []string            `json:"capabilities,omitempty"`
	ConsistencyContracts []string            `json:"consistency_contracts,omitempty"`
	CacheMembers         []string            `json:"cache_members,omitempty"`
	CrossClientAccess    CrossClientAccess   `json:"cross_client_access,omitempty"`
}
type Registration struct {
	Handler   Handler
	Execution ExecutionRequirements
	// Increment when a change to Go behavior or its dependencies invalidates prior evidence.
	// A zero revision retains exact YAML matching for this case.
	BehaviorRevision uint
}

func (e ExecutionRequirements) Clone() ExecutionRequirements {
	e.Capabilities = slices.Clone(e.Capabilities)
	e.ConsistencyContracts = slices.Clone(e.ConsistencyContracts)
	e.CacheMembers = slices.Clone(e.CacheMembers)
	return e
}
func (e ExecutionRequirements) Validate() error {
	c := e.Clients
	switch c.Mode {
	case NoClients, SingleClient:
		if c.MinReaders != 0 || c.IndependentMounts || c.SameFilesystem {
			return fmt.Errorf("single/no-client contract has invalid relations")
		}
	case WriterReader:
		if c.MinReaders != 0 || !c.IndependentMounts || !c.SameFilesystem {
			return fmt.Errorf("pair requires independent same-filesystem mounts")
		}
	case WriterReaders:
		if c.MinReaders < 2 || c.MinReaders > 1000 || !c.IndependentMounts || !c.SameFilesystem {
			return fmt.Errorf("multi-reader contract requires at least two independent readers")
		}
	default:
		return fmt.Errorf("missing or invalid client mode %q", c.Mode)
	}
	seen := map[string]bool{}
	for _, cap := range e.Capabilities {
		if !contains([]string{"client.remount", "client.crash", "client.role-stop", "client.role-restart", "client.subdir-mount", "cache.observe", "cache.member.observe", "cache.member.control", "cache.disk-fixture", "control.quota", "control.dirstat", "control.warmup", "control.trash"}, cap) || seen[cap] {
			return fmt.Errorf("unknown or duplicate capability %q", cap)
		}
		seen[cap] = true
	}
	if e.JointMode != "" {
		if e.JointMode != cachepath.JointFillCTO && e.JointMode != cachepath.JointLazyCTO && e.JointMode != cachepath.JointWriteback {
			return fmt.Errorf("unknown joint mode %q", e.JointMode)
		}
		if c.Mode != SingleClient || !seen["cache.observe"] || !seen["cache.member.observe"] || !seen["cache.member.control"] || len(e.CacheMembers) != 1 || e.CacheMembers[0] != "member1" {
			return fmt.Errorf("joint mode requires one client and owned member1 observation/control")
		}
	}

	if seen["client.remount"] || seen["client.crash"] {
		if c.Mode != WriterReader && !(c.Mode == SingleClient && e.JointMode != "" && !seen["client.crash"]) {
			return fmt.Errorf("client lifecycle capabilities require writer-reader mode")
		}
	}
	if seen["client.crash"] && !seen["client.remount"] {
		return fmt.Errorf("client.crash requires client.remount")
	}
	if seen["client.role-stop"] && c.Mode != WriterReaders {
		return fmt.Errorf("client.role-stop requires multiple independent clients")
	}
	if seen["client.role-restart"] && c.Mode != WriterReaders {
		return fmt.Errorf("client.role-restart requires multiple independent clients")
	}
	if seen["cache.member.control"] && !seen["cache.member.observe"] {
		return fmt.Errorf("cache control requires cache observation")
	}
	if seen["cache.member.control"] && len(e.CacheMembers) == 0 {
		return fmt.Errorf("cache control requires explicit member roles")
	}
	if seen["cache.disk-fixture"] && !seen["cache.member.control"] {
		return fmt.Errorf("cache disk fixture requires cache member control")
	}
	seen = map[string]bool{}
	for _, contract := range e.ConsistencyContracts {
		if !contains([]string{"close-to-open", "bounded-convergence", "final-consistency"}, contract) || seen[contract] {
			return fmt.Errorf("unknown or duplicate consistency contract %q", contract)
		}
		seen[contract] = true
	}
	if c.Mode == NoClients && len(e.ConsistencyContracts) != 0 || c.Mode != NoClients && c.Mode != SingleClient && len(e.ConsistencyContracts) == 0 || c.Mode == SingleClient && len(e.ConsistencyContracts) != 0 {
		return fmt.Errorf("consistency contracts do not match client mode")
	}
	seen = map[string]bool{}
	for _, role := range e.CacheMembers {
		if !tokenID.MatchString(role) || seen[role] {
			return fmt.Errorf("invalid or duplicate cache member %q", role)
		}
		seen[role] = true
	}
	if c.Mode != NoClients && len(e.CacheMembers) != 0 && !seenCapability(e, "cache.member.control") {
		return fmt.Errorf("cache members require no-client mode")
	}
	if c.Mode == WriterReader || c.Mode == WriterReaders {
		if e.CrossClientAccess != CrossClientRead && e.CrossClientAccess != CrossClientWrite {
			return fmt.Errorf("multi-client contract requires read or write cross-client access")
		}
	} else if e.CrossClientAccess != "" {
		return fmt.Errorf("cross-client access requires multiple clients")
	}
	return nil
}
func (e ExecutionRequirements) RequiredRoles() []string {
	switch e.Clients.Mode {
	case SingleClient:
		return []string{"client1"}
	case WriterReader:
		return []string{"client1", "client2"}
	case WriterReaders:
		roles := []string{"client1", "client2"}
		for i := 2; i <= e.Clients.MinReaders; i++ {
			roles = append(roles, fmt.Sprintf("client%d", i+1))
		}
		return roles
	}
	return nil
}
func (c ClientRequirements) BindRoles(available []string) ([]string, error) {
	e := ExecutionRequirements{Clients: c}
	if c.Mode == WriterReader || c.Mode == WriterReaders {
		e.ConsistencyContracts = []string{"close-to-open"}
		e.CrossClientAccess = CrossClientRead
	}
	if err := e.Validate(); err != nil {
		return nil, err
	}
	if c.Mode == NoClients && len(available) > 0 {
		return nil, fmt.Errorf("no-client contract cannot bind clients")
	}
	seen := map[string]bool{}
	for _, r := range available {
		if seen[r] {
			return nil, fmt.Errorf("duplicate role %q", r)
		}
		seen[r] = true
	}
	roles := e.RequiredRoles()
	if c.Mode == WriterReaders {
		roles = []string{"client1", "client2"}
		for i := 2; i < len(available); i++ {
			roles = append(roles, fmt.Sprintf("client%d", i+1))
		}
		if len(available) < c.MinReaders+1 {
			return nil, fmt.Errorf("not enough readers")
		}
	}
	for _, r := range roles {
		if !seen[r] {
			return nil, fmt.Errorf("missing role %q", r)
		}
	}
	return roles, nil
}
func singleRegistration(h Handler, caps ...string) Registration {
	return Registration{Handler: h, BehaviorRevision: 1, Execution: ExecutionRequirements{Clients: ClientRequirements{Mode: SingleClient}, Capabilities: caps}}
}
func pairRegistration(h Handler, caps ...string) Registration {
	return Registration{Handler: h, BehaviorRevision: 1, Execution: ExecutionRequirements{Clients: ClientRequirements{Mode: WriterReader, IndependentMounts: true, SameFilesystem: true}, Capabilities: caps, ConsistencyContracts: []string{"final-consistency"}, CrossClientAccess: CrossClientRead}}
}
func readersRegistration(h Handler, caps ...string) Registration {
	return Registration{Handler: h, BehaviorRevision: 1, Execution: ExecutionRequirements{Clients: ClientRequirements{Mode: WriterReaders, MinReaders: 2, IndependentMounts: true, SameFilesystem: true}, Capabilities: caps, ConsistencyContracts: []string{"final-consistency"}, CrossClientAccess: CrossClientRead}}
}
func cacheRegistration(h Handler, caps ...string) Registration {
	return Registration{Handler: h, BehaviorRevision: 1, Execution: ExecutionRequirements{Clients: ClientRequirements{Mode: NoClients}, Capabilities: caps}}
}
func withBehaviorRevision(r Registration, revision uint) Registration {
	r.BehaviorRevision = revision
	return r
}
func withContracts(r Registration, contracts ...string) Registration {
	r.Execution.ConsistencyContracts = slices.Clone(contracts)
	return r
}
func withCrossClientAccess(r Registration, access CrossClientAccess) Registration {
	r.Execution.CrossClientAccess = access
	return r
}
func withCacheMembers(r Registration, members ...string) Registration {
	r.Execution.CacheMembers = slices.Clone(members)
	return r
}
func ExecutionFor(id string) (ExecutionRequirements, bool) {
	r, ok := registrations[id]
	return r.Execution.Clone(), ok
}
func validateRegisteredDefinition(d CaseDefinition, e ExecutionRequirements) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if d.Category != "cache-node" && e.Clients.Mode == NoClients {
		return fmt.Errorf("filesystem cases require clients")
	}
	roles := e.RequiredRoles()
	for _, s := range d.Steps {
		if s.Actor != "" && !slices.Contains(roles, s.Actor) && !(e.Clients.Mode == NoClients && s.Actor == "cache") {
			return fmt.Errorf("step %s references unknown actor %q", s.ID, s.Actor)
		}
	}
	if d.Category == "cache-node" {
		if e.Clients.Mode != NoClients || !slices.Contains(e.Capabilities, "cache.member.observe") || len(e.CacheMembers) == 0 {
			return fmt.Errorf("cache-node requires cache observation without clients")
		}
	} else if len(e.CacheMembers) != 0 && (d.Category != "cache" || !seenCapability(e, "cache.member.control")) {
		return fmt.Errorf("filesystem case must not require cache members")
	}
	return nil
}

func seenCapability(e ExecutionRequirements, capability string) bool {
	return slices.Contains(e.Capabilities, capability)
}
