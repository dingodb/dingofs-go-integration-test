package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"syscall"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

type mutationActor interface {
	publicationClient
	MetadataProbe(context.Context, string, string, string, uint64) (executor.OpResult, error)
}

func verifyNamespaceNames(ctx context.Context, r publicationClient, path string, want ...string) error {
	var got []string
	var op executor.OpResult
	var err error
	if path == "" {
		got, op, err = r.ReadDir(ctx)
	} else {
		got, op, err = r.ReadDirAt(ctx, path)
	}
	if err = operation("list "+path, op, err); err != nil {
		return err
	}
	if !slices.Equal(got, want) {
		return fmt.Errorf("listing %q: expected %v, got %v", path, want, got)
	}
	return nil
}
func missingName(ctx context.Context, r publicationClient, path string) error {
	_, st, e := r.Stat(ctx, path)
	if e != nil {
		return e
	}
	b, op, e := r.ReadFile(ctx, path)
	if e != nil {
		return e
	}
	if st.Errno != int(syscall.ENOENT) || op.Errno != int(syscall.ENOENT) || len(b) != 0 || op.Bytes != 0 {
		return fmt.Errorf("expected missing %s, stat=%d read=%+v", path, st.Errno, op)
	}
	return nil
}

type expectedLeaf struct {
	ino  uint64
	data []byte
}

func (x expectedLeaf) verify(ctx context.Context, r publicationClient, path string) error {
	m, op, e := r.Stat(ctx, path)
	if e = operation("stat "+path, op, e); e != nil {
		return e
	}
	if m.Inode != x.ino || x.ino == 0 || m.IsDir || m.IsSymlink || m.Nlink != 1 || m.Size != int64(len(x.data)) {
		return fmt.Errorf("%s expected inode=%d size=%d, got %+v", path, x.ino, len(x.data), m)
	}
	b, op, e := r.ReadFile(ctx, path)
	if e = operation("read "+path, op, e); e != nil {
		return e
	}
	if !bytes.Equal(b, x.data) || op.Bytes != int64(len(x.data)) {
		return fmt.Errorf("incorrect bytes at %s inode=%d", path, x.ino)
	}
	return nil
}

func mutationCheck(c *CaseContext, key string, e error) error {
	return errors.Join(c.Checks.Bool(key, true, e == nil), e)
}

// Missing contention is a gap in the experiment. Do not write a failed
// product assertion: the ledger gives a recorded failure precedence.
func requireOverlap(c *CaseContext, key string, hit bool) error {
	if !hit {
		return &InconclusiveError{Reason: key + ": no overlapping requests observed"}
	}
	return c.Checks.Bool(key, true, true)
}

type namespaceCall func() (executor.OpResult, error)

func compete(a, b namespaceCall) (executor.OpResult, executor.OpResult, bool, error) {
	ready, start, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var first executor.OpResult
	var err error
	var from, to time.Time
	go func() {
		close(ready)
		<-start
		from = time.Now()
		first, err = a()
		to = time.Now()
		close(done)
	}()
	<-ready
	close(start)
	begin := time.Now()
	second, e := b()
	end := time.Now()
	<-done
	return first, second, from.Before(end) && begin.Before(to), errors.Join(err, e)
}

func verifyRace(ctx context.Context, c *CaseContext, key string, leaves map[string]expectedLeaf, absent []string) error {
	published := time.Now()
	roles := []string{"client1", "client2", "client3"}
	if c.caseID == "meta.rename_unlink_race" {
		roles = []string{"client3", "client1", "client2"}
	} else if err := finalConsistencyBarrierAt(ctx, c, key, published); err != nil {
		return err
	}
	var names []string
	for name := range leaves {
		names = append(names, name)
	}
	slices.Sort(names)
	var result error
	for _, role := range roles {
		if role == "client1" && c.caseID == "meta.rename_unlink_race" {
			if err := finalConsistencyBarrierAt(ctx, c, key, published); err != nil {
				return errors.Join(result, err)
			}
		}
		r, ok := c.Clients[role].(publicationClient)
		if !ok {
			return fmt.Errorf("missing %s", role)
		}
		e := verifyNamespaceNames(ctx, r, "", names...)
		for _, name := range names {
			e = errors.Join(e, leaves[name].verify(ctx, r, name))
		}
		for _, name := range absent {
			e = errors.Join(e, missingName(ctx, r, name))
		}
		if e != nil {
			result = errors.Join(result, fmt.Errorf("%s: %w", role, e))
		}
	}
	return mutationCheck(c, key, result)
}

