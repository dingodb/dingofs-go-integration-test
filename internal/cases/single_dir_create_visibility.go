package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/report"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Publication is ordered. A slow block request cannot be hidden by
// parallelizing fsync/close/rename. Bound individual operations separately
// from the two complete passes, keeping the caller's earlier deadline.
const singleDirOperationTimeout = 5 * time.Minute

func singleDirBudget(count int) time.Duration {
	return max(singleDirOperationTimeout, time.Duration(count)*2*time.Second)
}

func singleDirName(index int) string { return fmt.Sprintf("visible_%05d.dat", index) }
func singleDirPayload(name string) []byte {
	return []byte("name=" + name + " single-dir-create-visibility\n")
}

type singleDirReadResult struct {
	scans, during int
	seen          map[string][]byte
	names         []string
	elapsed       time.Duration
	failure       string
	err           error
}

func SingleDirCreateVisibility(ctx context.Context, c *CaseContext) error {
	return singleDirCreateVisibility(ctx, c, c.paramInt("file_count", 1000))
}

func singleDirCreateVisibility(ctx context.Context, c *CaseContext, fileCount int) error {
	return phasesSingleDirCreateVisibility(ctx, c, fileCount, directMetadataPhase(ctx))
}

func phasesSingleDirCreateVisibility(ctx context.Context, c *CaseContext, fileCount int, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("并发发布文件与扫描目录")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.WriterSync == nil || c.WriterDirectory == nil || c.ReaderDirectory == nil || c.Checks == nil || fileCount < 2 || fileCount > 1000 {
		return fmt.Errorf("single-directory visibility requires two clients, directory and sync operations, and 2..1000 files")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	result, err := c.WriterDirectory.Mkdir(ctx, c.paramString("directory", "hotdir"))
	if err = operation("writer mkdir hotdir", result, err); err != nil {
		return err
	}
	if err = finalConsistencyBarrier(ctx, c, "directory-created"); err != nil {
		return err
	}
	workCtx, cancel := context.WithTimeout(ctx, singleDirBudget(fileCount))
	defer cancel()
	firstScan := make(chan struct{})
	firstPublishedSeen := make(chan struct{})
	writerFinished := make(chan struct{})
	var published int
	var writerErr error
	var writerCompletedAt time.Time
	go func() {
		defer func() { writerCompletedAt = time.Now(); close(writerFinished) }()
		select {
		case <-firstScan:
		case <-workCtx.Done():
			writerErr = workCtx.Err()
			return
		}
		for i := 0; i < fileCount; i++ {
			name := singleDirName(i)
			temporary, final := c.paramString("directory", "hotdir")+"/."+name+".tmp", c.paramString("directory", "hotdir")+"/"+name
			opCtx, endOp := context.WithTimeout(workCtx, singleDirOperationTimeout)
			written, e := c.WriterSync.WriteFileSyncOpen(opCtx, temporary, singleDirPayload(name))
			endOp()
			if e = operation("writer sync temp "+name, written, e); e != nil {
				writerErr = e
				return
			}
			opCtx, endOp = context.WithTimeout(workCtx, singleDirOperationTimeout)
			released, e := c.WriterSync.ReleaseFile(opCtx)
			endOp()
			if e = operation("writer release temp "+name, released, e); e != nil {
				writerErr = e
				return
			}
			opCtx, endOp = context.WithTimeout(workCtx, singleDirOperationTimeout)
			renamed, e := c.WriterMetadata.Rename(opCtx, temporary, final)
			endOp()
			if e = operation("writer publish "+name, renamed, e); e != nil {
				writerErr = e
				return
			}
			published++
			if i == 0 {
				select {
				case <-firstPublishedSeen:
				case <-workCtx.Done():
					writerErr = workCtx.Err()
					return
				}
			}
		}
	}()
	finalScan := func(during int) (context.Context, error) {
		if err := c.Checks.Length("writer-published-count", int64(fileCount), int64(published)); err != nil {
			return nil, err
		}
		if err := c.Checks.Bool("reader-scans-during-create", true, during > 0); err != nil {
			return nil, err
		}
		return begin("核验最终目录清单与完整内容")
	}
	read := scanSingleDirPhases(workCtx, c, fileCount, window, firstScan, firstPublishedSeen, writerFinished, &writerErr, &writerCompletedAt, finalScan)
	if read.err != nil {
		cancel()
	}
	<-writerFinished
	if read.err != nil {
		if read.failure == "client1" && writerErr != nil {
			return writerErr
		}
		if read.failure == "duplicate" {
			_ = c.Checks.Bool("reader-no-duplicate-entries", true, false)
		}
		if read.failure == "published" {
			_ = c.Checks.Bool("reader-published-readable", true, false)
		}
		return read.err
	}
	if writerErr != nil {
		return writerErr
	}
	if err = c.Checks.Bool("reader-no-duplicate-entries", true, true); err != nil {
		return err
	}
	if err = c.Checks.Bool("reader-published-readable", true, len(read.seen) == fileCount); err != nil {
		return err
	}
	if err = c.Checks.Length("final-file-count", int64(fileCount), int64(len(read.names))); err != nil {
		return err
	}
	if err = c.Checks.Duration("final-converged", window, read.elapsed); err != nil {
		return err
	}
	var expected, actual []byte
	for i := 0; i < fileCount; i++ {
		name := singleDirName(i)
		expected = append(expected, singleDirPayload(name)...)
		actual = append(actual, read.seen[name]...)
	}
	return c.Checks.Content("final-manifest-content", expected, actual)
}

func scanSingleDir(ctx context.Context, c *CaseContext, fileCount int, window time.Duration, firstScan, firstPublishedSeen chan struct{}, writerFinished <-chan struct{}, writerErr *error, writerCompletedAt *time.Time) singleDirReadResult {
	return scanSingleDirPhases(ctx, c, fileCount, window, firstScan, firstPublishedSeen, writerFinished, writerErr, writerCompletedAt, nil)
}

func scanSingleDirPhases(ctx context.Context, c *CaseContext, fileCount int, window time.Duration, firstScan, firstPublishedSeen chan struct{}, writerFinished <-chan struct{}, writerErr *error, writerCompletedAt *time.Time, finalScan func(int) (context.Context, error)) singleDirReadResult {
	r := singleDirReadResult{seen: make(map[string][]byte, fileCount)}
	expected := make(map[string]bool, fileCount)
	expectedTemp := make(map[string]bool, fileCount)
	for i := 0; i < fileCount; i++ {
		name := singleDirName(i)
		expected[name] = true
		expectedTemp["."+name+".tmp"] = true
	}
	started := time.Now()
	firstScanned, firstSeen := false, false
	var writerDoneAt time.Time
	var finalProgress visibilityProgress
	fail := func(kind, detail string, err error) singleDirReadResult {
		r.failure, r.err = kind, fmt.Errorf("single-directory scan %s: %w", detail, err)
		if c.Observations != nil {
			*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: "publish", Attempt: r.scans, Elapsed: time.Since(started), PathMismatches: []string{detail}})
		}
		return r
	}
