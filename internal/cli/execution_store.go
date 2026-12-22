package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"dingofs-test/internal/config"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

const executionRoot = "output/executions"
const activityRoot = "output/.index/active"

var chinaTime = time.FixedZone("UTC+8", 8*3600)

func readRecord(name string, v any) error {
	st, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("非普通文件 %s", name)
	}
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewDecoder(f).Decode(v)
}
func saveRecord(dir, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return report.AtomicWrite(dir, name, append(data, '\n'))
}
func privateTree(dir string) error {
	if !filepath.IsLocal(dir) {
		return fmt.Errorf("执行目录无效")
	}
	// Never follow directory links when publishing into the workspace.
	p := ""
	for _, component := range strings.Split(filepath.Clean(dir), "/") {
		p = filepath.Join(p, component)
		if err := os.Mkdir(p, 0700); err != nil && !os.IsExist(err) {
			return err
		}
		st, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if !st.IsDir() {
			return fmt.Errorf("拒绝写入非目录 %s", p)
		}
	}
	return nil
}
func (s executionSummary) Target() string {
	if len(s.Targets) > 1 {
		return "multi-cluster"
	}
	if len(s.Targets) == 1 {
		return s.Targets[0]
	}
	return "unknown"
}
func (s executionSummary) Total() int {
	n := 0
	for _, v := range s.Counts {
		n += v
	}
	return n
}
func (s executionSummary) Passed() int { return s.Counts[report.Pass] }
func (s executionSummary) Time() string {
	if s.Started.IsZero() {
		return "时间未知"
	}
	return s.Started.In(chinaTime).Format("2006-01-02 15:04:05")
}
func (s executionSummary) Duration() string {
	if s.Finished.IsZero() || s.Started.IsZero() || s.Finished.Before(s.Started) {
		return "—"
	}
	return s.Finished.Sub(s.Started).Round(time.Millisecond).String()
}
func (s executionSummary) Short() string { return s.ID[:min(8, len(s.ID))] }
func (s executionSummary) Dir() string {
	// A partially imported sequence can acquire its final controller later.
	// Preserve the original page address when that snapshot is refreshed.
	if s.Page != "" && filepath.IsLocal(s.Page) && strings.HasPrefix(filepath.Clean(s.Page), executionRoot+"/") && strings.HasSuffix(filepath.Dir(s.Page), s.ID) {
		return filepath.Dir(s.Page)
	}
	name := report.RunInfo{RunEnvironment: s.Target(), RunLabel: s.Name}
	return filepath.Join(executionRoot, s.Started.In(chinaTime).Format("2006-01-02"), name.Name(s.Started, s.ID))
}

func targetID(name string) string {
	if p, err := publicEnvironment(name); err == nil {
		if m, err := config.ReadDevModes(p); err == nil && m.ID != "" {
			return m.ID
		}
	}
	return name
}
func knownTargets() map[string]string {
	targets := map[string]string{}
	files, _ := filepath.Glob(devEnvironmentDir + "/*.yaml")
	managed, _ := filepath.Glob(devEnvironmentDir + "/managed/*.yaml")
	for _, p := range append(files, managed...) {
		if filepath.Base(p) == config.StorageFilename {
			continue
		}
		name := envStem(p)
		if targetName.MatchString(name) {
			targets[targetID(name)] = name
		}
	}
	return targets
}

