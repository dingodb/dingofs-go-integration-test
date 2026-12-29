package cases

import (
	"dingofs-test/internal/cachepath"
	"fmt"
	"slices"
	"time"
)

type ClientMode string
type CrossClientAccess string

const (
	NoClients        ClientMode        = "none"
	SingleClient     ClientMode        = "single"
	SameMountCTO     ClientMode        = "same-mount-cto"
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
	SameNamespaceRoot bool       `json:"same_namespace_root,omitempty"`
}
type RoleCacheRequirement struct {
	Role string `json:"role"`
	Path string `json:"path"`
}

type ExecutionRequirements struct {
	ConsistencyWindow    time.Duration          `json:"consistency_window,omitempty"`
	RoleCaches           []RoleCacheRequirement `json:"role_caches,omitempty"`
	SharedCacheGroup     bool                   `json:"shared_cache_group,omitempty"`
	CacheMemberFault     string                 `json:"cache_member_fault,omitempty"`
	CacheReadProfile     string                 `json:"cache_read_profile,omitempty"`
	AttachedMetricsRole  string                 `json:"attached_metrics_role,omitempty"`
	JointMode            cachepath.JointMode    `json:"joint_mode,omitempty"`
	Clients              ClientRequirements     `json:"clients"`
	Capabilities         []string               `json:"capabilities,omitempty"`
	ConsistencyContracts []string               `json:"consistency_contracts,omitempty"`
	CacheMembers         []string               `json:"cache_members,omitempty"`
	CrossClientAccess    CrossClientAccess      `json:"cross_client_access,omitempty"`
}
type Registration struct {
	Handler   Handler
	Execution ExecutionRequirements
	// Increment when a change to Go behavior or its dependencies invalidates prior evidence.
	// A zero revision retains exact YAML matching for this case.
	BehaviorRevision uint
}

func (e ExecutionRequirements) Clone() ExecutionRequirements {
	e.RoleCaches = slices.Clone(e.RoleCaches)
	e.Capabilities = slices.Clone(e.Capabilities)
	e.ConsistencyContracts = slices.Clone(e.ConsistencyContracts)
	e.CacheMembers = slices.Clone(e.CacheMembers)
	return e
}
func (e ExecutionRequirements) ProcessFault() bool {
	return e.CacheMemberFault != "" || slices.Contains(e.Capabilities, "client.crash")
}

func withRoleCache(r Registration, role, path string) Registration {
	r.Execution.RoleCaches = append(r.Execution.RoleCaches, RoleCacheRequirement{Role: role, Path: path})
	return r
}

func sharedRemoteRegistration(r Registration, path string) Registration {
	r.Execution.SharedCacheGroup = true
	return withRoleCache(withRoleCache(r, "client1", path), "client2", path)
}

func withMemberFault(r Registration, role string) Registration {
	r.Execution.CacheMemberFault = role
	return r
}

func outageRegistration(r Registration) Registration {
	r = withMemberFault(withCacheMembers(r, "member1"), "member1")
	if r.Execution.Clients.Mode == WriterReader {
		return sharedRemoteRegistration(r, "remote-fill-cto")
	}
	return withRoleCache(r, "client1", "remote-fill-cto")
}

