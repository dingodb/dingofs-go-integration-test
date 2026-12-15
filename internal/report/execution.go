package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// RunInfo records display, correlation and retention metadata. Resource IDs, output
// paths and replay checks continue to use the full random RunID.
type RunInfo struct {
	ExecutionID    string `json:"execution_id,omitempty"`
	RunName        string `json:"run_name,omitempty"`
	RunLabel       string `json:"run_label,omitempty"`
	RunType        string `json:"run_type,omitempty"`
	KeepReport     bool   `json:"keep_report,omitempty"`
	RunEnvironment string `json:"run_environment,omitempty"`
	TaskID         string `json:"task_id,omitempty"`
	Batch          int    `json:"batch,omitempty"`
	Batches        int    `json:"batch_count,omitempty"`
	AttemptKind    string `json:"attempt_kind,omitempty"` // Regression batch only: initial, retry or resume.
	RootRun        string `json:"root_run,omitempty"`
	Retry          int    `json:"retry_index,omitempty"`
}

var beijing = time.FixedZone("UTC+8", 8*3600)
var labelPattern = regexp.MustCompile(`^[\p{L}0-9][\p{L}0-9._-]{0,63}$`)
var shortID = regexp.MustCompile(`^[0-9a-fA-F]{8,32}$`)

func ValidLabel(v string) bool { return len(v) <= 96 && labelPattern.MatchString(v) }
func ValidRunType(v string) bool {
	switch v {
	case "dev", "smoke", "integration", "fault":
		return true
	}
	return false
}

// NormalizeLegacyType preserves the previous indefinite retention policy
// when reading existing artifacts. New runs use only the four active types.
func (info *RunInfo) NormalizeLegacyType() {
	switch info.RunType {
	case "acceptance", "custom":
		info.RunType = "integration"
		info.KeepReport = true
	}
}

