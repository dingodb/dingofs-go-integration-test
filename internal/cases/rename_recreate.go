package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sort"
	"syscall"
	"time"
)

// RenameRecreateOldVisibility checks that recreating a renamed source does not
// alias the old object's content at either path. It observes post-return states.
func RenameRecreateOldVisibility(ctx context.Context, c *CaseContext) error {
	return phasesRenameRecreateOldVisibility(ctx, c, directMetadataPhase(ctx))
}

func phasesRenameRecreateOldVisibility(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("写入旧路径的第一版文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, metadata clients and checks are required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	v1, err := check.Payload(c.Seed, c.paramString("source", "old"), 1, 0, c.paramSize("v1_size", 65536))
	if err != nil {
		return err
	}
	v2, err := check.Payload(c.Seed, c.paramString("source", "old"), 2, 0, c.paramSize("v2_size", 98304))
	if err != nil {
		return err
	}
	write := func(data []byte, phase string) (uint32, time.Time, error) {
		result, e := c.Client.WriteFile(ctx, c.paramString("source", "old"), data)
		start := time.Now()
		if e = operation("writer "+phase, result, e); e != nil {
			return 0, start, e
		}
		if e = c.Checks.Length(phase+"/write-complete", int64(len(data)), result.Bytes); e != nil {
			return 0, start, e
		}
		meta, result, e := c.WriterMetadata.Stat(ctx, c.paramString("source", "old"))
		if e = operation("writer "+phase+" stat", result, e); e != nil {
			return 0, start, e
		}
		e = c.Checks.Bool(phase+"/writer-regular", true, !meta.IsDir)
		return meta.Mode, start, e
	}
	mode1, start, err := write(v1, "baseline")
	if err != nil {
		return err
	}
	ctx, phaseErr = begin("核验旧路径的第一版文件")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observeRenameRecreate(ctx, c, "baseline", map[string][]byte{c.paramString("source", "old"): v1}, map[string]uint32{c.paramString("source", "old"): mode1}, window, start, nil); err != nil {
		return err
	}
	ctx, phaseErr = begin("将旧路径改名为新路径")
	if phaseErr != nil {
		return phaseErr
	}
	renamed, err := c.WriterMetadata.Rename(ctx, c.paramString("source", "old"), c.paramString("destination", "new"))
	start = time.Now()
	if err = operation("writer rename", renamed, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("rename/complete", 0, renamed.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("确认旧名消失且新名可读")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observeRenameRecreate(ctx, c, "rename", map[string][]byte{c.paramString("source", "old"): nil, c.paramString("destination", "new"): v1}, map[string]uint32{c.paramString("destination", "new"): mode1}, c.renameWindow(window), start, nil); err != nil {
		return err
	}
	ctx, phaseErr = begin("在旧路径重建第二版文件")
	if phaseErr != nil {
		return phaseErr
	}
	mode2, start, err := write(v2, "recreate")
	if err != nil {
		return err
	}
	ctx, phaseErr = begin("同时核验新旧路径的版本")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observeRenameRecreate(ctx, c, "recreate", map[string][]byte{c.paramString("source", "old"): v2, c.paramString("destination", "new"): v1}, map[string]uint32{c.paramString("source", "old"): mode2, c.paramString("destination", "new"): mode1}, window, start, map[string][]byte{c.paramString("source", "old"): v1}); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除新旧路径")
	if phaseErr != nil {
		return phaseErr
	}
	var removedCount int64
	for _, path := range []string{c.paramString("source", "old"), c.paramString("destination", "new")} {
		removed, e := c.Client.Remove(ctx, path)
		if e = operation("writer cleanup "+path, removed, e); e != nil {
			return e
		}
		removedCount++
	}
	start = time.Now()
	if err = c.Checks.Length("cleanup/unlink-complete", 2, removedCount); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验新旧路径均已删除")
	if phaseErr != nil {
		return phaseErr
	}
	return observeRenameRecreate(ctx, c, "cleanup", map[string][]byte{c.paramString("source", "old"): nil, c.paramString("destination", "new"): nil}, nil, window, start, nil)
}

type recreateObservation struct {
	meta       executor.FileMetadata
	stat, read executor.OpResult
	data       []byte
}

// All paths and the directory must be correct in the same observation round;
// successful checks from separate rounds cannot conceal path aliasing.
func observeRenameRecreate(ctx context.Context, c *CaseContext, phase string, expected map[string][]byte, modes map[string]uint32, window time.Duration, start time.Time, previous map[string][]byte) error {
	paths, wantNames := []string{}, []string{}
	for path, data := range expected {
		paths = append(paths, path)
		if data != nil {
			wantNames = append(wantNames, path)
		}
	}
	sort.Strings(paths)
	sort.Strings(wantNames)
	var snapshots map[string]recreateObservation
	var names []string
	var elapsed time.Duration
	var progress visibilityProgress
	var boundaryErr error
	for attempt := 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, start, window); err != nil {
			return err
		}
		progress.begin(start)
		if err := ctx.Err(); err != nil {
			return err
		}
		snapshots = map[string]recreateObservation{}
		correct := true
		for _, path := range paths {
			var s recreateObservation
			var err error
			s.meta, s.stat, err = c.ReaderMetadata.Stat(ctx, path)
			if err != nil {
				return fmt.Errorf("reader %s/%s stat transport: %w", phase, path, err)
			}
			if s.stat.Errno != 0 && s.stat.Errno != int(syscall.ENOENT) {
				return &TargetError{Op: "reader stat " + path, Errno: s.stat.Errno}
			}
			data := expected[path]
			if data == nil {
				correct = correct && s.stat.Errno == int(syscall.ENOENT)
			} else {
				s.data, s.read, err = c.Reader.ReadFile(ctx, path)
				if err != nil {
					return fmt.Errorf("reader %s/%s read transport: %w", phase, path, err)
				}
				if s.read.Errno != 0 && s.read.Errno != int(syscall.ENOENT) {
					return &TargetError{Op: "reader read " + path, Errno: s.read.Errno}
				}
				if s.read.Errno != 0 {
					s.data = nil
				}
				if s.read.Errno == 0 && c.ConsistencyContract != "final-consistency" {
					validate := checkVisibleContent
					if path == c.paramString("source", "old") && (phase == "baseline" || phase == "recreate") {
						validate = checkVisibleWriteContent
					}
					var history [][]byte
					if known, ok := previous[path]; ok {
						history = append(history, known)
					}
					if err = validate(s.data, data, history...); err != nil {
						return errors.Join(fmt.Errorf("%s/%s: %w", phase, path, err), c.Checks.Content(phase+"/"+renameRecreateCheckPath(c, path)+"/content", data, s.data))
					}
				}
				correct = correct && s.stat.Errno == 0 && s.meta.Size == int64(len(data)) && !s.meta.IsDir && s.meta.Mode == modes[path] && s.read.Errno == 0 && bytes.Equal(s.data, data)
			}
			snapshots[path] = s
		}
		var result executor.OpResult
		var err error
		names, result, err = c.ReaderMetadata.ReadDir(ctx)
		if err = operation("reader "+phase+" readdir", result, err); err != nil {
			return err
		}
		elapsed = time.Since(start)
		if c.Observations != nil {
			for _, path := range paths {
				s := snapshots[path]
				exists := s.stat.Errno == 0
				digest := sha256.Sum256(s.data)
				*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: progress.roundStarted, Phase: phase + "/" + path, Attempt: attempt, Elapsed: elapsed, Errno: s.stat.Errno, Exists: &exists, Length: len(s.data), Digest: hex.EncodeToString(digest[:]), MetadataSize: s.meta.Size, Names: slices.Clone(names)})
			}
		}
		done, e := progress.advance(correct && slices.Equal(names, wantNames), elapsed, window, c.ConsistencyContract)
		if done {
			boundaryErr = e
			break
		}
		if e != nil {
			return e
		}
		if err = pauseForVisibility(ctx, progress.remaining(elapsed, window)); err != nil {
			return err
		}
	}
	errs := []error{boundaryErr, progress.checkConvergence(c, phase, window, elapsed), c.Checks.Bool(phase+"/directory", true, slices.Equal(names, wantNames))}
	for _, path := range paths {
		s := snapshots[path]
		key := phase + "/" + renameRecreateCheckPath(c, path)
		if expected[path] == nil {
			errs = append(errs, c.Checks.Bool(key+"/absent", false, s.stat.Errno == 0))
			continue
		}
		errs = append(errs, c.Checks.Bool(key+"/present", true, s.stat.Errno == 0), c.Checks.Length(key+"/size", int64(len(expected[path])), s.meta.Size), c.Checks.Bool(key+"/mode", true, s.stat.Errno == 0 && !s.meta.IsDir && s.meta.Mode == modes[path]), c.Checks.Errno(key+"/open", 0, s.read.Errno), c.Checks.Length(key+"/length", int64(len(expected[path])), int64(len(s.data))), c.Checks.Content(key+"/content", expected[path], s.data))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("reader %s did not converge: %w", phase, err)
	}
	return nil
}

func renameRecreateCheckPath(c *CaseContext, path string) string {
	if path == c.paramString("source", "old") {
		return "old"
	}
	return "new"
}
