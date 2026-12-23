package executor

import (
	"context"
	"dingofs-test/internal/configfile"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// LaunchProof binds an owned process to the executable inspected before the
// first batch. Arguments come only from the driver's fixed launch command.
type LaunchProof struct {
	LauncherVersion                                         string             `json:"launcher_version,omitempty"`
	Startup                                                 configfile.Startup `json:"startup,omitzero"`
	LauncherPID                                             int                `json:"launcher_pid,omitempty"`
	ComponentArgsSHA                                        string             `json:"component_args_sha256,omitempty"`
	Commands                                                []CommandProof     `json:"commands,omitempty"`
	Exit                                                    *int               `json:"exit_code,omitempty"`
	Signal                                                  string             `json:"signal,omitempty"`
	Console                                                 string             `json:"console,omitempty"`
	Observed                                                map[string]string  `json:"observed_flags,omitempty"`
	At                                                      time.Time
	PID                                                     int
	Token, Binary, Executable, ExpectedSHA256, ActualSHA256 string
	Args                                                    []string
}

func ConfirmLaunch(pid int, token, binary, expected string, args []string) (LaunchProof, error) {
	if expected == "" {
		return LaunchProof{}, fmt.Errorf("expected build digest missing")
	}
	return observeBuild(pid, token, binary, expected, args)
}
func observeBuild(pid int, token, binary, expected string, args []string) (LaunchProof, error) {
	p := LaunchProof{At: time.Now().UTC(), PID: pid, Token: token, Binary: binary, ExpectedSHA256: expected, Args: args}
	path := fmt.Sprintf("/proc/%d/exe", pid)
	f, err := os.Open(path)
	if err != nil {
		return p, err
	}
	defer f.Close()
	if p.Executable, err = os.Readlink(path); err != nil {
		return p, err
	}
	if p.ActualSHA256, err = HashBuild(f); err != nil {
		return p, err
	}
	info, e := f.Stat()
	target, t := os.Stat(binary)
	if e != nil || t != nil || !os.SameFile(info, target) || (expected != "" && p.ActualSHA256 != expected) || token == "" {
		return p, fmt.Errorf("running executable mismatch pid=%d expected=%s actual=%s", pid, expected, p.ActualSHA256)
	}
	return p, nil
}

func devShell(ctx context.Context, ep RemoteEndpoint, script string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if ep.Host != "" {
		return deploymentCommand(ctx, ep, script, nil)
	}
	b, e := exec.CommandContext(ctx, "sh", "-c", script).Output()
	if e != nil {
		if x, ok := e.(*exec.ExitError); ok {
			return "", fmt.Errorf("%w: %s", e, x.Stderr)
		}
	}
	return string(b), e
}

var devKey = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.]*$`)

// InspectDevBuild returns only whitelisted template defaults, never a raw
// template, its stderr or the requested values.
func InspectDevBuild(ctx context.Context, ep RemoteEndpoint, path string, keys []string) (string, map[string]string, error) {
	if !sshBinaryPattern.MatchString(path) || filepath.Clean(path) != path {
		return "", nil, fmt.Errorf("unsafe development binary path")
	}
	for _, k := range keys {
		if !devKey.MatchString(k) {
			return "", nil, fmt.Errorf("invalid flag name")
		}
	}
	script := `set -eu
bin='` + path + `'
test -f "$bin" && test -x "$bin" || { echo 'executable missing or not executable' >&2; exit 1; }
header=$(od -An -tx1 -N20 "$bin" | tr -d '[:space:]')
case "$(uname -m):$header" in
 x86_64:7f454c460201????????????????????0[23]003e00|aarch64:7f454c460201????????????????????0[23]00b700) ;;
 *) echo 'binary architecture or ELF header mismatch' >&2; exit 1;;
esac
sha256sum <"$bin" | cut -d' ' -f1
`
	if len(keys) > 0 {
		script += `tmpl=$(timeout 10 "$bin" --tmpl 2>/dev/null) || test "$?" = 1
printf '%s\n' "$tmpl" | awk -v names='` + strings.Join(keys, " ") + `' 'BEGIN {n=split(names,k," ");for(i=1;i<=n;i++)want["--"k[i]]=1}
{sub(/^[[:space:]]*#?[[:space:]]*/,""); p=index($0,"="); if(p>1 && substr($0,1,p-1) in want) print substr($0,3)}'
`
	}
	out, err := devShell(ctx, ep, script)
	if err != nil {
		return "", nil, err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if !regexp.MustCompile("^[0-9a-f]{64}$").MatchString(lines[0]) {
		return "", nil, fmt.Errorf("invalid SHA-256 response")
	}
	defaults := map[string]string{}
	for _, line := range lines[1:] {
		if k, v, ok := strings.Cut(line, "="); ok {
			defaults[k] = v
		}
	}
	for _, k := range keys {
		if _, ok := defaults[k]; !ok {
			return lines[0], nil, fmt.Errorf("target template does not declare flag %s", k)
		}
	}
	return lines[0], configfile.Redact(defaults), nil
}

// Use exclusive creation and pin the directory identity across the run.
// On uncertainty retain everything. Never follow links or cross mounts.
func DevWorkspace(ctx context.Context, ep RemoteEndpoint, root, id string) (string, error) {
	if !sshBinaryPattern.MatchString(root) || filepath.Clean(root) != root || !regexp.MustCompile("^[a-f0-9]{32}$").MatchString(filepath.Base(root)) {
		return "", fmt.Errorf("invalid development workspace")
	}
	script := `set -eu
umask 077
p='` + root + `'
test "$(realpath -m "$p")" = "$p" || exit 1
`
	if id == "" {
		script += `mkdir -p "$(dirname "$p")"
mkdir -m 700 "$p"
test "$(df -Pk "$p" | awk 'END{print $4}')" -gt 0
stat -c '%d:%i' "$p"
`
	} else {
		if !regexp.MustCompile("^[0-9]+:[0-9]+$").MatchString(id) {
			return "", fmt.Errorf("invalid workspace identity")
		}
		script += `test -d "$p" && test ! -L "$p" && test -O "$p" && test "$(stat -c '%d:%i' "$p")" = '` + id + `' || exit 1
awk -v p="$p" '$5==p || index($5,p"/")==1 {bad=1} END{exit (bad || !NR)}' /proc/self/mountinfo || { echo 'mount state unsafe' >&2; exit 1; }
find "$p" -xdev -depth -delete
`
	}
	v, err := devShell(ctx, ep, script)
	v = strings.TrimSpace(v)
	if err == nil && id == "" && !regexp.MustCompile("^[0-9]+:[0-9]+$").MatchString(v) {
		return "", fmt.Errorf("workspace identity not confirmed")
	}
	return v, err
}
