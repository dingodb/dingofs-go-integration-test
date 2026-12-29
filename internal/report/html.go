package report

import (
	"bytes"
	_ "embed"
	"html/template"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

//go:embed report.html.tmpl
var page string

var archivePath = regexp.MustCompile(`^configs/(?:cases/|suites/|profiles/)?[\p{L}0-9_-][\p{L}0-9_.-]*\.(?:json|yaml)$`)

var htmlReport = template.Must(template.New("run").Funcs(portalAssets()).Funcs(template.FuncMap{
	"archivePath":   archivePath.MatchString,
	"jointGetCount": jointGetCount,
	"elapsed":       func(d time.Duration) string { return d.Round(time.Millisecond).String() },
	"when":          func(t time.Time) string { return t.Format("2006-01-02 15:04:05 MST") },
	"calls":         helperEvidence,
	"recent":        func(obs []VisibilityObservation) []VisibilityObservation { return obs[max(0, len(obs)-8):] },
}).Parse(page))

type taskView struct {
	Clients     []ClientView
	SessionOnly bool
	CaseResult
	Number int
	Batch  GroupResult
	Focus  *Issue
	Files  []string
	Known  []IssueMatch
}

var evidenceFile = regexp.MustCompile(`^(?:[A-Za-z0-9_][A-Za-z0-9_.-]*-(resources\.json|events\.json|steps\.jsonl|phases\.jsonl)|(?:[A-Z2-7]{26}/)?fault\.json)$`)

// Archived reports are untrusted. Only link sibling journals or fault journals in a run ID subdirectory. Never
// turn arbitrary URLs or original absolute paths into clickable links.
func journals(c CaseResult, g GroupResult) []string {
	var files []string
	for _, name := range append([]string{c.StepJournal, c.PhaseJournal, filepath.Base(g.ResourceJournal)}, c.EventJournals...) {
		if evidenceFile.MatchString(name) {
			files = append(files, name)
		}
	}
	return files
}

func RenderHTML(r Report) ([]byte, error) {
	view := struct {
		Report
		Portal   portalData
		Result   Summary
		Rows     []taskView
		Profiles []string
	}{Report: r, Result: r.Summary()}
	view.Portal = portalData{Runs: []*portalRun{portalSnapshot(r, view.Result, "")}, Domains: portalDomains()}
	groups := map[string]GroupResult{}
	for _, g := range r.Groups {
		groups[g.GroupID] = g
	}
	profiles := map[string]bool{}
	for n, c := range r.Cases {
		g := groups[c.GroupID]
		row := taskView{CaseResult: c, Number: n + 1, Batch: g, Files: journals(c, g), Known: r.Matches(c)}
		task := view.Portal.Runs[0].Tasks[n]
		row.SessionOnly = task.SessionOnly
		for _, i := range task.ClientIndexes {
			row.Clients = append(row.Clients, view.Portal.Runs[0].Instances[i])
		}
		if c.Status != Pass && !r.unfinished() {
			issue := c.Issue()
			row.Focus = &issue
		}
		if c.EnvironmentProfile != "" {
			profiles[c.EnvironmentProfile] = true
		}
		for _, source := range c.SelectionSources {
			if source.EnvironmentProfile != "" {
				profiles[source.EnvironmentProfile] = true
			}
		}
		view.Rows = append(view.Rows, row)
	}
	for p := range profiles {
		view.Profiles = append(view.Profiles, p)
	}
	sort.Strings(view.Profiles)
	// Stable within each bucket, with original selection numbers intact.
	rank := func(s Status) int {
		switch s {
		case Pass:
			return 2
		case Skip, Observed:
			return 1
		}
		return 0
	}
	sort.SliceStable(view.Rows, func(i, j int) bool { return rank(view.Rows[i].Status) < rank(view.Rows[j].Status) })
	var buf bytes.Buffer
	err := htmlReport.Execute(&buf, view)
	return buf.Bytes(), err
}

func WriteHTML(dir string, r Report) error {
	b, err := RenderHTML(r)
	if err != nil {
		return err
	}
	return AtomicWrite(dir, "report.html", b)
}
