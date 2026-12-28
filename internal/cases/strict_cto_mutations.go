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
	"time"
)

type ctoMutationPlan struct {
	versions  [3][]byte
	mutations [2]executor.FileMutation
}

func strictCTOPlan(seed uint64, kind string, contexts ...*CaseContext) (ctoMutationPlan, error) {
	var p ctoMutationPlan
	size := 1 << 20
	switch kind {
	case "shrink":
	case "extend":
		size = 256 << 10
	case "append":
		size = 64 << 10
	case "chunk":
		size = int(boundaryInitial)
	default:
		return p, fmt.Errorf("unknown CTO mutation %q", kind)
	}
	sizes := []int{size, 256 << 10, 64 << 10}
	switch kind {
	case "extend":
		sizes = []int{size, 1 << 20, 2 << 20}
	case "append":
		sizes = []int{size, size + 32<<10, size + 64<<10}
	case "chunk":
		sizes = []int{size, size, size}
	}
	if len(contexts) > 0 {
		sizes = dataSizeList(contexts[0].paramString("version_sizes", ""), sizes)
	}
	size = sizes[0]
	initial, e := check.Payload(seed, "cto-"+kind, 1, 0, size)
	if e != nil {
		return p, e
	}
	p.versions[0] = initial
	for i := 0; i < 2; i++ {
		previous := p.versions[i]
		m := executor.FileMutation{Sync: i == 1}
		var next []byte
		switch kind {
		case "shrink":
			m.Kind = "truncate"
			m.Size = int64(sizes[i+1])
			next = bytes.Clone(previous[:int(m.Size)])
		case "extend":
			m.Kind = "truncate"
			m.Size = int64(sizes[i+1])
			next = make([]byte, int(m.Size))
			copy(next, previous)
		case "append":
			m.Kind = "append"
			m.Data, e = check.Payload(seed, "cto-append-tail", uint64(i+2), 0, sizes[i+1]-sizes[i])
			if e != nil {
				return p, e
			}
			next = append(bytes.Clone(previous), m.Data...)
		case "chunk":
			m.Kind = "pwrite"
			m.Offset = boundary - 2048 + int64(i)*1024
			m.Data, e = check.Payload(seed, "cto-chunk-patch", uint64(i+2), 0, 4096)
			if e != nil {
				return p, e
			}
			next = bytes.Clone(previous)
			copy(next[int(m.Offset):], m.Data)
		}
		p.versions[i+1] = next
		p.mutations[i] = m
	}
	return p, nil
}

// publishCTOVersion publishes one generation and observes it at the original boundary.
func publishCTOVersion(ctx context.Context, c *CaseContext, plan ctoMutationPlan, i int) error {
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterMetadata == nil || c.ReaderMetadata == nil || c.WriterCTOMutation == nil || c.ReaderCTO == nil || c.ReaderBoundary == nil || c.Checks == nil {
		return fmt.Errorf("strict CTO mutation requires writer, reader, metadata, publication and boundary clients")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("strict CTO mutation requires close-to-open contract")
	}
	window, e := c.observationWindow("")
	if e != nil {
		return e
	}
	data := plan.versions[i]
	phase := fmt.Sprintf("v%d", i+1)
	hash := sha256.Sum256(data)
	digest := hex.EncodeToString(hash[:])
	size := int64(len(data))
	var result executor.OpResult
	if i == 0 {
		result, e = c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
	} else {
		result, e = c.WriterCTOMutation.PublishMutation(ctx, c.paramString("filename", "payload"), plan.mutations[i-1])
	}
	published := time.Now()
	if e = operation("writer publish "+phase, result, e); e != nil {
		return e
	}
	expectedBytes := size
	if i > 0 {
		expectedBytes = int64(len(plan.mutations[i-1].Data))
	}
	if e = c.Checks.Length("publish-bytes/"+phase, expectedBytes, result.Bytes); e != nil {
		return e
	}
	if c.SameMountCTO {
		// Delay the writer's lookup until the reader has opened and read the file.
		return observeFinalPublication(ctx, c, phase, digest, size, 0, published, window)
	}
	meta, e := c.ctoWriterStat(ctx, "writer-size/"+phase, size)
	if e != nil {
		return e
	}
	if err := c.waitForUpdate(ctx, phase, published); err != nil {
		return err
	}
	err := observeStrictCTO(ctx, c, phase, digest, size, meta.ModTimeUnixNano, published, window)
	if err != nil && i > 0 && c.CTOExpiryControls != nil {
		c.checkCTOExpiry(ctx, phase, published, meta.ModTimeUnixNano, plan.versions[i-1], data, &plan.mutations[i-1])
	}
	return err
}

