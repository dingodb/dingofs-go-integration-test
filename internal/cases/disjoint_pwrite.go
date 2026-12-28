package cases

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/steptrace"
)

const (
	disjointBlocks    = 8
	disjointBlockSize = 4096
	disjointFileSize  = disjointBlocks * disjointBlockSize
)

type sharedPositionedWriter interface {
	WriteSharedAtSync(context.Context, string, int64, []byte) (executor.OpResult, error)
}

// DisjointPwrite runs real writes through both client helpers on alternating blocks.
func DisjointPwrite(ctx context.Context, c *CaseContext) error {
	if c == nil || c.Client == nil || c.WriterBoundary == nil || c.ReaderBoundary == nil || c.Checks == nil {
		return fmt.Errorf("two clients, positioned I/O and checks required")
	}
	if _, ok := c.ReaderBoundary.(sharedPositionedWriter); !ok {
		return fmt.Errorf("reader client does not support shared positioned write")
	}
	if err := prepareDisjointFile(ctx, c, c.Client, "initial-size"); err != nil {
		return err
	}
	if err := writeDisjointBlocks(ctx, c, "write-count"); err != nil {
		return err
	}
	return verifyDisjointBlocks(ctx, c, "final-digest", "reader-converged", "block-content")
}

func prepareDisjointFile(ctx context.Context, c *CaseContext, client Client, key string) error {
	c.disjointPublished = time.Time{}
	path := c.paramString("filename", "disjoint")
	r, err := client.WriteFile(ctx, path, make([]byte, disjointFileSize))
	if err = operation("create disjoint file", r, err); err != nil {
		return err
	}
	if err = c.Checks.Length(key, disjointFileSize, r.Bytes); err != nil {
		return err
	}
	return finalConsistencyBarrier(ctx, c, "initial-create")
}

func disjointBlockInfo(i int, actor, path, op string) steptrace.Info {
	offset := i * disjointBlockSize
	return steptrace.Info{
		ID:          fmt.Sprintf("%s-block-%d-offset-%d", actor, i, offset),
		Description: fmt.Sprintf("%s 在偏移 %d %s第 %d 块（%d 字节）", actor, offset, op, i, disjointBlockSize),
		Actor:       actor, Operation: op, Path: path,
	}
}

func writeDisjointBlocks(ctx context.Context, c *CaseContext, key string) error {
	peer, ok := c.ReaderBoundary.(sharedPositionedWriter)
	if c.WriterBoundary == nil || !ok {
		return fmt.Errorf("both clients must support their assigned positioned write")
	}
	path := c.paramString("filename", "disjoint")
	data, err := check.Payload(c.Seed, path, 1, 0, disjointFileSize)
	if err != nil {
		return err
	}
	results := make([]error, disjointBlocks)
	finished := make([]time.Time, disjointBlocks)
	start := make(chan struct{})
	var ready, joined sync.WaitGroup
	ready.Add(disjointBlocks)
	for i := range disjointBlocks {
		joined.Add(1)
		go func() {
			defer joined.Done()
			// A failed journal start must also release the readiness barrier.
			signalReady := sync.OnceFunc(ready.Done)
			defer signalReady()
			actor, write := "client1", c.WriterBoundary.WriteAtSync
			if i%2 != 0 {
				actor, write = "client2", peer.WriteSharedAtSync
			}
			info := disjointBlockInfo(i, actor, path, "定位写入")
			results[i] = steptrace.Run(ctx, info, func(ctx context.Context) error {
				signalReady()
				<-start
				if err := ctx.Err(); err != nil {
					return err
				}
				offset := i * disjointBlockSize
				r, err := write(ctx, path, int64(offset), data[offset:offset+disjointBlockSize:offset+disjointBlockSize])
				finished[i] = time.Now()
				if err = operation(fmt.Sprintf("%s positioned write offset=%d", actor, offset), r, err); err != nil {
					return err
				}
				if r.Bytes != disjointBlockSize {
					return &ConsistencyError{Reason: fmt.Sprintf("%s short positioned write offset=%d expected=%d actual=%d", actor, offset, disjointBlockSize, r.Bytes)}
				}
				return nil
			})
		}()
	}
	ready.Wait()
	close(start)
	joined.Wait()
	complete := 0
	var published time.Time
	for i, err := range results {
		if err == nil {
			complete++
		}
		if finished[i].After(published) {
			published = finished[i]
		}
	}
	if err := errors.Join(results...); err != nil {
		var short *ConsistencyError
		if errors.As(err, &short) {
			return errors.Join(err, c.Checks.Length(key, disjointBlocks, int64(complete)))
		}
		return err
	}
	c.disjointPublished = published
	return c.Checks.Length(key, disjointBlocks, int64(complete))
}

