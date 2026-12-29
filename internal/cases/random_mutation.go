package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

const (
	SeededTruncateMix      = "data.seeded_truncate_mix"
	RandomOverwriteRemount = "data.random_overwrite_remount"
	RandomOverwriteDrained = "data.random_overwrite_drained"
)

func init() {
	registerConsistencyCase(SeededTruncateMix, seededTruncateMix, pairRegistration, []string{"multi-client", "random", "truncate", "zero-fill"}, []workflowStep{
		{Operation: "预读随机底稿", Checks: []string{"baseline"}},
		{Operation: "按种子交替修改文件", Checks: []string{"mix/1", "mix/2"}},
		{Operation: "截去已验证补丁再扩回", Checks: []string{"patch", "cut", "regrow"}},
	})
	for _, id := range []string{RandomOverwriteRemount, RandomOverwriteDrained} {
		registerConsistencyCase(id, randomOverwriteRemount, func(h Handler, _ ...string) Registration {
			if id == RandomOverwriteDrained {
				return withRoleCache(pairRegistration(h, "client.remount", "cache.observe"), "client1", "local-read-writeback")
			}
			return pairRegistration(h, "client.remount")
		}, []string{"multi-client", "random", "remount", "fsync"}, []workflowStep{
			{Operation: "建立重挂前的文件模型", Checks: []string{"models"}},
			{Operation: "两档文件反复定位覆盖", Checks: []string{"write/block", "write/chunk"}},
			{Operation: "更换两端挂载和缓存目录", Checks: []string{"restarted"}},
			{Operation: "新读端乱序抽查后全量校验", Checks: []string{"sample/block", "sample/chunk", "digest/block", "digest/chunk"}},
		})
	}
}

// Each permutation contains all four operations, even when the seed changes.
// The model evolves only from the intended operations, never the observed size.
func mixedChanges(seed uint64, initial int) []executor.FileMutation {
	r := rand.New(rand.NewPCG(seed, 31))
	n := initial
	var plan []executor.FileMutation
	for round := 0; round < 2; round++ {
		for _, kind := range r.Perm(4) {
			m := executor.FileMutation{Sync: true}
			switch kind {
			case 0:
				n = n/2 + r.IntN(n/2)
				m.Kind, m.Size = "truncate", int64(n)
			case 1:
				n += 1 + r.IntN(8192)
				m.Kind, m.Size = "truncate", int64(n)
			case 2, 3:
				length := 1 + r.IntN(4096)
				off := r.IntN(n - length + 1)
				if kind == 3 {
					off = n + 1 + r.IntN(4096)
				}
				m.Kind, m.Offset = "pwrite", int64(off)
				m.Data = bytes.Repeat([]byte{byte(0x91 + len(plan))}, length)
				n = max(n, off+length)
			}
			plan = append(plan, m)
		}
	}
	return plan
}

func nextBytes(b []byte, m executor.FileMutation) []byte {
	size := int(m.Size)
	if m.Kind == "pwrite" {
		size = max(len(b), int(m.Offset)+len(m.Data))
	}
	if size > len(b) {
		b = append(b, make([]byte, size-len(b))...)
	} else {
		b = b[:size]
	}
	if m.Kind == "pwrite" {
		copy(b[m.Offset:], m.Data)
	}
	return b
}

func seededTruncateMix(_ context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, err := begin("预读随机底稿")
	if err != nil {
		return err
	}
	const initial = 64 << 10
	model, err := check.Payload(c.Seed, "payload", 1, 0, initial)
	if err != nil {
		return err
	}
	if err = publishBaseline(ctx, c.Client, model); err != nil {
		return err
	}
	inode, err := payloadInode(ctx, c.Client, initial)
	if err != nil {
		return err
	}
	verify := func(phase string) error {
		if e := finalConsistencyBarrier(ctx, c, phase); e != nil {
			return e
		}
		return verifyBoundaryVersion(ctx, c.Reader, inode, model)
	}
	if err = mutationCheck(c, "baseline", verify("baseline")); err != nil {
		return err
	}
	apply := func(phase string, m executor.FileMutation) error {
		if e := publishBoundary(ctx, c, m); e != nil {
			return e
		}
		model = nextBytes(model, m)
		if e := verify(phase); e != nil {
			return fmt.Errorf("%s seed=%d %s offset=%d count=%d size=%d: %w", phase, c.Seed, m.Kind, m.Offset, len(m.Data), len(model), e)
		}
		return nil
	}
	ctx, err = begin("按种子交替修改文件")
	if err != nil {
		return err
	}
	for i, m := range mixedChanges(c.Seed, initial) {
		key := fmt.Sprintf("mix/%d", 1+i/4)
		if err = apply(fmt.Sprintf("%s/%d", key, 1+i%4), m); err != nil {
			return mutationCheck(c, key, err)
		}
		if i%4 == 3 {
			if err = c.Checks.Bool(key, true, true); err != nil {
				return err
			}
		}
	}
	ctx, err = begin("截去已验证补丁再扩回")
	if err != nil {
		return err
	}
	n := int64(len(model))
	cut := n - 4096
	for _, p := range []struct {
		key string
		m   executor.FileMutation
	}{
		{"patch", executor.FileMutation{Kind: "pwrite", Offset: cut, Data: bytes.Repeat([]byte{0xe7}, 4096)}},
		{"cut", executor.FileMutation{Kind: "truncate", Size: cut}},
		{"regrow", executor.FileMutation{Kind: "truncate", Size: n}},
	} {
		if err = mutationCheck(c, p.key, apply(p.key, p.m)); err != nil {
			return err
		}
	}
	return nil
}

type remountModel struct {
	ExpectedFile
	base, want []byte
	patches    []executor.FileMutation
	probes     []int
}

