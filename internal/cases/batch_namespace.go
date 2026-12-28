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

const batchFileCount = 32
const batchFileBytes = 4096

// BatchNamespaceVisibility observes the stable state after sequential batch
// mutations. It does not scan concurrently with mutations or test pagination.
func BatchNamespaceVisibility(ctx context.Context, c *CaseContext) error {
	return phasesBatchNamespaceVisibility(ctx, c, directMetadataPhase(ctx))
}

func phasesBatchNamespaceVisibility(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("批量创建原始文件")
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
	fileCount := c.paramInt("file_count", batchFileCount)
	fileBytes := c.paramSize("file_size", batchFileBytes)
	renameCount := c.paramInt("rename_count", batchFileCount/2)
	expected := map[string][]byte{}
	modes := map[string]uint32{}
	trace := batchTrace{origin: time.Now(), enabled: c.Observations != nil}
	var start time.Time
	var writtenBytes int64
	regular := true
	for i := 0; i < fileCount; i++ {
		if err = ctx.Err(); err != nil {
			return err
		}
		name := fmt.Sprintf("original-%02d", i)
		data, e := check.Payload(c.Seed, name, 1, 0, fileBytes)
		if e != nil {
			return e
		}
		result, e := c.Client.WriteFile(ctx, name, data)
		start = time.Now()
		if e = operation("writer create "+name, result, e); e != nil {
			return e
		}
		writtenBytes += result.Bytes
		opStart := time.Since(trace.origin)
		meta, result, e := c.WriterMetadata.Stat(ctx, name)
		if e == nil {
			trace.add(opStart, "writer", "stat", name, "", result.Errno, &meta)
		}
		if e = operation("writer stat "+name, result, e); e != nil {
			return e
		}
		regular = regular && !meta.IsDir
		expected[name], modes[name] = data, meta.Mode
	}
	if err = errors.Join(c.Checks.Length("baseline/write-complete", int64(fileCount)*int64(fileBytes), writtenBytes), c.Checks.Bool("baseline/writer-regular", true, regular)); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验原始文件与目录清单")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observeBatchNamespace(ctx, c, "baseline", expected, modes, window, start, &trace); err != nil {
		return err
	}
	ctx, phaseErr = begin("批量改名并删除剩余原文件")
	if phaseErr != nil {
		return phaseErr
	}
	renamed, removed := int64(0), int64(0)
	for i := 0; i < fileCount; i++ {
		if err = ctx.Err(); err != nil {
			return err
		}
		old := fmt.Sprintf("original-%02d", i)
		if i < renameCount {
			name := fmt.Sprintf("new-%02d", i)
			opStart := time.Since(trace.origin)
			result, e := c.WriterMetadata.Rename(ctx, old, name)
			if e == nil {
				trace.add(opStart, "writer", "rename", old, name, result.Errno, nil)
			}
			if e = operation("writer rename "+old, result, e); e != nil {
				return e
			}
			expected[name], modes[name] = expected[old], modes[old]
			renamed++
		} else {
			opStart := time.Since(trace.origin)
			result, e := c.Client.Remove(ctx, old)
			if e == nil {
				trace.add(opStart, "writer", "unlink", old, "", result.Errno, nil)
			}
			if e = operation("writer remove "+old, result, e); e != nil {
				return e
			}
			removed++
		}
		expected[old] = nil
	}
	start = time.Now()
	if err = errors.Join(c.Checks.Length("mutate/rename-complete", int64(renameCount), renamed), c.Checks.Length("mutate/unlink-complete", int64(fileCount-renameCount), removed)); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验改名后的目录和数据")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observeBatchNamespace(ctx, c, "mutate", expected, modes, c.renameWindow(window), start, &trace); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除剩余的新文件")
	if phaseErr != nil {
		return phaseErr
	}
	removed = 0
	for i := 0; i < renameCount; i++ {
		name := fmt.Sprintf("new-%02d", i)
		result, e := c.Client.Remove(ctx, name)
		if e = operation("writer cleanup "+name, result, e); e != nil {
			return e
		}
		expected[name] = nil
		removed++
	}
	start = time.Now()
	if err = c.Checks.Length("cleanup/unlink-complete", int64(renameCount), removed); err != nil {
		return err
	}
	ctx, phaseErr = begin("确认批量清理完成")
	if phaseErr != nil {
		return phaseErr
	}
	return observeBatchNamespace(ctx, c, "cleanup", expected, modes, window, start, &trace)
}

type batchRound struct {
	names, mismatches                  []string
	paths, sizes, modes, open, lengths bool
	expected, actual                   []byte
	metadataSize                       int64
}

