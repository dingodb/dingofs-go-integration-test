package dingofs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/portlease"
)

// ClientClaim is captured only for a ready, runner-owned dynamic client.
// Connection settings and workspace roots are deliberately absent.
type ClientClaim struct {
	ArgsSHA    string               `json:"args_sha256,omitempty"`
	Workspace  configfile.Workspace `json:"workspace,omitzero"`
	Role       string               `json:"role"`
	Resource   string               `json:"resource"`
	PID        int                  `json:"pid"`
	Start      string               `json:"start"`
	Executable string               `json:"executable"`
	ConfigSHA  string               `json:"config_sha256"`
	Mount      posix.Identity       `json:"mount"`
	Port       int                  `json:"port"`
	Proof      portlease.Proof      `json:"proof"`
}

type ClientRecovery struct {
	MountRoot                string `json:",omitempty"`
	Run, Session             string
	Root, Binary, Filesystem string
	Claim                    ClientClaim
	Phase                    string
}

var recoveryID = regexp.MustCompile("^[a-f0-9]{32}$")
var recoveryResource = regexp.MustCompile("^([a-f0-9]{32})(-r[1-9][0-9]*)?-(.+)$")

func (q ClientRecovery) base() (string, error) {
	if err := (configfile.Paths{MountRoot: q.MountRoot}).Validate(q.Root, false); err != nil {
		return "", err
	}
	c := q.Claim
	m := recoveryResource.FindStringSubmatch(c.Resource)
	if !recoveryID.MatchString(q.Run) || !recoveryID.MatchString(q.Session) ||
		!posix.SafeName(c.Role) || m == nil || m[1] != q.Session || m[3] != c.Role ||
		!filepath.IsAbs(q.Root) || filepath.Clean(q.Root) != q.Root || q.Root == "/" ||
		!filepath.IsAbs(q.Binary) || !filepath.IsAbs(c.Executable) || q.Filesystem == "" ||
		c.PID <= 1 || c.Port < 1024 || c.Port > 65535 || c.Proof.Inode == 0 || c.Proof.Supervisor <= 1 ||
		c.Mount.MountID == 0 || c.Mount.Device == "" || len(c.ConfigSHA) != 64 ||
		!strings.HasPrefix(c.Start, c.Mount.HostID+":") {
		return "", fmt.Errorf("incomplete managed client ownership")
	}
	if err := validateManagedMountIdentity(c.Mount, c.Mount.MountID, q.Filesystem); err != nil {
		return "", err
	}
	if w := c.Workspace; w != (configfile.Workspace{}) {
		if w.Run != q.Run || w.Session != q.Session {
			return "", fmt.Errorf("workspace identity mismatch")
		}
		relative, err := w.RoleDir(c.Role)
		if err != nil {
			return "", err
		}
		instance, err := w.Instance(c.Resource, c.Role)
		if err != nil {
			return "", err
		}
		return filepath.Join(q.Root, relative, instance), nil
	}
	return filepath.Join(q.Root, "runtime-"+q.Run, q.Session+"-"+c.Role, c.Resource), nil
}

// Bind recovery to the freshly resolved client, never to a path from an artifact.
func RecoveryTarget(g environment.GroupSpec, spec environment.ClientSpec, c ClientClaim) (ClientRecovery, error) {
	q := ClientRecovery{MountRoot: spec.Paths.MountRoot, Run: g.RunID, Session: g.SessionID, Root: spec.WorkRoot, Binary: spec.ClientBinary, Filesystem: g.Filesystem, Claim: c}
	if q.Root == "" {
		q.Root = g.WorkRoot
	}
	if q.Binary == "" {
		q.Binary = g.ClientBinary
	}
	if g.Mode != "managed" || c.Role != spec.Role || len(spec.PortRange) != 2 || c.Port < spec.PortRange[0] || c.Port > spec.PortRange[1] {
		return q, fmt.Errorf("client role or dynamic port outside selection")
	}
	if w := c.Workspace; w != (configfile.Workspace{}) && w.Scenario != configfile.ScenarioName(g.ID) {
		return q, fmt.Errorf("workspace group mismatch")
	}
	_, err := q.base()
	return q, err
}

