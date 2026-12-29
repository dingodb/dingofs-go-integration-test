// Package configfile captures disk configuration evidence, not runtime state.
package configfile

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

const MaxSize = 1 << 20

type Snapshot struct {
	Sources      map[string]string `json:"sources,omitempty"`
	Path         string            `json:"path"`
	SHA256       string            `json:"sha256"`
	Size         int64             `json:"size"`
	CapturedAt   time.Time         `json:"captured_at"`
	Kind         string            `json:"kind"`
	Flags        map[string]string `json:"flags"`
	RedactedKeys []string          `json:"redacted_keys,omitempty"`
}

var keyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`)
var forbidden = map[string]bool{"conf": true, "config": true, "flagfile": true, "fromenv": true, "tryfromenv": true, "undefok": true}
var publicKeys = func() map[string]bool {
	m := make(map[string]bool)
	for _, k := range strings.Fields("cache_store enable_cache enable_stage cache_group fill_group_cache vfs_data_writeback vfs_data_writeback_suffix vfs_dummy_server_port cache_dir log_dir log_level log_v daemonize fuse_attr_cache_timeout_s fuse_enable_readdir_cache fuse_entry_cache_timeout_s vfs_meta_dentry_cache_ttl_s vfs_meta_inode_attr_ttl_s vfs_meta_chunk_fresh_time_s group_name listen_ip listen_port id") {
		m[k] = true
	}
	return m
}()

// Parse accepts one explicit flag assignment per line. Errors never include values.
func Parse(data []byte) (map[string]string, error) {
	if len(data) > MaxSize {
		return nil, errors.New("configuration exceeds size limit")
	}
	if !utf8.Valid(data) {
		return nil, errors.New("configuration is not valid UTF-8")
	}
	flags := make(map[string]string)
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		for _, r := range line {
			if unicode.IsControl(r) && r != '\t' {
				return nil, fmt.Errorf("configuration line %d: invalid control character", i+1)
			}
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		invalid := func() (map[string]string, error) {
			return nil, fmt.Errorf("configuration line %d: invalid or prohibited assignment", i+1)
		}
		if !strings.HasPrefix(line, "-") {
			return invalid()
		}
		line = strings.TrimPrefix(line, "-")
		line = strings.TrimPrefix(line, "-")
		key, value, ok := strings.Cut(line, "=")
		if !ok || !keyPattern.MatchString(key) || forbidden[strings.ToLower(key)] {
			return invalid()
		}
		if _, exists := flags[key]; exists {
			return nil, fmt.Errorf("configuration line %d: duplicate flag", i+1)
		}
		flags[key] = value
	}
	return flags, nil
}

// Read opens nonblocking so replacement with a FIFO cannot hang inspection.
// Both descriptor metadata and the path identity must remain stable during reading.
func Read(path string) ([]byte, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, errors.New("configuration path must be clean and absolute")
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, errors.New("cannot open configuration file")
	}
	defer f.Close()
	before, err := f.Stat()
	if err != nil {
		return nil, errors.New("cannot stat configuration file")
	}
	if !before.Mode().IsRegular() {
		return nil, errors.New("configuration must be a regular file")
	}
	if before.Size() > MaxSize {
		return nil, errors.New("configuration exceeds size limit")
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if err != nil {
		return nil, errors.New("cannot read configuration file")
	}
	if len(data) > MaxSize {
		return nil, errors.New("configuration exceeds size limit")
	}
	after, err := f.Stat()
	if err != nil {
		return nil, errors.New("cannot stat configuration file after read")
	}
	current, err := os.Stat(path)
	if err != nil || !os.SameFile(before, after) || !os.SameFile(before, current) || before.Size() != after.Size() || before.ModTime() != after.ModTime() || after.Size() != int64(len(data)) {
		return nil, errors.New("configuration changed during read")
	}
	return data, nil
}

func Inspect(path string) (Snapshot, error) {
	data, err := Read(path)
	if err != nil {
		return Snapshot{}, err
	}
	return SnapshotBytes(path, data)
}

func SnapshotBytes(path string, data []byte) (Snapshot, error) {
	flags, err := Parse(data)
	if err != nil {
		return Snapshot{}, err
	}
	hash := sha256.Sum256(data)
	s := Snapshot{Path: path, SHA256: hex.EncodeToString(hash[:]), Size: int64(len(data)), CapturedAt: time.Now().UTC(), Kind: "file_snapshot", Flags: Redact(flags)}
	for key := range flags {
		if !publicKeys[key] && !PublicTuning(key, flags[key]) {
			s.RedactedKeys = append(s.RedactedKeys, key)
		}
	}
	sort.Strings(s.RedactedKeys)
	return s, nil
}

// Redact copies flags and exposes only explicitly known operational parameters.
func Redact(flags map[string]string) map[string]string {
	result := make(map[string]string, len(flags))
	for key, value := range flags {
		if !publicKeys[key] && !PublicTuning(key, flags[key]) {
			value = "[REDACTED]"
		}
		result[key] = value
	}
	return result
}

var decimal = regexp.MustCompile(`^[0-9]{1,12}([.][0-9]{1,12})?$`)

func PublicTuning(key, value string) bool {
	switch key {
	case "fuse_enable_keep_cache", "fuse_enable_direct_io", "vfs_meta_warmup_small_file_enable":
		return value == "true" || value == "false"
	case "vfs_prefetch_blocks", "cache_size_mb", "cache_expire_s", "free_space_ratio", "log_v", "shards", "upload_stage_max_inflights", "io_bandwidth_write_mb":
		return decimal.MatchString(value)
	case "log_level":
		return value == "INFO" || value == "WARNING" || value == "ERROR" || value == "FATAL"
	}
	return false
}

// Sources records keys only. Values stay subject to SnapshotBytes redaction.
func Sources(flags, overrides, profile map[string]string, runtime ...string) map[string]string {
	result := make(map[string]string, len(flags))
	for key := range flags {
		source := "base_config"
		if _, ok := overrides[key]; ok {
			source = "override"
		}
		if _, ok := profile[key]; ok {
			source = "profile"
		}
		result[key] = source
	}
	for _, key := range runtime {
		if _, ok := flags[key]; ok {
			result[key] = "runtime"
		}
	}
	return result
}
