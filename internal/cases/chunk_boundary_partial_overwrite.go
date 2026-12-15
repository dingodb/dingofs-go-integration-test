package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/report"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

const boundary = int64(64 << 20)
const boundaryInitial = boundary + 64<<10

type boundaryPlan struct {
	name         string
	base, patch  byte
	offset, size int64
	overwrite    bool
	patchSize    int
}

func boundaryPlans(contexts ...*CaseContext) []boundaryPlan {
	plans := []boundaryPlan{
		{"overwrite-minus-1", 'A', 'B', boundary - 1, boundaryInitial, true, 4096},
		{"overwrite-exact", 'A', 'C', boundary, boundaryInitial, true, 4096},
		{"overwrite-plus-1", 'A', 'D', boundary + 1, boundaryInitial, true, 4096},
		{"truncate-minus-1", 'Q', 0, 0, boundary - 1, false, 0},
		{"truncate-exact", 'R', 0, 0, boundary, false, 0},
		{"truncate-plus-1", 'S', 0, 0, boundary + 1, false, 0},
	}
	if len(contexts) > 0 {
		c := contexts[0]
		offsets := dataSizeList(c.paramString("overwrite_offsets", ""), []int{int(boundary) - 1, int(boundary), int(boundary) + 1})
		sizes := dataSizeList(c.paramString("truncate_sizes", ""), []int{int(boundary) - 1, int(boundary), int(boundary) + 1})
		for i := 0; i < 3; i++ {
			plans[i].offset = int64(offsets[i])
			plans[i].size = int64(c.paramSize("initial_size", int(boundaryInitial)))
			plans[i].patchSize = c.paramSize("overwrite_size", 4096)
			plans[i+3].size = int64(sizes[i])
		}
	}
	return plans
}

var boundaryClaims sync.Map

func (p boundaryPlan) expected() ExpectedFile {
	if cached, ok := boundaryClaims.Load(p); ok {
		return cached.(ExpectedFile)
	}
	claim := p.computeExpected()
	actual, _ := boundaryClaims.LoadOrStore(p, claim)
	return actual.(ExpectedFile)
}

func (p boundaryPlan) computeExpected() ExpectedFile {
	h := sha256.New()
	const block = 64 << 10
	buf := bytes.Repeat([]byte{p.base}, block)
	for at := int64(0); at < p.size; at += block {
		n := int64(block)
		if at+n > p.size {
			n = p.size - at
		}
		if p.overwrite {
			for i := int64(0); i < n; i++ {
				if at+i >= p.offset && at+i < p.offset+int64(p.patchSize) {
					buf[i] = p.patch
				}
			}
		}
		_, _ = h.Write(buf[:n])
		if p.overwrite {
			for i := range buf {
				buf[i] = p.base
			}
		}
	}
	return ExpectedFile{Name: p.name, Size: p.size, SHA256: hex.EncodeToString(h.Sum(nil))}
}

func boundaryGuard(ctx context.Context, reader BoundaryClient, p boundaryPlan) (bool, error) {
	read := func(offset int64, size int, want []byte) (bool, error) {
		got, result, err := reader.ReadAt(ctx, p.name, offset, size)
		if err = operation("boundary read_at", result, err); err != nil {
			return false, err
		}
		return bytes.Equal(got, want), nil
	}
	if !p.overwrite {
		last, err := read(p.size-1, 1, []byte{p.base})
		if err != nil {
			return false, err
		}
		eof, err := read(p.size, 1, nil)
		return last && eof, err
	}
	left, err := read(p.offset-1, 1, []byte{p.base})
	if err != nil {
		return false, err
	}
	middle, err := read(p.offset, p.patchSize, bytes.Repeat([]byte{p.patch}, p.patchSize))
	if err != nil {
		return false, err
	}
	right, err := read(p.offset+int64(p.patchSize), 1, []byte{p.base})
	return left && middle && right, err
}

