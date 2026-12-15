package runner

import (
	"dingofs-test/internal/environment"
	"fmt"
)

// TaskRef is tied to a single compiled selection. Session and case must match
// together, otherwise a retry could execute a passing case in another profile.
type TaskRef struct {
	Group string `json:"group"`
	Case  string `json:"case"`
	Slot  string `json:"slot,omitempty"`
}

func narrowManaged(cfg *environment.Config, tasks []TaskRef) error {
	if len(tasks) == 0 {
		return fmt.Errorf("empty regression selection")
	}
	wanted := map[string]map[string]bool{}
	slots := map[string]string{}
	for _, t := range tasks {
		if wanted[t.Group] == nil {
			wanted[t.Group] = map[string]bool{}
		}
		if wanted[t.Group][t.Case] || t.Slot != "" && slots[t.Group] != "" && slots[t.Group] != t.Slot {
			return fmt.Errorf("duplicate task or conflicting slots in %s", t.Group)
		}
		wanted[t.Group][t.Case] = true
		if t.Slot != "" {
			slots[t.Group] = t.Slot
		}
	}
	var groups []environment.GroupSpec
	for _, g := range cfg.Groups {
		if g.Mode != "managed" {
			return fmt.Errorf("regression requires managed groups")
		}
		if wanted[g.ID] == nil {
			delete(cfg.Required, g.ID)
			delete(cfg.GroupCandidates, g.ID)
			delete(cfg.GroupSources, g.ID)
			delete(cfg.TaskSources, g.ID)
			continue
		}
		var ids []string
		for _, id := range g.Cases {
			if wanted[g.ID][id] {
				ids = append(ids, id)
				delete(wanted[g.ID], id)
			} else {
				delete(cfg.TaskSources[g.ID], id)
			}
		}
		if len(wanted[g.ID]) != 0 {
			return fmt.Errorf("unknown task in %s", g.ID)
		}
		delete(wanted, g.ID)
		slot := slots[g.ID]
		if all := cfg.GroupCandidates[g.ID]; len(all) > 0 {
			var choices []environment.GroupSpec
			for _, c := range all {
				if slot == "" || c.SlotID == slot {
					c.Cases = ids
					choices = append(choices, c)
				}
			}
			if len(choices) == 0 {
				return fmt.Errorf("unavailable slot %q", slot)
			}
			cfg.GroupCandidates[g.ID] = choices
			g = choices[0]
		} else if slot != "" && g.SlotID != slot {
			return fmt.Errorf("changed slot %q", slot)
		}
		g.Cases = ids
		cfg.Required[g.ID] = ids
		groups = append(groups, g)
	}
	if len(wanted) > 0 {
		return fmt.Errorf("unknown group in regression selection")
	}
	cfg.Groups = groups
	cfg.ProfileExclusions = nil
	return nil
}
