package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"fmt"
	"strconv"
	"time"
)

// GenerationMatrix tests serial cache invalidation across repeated overwrite,
// shrink, extend, recreate and rename-replace transitions.
func GenerationMatrix(ctx context.Context, c *CaseContext) error {
	return generationMatrixPhases(ctx, c, directDataPhases(ctx))
}

func generationMatrixPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布初始版本并预热")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Clients["client3"] == nil || c.Checks == nil || c.RestartClient == nil {
		return fmt.Errorf("generation matrix requires writer, hot and cold readers and remount")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("generation matrix requires close-to-open contract")
	}
	syncWriter, ok := c.Client.(SyncClient)
	if !ok {
		return fmt.Errorf("writer lacks sync operations")
	}
	boundary, ok := c.Client.(BoundaryClient)
	if !ok {
		return fmt.Errorf("writer lacks boundary operations")
	}
	renamer, ok := c.Client.(RenameReplaceClient)
	if !ok {
		return fmt.Errorf("writer lacks rename replacement")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	count := 50
	if raw := c.paramString("iterations", ""); raw != "" {
		count, err = strconv.Atoi(raw)
		if err != nil || count < 5 || count > 100 {
			return fmt.Errorf("invalid iterations %q", raw)
		}
	}
	size, shrink := c.paramSize("version_size", 4<<20), c.paramSize("shrink_size", 1<<20)
	if shrink <= 0 || shrink >= size {
		return fmt.Errorf("invalid generation sizes")
	}
	name := c.paramString("filename", "payload")
	current, err := check.Payload(c.Seed, name, 0, 0, size)
	if err != nil {
		return err
	}
	if err = writeStageVersion(ctx, syncWriter, name, current); err != nil {
		return err
	}
	if err = c.Checks.Bool("initial-published", true, true); err != nil {
		return err
	}
	hot := c.Reader
	if err = verifyGeneration(ctx, c, hot, name, current, "g00", window, "hot-all-generations"); err != nil {
		return err
	}
	ctx, phaseErr = begin("逐代更新并从热读端校验")
	if phaseErr != nil {
		return phaseErr
	}
	var finalPublished time.Time
	for i := 1; i <= count; i++ {
		var r executor.OpResult
		var e error
		switch i % 5 {
		case 1: // Complete same-size overwrite.
			current, e = check.Payload(c.Seed, name, uint64(i), 0, size)
			if e == nil {
				e = writeStageVersion(ctx, syncWriter, name, current)
			}
		case 2: // Shrink an already published file.
			r, e = boundary.TruncateSync(ctx, name, int64(shrink))
			if e == nil {
				e = operation("generation shrink", r, e)
			}
			if e == nil {
				current = bytes.Clone(current[:shrink])
			}
		case 3: // Extend with a zero-filled tail.
			r, e = boundary.TruncateSync(ctx, name, int64(size))
			if e == nil {
				e = operation("generation extend", r, e)
			}
			if e == nil {
				next := make([]byte, size)
				copy(next, current)
				current = next
			}
		case 4: // Delete and recreate the same path.
			r, e = c.Client.Remove(ctx, name)
			if e == nil {
				e = operation("generation unlink", r, e)
			}
			if e == nil {
				current, e = check.Payload(c.Seed, name, uint64(i), 0, size)
			}
			if e == nil {
				e = writeStageVersion(ctx, syncWriter, name, current)
			}
		case 0: // Publish through rename replacement.
			tmp := name + "-next"
			current, e = check.Payload(c.Seed, name, uint64(i), 0, size)
			if e == nil {
				e = writeStageVersion(ctx, syncWriter, tmp, current)
			}
			if e == nil {
				r, e = renamer.RenameReplace(ctx, tmp, name)
				e = operation("generation rename replace", r, e)
			}
		}
		if e != nil {
			return fmt.Errorf("generation %d: %w", i, e)
		}
		finalPublished = time.Now()
		phase := fmt.Sprintf("g%02d", i)
		if err = verifyGeneration(ctx, c, hot, name, current, phase, window, "hot-all-generations", finalPublished); err != nil {
			return err
		}
	}
	if err = c.Checks.Bool("hot-all-generations", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("冷读端校验最终版本")
	if phaseErr != nil {
		return phaseErr
	}
	if err = verifyGeneration(ctx, c, c.Clients["client3"], name, current, "cold-final", window, "cold-final", finalPublished); err != nil {
		return err
	}
	if err = c.Checks.Bool("cold-final", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("重挂载后核对最终版本")
	if phaseErr != nil {
		return phaseErr
	}
	hot, err = c.RestartClient(ctx, "client2")
	if err != nil {
		return fmt.Errorf("normal hot-reader remount: %w", err)
	}
	if err = c.Checks.Bool("hot-remounted", true, true); err != nil {
		return err
	}
	if err = verifyGeneration(ctx, c, hot, name, current, "hot-after-remount", window, "hot-after-remount"); err != nil {
		return err
	}
	return c.Checks.Bool("hot-after-remount", true, true)
}

func verifyGeneration(ctx context.Context, c *CaseContext, client Client, name string, want []byte, phase string, window time.Duration, failKey string, published ...time.Time) error {
	digestReader, ok := client.(CTOReader)
	if !ok {
		return fmt.Errorf("%s lacks first-open digest", phase)
	}
	metadata, ok := client.(MetadataClient)
	if !ok {
		return fmt.Errorf("%s lacks metadata", phase)
	}
	boundary, ok := client.(BoundaryClient)
	if !ok {
		return fmt.Errorf("%s lacks EOF probe", phase)
	}
	started := time.Now()
	if len(published) > 0 {
		started = published[0]
	}
	if c.ConsistencyContract == "final-consistency" {
		if c.rule == FileHandle {
			window = 0
		}
		if err := waitFinalBoundary(ctx, started, window); err != nil {
			return err
		}
	}
	begin := time.Since(started)
	got, n, read, e := digestReader.DigestFirstOpen(ctx, name)
	if e != nil {
		return fmt.Errorf("%s first open: %w", phase, e)
	}
	meta, stat, e := metadata.Stat(ctx, name)
	if e != nil {
		return fmt.Errorf("%s stat: %w", phase, e)
	}
	eof, eofResult, e := boundary.ReadAt(ctx, name, int64(len(want)), 1)
	if e != nil {
		return fmt.Errorf("%s EOF: %w", phase, e)
	}
	wantHash := sha256.Sum256(want)
	elapsed := time.Since(started)
	valid := read.Errno == 0 && stat.Errno == 0 && eofResult.Errno == 0 && got == fmt.Sprintf("%x", wantHash) && n == int64(len(want)) && !meta.IsDir && meta.Size == int64(len(want)) && len(eof) == 0 && eofResult.Bytes == 0 && (c.ConsistencyContract == "final-consistency" || elapsed <= window)
	if c.Observations != nil {
		*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: phase, Attempt: 1, PhaseStartedUnixNano: started.UnixNano(), RoundStartedElapsed: begin, Elapsed: elapsed, Errno: read.Errno, Length: int(n), Digest: got, MetadataSize: meta.Size})
	}
	if !valid {
		return fmt.Errorf("%s first-open generation mismatch: %w", phase, c.Checks.Bool(failKey, true, false))
	}
	return nil
}
