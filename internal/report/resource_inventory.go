package report

import "encoding/json"

// ResourcesJSON is a compact inventory for reconciliation. It contains no
// launch arguments, configuration values, journal contents, or client logs.
func (r Report) ResourcesJSON() ([]byte, error) {
	type cache struct {
		Session      string `json:"session_id"`
		Group        string `json:"cache_group"`
		Quarantined  bool   `json:"quarantined"`
		CleanupError bool   `json:"cleanup_error"`
	}
	type group struct {
		ID        string                 `json:"group_id"`
		Session   string                 `json:"session_id,omitempty"`
		Slot      string                 `json:"slot_id,omitempty"`
		State     string                 `json:"state"`
		Clients   map[string]string      `json:"clients,omitempty"`
		Hosts     map[string]string      `json:"hosts,omitempty"`
		Ports     map[string]int         `json:"ports,omitempty"`
		Policies  []ResourcePolicy       `json:"policies,omitempty"`
		Lifecycle *ClientLifecycleCounts `json:"client_lifecycle,omitempty"`
		Journal   string                 `json:"journal,omitempty"`
		Instances map[string]string      `json:"case_by_instance,omitempty"`
		Caches    map[string]cache       `json:"cache_by_instance,omitempty"`
	}
	out := struct {
		Run           string  `json:"run_id"`
		Execution     string  `json:"execution_id,omitempty"`
		Environment   string  `json:"environment_id,omitempty"`
		Owner         string  `json:"lock_owner_run_id,omitempty"`
		Task          string  `json:"lock_task,omitempty"`
		Status        string  `json:"lock_status,omitempty"`
		Held          bool    `json:"lock_held"`
		CleanupErrors int     `json:"cleanup_errors"`
		Groups        []group `json:"groups"`
	}{Run: r.RunID, Execution: r.ExecutionID, Environment: r.RunEnvironment, CleanupErrors: len(r.CleanupErrors)}
	if l := r.EnvironmentLock; l != nil {
		out.Environment, out.Owner, out.Task, out.Status, out.Held = l.EnvironmentID, l.Owner.RunID, l.Owner.Task, l.Status, l.Held
	}
	for _, g := range r.Groups {
		v := group{ID: g.GroupID, Session: g.SessionID, Slot: g.SlotID, State: g.State, Clients: g.ClientBindings, Hosts: g.ClientHosts, Ports: g.ClientPorts, Policies: g.ResourcePolicies, Lifecycle: g.ClientLifecycle, Journal: g.ResourceJournal, Instances: map[string]string{}, Caches: map[string]cache{}}
		for _, c := range r.Cases {
			if c.GroupID != g.GroupID || c.InstanceID == "" {
				continue
			}
			v.Instances[c.InstanceID] = c.ID
			if s := c.CacheSession; s != nil {
				v.Caches[c.InstanceID] = cache{Session: s.SessionID, Group: s.GroupName, Quarantined: s.Quarantined, CleanupError: s.CleanupError != ""}
			}
		}
		out.Groups = append(out.Groups, v)
	}
	return json.MarshalIndent(out, "", "  ")
}
