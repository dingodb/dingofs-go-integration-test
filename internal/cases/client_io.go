package cases

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"syscall"
	"time"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func init() {
	for _, id := range []string{posix.RandomHot, posix.RandomCold, posix.RandomQuiet} {
		registerConsistencyCase(id, func(_ context.Context, c *CaseContext, begin workflowBegin) error {
			return randomReopen(c, begin, id)
		}, pairRegistration, []string{"multi-client", "data", "close-to-open"}, []workflowStep{
			{Operation: "建立四份旧版", Checks: []string{"baseline"}},
			{Operation: "逐文件发布并执行首读策略", Checks: []string{"published", "first"}},
			{Operation: "到期重开逐块核验", Checks: []string{"final"}},
		})
	}
	for _, id := range []string{posix.MixedFiles, posix.MixedRanges} {
		registerConsistencyCase(id, func(_ context.Context, c *CaseContext, begin workflowBegin) error {
			return mixedClients(c, begin, id)
		}, peerAndCold, []string{"multi-client", "data"}, []workflowStep{
			{Operation: "准备混合读写文件", Checks: []string{"prepared"}},
			{Operation: "同步放行三个客户端", Checks: []string{"transfers"}},
			{Operation: "到期复查内容和并发证据", Checks: []string{"final", "overlap"}},
		})
	}
	registerConsistencyCase(posix.RotateDirect, rotateDirect, peerAndCold, []string{"multi-client", "data"}, []workflowStep{
		{Operation: "三端轮换写独立文件", Checks: []string{"separate", "separate-overlap"}},
		{Operation: "三端轮换覆盖同一文件", Checks: []string{"shared", "shared-overlap"}},
	})
}

type clientIO interface {
	RunClientIO(context.Context, string, posix.ClientIORequest, time.Time) (posix.ClientIOEvidence, *executor.OperationTiming, executor.OpResult, error)
}

type clientTask struct {
	role, round int
	inode       uint64
}

type clientResult struct {
	posix.ClientIOEvidence
	timing *executor.OperationTiming
	errno  int
	err    error
}

func runClientTask(ctx context.Context, c *CaseContext, id, stage string, task clientTask, origin time.Time) clientResult {
	role := fmt.Sprintf("client%d", task.role+1)
	target := c.Clients[role]
	if task.role == 0 && posix.IsSingleClientIO(id) {
		target = c.Client
	}
	peer, ok := target.(clientIO)
	if !ok {
		return clientResult{err: fmt.Errorf("%s has no client I/O capability", role)}
	}
	q := posix.ClientIORequest{Stage: stage, Round: task.round, Seed: c.Seed, Inode: task.inode}
	v, timing, op, err := peer.RunClientIO(ctx, id, q, origin)
	r := clientResult{ClientIOEvidence: v, timing: timing, errno: op.Errno}
	label := fmt.Sprintf("%s %s %s round=%d seed=%d", id, role, stage, task.round, c.Seed)
	if stage == "first" && err == nil && op.Errno != 0 {
		return r // A failed early open is diagnostic under final-consistency.
	}
	if err == nil && posix.IsRangeIO(id) {
		direct := id == posix.DirectBuffered && task.role == 0 && (v.FailedCall == "open" || v.FailedCall == "pread" || v.FailedCall == "pwrite")
		alloc := stage == "allocate" && v.FailedCall == "fallocate"
		mapped := posix.IsMappedIO(id) && (v.FailedCall == "mmap" || v.FailedCall == "msync")
		if mapped && op.Errno == int(syscall.ENODEV) || (direct || alloc || mapped) && (op.Errno == int(syscall.EOPNOTSUPP) || op.Errno == int(syscall.ENOSYS) || direct && op.Errno == int(syscall.EINVAL)) {
			r.err = &UnsupportedIOError{label + " " + v.FailedCall, op.Errno}
			return r
		}
	}
	if r.err = operation(label, op, err); r.err != nil {
		return r
	}
	if v.Bytes != op.Bytes {
		r.err = errors.New("client I/O byte count differs from operation result")
		return r
	}
	if reason := validateClientIO(id, stage, task, v, c.Seed); reason != "" {
		r.err = &ConsistencyError{Reason: label + ": " + reason}
	}
	return r
}

