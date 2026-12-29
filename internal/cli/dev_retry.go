package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"syscall"

	"dingofs-test/internal/config"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

// Keep execution inputs in the controller's private state. Never execute
// commands or accept arbitrary configuration paths from an imported report.
const (
	devReportRoot = "output/devtest"
	legacyDevRoot = "results/devtest"
	retryDir      = devReportRoot + "/.rerun"
)

type retryKey struct{}
type retryRecipe struct {
	RequireDirectCTO                          bool `json:"require_direct_cto,omitempty"`
	reportRoot                                string
	Source, MountRoot                         string
	previousBuilds                            []retryBuild
	ID, Environment, Inventory, Binding, Root string
	Mounts                                    []config.DevMount
	Client, Cache                             retryComponent
	Routes                                    []retryRoute
	Failed                                    []requestItem
	problem                                   error
}
type retryBuild struct{ Host, Component, SHA256 string }
type retryRoute struct{ Config, Suite, Profile, Hash string }
type retryComponent struct {
	Binary string
	Flags  []string
	Hidden bool
}

func fileFingerprint(path string) (string, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

// Three suites changed just their offline reference filename. Accept the
// original digest only if restoring that one line reproduces every byte.
func (r retryRoute) matches() bool {
	raw, err := os.ReadFile(r.Config)
	if err != nil {
		return false
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) == r.Hash {
		return true
	}
	line := []byte("\nreference_environment: 16-tikv.yaml\n")
	if bytes.Count(raw, line) != 1 {
		return false
	}
	original := bytes.Replace(raw, line, []byte("\nreference_environment: 16-TiKV.yaml\n"), 1)
	return fmt.Sprintf("%x", sha256.Sum256(original)) == r.Hash
}

func retryFlags(c config.Component) retryComponent {
	r := retryComponent{Binary: c.Binary}
	if c.LocalPath != "" {
		r.Binary = "local:" + c.LocalPath
	}
	for key, v := range c.Flags {
		if v.FromEnv != "" || configfile.Redact(map[string]string{key: v.Literal})[key] == "[REDACTED]" {
			r.Hidden = true
			continue
		}
		r.Flags = append(r.Flags, key+"="+v.Literal)
	}
	slices.Sort(r.Flags)
	return r
}

func captureRetry(o runner.Options, steps []sequenceStep) *retryRecipe {
	r := &retryRecipe{Environment: o.EnvironmentPath, RequireDirectCTO: o.RequireDirectCTO}
	if o.DevTarget != nil {
		r.Mounts, r.Binding = o.DevTarget.BorrowedBinding()
	} else if d := o.Development; d != nil {
		r.Root = filepath.Dir(d.Root)
		r.Client, r.Cache = retryFlags(d.Client), retryFlags(d.Cache)
	} else {
		return nil
	}
	if r.Environment != "devtest-inline" {
		r.Inventory, r.problem = fileFingerprint(r.Environment)
		if r.problem != nil {
			return r
		}
	}
	for _, s := range steps {
		hash, err := fileFingerprint(s.Config)
		if err != nil {
			r.problem = err
			return r
		}
		r.Routes = append(r.Routes, retryRoute{s.Config, s.Suite, s.profile, hash})
	}
	return r
}

func (x *devExecution) persistRetry() error {
	r := x.retry
	if r.problem != nil {
		return r.problem
	}
	r.ID = x.ID
	used := map[string]bool{}
	for _, item := range x.Request.Required {
		if item.Status != string(report.Fail) {
			continue
		}
		if item.Batch < 1 || item.Batch > len(x.Planned) || item.Batch > len(x.Batches) || item.Batch > len(r.Routes) || item.Scenario == "" {
			return fmt.Errorf("缺少场景信息")
		}
		b := x.Batches[item.Batch-1]
		if !b.Clean || !slices.ContainsFunc(b.Cases, func(c devCase) bool {
			return c.ID == item.Case && c.Scenario == item.Scenario && c.Status == report.Fail
		}) {
			return fmt.Errorf("失败证据或资源回收未确认")
		}
		if len(r.Mounts) > 0 {
			if len(b.Mounts) != len(r.Mounts) {
				return fmt.Errorf("缺少挂载身份证据")
			}
			for _, a := range b.Mounts {
				if r.Source == "" {
					r.Source, r.MountRoot = a.Identity.Source, a.Identity.Root
				}
				if r.Source == "" || r.MountRoot == "" || a.Identity.Source != r.Source || a.Identity.Root != r.MountRoot {
					return fmt.Errorf("挂载源或根目录不一致")
				}
			}
		}
		for _, kind := range x.Planned[item.Batch-1].Components {
			used[kind] = true
		}
		r.Failed = append(r.Failed, item)
	}
	if !used["client"] {
		r.Client = retryComponent{}
	}
	if !used["cache"] {
		r.Cache = retryComponent{}
	}
	if r.Client.Hidden || r.Cache.Hidden {
		return fmt.Errorf("含脱敏启动参数，请重新指定完整配置运行")
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err = privateTree(retryDir); err != nil {
		return err
	}
	if err = privateRetryPath(devReportRoot, true); err != nil {
		return err
	}
	if err = privateRetryPath(retryDir, true); err != nil {
		return err
	}
	return report.AtomicWrite(retryDir, x.ID+".json", data)
}

func privateRetryPath(path string, dir bool) error {
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if st.IsDir() != dir || !dir && !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || int(st.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return fmt.Errorf("重跑记录需要当前用户独占的本地文件或目录")
	}
	return nil
}

var retryPrefix = regexp.MustCompile("^[0-9a-f]{8,31}$")
var retryID = regexp.MustCompile("^[0-9a-f]{32}$")

func loadRetry(ref string) (*retryRecipe, error) {
	id := ref
	root := devReportRoot
	if !retryID.MatchString(ref) {
		path, err := filepath.Abs(ref)
		if err != nil {
			return nil, err
		}
		if oneOf(filepath.Base(path), "report.json", "report.html") {
			path = filepath.Dir(path)
		}
		current, _ := filepath.Abs(devReportRoot)
		legacy, _ := filepath.Abs(legacyDevRoot)
		if filepath.Dir(path) == legacy {
			root = legacyDevRoot
		} else if filepath.Dir(path) != current {
			return nil, fmt.Errorf("expected a local devtest execution ID or report path")
		}
		if !retryID.MatchString(filepath.Base(path)) {
			return nil, fmt.Errorf("expected a local devtest execution ID or report path")
		}
		id = filepath.Base(path)
	}
	if ref == id {
		if _, e := os.Lstat(filepath.Join(root, id)); os.IsNotExist(e) {
			root = legacyDevRoot
		}
	}
	dir := filepath.Join(root, id)
	if !archivedPathAllowed(filepath.Join(dir, "report.json")) {
		return nil, fmt.Errorf("找不到可信的本地开发自测报告 %s", id)
	}
	records := filepath.Join(root, ".rerun")
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		return nil, err
	}
	var x devExecution
	if json.Unmarshal(data, &x) != nil || x.ID != id || x.Finished.IsZero() || x.Request == nil {
		return nil, fmt.Errorf("原报告不完整，无法重跑")
	}
	var failed []requestItem
	for _, item := range x.Request.Required {
		if item.Status == string(report.Fail) {
			failed = append(failed, item)
		}
	}
	if len(failed) == 0 {
		return nil, fmt.Errorf("没有明确 FAIL 的场景，未执行重跑")
	}
	path := filepath.Join(records, id+".json")
	for _, p := range []string{root, records, path} {
		if err = privateRetryPath(p, p != path); err != nil {
			return nil, fmt.Errorf("缺少可信的本地重跑记录，旧报告或脱敏配置需重新指定原始选项: %w", err)
		}
	}
	data, err = os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r retryRecipe
	if json.Unmarshal(data, &r) != nil || r.ID != id || r.Environment != x.Environment || len(failed) != len(r.Failed) {
		return nil, fmt.Errorf("重跑记录与报告不匹配")
	}
	for i, f := range failed {
		a := r.Failed[i]
		if a.Batch < 1 || a.Batch > len(r.Routes) || a.Batch != f.Batch || a.Case != f.Case || a.Scenario == "" || a.Scenario != f.Scenario || a.Profile != f.Profile || a.Status != f.Status {
			return nil, fmt.Errorf("失败场景与原记录不匹配")
		}
	}
	for _, check := range x.Checks {
		if check.Actual != "" {
			r.previousBuilds = append(r.previousBuilds, retryBuild{check.Host, check.Component, check.Actual})
		}
	}
	r.reportRoot = root
	return &r, nil
}

// Re-select through the ordinary catalog first. A single case can have many
// profiles. Intersect with the failed routes before any online preflight.
func (r *retryRecipe) filter(o runner.Options, available []sequenceStep) ([]sequenceStep, error) {
	now := captureRetry(o, nil)
	if now == nil || now.problem != nil || now.Environment != r.Environment || now.Binding != r.Binding || now.Inventory != r.Inventory {
		return nil, fmt.Errorf("环境清单或挂载绑定已改变，停止重跑")
	}
	var result []sequenceStep
	last := 0
	for _, item := range r.Failed {
		route := r.Routes[item.Batch-1]
		index := slices.IndexFunc(available, func(s sequenceStep) bool {
			return s.Config == route.Config && s.Suite == route.Suite && s.profile == item.Profile && s.profile == route.Profile && slices.Contains(s.ids, item.Case)
		})
		if index < 0 {
			return nil, fmt.Errorf("原场景不可用 %s/%s", item.Case, item.Profile)
		}
		if item.Batch != last {
			if !route.matches() {
				return nil, fmt.Errorf("套件已改变 %s", route.Config)
			}
			step := available[index]
			step.ids, step.reasons, step.outside = nil, map[string][]string{}, nil
			result = append(result, step)
			last = item.Batch
		}
		s := &result[len(result)-1]
		s.ids = append(s.ids, item.Case)
		s.reasons[item.Case] = []string{"rerun:" + r.ID}
	}
	return result, nil
}

// Resolve a renamed public inventory without changing the original recipe.
// The ordinary route, mount and scenario checks still run before execution.
func (r *retryRecipe) resolveInventory() error {
	if _, err := os.Lstat(r.Environment); !os.IsNotExist(err) {
		return err
	}
	root, err := filepath.Abs(devEnvironmentDir)
	if err != nil {
		return err
	}
	old, err := filepath.Abs(r.Environment)
	if err != nil {
		return err
	}
	if filepath.Dir(old) != root && !(filepath.Dir(old) == filepath.Join(root, "managed") && config.ResolveInventoryPath(old) != old) {
		return fmt.Errorf("原环境清单不存在 %s", old)
	}
	current, err := publicEnvironment(envStem(old))
	if err != nil {
		return err
	}
	hash, err := fileFingerprint(current)
	if err != nil {
		return err
	}
	if hash != r.Inventory {
		return fmt.Errorf("原环境清单 %s 已改名且内容已变，停止重跑。请按当前环境重新规划，原报告仍保留。", r.Environment)
	}
	r.Environment = current
	return nil
}

func rerunDev(ctx context.Context, args []string, out, log io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(log, err); return 2 }
	if len(args) == 0 {
		return fail(fmt.Errorf("usage: ./devtest rerun ID|REPORT [--dry-run] [--client-binary PATH] [--cache-binary PATH]"))
	}
	f := flag.NewFlagSet("rerun", flag.ContinueOnError)
	f.SetOutput(log)
	dry := f.Bool("dry-run", false, "preview failed scenarios offline")
	client := f.String("client-binary", "", "replacement client build")
	cache := f.String("cache-binary", "", "replacement cache build")
	wait := f.Duration("lock-wait", 0, "wait for the original environment")
	if err := f.Parse(args[1:]); err != nil {
		return 2
	}
	empty := false
	f.Visit(func(v *flag.Flag) {
		if v.Value.String() == "" {
			empty = true
		}
	})
	if empty || f.NArg() != 0 || *wait < 0 || duplicateOption(args[1:], "dry-run", "client-binary", "cache-binary", "lock-wait") {
		return fail(fmt.Errorf("invalid rerun options"))
	}
	ref := args[0]
	if retryPrefix.MatchString(ref) {
		record, err := queryExecution(ref, "", "")
		if err != nil {
			return fail(err)
		}
		ref = record.ID
	}
	r, err := loadRetry(ref)
	if err != nil {
		return fail(err)
	}
	cmd := []string{"run"}
	if *dry {
		cmd = []string{"plan", "--summary"}
	}
	cmd = append(cmd, "--lock-wait", wait.String())
	if r.Environment != "devtest-inline" {
		if err := r.resolveInventory(); err != nil {
			return fail(err)
		}
		cmd = append(cmd, "--environment", r.Environment)
	}
	if len(r.Mounts) > 0 {
		if *client != "" || *cache != "" {
			return fail(fmt.Errorf("已有挂载无法替换二进制，请使用受控模式"))
		}
		for _, m := range r.Mounts {
			cmd = append(cmd, "--mount", m.Path)
			if m.Worker != "" {
				cmd = append(cmd, "--worker", m.Worker)
			}
		}
		cmd = append(cmd, "--suite", r.Routes[r.Failed[0].Batch-1].Suite)
	} else {
		cmd = append(cmd, "--managed", "--work-root", r.Root)
		for _, entry := range []struct {
			name        string
			component   retryComponent
			replacement string
		}{{"client", r.Client, *client}, {"cache", r.Cache, *cache}} {
			binary := entry.component.Binary
			if entry.replacement != "" {
				binary = entry.replacement
			}
			if binary != "" {
				cmd = append(cmd, "--"+entry.name+"-binary", binary)
			}
			for _, v := range entry.component.Flags {
				cmd = append(cmd, "--"+entry.name+"-flag", v)
			}
		}
	}
	seen := map[string]bool{}
	for _, item := range r.Failed {
		if !seen[item.Case] {
			cmd = append(cmd, "--case", item.Case)
			seen[item.Case] = true
		}
		fmt.Fprintf(log, "原失败场景 %s / %s · %s\n", item.Case, item.Profile, item.Scenario)
	}
	return planOrRun(context.WithValue(ctx, retryKey{}, r), cmd, out, log, true)
}
