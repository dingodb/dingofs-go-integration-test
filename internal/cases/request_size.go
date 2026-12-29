package cases

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"syscall"
	"time"

	"dingofs-test/internal/drivers/posix"
)

const requestSizeOperation = "按指定请求大小直接写入并重开核验"

func init() {
	for _, id := range []string{posix.RequestSizesSingle, posix.RequestSizesTriple, posix.LargeRequestsSingle, posix.LargeRequestsTriple} {
		reg, tags, clients := singleRegistration, []string{"filesystem", "data"}, 1
		if posix.IsTripleIO(id) {
			reg, tags, clients = peerAndCold, []string{"multi-client", "data"}, 3
		}
		sizes := posix.RequestSizes(id)
		var steps []workflowStep
		for _, block := range sizes {
			keys := []string{}
			for i := range clients {
				keys = append(keys, fmt.Sprintf("digest/%d/client%d", block, i+1))
			}
			if clients > 1 {
				keys = append(keys, fmt.Sprintf("peers/%d", block), fmt.Sprintf("overlap/%d", block))
			}
			steps = append(steps, workflowStep{Operation: requestSizeOperation, Checks: keys})
		}
		registerConsistencyCase(id, func(_ context.Context, c *CaseContext, begin workflowBegin) error {
			var gap error
			for round, block := range sizes {
				ctx, err := begin(requestSizeOperation)
				if err != nil {
					return err
				}
				overlap, err := runRequestSize(ctx, c, id, round, block, clients)
				if err != nil {
					return err
				}
				if clients > 1 {
					gap = errors.Join(gap, requireOverlap(c, fmt.Sprintf("overlap/%d", block), overlap))
				}
			}
			return gap
		}, reg, tags, steps)
	}
}

func runRequestSize(ctx context.Context, c *CaseContext, id string, round, block, clients int) (bool, error) {
	tasks := make([]clientTask, clients)
	for i := range tasks {
		tasks[i] = clientTask{role: i, round: round}
	}
	writes, writeOverlap, err := concurrentIO(ctx, c, id, "write", tasks)
	if err != nil {
		return false, err
	}
	published := time.Now()
	for i, w := range writes {
		for _, other := range writes[:i] {
			if w.Inode == other.Inode || w.Digest == other.Digest {
				return false, &ConsistencyError{Reason: fmt.Sprintf("request %d: client%d reused another client's inode or content", block, i+1)}
			}
		}
		tasks[i].inode = w.Inode
	}
	reads, readOverlap, err := concurrentIO(ctx, c, id, "read", tasks)
	if err != nil {
		return false, err
	}
	for i, r := range reads {
		w := writes[i]
		key := fmt.Sprintf("digest/%d/client%d", block, i+1)
		if r.MD5 != w.MD5 {
			return false, &ConsistencyError{Reason: key + ": MD5 differs after reopen"}
		}
		if err = c.Checks.Digest(key, w.Digest, r.Digest, w.Bytes, r.Bytes); err != nil {
			return false, err
		}
	}
	if clients == 1 {
		return true, nil
	}
	if err = finalConsistencyBarrierAt(ctx, c, fmt.Sprintf("request-%d", block), published); err != nil {
		return false, err
	}
	var verified int64
	for i := 1; i < clients; i++ {
		w := writes[i]
		r := runClientTask(ctx, c, id, fmt.Sprintf("check-client%d", i+1), clientTask{role: 0, round: round, inode: w.Inode}, time.Now())
		if r.err != nil {
			return false, r.err
		}
		if r.Digest != w.Digest || r.MD5 != w.MD5 {
			return false, &ConsistencyError{Reason: fmt.Sprintf("request %d: client1 read different content from client%d", block, i+1)}
		}
		verified++
	}
	return writeOverlap && readOverlap, c.Checks.Length(fmt.Sprintf("peers/%d", block), 2, verified)
}

func validateRequestSize(stage string, t clientTask, v posix.ClientIOEvidence, sizes []int) string {
	if v.Mismatch != "" {
		return v.Mismatch
	}
	if t.round < 0 || t.round >= len(sizes) {
		return "invalid request size round"
	}
	block := sizes[t.round]
	count := max(2, (4<<20)/block)
	end := count * block
	if v.Inode == 0 || t.inode != 0 && v.Inode != t.inode || v.Flags&syscall.O_DIRECT == 0 {
		return "wrong inode or missing O_DIRECT"
	}
	if len(v.Digest) != 64 || len(v.MD5) != 32 {
		return "missing SHA-256 or MD5"
	}
	if _, err := hex.DecodeString(v.Digest + v.MD5); err != nil {
		return "invalid digest"
	}
	writing := stage == "write"
	calls := count
	if !writing {
		calls += 2
	}
	if v.Synced != writing || v.EOF == writing || v.Bytes != int64(end) || len(v.Transfers) != calls {
		return fmt.Sprintf("request %d: incorrect sync, EOF, size or call count", block)
	}
	for i, got := range v.Transfers {
		want := posix.RequestTransfer{Offset: i * block, Requested: block, Returned: block}
		switch i {
		case count:
			want = posix.RequestTransfer{Offset: end - 4096, Requested: max(block, 8192), Returned: 4096}
		case count + 1:
			want = posix.RequestTransfer{Offset: end, Requested: block}
		}
		if got != want {
			return fmt.Sprintf("call %d got %+v want %+v", i, got, want)
		}
	}
	return ""
}
