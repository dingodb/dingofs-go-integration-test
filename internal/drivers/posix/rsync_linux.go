package posix

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"
	"syscall"
	"time"

	"dingofs-test/tools"
)

type RsyncMismatch string

func (m RsyncMismatch) Error() string { return string(m) }

const rsyncDirectory = "rsync-tree"

// RsyncIncremental invokes only the embedded fixture against a case-owned directory.
func (r *Root) RsyncIncremental(ctx context.Context, action, phase string) error {
	if (action != "write" && action != "read") || (phase != "initial" && phase != "incremental" && phase != "dataset" && phase != "archive" && !(action == "write" && phase == "directory-mtime")) {
		return fmt.Errorf("invalid rsync operation")
	}
	if action == "write" {
		if r.readOnly {
			return fmt.Errorf("rsync writer needs an owned root")
		}
		if phase != "incremental" {
			if err := r.Mkdir(rsyncDirectory); err != nil {
				return err
			}
		} else if err := r.verifyRsyncTree(); err != nil {
			return err
		}
	}
	directory, err := r.root.OpenFile(rsyncDirectory, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer directory.Close()
	if action == "write" {
		info, err := directory.Stat()
		if err != nil || !os.SameFile(r.ownedDirs[rsyncDirectory], info) {
			return fmt.Errorf("rsync directory identity changed")
		}
	}

	budget := 70 * time.Second
	if phase == "dataset" {
		// Allow the 1024-file transfer plus fixture construction / verification.
		budget = 270 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	cmd := exec.CommandContext(ctx, "python3", "-", "--helper", action, phase)
	cmd.ExtraFiles = []*os.File{directory}
	return runRsyncFixture(cmd, r, action, phase)
}

func (r *Root) verifyRsyncTree() error {
	names, err := r.ReadDirAt(rsyncDirectory)
	if err != nil {
		return err
	}
	if len(names) != 5 {
		return fmt.Errorf("unexpected rsync tree entries: %v", names)
	}
	for _, name := range names {
		key := path.Join(rsyncDirectory, name)
		info, err := r.root.Lstat(key)
		if err != nil {
			return err
		}
		if !os.SameFile(info, r.owned[key]) && !os.SameFile(info, r.ownedDirs[key]) && !os.SameFile(info, r.ownedLinks[key]) {
			return fmt.Errorf("rsync entry identity changed: %s", name)
		}
		if name == "empty" {
			children, err := r.ReadDirAt(key)
			if err != nil || len(children) != 0 {
				return fmt.Errorf("expected empty rsync directory")
			}
		}
	}
	return nil
}

func runRsyncFixture(cmd *exec.Cmd, r *Root, action, phase string) error {
	cmd.Stdin = strings.NewReader(tools.RsyncIncremental)
	output, err := cmd.CombinedOutput()
	if err != nil {
		var exit *exec.ExitError
		if action == "read" && errors.As(err, &exit) && exit.ExitCode() == 3 {
			return RsyncMismatch(strings.TrimSpace(string(output)))
		}
		if action == "write" {
			r.unsafeMutation = true
		}
		return fmt.Errorf("rsync %s %s: %v: %s", action, phase, err, strings.TrimSpace(string(output)))
	}
	if action == "read" {
		return nil
	}
	r.unsafeMutation = true
	if phase == "directory-mtime" {
		var expected, first int64
		if _, err := fmt.Sscan(string(output), &expected, &first); err != nil || expected != 1704164645000000000 {
			return fmt.Errorf("invalid directory time evidence: %q", output)
		}
		for _, leaf := range []string{"alpha", "beta"} {
			name := path.Join(rsyncDirectory, leaf)
			info, err := r.root.Lstat(name)
			if err != nil || !info.Mode().IsRegular() {
				return fmt.Errorf("invalid rsync output %s: %v", name, err)
			}
			r.owned[name] = info
		}
		r.unsafeMutation = false
		if expected != first {
			return RsyncMismatch(fmt.Sprintf("directory mtime in ns: expected %d, first stat %d", expected, first))
		}
		return nil
	}
	if phase == "dataset" {
		if err := r.trackRsyncDataset(); err != nil {
			return err
		}
		r.unsafeMutation = false
		return nil
	}
	changed := "obsolete"
	if phase == "incremental" {
		changed = "added"
		delete(r.owned, path.Join(rsyncDirectory, "obsolete"))
	}
	for _, name := range []string{"empty", "payload", "hardlink", "symlink", changed} {
		key := path.Join(rsyncDirectory, name)
		info, err := r.root.Lstat(key)
		if err != nil {
			return err
		}
		switch {
		case name == "empty" && info.IsDir():
			r.ownedDirs[key] = info
		case name == "symlink" && info.Mode()&os.ModeSymlink != 0:
			r.ownedLinks[key] = info
		case name != "empty" && name != "symlink" && info.Mode().IsRegular():
			r.owned[key] = info
		default:
			return fmt.Errorf("unexpected rsync entry type: %s", name)
		}
	}
	r.unsafeMutation = false
	return nil
}

func (r *Root) trackRsyncDataset() error {
	for group := 0; group < 8; group++ {
		parent := fmt.Sprintf("%s/group-%02d", rsyncDirectory, group)
		samples := path.Join(parent, "samples")
		for _, name := range []string{parent, samples} {
			info, err := r.root.Lstat(name)
			if err != nil || !info.IsDir() {
				return fmt.Errorf("expected dataset directory %s: %v", name, err)
			}
			r.ownedDirs[name] = info
		}
		for index := 0; index < 128; index++ {
			name := fmt.Sprintf("%s/sample-%03d.bin", samples, index)
			info, err := r.root.Lstat(name)
			if err != nil || !info.Mode().IsRegular() {
				return fmt.Errorf("expected dataset file %s: %v", name, err)
			}
			r.owned[name] = info
		}
	}
	return nil
}
