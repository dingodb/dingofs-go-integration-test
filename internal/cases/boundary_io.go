package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/executor"
)

const (
	ChunkRemoteSize         = boundaryInitial
	ChunkRemoteFirst        = "data.chunk_remote_first"
	SizeBoundaryTransitions = "data.size_boundary_transitions"
	TruncateAppendHandoff   = "data.truncate_append_handoff"
)

func init() {
	registerConsistencyCase(ChunkRemoteFirst, chunkRemoteFirst, func(h Handler, _ ...string) Registration {
		r := sharedRemoteRegistration(readersRegistration(h, "cache.observe"), "remote-fill")
		return withRoleCache(r, "client3", "remote-fill")
	}, []string{"multi-client", "chunk-boundary", "remote-cache"}, []workflowStep{
		{Operation: "预热跨块旧版", Checks: []string{"warm"}},
		{Operation: "覆盖边界并核验同组首读", Checks: []string{"hot", "cold", "cold-cache-path"}},
		{Operation: "截短再扩回并核验两端", Checks: []string{"cut", "regrow"}},
	})
	registerConsistencyCase(SizeBoundaryTransitions, sizeBoundaryTransitions, pairRegistration, []string{"multi-client", "truncate", "zero-fill"}, []workflowStep{
		{Operation: "空文件与单字节往返", Checks: []string{"empty", "one", "clear"}},
		{Operation: "逐级扩展并写入边界标记", Checks: []string{"grow/page", "grow/block", "grow/chunk"}},
		{Operation: "逐级缩短并复查保留前缀", Checks: []string{"shrink/chunk", "shrink/block", "shrink/page", "zero"}},
	})
	registerConsistencyCase(TruncateAppendHandoff, truncateAppendHandoff, func(h Handler, _ ...string) Registration {
		return withCrossClientAccess(pairRegistration(h), CrossClientWrite)
	}, []string{"multi-client", "truncate", "append"}, []workflowStep{
		{Operation: "原写端建立文件", Checks: []string{"original"}},
		{Operation: "对端截断打开并重写", Checks: []string{"rewrite"}},
		{Operation: "原写端重开追加并双端复核", Checks: []string{"append", "owner", "peer"}},
	})
}

type boundaryObserver interface {
	CTOReader
	Stat(context.Context, string) (executor.FileMetadata, executor.OpResult, error)
	ReadAt(context.Context, string, int64, int) ([]byte, executor.OpResult, error)
}

func payloadInode(ctx context.Context, client Client, size int) (uint64, error) {
	r, ok := client.(boundaryObserver)
	if !ok {
		return 0, errors.New("missing boundary observer")
	}
	m, op, e := r.Stat(ctx, "payload")
	if e = operation("stat payload", op, e); e != nil {
		return 0, e
	}
	if m.Inode == 0 || m.Size != int64(size) || m.IsDir || m.IsSymlink {
		return 0, fmt.Errorf("invalid payload inode=%d size=%d want size=%d", m.Inode, m.Size, size)
	}
	return m.Inode, nil
}

// Read through EOF before any stat or positioned probe can refresh the reader.
func verifyBoundaryVersion(ctx context.Context, client Client, inode uint64, want []byte) error {
	r, ok := client.(boundaryObserver)
	if !ok {
		return errors.New("missing first-open digest or boundary probe")
	}
	if err := verifyFirstDigest(ctx, r, want); err != nil {
		return err
	}
	return verifyBoundaryEnd(ctx, client, inode, len(want))
}

func verifyFirstDigest(ctx context.Context, r CTOReader, want []byte) error {
	sum, n, op, e := r.DigestFirstOpen(ctx, "payload")
	if e = exactTransfer("first open", op, e, len(want)); e != nil {
		return e
	}
	expected := fmt.Sprintf("%x", sha256.Sum256(want))
	if n != int64(len(want)) || sum != expected {
		return fmt.Errorf("first open size=%d sha256=%s want %d %s", n, sum, len(want), expected)
	}
	return nil
}

func verifyBoundaryEnd(ctx context.Context, client Client, inode uint64, size int) error {
	r, ok := client.(boundaryObserver)
	if !ok {
		return errors.New("missing boundary probe")
	}
	got, e := payloadInode(ctx, client, size)
	if e != nil {
		return e
	}
	if got != inode {
		return fmt.Errorf("inode changed from %d to %d", inode, got)
	}
	tail, op, e := r.ReadAt(ctx, "payload", int64(size), 1)
	if e = exactTransfer("EOF", op, e, 0); e != nil {
		return e
	}
	if len(tail) != 0 {
		return fmt.Errorf("data beyond EOF at %d", size)
	}
	return nil
}

