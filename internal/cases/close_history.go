package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/payload"
	"dingofs-test/internal/report"
)

type historyAction struct {
	role, kind string
	block      int
	generation uint64
}

// CONS-DATA-02 serializes each operation, including the two consecutive
// overwrites and the no-op truncate. No operation races another here.
var closeHistory = []historyAction{
	{"client1", "pwrite", 1, 1}, {"client2", "read", 0, 0},
	{"client1", "truncate", 2, 0}, {"client2", "read", 0, 0},
	{"client1", "pwrite", 2, 2}, {"client2", "read", 0, 0},
	{"client1", "pwrite", 0, 3}, {"client2", "truncate", 1, 0}, {"client1", "read", 0, 0},
	{"client1", "pwrite", 1, 4}, {"client2", "pwrite", 1, 5}, {"client1", "read", 0, 0},
	{"client1", "truncate", 2, 0}, {"client2", "read", 0, 0},
	{"client1", "truncate", 1, 0}, {"client2", "pwrite", 1, 6}, {"client1", "read", 0, 0},
	{"client1", "pwrite", 0, 7}, {"client2", "read", 0, 0},
	{"client3", "read", 0, 0},
}

type closeHistoryWriter interface {
	CommitHistory(context.Context, posix.HistoryMutation, []byte) (posix.HistoryCommit, executor.OpResult, error)
}

func init() {
	steps := []workflowStep{{Operation: "同步四块基线", Checks: []string{"baseline"}}}
	for i, action := range closeHistory {
		steps = append(steps, workflowStep{Operation: action.operation(), Checks: []string{fmt.Sprintf("phase/%02d", i+1)}})
	}
	registerConsistencyCase(posix.CloseHistory, runCloseHistory, peerAndCold, []string{"multi-client", "data", "writeback"}, steps)
}

func (a historyAction) operation() string {
	switch a.kind {
	case "pwrite":
		return "定位写一块并同步关闭"
	case "truncate":
		return "调整文件长度并同步关闭"
	default:
		return "新进程首次打开并读取"
	}
}

func closeHistoryBlock(seed, generation uint64, block int) []byte {
	b := make([]byte, historyBlock)
	payload.Fill(b, seed, "payload", generation, uint64(block*historyBlock))
	return b
}

func runCloseHistory(_ context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, err := begin("同步四块基线")
	if err != nil {
		return err
	}
	writerMeta, ok := c.Client.(MetadataClient)
	if c.FreshHistoryRead == nil || c.Observations == nil || !ok {
		return errors.New("missing history reader, metadata or observations")
	}
	var model []byte
	for i := range 4 {
		model = append(model, closeHistoryBlock(c.Seed, uint64(1000+i), i)...)
	}
	if err = publishBaseline(ctx, c.Client, model); err != nil {
		return err
	}
	info, op, err := writerMeta.Stat(ctx, "payload")
	if err = operation("stat baseline", op, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("baseline", true, info.Inode != 0 && info.Size == int64(len(model)) && !info.IsDir); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i, a := range closeHistory {
		ctx, err = begin(a.operation())
		if err != nil {
			return err
		}
		phase := i + 1
		key := fmt.Sprintf("phase/%02d", phase)
		if a.kind == "read" {
			err = readHistory(ctx, c, a.role, phase, key, model, seen)
		} else {
			var data []byte
			if a.kind == "pwrite" {
				data = closeHistoryBlock(c.Seed, a.generation, a.block)
			}
			writer, ok := c.Clients[a.role].(closeHistoryWriter)
			if !ok {
				return fmt.Errorf("missing writer %s", a.role)
			}
			v, r, e := writer.CommitHistory(ctx, posix.HistoryMutation{Phase: phase, Inode: info.Inode}, data)
			if err = operation(key, r, e); err == nil {
				err = c.Checks.Bool(key, true, v.Synced && v.Closed && v.Bytes == int64(len(data)) && r.Bytes == v.Bytes)
			}
			if err == nil {
				at := a.block * historyBlock
				switch {
				case a.kind == "truncate":
					model = model[:at]
				case at == len(model):
					model = append(model, data...)
				default:
					copy(model[at:], data)
				}
			}
		}
		if err != nil {
			return fmt.Errorf("%s %s %s seed=%d: %w", key, a.role, a.kind, c.Seed, err)
		}
	}
	return nil
}

func readHistory(ctx context.Context, c *CaseContext, role string, phase int, key string, want []byte, seen map[string]bool) error {
	start := time.Now()
	v, err := c.FreshHistoryRead(ctx, role, phase)
	o := report.VisibilityObservation{Phase: key, ActorID: role, HelperPID: v.PID, Attempt: 1, PhaseStartedUnixNano: start.UnixNano(), Elapsed: time.Since(start), Length: len(v.Data), Errno: v.Result.Errno, Digest: fmt.Sprintf("%x", sha256.Sum256(v.Data))}
	for i := 0; i < len(v.Data) && i < 4*historyBlock; i += historyBlock {
		o.BlockSHA256 = append(o.BlockSHA256, fmt.Sprintf("%x", sha256.Sum256(v.Data[i:min(i+historyBlock, len(v.Data))])))
	}
	*c.Observations = append(*c.Observations, o)
	if err = exactTransfer("fresh history read", v.Result, err, len(v.Data)); err != nil {
		return err
	}
	// Report a real data mismatch even if process evidence is missing.
	if !bytes.Equal(want, v.Data) {
		return c.Checks.Content(key, want, v.Data)
	}
	process := fmt.Sprintf("%s/%d", role, v.PID)
	if v.PID <= 0 || v.ResidentPID <= 0 || v.PID == v.ResidentPID || seen[process] {
		return &InconclusiveError{Reason: "missing fresh reader process evidence for " + process}
	}
	seen[process] = true
	return c.Checks.Content(key, want, v.Data)
}
