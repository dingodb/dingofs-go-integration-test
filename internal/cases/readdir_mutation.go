package cases

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"dingofs-test/internal/report"
)

// Each actor issues synchronous calls. Retain the first pair whose
// measured controller intervals intersect, not an unbounded scan trace.
type scanOverlap struct {
	mu      sync.Mutex
	start   time.Time
	last    [2]report.VisibilityObservation
	matched bool
}

func (o *scanOverlap) record(actor int, op string, attempt int, from, to time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.matched || !to.After(from) {
		return
	}
	current := report.VisibilityObservation{ActorID: []string{"client1", "client2"}[actor], Phase: "directory/" + op, Attempt: attempt, PhaseStartedUnixNano: o.start.UnixNano(), RoundStartedElapsed: from.Sub(o.start), Elapsed: to.Sub(o.start)}
	o.last[actor] = current
	other := o.last[1-actor]
	o.matched = other.Attempt > 0 && current.RoundStartedElapsed < other.Elapsed && other.RoundStartedElapsed < current.Elapsed
}

func (o *scanOverlap) check(c *CaseContext) error {
	if c.Observations != nil {
		for _, v := range o.last {
			if v.Attempt != 0 {
				*c.Observations = append(*c.Observations, v)
			}
		}
	}
	return requireOverlap(c, "concurrent-scan", o.matched)
}

// ReaddirMutation observes paged scans while a second client changes names.
func ReaddirMutation(ctx context.Context, c *CaseContext) error {
	return phasesReaddirMutation(ctx, c, directMetadataPhase(ctx))
}

