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
	"strings"
	"syscall"
	"time"
)

type treeObject struct {
	meta executor.FileMetadata
	data []byte
}

func DirectoryTreeRenameVisibility(ctx context.Context, c *CaseContext) error {
	return phasesDirectoryTreeRenameVisibility(ctx, c, directMetadataPhase(ctx))
}

func phasesDirectoryTreeRenameVisibility(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建并写入源目录树")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.WriterDirectory == nil || c.ReaderDirectory == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, metadata, directory clients and checks required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	present := map[string]treeObject{}
	dirs := []string{c.paramString("source", "old-tree"), c.paramString("source", "old-tree") + "/left", c.paramString("source", "old-tree") + "/right"}
	for _, p := range dirs {
		result, e := c.WriterDirectory.Mkdir(ctx, p)
		if e = operation("writer mkdir "+p, result, e); e != nil {
			return e
		}
		m, result, e := c.WriterMetadata.Stat(ctx, p)
		if e = operation("writer stat "+p, result, e); e != nil {
			return e
		}
		if !m.IsDir {
			return fmt.Errorf("writer created non-directory %s", p)
		}
		present[p] = treeObject{meta: m}
	}
	files := []string{c.paramString("source", "old-tree") + "/root.bin", c.paramString("source", "old-tree") + "/left/data.bin", c.paramString("source", "old-tree") + "/right/data.bin"}
	sizes := metadataTreeSizes(c.paramString("file_sizes", "4KiB,8KiB,12KiB"))
	written := int64(0)
	var start time.Time
	for i, p := range files {
		data, e := check.Payload(c.Seed, p, 1, 0, sizes[i])
		if e != nil {
			return e
		}
		result, e := c.Client.WriteFile(ctx, p, data)
		start = time.Now()
		if e = operation("writer write "+p, result, e); e != nil {
			return e
		}
		written += result.Bytes
		m, result, e := c.WriterMetadata.Stat(ctx, p)
		if e = operation("writer stat "+p, result, e); e != nil {
			return e
		}
		if m.IsDir {
			return fmt.Errorf("writer created directory instead of file %s", p)
		}
		present[p] = treeObject{meta: m, data: data}
	}
	if err = errors.Join(c.Checks.Length("baseline/mkdir-complete", 3, int64(len(dirs))), c.Checks.Length("baseline/write-complete", int64(sizes[0]+sizes[1]+sizes[2]), written)); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验源目录树基线")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observeTree(ctx, c, "baseline", present, []string{c.paramString("destination", "new-tree")}, nil, nil, treeListings(c.paramString("source", "old-tree")), window, start); err != nil {
		return err
	}
	ctx, phaseErr = begin("改名整棵目录树")
	if phaseErr != nil {
		return phaseErr
	}
	result, err := c.WriterMetadata.Rename(ctx, c.paramString("source", "old-tree"), c.paramString("destination", "new-tree"))
	start = time.Now()
	if err = operation("writer rename tree", result, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("rename/complete", true, true); err != nil {
		return err
	}
	renamed := map[string]treeObject{}
	absent := []string{}
	for p, obj := range present {
		renamed[c.paramString("destination", "new-tree")+strings.TrimPrefix(p, c.paramString("source", "old-tree"))] = obj
		absent = append(absent, p)
	}
	sort.Strings(absent)
	ctx, phaseErr = begin("核验改名后的新旧目录树")
	if phaseErr != nil {
		return phaseErr
	}
	if err = observeTree(ctx, c, "rename", renamed, absent, files, dirs, treeListings(c.paramString("destination", "new-tree")), c.renameWindow(window), start); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除新树的文件和目录")
	if phaseErr != nil {
		return phaseErr
	}
	removed := int64(0)
	for _, old := range files {
		p := c.paramString("destination", "new-tree") + strings.TrimPrefix(old, c.paramString("source", "old-tree"))
		result, e := c.Client.Remove(ctx, p)
		if e = operation("writer remove "+p, result, e); e != nil {
			return e
		}
		removed++
	}
	removedDirs := int64(0)
	for _, p := range []string{c.paramString("destination", "new-tree") + "/left", c.paramString("destination", "new-tree") + "/right", c.paramString("destination", "new-tree")} {
		result, e := c.WriterDirectory.Rmdir(ctx, p)
		start = time.Now()
		if e = operation("writer rmdir "+p, result, e); e != nil {
			return e
		}
		removedDirs++
	}
	if err = errors.Join(c.Checks.Length("cleanup/unlink-complete", 3, removed), c.Checks.Length("cleanup/rmdir-complete", 3, removedDirs)); err != nil {
		return err
	}
	absentFiles := slices.Clone(files)
	for p, obj := range renamed {
		absent = append(absent, p)
		if !obj.meta.IsDir {
			absentFiles = append(absentFiles, p)
		}
	}
	sort.Strings(absent)
	sort.Strings(absentFiles)
	ctx, phaseErr = begin("确认两棵目录树均已清理")
	if phaseErr != nil {
		return phaseErr
	}
	return observeTree(ctx, c, "cleanup", nil, absent, absentFiles, nil, map[string][]string{"": {}}, window, start)
}

