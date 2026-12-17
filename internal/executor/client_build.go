package executor

import (
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ClientBuildPath is independent of the submitted filename. It is also
// validated on the SSH boundary before interpolation into a shell program.
func ClientBuildPath(root, digest string) (string, error) {
	return BuildPath(root, digest, "client")
}

func BuildPath(root, digest, role string) (string, error) {
	if role != "client" && role != "cache" {
		return "", fmt.Errorf("invalid build role")
	}
	if b, err := hex.DecodeString(digest); err != nil || len(b) != sha256.Size || strings.ToLower(digest) != digest ||
		root == "/" || !sshBinaryPattern.MatchString(root) || filepath.Clean(root) != root {
		return "", fmt.Errorf("invalid devtest work root or SHA-256")
	}
	return filepath.Join(root, role+"-builds", digest, "dingo-"+role), nil
}

// HashBuild verifies the supported architecture without running developer
// code on the controller. Publication independently validates the transfer.
func HashBuild(f *os.File) (string, error) {
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("build must be a regular file")
	}
	header, err := elf.NewFile(f)
	if err != nil {
		return "", fmt.Errorf("expected a Linux ELF binary")
	}
	defer header.Close()
	machine := map[string]elf.Machine{"amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64}[runtime.GOARCH]
	if machine == 0 || header.Machine != machine || header.Class != elf.ELFCLASS64 || (header.Type != elf.ET_EXEC && header.Type != elf.ET_DYN) {
		return "", fmt.Errorf("expected an executable for linux/%s", runtime.GOARCH)
	}
	h := sha256.New()
	if _, err = io.Copy(h, io.NewSectionReader(f, 0, info.Size())); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func VerifyBuild(path, digest string) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0500 {
		return fmt.Errorf("devtest build missing or permissions changed")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	actual, err := HashBuild(f)
	if err != nil || actual != digest {
		return fmt.Errorf("devtest build SHA-256 mismatch")
	}
	return nil
}

// PublishClient never replaces an existing binary, even after a failed
// verification. Concurrent publishers can only install identical content.
func PublishClient(ctx context.Context, ep RemoteEndpoint, file *os.File, path, digest string) (bool, error) {
	return PublishBuild(ctx, ep, file, path, digest, "client")
}

func PublishBuild(ctx context.Context, ep RemoteEndpoint, file *os.File, path, digest, role string) (bool, error) {
	root := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	want, err := BuildPath(root, digest, role)
	if err != nil || want != path {
		return false, fmt.Errorf("invalid devtest build path")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	preflight := fmt.Sprintf(`set -eu
test "$(uname -s)/$(uname -m)" = Linux/%s || { echo 'incompatible execution host' >&2; exit 1; }
`, arch)
	if role == "client" {
		preflight += `test -c /dev/fuse && test -r /dev/fuse && test -w /dev/fuse || { echo '/dev/fuse unavailable' >&2; exit 1; }
command -v fusermount3 >/dev/null || command -v fusermount >/dev/null || { echo 'missing fusermount' >&2; exit 1; }
`
	}
	result, err := deploymentCommand(ctx, ep, preflight+buildStoreScript(root, digest, role, false), nil)
	if err != nil {
		return false, err
	}
	switch strings.TrimSpace(result) {
	case "READY":
		return true, nil
	case "MISSING":
	default:
		return false, fmt.Errorf("unexpected build cache response")
	}
	if _, err = file.Seek(0, 0); err != nil {
		return false, err
	}
	result, err = deploymentCommand(ctx, ep, buildStoreScript(root, digest, role, true), file)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(result) != "READY" {
		return false, fmt.Errorf("build publication was not confirmed")
	}
	return false, nil
}

func buildStoreScript(root, digest, role string, upload bool) string {
	base := fmt.Sprintf(`set -eu
umask 077
root='%s'
hash='%s'
role='%s'
dir="$root/$role-builds/$hash"
target="$dir/dingo-$role"
test "$(realpath -m "$dir")" = "$dir" || { echo 'unsafe build path' >&2; exit 1; }
for p in "$root" "$root/$role-builds" "$dir"; do
    mkdir -p "$p"
    test -d "$p" && test ! -L "$p" && test -O "$p" || exit 1
    case "$(stat -c %%a "$p")" in ?00|?50|?55) ;; *) echo 'writable or unsafe build directory' >&2; exit 1;; esac
done
verify() {
    test -f "$target" && test ! -L "$target" && test -O "$target" &&
    test "$(stat -c %%a "$target")" = 500 &&
    test "$(sha256sum "$target" | cut -d ' ' -f 1)" = "$hash" ||
        { echo 'invalid existing build' >&2; exit 1; }
    echo READY
}
`, root, digest, role)
	if !upload {
		return base + `if test -e "$target" || test -L "$target"; then verify; else echo MISSING; fi`
	}
	return base + `tmp=$(mktemp "$dir/.upload.XXXXXXXX")
trap 'rm -f "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
cat > "$tmp"
test "$(sha256sum "$tmp" | cut -d ' ' -f 1)" = "$hash" || { echo 'build upload SHA-256 mismatch' >&2; exit 1; }
chmod 500 "$tmp"
ln -T "$tmp" "$target" 2>/dev/null || test -e "$target"
verify
`
}