func CaptureClaim(spec environment.ClientSpec, r environment.Resource, proof portlease.Proof) (ClientClaim, error) {
	instance, err := spec.Workspace.Instance(r.ID, r.Role)
	if err != nil {
		return ClientClaim{}, err
	}
	if !r.Owned || r.Kind != "client" || r.Role != spec.Role || r.Host != spec.Host || r.Identity.HostID != r.HostID ||
		r.Identity.MountID != r.MountID || r.ConfigFile == nil || r.ConfigFile.Kind != "generated_config" ||
		r.Path != filepath.Join(spec.Paths.Root(spec.WorkRoot, "mount"), instance, "mount") || r.ConfigFile.Path != filepath.Join(spec.WorkRoot, instance, "client.conf") ||
		r.ConfigFile.Flags["vfs_dummy_server_port"] != strconv.Itoa(spec.DummyServerPort) {
		return ClientClaim{}, fmt.Errorf("client %s missing ready ownership evidence", spec.Role)
	}
	var digest string
	if r.Launch != nil {
		digest = r.Launch.ComponentArgsSHA
	}
	return ClientClaim{ArgsSHA: digest, Workspace: spec.Workspace, Role: spec.Role, Resource: r.ID, PID: r.PID, Start: r.StartToken, Executable: r.Executable,
		ConfigSHA: r.ConfigFile.SHA256, Mount: r.Identity, Port: spec.DummyServerPort, Proof: proof}, nil
}

func ReconcileClient(ctx context.Context, endpoint executor.RemoteEndpoint, q ClientRecovery) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if endpoint.Host == "" {
		return reconcileLocal(ctx, q)
	}
	s, err := openManaged(ctx, endpoint)
	if err != nil {
		return err
	}
	defer s.close()
	_, err = s.call(ctx, managedRequest{Op: "recover-client", Recovery: &q})
	return err
}

// A missing /proc/PID/exe alone is not evidence of exit. Require absence
// of the process directory or the exact, already dead original task.
func (c ClientClaim) alive() (bool, error) {
	path := fmt.Sprintf("/proc/%d", c.PID)
	st, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return false, fmt.Errorf("client process owner unverified")
	}
	observed, err := processIdentity(c.PID)
	if err != nil {
		b, e := os.ReadFile(path + "/stat")
		i := strings.LastIndexByte(string(b), ')')
		fields := strings.Fields(string(b[i+1:]))
		if e == nil && i > 0 && len(fields) >= 20 && fields[0] == "Z" && c.Start == c.Mount.HostID+":"+fields[19] {
			return false, nil
		}
		return false, fmt.Errorf("client process identity unavailable: %w", err)
	}
	if !sameProcess(environment.Resource{PID: c.PID, StartToken: c.Start, Executable: c.Executable, Owned: true}, observed) {
		return false, fmt.Errorf("client PID reused or executable changed")
	}
	return true, nil
}

// Reject a different mount, a stacked mount, or an overlooked generation of
// the same role. Do not issue I/O against a possibly unresponsive FUSE mount.
func (c ClientClaim) mounted(base string) (bool, error) {
	raw, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return false, err
	}
	return c.matchMount(string(raw), base)
}
func (c ClientClaim) matchMount(raw, base string) (bool, error) {
	root := filepath.Dir(base)
	mount := filepath.Join(base, "mount")
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	found := false
	for _, line := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
		f := strings.Fields(line)
		if len(f) < 10 {
			return false, fmt.Errorf("malformed mount table")
		}
		path := unescape.Replace(f[4])
		if path != root && !strings.HasPrefix(path, root+"/") {
			continue
		}
		if path != mount || found {
			return false, fmt.Errorf("unexpected mount in client workspace")
		}
		id, err := posix.ParseMountInfo(line, mount)
		id.HostID = c.Mount.HostID
		if err != nil || id != c.Mount {
			return false, fmt.Errorf("managed mount identity changed")
		}
		found = true
	}
	return found, nil
}

