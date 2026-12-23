package report

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const historyGenerator = "dingofs-test-runner-report/v1"

type History struct {
	ExecutionIndex bool `json:"-"`
	DailyLink      bool `json:"-"`
	reviews        []review
	Generator      string        `json:"generator"`
	GeneratedAt    time.Time     `json:"generated_at"`
	Runs           []HistoryRun  `json:"runs"`
	Archive        Window        `json:"archive"`
	Week           Window        `json:"last_7_days"`
	Month          Window        `json:"last_30_days"`
	ByDay          []Window      `json:"by_day"`
	Failures       []FailureRate `json:"failures"`
	Warnings       []string      `json:"warnings,omitempty"`
	Archives       []string      `json:"archives,omitempty"`
}
type Window struct {
	Day    string `json:"day,omitempty"`
	Runs   int    `json:"runs"`
	Passed int    `json:"passed"`
	Failed int    `json:"failed"`
	Other  int    `json:"other"`
}

type HistoryRun struct {
	portal          *portalRun
	RegressionChild bool `json:"regression_child,omitempty"`
	RunInfo
	Migrated    bool      `json:"migrated,omitempty"`
	ClientMode  string    `json:"client_mode,omitempty"`
	Start       time.Time `json:"started_at,omitzero"`
	reportPath  string
	ID          string    `json:"run_id"`
	Parent      string    `json:"parent_run,omitempty"`
	At          time.Time `json:"finished_at,omitzero"`
	Environment string    `json:"environment"`
	Suite       string    `json:"suite"`
	Scope       string    `json:"scope"`
	Selection   string    `json:"selection_digest,omitempty"`
	Revision    string    `json:"revision,omitempty"`
	Branch      string    `json:"branch,omitempty"`
	Verdict     string    `json:"verdict"`
	URL         string    `json:"url"`
	Tasks       int       `json:"tasks"`
	Passed      int       `json:"passed"`
	Latest      bool      `json:"latest,omitempty"`
	Baseline    string    `json:"compared_to,omitempty"`
	Compared    int       `json:"compared_tasks"`
	New         []string  `json:"new_failures,omitempty"`
	Persistent  []string  `json:"persistent_failures,omitempty"`
	Recovered   []string  `json:"recovered,omitempty"`
	Problems    []string  `json:"problem_tasks,omitempty"`
	Format      string    `json:"format"`
	Known       int       `json:"known_failures"`
	series      string
	tasks       map[taskKey]Status
}

type taskKey struct{ Group, Case, Profile, Mode, Definition, Contract string }

func (k taskKey) name() string { return strings.Join([]string{k.Group, k.Profile, k.Case}, " / ") }

type FailureRate struct {
	Environment string `json:"environment"`
	Suite       string `json:"suite"`
	Branch      string `json:"branch,omitempty"`
	Selection   string `json:"selection_digest"`
	Task        string `json:"task"`
	Samples     int    `json:"samples"`
	Failures    int    `json:"failures"`
	Changes     int    `json:"pass_fail_transitions"`
	LastFailure string `json:"last_failure"`
	last        Status
}

func historyRow(r Report, s Summary, link string) HistoryRun {
	h := HistoryRun{RunInfo: r.RunInfo, Start: r.StartedAt, ID: r.RunID, Parent: r.ParentRun, At: r.FinishedAt, Environment: s.EnvironmentID, Suite: s.Suite, Scope: s.Scope, Revision: s.Revision, Branch: s.Branch, Verdict: s.Verdict, URL: link, Tasks: s.Tasks, Passed: s.Statuses["PASS"]}
	if h.Environment == "" {
		h.Environment = r.RunEnvironment
	}
	h.ClientMode = r.Environment["kind"]
	h.Selection = r.SelectionDigest
	h.Format = strings.ToUpper(strings.TrimPrefix(filepath.Ext(link), "."))
	for _, issue := range s.Issues {
		if issue.Status == Skip || issue.Status == Observed {
			continue
		}
		parts := []string{string(issue.Status), issue.Group, issue.Profile, issue.Case, issue.Step, issue.Check}
		h.Problems = append(h.Problems, strings.Join(strings.Fields(strings.Join(parts, " ")), " · "))
	}
	if h.Environment == "" && r.EnvironmentSource != nil {
		h.Environment = filepath.Base(r.EnvironmentSource.Path)
	}
	if h.Environment == "" {
		h.Environment = r.Environment["kind"]
	}
	if r.SuiteSource != nil {
		h.Suite = strings.TrimSpace(filepath.Base(r.SuiteSource.Path) + " " + h.Suite)
	}
	matched := make(map[[2]string]bool)
	for _, v := range s.IssueMatches {
		if v.Status == Fail {
			matched[[2]string{v.Group, v.Case}] = true
		}
	}
	h.Known = len(matched)
	// Compare whole, finalized selections only. A local mount probe or a
	// successful subset rerun must not update the integration baseline.
	if !r.fullSelection() || r.ParentRun != "" || r.SelectionDigest == "" || h.At.IsZero() || s.EnvironmentID == "" {
		return h
	}
	h.series = fmt.Sprintf("%q/%q/%q/%q/%q/%d/%t", h.Environment, h.Suite, h.Scope, h.Branch, r.SelectionDigest, r.Seed, r.StrictCoverage)
	h.tasks = map[taskKey]Status{}
	for _, c := range r.Cases {
		if c.CaseDefinitionSHA256 == "" || c.CaseContractSHA256 == "" {
			continue
		}
		k := taskKey{c.GroupID, c.ID, c.EnvironmentProfile, c.EnvironmentMode, c.CaseDefinitionSHA256, c.CaseContractSHA256}
		if _, ok := h.tasks[k]; ok {
			h.tasks[k] = Inconclusive
		} else {
			h.tasks[k] = c.Status
		}
	}
	return h
}