func validateClientIO(id, stage string, t clientTask, v posix.ClientIOEvidence, seed uint64) string {
	if posix.IsMappedIO(id) {
		return validateMappedIO(id, stage, t, v, seed)
	}
	if posix.IsRangeIO(id) {
		return validateRangeIO(id, stage, t, v, seed)
	}
	if posix.IsFilePattern(id) {
		return validatePattern(id, stage, t, v, seed)
	}
	if sizes := posix.RequestSizes(id); sizes != nil {
		return validateRequestSize(stage, t, v, sizes)
	}
	if stage == "first" {
		if len(v.Versions) != ioBlocks || !basicBlockOrder(v.Reads, true) || v.Mismatch == "" && len(v.Digest) != 64 {
			return "missing first-open evidence"
		}
		return ""
	}
	if v.Mismatch != "" {
		return v.Mismatch
	}
	if !(id == posix.MixedRanges && stage == "concurrent") && len(v.Digest) != 64 {
		return "missing SHA-256"
	}
	if v.Inode == 0 || t.inode != 0 && v.Inode != t.inode {
		return "unexpected inode"
	}
	if posix.IsRandomReopen(id) {
		if v.Bytes != ioSize {
			return "wrong random I/O length"
		}
		if stage == "baseline" || stage == "publish" {
			if !basicBlockOrder(v.Writes, stage == "publish" && t.round%2 == 1) || v.Synced != (stage == "baseline" || t.round >= 2) {
				return "incorrect write order or publication boundary"
			}
		} else {
			version := "N"
			if stage == "warm" {
				version = "O"
			}
			if !v.EOF || !basicBlockOrder(v.Reads, true) || v.Versions != strings.Repeat(version, ioBlocks) || len(v.Digest) != 64 {
				return "wrong generation, coverage or EOF"
			}
		}
		return ""
	}
	const block = 1 << 20
	if id == posix.MixedRanges && stage == "concurrent" {
		if !v.Synced || v.Bytes != 32*block || len(v.Writes) != 16 || len(v.Reads) != 16 {
			return "incomplete partition transfer"
		}
		var seen [16]bool
		for n, off := range v.Writes {
			i := off / (3 * block)
			if off < 0 || i >= 16 || seen[i] || off != (3*i+t.role)*block || v.Reads[n] != (48+i)*block {
				return "wrong partition or guard offset"
			}
			seen[i] = true
		}
		return ""
	}
	count := 64
	if id == posix.MixedFiles {
		count = 8
	}
	if id != posix.MixedRanges && v.Flags&syscall.O_DIRECT == 0 {
		return "missing O_DIRECT"
	}
	writing := stage == "prepare" || stage == "publish" || stage == "concurrent" && t.role == 2
	offsets := v.Reads
	if writing {
		if !v.Synced || len(v.Reads) != 0 {
			return "unconfirmed write"
		}
		offsets = v.Writes
	} else if !v.EOF || len(v.Digest) != 64 || len(v.Writes) != 0 {
		return "missing readback digest or EOF"
	}
	if len(offsets) != count || v.Bytes != int64(count*block) {
		return "wrong transfer length"
	}
	for i, off := range offsets {
		if off != i*block {
			return "unexpected block offset"
		}
	}
	return ""
}

// Compare only elapsed request times from a shared controller clock. Helper
// wall clocks cannot demonstrate overlap between hosts.
func commonInterval(origin time.Time, results []clientResult) bool {
	var start, end time.Duration
	for i, r := range results {
		t := r.timing
		if t == nil || t.Helper == nil || !t.Helper.OperationExecuted || t.Helper.OperationDuration <= 0 ||
			t.PhaseOriginUnixNano != origin.UnixNano() || t.StartedElapsed < 0 || t.Duration <= 0 || t.CompletedElapsed-t.StartedElapsed != t.Duration {
			return false
		}
		start = max(start, t.StartedElapsed)
		if i == 0 || end > t.CompletedElapsed {
			end = t.CompletedElapsed
		}
	}
	return len(results) >= 2 && start < end
}

