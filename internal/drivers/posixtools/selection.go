package posixtools

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

var genericID = regexp.MustCompile(`^generic/[0-9]{3}$`)

func (c config) xfPlan(o options) ([]job, error) {
	x := c.List.Xfstests
	if len(x.Patterns) == 0 || len(x.Exclude) == 0 || x.Runs < 3 {
		return nil, fmt.Errorf("missing xfstests rules")
	}
	entries := map[string]entry{}
	for _, e := range x.Include {
		if !genericID.MatchString(e.Case) || entries[e.Case].Case != "" {
			return nil, fmt.Errorf("invalid or duplicate case %s", e.Case)
		}
		entries[e.Case] = e
	}
	ids := x.Profiles[o.profile]
	qualification := "qualified"
	rounds := 1
	switch o.profile {
	case "smoke", "regression":
	case "slow_recheck", "known_issues":
		qualification = "candidate"
	case "probe", "qualification":
		qualification = "candidate"
		if o.id == "" {
			return nil, fmt.Errorf("select candidate IDs with --case")
		}
		ids = strings.Split(o.id, ",")
		if o.profile == "qualification" {
			rounds = x.Runs
		}
	default:
		return nil, fmt.Errorf("unsupported xfstests profile %q", o.profile)
	}
	if o.id != "" {
		for _, id := range strings.Split(o.id, ",") {
			if !slices.Contains(ids, id) {
				return nil, fmt.Errorf("%s outside %s", id, o.profile)
			}
		}
		ids = strings.Split(o.id, ",")
	}
	var jobs []job
	seen := map[string]bool{}
	for _, id := range ids {
		e := entries[id]
		if seen[id] || !genericID.MatchString(id) || e.Qualification != qualification || e.Timeout <= 0 || slices.Contains(x.Profiles["unsupported"], id) || slices.ContainsFunc(e.Tags, func(t string) bool { return slices.Contains(x.Exclude, t) }) {
			return nil, fmt.Errorf("ineligible or duplicate %s", id)
		}
		seen[id] = true
		j := job{Tool: "xfstests", Profile: o.profile, ID: id, Version: x.Commit, Seconds: e.Timeout}
		if !c.AllowHostVM {
			j.BlockedReason = hostVMReason(id)
		}
		jobs = append(jobs, j)
	}
	if len(jobs) == 0 {
		return nil, fmt.Errorf("empty %s profile", o.profile)
	}
	if rounds > 1 {
		if err := c.verifyProbe(o.probe, jobs); err != nil {
			return nil, err
		}
		jobs = slices.Repeat(jobs, rounds)
	}
	return jobs, nil
}

// Qualification uses a separate successful execution on the same target.
// Historical qualifications in the imported inventory never authorize promotion.
func (c config) verifyProbe(path string, jobs []job) error {
	if path == "" {
		return fmt.Errorf("qualification requires --probe-results FILE")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var results []result
	if err = json.Unmarshal(b, &results); err != nil {
		return err
	}
	for _, j := range jobs {
		matches := 0
		for _, r := range results {
			if r.Tool != j.Tool || r.ID != j.ID {
				continue
			}
			if r.Profile != "probe" || r.Environment != c.Environment || r.Version != j.Version || r.Status != "PASS" || r.Cleanup != "PASS" || r.Round != 1 {
				return fmt.Errorf("invalid probe for %s", j.ID)
			}
			matches++
		}
		if matches != 1 {
			return fmt.Errorf("need one passing probe for %s", j.ID)
		}
	}
	return nil
}

func hostVMReason(id string) string {
	switch id {
	case "generic/086", "generic/391":
		return "writes /proc/sys/vm/drop_caches"
	case "generic/460":
		return "writes /proc/sys/vm/dirty_ratio and dirty_background_ratio"
	}
	return ""
}
