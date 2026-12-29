package cachegroup

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const cacheNodeVersion = 1
const cacheOverrideVersion = 2
const cacheNodeFrameLimit = 4 << 20

type nodeRequest struct {
	OverrideFlags map[string]string `json:",omitempty"`
	Version       int
	Op            string
	Resource      NodeResource
	MDS           []string
	Timeout       time.Duration
	Recover       bool
	Observation   string
}
type nodeResponse struct {
	Version  int
	Resource NodeResource
	Error    string
}
type nodeConnection interface {
	call(context.Context, nodeRequest) (NodeResource, error)
	close() error
}
type localNode struct {
	mu          sync.Mutex
	resource    NodeResource
	locks       []*os.File
	markers     []string
	cmd         *exec.Cmd
	done        chan struct{}
	fixtureOps  diskFixtureOps
	initialized bool
}

func (l *localNode) diskOps() diskFixtureOps {
	if l.fixtureOps != nil {
		return l.fixtureOps
	}
	return linuxDiskFixtureOps{}
}

func cleanAbsolute(p string) bool {
	return p != "/" && filepath.IsAbs(p) && filepath.Clean(p) == p && !strings.ContainsAny(p, "\x00\r\n")
}
func plainName(p string) bool {
	if len(p) == 0 || len(p) > 100 {
		return false
	}
	for _, c := range p {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return p != "." && p != ".."
}
func noSymlinkPath(path string) error {
	for p := path; p != "/" && p != "."; p = filepath.Dir(p) {
		st, e := os.Lstat(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink path not allowed")
		}
	}
	return nil
}
func privateDir(path string) error {
	if !cleanAbsolute(path) {
		return fmt.Errorf("invalid private directory")
	}
	if err := noSymlinkPath(path); err != nil {
		return err
	}
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok || int(sys.Uid) != os.Geteuid() || st.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("directory must be private and owned by execution user")
	}
	return nil
}
func durableJSON(path string, value any) error {
	b, e := json.Marshal(value)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".intent-")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if e = f.Chmod(0600); e == nil {
		_, e = f.Write(b)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = os.Rename(tmp, path)
	}
	if e == nil {
		d, er := os.Open(filepath.Dir(path))
		if er == nil {
			e = d.Sync()
			d.Close()
		} else {
			e = er
		}
	}
	return e
}
func processIdentity(pid int) (string, string, error) {
	b, e := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	// The process may exit between procfs open and read.
	if errors.Is(e, syscall.ESRCH) {
		return "", "", os.ErrNotExist
	}
	if e != nil {
		return "", "", e
	}
	end := strings.LastIndex(string(b), ")")
	if end < 0 {
		return "", "", fmt.Errorf("invalid process stat")
	}
	fields := strings.Fields(string(b)[end+1:])
	if len(fields) < 20 {
		return "", "", fmt.Errorf("short process stat")
	}
	if fields[0] == "Z" {
		return "", "", os.ErrNotExist
	}
	boot, e := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if e != nil {
		return "", "", e
	}
	exe, e := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	return strings.TrimSpace(string(boot)) + ":" + fields[19], exe, e
}
func hostIdentity() (string, error) {
	b, e := os.ReadFile("/etc/machine-id")
	if e != nil {
		return "", e
	}
	id := strings.TrimSpace(string(b))
	if id == "" {
		return "", fmt.Errorf("empty host identity")
	}
	return id, nil
}
func validateNode(n Node) error {
	if !plainName(n.ID) || !cleanAbsolute(n.Binary) || !cleanAbsolute(n.WorkRoot) || n.ListenPort < 1 || n.ListenPort > 65535 || net.ParseIP(n.ListenIP) == nil {
		return fmt.Errorf("invalid cache node slot")
	}
	if n.BaseConfig != "" && !configfile.Builtin(n.BaseConfig) && !cleanAbsolute(n.BaseConfig) {
		return fmt.Errorf("invalid cache base configuration path")
	}
	return nil
}
func validateResource(r NodeResource) error {
	if err := validateNode(r.Node); err != nil {
		return err
	}
	if !plainName(r.SessionID) || !plainName(r.Role) || !plainName(r.MemberID) || !plainName(r.GroupName) {
		return fmt.Errorf("invalid cache resource identity")
	}
	if err := r.Node.Paths.Validate(r.Node.WorkRoot, true); err != nil {
		return err
	}
	if r.DiskLayout.Fixture && r.Node.Paths.CacheRoot != "" {
		return fmt.Errorf("disk fixture requires cache data under work_root")
	}
	want := filepath.Join(r.Node.WorkRoot, r.SessionID, r.Role)
	if r.Directory != want || r.ConfigPath != filepath.Join(want, "cache.conf") || r.Endpoint != net.JoinHostPort(r.Node.ListenIP, strconv.Itoa(r.Node.ListenPort)) {
		return fmt.Errorf("cache resource paths or endpoint mismatch")
	}
	for i, d := range r.DiskLayout.Directories {
		expected := filepath.Join(r.runtimeBase("cache"), "data-"+strconv.Itoa(i))
		if d.Index != i || d.Path != "" && d.Path != expected {
			return fmt.Errorf("cache disk directory path mismatch")
		}
	}
	return nil
}
func cacheDirFlag(r NodeResource) string {
	if len(r.DiskLayout.Directories) == 0 {
		return filepath.Join(r.runtimeBase("cache"), "data")
	}
	parts := make([]string, len(r.DiskLayout.Directories))
	for i, d := range r.DiskLayout.Directories {
		p := d.Path
		if p == "" {
			p = filepath.Join(r.runtimeBase("cache"), "data-"+strconv.Itoa(i))
		}
		parts[i] = p
		if d.CapacityBytes > 0 {
			parts[i] += "\x3a" + strconv.FormatInt(d.CapacityBytes, 10)
		}
	}
	return strings.Join(parts, ",")
}
func nodeFlags(r NodeResource, mds []string) (map[string]string, *configfile.Snapshot, error) {
	flags := map[string]string{}
	var base *configfile.Snapshot
	if r.Node.BaseConfig != "" {
		var b []byte
		var e error
		if configfile.Builtin(r.Node.BaseConfig) {
			b, e = configfile.BuiltinBase("cache", r.Node.BaseConfig)
		} else {
			b, e = configfile.Read(r.Node.BaseConfig)
		}
		if e != nil {
			return nil, nil, e
		}
		flags, e = configfile.Parse(b)
		if e != nil {
			return nil, nil, e
		}
		s, e := configfile.SnapshotBytes(r.Node.BaseConfig, b)
		if e != nil {
			return nil, nil, e
		}
		base = &s
	}
	owned := map[string]string{"id": r.MemberID, "group_name": r.GroupName, "listen_ip": r.Node.ListenIP, "listen_port": strconv.Itoa(r.Node.ListenPort), "mds_addrs": strings.Join(mds, ","), "cache_dir": cacheDirFlag(r), "log_dir": filepath.Join(r.runtimeBase("log"), "log"), "daemonize": "false"}
	if size := r.DiskLayout.CacheSizeMiB; size != 0 {
		if size != 2 || r.DiskLayout.Fixture || len(r.DiskLayout.Directories) > 0 || r.OverrideFlags["cache_size_mb"] != "" {
			return nil, nil, fmt.Errorf("invalid bounded cache layout or conflicting capacity override")
		}
		owned["cache_size_mb"] = strconv.Itoa(size)
	}
	flags, _ = configfile.MergeFlags(flags, owned, r.OverrideFlags)
	if r.Node.Startup.Mode == "mixed" {
		flags["log_v"] = "1"
	}
	return flags, base, nil
}
func renderNodeFlags(flags map[string]string) []byte {
	keys := make([]string, 0, len(flags))
	for k := range flags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "--%s=%s\n", k, flags[k])
	}
	return []byte(b.String())
}