// Derive safe components even for environment names and legacy metadata
// that were not intended as filenames.
func component(v string) string { return boundedComponent(v, 96) }
func boundedComponent(v string, limit int) string {
	var b strings.Builder
	for _, ch := range v {
		if b.Len()+len(string(ch)) > limit {
			break
		}
		if unicode.IsLetter(ch) || ch >= '0' && ch <= '9' || strings.ContainsRune("._-", ch) {
			b.WriteRune(ch)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-._")
}

func (info RunInfo) Name(start time.Time, suffix string) string {
	env, label := boundedComponent(info.RunEnvironment, 64), component(info.RunLabel)
	if env == "" {
		env = "unknown"
	}
	if label == "" {
		label = "run"
	}
	if info.Retry > 0 {
		label += fmt.Sprintf("-retry%d", info.Retry)
	}
	return start.In(beijing).Format("20060102-150405") + "_" + env + "_" + label + "_" + suffix
}

// Allocate names after mkdir(<full RunID>) so simultaneous runs with the
// same prefix are visible to each other. Never rename an existing run.
func (r *Report) NameRun(base string) error {
	if !shortID.MatchString(r.RunID) {
		return fmt.Errorf("invalid run ID for naming")
	}
	dirs, err := os.ReadDir(base)
	if err != nil {
		return err
	}
	n := 8
	for _, d := range dirs {
		other := d.Name()
		if !d.IsDir() || other == r.RunID || len(other) != len(r.RunID) {
			continue
		}
		for n < len(r.RunID) && strings.HasPrefix(other, r.RunID[:n]) {
			n = min(n+4, len(r.RunID))
		}
	}
	r.RunName = r.RunInfo.Name(r.StartedAt, r.RunID[:n])
	return nil
}

func (r Report) WriteManifest(dir string) error {
	if r.RunName == "" {
		return nil
	}
	s := r.Summary()
	m := struct {
		RunInfo
		Version     int            `json:"version"`
		ID          string         `json:"run_id"`
		Parent      string         `json:"parent_run,omitempty"`
		Start       time.Time      `json:"started_at"`
		End         time.Time      `json:"finished_at,omitzero"`
		Duration    float64        `json:"duration_seconds,omitempty"`
		Status      string         `json:"status"`
		Suite       string         `json:"suite,omitempty"`
		Scope       string         `json:"selection_scope"`
		Mode        string         `json:"client_mode,omitempty"`
		Environment string         `json:"environment"`
		Revision    string         `json:"revision,omitempty"`
		Branch      string         `json:"branch,omitempty"`
		Trigger     string         `json:"trigger,omitempty"`
		Runner      string         `json:"runner_sha256,omitempty"`
		Selection   string         `json:"selection_digest"`
		Tasks       int            `json:"tasks"`
		Passed      int            `json:"passed"`
		Report      string         `json:"report"`
		Configs     []ArchivedFile `json:"config_files,omitempty"`
	}{RunInfo: r.RunInfo, Version: 1, ID: r.RunID, Parent: r.ParentRun, Start: r.StartedAt, End: r.FinishedAt, Status: s.Verdict, Suite: s.Suite, Scope: s.Scope, Mode: r.Environment["kind"], Environment: r.RunEnvironment, Revision: s.Revision, Branch: s.Branch, Runner: r.RunnerSHA256, Selection: r.SelectionDigest, Tasks: s.Tasks, Passed: s.Statuses["PASS"], Report: "report.json", Configs: r.ConfigFiles}
	if r.Context != nil {
		m.Trigger = r.Context.Trigger
	}
	if !r.FinishedAt.IsZero() {
		m.Duration = r.FinishedAt.Sub(r.StartedAt).Seconds()
		m.Report = "report.html"
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWrite(dir, "manifest.json", append(b, '\n'))
}

// FindRun reads live reports rather than trusting a possibly stale index.
// An ambiguous prefix or repeated label must never silently select a run.
func FindRun(root, query string) (string, error) {
	if query == "" {
		return "", fmt.Errorf("empty run selector")
	}
	h, err := ScanHistory(root, time.Now())
	if err != nil {
		return "", err
	}
	var match string
	for _, r := range h.Runs {
		if !(r.ID == query || r.RunName == query || r.RunLabel == query || (shortID.MatchString(query) && strings.HasPrefix(r.ID, strings.ToLower(query)))) {
			continue
		}
		if match != "" {
			return "", fmt.Errorf("ambiguous run %q, specify a longer RunID or the full run name", query)
		}
		match = filepath.Join(root, r.reportPath)
	}
	if match == "" {
		return "", fmt.Errorf("no matching run %q under %s", query, root)
	}
	return match, nil
}

// WriteAlias publishes a single run immediately, without rebuilding the shared
// dashboard. A later history refresh uses the same checks and repairs lost links.
func (r Report) WriteAlias(root, directory string) error {
	rel, err := filepath.Rel(root, directory)
	if err != nil {
		return err
	}
	if !filepath.IsLocal(rel) || filepath.Base(rel) != r.RunID {
		return fmt.Errorf("unexpected run directory %s", directory)
	}
	row := HistoryRun{RunInfo: r.RunInfo, ID: r.RunID, Start: r.StartedAt, reportPath: filepath.Join(rel, "report.json")}
	return (History{Runs: []HistoryRun{row}}).writeAliases(root)
}

// Index aliases are optional, relative and point only at known directories.
// Do not trust a run name, date, or target path supplied by an archived report.
func (h History) writeAliases(root string) error {
	for _, r := range h.Runs {
		if r.RunName == "" || !ValidRunType(r.RunType) || !filepath.IsLocal(r.reportPath) || r.Start.IsZero() || len(r.ID) != 32 || !shortID.MatchString(r.ID) {
			continue
		}
		suffix := r.RunName[strings.LastIndexByte(r.RunName, '_')+1:]
		if !shortID.MatchString(suffix) || !strings.HasPrefix(r.ID, suffix) || r.RunName != r.RunInfo.Name(r.Start, suffix) {
			continue
		}
		dir := root
		for _, part := range []string{"by-name", r.RunType, r.Start.In(beijing).Format("2006-01-02")} {
			dir = filepath.Join(dir, part)
			if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
				return err
			}
			if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
				return fmt.Errorf("unsafe index directory %s", dir)
			}
		}
		target, err := filepath.Rel(dir, filepath.Dir(filepath.Join(root, r.reportPath)))
		if err != nil {
			return err
		}
		link := filepath.Join(dir, r.RunName)
		if err = os.Symlink(target, link); err == nil {
			continue
		}
		if t, e := os.Readlink(link); e == nil && t == target {
			continue
		}
		if !os.IsExist(err) {
			return err
		}
		// Two independent roots may have chosen the same short suffix.
		link = filepath.Join(dir, r.RunInfo.Name(r.Start, r.ID))
		if t, e := os.Readlink(link); e == nil && t == target {
			continue
		}
		if err = os.Symlink(target, link); err != nil {
			return err
		}
	}
	return nil
}
