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
	ReviewedAt    string      `json:",omitempty"`
	Gate          *MatrixGate `json:",omitempty"`
	Resources     string      `json:",omitempty"`
	RecoveredAt   *time.Time  `json:",omitempty"`
	UnknownStarts int         `json:",omitempty"`
	MatrixRuns    []MatrixRun `json:",omitempty"`
	TestVerdict   string      `json:",omitempty"`
	MatrixVerdict string      `json:",omitempty"`
	Full          bool        `json:",omitempty"`
	Matrix        string      `json:",omitempty"`
	PlanName      string      `json:",omitempty"`
	SourceRuns    []string    `json:",omitempty"` // All matched runs of a complete legacy attempt log.
	MissingExit   bool        `json:",omitempty"`
	Scenarios     ScenarioSummary
	Release       *releaseView `json:",omitempty"`
	Executed      int
	Start         time.Time

	Name                 string
	Native               bool
	Environment, Problem string
	End                  time.Time
	Code, Unverified     int
	Tasks                []reviewTask
}

type reviewTask struct {
	Tracking                                          *FollowupRecord  `json:",omitempty"`
	Definition                                        string           `json:",omitempty"`
	Contract                                          string           `json:",omitempty"`
	Phase                                             string           `json:",omitempty"`
	Disposition                                       string           `json:",omitempty"`
	Execution                                         string           `json:",omitempty"`
	Followups                                         []MatrixFollowup `json:",omitempty"`
	ScenarioID                                        string
	Suite, Group, Known, Last                         string
	Batch                                             int
	Source, ID, Profile, First, Attempts, Detail, Run string
	Status                                            Status
	Number                                            int
	Starts                                            []portalStart // nil when the execution history cannot be verified
}

// Starts contain only executed results. Order follows the aggregate log across
// tasks. A missing or ambiguous child leaves the outcome without a detail link.
type portalStart struct {
	Order  int
	Kind   string
	Status Status
	Run    string `json:",omitempty"`
	Number int    `json:",omitempty"`
}

func (h *History) loadReviews(root string, paths []string) {
	if len(paths) == 0 {
		return
	}
	index := make(map[[3]string]*portalTask)
	runs := make(map[string]*HistoryRun, len(h.Runs))
	for i := range h.Runs {
		r := &h.Runs[i]
		runs[r.ID] = r
		for i := range r.portal.Tasks {
			t := &r.portal.Tasks[i]
			k := [3]string{r.ID, t.ID, t.Profile}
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
				c := index[[3]string{item.Run, item.ID, item.Profile}]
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
			if c := index[[3]string{t.Run, t.ID, t.Profile}]; c != nil {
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
		v.bindLegacyStarts(filepath.Join(filepath.Dir(path), "attempts.csv"), index)
		v.legacyWindow(runs)
		h.reviews = append(h.reviews, v)
	}
}

func reviewColumns(reader *csv.Reader, required ...string) (map[string]int, error) {
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}
	cols := map[string]int{}
	for i, name := range header {
		cols[strings.TrimPrefix(name, "\ufeff")] = i
	}
	for _, col := range required {
		if _, ok := cols[col]; !ok {
			return nil, fmt.Errorf("缺少列 %s", col)
		}
	}
	return cols, nil
}

// attempts.csv is optional evidence, never a source of verdicts or file paths.
// Bind only complete, ordered histories corroborated by the indexed runs.
func (v *review) bindLegacyStarts(path string, index map[[3]string]*portalTask) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	if opened, err := f.Stat(); err != nil || !os.SameFile(info, opened) {
		return
	}
	reader := csv.NewReader(f)
	cols, err := reviewColumns(reader, "selection", "id", "profile", "run_id", "instance", "status", "dispatched")
	if err != nil {
		return
	}
	type trail struct {
		task      *reviewTask
		remaining []string
		selected  bool
		starts    []portalStart
	}
	trails := map[[3]string]*trail{}
	for i := range v.Tasks {
		t := &v.Tasks[i]
		history := strings.Split(t.Attempts, ">")
		if t.Run != "" && strings.TrimSpace(history[0]) == t.First {
			trails[[3]string{t.Source, t.ID, t.Profile}] = &trail{task: t, remaining: history, starts: []portalStart{}}
		}
	}
	seen := map[[2]string]*trail{}
	matched := map[string]bool{}
	var sources []string
	for n := 1; ; n++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return
		}
		id, profile, run := row[cols["id"]], row[cols["profile"]], row[cols["run_id"]]
		a := trails[[3]string{row[cols["selection"]], id, profile}]
		if a == nil || a.starts == nil {
			continue
		}
		c := index[[3]string{run, id, profile}]
		status, dispatched := row[cols["status"]], row[cols["dispatched"]]
		if c == nil || len(a.remaining) == 0 || status != strings.TrimSpace(a.remaining[0]) ||
			string(c.Status) != status || c.Instance != row[cols["instance"]] || (c.Started && c.Instance == "") ||
			(dispatched != "0" && dispatched != "1") || c.Started != (dispatched == "1") {
			a.starts = nil
			continue
		}
		a.remaining = a.remaining[1:]
		if !matched[run] {
			matched[run] = true
			sources = append(sources, run)
		}
		if run == a.task.Run && c.Status == a.task.Status {
			a.selected = true
		}
		if c.Started {
			key := [2]string{run, c.Instance}
			if prev := seen[key]; prev != nil {
				prev.starts, a.starts = nil, nil
				continue
			}
			seen[key] = a
			a.starts = append(a.starts, portalStart{Order: n, Status: c.Status, Run: run, Number: c.Number})
		}
	}
	for _, a := range trails {
		if a.selected && len(a.remaining) == 0 {
			a.task.Starts = a.starts
		}
	}
	// Partial evidence is still useful per task, but cannot bound the review.
	for _, t := range v.Tasks {
		if t.Run == "" && t.Status == Blocked && t.Attempts == string(Blocked) {
			continue
		}
		if t.Starts == nil {
			return
		}
	}
	v.SourceRuns = sources
}

// Use the wall-clock span of all corroborated attempts, including earlier
// failures. Overlapping runs and gaps make summed durations misleading.
func (v *review) legacyWindow(runs map[string]*HistoryRun) {
	var start, end time.Time
	for _, id := range v.SourceRuns {
		r := runs[id]
		if r == nil || r.Start.IsZero() || r.At.IsZero() || r.At.Before(r.Start) {
			return
		}
		if start.IsZero() || r.Start.Before(start) {
			start = r.Start
		}
		if r.At.After(end) {
			end = r.At
		}
	}
	v.Start, v.End = start, end
}

func readReview(path string) (review, error) {
	var v review
	f, err := os.Open(path)
	if err != nil {
		return v, err
	}
	defer f.Close()
	reader := csv.NewReader(f)
	cols, err := reviewColumns(reader, "source", "id", "profile", "status", "first", "history", "detail", "run_id")
	if err != nil {
		return v, err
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