func (e ExecutionRequirements) Validate() error {
	roles := map[string]bool{}
	for _, req := range e.RoleCaches {
		if roles[req.Role] || !slices.Contains(e.RequiredRoles(), req.Role) {
			return fmt.Errorf("invalid or duplicate cache role %q", req.Role)
		}
		roles[req.Role] = true
		switch req.Path {
		case "remote-fill", "remote-fill-cto", "remote-no-fill-cto", "local-read-writeback", "local-read-cto", "layered-fill-cto":
		default:
			return fmt.Errorf("invalid role cache path %q", req.Path)
		}
	}
	if e.SharedCacheGroup && len(roles) < 2 {
		return fmt.Errorf("shared cache group requires at least two bound roles")
	}
	if e.CacheMemberFault != "" && (!slices.Contains(e.Capabilities, "cache.member.control") || !slices.Contains(e.CacheMembers, e.CacheMemberFault)) {
		return fmt.Errorf("cache member fault requires control of %s", e.CacheMemberFault)
	}

	if e.CacheReadProfile != "" {
		if e.Clients.Mode != SingleClient || !slices.Contains(e.Capabilities, "cache.observe") {
			return fmt.Errorf("cache read profile requires single-client cache observation")
		}
		switch e.CacheReadProfile {
		case "layered-fill-cto", "remote-fill", "remote-no-fill-cto", "no-cache-cto", "remote-writeback",
			"local-read-cto", "local-expiry-cto", "local-read-writeback", "local-selective-writeback", "local-stage-remote-no-fill-cto",
			"local-stage-remote-fill-cto", "local-stage-remote-no-fill-writeback", "local-stage-remote-fill-writeback":
		default:
			return fmt.Errorf("unknown cache read profile %q", e.CacheReadProfile)
		}
	}
	if e.AttachedMetricsRole != "" && (!slices.Contains(e.RequiredRoles(), e.AttachedMetricsRole) || !slices.Contains(e.Capabilities, "cache.observe")) {
		return fmt.Errorf("attached metrics role requires a bound client and cache.observe")
	}
	c := e.Clients
	switch c.Mode {
	case NoClients, SingleClient:
		if c.MinReaders != 0 || c.IndependentMounts || c.SameFilesystem || c.SameNamespaceRoot {
			return fmt.Errorf("single/no-client contract has invalid relations")
		}
	case SameMountCTO:
		if c.MinReaders != 0 || c.IndependentMounts || c.SameFilesystem || c.SameNamespaceRoot || !slices.Equal(e.ConsistencyContracts, []string{CloseToOpen}) {
			return fmt.Errorf("same-mount execution requires strict CTO on one client")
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
		if !contains([]string{CloseToOpen, "bounded-convergence", FinalConsistency, CacheExpiry, Atomicity, FileHandle}, contract) || seen[contract] {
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

// BindSameMountCTO changes only the physical client requirement on this copy.
// The writer and reader stay separate executor processes with their own FDs.
func (c Case) BindSameMountCTO() (Case, error) {
	if !usesCTOPublication(c.ID) || c.Execution.Clients.Mode != WriterReader {
		return Case{}, fmt.Errorf("same_client_cto requires a two-actor strict CTO case, got %s", c.ID)
	}
	c.Execution.Clients = ClientRequirements{Mode: SameMountCTO}
	c.Execution.CrossClientAccess = ""
	return c, c.Execution.Validate()
}

func (e ExecutionRequirements) RequiredRoles() []string {
	switch e.Clients.Mode {
	case SingleClient, SameMountCTO:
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
	if c.Mode == SameMountCTO {
		e.ConsistencyContracts = []string{CloseToOpen}
	}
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

// cacheReadRegistration declares the data path required by a single-client
// cache test. The matcher checks the effective configuration of client1.
func cacheReadRegistration(h Handler, profile string) Registration {
	r := singleRegistration(h, "cache.observe")
	r.Execution.CacheReadProfile = profile
	return r
}

func withAttachedMetrics(r Registration, role string) Registration {
	r.Execution.AttachedMetricsRole = role
	return r
}

func singleRegistration(h Handler, caps ...string) Registration {
	return Registration{Handler: h, BehaviorRevision: 1, Execution: ExecutionRequirements{Clients: ClientRequirements{Mode: SingleClient}, Capabilities: caps}}
}
func withSameNamespaceRoot(r Registration) Registration {
	r.Execution.Clients.SameNamespaceRoot = true
	return r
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
	for _, c := range embeddedCatalog() {
		if c.ID == id {
			return c.Execution.Clone(), true
		}
	}
	return ExecutionRequirements{}, false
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
		if s.Actor != "" && !slices.Contains(roles, s.Actor) && !slices.Contains(e.CacheMembers, s.Actor) && !(e.Clients.Mode == NoClients && s.Actor == "cache") {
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
