package control

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"path"
	"strconv"
	"strings"
)

type DirStat struct {
	Filesystem                         string `json:"filesystem"`
	Path                               string `json:"path"`
	Files, Directories, Inodes, Length int64
}

// dingo may exit zero for an RPC error in JSON mode; never trust exit status alone.
func dingoResult(raw []byte) (json.RawMessage, error) {
	var envelope struct {
		Error *struct {
			Code *int `json:"code"`
		} `json:"error"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("invalid dingo JSON: %w", err)
	}
	if envelope.Error == nil || envelope.Error.Code == nil || *envelope.Error.Code != 0 || len(envelope.Result) == 0 {
		return nil, fmt.Errorf("dingo returned RPC error or incomplete JSON envelope")
	}
	return envelope.Result, nil
}
func (c *Controller) volumePath(relative string) (string, error) {
	if relative == "" || path.IsAbs(relative) || path.Clean(relative) != relative || relative == "." || relative == ".." || strings.HasPrefix(relative, "../") || strings.ContainsRune(relative, 0) {
		return "", fmt.Errorf("unsafe management path %q", relative)
	}
	root := c.config.Namespace
	if !strings.HasPrefix(root, "/.dingofs-test/") || path.Clean(root) != root || len(strings.Split(strings.Trim(root, "/"), "/")) != 3 {
		return "", fmt.Errorf("management requires an isolated case namespace")
	}
	return path.Join(root, relative), nil
}
func parseDirStat(raw []byte, filesystem, relative, absolute string) (DirStat, error) {
	result, err := dingoResult(raw)
	if err != nil {
		return DirStat{}, err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(result, &fields); err != nil {
		return DirStat{}, err
	}
	var actual, kind string
	if json.Unmarshal(fields["path"], &actual) != nil || actual != absolute || json.Unmarshal(fields["type"], &kind) != nil || kind != "directory" {
		return DirStat{}, fmt.Errorf("dingo directory identity mismatch")
	}
	number := func(key string) (int64, error) {
		var text string
		if err := json.Unmarshal(fields[key], &text); err != nil {
			return 0, fmt.Errorf("missing or invalid dingo counter %s", key)
		}
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("invalid dingo counter %s", key)
		}
		return n, nil
	}
	s := DirStat{Filesystem: filesystem, Path: relative}
	if s.Files, err = number("files"); err != nil {
		return s, err
	}
	if s.Directories, err = number("dirs"); err != nil {
		return s, err
	}
	if s.Length, err = number("length"); err != nil {
		return s, err
	}
	if s.Files > math.MaxInt64-s.Directories {
		return s, fmt.Errorf("dingo inode count overflow")
	}
	s.Inodes = s.Files + s.Directories
	return s, nil
}
func (c *Controller) dirStat(ctx context.Context, relative string, recursive bool) (DirStat, error) {
	absolute, err := c.volumePath(relative)
	if err != nil {
		return DirStat{}, err
	}
	args := []string{"info", "--path", absolute}
	if recursive {
		args = append(args, "--recursive", "--strict")
	}
	e, err := c.execute(ctx, FamilyDirStat, args...)
	if err != nil {
		return DirStat{}, err
	}
	return parseDirStat(e.Stdout, c.config.Filesystem, relative, absolute)
}
func (c *Controller) DirInfo(ctx context.Context, p string) (DirStat, error) {
	return c.dirStat(ctx, p, false)
}
func (c *Controller) DirInfoRecursive(ctx context.Context, p string) (DirStat, error) {
	return c.dirStat(ctx, p, true)
}
func (c *Controller) DirSync(ctx context.Context, p string) (DirStat, error) {
	absolute, err := c.volumePath(p)
	if err != nil {
		return DirStat{}, err
	}
	e, err := c.execute(ctx, FamilyDirStat, "syncdir", "--path", absolute, "--repair")
	if err != nil {
		return DirStat{}, err
	}
	if _, err = dingoResult(e.Stdout); err != nil {
		return DirStat{}, err
	}
	// syncdir returns discrepancies, not counters. Query counters after repair.
	return c.DirInfo(ctx, p)
}
