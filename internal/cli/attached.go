package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/testscope"
)

func mountCaseError(id string, count int) error {
	if spec, ok := cases.ExecutionFor(id); ok {
		if want := len(spec.RequiredRoles()); want > 0 && want != count {
			return fmt.Errorf("case %s requires %d client roles, got %d attached mount(s); check the mount topology", id, want, count)
		}
	}
	return fmt.Errorf("case %s is not compatible with the selected attached suite (%d mounts); check the suite or use managed mode for remounts, process control and cache configuration", id, count)
}

// The shared regression name selects the published two-mount group only.
// Keep the original group identity for reports and retries.
func borrowedSuite(suite string, pair bool) string {
	if pair && suite == "regression" {
		return "integration"
	}
	return suite
}

// Bind only routes published for the borrowed topology. A managed profile
// must never become an attached scenario just by changing the client mode.
func attachedSequence(b businessFlags, smoke bool, tag, path, suite, env string, count int, log io.Writer) ([]sequenceStep, error) {
	fast := "smoke"
	if count == 2 {
		fast = "quick"
	}
	suite = borrowedSuite(suite, count == 2)
	filtered := b.active() || len(b.caseIDs) > 0 || tag != ""
	if suite == "" {
		suite = fast
		if filtered {
			suite = "integration"
		}
	}
	routes, err := attachedRoutes(path, suite, fast, count, smoke)
	if err != nil {
		return nil, err
	}
	c, err := testscope.Load()
	if err != nil {
		return nil, err
	}
	if !filtered && !smoke {
		for _, r := range routes {
			b.caseIDs = append(b.caseIDs, r.Case)
		}
	}
	return selectBusiness(c, routes, b, smoke, tag, env, count, log)
}

func attachedRoutes(path, suite, fast string, count int, smoke bool) ([]testscope.Route, error) {
	if suite != fast && suite != "integration" {
		return nil, fmt.Errorf("%d mount(s) support --suite %s or integration", count, fast)
	}
	listing, err := config.ListFile(path)
	if err != nil {
		return nil, err
	}
	groups, short := listing.Selections[suite], listing.Selections[fast]
	if suite == "integration" {
		for i, group := range groups {
			if group.EnvironmentProfile == config.BorrowedProfile(count, suite) {
				groups = groups[i : i+1]
				break
			}
		}
	}
	if len(groups) != 1 || len(short) != 1 || len(groups[0].Cases) == 0 || len(short[0].Cases) == 0 || groups[0].EnvironmentProfile != config.BorrowedProfile(count, suite) {
		return nil, fmt.Errorf("expected one compatible attached profile in %s", path)
	}
	var routes []testscope.Route
	quick := map[string]bool{}
	for _, id := range short[0].Cases {
		quick[id] = true
	}
	for _, id := range groups[0].Cases {
		routes = append(routes, testscope.Route{Case: id, Config: path, Suite: suite, Profile: groups[0].EnvironmentProfile, Smoke: quick[id], Sample: true})
		if quick[id] {
			routes[len(routes)-1].Quick = 1
		}
		delete(quick, id)
	}
	if smoke && len(quick) > 0 {
		return nil, fmt.Errorf("incomplete attached smoke in %s: %v", path, quick)
	}
	return routes, nil
}

