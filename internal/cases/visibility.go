package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/hex"
	"fmt"
	"time"
)

const visibilityStabilityPeriod = 200 * time.Millisecond

const firstMatchObservation = "first-match"

func baselineObservation(contract string) string {
	if contract == "final-consistency" {
		return firstMatchObservation
	}
	return contract
}

// ConsistencyError is an observed target invariant violation, not a transport error.
type ConsistencyError struct{ Reason string }

func (e *ConsistencyError) Error() string { return e.Reason }

// visibilityProgress uses a fresh boundary round for final-consistency. Legacy
// contracts retain first-match and finite stability semantics.
type visibilityProgress struct {
	matched      bool
	first        time.Duration
	roundStarted time.Duration
	final        bool
	window       time.Duration
}

func (p *visibilityProgress) begin(start time.Time) { p.roundStarted = time.Since(start) }

func (p *visibilityProgress) advance(correct bool, elapsed, window time.Duration, contract string) (bool, error) {
	if contract == "final-consistency" || contract == activeFinalObservation {
		p.final, p.window = true, window
		if p.roundStarted < window {
			return false, nil
		}
		if !correct {
			return true, &ConsistencyError{Reason: "final observation at publication boundary did not match expected state"}
		}
		p.matched = true
		return true, nil
	}
	if contract == firstMatchObservation {
		return correct || elapsed >= window, nil
	}
	if p.matched {
		if !correct {
			return false, &ConsistencyError{Reason: "visibility regressed after first matching observation"}
		}
		return elapsed-p.first >= visibilityStabilityPeriod, nil
	}
	if elapsed > window || !correct && (elapsed >= window || contract == "close-to-open") {
		return true, nil
	}
	if correct {
		p.matched, p.first = true, elapsed
	}
	return false, nil
}

// A completed boundary round can fail. Record its verdict alongside the
// individual snapshot checks before returning the original consistency error.
// RPC completion time is evidence, not a deadline for finishing every read.
func (p *visibilityProgress) checkConvergence(c *CaseContext, phase string, window, elapsed time.Duration) error {
	if p.final {
		return c.Checks.Bool(phase+"/converged", true, p.matched)
	}
	return c.Checks.Duration(phase+"/converged", window, p.elapsed(elapsed))
}

// Successful final checks use the logical publication window; RPC completion
// latency remains in VisibilityObservation.Elapsed and RoundStartedElapsed.
func (p *visibilityProgress) elapsed(actual time.Duration) time.Duration {
	if p.final && p.matched {
		return p.window
	}
	if p.matched {
		return p.first
	}
	return actual
}

func (p *visibilityProgress) remaining(elapsed, window time.Duration) time.Duration {
	if p.final {
		return max(0, window-elapsed)
	}
	if p.matched {
		return p.first + visibilityStabilityPeriod - elapsed
	}
	return window - elapsed
}

// Non-target states must be explicitly supplied by the operation that published them.
func checkVisibleContent(actual, expected []byte, previous ...[]byte) error {
	if bytes.Equal(actual, expected) {
		return nil
	}
	for _, known := range previous {
		if bytes.Equal(actual, known) {
			return nil
		}
	}
	return &ConsistencyError{Reason: fmt.Sprintf("reader observed content outside published states: length=%d sha256=%x", len(actual), sha256.Sum256(actual))}
}

type contentValidator func(actual, expected []byte, previous ...[]byte) error

// An in-place write first truncates, then performs one or more writes. Before
// convergence, any exact prefix of the target (including empty) can be valid.
func checkVisibleWriteContent(actual, expected []byte, previous ...[]byte) error {
	if len(actual) <= len(expected) && bytes.Equal(actual, expected[:len(actual)]) {
		return nil
	}
	return checkVisibleContent(actual, expected, previous...)
}

type fileObservation struct {
	meta       executor.FileMetadata
	stat, read executor.OpResult
	data       []byte
}

// waitFileObservation refreshes data and metadata in every round. Its caller
// records the final independent assertions, including a first-round CTO miss.
func waitFileObservation(ctx context.Context, reader Client, metadata MetadataClient, path string, expected []byte, validateContent contentValidator, metadataMatches func(executor.FileMetadata) bool, window time.Duration, start time.Time, contract, phase string, observations *[]report.VisibilityObservation, previous ...[]byte) (fileObservation, time.Duration, error) {
	var progress visibilityProgress
	for attempt := 1; ; attempt++ {
		if err := waitBeforeObservation(ctx, contract, start, window); err != nil {
			return fileObservation{}, time.Since(start), err
		}
		progress.begin(start)
		roundStarted := time.Since(start)
		ctx := executor.WithOperationTrace(ctx, phase, attempt, start)
		var round fileObservation
		if err := ctx.Err(); err != nil {
			return round, time.Since(start), err
		}
		var err error
		// Open/read first: a preliminary stat must not refresh the reader's cache
		// and hide an invalidation failure at the first post-close open.
		round.data, round.read, err = reader.ReadFile(ctx, path)
		if err = appendReadResult("reader "+phase+" read", round.read, err); err != nil {
			return round, time.Since(start), err
		}
		round.meta, round.stat, err = metadata.Stat(ctx, path)
		if err = appendReadResult("reader "+phase+" stat", round.stat, err); err != nil {
			return round, time.Since(start), err
		}
		elapsed := time.Since(start)
		if observations != nil {
			digest := sha256.Sum256(round.data)
			mismatches := []string{}
			if round.stat.Errno != 0 {
				mismatches = append(mismatches, fmt.Sprintf("stat:errno=%d", round.stat.Errno))
			}
			if round.read.Errno != 0 {
				mismatches = append(mismatches, fmt.Sprintf("read:errno=%d", round.read.Errno))
			}
			*observations = append(*observations, report.VisibilityObservation{PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: roundStarted, Phase: phase, Attempt: attempt, Elapsed: elapsed, Errno: round.read.Errno, Length: len(round.data), Digest: hex.EncodeToString(digest[:]), MetadataSize: round.meta.Size, PathMismatches: mismatches})
		}
		if round.read.Errno == 0 && contract != "final-consistency" {
			if err = validateContent(round.data, expected, previous...); err != nil {
				return round, elapsed, fmt.Errorf("%s: %w", phase, err)
			}
		}
		correct := round.stat.Errno == 0 && round.read.Errno == 0 && !round.meta.IsDir && round.meta.Size == int64(len(expected)) && bytes.Equal(round.data, expected) && (metadataMatches == nil || metadataMatches(round.meta))
		done, err := progress.advance(correct, elapsed, window, contract)
		if window == 0 && contract == FinalConsistency {
			// Immediate checks record all first-read mismatches in the ledger.
			return round, elapsed, nil
		}
		if err != nil || done {
			return round, progress.elapsed(elapsed), err
		}
		if err = pauseForVisibility(ctx, progress.remaining(elapsed, window)); err != nil {
			return round, time.Since(start), err
		}
	}
}

func fileObservationPresent(round fileObservation) bool {
	return round.stat.Errno == 0 && round.read.Errno == 0 && !round.meta.IsDir
}
