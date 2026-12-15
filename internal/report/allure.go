package report

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dingofs-test/internal/steptrace"
)

type allureField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type allureAttachment struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Source string `json:"source"`
}

type allureEntry struct {
	UUID        string             `json:"uuid,omitempty"`
	History     string             `json:"historyId,omitempty"`
	Name        string             `json:"name"`
	FullName    string             `json:"fullName,omitempty"`
	Description string             `json:"description,omitempty"`
	Status      string             `json:"status"`
	Details     map[string]string  `json:"statusDetails,omitempty"`
	Start       int64              `json:"start,omitempty"`
	Stop        int64              `json:"stop,omitempty"`
	Labels      []allureField      `json:"labels,omitempty"`
	Parameters  []allureField      `json:"parameters,omitempty"`
	Attachments []allureAttachment `json:"attachments,omitempty"`
	Steps       []*allureEntry     `json:"steps,omitempty"`
}

func allureStatus(status Status) string {
	switch status {
	case Pass:
		return "passed"
	case Fail:
		return "failed"
	case Skip, "NOT_RUN":
		return "skipped"
	default:
		return "broken"
	}
}

func (e *allureEntry) times(start, stop time.Time) {
	if !start.IsZero() {
		e.Start = start.UnixMilli()
	}
	if !stop.IsZero() {
		e.Stop = stop.UnixMilli()
	}
}

func (e *allureEntry) attach(dir, title, text string) error {
	if text == "" {
		return nil
	}
	// A bounded preview in Allure; report.json retains the full checks.
	const half = 2048
	if len(text) > half*2 {
		text = strings.ToValidUTF8(text[:half], "�") + "\n… 详见 report.json …\n" + strings.ToValidUTF8(text[len(text)-half:], "�")
	}
	name := fmt.Sprintf("%x-attachment.txt", sha256.Sum256([]byte(text)))
	if err := AtomicWrite(dir, name, []byte(text)); err != nil {
		return err
	}
	e.Attachments = append(e.Attachments, allureAttachment{title, "text/plain", name})
	return nil
}

