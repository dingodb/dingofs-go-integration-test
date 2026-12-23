package cli

import (
	"encoding/json"
	"slices"
	"strings"
)

// Scope describes the requested selection, independent of the number of
// profiles or batches produced by planning.
func selectionScope(byCase, byRun bool) string {
	if byCase {
		return "case"
	}
	if byRun {
		return "run"
	}
	return "suite"
}

func (x *executionRecord) classify() {
	if x.Type == "" {
		switch x.Kind {
		case "dev", "devtest":
			x.Type = "devtest"
		case "regression", "full-matrix":
			x.Type = "regression"
		default:
			x.Type = "integration"
		}
	}
	// Keep pairs together. A Case on one client and a Profile on another
	// must not satisfy a combined filter.
	x.Pairs = nil
	seen := make(map[[2]string]bool)
	for _, t := range x.tasks() {
		pair := [2]string{t.ID, t.Profile}
		if t.ID != "" && !seen[pair] {
			seen[pair] = true
			x.Pairs = append(x.Pairs, pair)
		}
	}
	if x.Scope == "" {
		// Older indexes did not persist the command. Infer only from available
		// controller and selection labels, never from a count of one.
		names := strings.Split(x.Name, " · ")
		byCase := len(x.Pairs) > 0 && names[0] != ""
		for _, name := range names {
			byCase = byCase && slices.ContainsFunc(x.Pairs, func(pair [2]string) bool { return pair[0] == name })
		}
		if x.Type == "regression" {
			x.Scope = "run"
		} else {
			x.Scope = selectionScope(byCase, x.Kind == "suite" && x.Planned > 1)
		}
	}
}
func (s executionSummary) matchesTask(id, profile string) bool {
	if id == "" && profile == "" {
		return true
	}
	return slices.ContainsFunc(s.Pairs, func(pair [2]string) bool {
		return (id == "" || pair[0] == id) && (profile == "" || pair[1] == profile)
	})
}

func (s executionSummary) PairJSON() string {
	data, _ := json.Marshal(s.Pairs)
	return string(data)
}
