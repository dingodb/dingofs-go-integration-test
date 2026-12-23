package dingofs

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Driver struct {
	Helper    string
	mu        sync.Mutex
	processes map[string]*process
	remotes   map[string]*remoteManaged
}
type process struct {
	mountRoot string
	cmd       *exec.Cmd
	done      chan struct{}
	err       error
	resource  environment.Resource
	group     environment.GroupSpec
	rendered  Rendered
	logPath   string
}

func sameProcess(expected, observed environment.Resource) bool {
	return expected.Owned && expected.PID > 0 && expected.PID == observed.PID && expected.StartToken != "" && expected.StartToken == observed.StartToken && expected.Executable == observed.Executable
}
func processIdentity(pid int) (environment.Resource, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return environment.Resource{}, err
	}
	end := strings.LastIndex(string(b), ")")
	if end < 0 {
		return environment.Resource{}, fmt.Errorf("malformed process stat")
	}
	fields := strings.Fields(string(b[end+1:]))
	if len(fields) < 20 {
		return environment.Resource{}, fmt.Errorf("incomplete process stat")
	}
	boot, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return environment.Resource{}, err
	}
	binary, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	if err != nil {
		return environment.Resource{}, err
	}
	return environment.Resource{PID: pid, StartToken: strings.TrimSpace(string(boot)) + ":" + fields[19], Executable: binary, Owned: true}, nil
}
func mountIdentity(path string) (posix.Identity, bool, error) {
	b, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return posix.Identity{}, false, err
	}
	id, e := posix.ParseMountInfo(string(b), path)
	return id, e == nil, nil
}

func validateManagedMountIdentity(identity posix.Identity, mountID uint64, filesystem string) error {
	expectedSource := "DingoFS:" + filesystem
	if identity.MountID != mountID || identity.FSType != "fuse.dingofs" || identity.Source != expectedSource || identity.Root != "/" || identity.HostID == "" {
		return fmt.Errorf("managed client mount identity does not match requested filesystem: actual=%+v expected_mount_id=%d expected_root=%q expected_source=%q", identity, mountID, "/", expectedSource)
	}
	return nil
}

func validateSubdirMountMode(mode os.FileMode) error {
	if !mode.IsDir() {
		return fmt.Errorf("subdirectory mount root is not a directory")
	}
	return nil
}

// A remote helper owns only its target client. Validate the explicit source
// against this host's live process and mount before resolving any subtree.
func validateSubdirSource(g environment.GroupSpec, c environment.ClientSpec, source environment.Resource) error {
	if !source.Owned || source.ID != g.SessionID+"-"+c.SubdirSourceRole || source.Role != c.SubdirSourceRole || source.PID <= 0 || source.StartToken == "" || source.HostID == "" {
		return fmt.Errorf("invalid subdirectory source ownership")
	}
	observed, err := processIdentity(source.PID)
	if err != nil || !sameProcess(source, observed) {
		return fmt.Errorf("subdirectory source process changed or exited")
	}
	identity, err := posix.Probe(source.Path, "")
	if err != nil || identity.HostID != source.HostID || identity.MountID != source.MountID {
		return fmt.Errorf("subdirectory source mount changed or belongs to another host")
	}
	return validateManagedMountIdentity(identity, source.MountID, g.Filesystem)
}