func (q ClientRecovery) inspect(base string) (bool, error) {
	c := q.Claim
	boot, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil || strings.TrimSpace(string(boot)) != c.Mount.HostID {
		return false, fmt.Errorf("host boot identity changed")
	}
	binary, err := filepath.EvalSymlinks(q.Binary)
	if err != nil || binary != c.Executable {
		return false, fmt.Errorf("configured client binary changed")
	}
	resolved, err := filepath.EvalSymlinks(base)
	if err != nil || resolved != base {
		return false, fmt.Errorf("client workspace unavailable or redirected")
	}
	conf := filepath.Join(base, "client.conf")
	snapshot, err := configfile.Inspect(conf)
	if err != nil || snapshot.SHA256 != c.ConfigSHA || snapshot.Flags["vfs_dummy_server_port"] != strconv.Itoa(c.Port) {
		return false, fmt.Errorf("generated client configuration mismatch")
	}
	live, err := c.alive()
	if err != nil {
		return false, err
	}
	mountBase := q.mountBase(base)
	if resolved, err := filepath.EvalSymlinks(mountBase); err != nil || resolved != mountBase {
		return false, fmt.Errorf("mount workspace unavailable or redirected")
	}
	mounted, err := c.mounted(mountBase)
	if err != nil {
		return false, err
	}
	if mounted != live {
		return false, fmt.Errorf("mount and process liveness disagree")
	}
	if live {
		args, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", c.PID))
		fields := strings.Split(strings.TrimSuffix(string(args), "\x00"), "\x00")
		valid := len(fields) == 6 && fields[1] == "--conf" && fields[2] == conf && fields[3] == "--daemonize=false" && fields[5] == filepath.Join(mountBase, "mount")
		if c.ArgsSHA != "" {
			valid = executor.ArgDigest(fields[1:]) == c.ArgsSHA && slices.Contains(fields[1:], filepath.Join(mountBase, "mount"))
		}
		if err != nil || !valid {
			return false, fmt.Errorf("client command line mismatch")
		}
		if listens, err := ownsListeningPort(c.PID, c.Port); err != nil || !listens {
			return false, fmt.Errorf("client listener ownership unverified")
		}
	}
	return live, nil
}

func reconcileLocal(ctx context.Context, q ClientRecovery) error {
	if q.Phase != "inspect" && q.Phase != "stop" && q.Phase != "release" {
		return fmt.Errorf("invalid recovery phase")
	}
	base, err := q.base()
	if err != nil {
		return err
	}
	live, err := q.inspect(base)
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	c := q.Claim
	if err = portlease.Reconcile(c.Proof, q.Session, c.Role, c.Port, live, q.Phase == "release"); err != nil {
		return err
	}
	if q.Phase != "stop" || !live {
		return nil
	}

	binary, err := exec.LookPath("fusermount3")
	if err != nil {
		binary, err = exec.LookPath("fusermount")
	}
	if err != nil {
		return fmt.Errorf("ordinary fusermount unavailable")
	}
	bounded, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if live, err = q.inspect(base); err != nil || !live {
		return fmt.Errorf("client changed before unmount")
	}
	if _, err = executor.Command(bounded, binary, []string{"-u", filepath.Join(q.mountBase(base), "mount")}, ""); err != nil {
		return err
	}
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-bounded.Done():
			return fmt.Errorf("client exit unconfirmed: %w", bounded.Err())
		case <-tick.C:
			if live, err = c.alive(); err != nil {
				return err
			}
			if live {
				continue
			}
			if live, err = q.inspect(base); err != nil {
				return err
			}
			if live {
				return fmt.Errorf("client reappeared after unmount")
			}
			return portlease.Reconcile(c.Proof, q.Session, c.Role, c.Port, false, false)
		}
	}
}

func (q ClientRecovery) mountBase(base string) string {
	if q.MountRoot == "" {
		return base
	}
	relative, err := filepath.Rel(q.Root, base)
	if err != nil || !filepath.IsLocal(relative) {
		return ""
	}
	return filepath.Join(q.MountRoot, relative)
}