func (w *Window) add(run HistoryRun) {
	w.Runs++
	switch run.Verdict {
	case "PASS":
		w.Passed++
	case "FAIL":
		w.Failed++
	default:
		w.Other++
	}
}

func (h *History) aggregate() {
	sort.Slice(h.Runs, func(i, j int) bool {
		a, b := h.Runs[i], h.Runs[j]
		if a.At.Equal(b.At) {
			return a.ID < b.ID
		}
		return a.At.Before(b.At)
	})
	day := h.GeneratedAt.UTC().Truncate(24 * time.Hour)
	for n := 29; n >= 0; n-- {
		h.ByDay = append(h.ByDay, Window{Day: day.AddDate(0, 0, -n).Format("2006-01-02")})
	}
	last := map[string]*HistoryRun{}
	type key struct {
		series string
		task   taskKey
	}
	rates := map[key]*FailureRate{}
	for n := range h.Runs {
		curr := &h.Runs[n]
		h.Archive.add(*curr)
		if curr.series == "" || curr.At.After(h.GeneratedAt) {
			continue
		}
		age := int(day.Sub(curr.At.UTC().Truncate(24*time.Hour)) / (24 * time.Hour))
		if age < 30 {
			h.Month.add(*curr)
			h.ByDay[29-age].add(*curr)
			if age < 7 {
				h.Week.add(*curr)
			}
		}
		prev := last[curr.series]
		if prev != nil {
			prev.Latest = false
		}
		curr.Latest = true
		last[curr.series] = curr
		for k, status := range curr.tasks {
			if status != Pass && status != Fail {
				continue
			}
			if age < 30 {
				rk := key{curr.series, k}
				f := rates[rk]
				if f == nil {
					f = &FailureRate{Environment: curr.Environment, Suite: curr.Suite, Task: k.name(), Branch: curr.Branch, Selection: curr.Selection}
					rates[rk] = f
				}
				f.Samples++
				if status == Fail {
					f.Failures++
					f.LastFailure = curr.ID
				}
				if f.last != "" && f.last != status {
					f.Changes++
				}
				f.last = status
			}
			if prev == nil || !prev.At.Before(curr.At) {
				continue
			}
			prior := prev.tasks[k]
			if prior != Pass && prior != Fail {
				continue
			}
			curr.Baseline = prev.ID
			curr.Compared++
			switch {
			case status == Fail && prior == Pass:
				curr.New = append(curr.New, k.name())
			case status == Fail && prior == Fail:
				curr.Persistent = append(curr.Persistent, k.name())
			case status == Pass && prior == Fail:
				curr.Recovered = append(curr.Recovered, k.name())
			}
		}
		sort.Strings(curr.New)
		sort.Strings(curr.Persistent)
		sort.Strings(curr.Recovered)
	}
	for _, f := range rates {
		if f.Failures > 0 {
			h.Failures = append(h.Failures, *f)
		}
	}
	sort.Slice(h.Failures, func(i, j int) bool {
		a, b := h.Failures[i], h.Failures[j]
		if a.Failures != b.Failures {
			return a.Failures > b.Failures
		}
		if a.Changes != b.Changes {
			return a.Changes > b.Changes
		}
		if a.Selection != b.Selection {
			return a.Selection < b.Selection
		}
		if a.LastFailure != b.LastFailure {
			return a.LastFailure < b.LastFailure
		}
		return a.Task < b.Task
	})
	for i, j := 0, len(h.Runs)-1; i < j; i, j = i+1, j-1 {
		h.Runs[i], h.Runs[j] = h.Runs[j], h.Runs[i]
	}
}

