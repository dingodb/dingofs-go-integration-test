package posixtools

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

func command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

func capture(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	b, err := command(ctx, name, args...).CombinedOutput()
	s := strings.TrimSpace(string(b))
	if err != nil {
		return s, fmt.Errorf("%s %v: %w %s", name, args, err, s)
	}
	return s, nil
}

func verify(path, hash string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
		return fmt.Errorf("unexpected SHA256: %s", path)
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.Mode()&0111 == 0 {
		return fmt.Errorf("not executable: %s", path)
	}
	return nil
}

func (c config) mount(role string) string { return filepath.Join(c.Env.Root, c.Env.Filesystems[role]) }

func (c config) identity(ctx context.Context, role string) error {
	path := c.mount(role)
	if actual, err := filepath.EvalSymlinks(path); err != nil || actual != path {
		return fmt.Errorf("unsafe mount path %s (%v)", path, err)
	}
	s, err := capture(ctx, "findmnt", "-rn", "-M", path, "-o", "SOURCE,FSTYPE")
	if err != nil {
		return err
	}
	name := c.Env.Filesystems[role]
	if s != name+" fuse" && s != "DingoFS:"+name+" fuse.dingofs" {
		return fmt.Errorf("unexpected mount %s on %s", s, path)
	}
	return nil
}

func (c config) idle(ctx context.Context, role string) error {
	if err := c.identity(ctx, role); err != nil {
		return err
	}
	cmd := command(ctx, "sudo", "-n", "fuser", "-mM", c.mount(role))
	b, err := cmd.CombinedOutput()
	if ctx.Err() == nil && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 && len(b) == 0 {
		return nil
	}
	if err == nil {
		return fmt.Errorf("%s busy: %s", role, b)
	}
	return fmt.Errorf("cannot verify %s is idle: %s %w", role, b, err)
}

func (c config) restoreXF(ctx context.Context, role string) error {
	path := c.mount(role)
	if err := c.identity(ctx, role); err != nil {
		if real, e := filepath.EvalSymlinks(path); e != nil || real != path {
			return err
		}
		// Never cover an existing mount, even if its identity is unexpected.
		probe := command(ctx, "findmnt", "-rn", "-M", path)
		if probe.Run() == nil || probe.ProcessState == nil || probe.ProcessState.ExitCode() != 1 {
			return err
		}
		items, e := os.ReadDir(path)
		if e != nil || len(items) > 0 {
			return fmt.Errorf("mountpoint not empty or inaccessible: %s", path)
		}
		if _, e = capture(ctx, "sudo", "-n", "mount", "-t", "fuse.dingofs", c.Env.Filesystems[role], path); e != nil {
			return e
		}
	}
	return c.idle(ctx, role)
}

func (c config) empty(ctx context.Context, role string) error {
	if err := c.identity(ctx, role); err != nil {
		return err
	}
	s, err := capture(ctx, "sudo", "-n", "find", c.mount(role), "-xdev", "-mindepth", "1", "-maxdepth", "1", "!", "-name", ".stats", "-print", "-quit")
	if err != nil {
		return err
	}
	if s != "" {
		return fmt.Errorf("%w: %s", errNotEmpty, s)
	}
	return nil
}

func (c config) precheck(ctx context.Context, jobs []job) error {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(addrs, func(a net.Addr) bool { return strings.HasPrefix(a.String(), c.Env.Host+"/") }) {
		return fmt.Errorf("run on %s", c.Env.Host)
	}
	seen := map[string]bool{}
	for _, j := range jobs {
		if j.Tool == "xfstests" {
			x := c.Versions.Xfstests
			if !seen[j.Tool] {
				if err := verify(x.Helper, x.Hash); err != nil {
					return err
				}
				b, err := os.ReadFile(x.Conf)
				if err != nil {
					return err
				}
				if !strings.Contains(string(b), "META_URL_TEMPLATE='mds://"+c.Env.MDS+"/{fsname}'") {
					return fmt.Errorf("unexpected MDS in %s", x.Conf)
				}
				if st, e := os.Stat(x.Check); e != nil || st.Mode()&0111 == 0 {
					return fmt.Errorf("missing executable %s", x.Check)
				}
				if x.Check != filepath.Join(x.Root, "check") || !filepath.IsAbs(x.Root) {
					return fmt.Errorf("invalid check path")
				}
				rev, err := capture(ctx, "git", "-C", x.Root, "rev-parse", "HEAD")
				if err != nil {
					return err
				}
				if rev != j.Version {
					return fmt.Errorf("unexpected xfstests commit %s", rev)
				}
				if _, err = capture(ctx, "git", "-C", x.Root, "diff", "--quiet", "HEAD", "--"); err != nil {
					return err
				}
				seen[j.Tool] = true
			}
			b, err := os.ReadFile(filepath.Join(x.Root, "tests", j.ID))
			if err != nil {
				return err
			}
			for _, pattern := range c.List.Xfstests.Patterns {
				if match, e := regexp.Match(pattern, b); e != nil || match {
					return fmt.Errorf("%s rejected by %q: %v", j.ID, pattern, e)
				}
			}
		} else if !seen[j.Tool] {
			b := c.bin(j.Tool)
			if err := verify(b.Binary, j.Version); err != nil {
				return err
			}
			if j.Tool == "fsstress" {
				help, _ := capture(ctx, b.Binary, "-H")
				for op := range c.Stress.Allowed {
					if !slices.Contains(strings.Fields(help), op) {
						return fmt.Errorf("unsupported operation %s", op)
					}
				}
			}
			if err := c.idle(ctx, j.Tool); err != nil {
				return err
			}
			seen[j.Tool] = true
		}
	}
	if seen["xfstests"] {
		_, err := newPool(c).selectPair(ctx)
		return err
	}
	return nil
}