func allowedCacheVar(name string) bool {
	return name == "dingofs_disk_cache_0_capacity" || name == "dingofs_disk_cache_0_cache_full" || name == "dingofs_disk_cache_1_cache_full"
}
func allowedCacheLogMarker(marker string) bool {
	return marker == "stop(cache=Y" || marker == "stop(cache=Y,stage=Y)" || marker == "90.00" || marker == "95.00"
}
func parseCacheVar(data []byte, name string) (string, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "0" || trimmed == "1" {
		return trimmed, nil
	}
	for _, line := range strings.Split(trimmed, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == name {
			value = strings.TrimSpace(value)
			if name == "dingofs_disk_cache_0_capacity" {
				n, err := strconv.ParseUint(value, 10, 64)
				if err != nil || n == 0 {
					return "", fmt.Errorf("invalid disk capacity %q", value)
				}
				return strconv.FormatUint(n, 10), nil
			}
			if value == "0" || value == "1" {
				return value, nil
			}
			return "", fmt.Errorf("invalid cache var value")
		}
	}
	return "", fmt.Errorf("cache var missing")
}
func readCacheVar(ctx context.Context, r NodeResource, name string) (string, error) {
	return readCacheVarEvidence(ctx, &r, name)
}

func readCacheVarEvidence(ctx context.Context, r *NodeResource, name string) (string, error) {
	if !allowedCacheVar(name) {
		return "", fmt.Errorf("cache var not allowed")
	}
	host := r.Node.ListenIP
	if host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	endpoint := net.JoinHostPort(host, strconv.Itoa(r.Node.ListenPort))
	url := "http://" + endpoint + "/vars/*disk_cache*"
	// A missing or unsupported bvar endpoint must not consume the entire case
	// budget.  Callers use this observation as capability evidence and can
	// classify an unavailable metric separately from a failed value assertion.
	metricCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(metricCtx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "curl/8.0")
	req.Header.Set("Accept", "text/plain")
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("cache vars redirect refused") }}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("cache vars status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil {
		return "", err
	}
	if len(data) > 65536 {
		return "", fmt.Errorf("cache vars response too large")
	}
	r.DiskMetrics = append(r.DiskMetrics, DiskMetricsSnapshot{Endpoint: endpoint, GroupName: r.GroupName, MemberID: r.MemberID, SessionID: r.SessionID, StartToken: r.StartToken, CapturedAt: time.Now().UTC(), Raw: string(data)})
	return parseCacheVar(data, name)
}
func readCacheLogMarker(r NodeResource, marker string) (bool, error) {
	return readCacheLogMarkerEvidence(&r, marker)
}