var archiveName = regexp.MustCompile(`^(experiments|legacy-[0-9]{8}|retention-[0-9]{8}-[0-9]{6})$`)

// Old reports have no run name or start time. Only import display metadata
// bound to this exact report and its recorded lock owner. Leave the original
// verdict, completion time, coverage and replay checks untouched.
func (row *HistoryRun) loadLegacyName(dir string, hash [32]byte, r Report) {
	lock := r.EnvironmentLock
	if row.RunName != "" || !row.Start.IsZero() || lock == nil || lock.Owner.RunID != row.ID ||
		lock.Owner.Started.IsZero() || filepath.Base(dir) != row.ID || len(row.ID) != 32 || !shortID.MatchString(row.ID) {
		return
	}
	path := filepath.Join(dir, "manifest.json")
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() || fi.Size() > 1<<20 {
		return
	}
	var m struct {
		RunInfo
		ID   string `json:"run_id"`
		From string `json:"migrated_from"`
		Hash string `json:"report_sha256"`
	}
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &m) != nil {
		return
	}
	m.NormalizeLegacyType()
	if m.ID != row.ID || m.From == "" ||
		m.Hash != fmt.Sprintf("%x", hash) || m.RunEnvironment != lock.EnvironmentID ||
		!ValidRunType(m.RunType) || !ValidLabel(m.RunLabel) || m.RunName != m.Name(lock.Owner.Started, row.ID[:8]) {
		return
	}
	row.RunInfo, row.Start, row.Migrated = m.RunInfo, lock.Owner.Started, true
}

// List committed batches only. The evidence stays outside the active statistics.
func archiveLinks(root string) []string {
	dir := filepath.Join(root, ".archive")
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var links []string
	for _, entry := range entries {
		if !entry.IsDir() || !archiveName.MatchString(entry.Name()) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		page, pErr := os.Lstat(filepath.Join(path, "index.html"))
		sums, sErr := os.Lstat(filepath.Join(path, "SHA256SUMS"))
		if pErr == nil && page.Mode().IsRegular() && sErr == nil && sums.Mode().IsRegular() {
			links = append(links, entry.Name())
		}
	}
	return links
}

// ScanHistory indexes existing results in place. Discard conflicting IDs;
// reports may have been copied into several CI artifact directories.
func ScanHistory(root string, now time.Time) (History, error) {
	h := History{Generator: historyGenerator, GeneratedAt: now.UTC()}
	seen := map[string][32]byte{}
	conflict := map[string]bool{}
	var reviews []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root && !d.IsDir() {
			return fmt.Errorf("history root must be a directory")
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") || path == filepath.Join(root, "devtest") || path == filepath.Join(root, "full-matrix")) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "full-matrix.json" && d.Type().IsRegular() {
			if v, e := loadFullMatrix(path); e != nil {
				h.Warnings = append(h.Warnings, "无法载入全量汇总 · "+e.Error())
			} else {
				h.reviews = append(h.reviews, v)
			}
			return nil
		}
		if d.Name() == "tasks.csv" && d.Type().IsRegular() {
			if info, err := os.Lstat(filepath.Join(filepath.Dir(path), "case-summary.csv")); err == nil && info.Mode().IsRegular() {
				reviews = append(reviews, path)
			}
		}
		worker := workerFile.MatchString(d.Name())
		if (d.Name() != "report.json" && !worker) || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var r Report
		if err = json.Unmarshal(raw, &r); err != nil || r.RunID == "" {
			if v, ok := regressionReview(raw); ok && !worker {
				h.reviews = append(h.reviews, v)
				return nil
			}
			h.Warnings = append(h.Warnings, rel+" · 报告无效或缺少 RunID")
			return nil
		}
		hash := sha256.Sum256(raw)
		if prev, ok := seen[r.RunID]; ok {
			if hash != prev {
				conflict[r.RunID] = true
				h.Warnings = append(h.Warnings, rel+" · RunID 内容冲突，已移出统计")
			}
			return nil
		}
		seen[r.RunID] = hash
		reportPath := rel
		for _, file := range []string{"report.html", "report.md"} {
			if worker {
				break
			}
			if fi, e := os.Lstat(filepath.Join(filepath.Dir(path), file)); e == nil && fi.Mode().IsRegular() {
				rel = filepath.Join(filepath.Dir(rel), file)
				break
			}
		}
		u := url.URL{Path: "./" + filepath.ToSlash(rel)}
		r.NormalizeLegacyType()
		summary := r.Summary()
		row := historyRow(r, summary, u.String())
		row.loadLegacyName(filepath.Dir(path), hash, r)
		row.reportPath = reportPath
		row.portal = portalSnapshot(r, summary, row.URL)
		if !worker {
			for i, c := range r.Cases {
				if x := raceCounts(filepath.Dir(path), c); x != nil {
					row.portal.Tasks[i].Proof = &SemanticEvidence{Race: x}
				}
			}
		}
		if worker {
			for i := range row.portal.Tasks {
				row.portal.Tasks[i].Files = nil
			}
		}
		row.portal.Environment = row.Environment
		row.portal.S.RunInfo = row.RunInfo
		h.Runs = append(h.Runs, row)
		return nil
	})
	if err != nil {
		return h, err
	}
	valid := h.Runs[:0]
	for _, row := range h.Runs {
		if !conflict[row.ID] {
			valid = append(valid, row)
		}
	}
	h.Runs = valid
	h.bindRegressions()
	h.loadReviews(root, reviews)
	h.loadFollowupBooks(root)
	h.Archives = archiveLinks(root)
	h.aggregate()
	return h, nil
}

