package cli

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"dingofs-test/internal/report"
)

// Keep evidence and source paths out of the navigation payload.
type catalogBatch struct {
	ID, Suite, Environment, Attempt, Verdict, URL string
	Unavailable                                   string `json:",omitempty"`
}
type catalogEntry struct {
	Type, Scope                                string
	Pairs                                      [][2]string
	Millis                                     int64
	ID, Name, Kind, Started, Duration, Verdict string
	Targets                                    []string
	TargetIDs                                  []string `json:",omitempty"`
	Passed, Total                              int
	Batches                                    []catalogBatch
}

// Resolve only indexed workspace files. Keep the original source in the
// execution record so the offline export retains its own relative links.
type batchEvidence struct{ source, url, reason string }

func resolveBatch(exec string, b executionBatch) batchEvidence {
	unsupported := batchEvidence{reason: "来源路径不受支持"}
	if !clientRunID.MatchString(b.ID) || !clientRunID.MatchString(exec) {
		return batchEvidence{reason: "执行或批次编号无效"}
	}
	path := b.Source
	if path == "" {
		return batchEvidence{reason: "未记录证据路径"}
	}
	if filepath.Clean(path) != path || strings.ContainsAny(path, "\\\x00") {
		return unsupported
	}
	if filepath.IsAbs(path) {
		cwd, err := os.Getwd()
		if err != nil {
			return unsupported
		}
		path, err = filepath.Rel(cwd, path)
		if err != nil {
			return unsupported
		}
	}
	if !filepath.IsLocal(path) || !(strings.HasPrefix(path, "output/") || strings.HasPrefix(path, "results/")) ||
		!(filepath.Base(path) == "report.json" || report.WorkerSnapshot(filepath.Base(path))) {
		return unsupported
	}
	dir := filepath.Base(filepath.Dir(path))
	if filepath.Base(path) == "report.json" && clientRunID.MatchString(dir) && dir != b.ID {
		return batchEvidence{reason: "批次目录与编号不符"}
	}
	var current string
	for _, part := range strings.Split(path, "/") {
		current = filepath.Join(current, part)
		st, err := os.Lstat(current)
		if os.IsNotExist(err) {
			return batchEvidence{reason: "证据文件缺失"}
		}
		if err != nil {
			return batchEvidence{reason: "证据不可读取"}
		}
		if (current != path && !st.IsDir()) || (current == path && !st.Mode().IsRegular()) {
			return unsupported
		}
	}
	return batchEvidence{source: path, url: "/view/evidence/" + exec + "/" + b.ID + "/report.html"}
}

func catalogSummary(s executionSummary, names map[string]string) catalogEntry {
	e := catalogEntry{Type: s.Type, Scope: s.Scope, Pairs: s.Pairs, ID: s.ID, Name: s.Name, Kind: s.Kind, Started: s.Time(), Duration: s.Duration(), Verdict: s.Verdict, Passed: s.Passed(), Total: s.Total()}
	if !s.Started.IsZero() && s.Finished.After(s.Started) {
		e.Millis = s.Finished.Sub(s.Started).Milliseconds()
	}
	for _, v := range s.Targets {
		if names[canonicalTargetID(v)] != "" {
			v = canonicalTargetID(v)
		}
		e.TargetIDs = append(e.TargetIDs, v)
		if n := names[v]; n != "" {
			v = n
		}
		e.Targets = append(e.Targets, v)
	}

	return e
}

// Use exactly the same account and completion rules as /view/latest.
func serveLatestSummary(w http.ResponseWriter) {
	rows, err := executionList()
	if err == nil {
		rows, err = selectRows(rows, "", "", "", false)
	}
	if err != nil {
		http.Error(w, "索引读取失败", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if len(rows) == 0 {
		json.NewEncoder(w).Encode(nil)
		return
	}
	names := knownTargets()
	json.NewEncoder(w).Encode(struct {
		catalogEntry
		Aliases map[string]string
	}{catalogSummary(rows[0], names), names})
}

func serveCatalog(w http.ResponseWriter) {
	rows, err := executionList()
	if err != nil {
		http.Error(w, "索引读取失败", 500)
		return
	}
	names := knownTargets()
	entries := make([]catalogEntry, 0, len(rows))
	for _, s := range rows {
		e := catalogSummary(s, names)
		if len(s.Runs) > 0 {
			x, err := loadExecution(s)
			if err != nil {
				http.Error(w, "批次索引读取失败", 500)
				return
			}
			for _, b := range x.Batches {
				evidence := resolveBatch(s.ID, b)
				e.Batches = append(e.Batches, catalogBatch{ID: b.ID, Suite: b.Suite, Environment: b.Environment, Attempt: b.Attempt, Verdict: b.Verdict, URL: evidence.url, Unavailable: evidence.reason})
			}
		}
		entries = append(entries, e)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(entries)
}

// Bind the evidence route to its execution when legacy records share a RunID.
func webExecution(execID, run, target, owner string) (executionRecord, error) {
	if run == "" || owner == "" {
		return queryExecution(execID, run, target)
	}
	if !clientRunID.MatchString(owner) || !clientRunID.MatchString(run) {
		return executionRecord{}, noExecution
	}
	x, err := queryExecution(owner, "", "")
	if err != nil {
		return x, err
	}
	if source := x.FollowupSources[run]; source != "" {
		// Only expose this verified follow-up via its original owner. Keep it
		// outside the main run list, counts and chronological latest pointers.
		x.Batches = append(x.Batches, executionBatch{ID: run, Source: source})
	}
	for _, b := range x.Batches {
		if b.ID == run {
			return x, nil
		}
	}
	return executionRecord{}, noExecution
}