func exclusiveRace(_ context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, e := begin("双端排他创建同名文件")
	if e != nil {
		return e
	}
	a, ok := c.Client.(publicationClient)
	b, bok := c.Reader.(publicationClient)
	if !ok || !bok {
		return errors.New("missing contenders")
	}
	leaves := map[string]expectedLeaf{}
	overlap := false
	for i := 0; i < 8; i++ {
		path := fmt.Sprintf("new-%d", i)
		x, e := check.Payload(c.Seed, path, 1, 0, 4096)
		if e != nil {
			return e
		}
		y, e := check.Payload(c.Seed, path, 2, 0, 4096)
		if e != nil {
			return e
		}
		// Fresh names on both actors take the O_CREAT|O_EXCL path in Root.OpenFile.
		left, right, hit, e := compete(func() (executor.OpResult, error) { return a.WriteFile(ctx, path, x) }, func() (executor.OpResult, error) { return b.WriteFile(ctx, path, y) })
		if e != nil {
			return e
		}
		overlap = overlap || hit
		winner, want := a, x
		if left.Errno != 0 {
			left, right = right, left
			winner, want = b, y
		}
		if left.Errno != 0 || left.Bytes != int64(len(want)) || right.Errno != int(syscall.EEXIST) || right.Bytes != 0 {
			return mutationCheck(c, "exclusive", fmt.Errorf("%s winner=%+v loser=%+v", path, left, right))
		}
		m, op, e := winner.Stat(ctx, path)
		if e = operation("winner stat", op, e); e != nil {
			return e
		}
		leaves[path] = expectedLeaf{m.Inode, want}
	}
	if e = errors.Join(requireOverlap(c, "overlap", overlap), c.Checks.Bool("exclusive", true, len(leaves) == 8)); e != nil {
		return e
	}
	ctx, e = begin("三端核对唯一胜者")
	if e != nil {
		return e
	}
	return verifyRace(ctx, c, "winner", leaves, nil)
}