func phasesReaddirMutation(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建目录变更基线")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterDirectory == nil || c.ReaderDirectory == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("two clients, directories, metadata and checks required")
	}
	pagesClient, ok := c.ReaderDirectory.(pagedDirectory)
	if !ok {
		return fmt.Errorf("reader does not support paged readdir")
	}
	const initial, mutations, pageSize = 500, 200, 128
	dir := c.paramString("directory", "changing")
	r, e := c.WriterDirectory.Mkdir(ctx, dir)
	if e = operation("writer mkdir", r, e); e != nil {
		return e
	}
	expected := make(map[string]byte, initial)
	for i := 0; i < initial; i++ {
		name := fmt.Sprintf("f%04d", i)
		content := byte(i%251 + 1)
		r, e = c.Client.WriteFile(ctx, dir+"/"+name, []byte{content})
		if e = operation("seed file", r, e); e != nil {
			return e
		}
		expected[name] = content
	}
	if e = c.Checks.Length("seed-count", initial, int64(len(expected))); e != nil {
		return e
	}
	ctx, phaseErr = begin("并发变更和分页扫描")
	if phaseErr != nil {
		return phaseErr
	}
	if e = finalConsistencyBarrier(ctx, c, "seed-published"); e != nil {
		return e
	}
	overlap := scanOverlap{start: time.Now()}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	var scans int
	var scanErr error
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			case <-ctx.Done():
				scanErr = ctx.Err()
				return
			default:
			}
			scanStart := time.Now()
			pages, result, err := pagesClient.ReadDirPagesAt(ctx, dir, pageSize)
			overlap.record(1, "scan", scans+1, scanStart, time.Now())
			if err = operation("concurrent paged readdir", result, err); err != nil {
				scanErr = err
				return
			}
			seen := make(map[string]bool)
			for _, page := range pages {
				if (len(page) == 0 || len(page) > pageSize) && c.ConsistencyContract != "final-consistency" {
					scanErr = fmt.Errorf("invalid concurrent page size %d", len(page))
					return
				}
				for _, name := range page {
					if seen[name] && c.ConsistencyContract != "final-consistency" {
						scanErr = fmt.Errorf("duplicate concurrent entry %s", name)
						return
					}
					seen[name] = true
				}
			}
			scans++
		}
	}()
	for i := 0; i < mutations; i++ {
		old := fmt.Sprintf("f%04d", i)
		renamed := fmt.Sprintf("r%04d", i)
		requestStart := time.Now()
		r, e = c.WriterMetadata.Rename(ctx, dir+"/"+old, dir+"/"+renamed)
		overlap.record(0, "rename", i+1, requestStart, time.Now())
		if e = operation("rename during scan", r, e); e != nil {
			break
		}
		expected[renamed] = expected[old]
		delete(expected, old)
		removed := fmt.Sprintf("f%04d", i+mutations)
		requestStart = time.Now()
		r, e = c.Client.Remove(ctx, dir+"/"+removed)
		overlap.record(0, "unlink", i+1, requestStart, time.Now())
		if e = operation("unlink during scan", r, e); e != nil {
			break
		}
		delete(expected, removed)
		created := fmt.Sprintf("c%04d", i)
		content := byte(i%239 + 1)
		requestStart = time.Now()
		r, e = c.Client.WriteFile(ctx, dir+"/"+created, []byte{content})
		overlap.record(0, "create", i+1, requestStart, time.Now())
		if e = operation("create during scan", r, e); e != nil {
			break
		}
		expected[created] = content
	}
	mutationDone := time.Now()
	close(stop)
	wg.Wait()
	if e != nil {
		return e
	}
	if scanErr != nil {
		return scanErr
	}
	if e = overlap.check(c); e != nil {
		return e
	}
	ctx, phaseErr = begin("核验最终目录与文件内容")
	if phaseErr != nil {
		return phaseErr
	}
	window, e := visibilityWindow(c.ConsistencyWindow)
	if e != nil {
		return e
	}
	started := mutationDone
	if c.ConsistencyContract == "final-consistency" {
		if err := waitFinalBoundary(ctx, started, window); err != nil {
			return err
		}
	}
	expectedSet := make(map[string]bool, len(expected))
	for name := range expected {
		expectedSet[name] = true
	}
	for {
		pages, result, err := pagesClient.ReadDirPagesAt(ctx, dir, pageSize)
		if err = operation("final paged readdir", result, err); err != nil {
			return err
		}
		valid, exact := mutationPageStatus(pages, expectedSet, pageSize)
		if !valid {
			return c.Checks.Bool("final-pages-valid", true, false)
		}
		if exact {
			break
		}
		if time.Since(started) >= window {
			return c.Checks.Bool("final-manifest", true, false)
		}
		if err = pauseForVisibility(ctx, window-time.Since(started)); err != nil {
			return err
		}
	}
	if e = errors.Join(c.Checks.Bool("final-pages-valid", true, true), c.Checks.Bool("final-manifest", true, true)); e != nil {
		return e
	}
	for name, want := range expected {
		meta, result, err := c.ReaderMetadata.Stat(ctx, dir+"/"+name)
		if err = operation("final stat", result, err); err != nil {
			return err
		}
		if meta.IsDir || meta.Size != 1 {
			return c.Checks.Bool("final-file-content", true, false)
		}
		got, result, err := c.Reader.ReadFile(ctx, dir+"/"+name)
		if err = operation("final read", result, err); err != nil {
			return err
		}
		if len(got) != 1 || got[0] != want {
			return c.Checks.Bool("final-file-content", true, false)
		}
	}
	return c.Checks.Bool("final-file-content", true, true)
}

func mutationPageStatus(pages [][]string, expected map[string]bool, pageSize int) (bool, bool) {
	seen := make(map[string]bool)
	for _, page := range pages {
		if len(page) == 0 || len(page) > pageSize {
			return false, false
		}
		for _, name := range page {
			if seen[name] {
				return false, false
			}
			seen[name] = true
		}
	}
	if len(seen) != len(expected) {
		return true, false
	}
	for name := range seen {
		if !expected[name] {
			return true, false
		}
	}
	return true, true
}