scanLoop:
	for {
		if err := ctx.Err(); err != nil {
			return fail("timeout", "context", err)
		}
		select {
		case <-writerFinished:
			if writerDoneAt.IsZero() {
				writerDoneAt = *writerCompletedAt
				if finalScan != nil && *writerErr == nil {
					next, err := finalScan(r.during)
					if err != nil {
						return fail("final", "start final scan", err)
					}
					if deadline, ok := ctx.Deadline(); ok {
						var cancel context.CancelFunc
						next, cancel = context.WithDeadline(next, deadline)
						defer cancel()
					}
					ctx = next
				}
			}
			if *writerErr != nil {
				return fail("client1", "publish", *writerErr)
			}
		default:
		}
		if c.ConsistencyContract == "final-consistency" && !writerDoneAt.IsZero() {
			if err := waitFinalBoundary(ctx, writerDoneAt, window); err != nil {
				return fail("timeout", "context", err)
			}
		}
		finalProgress.begin(writerDoneAt)
		opCtx, endOp := context.WithTimeout(ctx, singleDirOperationTimeout)
		names, result, err := c.ReaderDirectory.ReadDirAt(opCtx, c.paramString("directory", "hotdir"))
		endOp()
		if err = operation("reader readdir hotdir", result, err); err != nil {
			return fail("readdir", c.paramString("directory", "hotdir"), err)
		}
		r.scans++
		if !firstScanned {
			close(firstScan)
			firstScanned = true
		}
		if writerDoneAt.IsZero() && r.scans > 1 {
			r.during++
		}
		if c.ConsistencyContract == "final-consistency" && writerDoneAt.IsZero() {
			// Publication can expose arbitrary intermediate listings and bytes.
			// Release the writer handshake; audit the full set after its close.
			if !firstSeen && r.scans > 1 {
				close(firstPublishedSeen)
				firstSeen = true
			}
			if err := pauseForVisibility(ctx, 10*time.Millisecond); err != nil {
				return fail("timeout", "context", err)
			}
			continue scanLoop
		}
		unique := make(map[string]bool, len(names))
		published := make([]string, 0, len(names))
		for _, name := range names {
			if unique[name] {
				return fail("duplicate", name, fmt.Errorf("duplicate readdir entry"))
			}
			unique[name] = true
			if strings.HasSuffix(name, ".dat") {
				if !expected[name] {
					return fail("published", name, fmt.Errorf("unexpected published name"))
				}
				published = append(published, name)
			} else if !expectedTemp[name] {
				return fail("published", name, fmt.Errorf("unexpected directory entry"))
			}
		}
		if writerDoneAt.IsZero() {
			select {
			case <-writerFinished:
				// The listing overlapped publication; take a fresh final snapshot.
				continue scanLoop
			default:
			}
		}
		if !writerDoneAt.IsZero() {
			// Observe namespace convergence before the full content audit. The
			// audit remains mandatory but has a separate (overall case) deadline.
			correct := len(names) == fileCount && len(published) == fileCount
			elapsed := time.Since(writerDoneAt)
			done, e := finalProgress.advance(correct, elapsed, window, c.ConsistencyContract)
			if e != nil {
				return fail("final", "manifest-regressed", e)
			}
			if done && (!correct || !finalProgress.matched) {
				_ = c.Checks.Duration("final-converged", window, elapsed)
				return fail("final", "manifest", fmt.Errorf("final set did not converge: entries=%d published=%d expected=%d", len(names), len(published), fileCount))
			}
			if !done {
				select {
				case <-ctx.Done():
					return fail("timeout", "context", ctx.Err())
				case <-time.After(10 * time.Millisecond):
				}
				continue
			}
			r.elapsed = finalProgress.elapsed(elapsed)
		}
		for _, name := range published {
			if err := ctx.Err(); err != nil {
				return fail("timeout", "context", err)
			}
			if writerDoneAt.IsZero() {
				select {
				case <-writerFinished:
					continue scanLoop
				default:
				}
			}
			if _, ok := r.seen[name]; ok && writerDoneAt.IsZero() {
				continue
			}
			path := c.paramString("directory", "hotdir") + "/" + name
			opCtx, endOp := context.WithTimeout(ctx, singleDirOperationTimeout)
			meta, statResult, e := c.ReaderMetadata.Stat(opCtx, path)
			endOp()
			if e = operation("reader stat "+name, statResult, e); e != nil {
				return fail("published", name+":stat", e)
			}
			want := singleDirPayload(name)
			if meta.IsDir || meta.Size != int64(len(want)) {
				return fail("published", name+":metadata", fmt.Errorf("size=%d type_dir=%t", meta.Size, meta.IsDir))
			}
			if err := ctx.Err(); err != nil {
				return fail("timeout", "context", err)
			}
			if writerDoneAt.IsZero() {
				select {
				case <-writerFinished:
					continue scanLoop
				default:
				}
			}
			opCtx, endOp = context.WithTimeout(ctx, singleDirOperationTimeout)
			actual, readResult, e := c.Reader.ReadFile(opCtx, path)
			endOp()
			if e = operation("reader read "+name, readResult, e); e != nil {
				return fail("published", name+":read", e)
			}
			if !bytes.Equal(actual, want) {
				return fail("published", name+":content", fmt.Errorf("payload mismatch"))
			}
			r.seen[name] = actual
			if !firstSeen {
				close(firstPublishedSeen)
				firstSeen = true
			}
		}
		if !writerDoneAt.IsZero() {
			if err := ctx.Err(); err != nil {
				return fail("timeout", "context", err)
			}
			slices.Sort(published)
			r.names = published
			if c.Observations != nil {
				*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: writerDoneAt.UnixNano(), RoundStartedElapsed: finalProgress.roundStarted, Phase: "final", Attempt: r.scans, Elapsed: time.Since(writerDoneAt), Length: len(r.seen), Names: slices.Clone(published)})
			}
			return r
		}
		select {
		case <-ctx.Done():
			return fail("timeout", "context", ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}