func renameUnlinkRace(_ context.Context, c *CaseContext, begin workflowBegin) error {
	a, ok := c.Client.(mutationActor)
	b, bok := c.Reader.(mutationActor)
	if !ok || !bok {
		return errors.New("missing mutation actors")
	}
	ctx, e := begin("确认竞争源与空目标")
	if e != nil {
		return e
	}
	var originals [8]expectedLeaf
	for i := range originals {
		data, m, e := p0File(ctx, c, a, fmt.Sprintf("src-%d", i))
		if e != nil {
			return e
		}
		originals[i] = expectedLeaf{m.Inode, data}
	}
	if e = finalConsistencyBarrier(ctx, c, "ready"); e != nil {
		return e
	}
	for i, x := range originals {
		for _, r := range []publicationClient{a, b} {
			if e = errors.Join(x.verify(ctx, r, fmt.Sprintf("src-%d", i)), missingName(ctx, r, fmt.Sprintf("dst-%d", i))); e != nil {
				return mutationCheck(c, "ready", e)
			}
		}
	}
	if e = c.Checks.Bool("ready", true, true); e != nil {
		return e
	}
	ctx, e = begin("并发改名与删除")
	if e != nil {
		return e
	}
	leaves := map[string]expectedLeaf{}
	var absent []string
	overlap := false
	for i, x := range originals {
		src, dst := fmt.Sprintf("src-%d", i), fmt.Sprintf("dst-%d", i)
		rename, unlink, hit, e := compete(func() (executor.OpResult, error) { return a.MetadataProbe(ctx, "race_rename", src, dst, x.ino) }, func() (executor.OpResult, error) { return b.MetadataProbe(ctx, "race_unlink", src, "", x.ino) })
		if e != nil {
			return e
		}
		overlap = overlap || hit
		absent = append(absent, src)
		switch {
		case rename.Errno == 0 && unlink.Errno == int(syscall.ENOENT):
			if e = errors.Join(missingName(ctx, a, src), x.verify(ctx, a, dst)); e != nil {
				return mutationCheck(c, "atomic", e)
			}
			leaves[dst] = x
		case unlink.Errno == 0 && rename.Errno == int(syscall.ENOENT):
			if e = missingName(ctx, b, src); e != nil {
				return mutationCheck(c, "atomic", e)
			}
			absent = append(absent, dst)
		default:
			conflict := fmt.Errorf("%s inode=%d rename errno=%d unlink errno=%d request_overlap=%t", src, x.ino, rename.Errno, unlink.Errno, hit)
			return mutationCheck(c, "atomic", errors.Join(conflict, describeConflict(ctx, c, src, dst, x)))
		}
	}
	if e = errors.Join(requireOverlap(c, "overlap", overlap), c.Checks.Bool("atomic", true, true)); e != nil {
		return e
	}
	ctx, e = begin("核验改名与删除终态")
	if e != nil {
		return e
	}
	return verifyRace(ctx, c, "final", leaves, absent)
}

type treeSnapshot struct {
	dir, file executor.FileMetadata
	data      []byte
}

func makeSnapshot(ctx context.Context, c *CaseContext, w publicationClient, path string) (treeSnapshot, error) {
	if e := createTestDirectory(ctx, w, path); e != nil {
		return treeSnapshot{}, e
	}
	b, m, e := p0File(ctx, c, w, path+"/item")
	if e != nil {
		return treeSnapshot{}, e
	}
	d, op, e := w.Stat(ctx, path)
	if e = operation("stat "+path, op, e); e != nil {
		return treeSnapshot{}, e
	}
	if !d.IsDir || d.Inode == 0 {
		return treeSnapshot{}, fmt.Errorf("bad directory %+v", d)
	}
	return treeSnapshot{d, m, b}, nil
}
func (s treeSnapshot) verify(ctx context.Context, r publicationClient, path string, exact bool) error {
	d, op, e := r.Stat(ctx, path)
	if e = operation("stat directory "+path, op, e); e != nil {
		return e
	}
	m, op, e := r.Stat(ctx, path+"/item")
	if e = operation("stat leaf", op, e); e != nil {
		return e
	}
	if !d.IsDir || d.Inode != s.dir.Inode || exact && (d != s.dir || m != s.file) {
		return fmt.Errorf("changed %s dir=%+v file=%+v", path, d, m)
	}
	return errors.Join(verifyNamespaceNames(ctx, r, path, "item"), (expectedLeaf{s.file.Inode, s.data}).verify(ctx, r, path+"/item"))
}

