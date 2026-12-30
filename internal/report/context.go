package report

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Context is an optional CI annotation, never an input to the verdict or
// resource selection. Measured versions are kept separately.
type Context struct {
	Source      ProfileSource     `json:"-" yaml:"-"`
	Version     int               `json:"version" yaml:"version"`
	Revision    string            `json:"revision,omitempty" yaml:"revision"`
	Branch      string            `json:"branch,omitempty" yaml:"branch"`
	BuiltAt     string            `json:"built_at,omitempty" yaml:"built_at"`
	Trigger     string            `json:"trigger,omitempty" yaml:"trigger"`
	Storage     string            `json:"storage,omitempty" yaml:"storage"`
	Filesystem  string            `json:"filesystem,omitempty" yaml:"filesystem"`
	Components  map[string]string `json:"components,omitempty" yaml:"components"`
	KnownIssues []KnownIssue      `json:"known_issues,omitempty" yaml:"known_issues"`
}

type KnownIssue struct {
	StepDetailPattern string `yaml:"step_detail_pattern" json:"step_detail_pattern,omitempty"`
	ObservationPhase  string `yaml:"observation_phase" json:"observation_phase,omitempty"`
	ObservationExists *bool  `yaml:"observation_exists" json:"observation_exists,omitempty"`
	MismatchPattern   string `yaml:"mismatch_pattern" json:"mismatch_pattern,omitempty"`
	Case              string `yaml:"case" json:"case"`
	Profile           string `yaml:"environment_profile" json:"environment_profile"`
	Step              string `yaml:"step" json:"step"`
	Check             string `yaml:"check" json:"check,omitempty"`
	Issue             string `yaml:"issue" json:"issue"`
	Reason            string `yaml:"reason" json:"reason"`
}

func LoadContext(path string) (*Context, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("report context exceeds 1 MiB")
	}
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	var v Context
	if err = d.Decode(&v); err != nil {
		return nil, err
	}
	if v.Version != 1 || d.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("expected a single version 1 report context")
	}
	for k, name := range v.Components {
		if strings.TrimSpace(k) == "" || strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("empty component or version")
		}
	}
	seen := map[[4]string]bool{}
	for n, rule := range v.KnownIssues {
		key := [4]string{rule.Case, rule.Profile, rule.Step, rule.Check}
		if seen[key] || strings.TrimSpace(rule.Case) == "" || strings.TrimSpace(rule.Profile) == "" || strings.TrimSpace(rule.Step) == "" || strings.TrimSpace(rule.Issue) == "" || strings.TrimSpace(rule.Reason) == "" {
			return nil, fmt.Errorf("known_issues[%d] requires a unique case, environment_profile, step and optional check, plus issue and reason", n)
		}
		if rule.ObservationPhase == "" && (rule.ObservationExists != nil || rule.MismatchPattern != "") {
			return nil, fmt.Errorf("known_issues[%d] requires observation_phase", n)
		}
		if _, err := regexp.Compile(rule.MismatchPattern); err != nil {
			return nil, fmt.Errorf("known_issues[%d] invalid mismatch_pattern: %w", n, err)
		}
		if _, err := regexp.Compile(rule.StepDetailPattern); err != nil {
			return nil, fmt.Errorf("known_issues[%d] invalid step_detail_pattern: %w", n, err)
		}
		seen[key] = true
	}
	v.Source = NewSource(path, data)
	return &v, nil
}

type IssueMatch struct {
	KnownIssue
	Group  string `json:"group_id"`
	Status Status `json:"status"`
}

func (r Report) Matches(c CaseResult) []IssueMatch {
	if r.Context == nil || (c.Status != Fail && c.Status != Pass) || r.unfinished() {
		return nil
	}
	var out []IssueMatch
	for _, rule := range r.Context.KnownIssues {
		if rule.Case != c.ID || rule.Profile != c.EnvironmentProfile {
			continue
		}
		if c.Status == Fail {
			if !rule.matchesObservation(c) {
				continue
			}
			first := c.Issue()
			if first.Step != rule.Step || (rule.Check != "" && first.Check != rule.Check) {
				continue
			}
		}
		for _, s := range c.StepExecutions {
			if s.ID != rule.Step || s.Status != string(c.Status) {
				continue
			}
			// The check detail may only be a boolean. Use the failing step's
			// diagnostic to distinguish regressions under the same check.
			if c.Status == Fail && rule.StepDetailPattern != "" {
				if ok, err := regexp.MatchString(rule.StepDetailPattern, s.Detail); err != nil || !ok {
					continue
				}
			}
			matched := rule.Check == ""
			for _, check := range s.Results {
				if check.Key == rule.Check && check.Passed == (c.Status == Pass) {
					matched = true
				}
			}
			if matched {
				out = append(out, IssueMatch{rule, c.GroupID, c.Status})
			}
			break
		}
	}
	return out
}