func observeStrictCTO(ctx context.Context, c *CaseContext, phase, digest string, size, mtime int64, start time.Time, window time.Duration) error {
	if c.ConsistencyContract == "final-consistency" {
		return observeFinalPublication(ctx, c, phase, digest, size, mtime, start, window)
	}
	var progress visibilityProgress
	for attempt := 1; ; attempt++ {
		begin := time.Since(start)
		roundCtx := executor.WithOperationTrace(ctx, phase, attempt, start)
		// A full fresh-open digest reaches EOF before any reader Stat can refresh metadata.
		got, n, read, e := c.ReaderCTO.DigestFirstOpen(roundCtx, c.paramString("filename", "payload"))
		if e = appendReadResult("reader digest "+phase, read, e); e != nil {
			return e
		}

		// Reject an invalid first-open result before metadata or EOF probes can
		// refresh it or replace the target violation with a later safety error.
		if read.Errno != 0 || n != size || got != digest {
			elapsed := time.Since(start)
			if c.Observations != nil {
				*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: phase, Attempt: attempt, PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: begin, Elapsed: elapsed, Errno: read.Errno, Length: int(n), Digest: got, PathMismatches: []string{"first-open-digest"}})
			}
			if attempt == 1 {
				return errors.Join(c.Checks.Duration("first-open/"+phase, window, elapsed), c.Checks.Digest("content/"+phase, digest, got, size, n), c.Checks.Errno("read/"+phase, 0, read.Errno))
			}
			return errors.Join(&ConsistencyError{Reason: "fresh-open content regressed during stability observation"}, c.Checks.Bool("stable/"+phase, true, false))
		}
		meta, stat, e := c.ReaderMetadata.Stat(roundCtx, c.paramString("filename", "payload"))
		if e = appendReadResult("reader stat "+phase, stat, e); e != nil {
			return e
		}
		eof, eofResult, e := c.ReaderBoundary.ReadAt(roundCtx, c.paramString("filename", "payload"), size, 1)
		if e = appendReadResult("reader EOF "+phase, eofResult, e); e != nil {
			return e
		}
		elapsed := time.Since(start)
		correct := read.Errno == 0 && n == size && got == digest && stat.Errno == 0 && !meta.IsDir && meta.Size == size && (mtime < 0 || meta.ModTimeUnixNano == mtime) && eofResult.Errno == 0 && len(eof) == 0 && eofResult.Bytes == 0
		if c.Observations != nil {
			var mismatch []string
			if got != digest || n != size || read.Errno != 0 {
				mismatch = append(mismatch, "digest-or-length")
			}
			if stat.Errno != 0 || meta.IsDir || meta.Size != size || mtime >= 0 && meta.ModTimeUnixNano != mtime {
				mismatch = append(mismatch, "metadata")
			}
			if eofResult.Errno != 0 || len(eof) != 0 || eofResult.Bytes != 0 {
				mismatch = append(mismatch, "EOF")
			}
			*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: phase, Attempt: attempt, PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: begin, Elapsed: elapsed, Errno: read.Errno, Length: int(n), Digest: got, MetadataSize: meta.Size, PathMismatches: mismatch})
		}
		if attempt == 1 {
			if e = errors.Join(c.Checks.Duration("first-open/"+phase, window, elapsed), c.Checks.Digest("content/"+phase, digest, got, size, n), c.Checks.Bool("metadata/"+phase, true, stat.Errno == 0 && !meta.IsDir && meta.Size == size && (mtime < 0 || meta.ModTimeUnixNano == mtime)), c.Checks.Bool("eof/"+phase, true, eofResult.Errno == 0 && len(eof) == 0 && eofResult.Bytes == 0), c.Checks.Errno("read/"+phase, 0, read.Errno)); e != nil {
				return fmt.Errorf("first reader open %s: %w", phase, e)
			}
		}
		done, e := progress.advance(correct, elapsed, window, "close-to-open")
		if e != nil {
			return errors.Join(e, c.Checks.Bool("stable/"+phase, true, false))
		}
		if done {
			return c.Checks.Bool("stable/"+phase, true, correct)
		}
		if e = pauseForVisibility(ctx, progress.remaining(elapsed, window)); e != nil {
			return e
		}
	}
}
