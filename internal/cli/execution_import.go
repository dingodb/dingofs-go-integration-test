package cli

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"dingofs-test/internal/regression"
	"dingofs-test/internal/report"
)

// Only import workspace-local evidence. Never follow links from exported
// reports into arbitrary files, mountpoints or a nested source checkout.
func archivedPathAllowed(path string) bool {
	p := filepath.Clean(path)
	if !filepath.IsLocal(p) || !(strings.HasPrefix(p, "output/") || strings.HasPrefix(p, "results/")) {
		return false
	}
	real, err := filepath.EvalSymlinks(p)
	return err == nil && real == p
}
func oldReports() ([]string, error) {
	var paths []string
	mounts := map[string]bool{}
	if data, e := os.ReadFile("/proc/self/mountinfo"); e == nil {
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) > 4 {
				mounts[strings.ReplaceAll(fields[4], "\\040", " ")] = true
			}
		}
	}
	for _, root := range []string{"output", "results"} {
		if _, err := os.Lstat(root); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				abs, _ := filepath.Abs(path)
				if mounts[abs] || strings.HasPrefix(d.Name(), ".") || oneOf(d.Name(), "mount", "cache", "environment-locks", "by-name", "node_modules", "vendor") || path == executionRoot || path == "output/latest" || path == "output/full-matrix" {
					return filepath.SkipDir
				}
				if _, e := os.Lstat(filepath.Join(path, "go.mod")); e == nil {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Name() == "report.json" && d.Type().IsRegular() {
				paths = append(paths, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return paths, nil
}

type controllerReport struct {
	regression.Summary
	Plan     regression.Plan      `json:"plan"`
	Start    time.Time            `json:"started_at"`
	End      time.Time            `json:"finished_at"`
	Attempts []regression.Attempt `json:"attempts"`
}

func importExecutions(log io.Writer) error {
	paths, err := oldReports()
	if err != nil {
		return err
	}
	rows, err := executionList()
	if err != nil {
		return err
	}
	// Legacy evidence remains read-only. Exclude only individually audited,
	// empty self-test checkpoints, never all blocked runs.
	var excluded []string
	if err := readRecord("output/.index/excluded-legacy-devtest.json", &excluded); err != nil && !os.IsNotExist(err) {
		return err
	}
	excludedIDs := map[string]bool{}
	for _, id := range excluded {
		excludedIDs[id] = true
	}
	known := map[string]bool{}
	refresh := map[string]executionSummary{}
	for _, r := range rows {
		if r.Kind != "full-matrix" && r.Imported && (r.Finished.IsZero() || r.Kind == "regression" || len(r.Runs) < r.Planned) {
			refresh[r.ID] = r
		} else {
			known[r.ID] = true
		}
	}
	active, err := activeExecutions()
	if err != nil {
		return err
	}
	for _, s := range active {
		if s.State == "RUNNING" {
			known[s.ID] = true
		}
	}
	imported := map[string]*executionRecord{}
	owned := map[string]string{}
	aliases := knownTargets()
	norm := func(name string) string {
		name = canonicalTargetID(name)
		for id, k := range aliases {
			if k == name {
				return id
			}
		}
		return name
	}
	var skipped int
	// Controllers have final coverage and retry decisions. Read them before
	// standalone reports. Child reports are never counted as new executions.
	for _, p := range paths {
		dir := filepath.Dir(p)
		base := filepath.Base(filepath.Dir(dir))
		if !oneOf(base, "devtest", "regressions") {
			continue
		}
		id := filepath.Base(dir)
		if !clientRunID.MatchString(id) || known[id] {
			continue
		}
		x := &executionRecord{}
		if base == "devtest" {
			var d devExecution
			if err := readRecord(p, &d); err != nil || d.ID != id || d.Started.IsZero() {
				skipped++
				continue
			}
			if excludedIDs[id] && dir == filepath.Join(legacyDevRoot, id) && d.State == "BLOCKED" && len(d.Batches) == 0 {
				continue
			}
			x.executionSummary = freshSummary(id, "devtest", d.Started)
			x.Imported = true
			x.Finished = d.Finished
			x.dev(&d, dir)
			x.Code = d.ExitCode
			if x.Code == 0 && d.State != "PASS" {
				x.Code = 3
			}
		} else {
			var r controllerReport
			if err := readRecord(p, &r); err != nil || r.RunID != id || r.Start.IsZero() {
				skipped++
				continue
			}
			if previous, ok := refresh[id]; ok && previous.Kind == "regression" && !r.End.IsZero() && previous.Finished.Equal(r.End) {
				known[id] = true
				continue
			}
			x.executionSummary = freshSummary(id, "regression", r.Start)
			x.Imported = true
			x.Finished = r.End
			x.regressionSummary(r.Summary, r.Plan, r.Attempts, dir)
			x.Code = r.ExitCode
		}
		st, _ := os.Lstat(p)
		if st != nil {
			x.UID = int(st.Sys().(*syscall.Stat_t).Uid)
		}
		for _, run := range x.Runs {
			owned[run] = id
		}
		imported[id] = x
		known[id] = true
	}
	for _, p := range paths {
		dir := filepath.Dir(p)
		if oneOf(filepath.Base(filepath.Dir(dir)), "devtest", "regressions") {
			continue
		}
		if _, ok := owned[filepath.Base(dir)]; ok {
			continue
		}
		var m struct {
			ID string `json:"execution_id"`
		}
		if readRecord(filepath.Join(dir, "manifest.json"), &m) == nil && known[m.ID] {
			continue
		}
		var r report.Report
		if err := readRecord(p, &r); err != nil || !clientRunID.MatchString(r.RunID) || r.FinishedAt.IsZero() || r.StartedAt.IsZero() {
			skipped++
			continue
		}
		id := r.ExecutionID
		if id == "" {
			id = r.RunID
		}
		if known[id] || !clientRunID.MatchString(id) {
			continue
		}
		if _, ok := owned[r.RunID]; ok {
			continue
		}
		x := imported[id]
		if x == nil {
			x = &executionRecord{executionSummary: freshSummary(id, "suite", r.StartedAt)}
			x.Imported = true
			if r.RunType == "dev" {
				x.Type = "devtest"
			}
			if r.SelectionScope == "run-file" || r.Batches > 1 {
				x.Scope = "run"
			} else if r.SuiteFilters != nil && (r.SuiteFilters.Case != "" || len(r.SuiteFilters.BusinessCases) > 0) {
				x.Scope = "case"
			}
			if st, e := os.Lstat(p); e == nil {
				x.UID = int(st.Sys().(*syscall.Stat_t).Uid)
			}
			imported[id] = x
		}
		if r.StartedAt.Before(x.Started) {
			x.Started = r.StartedAt
		}
		if r.FinishedAt.After(x.Finished) {
			x.Finished = r.FinishedAt
		}
		x.add(r, p)
		owned[r.RunID] = id
		code := r.ExitCode()
		if code == 130 || x.Code != 130 && (code == 2 || x.Code != 2 && (code == 1 || x.Code == 0)) {
			x.Code = code
		}
	}
	return withCatalogLock(func() error {
		current, e := executionList()
		if e != nil {
			return e
		}
		for _, s := range current {
			before, ok := refresh[s.ID]
			if ok && s.Imported && s.Page == before.Page && s.Finished.Equal(before.Finished) {
				if x := imported[s.ID]; x != nil {
					if x.Kind == "suite" && len(x.Runs) < len(s.Runs) {
						delete(imported, s.ID)
						continue
					}
					x.Page = s.Page
				}
				continue
			}
			delete(imported, s.ID)
		}
		for _, x := range imported {
			for i, v := range x.Targets {
				x.Targets[i] = norm(v)
			}
			if x.Name == "" {
				x.Name = x.Kind
			}
			slices.SortStableFunc(x.Batches, func(a, b executionBatch) int { return a.Number - b.Number })
			if x.Kind == "suite" && len(x.Batches) < x.Planned {
				x.Finished = time.Time{}
				x.problem("仅找到部分批次，缺少整次执行的结束记录")
			}
			x.conclude(x.Code)
			if err := x.write(); err != nil {
				return err
			}
		}
		fmt.Fprintf(log, "扫描 %d 份原始报告，补录或更新 %d 次执行，未结束的独立批次或格式不支持 %d 份。原始报告保持不变。\n", len(paths), len(imported), skipped)
		return refreshExecutionIndex()
	})
}