func readCacheLogMarkerEvidence(r *NodeResource, marker string) (bool, error) {
	if !allowedCacheLogMarker(marker) {
		return false, fmt.Errorf("cache log marker not allowed")
	}
	root, err := os.OpenRoot(r.Directory)
	if err != nil {
		return false, err
	}
	defer root.Close()
	names := []string{"process.log"}
	logs := root
	if r.Node.Paths.LogRoot != "" {
		logs, err = os.OpenRoot(r.runtimeBase("log"))
		if err != nil {
			return false, err
		}
		defer logs.Close()
	}
	logDir, err := logs.Open("log")
	if err == nil {
		entries, readErr := logDir.ReadDir(65)
		logDir.Close()
		if readErr != nil && readErr != io.EOF {
			return false, readErr
		}
		if len(entries) > 64 {
			return false, fmt.Errorf("too many cache log files")
		}
		for _, entry := range entries {
			if entry.Type().IsRegular() && strings.HasPrefix(entry.Name(), "dingo-cache.") {
				names = append(names, filepath.Join("log", entry.Name()))
			}
		}
	} else if !os.IsNotExist(err) {
		return false, err
	}
	sort.Strings(names)
	for _, name := range names {
		source := root
		if name != "process.log" {
			source = logs
		}
		f, e := source.Open(name)
		if e != nil {
			return false, e
		}
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() {
			f.Close()
			return false, fmt.Errorf("invalid cache log")
		}
		start := max(int64(0), info.Size()-(1<<20))
		buf := make([]byte, info.Size()-start)
		n, e := f.ReadAt(buf, start)
		f.Close()
		if e != nil && e != io.EOF {
			return false, e
		}
		for _, line := range strings.Split(string(buf[:n]), "\n") {
			if matchesDiskThresholdLine(line, marker) {
				r.ObservedLogEntries = append(r.ObservedLogEntries, filepath.Join(r.Directory, name)+": "+line)
				return true, nil
			}
		}
	}
	return false, nil
}

// A percentage in a timestamp, the current usage, or an unrelated log
// record cannot establish the configured stop threshold.
func matchesDiskThresholdLine(line, marker string) bool {
	_, rest, ok := strings.Cut(line, "space%(")
	if !ok {
		return false
	}
	usage, tail, ok := strings.Cut(rest, ")")
	if !ok || !strings.Contains(tail, "stop(cache=Y") {
		return false
	}
	_, threshold, ok := strings.Cut(usage, "/")
	if !ok {
		return false
	}
	if strings.HasPrefix(marker, "stop(") {
		return threshold == "90.00" && strings.Contains(tail, marker)
	}
	return threshold == marker
}

// boundedOutput prevents a faulty binary from filling controller memory.
type boundedOutput struct {
	b        bytes.Buffer
	limit    int
	overflow bool
}