func nonemptyIntegrity(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(mutationActor)
	if !ok {
		return errors.New("missing rename probe")
	}
	ctx, e := begin("建立两个非空目录快照")
	if e != nil {
		return e
	}
	a, e := makeSnapshot(ctx, c, w, "source")
	if e != nil {
		return e
	}
	b, e := makeSnapshot(ctx, c, w, "target")
	if e != nil {
		return e
	}
	if e = errors.Join(c.Checks.Bool("baseline", true, a.dir.Inode != b.dir.Inode && a.file.Inode != b.file.Inode && !bytes.Equal(a.data, b.data)), a.verify(ctx, w, "source", true), b.verify(ctx, w, "target", true)); e != nil {
		return e
	}
	ctx, e = begin("尝试改名覆盖非空目录")
	if e != nil {
		return e
	}
	op, e := w.MetadataProbe(ctx, "rename_nonempty", "source", "target", a.dir.Inode)
	if e != nil {
		return e
	}
	if e = errors.Join(c.Checks.Bool("errno", true, op.Errno == int(syscall.ENOTEMPTY) || op.Errno == int(syscall.EEXIST)),
		mutationCheck(c, "source", errors.Join(verifyNamespaceNames(ctx, w, "", "source", "target"), a.verify(ctx, w, "source", true))), mutationCheck(c, "target", b.verify(ctx, w, "target", true))); e != nil {
		return e
	}
	ctx, e = begin("类型冲突和目录移入自身")
	if e != nil {
		return e
	}
	data, file, e := p0File(ctx, c, w, "plain")
	if e != nil {
		return e
	}
	for _, probe := range []struct {
		id, from, to string
		ino          uint64
		errno        syscall.Errno
	}{
		{"file-dir", "plain", "source", file.Inode, syscall.EISDIR},
		{"dir-file", "source", "plain", a.dir.Inode, syscall.ENOTDIR},
		{"cycle", "source", "source/nested", a.dir.Inode, syscall.EINVAL},
	} {
		result, err := w.MetadataProbe(ctx, "rename_conflict", probe.from, probe.to, probe.ino)
		if err != nil {
			return err
		}
		state := errors.Join(verifyNamespaceNames(ctx, w, "", "plain", "source", "target"),
			a.verify(ctx, w, "source", true), b.verify(ctx, w, "target", true),
			(expectedLeaf{file.Inode, data}).verify(ctx, w, "plain"))
		if e = errors.Join(c.Checks.Errno(probe.id+"/errno", int(probe.errno), result.Errno),
			mutationCheck(c, probe.id+"/state", state)); e != nil {
			return e
		}
	}
	return nil
}

func moveSubtree(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(publicationClient)
	hot, h := c.Reader.(publicationClient)
	cold, k := c.Clients["client3"].(publicationClient)
	if !ok || !h || !k {
		return errors.New("need three directory clients")
	}
	ctx, e := begin("预热源树与负目录项")
	if e != nil {
		return e
	}
	for _, p := range []string{"left", "right"} {
		if e = createTestDirectory(ctx, w, p); e != nil {
			return e
		}
	}
	const src, dst = "left/tree", "right/tree"
	s, e := makeSnapshot(ctx, c, w, src)
	if e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "warm"); e != nil {
		return e
	}
	negative := func(r publicationClient, path string) error {
		_, op, e := r.Stat(ctx, path)
		if e != nil {
			return e
		}
		if op.Errno != int(syscall.ENOENT) {
			return fmt.Errorf("stat %s expected ENOENT got %d", path, op.Errno)
		}
		return nil
	}
	if e = mutationCheck(c, "warm", errors.Join(verifyNamespaceNames(ctx, hot, "left", "tree"), verifyNamespaceNames(ctx, hot, "right"), s.verify(ctx, hot, src, false), negative(hot, dst), missingName(ctx, hot, dst+"/item"))); e != nil {
		return e
	}
	ctx, e = begin("移动非空子树并核对冷热视图")
	if e != nil {
		return e
	}
	op, e := w.Rename(ctx, src, dst)
	if e = operation("move subtree", op, e); e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "publish"); e != nil {
		return e
	}
	verify := func(r publicationClient) error {
		return errors.Join(verifyNamespaceNames(ctx, r, "left"), verifyNamespaceNames(ctx, r, "right", "tree"), negative(r, src), missingName(ctx, r, src+"/item"), s.verify(ctx, r, dst, false))
	}
	return errors.Join(mutationCheck(c, "hot", verify(hot)), mutationCheck(c, "cold", verify(cold)))
}

