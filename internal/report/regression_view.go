package report

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// v3 writes one aggregate report and separate child reports. Do not import
// state.json or follow the paths in the plan. Only use indexed child IDs.
var workerFile = regexp.MustCompile("^regression-[0-9a-f]{32}[.]json$")

func regressionReview(raw []byte) (review, bool) {
	var doc struct {
		ID         string    `json:"run_id"`
		End        time.Time `json:"finished_at"`
		Code       int       `json:"exit_code"`
		Problem    string    `json:"controller_error"`
		Unverified int       `json:"unverified_cleanups"`
		Plan       struct {
			Environment string `json:"environment_id"`
			Tasks       int
			Batches     []struct{ Suite string }
		}
		Tasks []struct {
			Batch                                             int
			Source, Case, Profile, Group, First, Last, Reason string
			Known                                             string `json:"known_issue"`
			Verdict                                           Status
		}
		Attempts []struct {
			Batch   int
			Run     string `json:"run_id"`
			Indices []int  `json:"task_indices"`
			Results []struct {
				Status Status
				Known  string `json:"known_issue"`
			}
		}
	}
	if json.Unmarshal(raw, &doc) != nil || doc.ID == "" || len(doc.Tasks) == 0 || doc.Plan.Tasks != len(doc.Tasks) || len(doc.Plan.Batches) == 0 {
		return review{}, false
	}
	v := review{Name: doc.ID, Native: true, Environment: doc.Plan.Environment, End: doc.End, Code: doc.Code, Problem: doc.Problem, Unverified: doc.Unverified}
	indices := map[int][]int{}
	for i, t := range doc.Tasks {
		if t.Batch < 1 || t.Batch > len(doc.Plan.Batches) || t.Case == "" || t.Verdict == "" {
			return review{}, false
		}
		indices[t.Batch] = append(indices[t.Batch], i)
		v.Tasks = append(v.Tasks, reviewTask{Source: t.Source, ID: t.Case, Profile: t.Profile, First: t.First, Last: t.Last, Detail: t.Reason, Status: t.Verdict, Suite: doc.Plan.Batches[t.Batch-1].Suite, Group: t.Group, Batch: t.Batch, Known: t.Known})
	}
	for _, a := range doc.Attempts {
		for i, result := range a.Results {
			if i >= len(a.Indices) || a.Indices[i] < 0 || a.Indices[i] >= len(indices[a.Batch]) {
				return review{}, false
			}
			t := &v.Tasks[indices[a.Batch][a.Indices[i]]]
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
	return v, true
}

func (h *History) bindRegressions() {
	runs := map[string]*portalRun{}
	for _, row := range h.Runs {
		runs[row.ID] = row.portal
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
					if t.Group == c.Group && t.ID == c.ID && t.Profile == c.Profile && t.Status == c.Status {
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
