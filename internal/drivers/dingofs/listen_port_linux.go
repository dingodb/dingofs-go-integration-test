package dingofs

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Require the dynamically configured listener to belong to this process, not
// merely to respond on the port after a socket handoff race.
func ownsListeningPort(pid, port int) (bool, error) {
	base := filepath.Join("/proc", strconv.Itoa(pid))
	fds, err := os.ReadDir(filepath.Join(base, "fd"))
	if err != nil {
		return false, err
	}
	inodes := map[string]bool{}
	for _, fd := range fds {
		target, e := os.Readlink(filepath.Join(base, "fd", fd.Name()))
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return false, e
		}
		if strings.HasPrefix(target, "socket:[") && strings.HasSuffix(target, "]") {
			inodes[strings.TrimSuffix(strings.TrimPrefix(target, "socket:["), "]")] = true
		}
	}
	wanted := fmt.Sprintf("%04X", port)
	for _, name := range []string{"tcp", "tcp6"} {
		data, e := os.ReadFile(filepath.Join(base, "net", name))
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return false, e
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 10 && fields[3] == "0A" && strings.HasSuffix(fields[1], ":"+wanted) && inodes[fields[9]] {
				return true, nil
			}
		}
	}
	return false, nil
}
