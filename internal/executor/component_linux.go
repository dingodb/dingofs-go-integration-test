package executor

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/configfile"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func ArgDigest(args []string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(args, "\x00"))))
}

// ComponentPID runs before Wait can reap the owned process group leader.
// The supported foreground CLI forwards argv unchanged to a direct child.
func ComponentPID(ctx context.Context, cmd *exec.Cmd, component string, s configfile.Startup) (int, error) {
	leader := cmd.Process.Pid
	if s.Launcher != "dingo" {
		return leader, nil
	}
	want, err := os.Stat(component)
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	var mismatch string
	for {
		paths, _ := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/children", leader))
		for _, p := range paths {
			b, _ := os.ReadFile(p)
			for _, f := range strings.Fields(string(b)) {
				pid, e := strconv.Atoi(f)
				if e != nil || pid <= 1 {
					continue
				}
				group, e := syscall.Getpgid(pid)
				if e != nil || group != leader {
					continue
				}
				root := "/proc/" + f
				exe, e := os.Stat(root + "/exe")
				if e != nil || !os.SameFile(want, exe) {
					continue
				}
				raw, e := os.ReadFile(root + "/cmdline")
				if e != nil {
					continue
				}
				argv := strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00")
				if !slices.Equal(argv[1:], cmd.Args[3:]) {
					// A CLI can first execute a short-lived help probe. Also, a
					// command line can be empty while exec is switching images.
					// Never adopt such a process. Wait for the exact argv.
					mismatch = fmt.Sprintf("; observed %d component options, expected %d", len(argv)-1, len(cmd.Args)-3)
					continue
				}
				return pid, nil
			}
		}
		b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/status", leader))
		if len(b) == 0 || strings.Contains(string(b), "State:\tZ") {
			return 0, fmt.Errorf("dingo exited before launching expected component %s%s", component, mismatch)
		}
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("cannot verify dingo component %s%s: %w", component, mismatch, ctx.Err())
		case <-ticker.C:
		}
	}
}

// StartupProof records the launcher separately from the component it started.
// The argv digest is over the verified component invocation, without argv[0].
func StartupProof(cmd *exec.Cmd, s configfile.Startup, pid int, token, binary, version, expected string) (LaunchProof, error) {
	args := cmd.Args[1:]
	component := args
	if s.Launcher == "dingo" {
		component = args[2:]
	}
	p, err := observeBuild(pid, token, binary, expected, args)
	p.Startup = s
	p.LauncherVersion = version
	p.LauncherPID = cmd.Process.Pid
	p.ComponentArgsSHA = ArgDigest(component)
	return p, err
}

// CheckLauncher checks the active version before a CLI can start the wrong build.
// ComponentPID independently checks the running inode after dispatch.
func CheckLauncher(ctx context.Context, s configfile.Startup, binary string, client bool) (string, error) {
	if s.Launcher != "dingo" {
		return "", nil
	}
	name := "dingo-cache"
	prefix := []string{"cache", "start"}
	if client {
		name = "dingo-client"
		prefix = []string{"fs", "mount"}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	registry, err := os.ReadFile(filepath.Join(home, ".dingo/components/installed.json"))
	if err != nil {
		return "", fmt.Errorf("check dingo component registry: %w", err)
	}
	var entries []struct {
		Name, Path string
		Active     bool
	}
	if err := json.Unmarshal(registry, &entries); err != nil {
		return "", err
	}
	expected, err := os.Stat(binary)
	if err != nil {
		return "", err
	}
	count := 0
	for _, entry := range entries {
		if entry.Name != name || !entry.Active {
			continue
		}
		count++
		actual, e := os.Stat(filepath.Join(entry.Path, name))
		if e != nil || !os.SameFile(actual, expected) {
			return "", fmt.Errorf("active %s differs from %s", name, binary)
		}
	}
	if count != 1 {
		return "", fmt.Errorf("expected one active %s, found %d", name, count)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	version, err := Command(ctx, s.CLI, []string{"--version"}, "")
	if err != nil {
		return "", fmt.Errorf("check dingo version: %w", err)
	}
	usage, err := Command(ctx, s.CLI, append(prefix, "--help"), "")
	if err != nil || !strings.Contains(usage, "--conf") || !strings.Contains(usage, "--daemonize") {
		return "", fmt.Errorf("dingo %s help lacks managed startup flags: %v", strings.Join(prefix, " "), err)
	}
	line, _, _ := strings.Cut(strings.TrimSpace(version), "\n")
	return line, nil
}
