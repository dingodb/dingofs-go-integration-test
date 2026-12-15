package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

var sparseTail = []byte("DINGOFS-SPARSE-TAIL\n")

func SparseSeekWrite(ctx context.Context, c *CaseContext) error {
	if c == nil {
		return fmt.Errorf("case context required")
	}
	return sparseSeekWrite(ctx, c, int64(c.paramSize("hole_offset", 64<<20)))
}

func sparseSeekWrite(ctx context.Context, c *CaseContext, offset int64) error {
	return sparseSeekWritePhases(ctx, c, offset, directDataPhases(ctx))
}

func sparseSeekWritePhases(ctx context.Context, c *CaseContext, offset int64, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("定位写入稀疏文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c.Client == nil || c.Reader == nil || c.WriterBoundary == nil || c.ReaderBoundary == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("sparse writer, reader, positioned I/O, metadata and checks required")
	}
	if offset < 4096 || offset > 64<<20 {
		return fmt.Errorf("hole offset outside 4KiB..64MiB")
	}
	name := c.paramString("filename", "sparse")
	expectedHash := sparseExpectedDigest(offset, sparseTail)
	total := offset + int64(len(sparseTail))
	result, e := c.Client.WriteFile(ctx, name, nil)
	if e = operation("writer create empty", result, e); e != nil {
		return e
	}
	if e = c.Checks.Length("empty-created", 0, result.Bytes); e != nil {
		return e
	}
	result, e = c.WriterBoundary.WriteAtSync(ctx, name, offset, sparseTail)
	published := time.Now()
	if e = operation("writer sparse pwrite", result, e); e != nil {
		return e
	}
	if e = c.Checks.Length("tail-write", int64(len(sparseTail)), result.Bytes); e != nil {
		return e
	}
	ctx, phaseErr = begin("核验空洞尾部与摘要")
	if phaseErr != nil {
		return phaseErr
	}
	window, e := visibilityWindow(c.ConsistencyWindow)
	if e != nil {
		return e
	}
	var progress visibilityProgress
	var size, digestSize int64
	var digest string
	var elapsed time.Duration
	for {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, published, window); err != nil {
			return err
		}
		progress.begin(published)
		if e = ctx.Err(); e != nil {
			return e
		}
		var statResult, digestResult executor.OpResult
		var meta executor.FileMetadata
		meta, statResult, e = c.ReaderMetadata.Stat(ctx, name)
		if e = appendReadResult("reader sparse stat", statResult, e); e != nil {
			return e
		}
		digest, digestSize, digestResult, e = c.ReaderBoundary.DigestFile(ctx, name)
		if e = appendReadResult("reader sparse digest", digestResult, e); e != nil {
			return e
		}
		size = meta.Size
		target := size == total && digestSize == total && digest == expectedHash && !meta.IsDir
		empty := size == 0 && digestSize == 0 && digest == emptySHA256
		if !target && !empty && c.ConsistencyContract != "final-consistency" {
			return errors.Join(c.Checks.Length("reader-size", total, size), c.Checks.Digest("reader-digest", expectedHash, digest, total, digestSize))
		}
		elapsed = time.Since(published)
		if c.Observations != nil {
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: published.UnixNano(), RoundStartedElapsed: progress.roundStarted, Phase: "sparse", Attempt: len(*c.Observations) + 1, Elapsed: elapsed, Errno: digestResult.Errno, Length: int(digestSize), Digest: digest, MetadataSize: size})
		}
		done, advanceErr := progress.advance(target, elapsed, window, c.ConsistencyContract)
		if advanceErr != nil {
			return advanceErr
		}
		if done {
			break
		}
		if e = pauseForVisibility(ctx, progress.remaining(elapsed, window)); e != nil {
			return e
		}
	}
	if e = errors.Join(c.Checks.Length("reader-size", total, size), c.Checks.Digest("reader-digest", expectedHash, digest, total, digestSize), c.Checks.Duration("reader-converged", window, progress.elapsed(elapsed))); e != nil {
		return e
	}
	holeOK := true
	for _, at := range []int64{0, 4096, offset / 2, offset - 64} {
		if at < 0 || at >= offset {
			continue
		}
		length := 64
		if offset-at < int64(length) {
			length = int(offset - at)
		}
		data, r, readErr := c.ReaderBoundary.ReadAt(ctx, name, at, length)
		if readErr = operation("reader hole read", r, readErr); readErr != nil {
			return readErr
		}
		holeOK = holeOK && len(data) == length && bytes.Equal(data, make([]byte, length))
	}
	if e = c.Checks.Bool("hole-zero", true, holeOK); e != nil {
		return e
	}
	tail, r, e := c.ReaderBoundary.ReadAt(ctx, name, offset, len(sparseTail))
	if e = operation("reader tail read", r, e); e != nil {
		return e
	}
	if e = c.Checks.Content("tail-content", sparseTail, tail); e != nil {
		return e
	}
	eof, r, e := c.ReaderBoundary.ReadAt(ctx, name, total, 1)
	if e = operation("reader EOF", r, e); e != nil {
		return e
	}
	return c.Checks.Bool("eof", true, len(eof) == 0)
}

var emptySHA256 = func() string { sum := sha256.Sum256(nil); return hex.EncodeToString(sum[:]) }()

func sparseExpectedDigest(offset int64, tail []byte) string {
	h := sha256.New()
	zero := make([]byte, 64<<10)
	for remaining := offset; remaining > 0; {
		n := min(int64(len(zero)), remaining)
		_, _ = h.Write(zero[:n])
		remaining -= n
	}
	_, _ = h.Write(tail)
	return hex.EncodeToString(h.Sum(nil))
}
