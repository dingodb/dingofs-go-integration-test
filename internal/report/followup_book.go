package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// This supplemental review never replaces frozen results, steps or gate data.
type FollowupBook struct {
	MatrixID string
	AsOf     string
	Items    []FollowupItem
}
type FollowupItem struct {
	Run, ID, Profile, ScenarioID string
	Number                       int
	Status                       Status
	Proof                        *SemanticEvidence   `json:",omitempty"`
	Samples                      []ObservationSample `json:",omitempty"`
	Tracking                     *FollowupRecord     `json:",omitempty"`
}
type ObservationSample struct {
	Phase               string
	StartMillis, Millis float64
	Length              int
	Digest              string `json:",omitempty"`
}

type FollowupRecord struct {
	Ticket, Owner, Note, Acceptance string
	Retest, Result                  string
	Task                            int
	Resolution                      *Resolution `json:",omitempty"`
}
type Resolution struct {
	Run                           string
	Task                          int
	Reviewer, Date, Fix, Coverage string
}

// Validate checks the statement made by the reviewer. The portal separately
// checks that the referenced retest is still the latest matching execution.
func (a FollowupRecord) Validate(asOf string) error {
	if strings.TrimSpace(a.Ticket) == "" || (a.Result == "未复测" && (a.Retest != "" || a.Task != 0)) ||
		(a.Result != "未复测" && (!matrixID.MatchString(a.Retest) || a.Task < 1 || (a.Result != "PASS" && a.Result != "FAIL" && a.Result != "INCONCLUSIVE"))) {
		return fmt.Errorf("跟进记录缺少有效编号或复测引用")
	}
	if r := a.Resolution; r != nil {
		_, err := time.Parse(time.DateOnly, r.Date)
		if err != nil || r.Date > asOf || a.Result != "PASS" || r.Run != a.Retest || r.Task != a.Task ||
			strings.TrimSpace(r.Reviewer) == "" || strings.TrimSpace(r.Fix) == "" || strings.TrimSpace(r.Coverage) == "" {
			return fmt.Errorf("关闭记录必须关联通过的主复测并填写复核人、复核日期、修复依据及覆盖凭证")
		}
	}
	return nil
}

// CaptureFollowup retains only measured values missing from older snapshots.
// Callers must resolve the evidence directory from a trusted local archive.
func CaptureFollowup(r Report, dir string, n int) (FollowupItem, error) {
	if n < 1 || n > len(r.Cases) {
		return FollowupItem{}, fmt.Errorf("task out of range")
	}
	c := r.Cases[n-1]
	item := FollowupItem{Run: r.RunID, ID: c.ID, Number: n, ScenarioID: c.ScenarioID, Profile: c.EnvironmentProfile, Status: c.Status}
	var group GroupResult
	for _, g := range r.Groups {
		if g.GroupID == c.GroupID && g.SessionID == c.SessionID {
			group = g
			break
		}
	}
	item.Proof = semanticEvidence(c, group, dir)
	for _, o := range c.Observations {
		item.Samples = append(item.Samples, ObservationSample{o.Phase, millis(o.RoundStartedElapsed), millis(o.Elapsed), o.Length, o.Digest})
	}
	return item, nil
}

func (v *review) attachBook(book FollowupBook) error {
	if _, err := time.Parse("2006-01-02", book.AsOf); err != nil || !v.Full || book.MatrixID != v.Name {
		return fmt.Errorf("轮次不符")
	}
	sources := map[string]*portalRun{}
	for _, b := range v.MatrixRuns {
		sources[b.ID] = b.Snapshot
	}
	type key struct {
		run string
		n   int
	}
	tasks := map[key]*reviewTask{}
	for i, t := range v.Tasks {
		k := key{t.Run, t.Number}
		if _, ok := tasks[k]; ok {
			tasks[k] = nil
		} else {
			tasks[k] = &v.Tasks[i]
		}
	}
	tickets := map[string]bool{}
	matched := make([]*reviewTask, 0, len(book.Items))
	for _, x := range book.Items {
		k := key{x.Run, x.Number}
		t, r := tasks[k], sources[x.Run]
		if t == nil || r == nil || x.Number < 1 || x.Number > len(r.Tasks) || x.ID != t.ID || x.ScenarioID != t.ScenarioID || x.Profile != t.Profile || x.Status != t.Status {
			return fmt.Errorf("重复或不匹配的原始执行项")
		}
		delete(tasks, k)
		matched = append(matched, t)
		if a := x.Tracking; a != nil {
			if err := a.Validate(book.AsOf); err != nil {
				return err
			}
			ticket := strings.ToLower(a.Ticket)
			if tickets[ticket] {
				return fmt.Errorf("跟进编号重复")
			}
			tickets[ticket] = true
		}
		original := r.Tasks[x.Number-1].Observations
		if len(x.Samples) > 0 {
			if len(x.Samples) != len(original) {
				return fmt.Errorf("观测数量不匹配")
			}
			for j, s := range x.Samples {
				if s.Phase != original[j].Phase || s.Millis != original[j].Millis || s.StartMillis < 0 || s.Length < 0 {
					return fmt.Errorf("观测阶段不匹配")
				}
			}
		}
	}
	// All records must pass validation before any are attached.
	v.ReviewedAt = book.AsOf
	for i, x := range book.Items {
		matched[i].Tracking = x.Tracking
		raw := &sources[x.Run].Tasks[x.Number-1]
		if raw.Proof == nil {
			raw.Proof = x.Proof
		}
		for j, s := range x.Samples {
			o := &raw.Observations[j]
			if o.StartMillis == 0 {
				o.StartMillis = s.StartMillis
			}
			if o.Digest == "" && o.Length == 0 {
				o.Digest = s.Digest
				o.Length = s.Length
			}
		}
	}
	return nil
}

func (h *History) loadFollowupBooks(root string) {
	dir := filepath.Join(root, "report-reviews")
	st, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil || !st.IsDir() {
		h.Warnings = append(h.Warnings, "异常跟进目录不可用")
		return
	}
	for i := range h.reviews {
		v := &h.reviews[i]
		if !v.Full || !matrixID.MatchString(v.Name) {
			continue
		}
		file := filepath.Join(dir, v.Name+".json")
		info, err := os.Lstat(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
			h.Warnings = append(h.Warnings, "异常跟进文件不可用 · "+v.Name)
			continue
		}
		var book FollowupBook
		buf, err := os.ReadFile(file)
		if err == nil {
			err = json.Unmarshal(buf, &book)
		}
		if err == nil {
			err = v.attachBook(book)
		}
		if err != nil {
			h.Warnings = append(h.Warnings, "异常跟进记录未通过核对 · "+v.Name)
		}
	}
}