func prepareLocalSubdir(sourcePath, subdir string) (uint64, []string, error) {
	if !posix.SafeRelativePath(subdir) {
		return 0, nil, fmt.Errorf("unsafe subdirectory path")
	}
	root, err := os.OpenRoot(sourcePath)
	if err != nil {
		return 0, nil, err
	}
	defer root.Close()
	var created []string
	prefix := ""
	for _, part := range strings.Split(subdir, "/") {
		if prefix != "" {
			prefix += "/"
		}
		prefix += part
		err = root.Mkdir(prefix, 0700)
		if err == nil {
			created = append(created, prefix)
		} else if !os.IsExist(err) {
			return 0, created, err
		}
		info, statErr := root.Lstat(prefix)
		if statErr != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return 0, created, fmt.Errorf("unsafe subdirectory component %s: %v", prefix, statErr)
		}
	}
	info, err := root.Lstat(subdir)
	if err != nil {
		return 0, created, fmt.Errorf("cannot identify subdirectory: %v", err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Ino == 0 {
		return 0, created, fmt.Errorf("cannot identify subdirectory inode")
	}
	return stat.Ino, created, nil
}

type Evidence struct {
	Commands                []executor.CommandProof `json:"commands,omitempty"`
	Version, Help, Template string
	ExitCodes               map[string]int
}

func ProbeBinary(ctx context.Context, binary string) (Evidence, error) {
	var e Evidence
	e.ExitCodes = map[string]int{}
	if !filepath.IsAbs(binary) {
		return e, fmt.Errorf("absolute client binary required")
	}
	for _, probe := range []struct {
		flag string
		dest *string
	}{{"--version", &e.Version}, {"--help", &e.Help}, {"--tmpl", &e.Template}} {
		bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
		var info executor.CommandProof
		out, err := executor.ObservedCommand(bounded, binary, []string{probe.flag}, &info)
		e.Commands = append(e.Commands, info)
		cancel()
		if err != nil {
			var exit *executor.CommandExitError
			// DingoFS ParseFlags prints informational output and main returns EXIT_FAILURE.
			if !errors.As(err, &exit) || exit.Code != 1 || strings.TrimSpace(exit.Stderr) != "" || strings.TrimSpace(out) == "" {
				return e, fmt.Errorf("client %s: %w", probe.flag, err)
			}
			e.ExitCodes[probe.flag] = exit.Code
		} else {
			e.ExitCodes[probe.flag] = 0
		}
		*probe.dest = out
	}
	if strings.TrimSpace(e.Version) == "" || !strings.Contains(e.Help, "meta-url") || !strings.Contains(e.Help, "mountpoint") || !strings.HasPrefix(strings.TrimSpace(e.Template), "--") || !strings.Contains(e.Template, "=") {
		return e, fmt.Errorf("unrecognized client command dialect")
	}
	return e, nil
}
func (d *Driver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	if len(c.PortRange) > 0 && c.DummyServerPort == 0 {
		return environment.Resource{}, fmt.Errorf("unallocated dynamic client port")
	}
	if c.Host != "" {
		return d.startRemote(ctx, g, c)
	}
	if c.ClientBinary != "" {
		g.ClientBinary = c.ClientBinary
	}
	if c.WorkRoot != "" {
		g.WorkRoot = c.WorkRoot
	}
	if d.Helper == "" || g.OutputDir == "" || !posix.SafeName(g.SessionID) || !posix.SafeName(c.Role) {
		return environment.Resource{}, fmt.Errorf("incomplete managed configuration")
	}
	var subdirInode uint64
	if c.SubdirSourceRole != "" {
		if c.Host != "" || !posix.SafeRelativePath(c.Subdir) {
			return environment.Resource{}, fmt.Errorf("unsupported subdirectory mount endpoint")
		}
		// The source stays on the first launch while the deferred reader rotates.
		sourceGroup := g
		if c.Workspace.Session != "" {
			if _, err := c.Workspace.Instance(g.SessionID+"-"+c.Role, c.Role); err != nil {
				return environment.Resource{}, err
			}
			sourceGroup.SessionID = c.Workspace.Session
		}
		d.mu.Lock()
		var source environment.Resource
		for _, process := range d.processes {
			if process.group.SessionID == sourceGroup.SessionID && process.resource.Role == c.SubdirSourceRole {
				source = process.resource
				break
			}
		}
		d.mu.Unlock()
		if source.ID == "" && c.SubdirSource != nil {
			source = *c.SubdirSource
		}
		if source.ID == "" || source.Identity.MountID == 0 {
			return environment.Resource{}, fmt.Errorf("subdirectory source role is not ready")
		}
		if e := validateSubdirSource(sourceGroup, c, source); e != nil {
			return environment.Resource{}, e
		}
		var e error
		subdirInode, _, e = prepareLocalSubdir(source.Path, c.Subdir)
		if e != nil {
			return environment.Resource{}, e
		}
	}
	if c.BinarySHA256 != "" {
		if err := executor.VerifyBuild(g.ClientBinary, c.BinarySHA256); err != nil {
			return environment.Resource{}, err
		}
	}
	evidence, err := ProbeBinary(ctx, g.ClientBinary)
	if err != nil {
		return environment.Resource{}, err
	}
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	paths, err := executor.PrepareLocal(bounded, d.Helper, executor.LocalPreparation{Workspace: c.Workspace, Paths: c.Paths, WorkRoot: g.WorkRoot, SessionID: g.SessionID, Role: c.Role})
	cancel()
	if err != nil {
		return environment.Resource{}, fmt.Errorf("prepare client workspace %q: %w", g.WorkRoot, err)
	}
	if oldCacheDir := g.RestartCacheDirs[c.Role]; oldCacheDir != "" {
		if filepath.Base(oldCacheDir) != "cache" || filepath.Dir(filepath.Dir(oldCacheDir)) != c.Paths.Root(g.WorkRoot, "cache") || !filepath.IsAbs(oldCacheDir) || filepath.Clean(oldCacheDir) != oldCacheDir {
			return environment.Resource{}, fmt.Errorf("reused cache directory is outside managed work root")
		}
		bounded, cancel = context.WithTimeout(ctx, 5*time.Second)
		err = executor.CheckLocal(bounded, d.Helper, oldCacheDir)
		cancel()
		if err != nil {
			return environment.Resource{}, fmt.Errorf("reused cache directory unsafe: %w", err)
		}
		info, err := os.Lstat(oldCacheDir)
		if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
			return environment.Resource{}, fmt.Errorf("reused cache directory identity invalid: %v", err)
		}
		paths.CacheDir = oldCacheDir
	}
	rendered, err := RenderWithBase(ctx, d.Helper, executor.RemoteEndpoint{}, g, c, RuntimePaths(paths), strings.TrimSpace(evidence.Version))
	if err != nil {
		return environment.Resource{}, err
	}
	if err = ValidateTemplate(evidence.Template, rendered); err != nil {
		return environment.Resource{}, err
	}
	if c.Paths.CacheRoot != "" || c.OverrideFlags["cache_size_mb"] != "" {
		if err := configfile.CheckCapacity(paths.CacheDir, rendered.Flags); err != nil {
			return environment.Resource{}, err
		}
	}
	conf, err := rendered.FlagFile()
	if err != nil {
		return environment.Resource{}, err
	}
	var finalConfig *configfile.Snapshot
	{
		snapshot, e := configfile.SnapshotBytes(paths.ConfigPath, []byte(conf))
		if e != nil {
			return environment.Resource{}, e
		}
		snapshot.Kind = "generated_config"
		snapshot.Sources = configfile.Sources(rendered.Flags, c.OverrideFlags, ProfileFlags(g.Profiles[c.Profile]), "cache_dir", "log_dir", "daemonize", "vfs_dummy_server_port", "fuse_subdir")
		finalConfig = &snapshot
	}
	// These files are in the exclusively created local workspace, never under mount.
	f, err := os.OpenFile(paths.ConfigPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return environment.Resource{}, err
	}
	_, err = f.WriteString(conf)
	err = errors.Join(err, f.Close())
	if err != nil {
		return environment.Resource{}, err
	}
	for name, v := range map[string]any{"requested": g, "rendered": rendered, "binary-evidence": evidence} {
		b, e := json.MarshalIndent(v, "", "  ")
		if e == nil {
			e = report.AtomicWrite(g.OutputDir, g.SessionID+"-"+c.Role+"-"+name+".json", b)
		}
		if e != nil {
			return environment.Resource{}, e
		}
	}
	if _, occupied, e := mountIdentity(paths.Mount); e != nil || occupied {
		return environment.Resource{}, fmt.Errorf("mount destination occupied or unverified: %v", e)
	}
	logPath := filepath.Join(paths.LogDir, "console.log")
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return environment.Resource{}, err
	}
	version, launchErr := executor.CheckLauncher(ctx, c.Startup, g.ClientBinary, true)
	if launchErr != nil {
		log.Close()
		return environment.Resource{}, launchErr
	}
	cmd := exec.Command(rendered.Binary, rendered.Args...)
	cmd.Stdout = log
	cmd.Stderr = log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err = ctx.Err(); err != nil {
		log.Close()
		return environment.Resource{}, err
	}
	if err = cmd.Start(); err != nil {
		log.Close()
		return environment.Resource{}, err
	}
	log.Close()
	pid, err := executor.ComponentPID(ctx, cmd, g.ClientBinary, c.Startup)
	if err != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		cmd.Wait()
		return environment.Resource{}, err
	}
	id, identityErr := processIdentity(pid)
	r := environment.Resource{BinaryVersion: rendered.Version, CacheGroup: rendered.Flags["cache_group"], ConfigFile: finalConfig, BaseConfig: rendered.BaseConfig, ConfigOverrides: rendered.Overrides, Kind: "client", ID: g.SessionID + "-" + c.Role, Role: c.Role, Path: paths.Mount, CacheDir: paths.CacheDir, PID: pid, StartToken: id.StartToken, Executable: id.Executable, Owned: true, Subdir: c.Subdir, SubdirInode: subdirInode}
	if identityErr == nil && (c.Startup != (configfile.Startup{}) || c.RuntimeSHA256 != "") {
		proof, e := executor.StartupProof(cmd, c.Startup, pid, r.StartToken, g.ClientBinary, version, c.RuntimeSHA256)
		proof.Console = logPath
		proof.Commands = evidence.Commands
		r.Launch = &proof
		identityErr = e
	}
	if c.Startup.Mode == "mixed" {
		rendered.Flags["log_v"] = "2"
	}
	p := &process{mountRoot: c.Paths.MountRoot, cmd: cmd, done: make(chan struct{}), resource: r, group: g, rendered: rendered, logPath: logPath}
	d.mu.Lock()
	if d.processes == nil {
		d.processes = map[string]*process{}
	}
	d.processes[r.ID] = p
	d.mu.Unlock()
	go func() { p.err = cmd.Wait(); close(p.done) }()
	return r, identityErr
}
func (d *Driver) lookup(r environment.Resource) (*process, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	p := d.processes[r.ID]
	if p == nil || p.resource.PID != r.PID || p.resource.StartToken != r.StartToken || !r.Owned {
		return nil, fmt.Errorf("untracked or mismatched owned resource")
	}
	return p, nil
}
func (d *Driver) Ready(ctx context.Context, r environment.Resource) (environment.Resource, error) {
	if r.Host != "" {
		return d.readyRemote(ctx, r)
	}
	p, err := d.lookup(r)
	if err != nil {
		return r, err
	}
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		id, mounted, err := mountIdentity(r.Path)
		if err != nil {
			return r, err
		}
		if mounted {
			r.MountID = id.MountID
		}
		observed, err := processIdentity(r.PID)
		if err != nil || !sameProcess(r, observed) {
			return r, fmt.Errorf("client identity changed or exited: %v", err)
		}
		if mounted {
			for _, c := range p.group.Clients {
				if c.Role == r.Role && len(c.PortRange) == 2 {
					listening, e := ownsListeningPort(r.PID, c.DummyServerPort)
					if e != nil {
						return r, fmt.Errorf("verify managed client port ownership: %w", e)
					}
					if !listening {
						mounted = false
					}
				}
			}
		}
		if mounted {
			if id.FSType != "fuse.dingofs" {
				return r, fmt.Errorf("unexpected mount type %s", id.FSType)
			}
			r.Identity = id
			r.HostID = id.HostID
			spec := healthStartSpec(p.group, r)
			s, err := executor.Start(ctx, d.Helper, spec)
			if err != nil {
				return r, fmt.Errorf("start health helper at mount %q for run %q instance %q: %w", r.Path, spec.RunID, spec.InstanceID, err)
			}
			identity := s.Identity()
			probeFile := healthProbeFile(spec)
			b := []byte("dingofs-test-ready")
			write, err := s.WriteFile(ctx, probeFile, b)
			if err == nil && write.Errno != 0 {
				err = syscall.Errno(write.Errno)
			}
			if err != nil {
				err = fmt.Errorf("write health file %q: %w", probeFile, err)
			}
			if err == nil {
				actual, read, e := s.ReadFile(ctx, probeFile)
				if e != nil {
					err = fmt.Errorf("read health file %q: %w", probeFile, e)
				} else if read.Errno != 0 || string(actual) != string(b) {
					err = fmt.Errorf("health file %q read mismatch: errno=%d", probeFile, read.Errno)
				}
			}
			clean, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if closeErr := s.Close(clean); closeErr != nil {
				err = errors.Join(err, fmt.Errorf("close health helper: %w", closeErr))
			}
			cancel()
			if err != nil {
				return r, fmt.Errorf("health probe at mount %q for run %q instance %q: %w", r.Path, spec.RunID, spec.InstanceID, err)
			}
			if err = d.observe(p, r); err != nil {
				return r, err
			}
			if err = validateManagedMountIdentity(identity, r.MountID, p.group.Filesystem); err != nil {
				return r, err
			}
			if r.SubdirInode != 0 {
				info, statErr := os.Stat(r.Path)
				if statErr != nil {
					return r, fmt.Errorf("subdirectory mount inode mismatch: %v", statErr)
				}
				if err = validateSubdirMountMode(info.Mode()); err != nil {
					return r, err
				}
			}
			r.Identity = identity
			r.HostID = identity.HostID
			p.resource = r
			return r, nil
		}
		select {
		case <-ctx.Done():
			return r, ctx.Err()
		case <-p.done:
			return r, fmt.Errorf("client exited before readiness: %v", p.err)
		case <-ticker.C:
		}
	}
}
func (d *Driver) observe(p *process, r environment.Resource) error {
	actual, err := processIdentity(r.PID)
	if err != nil || !sameProcess(r, actual) {
		return fmt.Errorf("cannot bind startup evidence to current process: %v", err)
	}
	root, err := os.OpenRoot(filepath.Dir(p.logPath))
	if err != nil {
		return err
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	entries, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return err
	}
	observed := map[string]string{}
	budget := int64(4 << 20)
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		f, e := root.OpenFile(entry.Name(), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if e != nil {
			return e
		}
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() {
			f.Close()
			return fmt.Errorf("invalid startup log")
		}
		b, e := io.ReadAll(io.LimitReader(f, min(budget, int64(1<<20))))
		f.Close()
		if e != nil {
			return e
		}
		budget -= int64(len(b))
		inFlags := false
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "Current flags:") {
				inFlags = true
				continue
			}
			if inFlags && strings.HasPrefix(line, "--") {
				if k, v, ok := strings.Cut(line[2:], "="); ok {
					if old, exists := observed[k]; exists && old != v {
						return fmt.Errorf("conflicting startup flag evidence: %s", k)
					}
					observed[k] = v
				}
			} else if line != "" {
				inFlags = false
			}
		}
		if budget <= 0 {
			break
		}
	}
	for k, v := range p.rendered.Flags {
		if got, ok := observed[k]; !ok || !sameStartupFlag(k, v, got) {
			return fmt.Errorf("startup configuration evidence missing or mismatched: %s", k)
		}
	}
	if r.Launch != nil {
		r.Launch.Observed = configfile.Redact(observed)
	}
	data, err := json.MarshalIndent(struct {
		At         time.Time
		Scope      string
		PID        int
		StartToken string
		Flags      map[string]string
	}{time.Now().UTC(), "startup-observation-only", r.PID, r.StartToken, configfile.Redact(observed)}, "", "  ")
	if err != nil {
		return err
	}
	return report.AtomicWrite(p.group.OutputDir, p.group.SessionID+"-"+r.Role+"-observed.json", data)
}
func (d *Driver) Stop(ctx context.Context, r environment.Resource) error {
	if r.Host != "" {
		return d.stopRemote(ctx, r)
	}
	p, err := d.lookup(r)
	if err != nil {
		return err
	}
	id, mounted, err := mountIdentity(r.Path)
	if err != nil {
		return err
	}
	if mounted && (r.MountID == 0 || id.MountID != r.MountID || id.FSType != "fuse.dingofs") {
		return fmt.Errorf("mount ownership not proven; retained pid=%d mount=%s", r.PID, r.Path)
	}
	alive := true
	select {
	case <-p.done:
		alive = false
	default:
	}
	if alive {
		actual, e := processIdentity(r.PID)
		if e != nil || !sameProcess(r, actual) {
			return fmt.Errorf("refusing stop: process identity mismatch: %v", e)
		}
	}
	if mounted {
		binary, err := exec.LookPath("fusermount3")
		args := []string{"-u", r.Path}
		if err != nil {
			binary, err = exec.LookPath("fusermount")
		}
		if err != nil {
			return fmt.Errorf("ordinary fusermount unavailable")
		}
		bounded, cancel := context.WithTimeout(ctx, p.group.Lifecycle.WithDefaults().UnmountTimeout)
		var info executor.CommandProof
		_, err = executor.ObservedCommand(bounded, binary, args, &info)
		if r.Launch != nil {
			r.Launch.Commands = append(r.Launch.Commands, info)
		}
		cancel()
		if err != nil {
			return err
		}
		// FUSE unmount starts normal shutdown, including MDS mount deregistration.
		// Sending SIGTERM immediately can interrupt that cleanup on older clients.
		if alive {
			select {
			case <-p.done:
				alive = false
			case <-ctx.Done():
				return fmt.Errorf("client graceful shutdown incomplete: %w", ctx.Err())
			case <-time.After(p.group.Lifecycle.WithDefaults().StopTimeout):
				return fmt.Errorf("client did not exit after unmount pid=%d", r.PID)
			}
		}
	}
	if alive {
		actual, e := processIdentity(r.PID)
		if e != nil || !sameProcess(r, actual) {
			select {
			case <-p.done:
				alive = false
			default:
				return fmt.Errorf("process changed before signal")
			}
		}
		if alive {
			_ = syscall.Kill(r.PID, syscall.SIGTERM)
			select {
			case <-p.done:
			case <-ctx.Done():
				return fmt.Errorf("client remains pid=%d start=%s: %w", r.PID, r.StartToken, ctx.Err())
			case <-time.After(p.group.Lifecycle.WithDefaults().StopTimeout):
				return fmt.Errorf("client did not stop pid=%d start=%s", r.PID, r.StartToken)
			}
		}
	}
	r.Launch.ObserveExit(p.cmd.ProcessState)
	_, still, e := mountIdentity(r.Path)
	if e != nil || still {
		return fmt.Errorf("mount remains after stop: %v", e)
	}
	return nil
}