func verifyBoundaryPhase(ctx context.Context, c *CaseContext, reader Client, phase string, published time.Time, window time.Duration, plans []boundaryPlan) error {
	return verifyBoundaryGroups(ctx, c, reader, phase, published, window, plans, directDataPhases(ctx), "")
}
func verifyBoundaryGroups(ctx context.Context, c *CaseContext, reader Client, phase string, published time.Time, window time.Duration, plans []boundaryPlan, begin workflowBegin, truncateOperation string) error {
	metadata, ok := reader.(MetadataClient)
	if !ok {
		return fmt.Errorf("boundary reader lacks metadata")
	}
	boundaryReader, ok := reader.(BoundaryClient)
	if !ok {
		return fmt.Errorf("boundary reader lacks positioned read")
	}
	if c.ConsistencyContract == "final-consistency" {
		if err := waitFinalBoundary(ctx, published, window); err != nil {
			return err
		}
	}
	deadline := published.Add(window)
	for c.ConsistencyContract != "final-consistency" {
		visible := true
		for _, p := range plans {
			m, result, err := metadata.Stat(ctx, p.name)
			if err = appendReadResult("boundary metadata stat", result, err); err != nil {
				return err
			}
			if result.Errno != 0 || m.Size != p.size {
				visible = false
				break
			}
		}
		if visible {
			break
		}
		if time.Now().After(deadline) {
			return &ConsistencyError{Reason: fmt.Sprintf("%s metadata size did not converge within %s", phase, window)}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	finalRoundStarted := time.Since(published)
	for i, p := range plans {
		if i > 0 && plans[i-1].overwrite && !p.overwrite {
			var err error
			ctx, err = begin(truncateOperation)
			if err != nil {
				return err
			}
		}
		claim := p.expected()
		m, result, err := metadata.Stat(ctx, p.name)
		if err = operation("boundary stat", result, err); err != nil {
			return err
		}
		if err = c.Checks.Length(phase+"-"+p.name+"-size", claim.Size, m.Size); err != nil {
			return err
		}
		hash, n, result, err := boundaryReader.DigestFile(ctx, p.name)
		if err = operation("boundary digest", result, err); err != nil {
			return err
		}
		if c.Observations != nil {
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: published.UnixNano(), RoundStartedElapsed: finalRoundStarted, Phase: phase + "-final/" + p.name, Attempt: 1, Elapsed: time.Since(published), Errno: result.Errno, Length: int(n), Digest: hash, MetadataSize: m.Size})
		}
		if err = c.Checks.Digest(phase+"-"+p.name+"-digest", claim.SHA256, hash, claim.Size, n); err != nil {
			return err
		}
		guard, err := boundaryGuard(ctx, boundaryReader, p)
		if err != nil {
			return err
		}
		if err = c.Checks.Bool(phase+"-"+p.name+"-guard", true, guard); err != nil {
			return err
		}
	}
	elapsed := time.Since(published)
	if c.ConsistencyContract == "final-consistency" {
		return c.Checks.Duration(phase+"-converged", window, window)
	}
	if err := c.Checks.Duration(phase+"-converged", window, elapsed); err != nil {
		return err
	}
	var progress visibilityProgress
	_, _ = progress.advance(true, elapsed, window, "bounded-convergence")
	for attempt := 1; ; attempt++ {
		if err := pauseForVisibility(ctx, progress.remaining(elapsed, window)); err != nil {
			return err
		}
		correct := true
		for _, p := range plans {
			claim := p.expected()
			meta, stat, err := metadata.Stat(ctx, p.name)
			if err = appendReadResult("boundary stability stat", stat, err); err != nil {
				return err
			}
			hash, n, result, err := boundaryReader.DigestFile(ctx, p.name)
			if err = appendReadResult("boundary stability digest", result, err); err != nil {
				return err
			}
			matches := stat.Errno == 0 && !meta.IsDir && meta.Size == claim.Size && result.Errno == 0 && n == claim.Size && hash == claim.SHA256
			if matches {
				guard, err := boundaryGuard(ctx, boundaryReader, p)
				if err != nil {
					return err
				}
				matches = guard
			}
			correct = correct && matches
			if c.Observations != nil {
				*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: phase + "-stability/" + p.name, Attempt: attempt, Elapsed: time.Since(published), Errno: result.Errno, Length: int(n), Digest: hash, MetadataSize: meta.Size})
			}
		}
		elapsed = time.Since(published)
		done, err := progress.advance(correct, elapsed, window, "bounded-convergence")
		if err != nil || done {
			return err
		}
	}
}

func ChunkBoundaryPartialOverwrite(ctx context.Context, c *CaseContext) error {
	return chunkBoundaryPartialOverwritePhases(ctx, c, directDataPhases(ctx))
}

func chunkBoundaryPartialOverwritePhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("写入边界文件并修改")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterSync == nil || c.WriterBoundary == nil || c.RemountFiles == nil || c.Checks == nil {
		return fmt.Errorf("managed boundary case dependencies required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	plans := boundaryPlans(c)
	claims := make([]ExpectedFile, 0, len(plans))
	for _, p := range plans {
		data := bytes.Repeat([]byte{p.base}, c.paramSize("initial_size", int(boundaryInitial)))
		result, e := c.WriterSync.WriteFileSyncOpen(ctx, p.name, data)
		if e = operation("boundary initial write", result, e); e != nil {
			return e
		}
		released, e := c.WriterSync.ReleaseFile(ctx)
		if e = operation("boundary initial release", released, e); e != nil {
			return e
		}
		if p.overwrite {
			result, e = c.WriterBoundary.WriteAtSync(ctx, p.name, p.offset, bytes.Repeat([]byte{p.patch}, p.patchSize))
			if e = operation("boundary pwrite", result, e); e != nil {
				return e
			}
			if result.Bytes != int64(p.patchSize) {
				return fmt.Errorf("short boundary pwrite: %d", result.Bytes)
			}
		} else {
			result, e = c.WriterBoundary.TruncateSync(ctx, p.name, p.size)
			if e = operation("boundary truncate", result, e); e != nil {
				return e
			}
		}
		claims = append(claims, p.expected())
	}
	if err = c.Checks.Bool("writer-published", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("原挂载核验覆盖文件")
	if phaseErr != nil {
		return phaseErr
	}
	if err = verifyBoundaryGroups(ctx, c, c.Reader, "baseline", time.Now(), window, plans, begin, "原挂载核验截断文件"); err != nil {
		return err
	}
	ctx, phaseErr = begin("重新挂载客户端")
	if phaseErr != nil {
		return phaseErr
	}
	reader, changed, err := c.RemountFiles(ctx, claims)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("client-restarted", true, changed); err != nil {
		return err
	}
	if reader == nil {
		return errors.New("remount omitted reader")
	}
	ctx, phaseErr = begin("新挂载核验覆盖文件")
	if phaseErr != nil {
		return phaseErr
	}
	return verifyBoundaryGroups(ctx, c, reader, "remount", time.Now(), window, plans, begin, "新挂载核验截断文件")
}
