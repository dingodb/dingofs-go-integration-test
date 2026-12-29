package cases

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"syscall"
	"time"

	"dingofs-test/internal/drivers/posix"
)

const (
	randomPatternOp = "随机写后顺序读回"
	directPatternOp = "并行顺序直接读写"
)

func init() {
	for _, id := range []string{posix.RandomWriteSequentialRead, posix.RandomWritePeerRead, posix.ParallelFilesSingle, posix.ParallelFilesTriple} {
		reg, tags := singleRegistration, []string{"filesystem", "data"}
		switch id {
		case posix.RandomWritePeerRead:
			reg, tags = pairRegistration, []string{"multi-client", "data"}
		case posix.ParallelFilesTriple:
			reg, tags = peerAndCold, []string{"multi-client", "data"}
		}
		steps := []workflowStep{{Operation: randomPatternOp, Checks: []string{"random/write", "random/read"}}}
		if id == posix.ParallelFilesSingle || id == posix.ParallelFilesTriple {
			steps[0].Checks = append(steps[0].Checks, "random/shuffled", "random/overlap")
			steps = append(steps, workflowStep{Operation: directPatternOp, Checks: []string{"direct/write", "direct/read", "direct/overlap"}})
		}
		registerConsistencyCase(id, func(_ context.Context, c *CaseContext, begin workflowBegin) error {
			var gap error
			for round, step := range steps {
				ctx, err := begin(step.Operation)
				if err != nil {
					return err
				}
				key := "random"
				if round == 1 {
					key = "direct"
				}
				overlap, err := runPatternRound(ctx, c, id, round, key)
				if err != nil {
					return err
				}
				if len(steps) > 1 {
					gap = errors.Join(gap, requireOverlap(c, key+"/overlap", overlap))
				}
			}
			return gap
		}, reg, tags, steps)
	}
}

const patternFileBytes = 8 << 20

// The single-mount case returns three workers in one frame. The other
// cases use one worker per helper, including the independent peer reader.
func validatePattern(id, stage string, t clientTask, v posix.ClientIOEvidence, seed uint64) string {
	if v.Mismatch != "" {
		return v.Mismatch
	}
	if id == posix.ParallelFilesSingle {
		if len(v.Workers) != 3 || v.Bytes != 3*patternFileBytes {
			return "missing single-mount workers or bytes"
		}
		for i, w := range v.Workers {
			if reason := validatePatternFile(stage, t, w, seed, i); reason != "" {
				return fmt.Sprintf("worker %d: %s", i+1, reason)
			}
		}
		return ""
	}
	index := t.role
	switch {
	case id == posix.RandomWritePeerRead:
		index = 0
	case stage == "check-client2":
		index = 1
	case stage == "check-client3":
		index = 2
	}
	return validatePatternFile(stage, t, v, seed, index)
}

func validatePatternFile(stage string, t clientTask, v posix.ClientIOEvidence, seed uint64, index int) string {
	if v.Mismatch != "" {
		return v.Mismatch
	}
	if len(v.Workers) != 0 || v.Bytes != patternFileBytes || v.Inode == 0 || t.inode != 0 && t.inode != v.Inode {
		return "invalid file length or inode"
	}
	if (v.Flags&syscall.O_DIRECT != 0) != (t.round == 1) {
		return "wrong buffered/direct mode"
	}
	if len(v.MD5) != 32 || len(v.Digest) != 64 {
		return "missing SHA-256 or MD5"
	}
	if _, err := hex.DecodeString(v.Digest + v.MD5); err != nil {
		return "invalid file digest"
	}
	writing := stage == "write"
	if v.Synced != writing || v.EOF == writing {
		return "missing sync or EOF"
	}
	offsets, other := v.Reads, v.Writes
	if writing {
		offsets, other = v.Writes, v.Reads
	}
	block := 4096
	if t.round == 1 {
		block = 1 << 20
	}
	count := patternFileBytes / block
	if len(offsets) != count || len(other) != 0 {
		return "wrong number or direction of requests"
	}
	var order []int
	if t.round == 0 && (writing || stage == "shuffled") {
		stream := int64(posix.PatternSeed(seed, index))
		if !writing {
			stream++
		}
		order = rand.New(rand.NewSource(stream)).Perm(count)
	}
	for i, off := range offsets {
		want := i * block
		if order != nil {
			want = order[i] * block
		}
		if off != want {
			return fmt.Sprintf("request %d offset %d want %d", i, off, want)
		}
	}
	return ""
}

