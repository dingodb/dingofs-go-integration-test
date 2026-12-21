package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"time"

	"dingofs-test/internal/config"
	"dingofs-test/internal/executor"
)

func cleanupCommand(ctx context.Context, args []string, out, log io.Writer) int {
	fs := flag.NewFlagSet("devtest cleanup", flag.ContinueOnError)
	fs.SetOutput(log)
	target := fs.String("target", "", "环境名（必填）")
	host := fs.String("host", "", "仅检查指定的主机别名")
	apply := fs.Bool("apply", false, "执行到期清理，默认仅预览")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *target == "" || fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	path, err := publicEnvironment(*target)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	targets, err := config.RetentionTargets(path, *host, *apply)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	mode := "预览"
	if *apply {
		mode = "执行"
	}
	code := 0
	for ep, q := range targets {
		bounded, cancel := context.WithTimeout(ctx, 2*time.Minute)
		result, err := executor.Retain(bounded, ep, q)
		cancel()
		if err != nil {
			fmt.Fprintln(log, ep.Host, err)
			code = 1
			continue
		}
		fmt.Fprintf(out, "%s  %s  到期 %d  已清理 %d  保留 %d\n", mode, ep.Host, result.Eligible, result.Removed, result.Retained)
		for _, path := range result.Paths {
			fmt.Fprintln(out, " ", path)
		}
		if result.Eligible > len(result.Paths) {
			fmt.Fprintln(out, "  仅列出前 100 项")
		}
		for _, warning := range result.Warnings {
			fmt.Fprintln(log, ep.Host, warning)
			code = 1
		}
	}
	return code
}
