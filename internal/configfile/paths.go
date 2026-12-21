package configfile

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Paths contains optional independent roots. WorkRoot is folded into the
// existing work_root field during inventory normalization.
type Paths struct {
	WorkRoot  string `yaml:"work_root,omitempty" json:"work_root,omitempty"`
	MountRoot string `yaml:"mount_root,omitempty" json:"mount_root,omitempty"`
	CacheRoot string `yaml:"cache_root,omitempty" json:"cache_root,omitempty"`
	LogRoot   string `yaml:"log_root,omitempty" json:"log_root,omitempty"`
}

func (p Paths) Overlay(o Paths) Paths {
	if o.WorkRoot != "" {
		p.WorkRoot = o.WorkRoot
	}
	if o.MountRoot != "" {
		p.MountRoot = o.MountRoot
	}
	if o.CacheRoot != "" {
		p.CacheRoot = o.CacheRoot
	}
	if o.LogRoot != "" {
		p.LogRoot = o.LogRoot
	}
	return p
}

func (p Paths) Validate(work string, cache bool) error {
	if p.WorkRoot != "" || cache && p.MountRoot != "" {
		return fmt.Errorf("unexpected work_root or mount_root in runtime paths")
	}
	roots := []string{work, p.MountRoot, p.CacheRoot, p.LogRoot}
	for i, v := range roots {
		if v == "" {
			continue
		}
		if !filepath.IsAbs(v) || filepath.Clean(v) != v || v == "/" || strings.ContainsAny(v, ",:\x00\r\n") {
			return fmt.Errorf("paths require clean absolute non-root directories")
		}
		for _, u := range roots[:i] {
			if u != "" && (strings.HasPrefix(u+"/", v+"/") || strings.HasPrefix(v+"/", u+"/")) {
				return fmt.Errorf("paths must not overlap: %s and %s", u, v)
			}
		}
	}
	return nil
}

func (p Paths) Scope(parts ...string) Paths {
	for _, v := range []*string{&p.MountRoot, &p.CacheRoot, &p.LogRoot} {
		if *v != "" {
			*v = filepath.Join(*v, filepath.Join(parts...))
		}
	}
	return p
}
func (p Paths) Root(work, kind string) string {
	var root string
	switch kind {
	case "mount":
		root = p.MountRoot
	case "cache":
		root = p.CacheRoot
	case "log":
		root = p.LogRoot
	}
	if root != "" {
		return root
	}
	return work
}
