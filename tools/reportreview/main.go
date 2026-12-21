// Command reportreview builds a local supplement without modifying archived reports.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"dingofs-test/internal/report"
)

var evidence = regexp.MustCompile(`/view/evidence/([a-f0-9]{32})/([a-f0-9]{32})/report[.]html#raw[?]task=([1-9][0-9]*)$`)

func readLedger(file, id string) (map[string]map[string]string, error) {
	rows := map[string]map[string]string{}
	if file == "" {
		return rows, nil
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil || len(records) < 2 {
		return nil, fmt.Errorf("invalid ledger")
	}
	tickets := map[string]bool{}
	for _, values := range records[1:] {
		row := map[string]string{}
		for i, k := range records[0] {
			row[strings.TrimPrefix(k, "\ufeff")] = strings.TrimSpace(values[i])
		}
		ticket := strings.ToLower(row["编号"])
		if ticket == "" || tickets[ticket] {
			return nil, fmt.Errorf("missing or duplicate ticket %q", ticket)
		}
		tickets[ticket] = true
		link := row["全量证据"]
		if link == "" {
			link = row["19日全量证据"]
		}
		match := evidence.FindStringSubmatch(link)
		if match == nil || match[1] != id {
			return nil, fmt.Errorf("wrong matrix for %s", row["编号"])
		}
		key := match[2] + "/" + match[3]
		if rows[key] != nil {
			return nil, fmt.Errorf("duplicate row %s", key)
		}
		rows[key] = row
	}
	return rows, nil
}

func tracking(row map[string]string, asOf string) (*report.FollowupRecord, error) {
	var n int
	if value := row["复测任务序号"]; value != "" {
		var err error
		if n, err = strconv.Atoi(value); err != nil || n < 1 {
			return nil, fmt.Errorf("invalid retest task for %s", row["编号"])
		}
	}
	a := &report.FollowupRecord{
		Ticket: row["编号"], Owner: row["协作方建议"], Note: row["跟进状态"], Acceptance: row["下一步与验收"],
		Retest: row["复测RunID"], Task: n, Result: row["本次判定"],
	}
	if row["复核人"] != "" || row["复核日期"] != "" || row["修复依据"] != "" || row["覆盖凭证"] != "" {
		a.Resolution = &report.Resolution{
			Run: a.Retest, Task: n, Reviewer: row["复核人"], Date: row["复核日期"],
			Fix: row["修复依据"], Coverage: row["覆盖凭证"],
		}
	}
	return a, a.Validate(asOf)
}

func build(dir, ledger, asOf string) (report.FollowupBook, error) {
	var x struct {
		ID      string `json:"execution_id"`
		Batches []struct{ ID, Source string }
	}
	var book report.FollowupBook
	buf, err := os.ReadFile(filepath.Join(dir, "execution.json"))
	if err != nil {
		return book, err
	}
	if err = json.Unmarshal(buf, &x); err != nil {
		return book, err
	}
	if _, err := time.Parse("2006-01-02", asOf); err != nil {
		return book, err
	}
	book.MatrixID, book.AsOf = x.ID, asOf
	rows, err := readLedger(ledger, x.ID)
	if err != nil {
		return book, err
	}
	var matrix report.FullMatrix
	buf, err = os.ReadFile(filepath.Join(dir, "full-matrix.json"))
	if err != nil {
		return book, err
	}
	if err = json.Unmarshal(buf, &matrix); err != nil || matrix.ID != x.ID {
		return book, fmt.Errorf("invalid full matrix")
	}
	for _, b := range x.Batches {
		var items []report.MatrixItem
		for _, t := range matrix.Items {
			if t.Run == b.ID && (rows[t.Run+"/"+strconv.Itoa(t.Number)] != nil || t.Status == report.Fail || t.Status == report.Inconclusive) {
				items = append(items, t)
			}
		}
		if len(items) == 0 {
			continue
		}
		path := b.Source
		if !filepath.IsLocal(path) || !(strings.HasPrefix(path, "output/") || strings.HasPrefix(path, "results/")) ||
			!(filepath.Base(path) == "report.json" || report.WorkerSnapshot(filepath.Base(path))) {
			return book, fmt.Errorf("unsupported archive %s", b.ID)
		}
		if real, e := filepath.EvalSymlinks(path); e != nil || real != path {
			return book, fmt.Errorf("invalid source %s", b.ID)
		}
		raw, e := os.ReadFile(path)
		if e != nil {
			return book, e
		}
		var r report.Report
		if e = json.Unmarshal(raw, &r); e != nil || r.RunID != b.ID {
			return book, fmt.Errorf("invalid run %s", b.ID)
		}
		for _, t := range items {
			a, err := report.CaptureFollowup(r, filepath.Dir(path), t.Number)
			if err != nil {
				return book, err
			}
			if t.ID != a.ID || t.Profile != a.Profile || t.ScenarioID != a.ScenarioID || t.Status != a.Status {
				return book, fmt.Errorf("matrix mismatch %s", t.ID)
			}
			key := t.Run + "/" + strconv.Itoa(t.Number)
			if row := rows[key]; row != nil {
				if row["用例"] != t.ID || row["配置"] != t.Profile || row["场景ID"] != t.ScenarioID || row["来源"] != t.Source+"/"+t.Suite {
					return book, fmt.Errorf("ledger mismatch %s", key)
				}
				a.Tracking, err = tracking(row, asOf)
				if err != nil {
					return book, fmt.Errorf("%s: %w", row["编号"], err)
				}
				delete(rows, key)
			}
			book.Items = append(book.Items, a)
		}
	}
	if len(rows) > 0 {
		return book, fmt.Errorf("%d unmatched rows", len(rows))
	}
	return book, nil
}

func main() {
	dir := flag.String("execution", "", "archived full execution directory")
	ledger := flag.String("ledger", "", "optional reviewed CSV")
	date := flag.String("date", "", "review date (YYYY-MM-DD)")
	flag.Parse()
	book, err := build(*dir, *ledger, *date)
	if err == nil {
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		err = e.Encode(book)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
