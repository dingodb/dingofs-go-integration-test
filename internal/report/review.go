package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Only project the evidence needed to explain the frozen release boundary.
type releaseExclusion struct {
	Case, Profile, Disposition, Unsupported string
}

type releaseView struct {
	Excluded    []releaseExclusion `json:"excluded,omitempty"`
	Diagnostics int                `json:"observations"`
	Gaps        int                `json:"unsupported"`
}

// A review selects results across saved runs without changing trend denominators.
type review struct {
	Matrix      string `json:",omitempty"`
	PlanName    string `json:",omitempty"`
	MissingExit bool   `json:",omitempty"`
	Scenarios   ScenarioSummary
	Release     *releaseView `json:",omitempty"`
	Executed    int
	Start       time.Time

	Name                 string
	Native               bool
	Environment, Problem string
	End                  time.Time
	Code, Unverified     int
	Tasks                []reviewTask
}

type reviewTask struct {
	ScenarioID                                        string
	Suite, Group, Known, Last                         string
	Batch                                             int
	Source, ID, Profile, First, Attempts, Detail, Run string
	Status                                            Status
	Number                                            int
}

func (h *History) loadReviews(root string, paths []string) {
	if len(paths) == 0 {
		return
	}
	type key struct{ run, id, profile string }
	index := make(map[key]*portalTask)
	for _, r := range h.Runs {
		for i := range r.portal.Tasks {
			t := &r.portal.Tasks[i]
			k := key{r.ID, t.ID, t.Profile}
			if _, found := index[k]; found {
				index[k] = nil
			} else {
				index[k] = t
			}
		}
	}
	for _, path := range paths {
		name, _ := filepath.Rel(root, filepath.Dir(path))
		v, err := readReview(path)
		if err == nil {
			v.Name = filepath.ToSlash(name)
			for i, item := range v.Tasks {
				if item.Run == "" && item.Status == Blocked {
					continue
				}
				c := index[key{item.Run, item.ID, item.Profile}]
				if c == nil {
					err = fmt.Errorf("第 %d 项与运行记录无法唯一匹配", i+1)
					break
				}
				v.Tasks[i].Number = c.Number
				if item.Status == Fail && len(c.Known) > 0 {
					v.Tasks[i].Known = c.Known[0]
				}
			}
		}
		if err != nil {
			h.Warnings = append(h.Warnings, name+" · 无法载入复核清单 · "+err.Error())
			continue
		}
		// Legacy CSV has no immutable scenario identities or verified attempt kinds.
		entries := make([]ScenarioEntry, len(v.Tasks))
		for i, t := range v.Tasks {
			history := strings.Split(t.Attempts, ">")
			last := strings.TrimSpace(history[len(history)-1])
			if last == "" {
				last = string(t.Status)
			}
			v.Tasks[i].Last = last
			e := ScenarioEntry{Case: t.ID, Profile: t.Profile, Verdict: t.Status, First: Status(t.First), Last: Status(last), Known: t.Known, Observation: t.Status == Observed}
			if c := index[key{t.Run, t.ID, t.Profile}]; c != nil {
				e.Observation = e.Observation || c.Observation
				for _, step := range c.Steps {
					if step.Start != 0 && step.Status != "NOT_RUN" && step.Status != "SKIP" {
						e.Executed = true
						break
					}
				}
			}
			entries[i] = e
		}
		v.Scenarios = SummarizeScenarios(entries)
		h.reviews = append(h.reviews, v)
	}
}

func readReview(path string) (review, error) {
	var v review
	f, err := os.Open(path)
	if err != nil {
		return v, err
	}
	defer f.Close()
	reader := csv.NewReader(f)
	header, err := reader.Read()
	if err != nil {
		return v, err
	}
	cols := map[string]int{}
	for i, name := range header {
		cols[strings.TrimPrefix(name, "\ufeff")] = i
	}
	for _, col := range []string{"source", "id", "profile", "status", "first", "history", "detail", "run_id"} {
		if _, ok := cols[col]; !ok {
			return v, fmt.Errorf("缺少列 %s", col)
		}
	}
	seen := map[[3]string]bool{}
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return v, err
		}
		item := reviewTask{Source: row[cols["source"]], ID: row[cols["id"]], Profile: row[cols["profile"]],
			Status: Status(row[cols["status"]]), First: row[cols["first"]], Attempts: row[cols["history"]], Detail: row[cols["detail"]], Run: row[cols["run_id"]]}
		k := [3]string{item.Source, item.ID, item.Profile}
		if seen[k] || item.Source == "" || item.ID == "" || item.Status == "" {
			return v, fmt.Errorf("第 %d 项重复或缺失标识", len(v.Tasks)+1)
		}
		seen[k] = true
		v.Tasks = append(v.Tasks, item)
	}
	if len(v.Tasks) == 0 {
		return v, fmt.Errorf("无复核任务")
	}
	return v, nil
}