func overwriteModel(seed uint64, name string, size int) (remountModel, error) {
	base, err := check.Payload(seed, name, 1, 0, size)
	if err != nil {
		return remountModel{}, err
	}
	model := remountModel{ExpectedFile: ExpectedFile{Name: name, Size: int64(size)}, base: base, want: bytes.Clone(base)}
	r := rand.New(rand.NewPCG(seed, uint64(size)))
	blocks := (size - 1) / 4096
	hot := r.IntN(blocks-1) * 4096
	for i := 0; i < 12; i++ {
		off := r.IntN(blocks) * 4096
		switch i {
		case 0, 5, 10:
			off = hot
		case 3, 11:
			off = size - 4096
		}
		data, e := check.Payload(seed, name, uint64(i+2), uint64(off), 4096)
		if e != nil {
			return remountModel{}, e
		}
		model.patches = append(model.patches, executor.FileMutation{Kind: "pwrite", Offset: int64(off), Data: data, Sync: true})
		copy(model.want[off:], data)
	}
	model.SHA256 = fmt.Sprintf("%x", sha256.Sum256(model.want))
	// Cover a rewritten block, the last byte, the final patch and its left guard.
	model.probes = []int{hot, size - 1, size - 4096, size - 4097}
	for range 8 {
		model.probes = append(model.probes, r.IntN(size-4095))
	}
	r.Shuffle(len(model.probes), func(i, j int) { model.probes[i], model.probes[j] = model.probes[j], model.probes[i] })
	return model, nil
}

func (m remountModel) sample(ctx context.Context, r boundaryObserver) error {
	for _, off := range m.probes {
		n := min(4096, len(m.want)-off)
		data, op, e := r.ReadAt(ctx, m.Name, int64(off), n)
		if e = exactTransfer(m.Name, op, e, n); e != nil {
			return e
		}
		if !bytes.Equal(data, m.want[off:off+n]) {
			return fmt.Errorf("%s wrong bytes at %d length %d", m.Name, off, n)
		}
	}
	return nil
}

func (m remountModel) verify(ctx context.Context, r boundaryObserver) error {
	digest, n, op, e := r.DigestFirstOpen(ctx, m.Name)
	if e = exactTransfer(m.Name, op, e, len(m.want)); e != nil {
		return e
	}
	if digest != m.SHA256 || n != m.Size {
		return fmt.Errorf("%s size=%d sha256=%s want %d %s", m.Name, n, digest, m.Size, m.SHA256)
	}
	info, op, e := r.Stat(ctx, m.Name)
	if e = operation("stat "+m.Name, op, e); e != nil {
		return e
	}
	if info.Inode == 0 || info.IsDir || info.IsSymlink || info.Size != m.Size {
		return fmt.Errorf("%s invalid remounted metadata", m.Name)
	}
	tail, op, e := r.ReadAt(ctx, m.Name, m.Size, 1)
	if e = exactTransfer(m.Name+" EOF", op, e, 0); e != nil {
		return e
	}
	if len(tail) > 0 {
		return fmt.Errorf("%s extra data after EOF", m.Name)
	}
	return nil
}

func randomOverwriteRemount(_ context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, err := begin("建立重挂前的文件模型")
	if err != nil {
		return err
	}
	writer, ok := c.Client.(SyncClient)
	mutator, canPatch := c.Client.(CTOMutationClient)
	if !ok || !canPatch || c.RemountFiles == nil || c.PrepareRecovery == nil {
		return errors.New("random remount requires a managed synchronous writer and manifest restart")
	}
	var files []remountModel
	var claims []ExpectedFile
	for _, item := range []struct {
		name string
		size int
	}{{"block", 4<<20 + 1}, {"chunk", 64<<20 + 1}} {
		f, e := overwriteModel(c.Seed, item.name, item.size)
		if e != nil {
			return e
		}
		files = append(files, f)
		claims = append(claims, f.ExpectedFile)
	}
	// Prepare the ownership marker before the workload, so closing the final
	// patch can lead straight into a normal restart without a verification read.
	if err = c.PrepareRecovery(ctx); err != nil {
		return err
	}
	if err = c.Checks.Bool("models", true, claims[0].SHA256 != claims[1].SHA256); err != nil {
		return err
	}
	ctx, err = begin("两档文件反复定位覆盖")
	if err != nil {
		return err
	}
	for _, f := range files {
		if err = writeStageVersion(ctx, writer, f.Name, f.base); err != nil {
			return err
		}
		for i, m := range f.patches {
			op, e := mutator.PublishMutation(ctx, f.Name, m)
			if e = exactTransfer(f.Name, op, e, len(m.Data)); e != nil {
				return fmt.Errorf("patch %d offset %d: %w", i, m.Offset, e)
			}
		}
		if err = c.Checks.Bool("write/"+f.Name, true, true); err != nil {
			return err
		}
	}
	ctx, err = begin("更换两端挂载和缓存目录")
	if err != nil {
		return err
	}
	reader, changed, err := c.RemountFiles(ctx, claims)
	if err != nil {
		return err
	}
	r, ok := reader.(boundaryObserver)
	if !changed || !ok {
		return &InconclusiveError{Reason: "missing replacement mounts or fresh reader"}
	}
	if err = c.Checks.Bool("restarted", true, changed); err != nil {
		return err
	}
	ctx, err = begin("新读端乱序抽查后全量校验")
	if err != nil {
		return err
	}
	for _, f := range files {
		if err = mutationCheck(c, "sample/"+f.Name, f.sample(ctx, r)); err != nil {
			return err
		}
	}
	for _, f := range files {
		if err = mutationCheck(c, "digest/"+f.Name, f.verify(ctx, r)); err != nil {
			return err
		}
	}
	return nil
}
