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
	"syscall"
	"time"
)

const appendPath = "payload"

// AppendVisibility polls for the initial baseline, then checks later publications at their configured boundary.
func AppendVisibility(ctx context.Context, c *CaseContext) error {
	if c == nil || c.Client == nil || c.Reader == nil || c.ReaderMetadata == nil || c.WriterAppend == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, metadata, append client and checks required")
	}
	for _, phase := range []string{"baseline", "append", "cleanup"} {
		if err := appendVisibilityPhase(ctx, c, phase); err != nil {
			return err
		}
	}
	return nil
}

func appendVisibilityPhase(ctx context.Context, c *CaseContext, phase string) error {
	if c == nil || c.Client == nil || c.Reader == nil || c.ReaderMetadata == nil || c.WriterAppend == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, metadata, append client and checks required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	prefix, err := check.Payload(c.Seed, c.paramString("filename", appendPath), 1, 0, c.paramSize("initial_size", 65536))
	if err != nil {
		return err
	}
	tail, err := check.Payload(c.Seed, c.paramString("filename", appendPath), 2, 0, c.paramSize("append_size", 98304))
	if err != nil {
		return err
	}
	whole := append(append([]byte(nil), prefix...), tail...)
	var result executor.OpResult
	var start time.Time
	switch phase {
	case "baseline":
		result, err = c.Client.WriteFile(ctx, c.paramString("filename", appendPath), prefix)
		start := time.Now()
		if err = operation("writer baseline write", result, err); err != nil {
			return err
		}
		if err = c.Checks.Length("baseline/write-complete", int64(len(prefix)), result.Bytes); err != nil {
			return err
		}
		baseline := *c
		baseline.ConsistencyContract = baselineObservation(c.ConsistencyContract)
		return observeAppend(ctx, &baseline, "baseline", prefix, nil, nil, window, start)
	case "append":
		result, err = c.WriterAppend.AppendFile(ctx, c.paramString("filename", appendPath), tail)
		start = time.Now()
		if err = operation("writer append", result, err); err != nil {
			return err
		}
		if err = c.Checks.Length("append/write-complete", int64(len(tail)), result.Bytes); err != nil {
			return err
		}
		return observeAppend(ctx, c, "append", whole, prefix, tail, window, start)
	case "cleanup":
		result, err = c.Client.Remove(ctx, c.paramString("filename", appendPath))
		start = time.Now()
		if err = operation("writer remove", result, err); err != nil {
			return err
		}
		if err = c.Checks.Errno("cleanup/remove-complete", 0, result.Errno); err != nil {
			return err
		}
		return observeAppend(ctx, c, "cleanup", nil, nil, nil, window, start, whole)
	default:
		return fmt.Errorf("unknown append phase %q", phase)
	}
}

type appendRound struct {
	meta       executor.FileMetadata
	stat, read executor.OpResult
	data       []byte
	elapsed    time.Duration
	mismatches []string
}

func appendReadResult(op string, r executor.OpResult, err error) error {
	if err != nil {
		return fmt.Errorf("%s transport/safety: %w", op, err)
	}
	if r.Errno != 0 && r.Errno != int(syscall.ENOENT) {
		return &TargetError{Op: op, Errno: r.Errno}
	}
	return nil
}

