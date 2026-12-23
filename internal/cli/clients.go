package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

type clientQuery struct {
	taskProfile                       string // task-level Profile, independent of the per-client preset
	run, output, caseID, role, format string
	last, history, conf, logs         bool
}

func clientsCommand(args []string, out, log io.Writer) int {
	var q clientQuery
	pos, args := positionalID(args)
	var id, target string
	f := flag.NewFlagSet("devtest clients", flag.ContinueOnError)
	f.SetOutput(log)
	f.BoolVar(&q.last, "last", false, "当前系统账号最近结束的执行，显式 --output 时按更新排序")
	f.StringVar(&id, "execution", "", "执行编号或唯一前缀")
	f.StringVar(&target, "target", "", "集群名称")
	f.StringVar(&q.run, "run", "", "RunID 或唯一前缀")
	f.StringVar(&q.output, "output", "", "指定运行目录或运行目录的父目录")
	f.StringVar(&q.caseID, "case", "", "按用例 ID 或实例 ID 查询，含用例期间的重启")
	f.StringVar(&q.role, "role", "", "按客户端角色筛选")
	f.BoolVar(&q.history, "history", false, "显示全部启动记录")
	f.BoolVar(&q.conf, "conf", false, "显示配置快照和来源（脱敏）")
	f.BoolVar(&q.logs, "logs", false, "只显示日志和控制台路径")
	f.StringVar(&q.format, "format", "text", "text 或 json")
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if pos != "" && id != "" {
		f.Usage()
		return 2
	}
	if pos != "" {
		id = pos
	}
	if id != "" && (q.output != "" || q.last || q.run != "") || target != "" && q.output != "" || f.NArg() != 0 || q.last && q.run != "" || q.logs && q.conf || q.format != "json" && q.format != "text" {
		f.Usage()
		return 2
	}
	if q.output == "" {
		x, e := queryExecution(id, q.run, target)
		if e == nil {
			if e = q.showExecution(x, out); e == nil {
				return 0
			}
		}
		if !errors.Is(e, noExecution) || id != "" || target != "" {
			fmt.Fprintln(log, e)
			return 2
		}
	}
	dir, err := q.find()
	if err == nil {
		err = q.show(dir, out)
	}
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	return 0
}

var clientRunID = regexp.MustCompile("^[a-f0-9]{32}$")

// Search only run parents. Never recurse into client mount, cache or log trees.
func (q clientQuery) find() (string, error) {
	roots := []string{q.output}
	if q.output == "" {
		roots = []string{"output/runs", "results/runs"}
		for _, parent := range []string{"results", "output"} {
			for depth := 1; depth <= 3; depth++ {
				matches, _ := filepath.Glob(parent + strings.Repeat("/*", depth) + "/output/runs")
				roots = append(roots, matches...)
			}
		}
	} else if st, err := os.Stat(filepath.Join(q.output, "report.json")); err == nil && st.Mode().IsRegular() {
		if q.run != "" && !strings.HasPrefix(filepath.Base(filepath.Clean(q.output)), q.run) {
			return "", fmt.Errorf("--run 与指定目录不匹配")
		}
		return q.output, nil
	}
	var best string
	var latest time.Time
	for _, root := range roots {
		dirs, err := os.ReadDir(root)
		if err != nil {
			if os.IsNotExist(err) && q.output == "" {
				continue
			}
			return "", err
		}
		for _, d := range dirs {
			if !d.IsDir() || !clientRunID.MatchString(d.Name()) || !strings.HasPrefix(d.Name(), q.run) {
				continue
			}
			path := filepath.Join(root, d.Name())
			st, err := os.Stat(filepath.Join(path, "progress.json"))
			if err != nil {
				st, err = os.Stat(filepath.Join(path, "report.json"))
			}
			if err != nil {
				continue
			}
			if q.run != "" && best != "" {
				return "", fmt.Errorf("RunID 前缀不唯一，请指定更长的 ID 或 --output")
			}
			if best == "" || st.ModTime().After(latest) {
				best, latest = path, st.ModTime()
			}
		}
	}
	if best == "" {
		return "", fmt.Errorf("未找到运行记录，请检查 --run 或用 --output 指定运行目录")
	}
	return best, nil
}

