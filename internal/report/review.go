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

// A reviewed full regression is a selection across several saved runs.
// Keep it separate from History.Runs and the original trend denominators.
type review struct {
	Name                 string
	Native               bool
	Environment, Problem string
	End                  time.Time
	Code, Unverified     int
	Tasks                []reviewTask
}

type reviewTask struct {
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
	index := make(map[key]int)
	for _, r := range h.Runs {
		for _, t := range r.portal.Tasks {
			k := key{r.ID, t.ID, t.Profile}
			if _, found := index[k]; found {
				index[k] = 0
			} else {
				index[k] = t.Number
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
				n := index[key{item.Run, item.ID, item.Profile}]
				if n == 0 {
					err = fmt.Errorf("第 %d 项与运行记录无法唯一匹配", i+1)
					break
				}
				v.Tasks[i].Number = n
			}
		}
		if err != nil {
			h.Warnings = append(h.Warnings, name+" · 无法载入复核清单 · "+err.Error())
			continue
		}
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