func observeBatchNamespace(ctx context.Context, c *CaseContext, phase string, expected map[string][]byte, modes map[string]uint32, window time.Duration, start time.Time, trace *batchTrace) error {
	paths, wantNames := []string{}, []string{}
	for path, data := range expected {
		paths = append(paths, path)
		if data != nil {
			wantNames = append(wantNames, path)
		}
	}
	sort.Strings(paths)
	sort.Strings(wantNames)
	var round batchRound
	var elapsed time.Duration
	var progress visibilityProgress
	var boundaryErr error
	for attempt := 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, start, window); err != nil {
			return err
		}
		progress.begin(start)
		round = batchRound{paths: true, sizes: true, modes: true, open: true, lengths: true}
		for _, path := range paths {
			if err := ctx.Err(); err != nil {
				return err
			}
			opStart := time.Since(trace.origin)
			meta, result, err := c.ReaderMetadata.Stat(ctx, path)
			if err == nil {
				trace.add(opStart, "reader", "stat", path, "", result.Errno, &meta)
			}
			if err != nil {
				return fmt.Errorf("reader %s stat transport: %w", path, err)
			}
			if result.Errno != 0 && result.Errno != int(syscall.ENOENT) {
				return &TargetError{Op: "reader stat " + path, Errno: result.Errno}
			}
			data := expected[path]
			if data == nil {
				if result.Errno != int(syscall.ENOENT) {
					round.paths = false
					round.mismatches = append(round.mismatches, path+":still-present")
				}
				continue
			}
			if result.Errno != 0 {
				round.paths = false
				round.mismatches = append(round.mismatches, path+":missing")
			}
			if meta.Size != int64(len(data)) {
				round.sizes = false
				round.mismatches = append(round.mismatches, path+":size")
			}
			if result.Errno != 0 || meta.IsDir || meta.Mode != modes[path] {
				round.modes = false
				round.mismatches = append(round.mismatches, path+":mode-or-type")
			}
			actual, read, err := c.Reader.ReadFile(ctx, path)
			if err != nil {
				return fmt.Errorf("reader %s read transport: %w", path, err)
			}
			if read.Errno != 0 && read.Errno != int(syscall.ENOENT) {
				return &TargetError{Op: "reader read " + path, Errno: read.Errno}
			}
			if read.Errno != 0 {
				round.open = false
				actual = nil
				round.mismatches = append(round.mismatches, path+":open")
			}
			if len(actual) != len(data) {
				round.lengths = false
				round.mismatches = append(round.mismatches, path+":length")
			}
			if !bytes.Equal(actual, data) {
				round.mismatches = append(round.mismatches, path+":content")
			}
			if read.Errno == 0 && c.ConsistencyContract != "final-consistency" {
				validate := checkVisibleContent
				if phase == "baseline" {
					validate = checkVisibleWriteContent
				}
				if err = validate(actual, data); err != nil {
					if c.Observations != nil {
						digest := sha256.Sum256(actual)
						trace.record(c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: progress.roundStarted, Phase: phase, Attempt: attempt, Elapsed: time.Since(start), Length: len(actual), Digest: hex.EncodeToString(digest[:]), MetadataSize: meta.Size, PathMismatches: []string{path + ":content"}})
					}
					return errors.Join(fmt.Errorf("%s/%s: %w", phase, path, err), c.Checks.Content(phase+"/content", data, actual))
				}
			}
			round.expected = append(round.expected, data...)
			round.actual = append(round.actual, actual...)
			round.metadataSize += meta.Size
		}
		var result executor.OpResult
		var err error
		opStart := time.Since(trace.origin)
		round.names, result, err = c.ReaderMetadata.ReadDir(ctx)
		if err == nil {
			trace.add(opStart, "reader", "readdir", "", "", result.Errno, nil)
		}
		if err = operation("reader "+phase+" readdir", result, err); err != nil {
			return err
		}
		elapsed = time.Since(start)
		if c.Observations != nil {
			digest := sha256.Sum256(round.actual)
			trace.record(c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: progress.roundStarted, Phase: phase, Attempt: attempt, Elapsed: elapsed, Length: len(round.actual), Digest: hex.EncodeToString(digest[:]), Names: slices.Clone(round.names), MetadataSize: round.metadataSize, PathMismatches: slices.Clone(round.mismatches)})
		}
		done, e := progress.advance(len(round.mismatches) == 0 && slices.Equal(round.names, wantNames), elapsed, window, c.ConsistencyContract)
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
	errs := []error{boundaryErr, progress.checkConvergence(c, phase, window, elapsed), c.Checks.Bool(phase+"/directory", true, slices.Equal(round.names, wantNames)), c.Checks.Bool(phase+"/paths", true, round.paths)}
	if phase != "cleanup" {
		errs = append(errs, c.Checks.Bool(phase+"/sizes", true, round.sizes), c.Checks.Bool(phase+"/modes", true, round.modes), c.Checks.Bool(phase+"/open", true, round.open), c.Checks.Bool(phase+"/lengths", true, round.lengths), c.Checks.Content(phase+"/content", round.expected, round.actual))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("reader %s did not converge (path mismatches %v): %w", phase, round.mismatches, err)
	}
	return nil
}

// Operations are consumed once per observation. No diagnostic I/O is added.
type batchTrace struct {
	origin         time.Time
	enabled        bool
	count, omitted int
	ops            []report.NamespaceOperation
}

func (t *batchTrace) add(start time.Duration, role, op, path, target string, errno int, meta *executor.FileMetadata) {
	if !t.enabled {
		return
	}
	// Bound retained evidence even for 10,000 files or repeated convergence polls.
	if t.count >= 512 {
		t.omitted++
		return
	}
	t.count++
	v := report.NamespaceOperation{Start: start, End: time.Since(t.origin), Role: role, Op: op, Path: path, Target: target, Errno: errno}
	if meta != nil && errno == 0 {
		v.Inode = fmt.Sprint(meta.Inode)
		v.Nlink = meta.Nlink
	}
	t.ops = append(t.ops, v)
}

func (t *batchTrace) record(out *[]report.VisibilityObservation, o report.VisibilityObservation) {
	o.Namespace, o.NamespaceOmitted = t.ops, t.omitted
	*out = append(*out, o)
	t.ops, t.omitted = nil, 0
}