type clientProgress struct {
	Run   string `json:"run_id"`
	Tasks []struct {
		State    string    `json:"state"`
		Profile  string    `json:"environment_profile"`
		Group    string    `json:"group_id"`
		Case     string    `json:"case_id"`
		Instance string    `json:"instance_id"`
		Session  string    `json:"session_id"`
		Start    time.Time `json:"started_at"`
		End      time.Time `json:"recorded_at"`
	} `json:"tasks"`
}

type clientRun struct {
	RunID   string
	Cases   []report.CaseResult
	Clients []report.ClientConfigEvidence `json:"client_configs"`
	Groups  map[string]struct {
		Clients []struct{ Role, Profile string }
	} `json:"effective_groups"`
}

// progress.json and per-session journals are available before report finalization.
// For older runs they also supply the time windows and individual process IDs.
func loadClientRun(dir string) (clientRun, error) {
	var r clientRun
	root, err := os.OpenRoot(dir)
	if err != nil {
		return r, err
	}
	defer root.Close()
	read := func(name string, dst any) error {
		f, err := root.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		return json.NewDecoder(f).Decode(dst)
	}
	if err := read("report.json", &r); err != nil {
		return r, err
	}
	if r.RunID == "" {
		return r, fmt.Errorf("请选择包含 RunID 的子报告目录")
	}
	var progress clientProgress
	if err := read("progress.json", &progress); err != nil && !os.IsNotExist(err) {
		return r, err
	}
	if progress.Run != "" && progress.Run != r.RunID {
		return r, fmt.Errorf("运行与进度记录不一致")
	}
	sessions := map[string]string{}
	positions := map[[2]string]int{}
	for i, c := range r.Cases {
		positions[[2]string{c.GroupID, c.ID}] = i
		if c.SessionID != "" {
			sessions[c.SessionID] = c.GroupID
		}
	}
	for _, t := range progress.Tasks {
		if t.Session == "" {
			continue
		}
		sessions[t.Session] = t.Group
		index, ok := positions[[2]string{t.Group, t.Case}]
		if !ok {
			continue
		}
		c := &r.Cases[index]
		if c.ClientWindowStart.IsZero() {
			c.ClientWindowStart, c.ClientWindowEnd = t.Start, t.End
			c.InstanceID, c.SessionID = t.Instance, t.Session
		}
	}
	for _, e := range r.Clients {
		if e.SessionID != "" {
			sessions[e.SessionID] = e.GroupID
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return r, err
	}
	for _, file := range entries {
		id, ok := strings.CutSuffix(file.Name(), "-resources.json")
		if !ok || !clientRunID.MatchString(id) || !file.Type().IsRegular() {
			continue
		}
		if _, ok := sessions[id]; !ok {
			sessions[id] = ""
		}
	}
	// Prefer the final snapshot when it already contains complete launch metadata.
	complete := map[string]bool{}
	for _, e := range r.Clients {
		if e.ResourceID != "" {
			complete[e.SessionID] = true
		}
	}
	var merged []report.ClientConfigEvidence
	replaced := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(sessions)) {
		if complete[id] || !clientRunID.MatchString(id) {
			continue
		}
		file, err := root.Open(id + "-resources.json")
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return r, err
		}
		data, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			return r, err
		}
		history, err := environment.ReadClientJournal(data, sessions[id], id)
		if err != nil {
			return r, err
		}
		if len(history) > 0 {
			replaced[id] = true
			merged = append(merged, history...)
		}
	}
	for _, e := range r.Clients {
		if !replaced[e.SessionID] {
			merged = append(merged, e)
		}
	}
	for i, e := range merged {
		if e.Profile == "" {
			for _, c := range r.Groups[e.GroupID].Clients {
				if c.Role == e.Role {
					merged[i].Profile = c.Profile
					break
				}
			}
		}
	}
	r.Clients = merged
	return r, nil
}

