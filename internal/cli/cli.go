package cli

import (
	"cmp"
	"context"
	"dingofs-test/internal/config"
	"dingofs-test/internal/drivers/posixtools"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/matrixrun"
	"dingofs-test/internal/regression"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/steptrace"
	"dingofs-test/internal/suiteindex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

const usage = "DingoFS Test Runner\nUsage: dingofs-test-runner run|plan --environment FILE --case ID [--profile NAME | --all-profiles]\n       dingofs-test-runner run|plan --attached [--environment FILE | --target NAME] [--smoke] [--module ID] [--case ID ...]\n       dingofs-test-runner run|plan --mount PATH [--case ID | --suite smoke] [--output DIR] [--seed N] [--timeout 30s]\n       dingofs-test-runner run|plan --config FILE [--suite NAME] [--timeout 30s]\n       dingofs-test-runner plan --config FILE [--suite NAME] --dry-run [--describe | --summary]\n       dingofs-test-runner plan|run --run-file FILE --environment FILE\n       dingofs-test-runner resume --run-id ID [--retry-failed] [--allow-disk-fixture] [--allow-process-fault] [--allow-filesystem-control]\n" + casesUsage + "       dingofs-test-runner audit --report PATH\n       dingofs-test-runner cache recover --journal ABSOLUTE_PATH\n       dingofs-test-runner environment init --id ID [--mode attached|managed|both|cache] [--config FILE [--suite NAME] | --run-file FILE] [--cache-host NAME --cache-ip IP --cache-ports LIST --cache-work-root DIR] --output FILE\n       dingofs-test-runner environment inspect --environment FILE [--summary] [--config FILE [--suite NAME] | --run-file FILE]\n       dingofs-test-runner environment diff --environment FILE --other FILE\n       dingofs-test-runner environment migrate --environment FILE --lock-dir OLD_DIR\n       dingofs-test-runner environment status|recover (--environment FILE | --id ID [--lock-dir DIR]) [--summary] [--expected-run ID --reason TEXT]\n       dingofs-test-runner validate --environment FILE (shared inventory v2/v3/v4)\n       dingofs-test-runner validate --config FILE [--environment FILE]\n       dingofs-test-runner validate --run-file FILE [--environment FILE]\n       dingofs-test-runner suites list --config FILE\nOptions: --run-name LABEL, --run-type dev|smoke|integration|fault, --keep-report, --failed-from PATH|NAME|ID [--history-root DIR], --report-context FILE (build information and known issues), --strict-coverage (complete suite or run file), --allow-disk-fixture (run only, dedicated disk fixtures), --allow-process-fault (run only, owned processes), --task-id NAME, --lock-wait 10m, --auto-recover (run only, verify a matching interrupted managed run), --environment FILE, --upgrade (explicit unified upgrade), --allow-filesystem-control (explicit per-run filesystem management permission), --case ID (with --environment, --suite or --mount), --tag TAG, --environment-profile NAME, --client-profile ROLE=PRESET (Suite filters), --cto-mode strict_cto|auto, --cto-expiry-control (cross-client CTO failure diagnostics), --fsync-execution operations|stages (data.fsync_visibility)\n"

func suitePathArgs(args []string) []string {
	var suite, suitePrefix string
	suiteIndex := -1
	index := -1
	prefix := ""
	for i, arg := range args {
		key, value, inline := strings.Cut(arg, "=")
		if key != "--suite" && key != "-suite" && key != "--config" && key != "-config" {
			continue
		}
		if !inline {
			if i+1 == len(args) {
				continue
			}
			value = args[i+1]
		}
		if strings.HasSuffix(key, "suite") {
			suite = value
			suiteIndex, suitePrefix = i+1, ""
			if inline {
				suiteIndex, suitePrefix = i, key+"="
			}
			continue
		}
		if inline {
			index = i
			prefix = key + "="
		} else {
			index = i + 1
			prefix = ""
		}
	}
	if index >= 0 {
		file := strings.TrimPrefix(args[index], prefix)
		if path, name := suiteindex.ResolveSuiteSelection(file, suite); path != file {
			args = append([]string(nil), args...)
			args[index] = prefix + path
			if suiteIndex < 0 && name != "" {
				args = append(args, "--suite", name)
			} else if suiteIndex >= 0 && suite != "" && name != suite {
				args[suiteIndex] = suitePrefix + name
			}
		}
	}
	return args
}

func Main(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	args = suitePathArgs(inventoryPathArgs(args))
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Fprint(stdout, usage)
		fmt.Fprint(stdout, posixtools.Usage, casesUsage)
		fmt.Fprint(stdout, faultUsage, scaleUsage, moduleUsage)
		fmt.Fprint(stdout, indexUsage, coverageUsage)
		fmt.Fprintln(stdout, "Managed v4 integration: --environment FILE --server-inventory ABSOLUTE_JSON [--upgrade] (plan never upgrades)")
		fmt.Fprint(stdout, devUsage)
		fmt.Fprintln(stdout, "Multi-suite: dingofs-test-runner run|plan|validate --run-file FILE [--environment FILE]")
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Fprintf(stdout, "dingofs-test-runner dev (protocol %d)\n", executor.Protocol)
		return 0
	}
	if args[0] == "posix" {
		return posixtools.Main(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "scale" {
		return scaleMain(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "fault" {
		return faultMain(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "devtest" {
		return devMain(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "resume" {
		return resume(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "environment" {
		return environmentMain(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "audit" {
		return auditReport(args[1:], stdout, stderr)
	}
	if args[0] == "features" {
		return featuresMain(args[1:], stdout, stderr)
	}
	if args[0] == "modules" || args[0] == "specials" {
		return modulesMain(args, stdout, stderr)
	}
	if args[0] == "coverage" {
		return coverageMain(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "cases" {
		if len(args) > 1 && args[1] == "check" {
			return checkCaseIntegration(ctx, args[2:], stdout, stderr)
		}
		if len(args) > 1 && (args[1] == "plan" || args[1] == "run") {
			return draftCommand(ctx, args[1:], stdout, stderr)
		}
		return casesMain(ctx, args[1:], stdout, stderr)
	}
	if args[0] == "suites" || args[0] == "runs" || args[0] == "plan" && len(args) > 1 && args[1] == "diff" {
		return indexMain(ctx, args, stdout, stderr)
	}
	if args[0] == "validate" {
		return configurationMain(ctx, args, stdout, stderr)
	}
	if args[0] != "run" && args[0] != "plan" {
		fmt.Fprintln(stderr, "unknown command")
		return 2
	}
	return planOrRun(ctx, args, stdout, stderr, false)
}

func planOrRun(ctx context.Context, args []string, stdout, stderr io.Writer, devtest bool) (code int) {
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(stderr)
	var business businessFlags
	business.bind(f)
	f.BoolVar(&business.allProfiles, "all-profiles", false, "all profiles for one case, or ordinary routes for --feature")
	var profile, shortRun string
	if devtest {
		f.Func("run", "configs/runs 下的计划名称", func(v string) error {
			if v == "" {
				return fmt.Errorf("empty --run")
			}
			shortRun = v
			return nil
		})
	}
	f.Func("profile", "select one profile for --environment and --case", func(v string) error {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("empty --profile")
		}
		profile = v
		return nil
	})
	var managed, dev, integration bool
	if devtest {
		f.BoolVar(&dev, "dev", false, "deploy a local client build against dev.mds")
		f.BoolVar(&integration, "integration", false, "use integration.client and integration.mds")
		f.BoolVar(&managed, "managed", false, "start controlled clients in a mixed environment")
		f.BoolVar(&business.requireAll, "require-all", false, "block if any case in the selected module is outside ordinary routes")
		business.standalone = true
	}
	var development developmentFlags
	development.bind(f)
	smoke := f.Bool("smoke", false, "include general smoke")
	f.Func("special", "reserved special test", func(value string) error {
		if value == "fault" {
			return fmt.Errorf("use the independent fault plan or fault run command")
		}
		if oneOf(value, "scale", "stability") {
			return fmt.Errorf("use scale plan or scale run for metadata workloads")
		}
		if value == "performance" {
			return fmt.Errorf("%s is planned, not executable", value)
		}
		return fmt.Errorf("unknown special %q", value)
	})
	o := runner.Options{RequireSuite: true, CommandArgs: args}
	f.BoolVar(&o.KeepReport, "keep-report", false, "exclude this run from automatic report archiving")
	reportContext := f.String("report-context", "", "YAML build information and known issues for reporting only")
	summary := false
	if args[0] == "plan" {
		f.BoolVar(&summary, "summary", false, "summarize scheduling and show the case/profile matrix for a single suite in Chinese (implies --dry-run)")
		f.BoolVar(&o.DryRun, "dry-run", false, "predict batches, tasks and initial mounts from configuration without taking locks or probing hosts")
	}
	for _, option := range []struct {
		name   string
		target *string
		help   string
	}{
		{"run-name", &o.RunName, "description for this run, e.g. issue-123"},
		{"run-type", &o.RunType, "dev, smoke, integration or fault"},
		{"history-root", &o.HistoryRoot, "search this archive for --failed-from NAME or ID"},
		{"tag", &o.Tag, "select Suite cases with this exact tag"},
		{"environment-profile", &o.EnvironmentProfile, "select a named environment profile from the Suite"},
	} {
		f.Func(option.name, option.help, func(value string) error {
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("--%s requires a nonempty value", option.name)
			}
			*option.target = value
			return nil
		})
	}
	f.Func("client-profile", "select a role's client preset as ROLE=PRESET; repeat for distinct roles", func(value string) error {
		role, preset, ok := strings.Cut(value, "=")
		if !ok || strings.TrimSpace(role) == "" || strings.TrimSpace(preset) == "" || strings.Contains(preset, "=") {
			return fmt.Errorf("--client-profile requires ROLE=PRESET")
		}
		if o.ClientProfiles == nil {
			o.ClientProfiles = make(map[string]string)
		}
		if _, exists := o.ClientProfiles[role]; exists {
			return fmt.Errorf("--client-profile role %q selected more than once", role)
		}
		o.ClientProfiles[role] = preset
		return nil
	})
	f.StringVar(&o.FailedFrom, "failed-from", "", "select failed or incomplete tasks from an original report with identical configuration and seed")
	if devtest {
		f.BoolVar(&o.RequireDirectCTO, "cto-require-direct", false, "verify all eight direct CTO flags on both attached mounts")
	}
	f.StringVar(&o.CTOMode, "cto-mode", "strict_cto", "CTO checks: strict_cto or auto (delay cached cross-client updates)")
	f.BoolVar(&o.CTOExpiryControl, "cto-expiry-control", false, "compare failed cross-client CTO reads at cache expiry on the original and a separately warmed file")
	f.StringVar(&o.FsyncExecution, "fsync-execution", "operations", "execution mode for data.fsync_visibility: operations or stages")
	f.StringVar(&o.RunFile, "run-file", "", "multi-suite run selection file")
	bindProgress(&o, stderr)
	f.StringVar(&o.TaskID, "task-id", "", "task label shown to environment lock waiters")
	f.DurationVar(&o.LockWait, "lock-wait", 0, "override environment lock wait (0s fails immediately)")
	f.StringVar(&o.EnvironmentPath, "environment", "", "existing environment file (overrides config environment)")
	f.Func("case", "select a case ID (repeatable with business modules or domains, single with --suite or --mount)", func(value string) error {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("--case requires a nonempty Case ID")
		}
		business.caseIDs = append(business.caseIDs, value)
		return nil
	})
	f.BoolVar(&o.StrictCoverage, "strict-coverage", false, "require each applicable task and explicitly requested profile in the complete suite")
	allowDisk := false
	if args[0] == "run" {
		f.BoolVar(&o.AutoRecover, "auto-recover", false, "checkpoint owned managed clients and recover an interrupted matching run under the environment lock")
		f.BoolVar(&allowDisk, "allow-disk-fixture", false, "authorize dedicated privileged disk fixtures for this run")
		f.BoolVar(&o.AllowProcessFault, "allow-process-fault", false, "authorize fault injection on owned clients and isolated cache members for this run")
	}
	f.BoolVar(&o.AllowFilesystemControl, "allow-filesystem-control", false, "authorize selected filesystem management cases for this invocation")
	f.Func("server-inventory", "absolute trusted v4 server inventory JSON for managed integration runs", func(path string) error {
		if strings.TrimSpace(path) == "" {
			return fmt.Errorf("expected a trusted inventory path")
		}
		o.ServerInventory = path
		return nil
	})
	f.BoolVar(&o.Upgrade, "upgrade", false, "explicitly upgrade inventoried environment before run; plan only previews")
	var mounts devOptions
	mounts.bindMounts(f)
	f.BoolVar(&mounts.attached, "attached", false, "borrow the configured writer and reader mounts")
	f.StringVar(&o.OutputDir, "output", config.DefaultOutputDir, "artifact parent directory")
	f.Uint64Var(&o.Seed, "seed", 1, "payload seed")
	f.DurationVar(&o.Timeout, "timeout", 0, "run timeout (overrides YAML; default 30s)")
	f.StringVar(&o.ConfigPath, "config", "", "explicit YAML config")
	f.StringVar(&o.SuiteName, "suite", "", "select a suite (optional for a single suite), or smoke with --mount")
	f.BoolVar(&o.Describe, "describe", false, "include case descriptions, parameters and expanded steps in plan output")
	for _, name := range []string{"run", "profile", "all-profiles", "dev", "integration", "managed", "attached", "require-all", "work-root", "client-binary", "cache-binary", "smoke", "run-name", "run-type", "keep-report", "history-root", "report-context", "tag", "environment-profile", "failed-from", "run-file", "target", "config", "suite", "describe", "dry-run", "summary", "environment", "server-inventory", "upgrade", "strict-coverage", "allow-process-fault", "allow-filesystem-control", "allow-disk-fixture", "task-id", "lock-wait", "auto-recover", "fsync-execution", "cto-expiry-control", "cto-mode", "cto-require-direct"} {
		count := 0
		for _, arg := range args[1:] {
			if arg == "--"+name || strings.HasPrefix(arg, "--"+name+"=") || arg == "-"+name || strings.HasPrefix(arg, "-"+name+"=") {
				count++
			}
		}
		if count > 1 {
			fmt.Fprintln(stderr, "duplicate target option")
			return 2
		}
	}
	if err := f.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if devtest && shortRun != "" && (dev || mounts.attached || mounts.mount != "") {
		if dev && (mounts.attached || mounts.mount != "") {
			fmt.Fprintln(stderr, "--dev conflicts with --attached or --mount")
			return 2
		}
		scope, err := resolveDevRun(ctx, f, shortRun)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		mounts.runScope = scope
		shortRun = ""
		if dev {
			o.SuiteName = "extended"
		} else {
			o.RunName = "attached-" + scope.name
		}
	}
	if o.RequireDirectCTO && (!mounts.attached || dev || integration || shortRun != "" || profile != "" || o.SuiteName != "" || business.allProfiles) {
		fmt.Fprintln(stderr, "--cto-require-direct requires --attached with a case or module")
		return 2
	}
	if devtest && (dev || mounts.attached) && (profile != "" || business.allProfiles && len(business.features) == 0) {
		fmt.Fprintln(stderr, "单用例 --profile 或 --all-profiles 使用 Suite 定义的执行方式，不能叠加 --dev 或 --attached。请用 ./devtest cases profiles ID --target NAME 核对主机和缓存。")
		return 2
	}
	if devtest && (profile != "" || business.allProfiles && len(business.features) == 0 || strings.ContainsAny(o.SuiteName, "/#") || shortRun != "") {
		next, err := integrationArgs(f, args)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		code = planOrRun(ctx, next, stdout, stderr, false)
		if code == 2 && mounts.target == "" && o.EnvironmentPath == "" && os.Getenv("DINGOFS_TEST_ENVIRONMENT") == "" && strings.HasPrefix(next[len(next)-1], "--environment=") {
			fmt.Fprintf(stderr, "当前默认环境 %s。用 ./devtest environments 查看其他环境，用 --target NAME 明确选择。\n", defaultDevTarget)
		}
		return code
	}
	if dev {
		mounts.preflight = args[0] == "preflight"
		mounts.dry, mounts.explicitDev = args[0] == "plan", true
		mounts.wait, mounts.suite = o.LockWait, o.SuiteName
		mounts.client, mounts.cacheBuild = strings.TrimPrefix(development.client.binary, "local:"), strings.TrimPrefix(development.cache.binary, "local:")
		return mounts.devBuildCommand(ctx, f, business, *smoke, stdout, stderr)
	}
	if integration {
		if managed {
			fmt.Fprintln(stderr, "--integration conflicts with --managed")
			return 2
		}
		managed = true
	}
	o.RunFile = resolveRunPath(o.RunFile)
	if o.ServerInventory != "" && (o.EnvironmentPath == "" || (o.ConfigPath == "" && o.RunFile == "") || regression.IsManifest(o.RunFile)) {
		fmt.Fprintln(stderr, "--server-inventory requires --environment and one suite or single-environment run file")
		return 2
	}
	direct := !devtest && len(business.caseIDs) > 0 && !business.active() && !*smoke && !mounts.attached && mounts.mount == "" && o.ConfigPath == "" && o.RunFile == "" && o.EnvironmentPath != ""
	if profile != "" {
		if !direct || o.EnvironmentProfile != "" {
			fmt.Fprintln(stderr, "--profile requires --environment and a single --case without other selectors")
			return 2
		}
		o.EnvironmentProfile = profile
	}
	if business.allProfiles && len(business.features) == 0 && !direct {
		fmt.Fprintln(stderr, "--all-profiles requires --feature or --environment and --case")
		return 2
	}
	if len(business.features) > 0 {
		if business.requireAll || o.ConfigPath != "" || o.RunFile != "" || o.SuiteName != "" || business.allProfiles && o.EnvironmentProfile != "" {
			fmt.Fprintln(stderr, "--feature cannot combine with --require-all, --config, --run-file, --suite or both profile selectors")
			return 2
		}
		business.profile = o.EnvironmentProfile
		o.EnvironmentProfile = ""
		business.cacheBuild = development.cache.binary != "" || len(development.cache.flags) > 0
	}
	if summary {
		if o.Describe {
			fmt.Fprintln(stderr, "--summary and --describe are mutually exclusive")
			return 2
		}
		o.DryRun = true
	}
	entryType := "integration"
	if devtest {
		entryType = "devtest"
		if o.RunType == "" {
			o.RunType = "dev"
		}
		invalidPath := ""
		f.Visit(func(opt *flag.Flag) {
			if oneOf(opt.Name, "target", "environment") && strings.TrimSpace(opt.Value.String()) == "" {
				invalidPath = opt.Name
			}
		})
		if invalidPath != "" {
			fmt.Fprintln(stderr, "empty --"+invalidPath)
			return 2
		}
		if (managed || business.requireAll) && (o.ConfigPath != "" || o.RunFile != "") {
			fmt.Fprintln(stderr, "--managed and --require-all require a business selection")
			return 2
		}
	}
	if mounts.runScope == nil && business.requireAll && (!business.active() || len(business.caseIDs) > 0) {
		fmt.Fprintln(stderr, "--require-all requires a module or domain without --case")
		return 2
	}
	scoped := devtest && len(business.caseIDs) > 0 || *smoke || business.active() || oneOf(o.Tag, "exception", "concurrency")
	if managed && (mounts.attached || mounts.mount != "") {
		fmt.Fprintln(stderr, "--managed conflicts with --attached or --mount")
		return 2
	}
	var modeErr error
	if devtest && !mounts.attached && mounts.mount == "" && mounts.worker == "" && o.ConfigPath == "" && o.RunFile == "" && (scoped || mounts.target != "" || managed) {
		startup := managed
		f.Visit(func(opt *flag.Flag) {
			if developmentOption(opt.Name) {
				startup = true
			}
		})
		modeErr = resolveDevMode(&mounts, &o.EnvironmentPath, startup)
		if modeErr != nil {
			// Record site selection failures in the same report as preflight failures.
			mounts.target = ""
			scoped = true
		} else if !mounts.attached && mounts.mount == "" && !scoped {
			fmt.Fprintln(stderr, "managed mode requires --smoke, --module, --feature or --case")
			return 2
		}
	}
	// Preserve the standalone Runner's single-path POSIX self-test. The
	// devtest wrapper and business scopes always require real DingoFS mounts.
	if mounts.attached && (mounts.mount != "" || mounts.worker != "") {
		fmt.Fprintln(stderr, "--attached cannot be combined with --mount or --worker")
		return 2
	}
	borrowed := mounts.attached || mounts.mount != ""
	attached := mounts.attached || mounts.mount != "" && (devtest || scoped || mounts.secondMount != "" || mounts.worker != "" || mounts.target != "" || o.EnvironmentPath != "")
	if !attached {
		if mounts.worker != "" || mounts.target != "" {
			fmt.Fprintln(stderr, "--worker and --target require --mount")
			return 2
		}
		o.Mount = mounts.mount
	}
	autoScope := attached || (o.ConfigPath == "" && o.RunFile == "" && o.Mount == "" && scoped)
	if args[0] == "preflight" && (!autoScope || o.ConfigPath != "" || o.RunFile != "") {
		fmt.Fprintln(stderr, "preflight requires a business selection (--module, --case or --smoke)")
		return 2
	}
	var invalidDev string
	f.Visit(func(x *flag.Flag) {
		if developmentOption(x.Name) && (borrowed || !autoScope || x.Value.String() == "" && !strings.HasSuffix(x.Name, "-flag")) {
			invalidDev = x.Name
		}
	})
	if invalidDev != "" && borrowed {
		fmt.Fprintf(stderr, "--attached or --mount cannot be combined with --%s; startup overrides require a managed business selection\n", invalidDev)
		return 2
	}
	if invalidDev != "" {
		fmt.Fprintf(stderr, "--%s requires a non-empty value and a business selection (--smoke, --feature or --module)\n", invalidDev)
		return 2
	}
	// Business selections return before the generic flag processing below.
	o.LockWaitSet = devtest
	f.Visit(func(opt *flag.Flag) {
		if opt.Name == "lock-wait" {
			o.LockWaitSet = true
		}
	})
	if o.LockWait < 0 {
		fmt.Fprintln(stderr, "--lock-wait must not be negative")
		return 2
	}
	if direct {
		if err := validateDirectCase(f, business, o); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		var err error
		o.AllowDiskFixture = allowDisk
		if *reportContext != "" {
			o.ReportContext, err = report.LoadContext(*reportContext)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
		}
		o.HelperPath, err = os.Executable()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return directCase(ctx, args[0], o, business.caseIDs[0], business.allProfiles, summary, stdout, stderr)
	}
	if autoScope {
		var conflict string
		f.Visit(func(x *flag.Flag) {
			if len(business.features) > 0 && oneOf(x.Name, "feature", "all-profiles", "environment-profile") {
				return
			}
			if mounts.runScope != nil && x.Name == "run" {
				return
			}
			if attached && oneOf(x.Name, "cto-require-direct", "attached", "mount", "target", "worker", "suite", "environment") {
				if (x.Name == "suite" || !devtest && oneOf(x.Name, "target", "environment")) && strings.TrimSpace(x.Value.String()) == "" {
					conflict = x.Name
				}
				return
			}
			if devtest && oneOf(x.Name, "integration", "managed", "require-all", "target") {
				return
			}
			if !developmentOption(x.Name) && !oneOf(x.Name, "domain", "module", "case", "smoke", "tag", "environment", "summary", "dry-run", "describe", "keep-report", "lock-wait", "task-id", "run-name", "run-type") {
				conflict = x.Name
			}
		})
		if conflict != "" || f.NArg() != 0 || o.Tag != "" && !oneOf(o.Tag, "concurrency", "exception") {
			fmt.Fprintln(stderr, "invalid business selection option", conflict)
			return 2
		}
		var err error
		o.HelperPath, err = os.Executable()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if args[0] == "run" && !o.DryRun {
			scope := append([]string{}, business.domains...)
			if mounts.runScope != nil {
				scope = append(scope, "attached/"+mounts.runScope.name)
			}
			scope = append(scope, business.modules...)
			scope = append(scope, business.caseIDs...)
			for _, id := range business.features {
				scope = append(scope, "feature:"+id)
			}
			if *smoke {
				scope = append(scope, "smoke")
			}
			x, e := newExecution(scope)
			if e != nil {
				fmt.Fprintln(stderr, e)
				return 2
			}
			o.ExecutionID = x.ID
			var finish func(*int)
			ctx, finish = beginExecution(ctx, x.ID, "devtest", strings.Join(scope, " · "), envStem(o.EnvironmentPath), x.Started, stderr, entryType, selectionScope(len(business.caseIDs) > 0 && !business.active() && !*smoke, false))
			defer finish(&code)
			defer func() { recording(ctx).dev(x, x.dir) }()
			fmt.Fprintf(stderr, "选测检查点 %s/report.html\n", x.dir)
			oldHook := o.OnStep
			o.OnStep = func(step steptrace.Record) { oldHook(step); x.checkpoint(step) }
			ctx = context.WithValue(ctx, executionKey{}, x)
			defer func() {
				if ctx.Err() != nil {
					code = 130
				}
				if x.Finished.IsZero() {
					if code == 0 {
						code = 3
					}
					code = x.finish(code, stderr)
				}
			}()
		}
		if modeErr != nil {
			currentExecution(ctx).problem(modeErr)
			fmt.Fprintln(stderr, modeErr)
			return 2
		}
		if attached {
			return attachedCommand(ctx, args[0], mounts, business, *smoke, o, summary, stdout, stderr)
		}
		if devtest {
			fmt.Fprintln(stderr, "mode=managed environment="+o.EnvironmentPath)
			if info, e := config.ReadDevModes(o.EnvironmentPath); e == nil && len(info.IntegrationMDS) > 0 {
				fmt.Fprintf(stderr, "integration_mds=%v\n", info.IntegrationMDS)
			}
		}
		if err := development.resolve(&o); err != nil {
			currentExecution(ctx).problem(err)
			fmt.Fprintln(stderr, err)
			return 2
		}
		code = businessCommand(ctx, args[0], business, *smoke, o, summary, stdout, stderr)
		if code == 2 && devtest && len(business.caseIDs) == 1 && !business.active() && !*smoke && ctx.Value(retryKey{}) == nil {
			profileHint(stderr, business.caseIDs[0], o.EnvironmentPath)
		}
		return code
	}
	var suiteSpecified, timeoutSpecified, describeSpecified, failedSpecified bool
	f.Visit(func(x *flag.Flag) {
		switch x.Name {
		case "suite":
			suiteSpecified = true
		case "timeout":
			timeoutSpecified = true
		case "describe":
			describeSpecified = true
		case "failed-from":
			failedSpecified = true
		}
	})
	if o.ConfigPath != "" && !suiteSpecified && o.RunFile == "" && o.Mount == "" {
		name, err := config.SoleSuite(o.ConfigPath)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		o.SuiteName = name
	}
	// Legacy suite and mount paths take only a single case. Business plans
	// bind the full selection per batch and must leave CaseName empty.
	if len(business.caseIDs) > 1 {
		fmt.Fprintln(stderr, "duplicate target option: repeat --case only with --module or --domain outside --config")
		return 2
	}
	if len(business.caseIDs) == 1 {
		o.CaseName = business.caseIDs[0]
	}
	if *smoke || business.active() && (o.ConfigPath == "" || o.SuiteName == "" || o.RunFile != "" || o.Mount != "") {
		fmt.Fprintln(stderr, "select business scope alone or within one --config and --suite")
		return 2
	}
	if business.active() {
		ids, err := business.ids()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		o.BusinessCases = ids
	}
	if o.HistoryRoot != "" && o.FailedFrom == "" {
		fmt.Fprintln(stderr, "--history-root requires --failed-from")
		return 2
	}
	if failedSpecified && o.FailedFrom == "" {
		fmt.Fprintln(stderr, "--failed-from requires a report path")
		return 2
	}
	if (o.Tag != "" || o.EnvironmentProfile != "" || len(o.ClientProfiles) > 0) && (o.ConfigPath == "" || o.SuiteName == "" || o.RunFile != "" || o.Mount != "") {
		fmt.Fprintln(stderr, "--tag, --environment-profile and --client-profile require one --config and --suite")
		return 2
	}
	if o.RunFile != "" && (o.Mount != "" || o.ConfigPath != "" || suiteSpecified || o.CaseName != "") {
		fmt.Fprintln(stderr, "--run-file cannot be combined with mount/config/suite/case")
		return 2
	}
	if o.Mount != "" && suiteSpecified && (o.SuiteName != "smoke" || o.CaseName != "") {
		fmt.Fprintln(stderr, "--mount accepts --case ID or --suite smoke")
		return 2
	}
	if f.NArg() != 0 || o.RunFile == "" && (o.Mount == "") == (o.ConfigPath == "") || o.ConfigPath != "" && o.SuiteName == "" || o.Timeout < 0 || timeoutSpecified && o.Timeout == 0 || args[0] == "run" && describeSpecified {
		fmt.Fprintln(stderr, "choose mount/config, supply a nonempty --suite for multiple suites and a positive timeout")
		return 2
	}
	if o.AutoRecover && (o.Mount != "" || o.Upgrade || allowDisk || o.AllowFilesystemControl || o.AllowProcessFault || o.FailedFrom != "" || regression.IsManifest(o.RunFile)) {
		fmt.Fprintln(stderr, "--auto-recover requires an ordinary managed run without upgrades, control, faults or replay")
		return 2
	}
	if o.Mount != "" && (o.EnvironmentPath != "" || o.Upgrade || o.AllowFilesystemControl || o.AllowProcessFault || allowDisk) {
		fmt.Fprintln(stderr, "--environment, --upgrade, --allow-disk-fixture, --allow-process-fault and --allow-filesystem-control require --config or --run-file")
		return 2
	}
	conflict := false
	f.Visit(func(flag *flag.Flag) {
		if (o.ConfigPath != "" || o.RunFile != "") && (flag.Name == "seed" || flag.Name == "output") {
			conflict = true
		}
	})
	if conflict {
		fmt.Fprintln(stderr, "with --config, set seed/output in YAML")
		return 2
	}
	var err error
	if *reportContext != "" {
		o.ReportContext, err = report.LoadContext(*reportContext)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	o.HelperPath, err = os.Executable()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	projection, err := adaptIntegration(ctx, o)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if projection != nil {
		var ok bool
		ctx, ok = applyProjection(ctx, &o, projection, args[0], summary, stdout, stderr)
		if !ok || args[0] != "run" {
			defer projection.Close()
		}
		if !ok {
			return 2
		}
	}
	if regression.IsManifest(o.RunFile) {
		return regressionCommand(ctx, args[0], f, o, summary, allowDisk, stdout, stderr)
	}
	o.AllowDiskFixture = allowDisk
	var coverage *matrixrun.Coverage
	if config.RunFileVersion(o.RunFile) == 4 {
		coverage, err = matrixrun.ResolveForInventory(ctx, &o)
		if coverage != nil && len(coverage.Gaps) > 0 {
			selected := len(coverage.Targets) - coverage.Covered
			a := &runCoverage{Source: o.RunFile, Target: selected + len(coverage.Gaps), Selected: selected, Executable: selected, Gaps: coverage.Gaps}
			ctx = context.WithValue(ctx, adaptationKey{}, a)
			if args[0] == "run" || err != nil {
				a.describe(stderr)
			} else if summary {
				a.describe(stdout)
			}
			if err != nil && !summary && args[0] == "plan" {
				_ = json.NewEncoder(stdout).Encode(map[string]any{"adaptation": a, "blocked": true})
			}
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if o.FailedFrom != "" {
			// Replays show only the narrowed selection, not the original target.
			coverage = nil
		} else if args[0] == "run" {
			fmt.Fprint(stderr, matrixRunSummary(coverage))
		}
	}
	sequence := o.RunFile != "" && (o.EnvironmentPath == "" || config.RunFileVersion(o.RunFile) == 2)
	if sequence && o.EnvironmentPath != "" && o.FailedFrom == "" && o.ServerInventory == "" && !o.Upgrade {
		var ok bool
		ctx, ok = adaptSequence(ctx, args[0], o, summary, stdout, stderr)
		if !ok {
			return 2
		}
	}
	if args[0] == "run" && sequence {
		var finish func(*int)
		label := o.RunName
		if label == "" {
			label = envStem(o.RunFile)
		}
		ctx, finish = beginExecution(ctx, "", "suite", label, envStem(o.EnvironmentPath), time.Now().UTC(), stderr, entryType, "run")
		defer finish(&code)
		o.ExecutionID = recording(ctx).ID
	}
	if sequence {
		if o.FailedFrom != "" {
			fmt.Fprintln(stderr, "--failed-from requires one original selection, not a multi-environment sequence")
			return 2
		}
		return runBatches(ctx, args[0], o, stdout, stderr, summary, runner.Run)
	}
	return executeSelection(ctx, args[0], entryType, o, summary, coverage, stdout, stderr)
}

func bindProgress(o *runner.Options, stderr io.Writer) {
	var progressMu sync.Mutex
	progress := func(message string) {
		progressMu.Lock()
		defer progressMu.Unlock()
		fmt.Fprintln(stderr, message)
	}
	o.LockNotify = progress
	o.ClientNotify = progress
	o.OnRunDirectoryCreated = func(runID, outputDir string) {
		progress(fmt.Sprintf("run_id=%s output=%s", runID, outputDir))
	}
	o.OnRunNamed = func(name, id string) { progress(fmt.Sprintf("run_name=%s execution_id=%s", name, id)) }
	o.OnStep = func(step steptrace.Record) { progress(report.StepLine(step)) }
}

func executeSelection(ctx context.Context, action, entryType string, o runner.Options, summary bool, coverage *matrixrun.Coverage, stdout, stderr io.Writer) (code int) {
	var err error
	if action == "plan" {
		p, e := runner.Plan(ctx, o)
		if summary {
			_, err = io.WriteString(stdout, planSummaryWithCoverage(p, coverage))
		} else {
			err = json.NewEncoder(stdout).Encode(struct {
				runner.PlanReport
				Coverage   *matrixrun.Coverage `json:"matrix_run,omitempty"`
				Adaptation *runCoverage        `json:"adaptation,omitempty"`
			}{p, coverage, runCoverageFor(ctx)})
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if e != nil {
			fmt.Fprintln(stderr, e)
			return 2
		}
		return 0
	}
	// Single-run commands already have a unique execution ID. Preserve the
	// existing run_id/run_name announcements consumed by lock waiters.
	var finish func(*int)
	label := cmp.Or(o.RunName, o.CaseName, envStem(o.RunFile), o.SuiteName)
	if o.RunName == "" && o.CaseName == "" && o.RunFile == "" && o.ConfigPath != "" && o.SuiteName != "" {
		label = envStem(o.ConfigPath) + "#" + o.SuiteName
	}
	var frozen executionRecord
	o.OnSelection = frozen.rememberSelection
	announce := o.OnRunDirectoryCreated
	o.OnRunDirectoryCreated = func(id, dir string) {
		announce(id, dir)
		ctx, finish = beginExecution(ctx, id, "suite", label, envStem(o.EnvironmentPath), time.Now().UTC(), stderr, entryType, selectionScope(o.CaseName != "", o.RunFile != ""))
	}
	r, err := runner.Run(ctx, o)
	if finish == nil {
		ctx, finish = beginExecution(ctx, r.RunID, "suite", label, envStem(o.EnvironmentPath), r.StartedAt, stderr, entryType, selectionScope(o.CaseName != "", o.RunFile != ""))
	}
	defer finish(&code)
	entry := recording(ctx)
	entry.Started = r.StartedAt
	entry.Planned = 1
	entry.Expected = frozen.Expected
	entry.Frozen = len(entry.Expected) > 0
	entry.capture(r, err)
	if a := runCoverageFor(ctx); a != nil {
		for _, c := range r.Cases {
			if c.Executed() {
				a.Executed++
				if c.Status == report.Pass {
					a.Passed++
				}
			}
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
	}
	if r.Environment["output"] != "" {
		fmt.Fprintf(stdout, "report: %s/report.json\n", r.Environment["output"])
	}
	for _, c := range r.Cases {
		fmt.Fprintf(stdout, "%s %s\n", c.Status, c.ID)
	}
	if output := r.Environment["output"]; output != "" {
		fmt.Fprintln(stderr, r.Summary().Line())
		fmt.Fprintf(stderr, "run_name=%s duration=%s\n", r.RunName, r.FinishedAt.Sub(r.StartedAt).Round(time.Millisecond))
		fmt.Fprintf(stderr, "report_html=%s/report.html\n", output)
	}
	return r.ExitCode()
}
