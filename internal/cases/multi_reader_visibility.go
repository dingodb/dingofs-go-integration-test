package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// MultiReaderVisibility publishes once and verifies every independent reader.
func MultiReaderVisibility(ctx context.Context, c *CaseContext) error {
	return multiReaderVisibilityPhases(ctx, c, directDataPhases(ctx))
}

func multiReaderVisibilityPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布供多个读端读取的文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Checks == nil || c.Clients["client1"] == nil {
		return fmt.Errorf("writer, readers and checks required")
	}
	var roles []string
	for role, client := range c.Clients {
		if role != "client1" {
			if client == nil {
				return fmt.Errorf("missing %s", role)
			}
			roles = append(roles, role)
		}
	}
	sort.Strings(roles)
	if len(roles) < 2 {
		return fmt.Errorf("at least two independent readers required")
	}
	if err := c.Checks.Bool("reader-count", true, len(roles) >= 2); err != nil {
		return err
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	payload, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 65536))
	if err != nil {
		return err
	}
	result, err := c.Clients["client1"].WriteFile(ctx, c.paramString("filename", "payload"), payload)
	published := time.Now()
	if err = operation("writer publish", result, err); err != nil {
		return err
	}
	if err = c.Checks.Length("write-complete", int64(len(payload)), result.Bytes); err != nil {
		return err
	}
	ctx, phaseErr = begin("并发核对独立读端")
	if phaseErr != nil {
		return phaseErr
	}
	var expected, actual []byte
	var failures []error
	var slowest time.Duration

	type readerResult struct {
		data         []byte
		elapsed      time.Duration
		err          error
		observations []report.VisibilityObservation
	}
	results := make([]readerResult, len(roles))
	var wg sync.WaitGroup
	for i, role := range roles {
		wg.Add(1)
		go func(i int, role string) {
			defer wg.Done()
			r := &results[i]
			r.data, _, r.elapsed, r.err = waitPublishedContent(ctx, c.Clients[role], c.paramString("filename", "payload"), payload, window, published, c.ConsistencyContract, role+"/published", &r.observations)
		}(i, role)
	}
	wg.Wait()
	for i, r := range results {
		if r.err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", roles[i], r.err))
		}
		slowest = max(slowest, r.elapsed)
		expected = append(expected, payload...)
		actual = append(actual, r.data...)
		if c.Observations != nil {
			*c.Observations = append(*c.Observations, r.observations...)
		}
	}
	if len(failures) > 0 {
		return errors.Join(failures...)
	}
	// Boundary RPC completion includes transport latency; actual times remain in observations.
	if c.ConsistencyContract == "final-consistency" {
		slowest = window
	}
	return errors.Join(c.Checks.Duration("all-readers-converged", window, slowest), c.Checks.Content("all-readers-content", expected, actual))
}
