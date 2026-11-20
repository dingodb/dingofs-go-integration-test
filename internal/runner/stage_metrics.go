package runner

import (
	"context"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/metrics"
	"fmt"
	"time"
)

func parseStageBlocks(raw []byte) (uint64, error) { return metrics.ParseStageBlocks(raw) }

func readStageBlocks(ctx context.Context, client *executor.Supervisor) (uint64, error) {
	raw, result, err := client.CacheStats(ctx)
	if err != nil || result.Errno != 0 {
		return 0, fmt.Errorf("read cache stage stats: errno=%d: %w", result.Errno, err)
	}
	return parseStageBlocks(raw)
}

func waitStageDrained(ctx context.Context, client *executor.Supervisor) (uint64, error) {
	bound, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var last uint64
	zeroOnce := false
	for {
		count, err := readStageBlocks(bound, client)
		if err != nil {
			return last, err
		}
		last = count
		if count == 0 {
			if zeroOnce {
				return 0, nil
			}
			zeroOnce = true
		} else {
			zeroOnce = false
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-bound.Done():
			timer.Stop()
			return last, fmt.Errorf("stage blocks did not drain (remaining=%d): %w", last, bound.Err())
		case <-timer.C:
		}
	}
}
