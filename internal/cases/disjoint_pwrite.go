package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/executor"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

type sharedPositionedWriter interface {
	WriteSharedAtSync(context.Context, string, int64, []byte) (executor.OpResult, error)
}

// DisjointPwrite runs real writes through both client helpers on alternating blocks.
func DisjointPwrite(ctx context.Context, c *CaseContext) error {
	if c == nil || c.Client == nil || c.WriterBoundary == nil || c.ReaderBoundary == nil || c.Checks == nil {
		return fmt.Errorf("two clients, positioned I/O and checks required")
	}
	peer, ok := c.ReaderBoundary.(sharedPositionedWriter)
	if !ok {
		return fmt.Errorf("reader client does not support shared positioned write")
	}
	name := c.paramString("filename", "disjoint")
	const blocks, blockSize = 8, 4096
	expected := make([]byte, blocks*blockSize)
	for i := 0; i < blocks; i++ {
		for j := 0; j < blockSize; j++ {
			expected[i*blockSize+j] = byte(17 + i*23 + j%127)
		}
	}
	r, err := c.Client.WriteFile(ctx, name, make([]byte, len(expected)))
	if err = operation("create disjoint file", r, err); err != nil {
		return err
	}
	if err = c.Checks.Length("initial-size", int64(len(expected)), r.Bytes); err != nil {
		return err
	}
	if err = finalConsistencyBarrier(ctx, c, "initial-create"); err != nil {
		return err
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make(chan error, blocks)
	for i := 0; i < blocks; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				results <- ctx.Err()
				return
			case <-start:
			}
			payload := expected[i*blockSize : (i+1)*blockSize]
			var result executor.OpResult
			var e error
			if i%2 == 0 {
				result, e = c.WriterBoundary.WriteAtSync(ctx, name, int64(i*blockSize), payload)
			} else {
				result, e = peer.WriteSharedAtSync(ctx, name, int64(i*blockSize), payload)
			}
			if e = operation(fmt.Sprintf("client %d positioned write", i%2), result, e); e == nil && result.Bytes != blockSize {
				e = fmt.Errorf("short positioned write: %d", result.Bytes)
			}
			results <- e
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	for e := range results {
		if e != nil {
			err = errors.Join(err, e)
		}
	}
	if err != nil {
		return err
	}
	if err = c.Checks.Length("write-count", blocks, blocks); err != nil {
		return err
	}
	want := sha256.Sum256(expected)
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	started := time.Now()
	if c.ConsistencyContract == "final-consistency" {
		if err = waitFinalBoundary(ctx, started, window); err != nil {
			return err
		}
	}
	for {
		got, size, result, e := c.ReaderBoundary.DigestFile(ctx, name)
		if e = operation("reader final digest", result, e); e != nil {
			return e
		}
		if got == hex.EncodeToString(want[:]) && size == int64(len(expected)) {
			if e = c.Checks.Digest("final-digest", hex.EncodeToString(want[:]), got, int64(len(expected)), size); e != nil {
				return e
			}
			break
		}
		if time.Since(started) >= window {
			return errors.Join(c.Checks.Digest("final-digest", hex.EncodeToString(want[:]), got, int64(len(expected)), size), fmt.Errorf("disjoint writes did not converge"))
		}
		if e = pauseForVisibility(ctx, window-time.Since(started)); e != nil {
			return e
		}
	}
	elapsed := time.Since(started)
	if c.ConsistencyContract == "final-consistency" {
		elapsed = window
	}
	if err = c.Checks.Duration("reader-converged", window, elapsed); err != nil {
		return err
	}
	for i := 0; i < blocks; i++ {
		got, result, e := c.ReaderBoundary.ReadAt(ctx, name, int64(i*blockSize), blockSize)
		if e = operation("reader block", result, e); e != nil {
			return e
		}
		if !bytes.Equal(got, expected[i*blockSize:(i+1)*blockSize]) {
			return c.Checks.Bool("block-content", true, false)
		}
	}
	return c.Checks.Bool("block-content", true, true)
}