func publishBoundary(ctx context.Context, c *CaseContext, m executor.FileMutation) error {
	w, ok := c.Client.(CTOMutationClient)
	if !ok {
		return errors.New("missing synchronous publication")
	}
	m.Sync = true
	op, e := w.PublishMutation(ctx, "payload", m)
	return exactTransfer(m.Kind, op, e, len(m.Data))
}

func chunkRemoteFirst(_ context.Context, c *CaseContext, begin workflowBegin) error {
	cold := c.Clients["client3"]
	cache, ok := cold.(CacheClient)
	if !ok || c.CacheEvidence == nil {
		return errors.New("missing cold client cache metrics or evidence sink")
	}
	ctx, e := begin("预热跨块旧版")
	if e != nil {
		return e
	}
	want := bytes.Repeat([]byte{0x39}, int(boundaryInitial))
	if e = publishBaseline(ctx, c.Client, want); e != nil {
		return e
	}
	inode, e := payloadInode(ctx, c.Client, len(want))
	if e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "warm"); e != nil {
		return e
	}
	if e = mutationCheck(c, "warm", verifyBoundaryVersion(ctx, c.Reader, inode, want)); e != nil {
		return e
	}
	ctx, e = begin("覆盖边界并核验同组首读")
	if e != nil {
		return e
	}
	patch := bytes.Repeat([]byte{0xac}, 4096)
	if e = publishBoundary(ctx, c, executor.FileMutation{Kind: "pwrite", Offset: boundary - 1, Data: patch}); e != nil {
		return e
	}
	copy(want[boundary-1:], patch)
	if e = finalConsistencyBarrier(ctx, c, "patch"); e != nil {
		return e
	}
	if e = mutationCheck(c, "hot", verifyBoundaryVersion(ctx, c.Reader, inode, want)); e != nil {
		return e
	}
	reader, ok := cold.(CTOReader)
	if !ok {
		return errors.New("missing cold first-open reader")
	}
	if e = sampleRemoteRead(ctx, cache, c.CacheQuietPeriod, len(want), c.CacheEvidence, func() error {
		if err := verifyFirstDigest(ctx, reader, want); err != nil {
			return mutationCheck(c, "cold", err)
		}
		return nil
	}); e != nil {
		return e
	}
	if e = mutationCheck(c, "cold", verifyBoundaryEnd(ctx, cold, inode, len(want))); e != nil {
		return e
	}
	if c.CacheEvidence.Status == cachepath.Pass {
		if reason := c.CacheEvidence.FirstOpenMeterError(uint64(len(want))); reason != "" {
			c.CacheEvidence.Status, c.CacheEvidence.Reason = cachepath.Inconclusive, reason
		}
	}
	if e = checkRemotePath(c.Checks, "cold-cache-path", c.CacheEvidence); e != nil {
		return e
	}
	ctx, e = begin("截短再扩回并核验两端")
	if e != nil {
		return e
	}
	for _, p := range []struct {
		key  string
		size int64
	}{{"cut", boundary - 1}, {"regrow", boundaryInitial}} {
		if e = publishBoundary(ctx, c, executor.FileMutation{Kind: "truncate", Size: p.size}); e != nil {
			return e
		}
		clear(want[boundary-1:])
		if e = finalConsistencyBarrier(ctx, c, p.key); e != nil {
			return e
		}
		if e = mutationCheck(c, p.key, errors.Join(verifyBoundaryVersion(ctx, c.Reader, inode, want[:p.size]), verifyBoundaryVersion(ctx, cold, inode, want[:p.size]))); e != nil {
			return e
		}
	}
	return nil
}

