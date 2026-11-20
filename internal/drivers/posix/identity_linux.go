package posix

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type Identity struct {
	MountID                              uint64
	Root, FSType, Source, Device, HostID string
}

func ParseMountInfo(data, mount string) (Identity, error) {
	var found Identity
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		sep := -1
		for i, f := range fields {
			if f == "-" {
				sep = i
				break
			}
		}
		if sep < 6 || sep+3 >= len(fields) || unescape.Replace(fields[4]) != mount {
			continue
		}
		id, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return Identity{}, err
		}
		found = Identity{MountID: id, Root: unescape.Replace(fields[3]), FSType: fields[sep+1], Source: unescape.Replace(fields[sep+2]), Device: fields[2]}
	}
	if found.MountID == 0 {
		return found, fmt.Errorf("not an explicit mount root: %s", mount)
	}
	return found, nil
}
func Probe(mount, output string) (Identity, error) {
	if !filepath.IsAbs(mount) || filepath.Clean(mount) != mount {
		return Identity{}, fmt.Errorf("mount must be a clean absolute path")
	}
	resolved, err := filepath.EvalSymlinks(mount)
	if err != nil {
		return Identity{}, err
	}
	if resolved != mount {
		return Identity{}, fmt.Errorf("symlink mount rejected")
	}
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return Identity{}, err
	}
	id, err := ParseMountInfo(string(data), mount)
	if err != nil {
		return id, err
	}
	bootID, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return id, fmt.Errorf("host identity: %w", err)
	}
	id.HostID = strings.TrimSpace(string(bootID))
	if id.HostID == "" {
		return id, fmt.Errorf("empty host identity")
	}
	if output != "" {
		out, err := filepath.Abs(output)
		if err != nil {
			return id, err
		}
		for {
			_, err = os.Stat(out)
			if err == nil {
				break
			}
			if !os.IsNotExist(err) || filepath.Dir(out) == out {
				return id, fmt.Errorf("output parent: %w", err)
			}
			out = filepath.Dir(out)
		}
		var target, artifact syscall.Stat_t
		if err = syscall.Stat(mount, &target); err != nil {
			return id, err
		}
		if err = syscall.Stat(out, &artifact); err != nil {
			return id, err
		}
		if target.Dev == artifact.Dev {
			return id, fmt.Errorf("output must be outside the target filesystem (including bind aliases)")
		}
	}
	return id, nil
}