func (q clientQuery) show(dir string, out io.Writer) error {
	r, err := loadClientRun(dir)
	if err != nil {
		return err
	}
	var selected []report.ClientView
	sessionOnly := false
	for _, e := range r.Clients {
		if e.Status == "planned" || q.role != "" && q.role != e.Role {
			continue
		}
		v := e.View()
		if q.caseID != "" {
			matched := false
			for _, c := range r.Cases {
				if (c.ID == q.caseID || c.InstanceID == q.caseID) && v.MatchesCase(c) {
					matched = true
					if c.ClientWindowStart.IsZero() || v.Started.IsZero() {
						sessionOnly = true
					}
					break
				}
			}
			if !matched {
				continue
			}
		}
		selected = append(selected, v)
	}
	return q.render(r.RunID, dir, selected, sessionOnly, out)
}
func (q clientQuery) render(runID, dir string, selected []report.ClientView, sessionOnly bool, out io.Writer) error {
	var rows []report.ClientView
	mostRecent := map[[3]string]int{}
	for _, v := range selected {
		if v.Status == "planned" || q.role != "" && v.Role != q.role {
			continue
		}
		key := [3]string{v.Group, v.Session, v.Role}
		if i, ok := mostRecent[key]; ok && !q.history && q.caseID == "" {
			rows[i] = v
			continue
		}
		mostRecent[key] = len(rows)
		rows = append(rows, v)
	}
	if len(rows) == 0 {
		return noClientRows
	}
	slices.SortStableFunc(rows, func(a, b report.ClientView) int { return a.Started.Compare(b.Started) })
	if q.format == "json" {
		if !q.conf {
			for i := range rows {
				rows[i].Flags = nil
				rows[i].Sources = nil
				if q.logs {
					rows[i].Config, rows[i].Base, rows[i].Mount, rows[i].Cache, rows[i].SHA256 = "", "", "", "", ""
				}
			}
		}
		return json.NewEncoder(out).Encode(struct {
			RunID, Case string
			SessionOnly bool
			Clients     []report.ClientView
		}{runID, q.caseID, sessionOnly, rows})
	}
	fmt.Fprintf(out, "运行 %s  ·  %s\n", runID, dir)
	if q.caseID != "" {
		fmt.Fprintln(out, "用例", q.caseID)
	}
	if sessionOnly {
		fmt.Fprintln(out, "会话记录，缺少完整的用例或实例时间。")
	}
	for _, v := range rows {
		host := v.Host
		if host == "" {
			host = "本机"
		}
		fmt.Fprintf(out, "\n%s  %s  %s  %s\n", v.Role, host, v.Profile, v.Group)
		fmt.Fprintf(out, "  会话 %s", v.Session)
		if v.Generation > 0 {
			fmt.Fprintf(out, "  第 %d 次启动", v.Generation)
		}
		if v.PID > 0 {
			fmt.Fprintf(out, "  PID %d", v.PID)
		}
		if v.Port != "" {
			fmt.Fprint(out, "  端口 ", v.Port)
		}
		if v.ReusedCache {
			fmt.Fprint(out, "  复用缓存")
		}
		fmt.Fprintln(out)
		line := func(k, v string) {
			if v != "" {
				fmt.Fprintln(out, " ", k, v)
			}
		}
		if !v.Started.IsZero() {
			line("启动", v.Started.Local().Format(time.RFC3339))
		}
		if !v.Stopped.IsZero() {
			line("停止", v.Stopped.Local().Format(time.RFC3339))
		}
		if !q.logs {
			line("配置", v.Config)
			line("挂载", v.Mount)
			line("缓存", v.Cache)
		}
		line("日志", v.Log)
		line("控制台", v.Console)
		line("说明", v.Reason)
		if q.conf {
			line("基础配置", v.Base)
			line("SHA-256", v.SHA256)
			for _, key := range slices.Sorted(maps.Keys(v.Flags)) {
				fmt.Fprintf(out, "  --%s=%s", key, v.Flags[key])
				if src := v.Sources[key]; src != "" {
					fmt.Fprintf(out, "  [%s]", src)
				}
				fmt.Fprintln(out)
			}
		}
	}
	return nil
}