func concurrentIO(ctx context.Context, c *CaseContext, id, stage string, tasks []clientTask) ([]clientResult, bool, error) {
	out := make([]clientResult, len(tasks))
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	var origin time.Time
	for i, task := range tasks {
		ready.Add(1)
		done.Add(1)
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			out[i] = runClientTask(ctx, c, id, stage, task, origin)
		}()
	}
	ready.Wait()
	origin = time.Now()
	close(start)
	done.Wait()
	var err error
	for _, r := range out {
		err = errors.Join(err, r.err)
	}
	return out, commonInterval(origin, out), err
}

func mixedClients(c *CaseContext, begin workflowBegin, id string) error {
	ctx, err := begin("准备混合读写文件")
	if err != nil {
		return err
	}
	var digests [3]string
	tasks := []clientTask{{role: 0}, {role: 1}, {role: 2}}
	if id == posix.MixedFiles {
		for i := range tasks {
			tasks[i].round = i
			if i == 2 {
				continue
			}
			v := runClientTask(ctx, c, id, "prepare", tasks[i], time.Now())
			if v.err != nil {
				return v.err
			}
			tasks[i].inode = v.Inode
			digests[i] = v.Digest
		}
	} else {
		v := runClientTask(ctx, c, id, "prepare", tasks[0], time.Now())
		if v.err != nil {
			return v.err
		}
		for i := range tasks {
			tasks[i].inode = v.Inode
		}
	}
	if err = c.Checks.Bool("prepared", true, tasks[0].inode != 0 && tasks[1].inode != 0); err != nil {
		return err
	}
	if err = finalConsistencyBarrier(ctx, c, "mixed-baseline"); err != nil {
		return err
	}
	ctx, err = begin("同步放行三个客户端")
	if err != nil {
		return err
	}
	out, overlap, err := concurrentIO(ctx, c, id, "concurrent", tasks)
	if err != nil {
		return err
	}
	if id == posix.MixedFiles {
		if out[0].Digest != digests[0] || out[1].Digest != digests[1] {
			return c.Checks.Bool("transfers", true, false)
		}
		digests[2] = out[2].Digest
	}
	if err = c.Checks.Length("transfers", 3, int64(len(out))); err != nil {
		return err
	}
	ctx, err = begin("到期复查内容和并发证据")
	if err != nil {
		return err
	}
	if err = finalConsistencyBarrier(ctx, c, "mixed-published"); err != nil {
		return err
	}
	if id == posix.MixedFiles {
		a, b, d := out[0].Inode, out[1].Inode, out[2].Inode
		if a == b || b == d || a == d {
			return c.Checks.Bool("final", true, false)
		}
		tasks = []clientTask{{0, 0, a}, {0, 1, b}, {0, 2, d}, {2, 2, d}}
	}
	for _, task := range tasks {
		v := runClientTask(ctx, c, id, "verify", task, time.Now())
		if v.err != nil {
			return v.err
		}
		if digests[task.round] == "" {
			digests[task.round] = v.Digest
		}
		if v.Digest != digests[task.round] {
			return c.Checks.Bool("final", true, false)
		}
	}
	if err = c.Checks.Bool("final", true, true); err != nil {
		return err
	}
	return requireOverlap(c, "overlap", overlap)
}

func rotateDirect(_ context.Context, c *CaseContext, begin workflowBegin) error {
	var gap error
	for group, operation := range []string{"三端轮换写独立文件", "三端轮换覆盖同一文件"} {
		ctx, err := begin(operation)
		if err != nil {
			return err
		}
		key := []string{"separate", "shared"}[group]
		overlap := true
		var inode uint64
		for actor := range 3 {
			round := group*3 + actor
			if group == 0 {
				inode = 0
			}
			w := runClientTask(ctx, c, posix.RotateDirect, "publish", clientTask{actor, round, inode}, time.Now())
			if w.err != nil {
				return w.err
			}
			inode = w.Inode
			if err = finalConsistencyBarrier(ctx, c, fmt.Sprintf("rotate-%d", round)); err != nil {
				return err
			}
			readers := []clientTask{{(actor + 1) % 3, round, inode}, {(actor + 2) % 3, round, inode}}
			v, hit, err := concurrentIO(ctx, c, posix.RotateDirect, "verify", readers)
			if err != nil {
				return err
			}
			if v[0].Digest != w.Digest || v[1].Digest != w.Digest {
				return c.Checks.Bool(key, true, false)
			}
			overlap = overlap && hit
		}
		if err = c.Checks.Bool(key, true, true); err != nil {
			return err
		}
		gap = errors.Join(gap, requireOverlap(c, key+"-overlap", overlap))
	}
	return gap
}

