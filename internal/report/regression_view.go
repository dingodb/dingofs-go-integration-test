package report

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// v3 writes one aggregate report and separate child reports. Do not import
// state.json or follow the paths in the plan. Only use indexed child IDs.
var workerFile = regexp.MustCompile("^regression-[0-9a-f]{32}[.]json$")

func regressionReview(raw []byte) (review, bool) {
	var doc struct {
		Start      time.Time `json:"started_at"`
		Executed   int       `json:"executed_tasks"`
		ID         string    `json:"run_id"`
		End        time.Time `json:"finished_at"`
		Code       *int      `json:"exit_code"`
		Problem    string    `json:"controller_error"`
		Unverified int       `json:"unverified_cleanups"`
		Plan       struct {
			Matrix      string       `json:"matrix_sha256"`
			RunFile     string       `json:"run_file"`
			Release     *releaseView `json:"release"`
			Environment string       `json:"environment_id"`
			Tasks       int
			Batches     []struct {
				Suite string
				Tasks []struct{ Disposition string }
			}
		}
		Tasks []struct {
			Batch                                             int
			Source, Case, Profile, Group, First, Last, Reason string
			ScenarioID                                        string `json:"scenario_id"`
			Observation, Executed                             bool
			Known                                             string `json:"known_issue"`
			Verdict                                           Status
		}
		Attempts []struct {
			Kind    string
			Batch   int
			Run     string `json:"run_id"`
			Indices []int  `json:"task_indices"`
			Results []struct {
				Status   Status
				Executed bool
				Known    string `json:"known_issue"`
			}
		}
	}
	if json.Unmarshal(raw, &doc) != nil || doc.ID == "" || len(doc.Tasks) == 0 || doc.Plan.Tasks != len(doc.Tasks) || len(doc.Plan.Batches) == 0 {
		return review{}, false
	}
	v := review{Release: doc.Plan.Release, Executed: doc.Executed, Start: doc.Start, Name: doc.ID, Native: true, Environment: doc.Plan.Environment, End: doc.End, MissingExit: doc.Code == nil, Problem: doc.Problem, Unverified: doc.Unverified}
	if doc.Code != nil {
		v.Code = *doc.Code
	}
	if doc.Plan.RunFile != "" {
		v.PlanName = filepath.Base(doc.Plan.RunFile)
	}
	if len(doc.Plan.Matrix) == 64 && shortID.MatchString(doc.Plan.Matrix[:8]) {
		v.Matrix = doc.Plan.Matrix[:8]
	}
	indices := map[int][]int{}
	entries := make([]ScenarioEntry, len(doc.Tasks))
	for i, t := range doc.Tasks {
		if t.Batch < 1 || t.Batch > len(doc.Plan.Batches) || t.Case == "" || t.Verdict == "" {
			return review{}, false
		}
		batch := doc.Plan.Batches[t.Batch-1]
		obs := t.Observation || t.Verdict == Observed
		if j := len(indices[t.Batch]); j < len(batch.Tasks) && batch.Tasks[j].Disposition != "" {
			obs = batch.Tasks[j].Disposition == "observation"
		}
		entries[i] = ScenarioEntry{ScenarioID: t.ScenarioID, Case: t.Case, Profile: t.Profile, Group: t.Group, Verdict: t.Verdict, First: Status(t.First), Last: Status(t.Last), Known: t.Known, Observation: obs, Executed: t.Executed}
		indices[t.Batch] = append(indices[t.Batch], i)
		v.Tasks = append(v.Tasks, reviewTask{ScenarioID: t.ScenarioID, Source: t.Source, ID: t.Case, Profile: t.Profile, First: t.First, Last: t.Last, Detail: t.Reason, Status: t.Verdict, Suite: doc.Plan.Batches[t.Batch-1].Suite, Group: t.Group, Batch: t.Batch, Known: t.Known})
	}
	for _, a := range doc.Attempts {
		for i, result := range a.Results {
			if i >= len(a.Indices) || a.Indices[i] < 0 || a.Indices[i] >= len(indices[a.Batch]) {
				return review{}, false
			}
			idx := indices[a.Batch][a.Indices[i]]
			if result.Executed {
				entries[idx].Started(a.Kind)
			}
			t := &v.Tasks[idx]
			if t.Attempts != "" {
				t.Attempts += " → "
			}
			t.Attempts += string(result.Status)
			// A retry may pass while the retained assertion failure still controls release.
			if result.Status == t.Status && result.Known == t.Known {
				t.Run = a.Run
			}
		}
	}
	v.Scenarios = SummarizeScenarios(entries)
	return v, true
}

func (h *History) bindRegressions() {
	runs := map[string]*portalRun{}
	plans := make(map[string]bool)
	for _, v := range h.reviews {
		if v.Native {
			plans[v.Name] = true
		}
	}
	for i := range h.Runs {
		row := &h.Runs[i]
		runs[row.ID] = row.portal
		// A child may have suite scope but represent only part of the frozen
		// plan. Keep its evidence, without letting retries advance a baseline.
		if row.AttemptKind != "" || (row.Batch > 0 && plans[row.ExecutionID]) {
			row.RegressionChild = true
			row.series = ""
		}
	}
	for i := range h.reviews {
		v := &h.reviews[i]
		if !v.Native {
			continue
		}
		missing := 0
		for j := range v.Tasks {
			t := &v.Tasks[j]
			if t.Run == "" {
				continue
			}
			r := runs[t.Run]
			if r != nil && r.S.ExecutionID == v.Name && r.S.Batch == t.Batch {
				for _, c := range r.Tasks {
					if (t.ScenarioID == "" || t.ScenarioID == c.ScenarioID) && t.Group == c.Group && t.ID == c.ID && t.Profile == c.Profile && t.Status == c.Status {
						if t.Number != 0 {
							t.Number = 0
							break
						}
						t.Number = c.Number
					}
				}
			}
			if t.Number == 0 {
				missing++
				t.Run = ""
			}
		}
		if missing != 0 {
			h.Warnings = append(h.Warnings, fmt.Sprintf("%s · %d 项无法匹配子报告，仅显示调度结果", strings.TrimSpace(v.Name), missing))
		}
	}
}
