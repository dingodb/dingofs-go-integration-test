package executor

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// RemoteCommand prepares the running executable on demand. SSHCommand remains
// side-effect free for configuration validation. Explicit helpers remain supported.
func RemoteCommand(ctx context.Context, endpoint RemoteEndpoint, entrypoint string) (*exec.Cmd, error) {
	if _, err := SSHCommand(endpoint, entrypoint); err != nil {
		return nil, err
	}
	if endpoint.Helper != "" {
		return SSHCommand(endpoint, entrypoint)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	path, err := os.Executable()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return nil, err
	}
	digest := fmt.Sprintf("%x", h.Sum(nil))
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	if runtime.GOOS != "linux" || arch == "" {
		return nil, fmt.Errorf("automatic helper deployment requires a supported Linux runner")
	}
	// Paths belong to the SSH user, outside the tested filesystem. Shell values
	// below are either quoted remote variables or locally generated hex/constants.
	base := fmt.Sprintf(`set -eu
test "$(uname -s)" = Linux && test "$(uname -m)" = %s || { echo 'helper platform mismatch' >&2; exit 1; }
umask 077
root="$HOME/.cache/dingofs-test-runner/helpers"
test ! -L "$HOME/.cache"
test ! -L "$HOME/.cache/dingofs-test-runner"
mkdir -p "$root"
test ! -L "$root" && test -O "$root"
chmod 700 "$root"
dir="$root/%s"
mkdir -p "$dir"
test ! -L "$dir" && test -O "$dir"
chmod 700 "$dir"
target="$dir/dingofs-test-runner"
valid() { test -f "$target" && test ! -L "$target" && test -x "$target" && test "$(sha256sum "$target" | cut -d ' ' -f 1)" = %s; }
`, arch, digest, digest)
	probe, err := deploymentCommand(ctx, endpoint, base+`if valid; then printf 'READY\n%s\n' "$target"; else printf 'MISSING\n'; fi`, nil)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(probe) == "MISSING" {
		if _, err = f.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		script := base + fmt.Sprintf(`tmp=$(mktemp "$dir/.upload.XXXXXXXX")
trap 'rm -f "$tmp"' EXIT HUP INT TERM
cat > "$tmp"
test "$(sha256sum "$tmp" | cut -d ' ' -f 1)" = %s
chmod 700 "$tmp"
"$tmp" version >/dev/null
mv -f "$tmp" "$target"
printf 'READY\n%%s\n' "$target"
`, digest)
		probe, err = deploymentCommand(ctx, endpoint, script, f)
		if err != nil {
			return nil, err
		}
	}
	lines := strings.Split(strings.TrimSpace(probe), "\n")
	if len(lines) != 2 || lines[0] != "READY" {
		return nil, fmt.Errorf("invalid helper deployment response")
	}
	endpoint.Helper = lines[1]
	return SSHCommand(endpoint, entrypoint)
}

func deploymentCommand(ctx context.Context, endpoint RemoteEndpoint, script string, input io.Reader) (string, error) {
	cmd, err := SSHCommand(endpoint, "--internal-helper")
	if err != nil {
		return "", err
	}
	// Reuse exactly the validated SSH authentication and transport options.
	args := append(cmd.Args[1:len(cmd.Args)-2], "sh -c '"+strings.ReplaceAll(script, "'", "'\"'\"'")+"'")
	run := exec.CommandContext(ctx, cmd.Path, args...)
	run.Env, run.Stdin = cmd.Env, input
	run.WaitDelay = time.Second
	var stdout, stderr boundedLog
	run.Stdout, run.Stderr = &stdout, &stderr
	if err := run.Run(); err != nil {
		return "", fmt.Errorf("prepare remote helper on %s: %w: %s", endpoint.Host, err, stderr.String())
	}
	return stdout.String(), nil
}