func attachedCommand(ctx context.Context, command string, d devOptions, b businessFlags, smoke bool, o runner.Options, summary bool, out, log io.Writer) int {
	blocked := func(err error) int {
		currentExecution(ctx).problem(err)
		fmt.Fprintln(log, "devtest BLOCKED [attached]", err)
		return 2
	}
	path, count, err := resolveBorrowed(d, &o)
	if err != nil {
		return blocked(err)
	}
	o.AllowConditionSkip = !b.requireAll && !smoke && len(b.caseIDs) == 0 && ctx.Value(retryKey{}) == nil
	if previous, _ := ctx.Value(retryKey{}).(*retryRecipe); previous != nil && previous.RequireDirectCTO {
		for _, id := range b.caseIDs {
			if c, ok := cases.Lookup(id); ok && c.Definition.Publication != nil {
				o.RequireDirectCTO = true
				break
			}
		}
	}
	var gaps []scopeGap
	if d.runScope != nil {
		fast := "quick"
		if count == 1 {
			fast = "smoke"
		}
		routes, e := attachedRoutes(path, "integration", fast, count, false)
		if e != nil {
			return blocked(e)
		}
		available := map[string]bool{}
		for _, r := range routes {
			available[r.Case] = true
		}
		b.caseIDs, gaps, e = d.runScope.coverage("attached", available, b.requireAll, log)
		if e != nil {
			if x := recording(ctx); x != nil {
				x.Outside = append(x.Outside, gaps...)
			}
			return blocked(e)
		}
	}
	steps, err := attachedSequence(b, smoke, o.Tag, path, o.SuiteName, o.EnvironmentPath, count, log)
	if err != nil {
		if x := currentExecution(ctx); x != nil {
			x.Request = freezeRequest(steps)
		}
		return blocked(err)
	}
	if d.runScope != nil {
		steps[0].outside = append(steps[0].outside, gaps...)
		steps[0].byCase = true
		for _, s := range steps {
			for _, id := range s.ids {
				s.reasons[id] = append(s.reasons[id], "attached/"+d.runScope.name)
			}
		}
	}
	o.Tag = ""
	o.DryRun = command == "plan"
	if o.ExecutionID == "" {
		o.ExecutionID = runner.ID()
	}
	if o.RunType == "" {
		o.RunType = "dev"
	}
	fmt.Fprintf(log, "environment=%s mode=attached mounts=%d suite=%s inventory=%s\n", o.DevTarget.ID, count, steps[0].Suite, o.EnvironmentPath)
	if pair := o.DevTarget.MountPair(); pair != nil && !summary {
		fmt.Fprintln(log, pair.Summary())
	}
	return executeSequence(ctx, command, o, steps, out, log, summary, runner.Run)
}

func resolveBorrowed(d devOptions, o *runner.Options) (string, int, error) {
	if d.secondWorker != "" && d.secondMount == "" {
		return "", 0, fmt.Errorf("two workers require two --mount paths")
	}
	if d.target != "" && o.EnvironmentPath != "" {
		return "", 0, fmt.Errorf("--target and --environment are mutually exclusive")
	}
	if d.target == "" && o.EnvironmentPath == "" {
		o.EnvironmentPath = config.ResolveInventoryPath(os.Getenv("DINGOFS_TEST_ENVIRONMENT"))
	}
	if d.mount != "" {
		qualified := !strings.HasPrefix(d.mount, "/")
		if d.secondMount != "" && qualified != (!strings.HasPrefix(d.secondMount, "/")) {
			return "", 0, fmt.Errorf("use either HOST:/path or /path for all mounts")
		}
		if qualified {
			if d.worker != "" {
				return "", 0, fmt.Errorf("HOST:/path conflicts with --worker")
			}
			for _, pair := range [][2]*string{{&d.worker, &d.mount}, {&d.secondWorker, &d.secondMount}} {
				if *pair[1] == "" {
					continue
				}
				host, path, _ := strings.Cut(*pair[1], ":")
				if !config.ValidMountHost(host) || !strings.HasPrefix(path, "/") {
					return "", 0, fmt.Errorf("expected HOST:/path or a clean absolute mount path")
				}
				*pair[0], *pair[1] = host, path
			}
		}
		if source, set := os.LookupEnv("DINGOFS_TEST_MOUNT_SOURCE"); set && d.target == "" && o.EnvironmentPath == "" {
			mounts, path := d.mountInputs()
			lock := config.DirectAccess(os.Getenv("DINGOFS_ENVIRONMENT_ID"), os.Getenv("DINGOFS_ENV_LOCK_DIR"), mounts)
			target, err := config.NewDirectMountTarget(lock, source, os.Getenv("DINGOFS_TEST_MOUNT_ROOT"), mounts)
			if err != nil {
				return "", 0, fmt.Errorf("direct mounts require DINGOFS_ENVIRONMENT_ID and DINGOFS_TEST_MOUNT_SOURCE: %w", err)
			}
			o.DevTarget = target
			o.EnvironmentPath = "devtest-inline"
			return path, len(mounts), nil
		}
	}
	var err error
	if o.EnvironmentPath == "" {
		o.EnvironmentPath, err = publicEnvironment(d.target)
		if err != nil {
			return "", 0, err
		}
	}
	path := attachedSuite
	count := 2
	if d.attached {
		o.DevTarget, err = config.NewAttachedPair(o.EnvironmentPath)
	} else {
		mounts, suitePath := d.mountInputs()
		path, count = suitePath, len(mounts)
		o.DevTarget, err = config.NewDevMountTarget(o.EnvironmentPath, mounts)
	}
	if err != nil {
		return "", 0, err
	}
	return path, count, nil
}
