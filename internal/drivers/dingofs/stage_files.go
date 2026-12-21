package dingofs

import (
	"bufio"
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// StageFiles records final block paths and successful backend PUTs for this PID.
// Keys omit the cache UUID and filesystem ID so that they match the backend log.
type StageFiles struct {
	At       time.Time
	Pending  []string
	Uploaded []string
}

type StageInspector struct{ remote *remoteManaged }

func OpenStageInspector(ctx context.Context, endpoint executor.RemoteEndpoint) (*StageInspector, error) {
	s := &StageInspector{}
	if endpoint.Host != "" {
		var err error
		s.remote, err = openManaged(ctx, endpoint)
		if err != nil {
			return nil, err
		}
	}
	return s, nil
}
func (s *StageInspector) Close() {
	if s.remote != nil {
		s.remote.close()
	}
}
func (s *StageInspector) Snapshot(ctx context.Context, r environment.Resource) (*StageFiles, error) {
	if s.remote == nil {
		return inspectWriterStage(ctx, r)
	}
	reply, err := s.remote.call(ctx, managedRequest{Op: "inspect-writer-stage", Resource: r})
	if err == nil && reply.Stage == nil {
		err = fmt.Errorf("missing stage response")
	}
	return reply.Stage, err
}

var stageKey = regexp.MustCompile(`^[0-9]+/(blocks/[0-9]+/[0-9]+/[0-9]+_[0-9]+_[0-9]+)$`)
var completedPut = regexp.MustCompile(`async_put_block \([^ ,]*/(blocks/[0-9]+/[0-9]+/[0-9]+_[0-9]+_[0-9]+), [0-9]+\) : OK <`)

func inspectWriterStage(ctx context.Context, r environment.Resource) (*StageFiles, error) {
	if !r.Owned || r.Role != "client1" || r.PID < 2 || !filepath.IsAbs(r.CacheDir) || filepath.Base(r.CacheDir) != "cache" || !filepath.IsAbs(r.Path) || filepath.Base(r.Path) != "mount" {
		return nil, fmt.Errorf("missing owned writer cache identity")
	}
	snap := &StageFiles{At: time.Now().UTC()}
	dirs, err := os.ReadDir(r.CacheDir)
	if err != nil {
		return nil, err
	}
	found := false
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		root := filepath.Join(r.CacheDir, dir.Name(), "stage")
		st, err := os.Lstat(root)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !st.IsDir() {
			return nil, fmt.Errorf("invalid stage directory")
		}
		found = true
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				return err
			}
			if !entry.Type().IsRegular() {
				return nil
			}
			key := stageKey.FindStringSubmatch(strings.TrimPrefix(path, root+"/"))
			if key != nil {
				snap.Pending = append(snap.Pending, key[1])
			}
			if len(snap.Pending) > 4096 {
				return fmt.Errorf("stage inventory exceeds limit")
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if !found {
		return nil, fmt.Errorf("writer stage directory missing")
	}
	logDir := filepath.Join(filepath.Dir(r.Path), "log")
	if r.ConfigFile != nil && r.ConfigFile.Flags["log_dir"] != "" {
		logDir = r.ConfigFile.Flags["log_dir"]
	}
	logs, err := filepath.Glob(filepath.Join(logDir, fmt.Sprintf("block_access_%d_*.log", r.PID)))
	if err != nil {
		return nil, err
	}
	for _, p := range logs {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		scan := bufio.NewScanner(f)
		for scan.Scan() {
			if ctx.Err() != nil {
				f.Close()
				return nil, ctx.Err()
			}
			key := completedPut.FindStringSubmatch(scan.Text())
			if key != nil {
				snap.Uploaded = append(snap.Uploaded, key[1])
			}
			if len(snap.Uploaded) > 4096 {
				f.Close()
				return nil, fmt.Errorf("upload inventory exceeds limit")
			}
		}
		err = scan.Err()
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	return snap, nil
}
