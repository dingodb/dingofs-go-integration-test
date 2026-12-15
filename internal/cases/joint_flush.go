package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"fmt"
	"time"
)

func serverFlushQuiet(requested time.Duration, model string) time.Duration {
	if requested <= 0 {
		requested = time.Second
	}
	// Verified reactor revisions publish stage gauges every 1000 ms.
	if model == "reactor-stage" && requested < 1100*time.Millisecond {
		return 1100 * time.Millisecond
	}
	return requested
}

// Prepare before the data write; finish after its first content read and before
// remount introduces ownership-marker and health-probe writes.
func beginJointFlush(ctx context.Context, c *CaseContext, size uint64) func(context.Context) error {
	if c.ServerFlush == nil {
		c.ServerFlush = &cachegroup.FlushEvidence{}
	}
	evidence := c.ServerFlush
	evidence.Status, evidence.ExpectedBytes = "INCONCLUSIVE", size
	observer, ok := c.CacheControl.(cachegroup.FlushController)
	unavailable := func(reason string) func(context.Context) error {
		evidence.Reason = reason
		return func(context.Context) error { return &InconclusiveError{Reason: reason} }
	}
	if !ok {
		return unavailable("server upload-completion metric not available; backend flush not proven")
	}
	sample := func() (cachegroup.FlushSnapshot, error) {
		s, err := observer.FlushSnapshot(ctx, "member1")
		if err == nil {
			evidence.Samples = append(evidence.Samples, s)
		}
		return s, err
	}
	first, err := sample()
	if err != nil {
		return unavailable(err.Error())
	}
	quiet := serverFlushQuiet(c.CacheQuietPeriod, first.UploadModel)
	if err = jointPause(ctx, quiet); err != nil {
		return unavailable(err.Error())
	}
	before, err := sample()
	if err != nil {
		return unavailable(err.Error())
	}
	initial := cachegroup.EvaluateFlush(first, before, size)
	if initial.Status == "INCONCLUSIVE" || initial.Status == "FAIL" {
		return unavailable(initial.Reason)
	}
	if !before.Drained() || before.SuccessBytes != first.SuccessBytes || before.SuccessRequests != first.SuccessRequests {
		return unavailable("server upload baseline not quiet, empty or identity-stable")
	}
	return func(ctx context.Context) error {
		wait, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if before.UploadModel == "reactor-stage" {
			if e := jointPause(wait, quiet); e != nil {
				evidence.Reason = "server stage gauge refresh wait interrupted"
				return &InconclusiveError{Reason: evidence.Reason}
			}
		}
		consecutive := 0
		previous := before
		for {
			after, e := observer.FlushSnapshot(wait, "member1")
			if e != nil {
				evidence.Status, evidence.Reason = "INCONCLUSIVE", e.Error()
				return &InconclusiveError{Reason: e.Error()}
			}
			evidence.Samples = append(evidence.Samples, after)
			verdict := cachegroup.EvaluateFlush(before, after, evidence.ExpectedBytes)
			if after.SuccessBytes < previous.SuccessBytes || after.SuccessRequests < previous.SuccessRequests || after.Errors < previous.Errors {
				verdict.Status, verdict.Reason = "INCONCLUSIVE", "server counters reset between samples"
			}
			evidence.Status, evidence.Reason = verdict.Status, verdict.Reason
			switch verdict.Status {
			case "INCONCLUSIVE":
				return &InconclusiveError{Reason: verdict.Reason}
			case "FAIL":
				return c.Checks.Bool("backend-flush", true, false)
			case "PASS":
				consecutive++
				if consecutive >= 2 {
					return c.Checks.Bool("backend-flush", true, true)
				}
			default:
				consecutive = 0
			}
			previous = after
			if e = jointPause(wait, quiet); e != nil {
				evidence.Status, evidence.Reason = "INCONCLUSIVE", "server upload completion not established before deadline"
				return &InconclusiveError{Reason: fmt.Sprintf("%s: %v", evidence.Reason, e)}
			}
		}
	}
}
