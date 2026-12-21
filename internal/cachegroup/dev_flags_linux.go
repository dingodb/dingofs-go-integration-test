package cachegroup

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"dingofs-test/internal/configfile"
)

// Only inspect the current PID's startup log in the owned session directory.
// A previous incarnation of the member may have left logs here.
func (l *localNode) observeDevFlags(ctx context.Context) (map[string]string, error) {
	r := l.resource
	root, err := os.OpenRoot(filepath.Join(r.runtimeBase("log"), "log"))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for {
		if err := l.checkProcess(); err != nil {
			return nil, err
		}
		entries, err := root.Open(".")
		if err != nil {
			return nil, err
		}
		list, e := entries.ReadDir(256)
		entries.Close()
		if e != nil && e != io.EOF {
			return nil, e
		}
		for _, de := range list {
			name := de.Name()
			if !de.Type().IsRegular() || !strings.HasPrefix(name, "dingo-cache.") || !strings.HasSuffix(name, "."+strconv.Itoa(r.PID)) {
				continue
			}
			f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
			if err != nil {
				return nil, err
			}
			data, e := io.ReadAll(io.LimitReader(f, 1<<20))
			f.Close()
			if e != nil {
				return nil, e
			}
			got := map[string]string{}
			active := false
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if strings.Contains(line, "Current flags:") {
					active = true
					continue
				}
				if !active {
					continue
				}
				if !strings.HasPrefix(line, "--") {
					break
				}
				if k, v, ok := strings.Cut(line[2:], "="); ok {
					got[k] = v
				}
			}
			if got["group_name"] != r.GroupName || got["id"] != r.MemberID {
				continue
			}
			for key, v := range r.OverrideFlags {
				if value, ok := got[key]; !ok || value != v {
					return nil, fmt.Errorf("cache startup flag missing or mismatched: %s", key)
				}
			}
			return configfile.Redact(got), l.checkProcess()
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("no cache startup flags for pid %d: %w", r.PID, ctx.Err())
		case <-time.After(60 * time.Millisecond):
		}
	}
}
