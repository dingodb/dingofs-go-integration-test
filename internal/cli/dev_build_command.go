package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
)

// Validate the narrower build workflow before publishing anything. Integration
// overrides and borrowed mounts cannot be used with a temporary dev volume.
func (d devOptions) devBuildCommand(ctx context.Context, f *flag.FlagSet, b businessFlags, smoke bool, out, log io.Writer) int {
	if strings.TrimSpace(d.client) == "" {
		fmt.Fprintln(log, "--dev requires --client-binary PATH (local build)")
		return 2
	}
	if f.NArg() != 0 || len(b.modules) > 1 || len(b.caseIDs) > 1 || d.wait < 0 {
		fmt.Fprintln(log, "--dev accepts one worker, module and case and a nonnegative --lock-wait")
		return 2
	}
	var invalid string
	f.Visit(func(opt *flag.Flag) {
		switch opt.Name {
		case "run", "dev", "require-all", "client-binary", "summary", "dry-run", "case", "module", "worker", "smoke", "lock-wait":
		case "suite", "target", "cache-binary":
			if strings.TrimSpace(opt.Value.String()) == "" || smoke && opt.Name == "suite" || opt.Name == "cache-binary" && d.cacheBuild == "" {
				invalid = opt.Name
			}
		default:
			invalid = opt.Name
		}
	})
	if invalid != "" {
		fmt.Fprintf(log, "invalid option --%s for --dev\n", invalid)
		return 2
	}
	if d.runScope == nil && b.requireAll && (len(b.modules) != 1 || len(b.caseIDs) != 0) {
		fmt.Fprintln(log, "--require-all requires one module without --case")
		return 2
	}
	d.requireAll = b.requireAll
	if smoke {
		d.suite = "smoke"
	}
	if len(b.modules) == 1 {
		d.module = b.modules[0]
	}
	if len(b.caseIDs) == 1 {
		d.testCase = b.caseIDs[0]
	}
	selected, err := d.validateSelection()
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	return selected.runSelection(ctx, out, log)
}

// A same-host retry creates a fresh volume. Keep the selected suite and
// binary paths, including the separate cache build, in the suggested command.
func (d devOptions) retryCommand(id string) string {
	args := []string{"./devtest", "run", "--dev"}
	for _, p := range [][2]string{{"target", d.target}, {"worker", d.worker}, {"suite", d.suite}, {"client-binary", d.client}, {"cache-binary", d.cacheBuild}, {"module", d.module}, {"case", id}} {
		if p[1] != "" {
			v := strings.ReplaceAll(p[1], "'", "'\\''")
			args = append(args, "--"+p[0]+"='"+v+"'")
		}
	}
	return strings.Join(args, " ")
}
