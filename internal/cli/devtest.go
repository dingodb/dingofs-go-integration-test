package cli

import (
	"context"

	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"dingofs-test/internal/config"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
	"dingofs-test/internal/testscope"
)

const devUsage = `  选测范围 · --module 为默认样本，--case 可能选中多个场景，--profile 精确指定场景
  --smoke 要求原冒烟样本，--run smoke 根据环境适配。集成严格覆盖用 --strict-coverage，自测用 --require-all
  ./devtest cases check ID | cases check --file PATH
  ./devtest cases list
  ./devtest cases profiles ID [--target NAME]
  ./devtest plan|run [--target NAME | --environment FILE] --case ID (--profile NAME | --all-profiles)
  ./devtest plan|run [--target NAME | --environment FILE] --suite 目录/文件[#套件名]
  ./devtest plan|run [--target NAME | --environment FILE] --run 计划名
  ./devtest report start|stop|restart|status
  ./devtest report [ID | --execution ID | --run ID | --last] [--target NAME] [--case ID] [--profile NAME] [--failed]
  ./devtest credentials check [--target NAME]
  ./devtest coverage [--require-complete] [--format json] EXECUTION_ID ...
  ./devtest history [--type TYPE] [--scope case|suite|run] [--case ID] [--profile NAME] [--target NAME] [--limit N] [--format json] [--refresh-index | --reindex | --import-full output/full-matrix/DIR]
  ./devtest status [--target NAME]
  ./devtest clients [ID | --execution ID] [--case ID] [--conf | --logs]
  ./devtest features [list|validate] [--format json]
  ./devtest cases|plan|run --feature ID ... [--module ID] [--target NAME]
  ./devtest plan|run --feature ID [--all-profiles | --environment-profile NAME] [--smoke]
  ./devtest cleanup --target NAME [--host HOST] [--apply]
  ./devtest clients [--last | --run ID] [--case ID] [--role ROLE] [--history] [--conf | --logs] [--output DIR] [--format json]
  ./devtest config show --target NAME [--component client|remote-cache] [--host HOST] [--profile PROFILE]
  ./devtest config diff --left NAME --right NAME [--component client|remote-cache]
  ./devtest environment status [--target NAME | --environment FILE]
  ./devtest environments [list | show NAME | inspect NAME [--offline] [--format json]]
  ./devtest rerun ID|REPORT [--dry-run] [--client-binary PATH] [--cache-binary PATH] [--lock-wait DURATION]
  ./devtest modules [list | pending]
  ./devtest modules check --target NAME [--module ID] [--client-binary PATH [--cache-binary PATH]] [--format json]
  ./devtest preflight --target NAME --attached|--integration|--dev [--client-binary PATH] --module ID
  ./devtest cases [--module ID] [--target NAME | --mount [HOST:]PATH] [--format json]
  ./devtest plan|run --target NAME [--attached | --integration | --managed] [--module ID --require-all | --case ID ... | --smoke]
  ./devtest plan|run --attached [--environment FILE | --target NAME] [--smoke] [--module ID] [--case ID ...]
  ./devtest plan|run --mount [HOST:]PATH [--mount [HOST:]PATH] [--worker HOST ...] [--environment FILE | --target NAME] [--smoke] [--module ID] [--case ID ...]
  ./devtest plan|run [--smoke] [--module ID] [--case ID ...] [--environment FILE] [--client-binary PATH] [--cache-binary PATH] [--client-flag KEY=VALUE] [--cache-flag KEY=VALUE] [--work-root DIR]
  ./devtest plan|run --target NAME --integration --run NAME
  ./devtest plan|run --target NAME (--attached | --mount PATH [--mount PATH] | --dev --client-binary PATH) --run smoke|regular|full [--require-all]
  ./devtest plan|run --dev --client-binary PATH --target NAME [--module ID | --case ID ... | --smoke]
  ./devtest attached|integration --target NAME [--smoke | --module ID]
  ./devtest [dev] CLIENT [--cache-binary CACHE --module distributed-cache] [--target NAME] [--mds-target NAME] [--module ID] [--worker HOST] [--suite quick|smoke|standard|recovery|full|regression|extended] [--case ID ...] [--dry-run | --preflight] [--baseline CLIENT]
  ./devtest --mount PATH [--mount PATH] [--worker HOST [--worker HOST]] [--target NAME] [--suite smoke|quick|regression|integration] [--case ID ...] [--dry-run | --preflight]
`