//go:embed history.html.tmpl
var historyPage string
var historyTemplate = template.Must(template.New("history").Funcs(portalAssets()).Funcs(template.FuncMap{
	"localStart": func(t time.Time) string { return t.In(beijing).Format("2006-01-02 15:04:05") },
	"elapsed":    func(a, b time.Time) string { return b.Sub(a).Round(time.Millisecond).String() },
	"localDay": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.In(beijing).Format("2006-01-02")
	},
	"when": func(t time.Time) string {
		if t.IsZero() {
			return "时间未知"
		}
		return t.UTC().Format("2006-01-02 15:04")
	},
	"ratio": func(w Window) int {
		if w.Runs == 0 {
			return 0
		}
		return 100 * w.Passed / w.Runs
	},
}).Parse(historyPage))

func (h History) Write(dir string) error {
	return h.WriteWithDaily(dir, false)
}

// WriteWithDaily exports notification drafts only on explicit request.
func (h History) WriteWithDaily(dir string, dailyRequested bool) error {
	h.DailyLink = dailyRequested
	// The first publication must not take over an unrelated web root.
	var prior struct {
		Generator string `json:"generator"`
	}
	daily := filepath.Join(dir, "daily")
	names := []string{"history.json", "index.html"}
	if dailyRequested {
		if fi, err := os.Lstat(daily); err == nil && !fi.IsDir() {
			return fmt.Errorf("unsafe daily directory %s", daily)
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}
		names = append(names, "daily/daily.md", "daily/daily.eml", "daily/wecom.json")
	}
	for _, name := range names {
		path := filepath.Join(dir, name)
		fi, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("refusing to overwrite %s", path)
		}
		if name == "history.json" {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err = json.Unmarshal(data, &prior); err != nil {
				return fmt.Errorf("refusing to overwrite %s", path)
			}
		}
		if prior.Generator != historyGenerator {
			return fmt.Errorf("refusing to overwrite unrelated %s", path)
		}
	}
	var b bytes.Buffer
	if st, e := os.Lstat(filepath.Join(dir, "executions", "index.html")); e == nil && st.Mode().IsRegular() {
		h.ExecutionIndex = true
	}
	if err := historyTemplate.Execute(&b, &h); err != nil {
		return err
	}
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	if err = AtomicWrite(dir, "history.json", append(data, '\n')); err != nil {
		return err
	}
	if dailyRequested {
		if err = os.Mkdir(daily, 0700); err != nil && !os.IsExist(err) {
			return err
		}
		if err = h.writeDaily(daily); err != nil {
			return err
		}
	}
	return AtomicWrite(dir, "index.html", b.Bytes())
}

// Link a retry to its actual predecessor even if both were moved since execution.
func (h History) References() map[string]HistoryRun {
	refs := map[string]HistoryRun{}
	for _, r := range h.Runs {
		refs[r.ID] = r
	}
	return refs
}

func (h History) Periods() []Window { return []Window{h.Week, h.Month} }
