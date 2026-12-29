package runner

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/report"
)

// A long-lived process hashes its own executable once. This also pins the Go
// operation implementations whose behavior is not represented by YAML alone.
var runnerBinaryDigest = sync.OnceValues(func() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
})

// The digest includes resolved overrides, which are intentionally omitted from
// public GroupSpec JSON, and the hashes of the sources used to compile the run.
func selectionDigest(cfg environment.Config, fsync string) (string, error) {
	type flags struct {
		Group, Slot, Role string
		Values            map[string]string
	}
	var resolved []flags
	add := func(g environment.GroupSpec) {
		for _, c := range g.Clients {
			resolved = append(resolved, flags{g.ID, g.SlotID, c.Role, c.OverrideFlags})
		}
	}
	for _, g := range cfg.Groups {
		add(g)
		for _, c := range cfg.GroupCandidates[g.ID] {
			add(c)
		}
	}
	cache := make(map[string]map[string]map[string]string)
	for name, p := range cfg.CachePools {
		cache[name] = p.OverrideFlags
	}
	raw, err := json.Marshal(struct {
		Config          environment.Config
		ClientOverrides []flags
		CacheOverrides  map[string]map[string]map[string]string
		Fsync           string
	}{cfg, resolved, cache, fsync})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}

// Resolve the original selection first. A filtered rerun cannot gain tasks
// when the source Suite changes. Slot binding follows the original assignment.
func resolveSelection(cfg *environment.Config, o Options) error {
	if o.Development != nil {
		if err := bindDevelopment(cfg, o.Development); err != nil {
			return err
		}
	}
	if err := resolveOverrides(cfg); err != nil {
		return err
	}
	if err := validateSchedule(*cfg, o); err != nil {
		return err
	}
	digest, err := selectionDigest(*cfg, o.FsyncExecution)
	if o.RequireDirectCTO {
		found := false
		for _, g := range cfg.Groups {
			if g.Mode != "attached" || len(g.Clients) != 2 {
				return fmt.Errorf("--cto-require-direct requires two attached mounts")
			}
			for _, id := range g.Cases {
				c, ok := g.LookupCase(id)
				if ok && c.Definition.Publication != nil {
					found = true
				}
			}
		}
		if !found {
			return fmt.Errorf("--cto-require-direct requires a CTO case")
		}
		cfg.CTOMode = attachedDirect
		digest = fmt.Sprintf("%x", sha256.Sum256([]byte(digest+"|attached-direct")))
	}
	if o.CTOMode == ctoAuto {
		cfg.CTOMode = o.CTOMode
		digest = fmt.Sprintf("%x", sha256.Sum256([]byte(digest+"|cto-mode=auto")))
	}
	if err != nil {
		return err
	}
	cfg.SelectionDigest = digest
	if o.ExpectedDigest != "" && o.ExpectedDigest != digest {
		return fmt.Errorf("selection changed since regression planning")
	}
	if o.Development != nil {
		pinDevProcesses(cfg, o.Development)
	}
	if o.ResumeTasks != nil {
		if o.ExpectedDigest == "" || o.FailedFrom != "" || o.Upgrade {
			return fmt.Errorf("invalid regression task selection")
		}
		if slices.ContainsFunc(o.ResumeTasks, func(t TaskRef) bool { return t.Slot != "" }) {
			bindJointReplay(cfg)
		}
		return narrowManaged(cfg, o.ResumeTasks)
	}
	if o.FailedFrom == "" {
		return nil
	}
	if o.Upgrade {
		return fmt.Errorf("--failed-from cannot upgrade the original environment")
	}
	path := o.FailedFrom
	if fi, e := os.Stat(path); filepath.Base(path) == path && (o.HistoryRoot != "" || os.IsNotExist(e) || e == nil && fi.IsDir()) {
		root := o.HistoryRoot
		if root == "" {
			root = cfg.OutputDir
		}
		path, err = report.FindRun(root, path)
		if err != nil {
			return err
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var previous report.Report
	if err = json.Unmarshal(raw, &previous); err != nil {
		return err
	}
	binaryHash, err := runnerBinaryDigest()
	if err != nil {
		return err
	}
	if previous.RunnerSHA256 != binaryHash {
		return fmt.Errorf("original runner binary differs from the current executable")
	}
	if previous.RunID == "" || previous.SelectionDigest != digest || previous.Seed != cfg.Seed {
		return fmt.Errorf("original selection, seed or effective configuration differs from report")
	}
	type key struct{ group, id string }
	wanted := map[key]bool{}
	seen := map[key]bool{}
	for _, r := range previous.Cases {
		k := key{r.GroupID, r.ID}
		if seen[k] {
			return fmt.Errorf("duplicate original task %s/%s", k.group, k.id)
		}
		seen[k] = true
		switch r.Status {
		case report.Fail, report.Error, report.Inconclusive, report.Blocked, report.Timeout, report.CancelledStatus:
			c, ok := cases.Lookup(r.ID)
			if !ok || r.CaseContractSHA256 != c.ContractDigest || r.CaseDefinitionSHA256 != c.DefinitionDigest {
				return fmt.Errorf("case %s definition or contract differs from report", r.ID)
			}
			wanted[k] = true
		case report.Pass, report.Observed:
			if err := evidence.Verdict(previous, r); err != nil {
				return fmt.Errorf("cannot exclude unverified %s/%s from replay: %w", r.GroupID, r.ID, err)
			}
		case report.Skip:
		default:
			return fmt.Errorf("unknown original task status %q", r.Status)
		}
	}
	if len(wanted) == 0 {
		return fmt.Errorf("report contains no failed or incomplete tasks")
	}
	slots := map[string]report.GroupResult{}
	for _, g := range previous.Groups {
		if _, duplicate := slots[g.GroupID]; duplicate {
			return fmt.Errorf("duplicate original batch %s", g.GroupID)
		}
		slots[g.GroupID] = g
	}
	bindJointReplay(cfg)
	var selected []environment.GroupSpec
	for _, g := range cfg.Groups {
		var ids []string
		for _, id := range g.Cases {
			k := key{g.ID, id}
			if wanted[k] {
				ids = append(ids, id)
				delete(wanted, k)
			}
		}
		if len(ids) == 0 {
			delete(cfg.Required, g.ID)
			delete(cfg.GroupCandidates, g.ID)
			delete(cfg.GroupSources, g.ID)
			delete(cfg.TaskSources, g.ID)
			continue
		}
		if candidates := cfg.GroupCandidates[g.ID]; len(candidates) > 0 {
			prior := slots[g.ID]
			unassigned := prior.SlotID == "" && prior.SessionID == "" && prior.PrepareCount == 0
			if unassigned && len(candidates) > 1 {
				return fmt.Errorf("original batch %s failed before a resource slot was assigned; cannot reproduce one of %d eligible slots", g.ID, len(candidates))
			}
			index := 0
			if !unassigned {
				index = slices.IndexFunc(candidates, func(c environment.GroupSpec) bool { return c.SlotID == prior.SlotID })
				if index < 0 {
					return fmt.Errorf("original resource slot %q unavailable for %s", prior.SlotID, g.ID)
				}
			}
			g = candidates[index]
			g.Cases = ids
			cfg.GroupCandidates[g.ID] = []environment.GroupSpec{g}
		}
		g.Cases = ids
		if original := cfg.TaskSources[g.ID]; len(original) > 0 {
			sources := make(map[string][]environment.GroupSource, len(ids))
			for _, id := range ids {
				sources[id] = original[id]
			}
			cfg.TaskSources[g.ID] = sources
		}
		selected = append(selected, g)
		cfg.Required[g.ID] = ids
	}
	if len(wanted) > 0 {
		return fmt.Errorf("report contains tasks outside the original selection")
	}
	cfg.Groups = selected
	cfg.ProfileExclusions = nil
	cfg.PriorReport = &previous
	cfg.ParentRun = previous.RunID
	return nil
}

// Revalidate evidence copied from the original Run before dispatching any Case.
// Managed mounts are recreated, so their new mount ID is expected to differ.
func verifyReplayResources(g environment.GroupSpec, prior report.Report, resources []environment.Resource, configs []report.ClientConfigEvidence) error {
	for _, res := range resources {
		if g.Mode == "attached" {
			matched := false
			for _, m := range prior.AttachedMounts {
				if m.GroupID == g.ID && m.Role == res.Role && m.Identity == res.Identity {
					matched = true
					break
				}
			}
			if !matched {
				return fmt.Errorf("original attached mount identity cannot be confirmed for %s", res.Role)
			}
		}
		for _, c := range prior.ClientConfigs {
			if c.GroupID != g.ID || c.Role != res.Role {
				continue
			}
			if c.BaseConfig != nil && (res.BaseConfig == nil || res.BaseConfig.SHA256 != c.BaseConfig.SHA256) {
				return fmt.Errorf("base configuration changed for %s", res.Role)
			}
			if g.Mode == "attached" && c.Snapshot != nil {
				if !slices.ContainsFunc(configs, func(now report.ClientConfigEvidence) bool {
					return now.Role == res.Role && now.Snapshot != nil && now.Snapshot.SHA256 == c.Snapshot.SHA256
				}) {
					return fmt.Errorf("attached configuration changed for %s", res.Role)
				}
			}
		}
	}
	return nil
}