func observeAppend(ctx context.Context, c *CaseContext, phase string, expected, prefix, tail []byte, window time.Duration, start time.Time, previous ...[]byte) (returnErr error) {
	var round appendRound
	var attempt int
	var progress visibilityProgress
	if phase == "append" {
		previous = append(previous, prefix)
	}
	recorded := false
	record := func() {
		if c.Observations != nil {
			digest := sha256.Sum256(round.data)
			*c.Observations = append(*c.Observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: progress.roundStarted, Phase: phase, Attempt: attempt, Elapsed: time.Since(start), Errno: round.stat.Errno, Length: len(round.data), Digest: hex.EncodeToString(digest[:]), MetadataSize: round.meta.Size, PathMismatches: append([]string(nil), round.mismatches...)})
		}
		recorded = true
	}
	defer func() {
		if returnErr != nil && attempt > 0 && !recorded {
			round.mismatches = append(round.mismatches, "operation-error:"+returnErr.Error())
			var target *TargetError
			if errors.As(returnErr, &target) {
				round.stat.Errno = target.Errno
			}
			record()
		}
	}()
	for attempt = 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, c.ConsistencyContract, start, window); err != nil {
			return err
		}
		progress.begin(start)
		if c.ConsistencyContract == activeFinalObservation && attempt == 1 && progress.roundStarted >= window {
			return fmt.Errorf("active reader could not start within the consistency window")
		}
		recorded = false
		round = appendRound{}
		if err := ctx.Err(); err != nil {
			return err
		}
		var err error
		round.meta, round.stat, err = c.ReaderMetadata.Stat(ctx, c.paramString("filename", appendPath))
		if err = appendReadResult("reader "+phase+" stat", round.stat, err); err != nil {
			return err
		}
		round.data, round.read, err = c.Reader.ReadFile(ctx, c.paramString("filename", appendPath))
		if err = appendReadResult("reader "+phase+" read", round.read, err); err != nil {
			return err
		}
		round.elapsed = time.Since(start)
		correct := false
		if phase == "cleanup" {
			correct = round.stat.Errno == int(syscall.ENOENT) && round.read.Errno == int(syscall.ENOENT)
			if round.stat.Errno != int(syscall.ENOENT) {
				round.mismatches = append(round.mismatches, c.paramString("filename", appendPath)+":stat-still-visible")
			}
			if round.read.Errno != int(syscall.ENOENT) {
				round.mismatches = append(round.mismatches, c.paramString("filename", appendPath)+":read-still-visible")
			}
		} else {
			correct = round.stat.Errno == 0 && !round.meta.IsDir && round.meta.Size == int64(len(expected)) && round.read.Errno == 0 && len(round.data) == len(expected) && bytes.Equal(round.data, expected)
			if round.stat.Errno != 0 || round.meta.IsDir || round.meta.Size != int64(len(expected)) {
				round.mismatches = append(round.mismatches, c.paramString("filename", appendPath)+":size-or-type")
			}
			if round.read.Errno != 0 || len(round.data) != len(expected) {
				round.mismatches = append(round.mismatches, c.paramString("filename", appendPath)+":read-or-length")
			}
			if !bytes.Equal(round.data, expected) {
				round.mismatches = append(round.mismatches, c.paramString("filename", appendPath)+":content")
			}
			if phase == "append" && len(round.data) == len(expected) {
				if !bytes.Equal(round.data[:len(prefix)], prefix) {
					round.mismatches = append(round.mismatches, c.paramString("filename", appendPath)+":prefix")
				}
				if !bytes.Equal(round.data[len(prefix):], tail) {
					round.mismatches = append(round.mismatches, c.paramString("filename", appendPath)+":suffix")
				}
			}
		}
		record()
		if round.read.Errno == 0 && c.ConsistencyContract != "final-consistency" && c.ConsistencyContract != activeFinalObservation {
			switch phase {
			case "baseline", "rewrite":
				err = checkVisibleWriteContent(round.data, expected, previous...)
			case "append":
				if len(round.data) >= len(prefix) {
					err = checkVisibleWriteContent(round.data, expected, previous...)
				} else {
					err = checkVisibleContent(round.data, expected, previous...)
				}
			case "cleanup":
				err = checkVisibleContent(round.data, previous[0], previous[1:]...)
			default:
				err = checkVisibleContent(round.data, expected, previous...)
			}
			if err != nil {
				if phase == "cleanup" {
					return errors.Join(err, c.Checks.Bool("cleanup/absent", true, false))
				}
				return errors.Join(err, c.Checks.Content(phase+"/content", expected, round.data))
			}
		}
		done, e := progress.advance(correct, round.elapsed, window, c.ConsistencyContract)
		if e != nil {
			return e
		}
		if done {
			round.elapsed = progress.elapsed(round.elapsed)
			break
		}
		if err = pauseForVisibility(ctx, progress.remaining(round.elapsed, window)); err != nil {
			return err
		}
	}
	errList := []error{c.Checks.Duration(phase+"/converged", window, round.elapsed)}
	if phase == "cleanup" {
		errList = append(errList, c.Checks.Bool("cleanup/absent", true, round.stat.Errno == int(syscall.ENOENT) && round.read.Errno == int(syscall.ENOENT)))
	} else {
		errList = append(errList,
			c.Checks.Bool(phase+"/size", true, round.stat.Errno == 0 && !round.meta.IsDir && round.meta.Size == int64(len(expected))),
			c.Checks.Bool(phase+"/length", true, round.read.Errno == 0 && len(round.data) == len(expected)),
		)
		if phase == "append" {
			prefixOK := len(round.data) == len(expected) && bytes.Equal(round.data[:len(prefix)], prefix)
			suffixOK := len(round.data) == len(expected) && bytes.Equal(round.data[len(prefix):], tail)
			errList = append(errList, c.Checks.Bool("append/prefix", true, prefixOK), c.Checks.Bool("append/suffix", true, suffixOK))
		}
		errList = append(errList, c.Checks.Content(phase+"/content", expected, round.data))
	}
	if err := errors.Join(errList...); err != nil {
		return fmt.Errorf("reader %s did not converge: %w", phase, err)
	}
	return nil
}
