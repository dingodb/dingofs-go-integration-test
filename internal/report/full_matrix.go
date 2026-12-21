package report

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"time"
)

// FullMatrix is a projection of a completed queue run. Its batch evidence
// stays under the original execution's directory, outside the history root.
type FullMatrix struct {
	Verdict, TestVerdict, Resources string
	RecoveredAt                     *time.Time `json:",omitempty"`
	Runs                            []MatrixRun
	ID, Label, Environment, Matrix  string
	Start, End                      time.Time
	Items                           []MatrixItem
	ScopeVerified, ArchivedScope    bool
}

// Snapshot is already redacted and separate from History.Runs. Adding these
// child runs to History.Runs would count the phases as independent tests.
type MatrixRun struct {
	ID       string
	Snapshot *portalRun `json:",omitempty"`
}

func (m *FullMatrix) AddRun(r Report) {
	p := portalSnapshot(r, r.Summary(), "")
	m.Runs = append(m.Runs, MatrixRun{ID: r.RunID, Snapshot: p})
}

type MatrixFollowup struct {
	Run    string
	Number int
	Status Status
	At     time.Time
}

type MatrixItem struct {
	Definition                                                        string `json:",omitempty"`
	Contract                                                          string `json:",omitempty"`
	Batch, Number                                                     int
	Source, Suite, Group, Profile, ID, ScenarioID, Phase, Run, Detail string
	Disposition                                                       string
	LedgerExecuted                                                    *bool `json:",omitempty"`
	Status                                                            Status
	Followups                                                         []MatrixFollowup `json:",omitempty"`
}

// Gate projects the frozen required set onto the retained results. This
// projection has no controller exit code and cannot grant release approval.
type MatrixGate struct {
	Verified, Archived                                                       bool
	Required, Passed, Failed, Inconclusive, Other, Observations, Unsupported int
}

func (g MatrixGate) Outstanding() int { return g.Required - g.Passed }
func (m FullMatrix) Gate() *MatrixGate {
	g := &MatrixGate{Verified: m.ScopeVerified, Archived: m.ArchivedScope}
	runs := map[string]*portalRun{}
	for _, b := range m.Runs {
		runs[b.ID] = b.Snapshot
	}
	for _, t := range m.Items {
		switch t.Disposition {
		case "required":
			g.Required++
			switch t.Status {
			case Pass:
				r := runs[t.Run]
				if r == nil || t.Number < 1 || t.Number > len(r.Tasks) || !r.Tasks[t.Number-1].Started {
					g.Other++
				} else {
					g.Passed++
				}
			case Fail:
				g.Failed++
			case Inconclusive:
				g.Inconclusive++
			default:
				g.Other++
			}
		case "observation":
			g.Observations++
		case "unsupported":
			g.Unsupported++
		default:
			g.Verified = false
		}
	}
	g.Verified = g.Verified && g.Required > 0
	return g
}

var matrixID = regexp.MustCompile("^[a-f0-9]{32}$")

func loadFullMatrix(path string) (review, error) {
	var m FullMatrix
	f, err := os.Open(path)
	if err != nil {
		return review{}, err
	}
	defer f.Close()
	if err = json.NewDecoder(f).Decode(&m); err != nil {
		return review{}, err
	}
	return m.view()
}

func (m FullMatrix) view() (review, error) {
	if !matrixID.MatchString(m.ID) || len(m.Items) == 0 || !m.End.After(m.Start) {
		return review{}, fmt.Errorf("全量汇总无效")
	}
	v := review{Full: true, MatrixRuns: m.Runs, MatrixVerdict: m.Verdict, TestVerdict: m.TestVerdict, Name: m.ID, PlanName: m.Label, Environment: m.Environment, Start: m.Start, End: m.End, Matrix: m.Matrix, Gate: m.Gate(), Resources: m.Resources, RecoveredAt: m.RecoveredAt}
	runs := map[string]*portalRun{}
	for _, b := range m.Runs {
		p := b.Snapshot
		if p == nil {
			continue
		} // pre-snapshot imports carry no step evidence
		if !matrixID.MatchString(b.ID) || p.S.RunID != b.ID || runs[b.ID] != nil {
			return review{}, fmt.Errorf("全量批次身份不一致")
		}
		p.DetailURL, p.URL = "", ""
		runs[b.ID] = p
	}
	entries := make([]ScenarioEntry, 0, len(m.Items))
	for _, t := range m.Items {
		if t.ID == "" || t.ScenarioID == "" || t.Status == "" || (t.Run != "" && (!matrixID.MatchString(t.Run) || t.Number < 1)) || (t.Run == "" && t.Status != Blocked) {
			return review{}, fmt.Errorf("全量结果项无效")
		}
		e := ScenarioEntry{ScenarioID: t.ScenarioID, Case: t.ID, Profile: t.Profile, Group: t.Group, Verdict: t.Status, Observation: t.Disposition == "observation" || t.Disposition == "" && t.Status == Observed}
		row := reviewTask{Definition: t.Definition, Contract: t.Contract, Batch: t.Batch, ID: t.ID, Source: t.Source, Group: t.Group, Profile: t.Profile, Suite: t.Suite, Status: t.Status, ScenarioID: t.ScenarioID, Detail: t.Detail, Run: t.Run, Number: t.Number, Phase: t.Phase, Disposition: t.Disposition, Followups: t.Followups, Execution: "unknown"}
		for _, a := range t.Followups {
			if !matrixID.MatchString(a.Run) || a.Number < 1 || a.At.Before(m.End) {
				return review{}, fmt.Errorf("专项复测记录无效")
			}
		}
		if r := runs[t.Run]; r != nil {
			if t.Number > len(r.Tasks) {
				return review{}, fmt.Errorf("全量任务序号无效")
			}
			c := r.Tasks[t.Number-1]
			if c.ID != t.ID || c.Profile != t.Profile || c.ScenarioID != t.ScenarioID || c.Status != t.Status || c.Number != t.Number {
				return review{}, fmt.Errorf("全量任务与证据不一致")
			}
			if len(c.Known) > 0 {
				e.Known = c.Known[0]
				row.Known = e.Known
			}
			if c.Started {
				if t.LedgerExecuted != nil && !*t.LedgerExecuted {
					return review{}, fmt.Errorf("清单与步骤启动证据冲突 %s", t.ID)
				}
				row.Execution = "started"
				e.Executed = true
				kind := r.S.AttemptKind
				if kind == "" {
					kind = "initial"
				}
				e.Started(kind)
				v.Executed++
				row.Starts = []portalStart{{Order: len(entries) + 1, Kind: kind, Run: t.Run, Number: t.Number, Status: t.Status}}
			}
		}
		if t.LedgerExecuted != nil && !*t.LedgerExecuted && t.Status == Blocked {
			row.Execution = "not-started"
			row.Starts = []portalStart{}
		}
		if row.Execution == "unknown" {
			v.UnknownStarts++
		}
		entries = append(entries, e)
		v.Tasks = append(v.Tasks, row)
	}
	v.Scenarios = SummarizeScenarios(entries)
	return v, nil
}
