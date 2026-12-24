package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func init() {
	registerConsistencyCase("data.pwrite_history", pwriteHistory, peerAndCold, []string{"multi-client", "data", "concurrency"}, []workflowStep{
		{Operation: "建立两轮定位写基线", Checks: []string{"baseline"}},
		{Operation: "执行八阶段对齐定位写", Checks: []string{"transfers", "overlap"}},
		{Operation: "第三端按历史验证块版本", Checks: []string{"round-1", "round-2"}},
	})
}

const historyBlock = 4096
const historySize = 8 * historyBlock

// Entries are block indices in generation order. The first and third
// requests share writer 1, so they serialize within a phase.
var historyBlocks = [][]int{{0, 0}, {1, 2}, {1, 1, 3}, {3, 4}, {3, 3}, {5, 5, 6}, {6, 7}, {7, 7}}

type historyWriter interface {
	PwriteBlockOnce(context.Context, string, int64, []byte) (executor.OpResult, error)
}

type blockWrite struct {
	phase, writer, block, generation int
	data                             []byte
	start, end                       time.Duration
	result                           executor.OpResult
	err                              error
}

type historyRound struct {
	path       string
	writes     []blockWrite
	overlapped bool
}

func (r *historyRound) run(ctx context.Context, c *CaseContext, writers [2]historyWriter) error {
	start := time.Now()
	for phase, blocks := range historyBlocks {
		batch := make([]blockWrite, len(blocks))
		for i, block := range blocks {
			gen := len(r.writes) + i + 1
			b, e := check.Payload(c.Seed, r.path, uint64(gen), uint64(block*historyBlock), historyBlock)
			if e != nil {
				return e
			}
			batch[i] = blockWrite{phase: phase + 1, writer: i%2 + 1, block: block, generation: gen, data: b}
		}
		var wg sync.WaitGroup
		gate := make(chan struct{})
		for i, w := range writers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				for j := i; j < len(batch); j += 2 {
					op := &batch[j]
					op.start = time.Since(start)
					op.result, op.err = w.PwriteBlockOnce(ctx, r.path, int64(op.block*historyBlock), op.data)
					op.end = time.Since(start)
					if op.err != nil || op.result.Errno != 0 || op.result.Bytes != historyBlock {
						return
					}
				}
			}()
		}
		close(gate)
		wg.Wait()
		a, b := batch[0], batch[1]
		if a.block == b.block && a.start < b.end && b.start < a.end {
			r.overlapped = true
		}
		r.writes = append(r.writes, batch...)
		for _, op := range batch {
			label := fmt.Sprintf("%s/phase-%d/client%d/block-%d/g%d", r.path, op.phase, op.writer, op.block, op.generation)
			if c.Observations != nil && op.end != 0 {
				*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: label, Attempt: 1, PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: op.start, Elapsed: op.end, Errno: op.result.Errno, Length: int(op.result.Bytes), Digest: fmt.Sprintf("%x", sha256.Sum256(op.data))})
			}
			if e := exactTransfer(label, op.result, op.err, historyBlock); e != nil {
				return e
			}
		}
	}
	return nil
}

// A version cannot win if another write to that block began after it
// returned. Distinct blocks commute and every request touches one block.
func (r *historyRound) verify(data []byte) error {
	if len(data) != historySize {
		return fmt.Errorf("%s length=%d, expected %d", r.path, len(data), historySize)
	}
	for block := 0; block < 8; block++ {
		got := data[block*historyBlock : (block+1)*historyBlock]
		var lastStart time.Duration
		for _, op := range r.writes {
			if op.block == block && op.start > lastStart {
				lastStart = op.start
			}
		}
		valid := false
		var allowed []int
		for _, op := range r.writes {
			if op.block == block && op.end > lastStart {
				allowed = append(allowed, op.generation)
				if bytes.Equal(op.data, got) {
					valid = true
				}
			}
		}
		if !valid {
			return fmt.Errorf("%s block=%d expected generations=%v got sha256=%x", r.path, block, allowed, sha256.Sum256(got))
		}
	}
	return nil
}

func pwriteHistory(_ context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, e := begin("建立两轮定位写基线")
	if e != nil {
		return e
	}
	var writers [2]historyWriter
	for i := range writers {
		w, ok := c.Clients[fmt.Sprintf("client%d", i+1)].(historyWriter)
		if !ok {
			return fmt.Errorf("client%d requires positioned writes", i+1)
		}
		writers[i] = w
	}
	verifier := c.Clients["client3"]
	if verifier == nil {
		return errors.New("independent client3 required")
	}
	rounds := []historyRound{{path: "range-1"}, {path: "range-2"}}
	baseline := make([]byte, historySize)
	for _, r := range rounds {
		op, err := c.Clients["client1"].WriteFile(ctx, r.path, baseline)
		if e = exactTransfer(r.path, op, err, historySize); e != nil {
			return mutationCheck(c, "baseline", e)
		}
	}
	if e = finalConsistencyBarrier(ctx, c, "initial"); e != nil {
		return e
	}
	for _, r := range rounds {
		got, op, err := c.Clients["client2"].ReadFile(ctx, r.path)
		if e = exactTransfer(r.path, op, err, historySize); e != nil {
			return mutationCheck(c, "baseline", e)
		}
		if !bytes.Equal(got, baseline) {
			return mutationCheck(c, "baseline", fmt.Errorf("%s incorrect baseline", r.path))
		}
	}
	if e = c.Checks.Bool("baseline", true, true); e != nil {
		return e
	}
	ctx, e = begin("执行八阶段对齐定位写")
	if e != nil {
		return e
	}
	for i := range rounds {
		if e = rounds[i].run(ctx, c, writers); e != nil {
			return mutationCheck(c, "transfers", fmt.Errorf("seed=%d: %w", c.Seed, e))
		}
	}
	if e = c.Checks.Bool("transfers", true, true); e != nil {
		return e
	}
	for _, r := range rounds {
		if !r.overlapped {
			return mutationCheck(c, "overlap", fmt.Errorf("%s no overlapping same-block requests", r.path))
		}
	}
	if e = c.Checks.Bool("overlap", true, true); e != nil {
		return e
	}
	ctx, e = begin("第三端按历史验证块版本")
	if e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "final"); e != nil {
		return e
	}
	for i, r := range rounds {
		got, op, err := verifier.ReadFile(ctx, r.path)
		if e = exactTransfer(r.path, op, err, historySize); e == nil {
			e = r.verify(got)
		}
		if e != nil {
			e = fmt.Errorf("seed=%d: %w", c.Seed, e)
		}
		if e = mutationCheck(c, fmt.Sprintf("round-%d", i+1), e); e != nil {
			return e
		}
	}
	return nil
}