const (
	attachedSuite = "configs/suites/filesystem/existing-mounts.yaml"
	devRuns       = "configs/runs/selftest/"
)

type devOptions struct {
	cacheBuild, mdsTarget, module           string
	wait                                    time.Duration
	runScope                                *devRunScope
	attached, explicitDev, requireAll       bool
	client, target, worker, suite, baseline string
	testCases                               []string
	mount, secondMount, secondWorker        string
	dry, preflight                          bool
}

var targetName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,62}$`)

func (o *devOptions) bindMounts(f *flag.FlagSet) {
	f.StringVar(&o.target, "target", "", "named inventory (see ./devtest environments)")
	pair := func(first, second *string) func(string) error {
		return func(value string) error {
			switch {
			case strings.TrimSpace(value) == "":
				return fmt.Errorf("empty value")
			case *first == "":
				*first = value
			case *second == "":
				*second = value
			default:
				return fmt.Errorf("at most two values")
			}
			return nil
		}
	}
	f.Func("worker", "registered host alias, one per mount or one for both", pair(&o.worker, &o.secondWorker))
	f.Func("mount", "borrow an existing DingoFS mount root, repeat for two clients", pair(&o.mount, &o.secondMount))
}

func parseDev(args []string, stderr io.Writer) (devOptions, error) {
	var o devOptions
	f := flag.NewFlagSet("devtest", flag.ContinueOnError)
	f.SetOutput(stderr)
	o.bindMounts(f)
	f.StringVar(&o.cacheBuild, "cache-binary", "", "local cache build for isolated distributed-cache tests")
	f.StringVar(&o.mdsTarget, "mds-target", "", "override dev.mds with a named service inventory")
	f.StringVar(&o.module, "module", "", "filter same-host cases by business module")
	f.DurationVar(&o.wait, "lock-wait", 0, "wait for a busy environment (default fail fast)")
	f.StringVar(&o.suite, "suite", "", "default smoke for one mount, quick for two mounts or a binary")
	f.Func("case", "case ID in the selected suite (repeatable)", func(id string) error {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("--case requires a nonempty Case ID")
		}
		o.testCases = append(o.testCases, id)
		return nil
	})
	f.StringVar(&o.baseline, "baseline", "", "on an assertion failure only, compare with this client build")
	f.BoolVar(&o.dry, "dry-run", false, "offline selection without SSH or execution")
	f.BoolVar(&o.preflight, "preflight", false, "probe existing mounts or publish and check a client, without creating a filesystem")
	f.Usage = func() { fmt.Fprint(stderr, devUsage); f.PrintDefaults() }
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		o.client, args = args[0], args[1:]
	}
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if o.wait < 0 {
		return o, fmt.Errorf("--lock-wait must not be negative")
	}
	if duplicateOption(args, "cache-binary", "lock-wait", "mds-target", "module", "target", "suite", "baseline", "dry-run", "preflight") {
		return o, fmt.Errorf("duplicate devtest option")
	}
	var missing string
	f.Visit(func(opt *flag.Flag) {
		if !oneOf(opt.Name, "worker", "mount", "case") && strings.TrimSpace(opt.Value.String()) == "" {
			missing = opt.Name
		}
	})
	if missing != "" {
		return o, fmt.Errorf("empty --%s", missing)
	}
	if o.client == "" && f.NArg() == 1 {
		o.client = f.Arg(0)
	} else if f.NArg() != 0 {
		return o, fmt.Errorf("expected exactly one client file")
	}
	return o.validateSelection()
}

func (o devOptions) validateSelection() (devOptions, error) {
	if (o.client == "") == (o.mount == "") {
		return o, fmt.Errorf("provide either a client binary or --mount\n%s", devUsage)
	}
	if o.secondWorker != "" && o.secondMount == "" {
		return o, fmt.Errorf("two workers require two --mount paths")
	}
	if o.cacheBuild != "" {
		if o.client == "" || o.module != "distributed-cache" {
			return o, fmt.Errorf("--cache-binary requires CLIENT and --module distributed-cache")
		}
		if o.suite == "" {
			o.suite = "smoke"
		}
		if !oneOf(o.suite, "smoke", "integration") {
			return o, fmt.Errorf("dev.remote_cache supports smoke or integration")
		}
	}
	if o.mount != "" {
		if o.mdsTarget != "" || o.module != "" {
			return o, fmt.Errorf("--mds-target and --module require a client binary in this entry")
		}
		if o.baseline != "" {
			return o, fmt.Errorf("--baseline requires a client binary")
		}
		fast := "smoke"
		if o.secondMount != "" {
			fast = "quick"
		}
		if o.suite == "" {
			o.suite = fast
			// Without an explicit suite let --case select any compatible
			// case, including cases outside the short default.
			if len(o.testCases) > 0 {
				o.suite = "integration"
			}
		}
		o.suite = borrowedSuite(o.suite, o.secondMount != "")
		if o.suite != fast && o.suite != "integration" {
			return o, fmt.Errorf("selected mounts support --suite %s or integration", fast)
		}
	} else if o.suite == "" {
		o.suite = "quick"
		if o.module != "" || len(o.testCases) > 0 {
			o.suite = "extended"
		}
	}
	if o.mount == "" && o.cacheBuild == "" && !oneOf(o.suite, "smoke", "quick", "standard", "recovery", "full", "regression", "extended") {
		return o, fmt.Errorf("devtest BLOCKED [suite] unknown dev suite %q", o.suite)
	}
	if o.target != "" && !targetName.MatchString(o.target) {
		return o, fmt.Errorf("invalid target name")
	}
	if o.preflight && o.dry || o.baseline != "" && (o.dry || o.preflight) {
		return o, fmt.Errorf("--dry-run, --preflight and --baseline are mutually exclusive")
	}
	return o, nil
}

func devMain(ctx context.Context, args []string, stdout, stderr io.Writer) (code int) {
	if len(args) > 0 {
		switch args[0] {
		case "credentials":
			return credentialsCommand(args[1:], stdout, stderr)
		case "coverage":
			return coverageCommand(args[1:], stdout, stderr)
		case "report", "history", "status":
			if args[0] == "report" && len(args) == 2 && slices.Contains([]string{"start", "stop", "status", "restart", "_serve"}, args[1]) {
				if err := manageReports(args[1], stdout); err != nil {
					fmt.Fprintln(stderr, err)
					return 1
				}
				return 0
			}
			return executionCommand(args[0], args[1:], stdout, stderr)
		case "cleanup":
			return cleanupCommand(ctx, args[1:], stdout, stderr)
		case "clients":
			return clientsCommand(args[1:], stdout, stderr)
		case "config":
			return configPreview(args[1:], stdout, stderr)
		case "dev":
			if len(args) < 2 || strings.HasPrefix(args[1], "-") {
				fmt.Fprintln(stderr, "usage: ./devtest dev CLIENT [options]")
				return 2
			}
			args = args[1:]
		case "attached", "integration":
			mode := "--managed"
			if args[0] == "attached" {
				mode = "--attached"
			}
			command := "run"
			scope := false
			for _, arg := range args[1:] {
				key, value, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
				if !strings.HasPrefix(arg, "-") {
					continue
				}
				if key == "dry-run" {
					if value != "" && value != "true" {
						fmt.Fprintln(stderr, "use --dry-run to preview")
						return 2
					}
					command = "plan"
				}
				if oneOf(key, "smoke", "module", "case", "domain", "tag", "suite", "feature", "run") {
					scope = true
				}
			}
			args = append([]string{command, mode}, args[1:]...)
			if !scope {
				args = append(args, "--smoke")
			}
		case "rerun":
			return rerunDev(ctx, args[1:], stdout, stderr)
		case "environments":
			if len(args) > 1 && args[1] == "inspect" {
				return inspectDev(ctx, args[2:], stdout, stderr)
			}
			if len(args) > 1 && args[1] == "status" {
				return devStatus(ctx, args[2:], stdout, stderr)
			}
			return devEnvironments(args[1:], stdout, stderr)
		case "features":
			return featuresMain(args[1:], stdout, stderr)
		case "modules", "cases":
			if args[0] == "modules" && len(args) > 1 && args[1] == "check" {
				return checkModules(ctx, args[2:], stdout, stderr)
			}
			if args[0] == "cases" && len(args) > 1 && args[1] == "profiles" {
				return Main(ctx, args, stdout, stderr)
			}
			if args[0] == "cases" {
				for _, arg := range args[1:] {
					name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
					if strings.HasPrefix(arg, "-") && oneOf(name, "target", "environment", "mount", "worker", "attached", "managed") {
						return compatibleCases(ctx, args[1:], stdout, stderr)
					}
				}
			}
			if len(args) == 1 || strings.HasPrefix(args[1], "-") {
				args = append([]string{args[0], "list"}, args[1:]...)
			}
			return Main(ctx, args, stdout, stderr)
		}
	}
	if len(args) > 1 && args[0] == "environment" && args[1] == "status" {
		return devStatus(ctx, args[2:], stdout, stderr)
	}
	if len(args) > 0 && oneOf(args[0], "plan", "run", "preflight") {
		return planOrRun(ctx, args, stdout, stderr, true)
	}
	o, err := parseDev(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return o.runSelection(ctx, stdout, stderr)
}

func (o devOptions) runSelection(ctx context.Context, stdout, stderr io.Writer) (code int) {
	if !o.dry && !o.preflight {
		var finish func(*int)
		name := o.suite
		if o.runScope != nil {
			name = "dev/" + o.runScope.name
		}
		if o.module != "" {
			name = o.module
		}
		ctx, finish = beginExecution(ctx, "", "dev", name, o.target, time.Now().UTC(), stderr, "devtest", selectionScope(len(o.testCases) > 0, false))
		defer finish(&code)
	}
	return o.compare(ctx, stderr, func(options devOptions) int {
		return options.execute(ctx, stdout, stderr)
	})
}

// A comparison is diagnostic only. Never replace the original result or
// launch another test for an infrastructure, coverage or cleanup failure.
func (o devOptions) compare(ctx context.Context, stderr io.Writer, execute func(devOptions) int) int {
	code := execute(o)
	if code == 1 && o.baseline != "" && ctx.Err() == nil {
		fmt.Fprintln(stderr, "候选版本断言失败，使用对照版本新建文件系统复测，保留原结论。")
		o.client, o.baseline = o.baseline, ""
		comparison := execute(o)
		fmt.Fprintf(stderr, "candidate_exit=%d baseline_exit=%d\n", code, comparison)
	}
	return code
}

func (d devOptions) mountInputs() ([]config.DevMount, string) {
	mounts := []config.DevMount{{Worker: d.worker, Path: d.mount}}
	if d.secondMount == "" {
		return mounts, attachedSuite
	}
	worker := d.secondWorker
	if worker == "" {
		worker = d.worker
	}
	return append(mounts, config.DevMount{Worker: worker, Path: d.secondMount}), attachedSuite
}

func (d devOptions) execute(ctx context.Context, stdout, stderr io.Writer) int {
	blocked := func(stage string, err error) int {
		if x := recording(ctx); x != nil {
			x.problem(stage + " " + err.Error())
		}
		fmt.Fprintf(stderr, "devtest BLOCKED [%s] %v\n", stage, err)
		if ctx.Err() != nil {
			return 130
		}
		return 2
	}
	var client, cacheFile *os.File
	var digest string
	if d.client != "" {
		info, err := os.Stat(d.client)
		if err != nil {
			return blocked("client", err)
		}
		if !info.Mode().IsRegular() {
			return blocked("client", fmt.Errorf("expected a regular client file"))
		}
		client, err = os.Open(d.client)
		if err != nil {
			return blocked("client", err)
		}
		defer client.Close()
		digest, err = executor.HashBuild(client)
		if err != nil {
			return blocked("client", err)
		}
	}
	envPath, err := publicEnvironment(d.target)
	if err != nil {
		return blocked("environment", err)
	}
	helper, err := os.Executable()
	if err != nil {
		return blocked("runner", err)
	}
	var target *config.DevTarget
	var runName, configPath string
	reportContext := &report.Context{Version: 1, Trigger: "devtest"}
	args := []string{"devtest"}
	if d.mount != "" {
		mounts, suitePath := d.mountInputs()
		configPath = suitePath
		target, err = config.NewDevMountTarget(envPath, mounts)
		if err != nil {
			return blocked("environment", err)
		}
		runName = "dev-attached-" + d.suite
		fmt.Fprintf(stdout, "environment=%s mode=attached suite=%s\n", target.ID, d.suite)
		for i, m := range mounts {
			worker := m.Worker
			if worker == "" {
				worker = "local"
			} else {
				args = append(args, "--worker", worker)
			}
			args = append(args, "--mount", m.Path)
			fmt.Fprintf(stdout, "client%d worker=%s mount=%s\n", i+1, worker, m.Path)
		}
	} else {
		var servicePath string
		if d.mdsTarget != "" {
			servicePath, err = publicEnvironment(d.mdsTarget)
		} else if d.explicitDev {
			modes, e := config.ReadDevModes(envPath)
			if e != nil {
				return blocked("environment", e)
			}
			if modes.DevMDS == "" || len(modes.DevHosts) == 0 {
				return blocked("environment", fmt.Errorf("--dev requires dev.client and dev.mds"))
			}
		} else if modes, e := config.ReadDevModes(envPath); e == nil && modes.DevMDS == "" {
			servicePath, err = publicEnvironment("")
		}
		if err != nil {
			return blocked("mds-target", err)
		}
		cacheDigest := ""
		if d.cacheBuild != "" {
			cacheFile, err = os.Open(d.cacheBuild)
			if err != nil {
				return blocked("cache", err)
			}
			defer cacheFile.Close()
			cacheDigest, err = executor.HashBuild(cacheFile)
			if err != nil {
				return blocked("cache", err)
			}
		}
		target, err = config.NewDevBuildTarget(envPath, servicePath, d.worker, digest, cacheDigest)
		if err != nil {
			return blocked("environment", err)
		}
		fmt.Fprintf(stdout, "environment=%s worker=%s suite=%s client_sha256=%s\n", target.ID, target.Worker, d.suite, digest)
		fmt.Fprintf(stdout, "mds_environment=%s mds=%s filesystem=create placement=same-host\n", target.Service.ID, target.MDS)
		args = append(args, d.client, "--worker", target.Worker, "--mds-target", target.ServiceName)
		configPath = devRuns + d.suite + ".yaml"
		runName = "dev-" + d.suite + "-" + digest[:12]
		reportContext.Components = map[string]string{"client": "sha256:" + digest}
		if cacheFile != nil {
			configPath = "configs/suites/cache/fill-policy.yaml"
			reportContext.Components["cache"] = "sha256:" + cacheDigest
			args = append(args, "--cache-binary", d.cacheBuild)
			fmt.Fprintf(stdout, "cache=isolated worker=%s mds=%s cache_sha256=%s\n", target.Worker, target.MDS, cacheDigest)
		}
	}
	args = append(args, "--suite", d.suite)
	if d.target != "" {
		args = append(args, "--target", d.target)
	}
	for _, id := range d.testCases {
		args = append(args, "--case", id)
	}
	o := runner.Options{LockWaitSet: true, LockWait: d.wait,
		CommandArgs:           args,
		DevTarget:             target,
		EnvironmentPath:       envPath,
		ConfigPath:            configPath,
		SuiteName:             d.suite,
		RequireSuite:          true,
		StrictCoverage:        len(d.testCases) == 0 && d.module == "",
		AllowConditionSkip:    !d.requireAll && len(d.testCases) == 0 && (d.module != "" || d.runScope != nil) && d.suite != "smoke",
		DryRun:                true,
		HelperPath:            helper,
		RunType:               "dev",
		RunName:               runName,
		ReportContext:         reportContext,
		LockNotify:            func(s string) { fmt.Fprintln(stderr, s) },
		OnRunDirectoryCreated: func(id, out string) { fmt.Fprintf(stderr, "run_id=%s output=%s\n", id, out) },
	}
	// Borrowed integration selects exactly one topology from the public
	// suite. Never publish that partial result as full integration coverage.
	if target.Attached() && d.suite == "integration" {
		count := 1
		if d.secondMount != "" {
			count = 2
		}
		o.EnvironmentProfile = config.BorrowedProfile(count, d.suite)
		o.StrictCoverage = false
	}
	if d.module != "" {
		ids, err := (businessFlags{modules: []string{d.module}}).ids()
		if err != nil {
			return blocked("module", err)
		}
		for _, id := range d.testCases {
			if !slices.Contains(ids, id) {
				return blocked("module", fmt.Errorf("case %s does not belong to module %s", id, d.module))
			}
		}
		o.BusinessCases = ids
		o.CommandArgs = append(o.CommandArgs, "--module", d.module)
	}
	if len(d.testCases) == 1 {
		o.CaseName = d.testCases[0]
	} else if len(d.testCases) > 1 {
		o.BusinessCases = d.testCases
	}
	if d.runScope != nil {
		o.BusinessCases = d.runScope.ids
		o.StrictCoverage = false
		o.RunName = "dev-" + d.runScope.name + "-" + digest[:12]
		o.CommandArgs = []string{"devtest", "run", "--dev", "--run", d.runScope.name, "--client-binary", d.client}
		if d.target != "" {
			o.CommandArgs = append(o.CommandArgs, "--target", d.target)
		}
		if d.worker != "" {
			o.CommandArgs = append(o.CommandArgs, "--worker", d.worker)
		}
		if d.requireAll {
			o.CommandArgs = append(o.CommandArgs, "--require-all")
		}
	}
	o.TaskID = fmt.Sprintf("%s-uid%d", o.RunName, os.Geteuid())
	plan, err := runner.Plan(ctx, o)
	if err != nil {
		var empty runner.NoMatchingTasks
		if d.module != "" && len(d.testCases) == 0 && errors.As(err, &empty) {
			if d.module == "distributed-cache" && d.cacheBuild == "" {
				return blocked("plan", fmt.Errorf("模块 %s 需要同时提供 --client-binary 和 --cache-binary", d.module))
			}
			targetName := d.target
			if targetName == "" {
				targetName = defaultDevTarget
			}
			hint := "可用 ./devtest modules check --target " + targetName + " 查看其他模式"
			if c, e := testscope.Load(); e == nil && len(o.BusinessCases) > 0 {
				for _, id := range o.BusinessCases {
					if reason := dedicatedReason(c, id); reason != "" {
						hint = id + " · " + reason
						break
					}
				}
			}
			return blocked("plan", fmt.Errorf("模块 %s 的 %d 个用例均未纳入同机计划 %s · %s", d.module, len(o.BusinessCases), d.suite, hint))
		}
		return blocked("plan", err)
	}
	if plan.DryRun == nil || plan.DryRun.SelectedTasks == 0 || plan.DryRun.InapplicableTasks > 0 || len(plan.ProcessFaultCases) > 0 || plan.UsesDiskFixture {
		return blocked("plan", fmt.Errorf("expected a nonempty, applicable devtest selection without faults or disk fixtures"))
	}
	// A partial explicit list must never start a client or touch a borrowed mount.
	available := map[string]bool{}
	for _, item := range plan.Items {
		if item.Applicability != "SKIP" && item.Applicability != "BLOCKED" {
			available[item.CaseID] = true
		}
	}
	for _, id := range d.testCases {
		if !available[id] {
			return blocked("coverage", fmt.Errorf("case %s is unavailable in suite %s", id, d.suite))
		}
	}
	if x := recording(ctx); x != nil && !x.Frozen {
		x.ByCase = d.runScope != nil || len(d.testCases) > 1 || d.module != "" && len(d.testCases) == 0
		x.rememberPlan(1, plan)
		x.Frozen = true
	}
	if d.runScope != nil {
		_, gaps, e := d.runScope.coverage("dev", available, d.requireAll, stdout)
		if x := recording(ctx); x != nil {
			x.Outside = append(x.Outside, gaps...)
		}
		if e != nil {
			return blocked("coverage", e)
		}
	}
	if d.module != "" && len(d.testCases) == 0 {
		fmt.Fprintf(stdout, "同机套件 %s · 模块 %s 选中 %d/%d 个用例，未选用例不计入覆盖\n", d.suite, d.module, plan.DryRun.UniqueCases, len(o.BusinessCases))
		if d.explicitDev || recording(ctx) != nil {
			missing := 0
			for _, id := range o.BusinessCases {
				if !available[id] {
					missing++
					gap := scopeGap{d.module, id, "同机计划 " + d.suite + " 未选择该用例"}
					if x := recording(ctx); x != nil {
						x.Outside = append(x.Outside, gap)
					}
					fmt.Fprintf(stdout, "未覆盖 %s · %s · %s\n", gap.Module, gap.Case, gap.Reason)
				}
			}
			if d.requireAll && missing > 0 {
				return blocked("coverage", fmt.Errorf("--require-all: 模块 %s 有 %d 个用例未纳入同机计划", d.module, missing))
			}
		}
	}
	if d.dry {
		collectModulePlan(ctx, plan.Items)
		fmt.Fprint(stdout, planSummary(plan))
		return 0
	}
	if !target.Attached() {
		reused, err := executor.PublishClient(ctx, target.Endpoint, client, target.Binary, target.SHA256)
		if err != nil {
			return blocked("publish", err)
		}
		fmt.Fprintf(stdout, "client_path=%s reused=%t\n", target.Binary, reused)
	}
	if cacheFile != nil {
		if _, err := executor.PublishBuild(ctx, target.Endpoint, cacheFile, target.CacheBinary, target.CacheSHA256, "cache"); err != nil {
			return blocked("cache publish", err)
		}
	}
	o.DryRun = false
	o.ExpectedDigest = plan.SelectionDigest
	if _, err = runner.Plan(ctx, o); err != nil {
		return blocked("preflight", err)
	}
	fmt.Fprintln(stdout, "preflight=PASS")
	if d.preflight {
		return 0
	}
	// Announce a task once, even if the case has parallel actors or nested steps.
	var progress sync.Mutex
	o.ClientNotify = func(message string) {
		progress.Lock()
		defer progress.Unlock()
		fmt.Fprintln(stderr, message)
	}
	started := make(map[string]bool)
	o.OnStep = func(step steptrace.Record) {
		if step.Status != "START" {
			return
		}
		progress.Lock()
		defer progress.Unlock()
		if !started[step.InstanceID] {
			started[step.InstanceID] = true
			fmt.Fprintf(stderr, "[%d/%d] %s %s\n", len(started), plan.DryRun.SelectedTasks, step.CaseID, step.GroupID)
		}
	}
	if x := recording(ctx); x != nil {
		o.ExecutionID = x.ID
	}
	r, err := runner.Run(ctx, o)
	recording(ctx).capture(r, err)
	if err != nil {
		fmt.Fprintln(stderr, err)
	}
	for _, c := range r.Cases {
		fmt.Fprintf(stdout, "%s %s\n", c.Status, c.ID)
	}
	s := r.Summary()
	fmt.Fprintln(stdout, s.Line())
	if output := r.Environment["output"]; output != "" {
		fmt.Fprintf(stdout, "report_html=%s/report.html\nsummary=%s/summary.json\n", output, output)
	}
	code := devResult(r, err, plan.DryRun.SelectedTasks, o.StrictCoverage, stdout, stderr)
	if code == 1 && d.explicitDev {
		var hints []string
		for _, c := range r.Cases {
			if c.Status == report.Fail {
				hints = append(hints, d.retryCommand(c.ID))
			}
		}
		if len(hints) > 0 {
			hint := strings.Join(hints, "\n")
			if x := recording(ctx); x != nil {
				x.RetryHint = hint
			}
			fmt.Fprintln(stderr, hint)
		}
	}
	return code
}

func devResult(r report.Report, err error, expected int, strict bool, stdout, stderr io.Writer) int {
	s := r.Summary()
	audit := evidence.Inspect(r)
	fmt.Fprintf(stdout, "verified_pass=%d verified_fail=%d cleanup_confirmed=%t\n", audit.VerifiedPass, audit.VerifiedFail, audit.CleanupConfirmed)
	for _, problem := range audit.Problems {
		fmt.Fprintln(stderr, "evidence:", problem)
	}
	if code := audit.ExitCode; code != 0 {
		return code
	}
	if err != nil || !audit.CleanupConfirmed || audit.VerifiedPass != s.Tasks || s.Tasks != expected || s.Statuses["PASS"] != s.Tasks || (strict && (!s.SuiteComplete || s.Verdict != "PASS")) {
		fmt.Fprintln(stderr, "devtest INCOMPLETE: not all selected assertions passed")
		return 3
	}
	return 0
}
