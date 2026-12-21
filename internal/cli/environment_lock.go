package cli

import (
	"context"
	"dingofs-test/internal/config"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/runner"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func environmentMain(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "init" || args[0] == "inspect" || args[0] == "diff") {
		return inventoryMain(ctx, args[0], args[1:], stdout, stderr)
	}
	if len(args) == 0 || (args[0] != "status" && args[0] != "recover" && args[0] != "migrate" && args[0] != "guard") {
		fmt.Fprintln(stderr, "expected environment init|inspect|diff|status|recover|migrate|guard")
		return 2
	}
	action := args[0]
	f := flag.NewFlagSet("environment "+action, flag.ContinueOnError)
	f.SetOutput(stderr)
	file := f.String("environment", "", "environment YAML")
	summary := f.Bool("summary", false, "show occupancy and current tasks")
	id := f.String("id", os.Getenv("DINGOFS_ENVIRONMENT_ID"), "stable environment ID")
	directory := f.String("lock-dir", os.Getenv("DINGOFS_ENV_LOCK_DIR"), "shared environment lock directory")
	previous := f.String("expected-run", "", "previous owner RunID to recover")
	reason := f.String("reason", "", "resources checked and recovery justification")
	if err := f.Parse(args[1:]); err != nil {
		return 2
	}
	if f.NArg() != 0 && action != "guard" {
		fmt.Fprintln(stderr, "unexpected environment command arguments")
		return 2
	}
	s := envlock.Spec{ID: *id, Directory: *directory}
	if *file != "" {
		var err error
		s, err = config.EnvironmentAccess(*file)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		conflict := false
		f.Visit(func(x *flag.Flag) {
			if x.Name == "id" || x.Name == "lock-dir" && action != "migrate" {
				conflict = true
			}
		})
		if conflict {
			fmt.Fprintln(stderr, "--environment cannot be combined with --id or --lock-dir")
			return 2
		}
		if s.Remote == nil && s.Directory == "" {
			s.Directory = *directory
		}
	}
	if *file == "" && action != "migrate" {
		s = config.ResolveID(s)
	}
	if s.Remote == nil && s.Directory == "" {
		fmt.Fprintln(stderr, s.ID, "· 状态未知，请管理员配置 DINGOFS_ENV_LOCK_DIR")
		return 2
	}
	if action == "migrate" {
		if *file == "" || *directory == "" {
			fmt.Fprintln(stderr, "migrate requires --environment and previous --lock-dir")
			return 2
		}
		if err := envlock.Migrate(ctx, envlock.Spec{ID: s.ID, Directory: *directory}, s); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	if action == "guard" {
		if *file == "" || f.NArg() == 0 {
			fmt.Fprintln(stderr, "guard requires --environment FILE -- command")
			return 2
		}
		s.WaitTimeout = "0s"
		owner := envlock.Owner{RunID: runner.ID(), Task: filepath.Base(f.Arg(0)), Action: "guard"}
		lease, err := envlock.Acquire(ctx, s, owner, nil)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		defer lease.Close(false, "guard interrupted")
		bounded, cancel := lease.Guard(ctx)
		defer cancel()
		cmd := exec.CommandContext(bounded, f.Arg(0), f.Args()[1:]...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		err = cmd.Run()
		release := lease.Close(err == nil || cmd.Process == nil, "external command failed; verify resources")
		if release != nil {
			fmt.Fprintln(stderr, release)
			return 2
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	}
	if action == "recover" {
		if err := envlock.RecoverContext(ctx, s, *previous, *reason); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	state, err := envlock.StatusContext(ctx, s)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *summary {
		showUsage(stdout, state)
		return 0
	}
	if err = json.NewEncoder(stdout).Encode(state); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}

func showUsage(out io.Writer, state envlock.State) {
	fmt.Fprintf(out, "%s · %s", state.EnvironmentID, state.Usage())
	if state.Usage() == "待恢复" {
		fmt.Fprintf(out, " · 先核查运行 %s %s", state.Owner.RunID, state.Reason)
	}
	fmt.Fprintln(out)
	task := func(o envlock.Owner) {
		fmt.Fprintf(out, "  运行 %s · 任务 %s · 主机 %s · 开始 %s\n", o.RunID, o.Task, o.Host, o.Started.Local().Format("2006-01-02 15:04:05"))
	}
	if len(state.Readers) > 0 {
		for _, p := range state.Readers {
			task(p.Owner)
		}
	} else if state.Owner.RunID != "" && (state.Held || state.Status != "ready") {
		task(state.Owner)
	}
}

func devStatus(ctx context.Context, args []string, out, log io.Writer) int {
	if len(args) == 2 && args[0] == "--target" {
		path, err := publicEnvironment(args[1])
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		args = []string{"--environment", path}
	}
	if len(args) > 0 {
		return environmentMain(ctx, append([]string{"status", "--summary"}, args...), out, log)
	}
	paths, err := filepath.Glob("configs/environments/*.yaml")
	if err != nil || len(paths) == 0 {
		fmt.Fprintln(log, "未找到公共环境清单，请指定 --environment")
		return 2
	}
	code := 0
	for _, p := range paths {
		if filepath.Base(p) == config.StorageFilename {
			continue
		}
		s, err := config.EnvironmentAccess(p)
		if err != nil {
			fmt.Fprintln(log, p, err)
			code = 2
			continue
		}
		if s.Remote == nil && s.Directory == "" {
			fmt.Fprintln(out, s.ID, "· 状态未知，请管理员配置 DINGOFS_ENV_LOCK_DIR")
			code = 2
			continue
		}
		state, err := envlock.StatusContext(ctx, s)
		if err != nil {
			fmt.Fprintln(log, p, err)
			code = 2
			continue
		}
		showUsage(out, state)
	}
	return code
}