func (w *boundedOutput) Write(p []byte) (int, error) {
	n := len(p)
	room := w.limit - w.b.Len()
	if len(p) > room {
		w.overflow = true
		p = p[:room]
	}
	w.b.Write(p)
	return n, nil
}
func binaryOutput(ctx context.Context, binary string, args ...string) ([]byte, error) {
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, binary, args...)
	var out = boundedOutput{limit: configfile.MaxSize}
	cmd.Stdout = &out
	cmd.Stderr = &out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	err := cmd.Run()
	if cctx.Err() != nil {
		return nil, cctx.Err()
	}
	if out.overflow {
		return nil, fmt.Errorf("cache binary output exceeds limit")
	}
	if len(out.b.Bytes()) == 0 && err != nil {
		return nil, fmt.Errorf("cache binary probe failed")
	}
	return out.b.Bytes(), nil
}
func portInUse(port int) (bool, error) {
	// /proc inspection avoids binding a socket during read-only planning.
	for _, name := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		b, e := os.ReadFile(name)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return false, e
		}
		for _, line := range strings.Split(string(b), "\n")[1:] {
			f := strings.Fields(line)
			if len(f) < 4 || f[3] != "0A" {
				continue
			}
			_, p, ok := strings.Cut(f[1], ":")
			if !ok {
				continue
			}
			n, e := strconv.ParseInt(p, 16, 32)
			if e == nil && int(n) == port {
				return true, nil
			}
		}
	}
	return false, nil
}
func probeNode(ctx context.Context, r NodeResource, mds []string) (NodeResource, error) {
	if e := validateResource(r); e != nil {
		return r, e
	}
	if e := r.externalDirs(false); e != nil {
		return r, e
	}
	if e := executor.CheckOwnedDirectory(r.Directory); e != nil {
		return r, e
	}
	id, e := hostIdentity()
	if e != nil {
		return r, e
	}
	r.HostID = id
	if used, e := portInUse(r.Node.ListenPort); e != nil {
		return r, e
	} else if used {
		return r, fmt.Errorf("cache test port is already listening")
	}
	flags, base, e := nodeFlags(r, mds)
	if e != nil {
		return r, e
	}
	if _, err := r.Node.Startup.Command(false, r.ConfigPath, flags, nil); err != nil {
		return r, err
	}
	r.BaseConfig = base
	if r.Node.BinarySHA256 != "" {
		if err := executor.VerifyBuild(r.Node.Binary, r.Node.BinarySHA256); err != nil {
			return r, err
		}
	}
	tmpl, e := binaryOutput(ctx, r.Node.Binary, "--tmpl")
	if e != nil {
		return r, e
	}
	supported := map[string]bool{}
	for _, line := range strings.Split(string(tmpl), "\n") {
		line = strings.TrimSpace(line)
		// Templates comment out supported flags whose defaults are empty.
		if strings.HasPrefix(line, "#") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		}
		if !strings.HasPrefix(line, "--") {
			continue
		}
		k, _, ok := strings.Cut(line[2:], "=")
		if ok {
			supported[k] = true
		}
	}
	for k := range flags {
		if !supported[k] {
			return r, fmt.Errorf("cache template missing required flag %s", k)
		}
	}
	return r, nil
}
func (l *localNode) acquire(r NodeResource, recover bool) error {
	registry := "/tmp/dingofs-test-cache-leases-v1"
	if e := sharedLeaseDirectory(registry); e != nil {
		return e
	}
	keys := []string{"port:" + strconv.Itoa(r.Node.ListenPort), "root:" + r.Node.WorkRoot}
	sort.Strings(keys)
	for _, key := range keys {
		hash := fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
		path := filepath.Join(registry, hash+".lock")
		fd, e := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW, 0666)
		if e != nil {
			l.unlock()
			return e
		}
		f := os.NewFile(uintptr(fd), path)
		st, statErr := f.Stat()
		if statErr != nil {
			f.Close()
			l.unlock()
			return statErr
		}
		owner, ok := st.Sys().(*syscall.Stat_t)
		if !ok || !st.Mode().IsRegular() {
			f.Close()
			l.unlock()
			return fmt.Errorf("invalid global cache lease file")
		}
		if int(owner.Uid) == os.Geteuid() {
			if e = f.Chmod(0666); e != nil {
				f.Close()
				l.unlock()
				return e
			}
		}
		if e = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
			f.Close()
			l.unlock()
			return fmt.Errorf("cache slot is leased")
		}
		l.locks = append(l.locks, f)
		marker := path + ".owner"
		b, e := os.ReadFile(marker)
		if e == nil {
			if !recover || string(b) != r.SessionID+"/"+r.Role {
				l.unlock()
				return fmt.Errorf("cache slot has unresolved owner; recovery required")
			}
		} else if !os.IsNotExist(e) {
			l.unlock()
			return e
		}
	}
	// All locks are held before creating any ownership markers.
	for _, f := range l.locks {
		marker := f.Name() + ".owner"
		if _, e := os.Lstat(marker); os.IsNotExist(e) {
			fd, e := syscall.Open(marker, syscall.O_WRONLY|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW, 0644)
			if e != nil {
				l.unlock()
				return e
			}
			f := os.NewFile(uintptr(fd), marker)
			_, e = f.Write([]byte(r.SessionID + "/" + r.Role))
			if e == nil {
				e = f.Sync()
			}
			ce := f.Close()
			if e == nil {
				e = ce
			}
			if e != nil {
				l.unlock()
				return e
			}
		} else if e != nil {
			l.unlock()
			return e
		}
		l.markers = append(l.markers, marker)
	}
	return nil
}
func (l *localNode) unlock() {
	for _, f := range l.locks {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}
	l.locks = nil
}
func (l *localNode) save() error {
	return durableJSON(filepath.Join(l.resource.Directory, "state.json"), l.resource)
}
func (l *localNode) call(ctx context.Context, q nodeRequest) (NodeResource, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return l.resource, err
	}
	if q.Version != cacheNodeVersion && q.Version != cacheOverrideVersion {
		return NodeResource{}, fmt.Errorf("cache node protocol mismatch")
	}
	if q.Op == "probe" {
		return probeNode(ctx, q.Resource, q.MDS)
	}
	if q.Op == "init" {
		if l.initialized {
			return l.resource, fmt.Errorf("cache node already initialized")
		}
		r := q.Resource
		if e := validateResource(r); e != nil {
			return r, e
		}
		// Recovery may own a live disk fixture. Its nested mounts are
		// verified and removed by cleanupDiskFixture before release.
		if !q.Recover {
			if e := r.externalDirs(false); e != nil {
				return r, e
			}
			if e := executor.CheckOwnedDirectory(r.Directory); e != nil {
				return r, e
			}
		}
		if e := noSymlinkPath(r.Node.WorkRoot); e != nil {
			return r, e
		}
		id, e := hostIdentity()
		if e != nil {
			return r, e
		}
		if r.HostID != "" && r.HostID != id {
			return r, fmt.Errorf("cache node host identity changed")
		}
		r.HostID = id
		if e = l.acquire(r, q.Recover); e != nil {
			return r, e
		}
		l.resource = r
		l.initialized = true
		if q.Recover {
			b, e := os.ReadFile(filepath.Join(r.Directory, "state.json"))
			if os.IsNotExist(e) {
				l.resource.PID = 0
				l.resource.Running = false
				return l.resource, nil
			}
			if e != nil {
				return r, fmt.Errorf("node recovery state missing: %w", e)
			}
			var saved NodeResource
			if e = json.Unmarshal(b, &saved); e != nil {
				return r, e
			}
			if saved.Node.Paths != r.Node.Paths || saved.Directory != r.Directory || saved.Role != r.Role || validateResource(saved) != nil || saved.SessionID != r.SessionID || saved.MemberID != r.MemberID || saved.ConfigPath != r.ConfigPath || saved.HostID != r.HostID {
				return r, fmt.Errorf("node recovery identity mismatch")
			}
			l.resource = saved
			return saved, nil
		}
		if _, e = os.Lstat(r.Directory); !os.IsNotExist(e) {
			return r, fmt.Errorf("cache runtime directory already exists or inaccessible")
		}
		if e = r.externalDirs(true); e != nil {
			return r, e
		}
		dirs := []string{r.Node.WorkRoot, filepath.Dir(r.Directory), r.Directory, filepath.Join(r.runtimeBase("log"), "log")}
		if len(r.DiskLayout.Directories) == 0 {
			dirs = append(dirs, filepath.Join(r.runtimeBase("cache"), "data"))
		} else {
			for _, d := range r.DiskLayout.Directories {
				dirs = append(dirs, d.Path)
			}
		}
		for _, dir := range dirs {
			if e = privateDir(dir); e != nil {
				return r, e
			}
		}
		flags, base, e := nodeFlags(r, q.MDS)
		if e != nil {
			return r, e
		}
		if !r.DiskLayout.Fixture && (r.Node.Paths.CacheRoot != "" || r.OverrideFlags["cache_size_mb"] != "") {
			if err := configfile.CheckCapacity(r.runtimeBase("cache"), flags); err != nil {
				return r, err
			}
		}
		b := renderNodeFlags(flags)
		s, e := configfile.SnapshotBytes(r.ConfigPath, b)
		if e != nil {
			return r, e
		}
		s.Kind = "generated_config"
		s.Sources = configfile.Sources(flags, r.OverrideFlags, nil, "cache_dir", "log_dir", "daemonize", "group_name", "id", "listen_ip", "listen_port", "mds_addrs")
		l.resource.BaseConfig = base
		l.resource.ConfigFile = &s
		if e = l.save(); e != nil {
			return l.resource, e
		}
		f, e := os.OpenFile(r.ConfigPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return l.resource, e
		}
		_, e = f.Write(b)
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			return l.resource, e
		}
		if r.DiskLayout.Fixture {
			fixture, fixtureErr := prepareDiskFixture(r.Directory, filepath.Base(r.DiskLayout.Directories[0].Path), r.DiskLayout.FreeSpaceRatio, l.diskOps())
			if fixtureErr != nil {
				return l.resource, fixtureErr
			}
			l.resource.DiskFixture = &fixture
			if e = l.save(); e != nil {
				cleanupErr := cleanupDiskFixture(fixture, l.diskOps())
				return l.resource, errors.Join(e, cleanupErr)
			}
		}
		return l.resource, e
	}
	if !l.initialized || q.Resource.SessionID != l.resource.SessionID || q.Resource.Role != l.resource.Role || q.Resource.MemberID != l.resource.MemberID {
		return l.resource, fmt.Errorf("cache node ownership mismatch")
	}
	switch q.Op {
	case "flush_snapshot", "node_read_snapshot":
		if err := l.checkProcess(); err != nil {
			return l.resource, err
		}
		// Probe the running inode, not a path that could have been replaced.
		version, err := binaryOutput(ctx, fmt.Sprintf("/proc/%d/exe", l.resource.PID), "--version")
		if err != nil {
			return l.resource, err
		}
		l.recordVersion(version)
		if q.Op == "node_read_snapshot" {
			sample, e := readNodeSnapshot(ctx, l.resource, string(version))
			if e == nil {
				e = l.checkProcess()
			}
			if e == nil {
				l.resource.NodeRead = &sample
			}
			return l.resource, e
		}
		observation, err := readFlush(ctx, l.resource, string(version))
		if err == nil {
			err = l.checkProcess()
		}
		if err == nil {
			l.resource.Flush = &observation
		}
		return l.resource, err
	case "expire_cache":
		r := l.resource
		if r.Role != "member1" || !r.Running || r.StartToken == "" || q.Resource.StartToken != r.StartToken || q.Resource.Endpoint != r.Endpoint || q.Resource.GroupName != r.GroupName {
			return r, fmt.Errorf("cache expiry owner changed")
		}
		ip := net.ParseIP(r.Node.ListenIP)
		if ip.IsUnspecified() {
			ip = net.IPv4(127, 0, 0, 1)
		}
		ev, err := cachepath.ExpireDiskCache(ctx, ip, r.Node.ListenPort, l.checkProcess)
		r.Expiry = &ev
		return r, errors.Join(err, l.checkProcess())
	case "disk_usage":
		if err := l.checkProcess(); err != nil {
			return l.resource, err
		}
		observation, err := readDiskUsage(ctx, l.resource)
		if err == nil {
			err = l.checkProcess()
		}
		if err == nil {
			l.resource.DiskUsage = &observation
		}
		return l.resource, err
	case "start":
		return l.start(ctx)
	case "stop":
		e := l.stop(ctx, syscall.SIGTERM)
		return l.resource, e
	case "kill":
		e := l.stop(ctx, syscall.SIGKILL)
		return l.resource, e
	case "status":
		e := l.checkProcess()
		if errors.Is(e, os.ErrNotExist) {
			l.resource.Running = false
			return l.resource, nil
		}
		l.resource.Running = e == nil
		return l.resource, e
	case "cache_var":
		if e := l.checkProcess(); e != nil {
			return l.resource, e
		}
		value, e := readCacheVarEvidence(ctx, &l.resource, q.Observation)
		if e == nil {
			e = l.checkProcess()
		}
		if e == nil {
			if l.resource.ObservedVars == nil {
				l.resource.ObservedVars = map[string]string{}
			}
			l.resource.ObservedVars[q.Observation] = value
		}
		return l.resource, e
	case "cache_log":
		found, e := readCacheLogMarkerEvidence(&l.resource, q.Observation)
		if e == nil && found && !slices.Contains(l.resource.ObservedLogMarkers, q.Observation) {
			l.resource.ObservedLogMarkers = append(l.resource.ObservedLogMarkers, q.Observation)
		}
		return l.resource, e
	case "release":
		if e := l.checkProcess(); e == nil && l.resource.PID > 0 {
			return l.resource, fmt.Errorf("cannot release running cache process")
		} else if e != nil && !errors.Is(e, os.ErrNotExist) {
			return l.resource, e
		}
		if e := l.preserveDiagnostics(); e != nil {
			return l.resource, e
		}
		if l.resource.DiskFixture != nil {
			if e := cleanupDiskFixture(*l.resource.DiskFixture, l.diskOps()); e != nil {
				return l.resource, e
			}
			l.resource.DiskFixture = nil
		}
		// Remove only this session's generated runtime tree; never a supplied base.
		if e := executor.CheckOwnedDirectory(l.resource.Directory); e != nil {
			return l.resource, e
		}
		if e := l.resource.cleanExternalCache(); e != nil {
			return l.resource, e
		}
		if e := os.RemoveAll(l.resource.Directory); e != nil {
			return l.resource, e
		}
		_ = os.Remove(filepath.Dir(l.resource.Directory))
		for _, p := range l.markers {
			if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
				return l.resource, e
			}
		}
		l.markers = nil
		l.unlock()
		l.initialized = false
		return l.resource, nil
	default:
		return l.resource, fmt.Errorf("unsupported cache node operation")
	}
}
func (l *localNode) checkProcess() error {
	if l.resource.PID <= 0 {
		return os.ErrNotExist
	}
	token, exe, e := processIdentity(l.resource.PID)
	if e != nil {
		return e
	}
	if token != l.resource.StartToken || exe != l.resource.Executable {
		return fmt.Errorf("cache process identity changed")
	}
	return nil
}