func deniedMutations(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(interface {
		identityClient
		ModeClient
	})
	r, rok := c.Reader.(interface {
		mutationActor
		identityClient
	})
	if !ok || !rok {
		return errors.New("missing permission clients")
	}
	ctx, e := begin("确认非属主和只读基线")
	if e != nil {
		return e
	}
	const path = "protected"
	data, m, e := p0File(ctx, c, w, path)
	if e != nil {
		return e
	}
	op, e := w.Chmod(ctx, path, 0644)
	if e = operation("chmod", op, e); e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "identity"); e != nil {
		return e
	}
	owner, op, e := w.Stat(ctx, path)
	if e = operation("owner stat", op, e); e != nil {
		return e
	}
	peer, op, e := r.Stat(ctx, path)
	if e = operation("reader stat", op, e); e != nil {
		return e
	}
	a, b := w.ProcessIdentity(), r.ProcessIdentity()
	leaf := expectedLeaf{m.Inode, data}
	if owner.Mode == 0644 && peer.Mode == 0644 {
		if err := mappedPermissionOwner(a, b, owner, peer); err != nil {
			return err
		}
	}
	distinct := a.UID > 0 && b.UID > 0 && a.UID != b.UID && a.GID != b.GID && int(owner.UID) == a.UID && int(peer.UID) != b.UID && int(peer.GID) != b.GID && !slices.Contains(b.Groups, int(peer.GID))
	if e = errors.Join(c.Checks.Bool("identity", true, distinct && owner.Mode == 0644 && peer.Mode == 0644), leaf.verify(ctx, r, path)); e != nil {
		return e
	}
	verify := func(client publicationClient, base executor.FileMetadata) error {
		now, op, e := client.Stat(ctx, path)
		if e = operation("stat protected", op, e); e != nil {
			return e
		}
		if base != now {
			return fmt.Errorf("protected changed from %+v to %+v", base, now)
		}
		return errors.Join(verifyNamespaceNames(ctx, client, "", path), missingName(ctx, client, "moved"), leaf.verify(ctx, client, path))
	}
	for _, x := range []struct{ key, title, dst string }{{"chmod", "尝试非属主修改权限", ""}, {"write", "尝试未授权写入", ""}, {"rename", "尝试未授权改名", "moved"}, {"unlink", "尝试未授权删除", ""}} {
		ctx, e = begin(x.title)
		if e != nil {
			return e
		}
		op, e = r.MetadataProbe(ctx, "deny_"+x.key, path, x.dst, m.Inode)
		if e != nil {
			return e
		}
		want := syscall.EACCES
		if x.key == "chmod" {
			want = syscall.EPERM
		}
		errno := c.Checks.Errno(x.key+"/errno", int(want), op.Errno)
		if x.key == "unlink" {
			if e = finalConsistencyBarrier(ctx, c, "final"); e != nil {
				return e
			}
		}
		if e = errors.Join(errno, mutationCheck(c, x.key+"/state", errors.Join(verify(w, owner), verify(r, peer)))); e != nil {
			return e
		}
	}
	return nil
}

// A conflicting pair has no legal winner. Record the observed state before
// failing the step, since the normal final-state step will not be dispatched.
func describeConflict(ctx context.Context, c *CaseContext, src, dst string, source expectedLeaf) error {
	if err := finalConsistencyBarrier(ctx, c, "conflict"); err != nil {
		return err
	}
	var evidence error
	for _, role := range []string{"client1", "client2", "client3"} {
		r, ok := c.Clients[role].(publicationClient)
		if !ok {
			continue
		}
		names, list, err := r.ReadDir(ctx)
		if err = operation("list "+role, list, err); err != nil {
			evidence = errors.Join(evidence, err)
			continue
		}
		for _, name := range []string{src, dst} {
			m, st, se := r.Stat(ctx, name)
			b, read, re := r.ReadFile(ctx, name)
			evidence = errors.Join(evidence, se, re, fmt.Errorf("%s %s listed=%t stat_errno=%d inode=%d read_errno=%d bytes=%d matches_source=%t", role, name, slices.Contains(names, name), st.Errno, m.Inode, read.Errno, len(b), read.Errno == 0 && bytes.Equal(b, source.data)))
		}
	}
	return evidence
}