type VersionEvidence struct {
	Component string `json:"component"`
	Target    string `json:"target"`
	Version   string `json:"version"`
	Source    string `json:"source"`
}

func (r Report) Versions() []VersionEvidence {
	unique := map[VersionEvidence]bool{}
	var out []VersionEvidence
	add := func(kind, target, version, source string) {
		v := VersionEvidence{kind, target, strings.TrimSpace(version), source}
		if v.Version != "" && !unique[v] {
			unique[v] = true
			out = append(out, v)
		}
	}
	// An empty version on a queried endpoint is an explicit coverage gap.
	for _, v := range r.MDSVersions {
		if !unique[v] {
			unique[v] = true
			out = append(out, v)
		}
	}
	if r.Context != nil {
		for k, v := range r.Context.Components {
			add(k, "", v, "CI 声明")
		}
	}
	if p := r.Preparation; p != nil {
		kinds := map[string]string{}
		for _, c := range p.Spec.Components {
			kinds[c.ID] = c.Kind
		}
		if p.Before != nil {
			source := "准备前探测"
			if p.Status == "READY" && (p.Policy == "keep" || p.Spec.Server != nil) && p.After == nil {
				source = "环境实测"
			}
			for _, c := range p.Before.Components {
				add(kinds[c.ID], c.ID, c.Version, source)
			}
		}
		if p.After != nil {
			for _, c := range p.After.Components {
				add(kinds[c.ID], c.ID, c.Version, "准备后探测")
			}
		}
	}
	for _, c := range r.ClientConfigs {
		add("client", strings.TrimSpace(c.Host+" "+c.Role), c.Version, "启动程序 --version")
	}
	for _, c := range r.Cases {
		if ev := c.CachePath; ev != nil {
			add("client", c.GroupID, ev.Before.Version, "客户端指标")
			add("client", c.GroupID, ev.After.Version, "客户端指标")
		}
		if ev := c.LocalCachePath; ev != nil {
			add("client", c.GroupID, ev.After.Version, "客户端指标")
		}
		if ev := c.LocalWritePath; ev != nil {
			add("client", c.GroupID, ev.After.Version, "客户端指标")
		}
		if ev := c.WritePlacementPath; ev != nil {
			add("client", c.GroupID, ev.After.Version, "客户端指标")
		}
		if ev := c.ObjectReadPath; ev != nil {
			add("client", c.GroupID, ev.After.Version, "客户端指标")
		}
		if ev := c.ObjectWritePath; ev != nil {
			add("client", c.GroupID, ev.After.Version, "客户端指标")
		}
		for _, ev := range c.JointPhases {
			add("client", c.GroupID, ev.After.Read.Version, "客户端指标")
		}
		for _, read := range c.NodeReads {
			add("cache", read.Quiet.MemberID, read.Quiet.Version, "缓存成员指标")
			add("cache", read.Before.MemberID, read.Before.Version, "缓存成员指标")
			add("cache", read.After.MemberID, read.After.Version, "缓存成员指标")
		}
		if c.ServerFlush != nil {
			if s := c.ServerFlush.BeforeRestart; s != nil {
				add("cache", s.MemberID, s.Version, "缓存成员指标")
			}
			for _, s := range c.ServerFlush.Samples {
				add("cache", s.MemberID, s.Version, "缓存成员指标")
			}
		}
		if c.CacheSession != nil {
			for _, node := range c.CacheSession.Resources {
				for _, version := range node.BinaryVersions {
					add("cache", node.MemberID, version, "缓存进程 --version")
				}
				if s := node.NodeRead; s != nil {
					add("cache", s.MemberID, s.Version, "缓存成员指标")
				}
				if s := node.Flush; s != nil {
					add("cache", s.MemberID, s.Version, "缓存成员指标")
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Component != b.Component {
			return a.Component < b.Component
		}
		if a.Target != b.Target {
			return a.Target < b.Target
		}
		if a.Source != b.Source {
			return a.Source < b.Source
		}
		return a.Version < b.Version
	})
	return out
}

// A different final observation at the same step remains a new failure.
func (rule KnownIssue) matchesObservation(c CaseResult) bool {
	if rule.ObservationPhase == "" {
		return true
	}
	if len(c.Observations) == 0 {
		return false
	}
	o := c.Observations[len(c.Observations)-1]
	if o.Phase != rule.ObservationPhase || o.Errno != 0 {
		return false
	}
	if rule.ObservationExists != nil && (o.Exists == nil || *o.Exists != *rule.ObservationExists) {
		return false
	}
	if rule.MismatchPattern != "" {
		if len(o.PathMismatches) == 0 {
			return false
		}
		pattern, err := regexp.Compile(rule.MismatchPattern)
		if err != nil {
			return false
		}
		for _, m := range o.PathMismatches {
			if !pattern.MatchString(m) {
				return false
			}
		}
	}
	return true
}