func sizeBoundaryTransitions(_ context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, e := begin("空文件与单字节往返")
	if e != nil {
		return e
	}
	if e = writeTestFile(ctx, c.Client, "payload", nil); e != nil {
		return e
	}
	inode, e := payloadInode(ctx, c.Client, 0)
	if e != nil {
		return e
	}
	model := make([]byte, boundary+1)
	check := func(phase string, size int) error {
		if err := finalConsistencyBarrier(ctx, c, phase); err != nil {
			return err
		}
		if err := verifyBoundaryVersion(ctx, c.Reader, inode, model[:size]); err != nil {
			return fmt.Errorf("%s size=%d: %w", phase, size, err)
		}
		return nil
	}
	if e = mutationCheck(c, "empty", check("empty", 0)); e != nil {
		return e
	}
	if e = publishBoundary(ctx, c, executor.FileMutation{Kind: "pwrite", Data: []byte{0x51}}); e != nil {
		return e
	}
	model[0] = 0x51
	if e = mutationCheck(c, "one", check("one", 1)); e != nil {
		return e
	}
	resize := func(phase string, size int) error {
		if err := publishBoundary(ctx, c, executor.FileMutation{Kind: "truncate", Size: int64(size)}); err != nil {
			return err
		}
		return check(phase, size)
	}
	model[0] = 0
	if e = mutationCheck(c, "clear", resize("clear", 0)); e != nil {
		return e
	}
	levels := []struct {
		name string
		n    int
	}{{"page", 4096}, {"block", 4 << 20}, {"chunk", 64 << 20}}
	ctx, e = begin("逐级扩展并写入边界标记")
	if e != nil {
		return e
	}
	for i, p := range levels {
		key := "grow/" + p.name
		for size := p.n - 1; size <= p.n+1; size++ {
			if e = resize(fmt.Sprintf("%s/%d", key, size), size); e != nil {
				return mutationCheck(c, key, e)
			}
		}
		// Distinct non-zero markers must survive every subsequent shrink that retains them.
		marker := []byte{byte(i + 1), byte(i + 4), byte(i + 7)}
		if e = publishBoundary(ctx, c, executor.FileMutation{Kind: "pwrite", Offset: int64(p.n - 2), Data: marker}); e != nil {
			return e
		}
		copy(model[p.n-2:], marker)
		if e = mutationCheck(c, key, check(key+"/marker", p.n+1)); e != nil {
			return e
		}
	}
	ctx, e = begin("逐级缩短并复查保留前缀")
	if e != nil {
		return e
	}
	for i := len(levels) - 1; i >= 0; i-- {
		p := levels[i]
		key := "shrink/" + p.name
		start := p.n + 1
		if i == len(levels)-1 {
			start = p.n
		}
		for size := start; size >= p.n-1; size-- {
			if e = resize(fmt.Sprintf("%s/%d", key, size), size); e != nil {
				return mutationCheck(c, key, e)
			}
		}
		if e = c.Checks.Bool(key, true, true); e != nil {
			return e
		}
	}
	return mutationCheck(c, "zero", resize("zero", 0))
}

type peerRewriter interface {
	RewriteSharedSync(context.Context, uint64, []byte) (executor.OpResult, error)
}

func truncateAppendHandoff(_ context.Context, c *CaseContext, begin workflowBegin) error {
	// B (client1) owns the instance and returns to append. A (client2) can only
	// rewrite the verified original inode, and never takes over cleanup.
	peer, ok := c.Reader.(peerRewriter)
	if !ok {
		return errors.New("missing peer O_TRUNC writer")
	}
	ctx, e := begin("原写端建立文件")
	if e != nil {
		return e
	}
	original := bytes.Repeat([]byte{0xd2}, 4096)
	if e = publishBaseline(ctx, c.Client, original); e != nil {
		return e
	}
	inode, e := payloadInode(ctx, c.Client, len(original))
	if e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "original"); e != nil {
		return e
	}
	if e = mutationCheck(c, "original", verifyBoundaryVersion(ctx, c.Reader, inode, original)); e != nil {
		return e
	}
	ctx, e = begin("对端截断打开并重写")
	if e != nil {
		return e
	}
	next := bytes.Repeat([]byte{0x43}, 2048)
	op, e := peer.RewriteSharedSync(ctx, inode, next)
	if e = operation("peer O_TRUNC", op, e); e != nil {
		return e
	}
	if op.Bytes != int64(len(next)) {
		return mutationCheck(c, "rewrite", fmt.Errorf("peer O_TRUNC wrote %d of %d", op.Bytes, len(next)))
	}
	if e = finalConsistencyBarrier(ctx, c, "rewrite"); e != nil {
		return e
	}
	if e = mutationCheck(c, "rewrite", verifyBoundaryVersion(ctx, c.Client, inode, next)); e != nil {
		return e
	}
	ctx, e = begin("原写端重开追加并双端复核")
	if e != nil {
		return e
	}
	tail := bytes.Repeat([]byte{0x9b}, 128)
	if e = mutationCheck(c, "append", publishBoundary(ctx, c, executor.FileMutation{Kind: "append", Data: tail})); e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "append"); e != nil {
		return e
	}
	final := append(next, tail...)
	return errors.Join(mutationCheck(c, "owner", verifyBoundaryVersion(ctx, c.Client, inode, final)), mutationCheck(c, "peer", verifyBoundaryVersion(ctx, c.Reader, inode, final)))
}