func randomReopen(c *CaseContext, begin workflowBegin, id string) error {
	ctx, err := begin("建立四份旧版")
	if err != nil {
		return err
	}
	if c.Observations == nil {
		return errors.New("missing random read observation sink")
	}
	var files [4]clientTask
	var digests [4]string
	for i := range files {
		a := runClientTask(ctx, c, id, "baseline", clientTask{round: i}, time.Now())
		if a.err != nil {
			return a.err
		}
		files[i] = clientTask{1, i, a.Inode}
		digests[i] = a.Digest
	}
	if err = finalConsistencyBarrier(ctx, c, "io-baseline"); err != nil {
		return err
	}
	if id != posix.RandomCold {
		for _, b := range files {
			v := runClientTask(ctx, c, id, "warm", b, time.Now())
			if v.err != nil {
				return v.err
			}
			if v.Digest != digests[b.round] {
				return c.Checks.Bool("baseline", true, false)
			}
		}
	}
	if err = c.Checks.Bool("baseline", true, true); err != nil {
		return err
	}
	ctx, err = begin("逐文件发布并执行首读策略")
	if err != nil {
		return err
	}
	window, err := c.observationWindow("io-reopen")
	if err != nil {
		return err
	}
	var starts [4]time.Time
	var gap error
	read := func(ctx context.Context, stage string, b clientTask) error {
		start := starts[b.round]
		before := time.Since(start)
		r := runClientTask(ctx, c, id, stage, b, start)
		o := report.VisibilityObservation{Phase: fmt.Sprintf("random/%d/%s", b.round, stage), Attempt: 1, PhaseStartedUnixNano: start.UnixNano(), RoundStartedElapsed: before, Elapsed: time.Since(start), Errno: r.errno, Length: int(r.Bytes), Digest: r.Digest}
		if r.Mismatch != "" {
			o.PathMismatches = []string{r.Mismatch}
		}
		*c.Observations = append(*c.Observations, o)
		if stage == "final" && r.err == nil && r.Digest != digests[b.round] {
			return c.Checks.Bool("final", true, false)
		}
		if stage == "first" && (r.timing == nil || r.timing.PhaseOriginUnixNano != start.UnixNano() || r.timing.StartedElapsed < 0 || r.timing.StartedElapsed >= window) {
			gap = &InconclusiveError{Reason: "first random read missed the consistency window"}
		}
		return r.err
	}
	for i, b := range files {
		a := runClientTask(ctx, c, id, "publish", clientTask{0, i, b.inode}, time.Now())
		starts[i] = time.Now()
		if a.err != nil {
			return a.err
		}
		if digests[i] == a.Digest {
			return c.Checks.Bool("published", true, false)
		}
		digests[i] = a.Digest
		if id != posix.RandomQuiet {
			if err = read(ctx, "first", b); err != nil {
				return err
			}
		}
	}
	if err = c.Checks.Bool("published", true, true); err != nil {
		return err
	}
	if gap == nil {
		if err = c.Checks.Bool("first", true, true); err != nil {
			return err
		}
	}
	ctx, err = begin("到期重开逐块核验")
	if err != nil {
		return err
	}
	for i, b := range files {
		if err = finalConsistencyBarrierAt(ctx, c, "io-reopen", starts[i]); err != nil {
			return err
		}
		if err = read(ctx, "final", b); err != nil {
			return err
		}
	}
	return errors.Join(gap, c.Checks.Bool("final", true, true))
}
func requireOverlap(c *CaseContext, key string, hit bool) error {
	if !hit {
		return &InconclusiveError{Reason: key + ": no overlapping requests observed"}
	}
	return c.Checks.Bool(key, true, true)
}