// Health checks operate directly on the mount view, which can be shared by
// multiple independently mounted clients of the same filesystem.
func healthProbeFile(spec executor.StartSpec) string {
	return ".dingofs-test-" + spec.InstanceID
}

func healthStartSpec(g environment.GroupSpec, r environment.Resource) executor.StartSpec {
	spec := executor.StartSpec{WaitForMountRoot: true, RunID: g.RunID, SessionID: g.SessionID, InstanceID: "health-" + g.SessionID + "-" + r.Role, ActorID: r.Role, Mount: r.Path, OutputDir: g.OutputDir, RequestTimeout: g.Lifecycle.WithDefaults().HealthTimeout, OperationViewRoot: true}
	if r.Identity.MountID != 0 {
		spec.ExpectedMountID = r.Identity.MountID
	}
	return spec
}

// The client prints the round-trip double representation (e.g. 0.10000000000000001).
// Compare exactly, with no tolerance. Other flags still require literal equality.
func sameStartupFlag(key, want, got string) bool {
	if want == got {
		return true
	}
	if key != "free_space_ratio" {
		return false
	}
	a, e := strconv.ParseFloat(want, 64)
	b, f := strconv.ParseFloat(got, 64)
	return e == nil && f == nil && a >= 0 && a <= 1 && a == b
}
