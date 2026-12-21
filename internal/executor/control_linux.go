package executor

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

type capture struct {
	mu       sync.Mutex
	b        []byte
	overflow bool
	total    int
}

// CommandExitError describes a confirmed process exit, not a timeout or capture failure.
type CommandExitError struct {
	Code   int
	Stderr string
	Cause  error
}

func (e *CommandExitError) Error() string {
	return fmt.Sprintf("command exit %d: %s", e.Code, e.Stderr)
}
func (e *CommandExitError) Unwrap() error { return e.Cause }

func (w *capture) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := len(b)
	w.total += n
	room := (1 << 20) - len(w.b)
	if len(b) > room {
		w.overflow = true
		b = b[:room]
	}
	w.b = append(w.b, b...)
	return n, nil
}
func (w *capture) count() int { w.mu.Lock(); defer w.mu.Unlock(); return w.total }
func (w *capture) value() (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return string(w.b), w.overflow
}

// Command never waits indefinitely, including after SIGKILL is requested.
func Command(ctx context.Context, binary string, args []string, input string) (string, error) {
	return command(ctx, binary, args, input, nil)
}

// CommandProof keeps bounded diagnostic evidence for lifecycle commands.
// Templates and general help can contain credentials, so retain sizes only.
type CommandProof struct {
	Binary                  string
	Args                    []string
	Started                 time.Time
	Duration                time.Duration
	Exit                    *int
	Timeout                 bool
	Signal, Stdout, Stderr  string
	OutputBytes, ErrorBytes int
	StdoutBody              string `json:"stdout_body,omitempty"`
	StderrBody              string `json:"stderr_body,omitempty"`
	StdoutFile              string `json:"stdout_file,omitempty"`
	StderrFile              string `json:"stderr_file,omitempty"`
}

func (p *LaunchProof) ObserveExit(state *os.ProcessState) {
	if p == nil || state == nil {
		return
	}
	n := state.ExitCode()
	if n >= 0 {
		p.Exit = &n
	} else if s, ok := state.Sys().(syscall.WaitStatus); ok && s.Signaled() {
		p.Signal = s.Signal().String()
	}
}

func ObservedCommand(ctx context.Context, binary string, args []string, p *CommandProof) (string, error) {
	return command(ctx, binary, args, "", p)
}
func command(ctx context.Context, binary string, args []string, input string, p *CommandProof) (string, error) {
	cmd := exec.Command(binary, args...)
	cmd.Stdin = strings.NewReader(input)
	stdout, stderr := &capture{}, &capture{}
	if p != nil {
		*p = CommandProof{Binary: binary, Args: args, Started: time.Now().UTC()}
		defer func() {
			p.Duration = time.Since(p.Started)
			p.Timeout = errors.Is(ctx.Err(), context.DeadlineExceeded)
			out, over := stdout.value()
			diagnostic, errOver := stderr.value()
			p.OutputBytes = stdout.count()
			p.ErrorBytes = stderr.count()
			if len(args) == 1 && (args[0] == "--tmpl" || args[0] == "--help") {
				p.Stdout = "已省略模板或帮助正文"
				if p.ErrorBytes != 0 {
					p.Stderr = "已省略模板或帮助诊断"
				}
				return
			}
			if over {
				p.Stdout = "输出超过 1 MiB，已省略"
			} else {
				p.Stdout, p.StdoutBody = configfile.RedactCommandOutput(out)
			}
			if errOver {
				p.Stderr = "输出超过 1 MiB，已省略"
			} else {
				p.Stderr, p.StderrBody = configfile.RedactCommandOutput(diagnostic)
			}
		}()
	}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.WaitDelay = time.Second
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
		if p != nil {
			var status LaunchProof
			status.ObserveExit(cmd.ProcessState)
			p.Exit = status.Exit
			p.Signal = status.Signal
		}
	case <-ctx.Done():
		err = ctx.Err()
		_ = cmd.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			err = errors.Join(err, fmt.Errorf("residual command pid=%d", cmd.Process.Pid))
		}
	}
	out, over := stdout.value()
	diagnostic, stderrOver := stderr.value()
	if over || stderrOver {
		err = errors.Join(err, fmt.Errorf("command evidence exceeds 1 MiB"))
	}
	if exit, ok := err.(*exec.ExitError); ok && !over && !stderrOver {
		return out, &CommandExitError{Code: exit.ExitCode(), Stderr: diagnostic, Cause: err}
	}
	if err != nil {
		return out, fmt.Errorf("%w: %s", err, diagnostic)
	}
	return out, nil
}

type LocalPreparation struct {
	Workspace                 configfile.Workspace `json:",omitzero"`
	WorkRoot, SessionID, Role string
	Paths                     configfile.Paths
}
type LocalPaths struct{ Mount, CacheDir, LogDir, ConfigPath string }

