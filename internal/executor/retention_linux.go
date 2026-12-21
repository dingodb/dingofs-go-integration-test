package executor

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"dingofs-test/internal/configfile"
)

const RetentionFlag = "--internal-retention"
const ledger = ".go-auto-retention"

type ClosedArtifact struct {
	Relative string
	Failed   bool
	SHA256   string `json:",omitempty"`
}
type RetentionRequest struct {
	Policy configfile.Retention
	Apply  bool
	Roots  map[string][]ClosedArtifact
}
type RetentionResult struct {
	Eligible, Removed, Retained int
	Paths, Warnings             []string
}

type artifactRecord struct {
	ClosedArtifact
	Closed        time.Time
	Device, Inode uint64
	Changed       syscall.Timespec
}

var clientArtifact = regexp.MustCompile(`^runs/[0-9]{8}-[0-9]{6}-[0-9a-f]{32}/sessions/[a-zA-Z0-9_.-]{1,48}-[a-f0-9]{32}/[a-zA-Z0-9_-]{1,64}/start-[0-9]{2,10}/(log|cache|mount|client\.conf)$`)
var cacheArtifact = regexp.MustCompile(`^(artifacts/)?[a-f0-9]{32}/[a-zA-Z0-9_-]{1,100}/(log|process\.log)$`)

func (a ClosedArtifact) key() string {
	return fmt.Sprintf("%x.json", sha256.Sum256([]byte(a.Relative)))
}
func (a ClosedArtifact) valid() bool {
	if !filepath.IsLocal(a.Relative) || filepath.Clean(a.Relative) != a.Relative {
		return false
	}
	if cacheArtifact.MatchString(a.Relative) {
		return filepath.Base(a.Relative) == "log" || strings.HasPrefix(a.Relative, "artifacts/")
	}
	return clientArtifact.MatchString(a.Relative) && !(a.Failed && filepath.Base(a.Relative) == "cache")
}

func identifyArtifact(root string, a ClosedArtifact) (artifactRecord, error) {
	var rec artifactRecord
	if !a.valid() {
		return rec, fmt.Errorf("invalid artifact identity")
	}
	path := filepath.Join(root, a.Relative)
	if err := CheckOwnedDirectory(path); err != nil {
		return rec, err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return rec, err
	}
	stat := st.Sys().(*syscall.Stat_t)
	leaf := filepath.Base(path)
	file := leaf == "client.conf" || leaf == "process.log"
	if int(stat.Uid) != os.Geteuid() || file && (!st.Mode().IsRegular() || stat.Nlink != 1) || !file && !st.IsDir() {
		return rec, fmt.Errorf("artifact type or owner changed")
	}
	if leaf == "client.conf" {
		snap, err := configfile.Inspect(path)
		if err != nil || snap.SHA256 != a.SHA256 {
			return rec, fmt.Errorf("client.conf digest mismatch")
		}
	}
	rec = artifactRecord{ClosedArtifact: a, Device: uint64(stat.Dev), Inode: stat.Ino, Changed: stat.Ctim}
	return rec, nil
}

func registerArtifact(dir, root string, a ClosedArtifact, now time.Time) error {
	rec, err := identifyArtifact(root, a)
	if err != nil {
		return err
	}
	rec.Closed = now
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, a.key()), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(raw)
	return errors.Join(err, f.Sync(), f.Close())
}

func loadRecord(path string) (artifactRecord, error) {
	var rec artifactRecord
	st, err := os.Lstat(path)
	if err != nil {
		return rec, err
	}
	if !st.Mode().IsRegular() || st.Size() > 4096 || st.Mode().Perm() != 0600 || int(st.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return rec, fmt.Errorf("unsafe retention record")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return rec, err
	}
	if json.Unmarshal(b, &rec) != nil || !rec.valid() || rec.Closed.IsZero() || rec.key() != filepath.Base(path) {
		return rec, fmt.Errorf("invalid retention record")
	}
	return rec, nil
}