// DingoShortVersionString prints the build and its source, e.g. main-1234abcd [local].
// Never retain diagnostics emitted by an incompatible binary.
var cacheShortVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+/-]{0,127} \[[A-Za-z0-9._+/-]{1,32}\]$`)

func (l *localNode) recordVersion(raw []byte) {
	version := strings.TrimSpace(string(raw))
	if !cacheShortVersion.MatchString(version) || slices.Contains(l.resource.BinaryVersions, version) || l.checkProcess() != nil {
		return
	}
	l.resource.BinaryVersions = append(l.resource.BinaryVersions, version)
}

// Optional evidence for an owned cache process. Skip wrappers, changed
// binaries and short operation budgets. A version never gates startup.
func (l *localNode) observeStartupVersion(ctx context.Context) {
	r := &l.resource
	if filepath.Base(r.Node.Binary) != "dingo-cache" || filepath.Base(r.Executable) != "dingo-cache" || l.checkProcess() != nil {
		return
	}
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < 2*time.Second {
		return
	}
	exe := fmt.Sprintf("/proc/%d/exe", r.PID)
	configured, err := os.Stat(r.Node.Binary)
	if err != nil {
		return
	}
	if active, err := os.Stat(exe); err != nil || !os.SameFile(configured, active) {
		return
	}
	bounded, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	if raw, err := binaryOutput(bounded, exe, "--version"); err == nil {
		l.recordVersion(raw)
	}
}

func (l *localNode) start(ctx context.Context) (NodeResource, error) {
	if l.resource.PID > 0 {
		if e := l.checkProcess(); e == nil {
			return l.resource, fmt.Errorf("cache member already running")
		} else if !errors.Is(e, os.ErrNotExist) {
			return l.resource, e
		}
	}
	if used, e := portInUse(l.resource.Node.ListenPort); e != nil {
		return l.resource, e
	} else if used {
		return l.resource, fmt.Errorf("cache port occupied")
	}
	l.resource.PID = 0
	l.resource.StartToken = ""
	l.resource.Executable = ""
	if e := l.save(); e != nil {
		return l.resource, e
	}
	log, e := os.OpenFile(filepath.Join(l.resource.Directory, "process.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return l.resource, e
	}
	defer log.Close()
	if n := l.resource.Node; n.BinarySHA256 != "" {
		if err := executor.VerifyBuild(n.Binary, n.BinarySHA256); err != nil {
			return l.resource, err
		}
	}
	n := l.resource.Node
	var flags map[string]string
	if n.Startup != (configfile.Startup{}) {
		data, e := configfile.Read(l.resource.ConfigPath)
		if e != nil {
			return l.resource, e
		}
		snapshot, e := configfile.SnapshotBytes(l.resource.ConfigPath, data)
		if e != nil || l.resource.ConfigFile == nil || snapshot.SHA256 != l.resource.ConfigFile.SHA256 {
			return l.resource, fmt.Errorf("cache launch snapshot mismatch")
		}
		flags, e = configfile.Parse(data)
		if e != nil {
			return l.resource, e
		}
	}
	args, e := n.Startup.Command(false, l.resource.ConfigPath, flags, nil)
	if e != nil {
		return l.resource, e
	}
	version, e := executor.CheckLauncher(ctx, n.Startup, n.Binary, false)
	if e != nil {
		return l.resource, e
	}
	cmd := exec.Command(n.Startup.Binary(n.Binary), args...)
	cmd.Stdout = log
	cmd.Stderr = log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	l.done = make(chan struct{})
	started := make(chan error, 1)
	var pid int
	// Linux Pdeathsig follows the creating thread, so keep it alive until wait.
	go func(done chan struct{}) {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		err := cmd.Start()
		if err == nil {
			pid, err = executor.ComponentPID(ctx, cmd, n.Binary, n.Startup)
			if err != nil {
				_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			}
		}
		started <- err
		if cmd.Process != nil {
			cmd.Wait()
		}
	}(l.done)
	if e = <-started; e != nil {
		return l.resource, fmt.Errorf("cache process start failed: %w", e)
	}
	l.cmd = cmd
	l.resource.PID = pid
	l.resource.Running = true
	l.resource.StartToken, l.resource.Executable, e = processIdentity(pid)
	if e != nil {
		syscall.Kill(pid, syscall.SIGKILL)
		return l.resource, e
	}
	if n.RuntimeSHA256 != "" || n.Startup != (configfile.Startup{}) {
		proof, err := executor.StartupProof(cmd, n.Startup, pid, l.resource.StartToken, n.Binary, version, n.RuntimeSHA256)
		if err == nil {
			proof.Console = log.Name()

			proof.Observed, err = l.observeStartupFlags(ctx, flags)
		}
		l.resource.Launches = append(l.resource.Launches, proof)
		if err != nil {
			syscall.Kill(pid, syscall.SIGKILL)
			return l.resource, err
		}
	}
	if e = l.save(); e != nil {
		syscall.Kill(pid, syscall.SIGKILL)
		return l.resource, e
	}
	l.observeStartupVersion(ctx)
	return l.resource, nil
}
func (l *localNode) stop(ctx context.Context, sig syscall.Signal) error {
	if n := len(l.resource.Launches); n > 0 && l.cmd != nil && l.done != nil {
		defer func() {
			select {
			case <-l.done:
				l.resource.Launches[n-1].ObserveExit(l.cmd.ProcessState)
			default:
			}
		}()
	}
	if e := l.checkProcess(); errors.Is(e, os.ErrNotExist) {
		return nil
	} else if e != nil {
		return e
	}
	if e := syscall.Kill(l.resource.PID, sig); e != nil && !errors.Is(e, syscall.ESRCH) {
		return e
	}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		if e := l.checkProcess(); errors.Is(e, os.ErrNotExist) {
			l.resource.Running = false
			return l.save()
		} else if e != nil {
			return e
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}
func (l *localNode) close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	e := l.stop(ctx, syscall.SIGKILL)
	l.unlock()
	return e
}

// The namespace is host-global; mode 01777 permits independent execution users
// to contend on the same port/root while sticky ownership protects markers.
func sharedLeaseDirectory(path string) error {
	if err := noSymlinkPath(path); err != nil {
		return err
	}
	err := os.Mkdir(path, 0777|os.ModeSticky)
	if err == nil {
		if err = os.Chmod(path, 0777|os.ModeSticky); err != nil {
			return err
		}
	} else if !os.IsExist(err) {
		return err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.IsDir() || st.Mode().Perm() != 0777 || st.Mode()&os.ModeSticky == 0 {
		return fmt.Errorf("global cache lease directory must be a sticky shared directory")
	}
	return nil
}
func (l *localNode) preserveDiagnostics() error {
	target := filepath.Join(l.resource.Node.WorkRoot, "artifacts", l.resource.SessionID, l.resource.Role)
	for _, name := range []string{"process.log", "log"} {
		if name == "log" && l.resource.Node.Paths.LogRoot != "" {
			continue
		}
		source := filepath.Join(l.resource.Directory, name)
		st, e := os.Lstat(source)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("cache diagnostic path became a symlink")
		}
		for _, dir := range []string{filepath.Join(l.resource.Node.WorkRoot, "artifacts"), filepath.Dir(target), target} {
			if e = privateDir(dir); e != nil {
				return e
			}
		}
		destination := filepath.Join(target, name)
		if _, e = os.Lstat(destination); !os.IsNotExist(e) {
			return fmt.Errorf("cache diagnostic destination already exists or inaccessible")
		}
		l.resource.ArtifactDir = target
		if e = l.save(); e != nil {
			return e
		}
		if e = os.Rename(source, destination); e != nil {
			return e
		}
	}
	return nil
}

// Independent roots can be on different devices. Keep logs at their original
// location and only clean a data tree carrying this member's ownership marker.
func (r NodeResource) externalDirs(create bool) error {
	for _, kind := range []string{"cache", "log"} {
		base := r.runtimeBase(kind)
		if base == r.Directory {
			continue
		}
		if err := executor.CheckOwnedDirectory(base); err != nil {
			return err
		}
		if !create {
			continue
		}
		if err := privateDir(filepath.Dir(base)); err != nil {
			return err
		}
		if err := os.Mkdir(base, 0700); err != nil {
			return err
		}
		if kind == "cache" {
			if err := os.WriteFile(filepath.Join(base, ".member"), []byte(r.MemberID), 0600); err != nil {
				return err
			}
		}
	}
	return nil
}
func (r NodeResource) cleanExternalCache() error {
	if r.Node.Paths.CacheRoot == "" {
		return nil
	}
	base := r.runtimeBase("cache")
	if err := executor.CheckOwnedDirectory(base); err != nil {
		return err
	}
	if _, err := os.Lstat(base); os.IsNotExist(err) {
		return nil
	}
	marker, err := os.ReadFile(filepath.Join(base, ".member"))
	if err != nil || string(marker) != r.MemberID {
		return fmt.Errorf("cache ownership marker mismatch")
	}
	if err := os.RemoveAll(base); err != nil {
		return err
	}
	_ = os.Remove(filepath.Dir(base))
	return nil
}
