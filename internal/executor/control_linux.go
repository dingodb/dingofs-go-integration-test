package executor

import (
	"context"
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
	"time"
)

type capture struct {
	mu       sync.Mutex
	b        []byte
	overflow bool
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
	room := (1 << 20) - len(w.b)
	if len(b) > room {
		w.overflow = true
		b = b[:room]
	}
	w.b = append(w.b, b...)
	return n, nil
}
func (w *capture) value() (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return string(w.b), w.overflow
}

// Command never waits indefinitely, including after SIGKILL is requested.
func Command(ctx context.Context, binary string, args []string, input string) (string, error) {
	cmd := exec.Command(binary, args...)
	cmd.Stdin = strings.NewReader(input)
	stdout, stderr := &capture{}, &capture{}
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

type LocalPreparation struct{ WorkRoot, SessionID, Role string }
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
	if err := checkLocal(r.WorkRoot); err != nil {
		return p, err
	}
	if err := os.MkdirAll(r.WorkRoot, 0700); err != nil {
		return p, err
	}
	root, err := os.OpenRoot(r.WorkRoot)
	if err != nil {
		return p, err
	}
	defer root.Close()
	name := r.SessionID + "-" + r.Role
	if err = CheckOwnedDirectory(filepath.Join(r.WorkRoot, name)); err != nil {
		return p, err
	}
	if err = root.Mkdir(name, 0700); err != nil {
		return p, fmt.Errorf("owned workspace already occupied: %w", err)
	}
	owned, err := root.OpenRoot(name)
	if err != nil {
		return p, err
	}
	defer owned.Close()
	for _, dir := range []string{"mount", "cache", "log"} {
		if err = owned.Mkdir(dir, 0700); err != nil {
			return p, err
		}
	}
	base := filepath.Join(r.WorkRoot, name)
	return LocalPaths{Mount: filepath.Join(base, "mount"), CacheDir: filepath.Join(base, "cache"), LogDir: filepath.Join(base, "log"), ConfigPath: filepath.Join(base, "client.conf")}, nil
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