// The application uses cache/<shard>/stage. Refuse even an unfamiliar stage
// layout when files or symlinks are present, including after a successful test.
func checkCache(ctx context.Context, path string) error {
	return filepath.WalkDir(path, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("cache contains symlink")
		}
		if !e.IsDir() && (e.Name() == "stage" || strings.Contains(strings.TrimPrefix(p, path), "/stage/")) {
			return fmt.Errorf("stage data retained")
		}
		return nil
	})
}
func expireArtifact(ctx context.Context, root, marker string, q RetentionRequest, now time.Time, result *RetentionResult) error {
	rec, err := loadRecord(marker)
	if err != nil {
		return err
	}
	days := q.Policy.SuccessDays
	if rec.Failed {
		days = q.Policy.FailureDays
	}
	leaf := filepath.Base(rec.Relative)
	if leaf == "cache" && q.Policy.ClearCache {
		days = 0
	}
	if now.Before(rec.Closed.Add(time.Duration(days) * 24 * time.Hour)) {
		result.Retained++
		return nil
	}
	path := filepath.Join(root, rec.Relative)
	actual, err := identifyArtifact(root, rec.ClosedArtifact)
	if os.IsNotExist(err) {
		if q.Apply {
			return os.Remove(marker)
		}
		return nil
	}
	if err != nil {
		return err
	}
	actual.Closed = rec.Closed
	if actual != rec {
		return fmt.Errorf("artifact changed since shutdown")
	}
	if leaf == "cache" {
		if err := checkCache(ctx, path); err != nil {
			return err
		}
	}
	if leaf == "mount" {
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		if len(entries) != 0 {
			return fmt.Errorf("non-empty mountpoint retained")
		}
	}
	result.Eligible++
	if len(result.Paths) < 100 {
		result.Paths = append(result.Paths, path)
	}
	if !q.Apply {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	current, err := identifyArtifact(root, rec.ClosedArtifact)
	if err != nil {
		return err
	}
	current.Closed = rec.Closed
	if current != rec {
		return fmt.Errorf("artifact changed during cleanup")
	}
	if leaf == "cache" || leaf == "log" {
		err = os.RemoveAll(path)
	} else {
		err = os.Remove(path)
	}
	if err != nil {
		return err
	}
	result.Removed++
	if err = os.Remove(marker); err != nil {
		return err
	}
	// Never remove the configured root or recurse into a sibling generation.
	for parent := filepath.Dir(path); parent != root; parent = filepath.Dir(parent) {
		if filepath.Dir(parent) == root && (filepath.Base(parent) == "runs" || filepath.Base(parent) == "artifacts") {
			break
		}
		if os.Remove(parent) != nil {
			break
		}
	}
	return nil
}
func (r *RetentionResult) warn(path string, err error) {
	r.Retained++
	if len(r.Warnings) < 30 {
		r.Warnings = append(r.Warnings, fmt.Sprintf("%s: %v", path, err))
	}
}

func sweepRoot(ctx context.Context, root string, items []ClosedArtifact, q RetentionRequest, now time.Time, result *RetentionResult) error {
	if !filepath.IsAbs(root) || root == "/" || filepath.Clean(root) != root {
		return fmt.Errorf("invalid retention root")
	}
	dir := filepath.Join(root, ledger)
	if err := CheckOwnedDirectory(dir); err != nil {
		return err
	}
	if len(items) > 0 {
		if !q.Apply {
			return fmt.Errorf("cannot register in preview")
		}
		if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
			return err
		}
	}
	st, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !st.IsDir() || st.Mode().Perm() != 0700 || int(st.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return fmt.Errorf("unsafe retention directory")
	}
	lock, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := registerArtifact(dir, root, item, now); err != nil {
			result.warn(item.Relative, err)
		}
	}
	if len(items) > 0 && !q.Policy.Automatic {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		path := filepath.Join(dir, entry.Name())
		if err := expireArtifact(ctx, root, path, q, now, result); err != nil {
			result.warn(path, err)
		}
	}
	return nil
}

func retainLocal(ctx context.Context, q RetentionRequest, now time.Time) (RetentionResult, error) {
	var result RetentionResult
	if err := q.Policy.Validate(); err != nil {
		return result, err
	}
	for root, items := range q.Roots {
		if err := sweepRoot(ctx, root, items, q, now, &result); err != nil {
			result.warn(root, err)
		}
	}
	return result, ctx.Err()
}
func ServeRetention(ctx context.Context, in io.Reader, out io.Writer) error {
	var q RetentionRequest
	d := json.NewDecoder(io.LimitReader(in, 4<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(&q); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing retention input")
	}
	r, err := retainLocal(ctx, q, time.Now().UTC())
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(r)
}
func Retain(ctx context.Context, ep RemoteEndpoint, q RetentionRequest) (RetentionResult, error) {
	if ep.Host == "" {
		return retainLocal(ctx, q, time.Now().UTC())
	}
	var r RetentionResult
	cmd, err := RemoteCommand(ctx, ep, RetentionFlag)
	if err != nil {
		return r, err
	}
	b, err := json.Marshal(q)
	if err != nil {
		return r, err
	}
	cmd.Stdin = bytes.NewReader(b)
	var out = configFileCapture{limit: 1 << 20}
	cmd.Stdout = &out
	cmd.WaitDelay = time.Second
	if err = cmd.Start(); err != nil {
		return r, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		<-done
		return r, ctx.Err()
	case err = <-done:
	}
	if err != nil || out.over {
		return r, fmt.Errorf("remote retention helper failed")
	}
	err = json.Unmarshal(out.b, &r)
	return r, err
}