// The active marker is locked for the lifetime of the controller. A leftover
// marker after a crash is never proof that a process is still running.
func beginExecution(ctx context.Context, id, kind, name, target string, start time.Time, log io.Writer) (context.Context, func(*int)) {
	if id == "" {
		id = runner.ID()
	}
	x := &executionRecord{executionSummary: freshSummary(id, kind, start)}
	x.Name = name
	if targetName.MatchString(target) {
		x.target(targetID(target))
	}
	var marker *os.File
	path := filepath.Join(activityRoot, id+".json")
	err := privateTree(activityRoot)
	if err == nil {
		marker, err = os.OpenFile(path, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0600)
		if err == nil {
			err = syscall.Flock(int(marker.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
			if err != nil {
				marker.Close()
				marker = nil
			} else if err = marker.Truncate(0); err == nil {
				err = json.NewEncoder(marker).Encode(x.executionSummary)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(log, "运行状态登记失败", err)
	}
	if kind != "suite" {
		fmt.Fprintln(log, "执行编号", id)
	}
	finish := func(code *int) {
		if marker != nil {
			defer marker.Close()
		}
		if p := recover(); p != nil {
			panic(p)
		}
		if marker != nil {
			defer os.Remove(path)
		}
		x.Finished = time.Now().UTC()
		if len(x.Targets) > 1 && target != "" && slices.Contains(x.Targets, targetID(target)) && len(x.Batches) > 0 {
			// Prefer actual execution environments over a selected inventory alias.
			var actual []string
			for _, b := range x.Batches {
				if b.Environment != "" && !slices.Contains(actual, b.Environment) {
					actual = append(actual, b.Environment)
				}
			}
			if len(actual) > 0 {
				x.Targets = actual
			}
		}
		if x.Name == "" {
			x.Name = kind
		}
		x.conclude(*code)
		if err := publishExecution(x); err != nil {
			fmt.Fprintln(log, "执行报告生成失败，原始批次结果保留", err)
			if *code == 0 {
				*code = 2
			}
			return
		}
		fmt.Fprintf(log, "执行结果 %s  ·  通过 %d/%d  ·  资源 %s  ·  %s\n执行报告 %s\n./devtest report %s\n", x.Verdict, x.Passed(), x.Total(), x.Resources, x.Duration(), x.Page, id)
		if addr := runningReports(); addr != "" {
			fmt.Fprintf(log, "Web http://%s/view/executions/%s\n", addr, id)
		}
	}
	return context.WithValue(ctx, recordKey{}, x), finish
}

func activeExecutions() ([]executionSummary, error) {
	var rows []executionSummary
	files, err := filepath.Glob(activityRoot + "/*.json")
	if err != nil {
		return nil, err
	}
	for _, p := range files {
		var s executionSummary
		if readRecord(p, &s) != nil || !clientRunID.MatchString(s.ID) {
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
		f.Close()
		s.State = "UNFINISHED"
		if errors.Is(err, syscall.EWOULDBLOCK) {
			s.State = "RUNNING"
		}
		s.Verdict = s.State
		rows = append(rows, s)
	}
	return rows, nil
}
func executionList() ([]executionSummary, error) {
	files, err := filepath.Glob(executionRoot + "/*/*/summary.json")
	if err != nil {
		return nil, err
	}
	var rows []executionSummary
	for _, p := range files {
		var s executionSummary
		if err := readRecord(p, &s); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		if !clientRunID.MatchString(s.ID) || s.Page != filepath.Join(filepath.Dir(p), "report.html") {
			return nil, fmt.Errorf("执行索引无效 %s", p)
		}
		rows = append(rows, s)
	}
	slices.SortFunc(rows, func(a, b executionSummary) int {
		if c := b.Finished.Compare(a.Finished); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
	return rows, nil
}
func withCatalogLock(fn func() error) error {
	if err := privateTree(executionRoot); err != nil {
		return err
	}
	f, err := os.Open(executionRoot)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	return fn()
}
func publishExecution(x *executionRecord) error {
	return withCatalogLock(func() error {
		if err := x.write(); err != nil {
			return err
		}
		return writeExecutionIndex()
	})
}
func (x *executionRecord) write() error {
	if !clientRunID.MatchString(x.ID) {
		return fmt.Errorf("无效执行编号")
	}
	dir := x.Dir()
	if err := privateTree(dir); err != nil {
		return err
	}
	x.Page = filepath.Join(dir, "report.html")
	var buf bytes.Buffer
	if err := executionTemplate.ExecuteTemplate(&buf, "report", x); err != nil {
		return err
	}
	if err := saveRecord(dir, "execution.json", x); err != nil {
		return err
	}
	if err := report.AtomicWrite(dir, "report.html", buf.Bytes()); err != nil {
		return err
	}
	if err := x.junit(dir); err != nil {
		return err
	}
	// Publish the summary last. Readers never index a half-created directory.
	return saveRecord(dir, "summary.json", x.executionSummary)
}

func writeExecutionIndex() error {
	rows, err := executionList()
	if err != nil {
		return err
	}
	names := knownTargets()
	if err = privateTree("output/latest"); err != nil {
		return err
	}
	written := map[string]bool{}
	for _, r := range rows {
		if r.Finished.IsZero() {
			continue
		}
		for _, t := range r.Targets {
			key := names[canonicalTargetID(t)]
			if key == "" {
				key = t
			}
			if !targetName.MatchString(key) || written[key] {
				continue
			}
			written[key] = true
			var buf bytes.Buffer
			if err = executionTemplate.ExecuteTemplate(&buf, "shortcut", r); err != nil {
				return err
			}
			if err = report.AtomicWrite("output/latest", key+".html", buf.Bytes()); err != nil {
				return err
			}
		}
	}
	var buf bytes.Buffer
	if err = executionTemplate.ExecuteTemplate(&buf, "list", rows); err != nil {
		return err
	}
	if err := report.AtomicWrite(executionRoot, "index.html", buf.Bytes()); err != nil {
		return err
	}
	// Keep the existing report center and its historical statistics intact.
	// A new workspace needs the initial offline entry before its first rebuild.
	if _, err := os.Lstat("output/index.html"); os.IsNotExist(err) {
		h, err := report.ScanHistory("output", time.Now())
		if err != nil {
			return err
		}
		return h.Write("output")
	}
	return nil
}