func exportStep(dir string, s steptrace.Record, rules map[string]string) (*allureEntry, error) {
	e := &allureEntry{Name: s.ID + " " + s.Description, Status: allureStatus(Status(s.Status)), Parameters: []allureField{{"actor", s.Actor}, {"operation", s.Operation}, {"path", s.Path}}}
	e.times(s.StartedAt, s.At)
	var expected, actual []string
	for _, check := range s.Results {
		expected = append(expected, strings.TrimSpace(check.Key+" = "+check.Expected+" "+rules[check.Key]))
		actual = append(actual, fmt.Sprintf("%s = %s · passed=%t %s", check.Key, check.Actual, check.Passed, check.Detail))
		if !check.Passed && e.Status == "passed" {
			e.Status = "failed"
		}
	}
	if len(s.Results) == 0 {
		for _, key := range s.Checks {
			expected = append(expected, strings.TrimSpace(key+" "+rules[key]))
		}
	}
	actual = append(actual, helperEvidence(s.HelperEvents)...)
	if e.Status != "passed" {
		e.Details = map[string]string{"message": s.Status + " " + stepEvidence(s)}
	}
	for _, a := range []allureField{{"Operation", strings.TrimSpace(s.Actor + " " + s.Operation + " " + s.Path)}, {"Expected", strings.Join(expected, "\n")}, {"Actual Output", strings.Join(actual, "\n")}, {"Step Result", s.Status + " " + s.Detail}} {
		if err := e.attach(dir, a.Name, a.Value); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// WriteAllure exports into a new directory. Only run-local, already recorded
// data is rendered. No commands, plugin installations or server are required.
func WriteAllure(dir string, r Report) error {
	dir = filepath.Clean(dir)
	if _, err := os.Lstat(dir); err == nil {
		return fmt.Errorf("Allure output must be a new directory: %s", dir)
	} else if !os.IsNotExist(err) {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".allure-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	write := func(n int, e allureEntry) error {
		hash := sha256.Sum256([]byte(fmt.Sprintf("%s/%d", r.RunID, n)))
		e.UUID = fmt.Sprintf("%x", hash[:16])
		e.History = fmt.Sprintf("%x", sha256.Sum256([]byte(e.FullName)))
		b, err := json.MarshalIndent(e, "", "  ")
		if err != nil {
			return err
		}
		return AtomicWrite(tmp, e.UUID+"-result.json", b)
	}
	s := r.Summary()
	// Use fixed property names. Keep declarations and measurements separate
	// and prevent newlines or trailing backslashes from injecting properties.
	var env strings.Builder
	prop := func(key, value string) {
		if value != "" {
			line := strings.Join(strings.Fields(value), " ")
			fmt.Fprintf(&env, "%s=%s\n", key, strings.ReplaceAll(line, "\\", "\\\\"))
		}
	}
	prop("run_id", r.RunID)
	prop("run_name", r.RunName)
	prop("execution_id", r.ExecutionID)
	prop("run_type", r.RunType)
	if r.KeepReport {
		prop("keep_report", "true")
	}
	prop("environment", s.EnvironmentID)
	prop("scope", s.Scope)
	prop("verdict", s.Verdict)
	prop("revision", s.Revision)
	prop("branch", s.Branch)
	prop("runner_sha256", r.RunnerSHA256)
	if r.Context != nil {
		prop("build_time", r.Context.BuiltAt)
		prop("trigger", r.Context.Trigger)
		prop("filesystem", r.Context.Filesystem)
		prop("storage", r.Context.Storage)
	}
	for n, v := range s.Versions {
		prop(fmt.Sprintf("component.%d", n+1), strings.Join([]string{v.Component, v.Target, v.Version, v.Source}, " "))
	}
	if err := AtomicWrite(tmp, "environment.properties", []byte(env.String())); err != nil {
		return err
	}
	issueRecorded := false
	for i, c := range r.Cases {
		name := strings.TrimSpace(c.ID + " " + c.CaseName)
		e := allureEntry{Name: name, FullName: strings.Join([]string{s.EnvironmentID, c.Suite, c.GroupID, c.EnvironmentProfile, c.EnvironmentMode, c.ID, c.CaseContractSHA256}, "/"), Status: allureStatus(c.Status),
			Labels:     []allureField{{"parentSuite", s.EnvironmentID}, {"suite", c.Suite}, {"subSuite", c.EnvironmentProfile}, {"tag", c.GroupID}},
			Parameters: []allureField{{"run_id", r.RunID}, {"group", c.GroupID}, {"profile", c.EnvironmentProfile}, {"status", string(c.Status)}, {"revision", s.Revision}}}
		if c.DefinitionSnapshot != nil {
			e.Description = c.DefinitionSnapshot.Description
		}
		for _, m := range r.Matches(c) {
			e.Labels = append(e.Labels, allureField{"tag", m.Issue})
		}
		if c.Status != Pass {
			focus := c.Issue()
			e.Details = map[string]string{"message": strings.TrimSpace(string(c.Status) + " " + focus.Step + " " + focus.Check + " " + focus.Reason)}
		}
		nodes := map[string]*allureEntry{}
		var start, stop time.Time
		for _, step := range c.StepExecutions {
			child, err := exportStep(tmp, step, c.Expectations(step.ID))
			if err != nil {
				return err
			}
			// Parents must already exist. Forward references cannot form cycles.
			parent := nodes[step.ParentID]
			if parent == nil {
				parent = &e
			}
			parent.Steps = append(parent.Steps, child)
			if step.ID != "" {
				nodes[step.ID] = child
			}
			if !step.StartedAt.IsZero() && (start.IsZero() || step.StartedAt.Before(start)) {
				start = step.StartedAt
			}
			if step.At.After(stop) {
				stop = step.At
			}
		}
		e.times(start, stop)
		if e.Status == "broken" || e.Status == "failed" {
			issueRecorded = true
		}
		if err := write(i, e); err != nil {
			return err
		}
	}
	if len(s.Errors) > 0 || len(s.Gaps) > 0 || (s.Verdict != "PASS" && !issueRecorded) {
		e := allureEntry{Name: "运行与覆盖检查", FullName: "DingoFS.run.checks", Status: "broken", Details: map[string]string{"message": s.Line() + "\n" + strings.Join(s.Errors, "\n") + "\n" + strings.Join(s.Gaps, "\n")}}
		e.times(r.StartedAt, r.FinishedAt)
		if err := write(len(r.Cases), e); err != nil {
			return err
		}
	}
	return os.Rename(tmp, dir)
}
