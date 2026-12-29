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
	return runGenerations(ctx, c, begin, false)
}

func generationFirstPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return runGenerations(ctx, c, begin, true)
}

func runGenerations(ctx context.Context, c *CaseContext, begin workflowBegin, sample bool) error {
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
	var inode uint64
	if sample {
		if c.Observations == nil || c.ConsistencyContract != "final-consistency" {
			return fmt.Errorf("generation sampling requires observations and final consistency")
		}
		inode, err = publishedInode(ctx, c.Client, name)
		if err != nil {
			return err
		}
	}
	verify := func(ctx context.Context, client Client, phase, failKey string, published ...time.Time) error {
		return verifyGenerationInode(ctx, c, client, name, current, phase, window, failKey, inode, published...)
	}
	if err = verify(ctx, hot, "g00", "hot-all-generations"); err != nil {
		return err
	}
	ctx, phaseErr = begin("逐代更新并从热读端校验")
	if phaseErr != nil {
		return phaseErr
	}
	cycle := []string{"rewrite", "shrink", "extend", "recreate", "replace"}
	if sample {
		cycle = []string{"pwrite", "rewrite", "shrink", "recreate", "replace"}
	}
	var finalPublished time.Time
	for i := 1; i <= count; i++ {
		var r executor.OpResult
		var e error
		transition := cycle[(i-1)%len(cycle)]
		switch transition {
		case "pwrite":
			// The positioned-write helper accepts one 4 KiB patch. The
			// unchanged suffix remains part of both full-file checks.
			var patch []byte
			patch, e = check.Payload(c.Seed, name, uint64(i), 0, min(size, 4096))
			if e == nil {
				r, e = boundary.WriteAtSync(ctx, name, 0, patch)
				if e = operation("in-place pwrite", r, e); e == nil && r.Bytes != int64(len(patch)) {
					e = fmt.Errorf("short pwrite: %d", r.Bytes)
				}
				copy(current, patch)
			}
		case "rewrite": // Complete same-size overwrite.
			current, e = check.Payload(c.Seed, name, uint64(i), 0, size)
			if e == nil {
				e = writeStageVersion(ctx, syncWriter, name, current)
			}
		case "shrink": // Shrink an already published file.
			r, e = boundary.TruncateSync(ctx, name, int64(shrink))
			if e == nil {
				e = operation("generation shrink", r, e)
			}
			if e == nil {
				current = bytes.Clone(current[:shrink])
			}
		case "extend": // Extend with a zero-filled tail.
			r, e = boundary.TruncateSync(ctx, name, int64(size))
			if e == nil {
				e = operation("generation extend", r, e)
			}
			if e == nil {
				next := make([]byte, size)
				copy(next, current)
				current = next
			}
		case "recreate": // Delete and recreate the same path.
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
		case "replace": // Publish through rename replacement.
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
		if sample {
			next, e := sampleGeneration(ctx, c, hot, name, current, phase, finalPublished, window)
			if e != nil {
				return e
			}
			replace := transition == "recreate" || transition == "replace"
			if (next != inode) != replace {
				return fmt.Errorf("%s writer inode %d -> %d, replacement=%v: %w", phase, inode, next, replace, c.Checks.Bool("hot-all-generations", true, false))
			}
			inode = next
		}
		if err = verify(ctx, hot, phase, "hot-all-generations", finalPublished); err != nil {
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
	if err = verify(ctx, c.Clients["client3"], "cold-final", "cold-final", finalPublished); err != nil {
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
	if err = verify(ctx, hot, "hot-after-remount", "hot-after-remount"); err != nil {
		return err
	}
	return c.Checks.Bool("hot-after-remount", true, true)
}

func verifyGeneration(ctx context.Context, c *CaseContext, client Client, name string, want []byte, phase string, window time.Duration, failKey string, published ...time.Time) error {
	return verifyGenerationInode(ctx, c, client, name, want, phase, window, failKey, 0, published...)
}

func publishedInode(ctx context.Context, client Client, name string) (uint64, error) {
	m, ok := client.(MetadataClient)
	if !ok {
		return 0, fmt.Errorf("missing metadata client")
	}
	meta, r, e := m.Stat(ctx, name)
	if e = operation("stat "+name, r, e); e != nil {
		return 0, e
	}
	if meta.Inode == 0 || meta.IsDir || meta.IsSymlink {
		return 0, fmt.Errorf("%s missing regular file identity", name)
	}
	return meta.Inode, nil
}

// Do not stat or poll the reader before the single diagnostic open. The
// boundary is anchored at publication even if the first read is slow.
func sampleGeneration(ctx context.Context, c *CaseContext, hot Client, name string, want []byte, phase string, started time.Time, window time.Duration) (uint64, error) {
	reader, ok := hot.(CTOReader)
	if !ok {
		return 0, fmt.Errorf("missing hot digest reader")
	}
	begin := time.Since(started)
	got, n, r, e := reader.DigestFirstOpen(ctx, name)
	elapsed := time.Since(started)
	if e != nil {
		return 0, fmt.Errorf("%s immediate open: %w", phase, e)
	}
	o := report.VisibilityObservation{
		Phase: phase + "-first", Attempt: 1, ActorID: "client2",
		PhaseStartedUnixNano: started.UnixNano(), RoundStartedElapsed: begin, Elapsed: elapsed,
		Errno: r.Errno, Length: int(n), Digest: got,
		ExpectedDigest: fmt.Sprintf("%x", sha256.Sum256(want)), ExpectedLength: len(want),
	}
	if r.Errno != 0 || n != int64(len(want)) || got != o.ExpectedDigest {
		o.PathMismatches = []string{name}
	}
	*c.Observations = append(*c.Observations, o)
	if begin >= window {
		return 0, &InconclusiveError{Reason: phase + " first open missed visibility window"}
	}
	return publishedInode(ctx, c.Client, name)
}

func verifyGenerationInode(ctx context.Context, c *CaseContext, client Client, name string, want []byte, phase string, window time.Duration, failKey string, inode uint64, published ...time.Time) error {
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
	valid := (inode == 0 || meta.Inode == inode && !meta.IsSymlink) && read.Errno == 0 && stat.Errno == 0 && eofResult.Errno == 0 && got == fmt.Sprintf("%x", wantHash) && n == int64(len(want)) && !meta.IsDir && meta.Size == int64(len(want)) && len(eof) == 0 && eofResult.Bytes == 0 && (c.ConsistencyContract == "final-consistency" || elapsed <= window)
	if c.Observations != nil {
		*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: phase, Attempt: 1, PhaseStartedUnixNano: started.UnixNano(), RoundStartedElapsed: begin, Elapsed: elapsed, Errno: read.Errno, Length: int(n), Digest: got, MetadataSize: meta.Size, ObservedInode: meta.Inode, ExpectedInode: inode})
	}
	if !valid {
		return fmt.Errorf("%s first-open generation mismatch: %w", phase, c.Checks.Bool(failKey, true, false))
	}
	return nil
}