func patternPhase(ctx context.Context, c *CaseContext, id, stage string, tasks []clientTask) ([]posix.ClientIOEvidence, bool, error) {
	results, overlap, err := concurrentIO(ctx, c, id, stage, tasks)
	if err != nil {
		return nil, false, err
	}
	if id == posix.ParallelFilesSingle {
		files := results[0].Workers
		var start, end time.Duration
		for i, w := range files {
			if w.Started < 0 || w.Completed <= w.Started {
				return files, false, nil
			}
			start = max(start, w.Started)
			if i == 0 || w.Completed < end {
				end = w.Completed
			}
		}
		return files, start < end, nil
	}
	files := make([]posix.ClientIOEvidence, len(results))
	for i, r := range results {
		files[i] = r.ClientIOEvidence
	}
	return files, overlap, nil
}

func runPatternRound(ctx context.Context, c *CaseContext, id string, round int, key string) (bool, error) {
	tasks := []clientTask{{round: round}}
	if id == posix.ParallelFilesTriple {
		tasks = append(tasks, clientTask{role: 1, round: round}, clientTask{role: 2, round: round})
	}
	writes, overlap, err := patternPhase(ctx, c, id, "write", tasks)
	if err != nil {
		return false, err
	}
	published := time.Now()
	for i, w := range writes {
		for _, prev := range writes[:i] {
			if w.Inode == prev.Inode || w.Digest == prev.Digest || round == 0 && slices.Equal(w.Writes, prev.Writes) {
				return false, &ConsistencyError{Reason: fmt.Sprintf("%s file %d reused another worker's inode, data or random order", key, i+1)}
			}
		}
	}
	if err = c.Checks.Length(key+"/write", int64(len(writes)*patternFileBytes), patternBytes(writes)); err != nil {
		return false, err
	}
	if id != posix.ParallelFilesSingle {
		for i := range tasks {
			tasks[i].inode = writes[i].Inode
		}
	}
	if id == posix.RandomWritePeerRead {
		tasks[0].role = 1
		if err = finalConsistencyBarrierAt(ctx, c, "pattern-peer", published); err != nil {
			return false, err
		}
	}
	stages := []string{"read"}
	if round == 0 && len(writes) > 1 {
		stages = append(stages, "shuffled")
	}
	for _, stage := range stages {
		reads, hit, err := patternPhase(ctx, c, id, stage, tasks)
		if err != nil {
			return false, err
		}
		overlap = overlap && hit
		for i, r := range reads {
			w := writes[i]
			if r.Inode != w.Inode || r.Digest != w.Digest || r.MD5 != w.MD5 || stage == "shuffled" && slices.Equal(r.Reads, w.Writes) {
				return false, &ConsistencyError{Reason: fmt.Sprintf("%s/%s file %d: inode, digest or permutation mismatch", key, stage, i+1)}
			}
		}
		if err = c.Checks.Length(key+"/"+stage, patternBytes(writes), patternBytes(reads)); err != nil {
			return false, err
		}
	}
	if id == posix.ParallelFilesTriple {
		if err = finalConsistencyBarrierAt(ctx, c, key+"-peers", published); err != nil {
			return false, err
		}
		for i, w := range writes[1:] {
			r := runClientTask(ctx, c, id, fmt.Sprintf("check-client%d", i+2), clientTask{round: round, inode: w.Inode}, time.Now())
			if r.err != nil {
				return false, r.err
			}
			if r.Digest != w.Digest || r.MD5 != w.MD5 {
				return false, &ConsistencyError{Reason: fmt.Sprintf("%s client%d file changed on peer read", key, i+2)}
			}
		}
	}
	return overlap, nil
}

func patternBytes(files []posix.ClientIOEvidence) int64 {
	var n int64
	for _, v := range files {
		n += v.Bytes
	}
	return n
}