func verifyDisjointBlocks(ctx context.Context, c *CaseContext, digestKey, timeKey, blockKey string) error {
	if c.ReaderBoundary == nil {
		return fmt.Errorf("reader client must support digest and positioned read")
	}
	if c.disjointPublished.IsZero() {
		return fmt.Errorf("final positioned read requires completed writes")
	}
	path := c.paramString("filename", "disjoint")
	expected, err := check.Payload(c.Seed, path, 1, 0, disjointFileSize)
	if err != nil {
		return err
	}
	window, err := c.observationWindow("")
	if err != nil {
		return err
	}
	started := c.disjointPublished
	if c.ConsistencyContract == "final-consistency" {
		if err := waitFinalBoundary(ctx, started, window); err != nil {
			return err
		}
	}
	hash := sha256.Sum256(expected)
	want := hex.EncodeToString(hash[:])
	var digestErr error
	for attempt := 1; ; attempt++ {
		var got string
		var size int64
		info := steptrace.Info{
			ID: fmt.Sprintf("client2-digest-%d", attempt), Actor: "client2", Path: path,
			Operation: "读取整文件摘要", Description: "从 client2 读取文件长度和 SHA-256", Attempt: attempt,
		}
		err := steptrace.Run(ctx, info, func(ctx context.Context) error {
			var r executor.OpResult
			var err error
			got, size, r, err = c.ReaderBoundary.DigestFile(ctx, path)
			return operation("reader final digest", r, err)
		})
		if err != nil {
			return err
		}
		if got == want && size == disjointFileSize || time.Since(started) >= window {
			digestErr = c.Checks.Digest(digestKey, want, got, disjointFileSize, size)
			break
		}
		if err = pauseForVisibility(ctx, window-time.Since(started)); err != nil {
			return err
		}
	}
	if digestErr == nil {
		elapsed := time.Since(started)
		if c.ConsistencyContract == "final-consistency" {
			elapsed = window
		}
		if err := c.checkBoundary(timeKey, window, elapsed, digestErr == nil); err != nil {
			return err
		}
	}
	// Even if the full digest differs, read back blocks at this boundary to
	// identify the independently observed byte offset. Only the digest credits bytes.
	// Randomize offsets without replacement. Replay uses the same run seed;
	// block IDs, expected bytes and the total amount of I/O stay unchanged.
	order := rand.New(rand.NewPCG(c.Seed, disjointBlockSize)).Perm(disjointBlocks)
	if digestErr != nil {
		// Diagnose corrupt files from the lowest offset, independent of seed.
		slices.Sort(order)
	} else if slices.IsSorted(order) {
		order[0], order[1] = order[1], order[0]
	}
	for _, i := range order {
		offset := i * disjointBlockSize
		info := disjointBlockInfo(i, "client2", path, "读回")
		err := steptrace.Run(ctx, info, func(ctx context.Context) error {
			got, r, err := c.ReaderBoundary.ReadAt(ctx, path, int64(offset), disjointBlockSize)
			if err = operation("reader block", r, err); err != nil {
				return err
			}
			want := expected[offset : offset+disjointBlockSize]
			diff := check.FirstMismatch(want, got)
			if diff == -1 {
				return nil
			}
			detail := fmt.Sprintf("block=%d file_offset=%d expected=%d actual=%d", i, offset+diff, len(want), len(got))
			if diff < min(len(want), len(got)) {
				detail += fmt.Sprintf(" expected_byte=0x%02x actual_byte=0x%02x", want[diff], got[diff])
			}
			return errors.Join(c.Checks.Bool(blockKey, true, false), &ConsistencyError{Reason: detail})
		})
		if err != nil {
			return errors.Join(digestErr, err)
		}
	}
	return errors.Join(digestErr, c.Checks.Bool(blockKey, true, true))
}