func treeListings(root string) map[string][]string {
	return map[string][]string{"": {root}, root: {"left", "right", "root.bin"}, root + "/left": {"data.bin"}, root + "/right": {"data.bin"}}
}

type treeRound struct {
	paths, types, modes, sizes, open, lengths, directories, absent, absentOpen, absentDirs bool
	expected, actual                                                                       []byte
	entries                                                                                map[string][]string
	mismatches                                                                             []string
}

func readerTreeOperation(op string, result executor.OpResult, err error) error {
	if err != nil {
		return fmt.Errorf("%s transport/safety: %w", op, err)
	}
	if result.Errno != 0 && result.Errno != int(syscall.ENOENT) {
		return &TargetError{Op: op, Errno: result.Errno}
	}
	return nil
}

func observeTree(ctx context.Context, c *CaseContext, phase string, present map[string]treeObject, absent, absentFiles, absentDirs []string, listings map[string][]string, window time.Duration, start time.Time) (returnErr error) {
	paths := []string{}
	for p := range present {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	directoryPaths := []string{}
	for p := range listings {
		directoryPaths = append(directoryPaths, p)
	}
	sort.Strings(directoryPaths)
	var round treeRound
	var elapsed time.Duration
	var roundStarted time.Duration
	var progress visibilityProgress
	var boundaryErr error
	var attempt int
	recorded := false
	record := func(errno int) {
		if c.Observations != nil {
			digest := sha256.Sum256(round.actual)
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: roundStarted, Phase: phase, Attempt: attempt, Elapsed: time.Since(start), Errno: errno, Length: len(round.actual), Digest: hex.EncodeToString(digest[:]), PathMismatches: slices.Clone(round.mismatches), DirectoryEntries: round.entries})
		}
		recorded = true
	}
	defer func() {
		if returnErr != nil && attempt > 0 && !recorded {
			round.mismatches = append(round.mismatches, "operation-error:"+returnErr.Error())
			errno := 0
			var target *TargetError
			if errors.As(returnErr, &target) {
				errno = target.Errno
			}
			record(errno)
		}
	}()
	for attempt = 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, start, window); err != nil {
			return err
		}
		progress.begin(start)
		roundStarted = time.Since(start)
		ctx := executor.WithOperationTrace(ctx, phase, attempt, start)
		recorded = false
		round = treeRound{paths: true, types: true, modes: true, sizes: true, open: true, lengths: true, directories: true, absent: true, absentOpen: true, absentDirs: true, entries: map[string][]string{}}
		for _, p := range paths {
			if e := ctx.Err(); e != nil {
				return e
			}
			obj := present[p]
			m, res, e := c.ReaderMetadata.Stat(ctx, p)
			if e = readerTreeOperation("reader stat "+p, res, e); e != nil {
				return e
			}
			if res.Errno != 0 {
				round.paths = false
				round.mismatches = append(round.mismatches, p+":missing")
			}
			if res.Errno != 0 || m.IsDir != obj.meta.IsDir {
				round.types = false
				round.mismatches = append(round.mismatches, p+":type")
			}
			if res.Errno != 0 || m.Mode != obj.meta.Mode {
				round.modes = false
				round.mismatches = append(round.mismatches, p+":mode")
			}
			if obj.meta.IsDir {
				continue
			}
			if m.Size != int64(len(obj.data)) {
				round.sizes = false
				round.mismatches = append(round.mismatches, p+":size")
			}
			b, res, e := c.Reader.ReadFile(ctx, p)
			if e = readerTreeOperation("reader read "+p, res, e); e != nil {
				return e
			}
			if res.Errno != 0 {
				round.open = false
				round.mismatches = append(round.mismatches, p+":open")
				b = nil
			}
			if len(b) != len(obj.data) {
				round.lengths = false
				round.mismatches = append(round.mismatches, p+":length")
			}
			if !bytes.Equal(b, obj.data) {
				round.mismatches = append(round.mismatches, p+":content")
			}
			if res.Errno == 0 && c.ConsistencyContract != "final-consistency" {
				validate := checkVisibleContent
				if phase == "baseline" {
					validate = checkVisibleWriteContent
				}
				if e = validate(b, obj.data); e != nil {
					return errors.Join(fmt.Errorf("%s/%s: %w", phase, p, e), c.Checks.Content(phase+"/content", obj.data, b))
				}
			}
			round.expected = append(round.expected, obj.data...)
			round.actual = append(round.actual, b...)
		}
		for _, p := range absent {
			if e := ctx.Err(); e != nil {
				return e
			}
			_, res, e := c.ReaderMetadata.Stat(ctx, p)
			if e = readerTreeOperation("reader absent stat "+p, res, e); e != nil {
				return e
			}
			if res.Errno != int(syscall.ENOENT) {
				round.absent = false
				round.mismatches = append(round.mismatches, p+":still-present")
			}
		}
		for _, p := range absentFiles {
			_, res, e := c.Reader.ReadFile(ctx, p)
			if e = readerTreeOperation("reader absent open "+p, res, e); e != nil {
				return e
			}
			if res.Errno != int(syscall.ENOENT) {
				round.absentOpen = false
				round.mismatches = append(round.mismatches, p+":still-readable")
			}
		}
		for _, p := range absentDirs {
			names, res, e := c.ReaderDirectory.ReadDirAt(ctx, p)
			if e = readerTreeOperation("reader absent readdir "+p, res, e); e != nil {
				return e
			}
			if res.Errno != int(syscall.ENOENT) {
				round.absentDirs = false
				round.entries[p] = append([]string{}, names...)
				round.mismatches = append(round.mismatches, p+":readdir-still-present")
			}
		}
		for _, p := range directoryPaths {
			var names []string
			var res executor.OpResult
			var e error
			if p == "" {
				names, res, e = c.ReaderMetadata.ReadDir(ctx)
			} else {
				names, res, e = c.ReaderDirectory.ReadDirAt(ctx, p)
			}
			if e = readerTreeOperation("reader readdir "+p, res, e); e != nil {
				return e
			}
			if res.Errno == int(syscall.ENOENT) {
				round.directories = false
				round.mismatches = append(round.mismatches, p+":readdir-ENOENT")
				continue
			}
			round.entries[p] = append([]string{}, names...)
			if !slices.Equal(names, listings[p]) {
				round.directories = false
				round.mismatches = append(round.mismatches, p+":directory-entries")
			}
		}
		elapsed = time.Since(start)
		record(0)
		done, e := progress.advance(len(round.mismatches) == 0, elapsed, window, c.ConsistencyContract)
		if done {
			boundaryErr = e
			break
		}
		if e != nil {
			return e
		}
		if e := pauseForVisibility(ctx, progress.remaining(elapsed, window)); e != nil {
			return e
		}
	}
	errs := []error{boundaryErr, progress.checkConvergence(c, phase, window, elapsed), c.Checks.Bool(phase+"/directories", true, round.directories)}
	if phase == "cleanup" {
		errs = append(errs, c.Checks.Bool("cleanup/paths", true, round.absent), c.Checks.Bool("cleanup/open", true, round.absentOpen))
	} else {
		errs = append(errs, c.Checks.Bool(phase+"/paths", true, round.paths), c.Checks.Bool(phase+"/types", true, round.types), c.Checks.Bool(phase+"/modes", true, round.modes), c.Checks.Bool(phase+"/sizes", true, round.sizes), c.Checks.Bool(phase+"/open", true, round.open), c.Checks.Bool(phase+"/lengths", true, round.lengths), c.Checks.Content(phase+"/content", round.expected, round.actual))
		if phase == "baseline" {
			errs = append(errs, c.Checks.Bool("baseline/new-absent", true, round.absent))
		} else {
			errs = append(errs, c.Checks.Bool("rename/old-absent", true, round.absent), c.Checks.Bool("rename/old-open", true, round.absentOpen), c.Checks.Bool("rename/old-directories", true, round.absentDirs))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("tree %s did not converge (path mismatches %v): %w", phase, round.mismatches, err)
	}
	return nil
}