func PrepareLocal(ctx context.Context, helper string, request LocalPreparation) (LocalPaths, error) {
	b, err := json.Marshal(request)
	if err != nil {
		return LocalPaths{}, err
	}
	out, err := Command(ctx, helper, []string{"--internal-prepare-local"}, string(b))
	if err != nil {
		return LocalPaths{}, err
	}
	var p LocalPaths
	err = json.Unmarshal([]byte(out), &p)
	return p, err
}
func ServePrepareLocal(in io.Reader, out io.Writer) error {
	d := json.NewDecoder(io.LimitReader(in, (1<<20)+1))
	d.DisallowUnknownFields()
	var r LocalPreparation
	if err := d.Decode(&r); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("trailing preparation input")
	}
	p, err := prepareLocal(r)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(p)
}
func prepareLocal(r LocalPreparation) (LocalPaths, error) {
	var p LocalPaths
	if !filepath.IsAbs(r.WorkRoot) || filepath.Clean(r.WorkRoot) != r.WorkRoot || r.WorkRoot == "/" || !posix.SafeName(r.SessionID) || !posix.SafeName(r.Role) {
		return p, fmt.Errorf("invalid local preparation")
	}
	if err := r.Paths.Validate(r.WorkRoot, false); err != nil {
		return p, err
	}
	name, err := r.Workspace.Instance(r.SessionID+"-"+r.Role, r.Role)
	if err != nil {
		return p, err
	}
	for _, base := range []string{r.WorkRoot, r.Paths.MountRoot, r.Paths.CacheRoot, r.Paths.LogRoot} {
		if base == "" {
			continue
		}
		if err := CheckOwnedDirectory(filepath.Join(base, name)); err != nil {
			return p, err
		}
		if err := createLocalInstance(base, name, r); err != nil {
			return p, err
		}
	}
	path := func(kind string) string { return filepath.Join(r.Paths.Root(r.WorkRoot, kind), name, kind) }
	return LocalPaths{Mount: path("mount"), CacheDir: path("cache"), LogDir: path("log"), ConfigPath: filepath.Join(r.WorkRoot, name, "client.conf")}, nil
}
func createLocalInstance(base, name string, r LocalPreparation) error {
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return err
	}
	defer root.Close()
	if err = root.Mkdir(name, 0700); err != nil {
		return fmt.Errorf("owned workspace already occupied: %w", err)
	}
	owned, err := root.OpenRoot(name)
	if err != nil {
		return err
	}
	defer owned.Close()
	for _, kind := range []string{"mount", "cache", "log"} {
		if r.Paths.Root(r.WorkRoot, kind) == base {
			if err = owned.Mkdir(kind, 0700); err != nil {
				return err
			}
		}
	}
	return nil
}
func checkLocal(path string) error { return checkWorkspace(path, false) }

// CheckOwnedDirectory runs on the execution host, including when a different
// SSH alias names that host. Never prepare or remove a tree containing a mount.
func CheckOwnedDirectory(path string) error { return checkWorkspace(path, true) }

func checkWorkspace(path string, owned bool) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fmt.Errorf("clean absolute local path required")
	}
	// Reject remote/FUSE ancestors before resolving or creating managed paths.
	b, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 10 {
			continue
		}
		mount := strings.NewReplacer(`\040`, " ", `\134`, `\`).Replace(f[4])
		if owned && (mount == path || strings.HasPrefix(mount, path+"/")) {
			return fmt.Errorf("owned directory %q contains a mount at %q", path, mount)
		}
		if mount == path || strings.HasPrefix(path, mount+"/") || mount == "/" {
			for i, v := range f {
				if v == "-" && i+1 < len(f) {
					fs := f[i+1]
					if strings.HasPrefix(fs, "fuse") || strings.HasPrefix(fs, "nfs") || fs == "cifs" {
						return fmt.Errorf("path must be on a local non-FUSE filesystem")
					}
				}
			}
		}
	}
	parent := path
	for {
		_, err = os.Lstat(parent)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) {
			return err
		}
		parent = filepath.Dir(parent)
	}
	real, err := filepath.EvalSymlinks(parent)
	if err != nil || real != parent {
		return fmt.Errorf("symlink local path ancestor rejected")
	}
	return nil
}
func CheckLocal(ctx context.Context, helper, path string) error {
	b, _ := json.Marshal(path)
	_, err := Command(ctx, helper, []string{"--internal-check-local"}, string(b))
	return err
}
func ServeCheckLocal(in io.Reader) error {
	var path string
	d := json.NewDecoder(io.LimitReader(in, 1<<20))
	if err := d.Decode(&path); err != nil {
		return err
	}
	return checkLocal(path)
}
