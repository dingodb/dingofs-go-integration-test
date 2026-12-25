package external

import (
	"context"
	"errors"
	"fmt"
	"maps"
)

const rebalanceOp = "dfs_cache_rebalance_update_consistency"

type readerResult struct {
	evidence attributes
	err      error
}

type continuousReader struct {
	cancel context.CancelFunc
	done   chan readerResult
}

func (f *flow) joinReader() error {
	reader := f.reader
	result := <-reader.done
	reader.cancel()
	f.reader = nil
	if result.evidence != nil {
		f.j.ReaderEvidence = result.evidence
	}
	return result.err
}

// The long-lived SSH operation holds the same local lease as any workload.
// Control RPCs use the reader's local run directory, outside the filesystem
// under test. Only the writer publishes, including during a two-member shrink.
func (f *flow) rebalance(ctx context.Context, a attributes) error {
	phase := a.str("phase")
	writer, reader := a.str("writer_client"), a.str("reader_client")
	if writer != "fs1" || reader != "fs2" || a.number("min_reads", 0) < 10 {
		return fmt.Errorf("invalid rebalance actors or sample count")
	}
	switch phase {
	case "start":
		if f.reader != nil {
			return fmt.Errorf("reader already started")
		}
		if _, err := f.rpc(ctx, writer, "rebalance_publish", a, nil); err != nil {
			return err
		}
		child, cancel := context.WithCancel(ctx)
		r := &continuousReader{cancel: cancel, done: make(chan readerResult, 1)}
		f.reader = r
		f.opened[reader] = true
		lifetime := maps.Clone(a)
		lifetime["timeout"] = float64(4 * a.number("timeout", 1200))
		go func() {
			data, err := f.remote(child, reader, "rebalance_reader", lifetime, nil)
			r.done <- readerResult{data, err}
			if err != nil && child.Err() == nil {
				f.cancel(err)
			}
		}()
	case "mark_shrunk", "publish_v2", "mark_recovered", "verify_stop":
		if f.reader == nil {
			return fmt.Errorf("reader not started")
		}
		if phase == "publish_v2" {
			// The reader can see the rename before the writer RPC returns.
			if _, err := f.rpc(ctx, reader, "rebalance_gate", attributes{"phase": "publishing"}, nil); err != nil {
				return err
			}
			if _, err := f.rpc(ctx, writer, "rebalance_publish", a, nil); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unknown reader phase %q", phase)
	}
	if phase == "verify_stop" {
		if _, err := f.rpc(ctx, reader, "rebalance_gate", a, nil); err != nil {
			return err
		}
		if err := f.joinReader(); err != nil {
			return err
		}
		if f.j.ReaderEvidence["complete"] != true || f.j.ReaderEvidence.number("hits", 0) < 1 {
			return fmt.Errorf("reader stopped without validation")
		}
		return nil
	}
	state, err := f.rpc(ctx, reader, "rebalance_gate", a, nil)
	if err != nil {
		return err
	}
	if state.number("hits", 0) < 1 || state.number("pid", 0) < 1 || (phase != "start" && (state.str("pid") != f.j.ReaderEvidence.str("pid") || state.str("start_ticks") != f.j.ReaderEvidence.str("start_ticks"))) {
		return fmt.Errorf("unverified cache hits or reader identity")
	}
	if state.str("phase") != phase || state.number("count", 0) < a.number("min_reads", 10) {
		return fmt.Errorf("incomplete reader phase %s", phase)
	}
	f.j.ReaderEvidence = state
	return nil
}

func (f *flow) endReader(err error) error {
	if f.reader == nil {
		return err
	}
	f.reader.cancel()
	return errors.Join(err, fmt.Errorf("continuous reader interrupted"), f.joinReader())
}
