package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"syscall"
	"time"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
)

func init() {
	for _, id := range []string{"meta.unlink_unlink_race", "meta.rename_rename_race", "meta.rmdir_rmdir_race", "meta.rename_create_race", "meta.unlink_recreate_race", "meta.link_unlink_race", "meta.chmod_access_race", "meta.xattr_update_race"} {
		registerConsistencyCase(id, func(ctx context.Context, c *CaseContext, begin workflowBegin) error {
			return runAtomicRace(c, begin, id)
		}, peerAndCold, []string{"metadata", "meta-concurrency", "multi-client", "concurrency"}, []workflowStep{
			{Operation: "准备并核对竞争对象", Checks: []string{"ready"}},
			{Operation: "并发操作并逐轮判定", Checks: []string{"legal", "overlap"}},
			{Operation: "核验独立端和预热端", Checks: []string{"cold", "owner", "peer"}},
		})
	}
}

// Match a serial execution, including the cases where both calls can
// legitimately succeed. A create before ordinary rename is overwritten.
func legalAtomicPair(id string, a, b int) bool {
	missing, exists := int(syscall.ENOENT), int(syscall.EEXIST)
	switch id {
	case "meta.unlink_unlink_race", "meta.rename_rename_race", "meta.rmdir_rmdir_race":
		return a == 0 && b == missing || a == missing && b == 0
	case "meta.rename_create_race":
		return a == 0 && (b == 0 || b == exists)
	case "meta.unlink_recreate_race":
		return (a == 0 || a == exists) && b == 0
	case "meta.link_unlink_race":
		return (a == 0 || a == missing) && b == 0
	case "meta.chmod_access_race":
		return a == 0 && (b == 0 || b == int(syscall.EACCES))
	case "meta.xattr_update_race":
		return a == 0 && b == 0
	}
	return false
}

type atomicFixture struct {
	name string
	leaf expectedLeaf
}

type raceAttrs interface {
	SetXattr(context.Context, string, string, []byte, int) (executor.OpResult, error)
	GetXattr(context.Context, string, string) ([]byte, executor.OpResult, error)
}

func raceAttr(ctx context.Context, r publicationClient, name string) ([]byte, error) {
	x, ok := r.(raceAttrs)
	if !ok {
		return nil, errors.New("missing xattr reader")
	}
	data, op, err := x.GetXattr(ctx, name, "user.race")
	return data, operation("get race attribute", op, err)
}

func (f atomicFixture) prepare(ctx context.Context, c *CaseContext, a, b mutationActor, id string) (atomicFixture, error) {
	name := f.name
	if id == "meta.rmdir_rmdir_race" {
		if err := createTestDirectory(ctx, a, name); err != nil {
			return f, err
		}
		for _, r := range []mutationActor{a, b} {
			m, op, err := r.Stat(ctx, name)
			if err = operation("stat empty directory", op, err); err != nil {
				return f, err
			}
			if !m.IsDir || m.IsSymlink || m.Inode == 0 || f.leaf.ino != 0 && m.Inode != f.leaf.ino {
				return f, fmt.Errorf("directory identity %s: %+v", name, m)
			}
			f.leaf.ino = m.Inode
			if err = verifyNamespaceNames(ctx, r, name); err != nil {
				return f, err
			}
		}
	} else {
		data, m, err := p0File(ctx, c, a, name)
		if err != nil {
			return f, err
		}
		f.leaf = expectedLeaf{m.Inode, data}
		if id == "meta.xattr_update_race" {
			x, ok := a.(raceAttrs)
			if !ok {
				return f, errors.New("missing xattr writer")
			}
			op, e := x.SetXattr(ctx, name, "user.race", []byte("initial"), 0)
			if err = operation("set initial attribute", op, e); err != nil {
				return f, err
			}
		}
		for _, r := range []mutationActor{a, b} {
			if err = f.leaf.verify(ctx, r, name); err != nil {
				return f, err
			}
			if id == "meta.xattr_update_race" {
				got, e := raceAttr(ctx, r, name)
				if e != nil || string(got) != "initial" {
					return f, fmt.Errorf("baseline attribute %s: %q %v", name, got, e)
				}
			}
		}
	}
	for _, r := range []mutationActor{a, b} {
		op, e := r.MetadataProbe(ctx, "mc_prepare", name, "", f.leaf.ino)
		if err := operation("prepare "+name, op, e); err != nil {
			return f, err
		}
	}
	return f, nil
}

type atomicView struct {
	parallelView
	removedDirs []string
	denied      map[string]expectedLeaf
	attributes  map[string][]byte
}

func (v *atomicView) record(ctx context.Context, a mutationActor, id string, f atomicFixture, left int) error {
	name := f.name
	dst := "to-" + name[3:]
	switch id {
	case "meta.rmdir_rmdir_race":
		v.removedDirs = append(v.removedDirs, name)
	case "meta.unlink_unlink_race":
		v.absent = append(v.absent, name)
	case "meta.rename_rename_race":
		other := "alt-" + name[3:]
		if left != 0 {
			dst, other = other, dst
		}
		v.absent = append(v.absent, name, other)
		v.files[dst] = f.leaf
	case "meta.rename_create_race":
		v.absent = append(v.absent, name)
		v.files[dst] = f.leaf
	case "meta.unlink_recreate_race":
		if left != 0 {
			v.absent = append(v.absent, name)
			break
		}
		m, op, e := a.Stat(ctx, name)
		if err := operation("stat recreated "+name, op, e); err != nil {
			return err
		}
		if m.Inode == 0 || m.Inode == f.leaf.ino {
			return fmt.Errorf("invalid new inode %s old=%d new=%d", name, f.leaf.ino, m.Inode)
		}
		v.files[name] = expectedLeaf{m.Inode, []byte("new-" + name)}
	case "meta.link_unlink_race":
		v.absent = append(v.absent, name)
		if left == 0 {
			v.files[dst] = f.leaf
		} else {
			v.absent = append(v.absent, dst)
		}
	case "meta.chmod_access_race":
		v.denied[name] = f.leaf
	case "meta.xattr_update_race":
		v.files[name] = f.leaf
	}
	return nil
}

func (v *atomicView) verify(ctx context.Context, r publicationClient, id string, cold bool) error {
	for _, dir := range v.removedDirs {
		_, op, e := r.Stat(ctx, dir)
		if e != nil || op.Errno != int(syscall.ENOENT) {
			return fmt.Errorf("%s expected ENOENT, got %d: %v", dir, op.Errno, e)
		}
	}
	if len(v.denied) > 0 {
		var names []string
		for name, x := range v.denied {
			names = append(names, name)
			m, op, e := r.Stat(ctx, name)
			if err := operation("stat denied "+name, op, e); err != nil {
				return err
			}
			if m.Inode != x.ino || m.Mode != 0 || m.Nlink != 1 || m.Size != int64(len(x.data)) || m.IsDir || m.IsSymlink {
				return fmt.Errorf("unexpected denied metadata %s: %+v", name, m)
			}
			data, op, e := r.ReadFile(ctx, name)
			if e != nil || op.Errno != int(syscall.EACCES) || len(data) != 0 || op.Bytes != 0 {
				return fmt.Errorf("%s expected EACCES and zero bytes, got %+v: %v", name, op, e)
			}
		}
		slices.Sort(names)
		return verifyNamespaceNames(ctx, r, "", names...)
	}
	if err := v.parallelView.verify(ctx, r); err != nil {
		return err
	}
	if id == "meta.xattr_update_race" {
		for name := range v.files {
			val, err := raceAttr(ctx, r, name)
			if err != nil {
				return err
			}
			if !bytes.Equal(val, bytes.Repeat([]byte("a"), 256)) && !bytes.Equal(val, bytes.Repeat([]byte("b"), 256)) {
				return fmt.Errorf("unexpected attribute %s: %q", name, val)
			}
			if cold {
				v.attributes[name] = bytes.Clone(val)
			} else if !bytes.Equal(val, v.attributes[name]) {
				return fmt.Errorf("divergent attribute %s: cold=%q got=%q", name, v.attributes[name], val)
			}
		}
	}
	return nil
}

func runAtomicRace(c *CaseContext, begin workflowBegin, id string) error {
	a, ok := c.Client.(mutationActor)
	b, bok := c.Reader.(mutationActor)
	cold, cok := c.Clients["client3"].(publicationClient)
	if !ok || !bok || !cok {
		return errors.New("need two race participants and independent reader")
	}
	ctx, err := begin("准备并核对竞争对象")
	if err != nil {
		return err
	}
	var fixtures [8]atomicFixture
	for i := range fixtures {
		f := atomicFixture{name: fmt.Sprintf("mc-%d", i)}
		if fixtures[i], err = f.prepare(ctx, c, a, b, id); err != nil {
			return mutationCheck(c, "ready", err)
		}
	}
	if err = c.Checks.Bool("ready", true, true); err != nil {
		return err
	}
	ctx, err = begin("并发操作并逐轮判定")
	if err != nil {
		return err
	}
	pair := posix.AtomicPair(id)
	v := atomicView{parallelView: parallelView{files: map[string]expectedLeaf{}}, denied: map[string]expectedLeaf{}, attributes: map[string][]byte{}}
	overlap := false
	for _, f := range fixtures {
		left, right, hit, e := compete(func() (executor.OpResult, error) { return a.MetadataProbe(ctx, pair[0], f.name, "", f.leaf.ino) }, func() (executor.OpResult, error) {
			if pair[1] == "read" {
				got, op, err := b.ReadFile(ctx, f.name)
				if err == nil && (op.Bytes != int64(len(got)) || op.Errno == 0 && !bytes.Equal(got, f.leaf.data) || op.Errno != 0 && len(got) != 0) {
					return op, fmt.Errorf("inconsistent access result for %s: %+v", f.name, op)
				}
				return op, err
			}
			return b.MetadataProbe(ctx, pair[1], f.name, "", f.leaf.ino)
		})
		if e != nil {
			return e
		}
		overlap = overlap || hit
		if !legalAtomicPair(id, left.Errno, right.Errno) {
			failure := fmt.Errorf("%s inode=%d %s errno=%d %s errno=%d request_overlap=%t", f.name, f.leaf.ino, pair[0], left.Errno, pair[1], right.Errno, hit)
			// Preserve the illegal pair even if collecting the cold view fails.
			if id == "meta.unlink_unlink_race" {
				m, stat, statErr := cold.Stat(ctx, f.name)
				data, read, readErr := cold.ReadFile(ctx, f.name)
				failure = fmt.Errorf("%w; client3 stat errno=%d inode=%d err=%v read errno=%d bytes=%d err=%v", failure, stat.Errno, m.Inode, statErr, read.Errno, len(data), readErr)
			}
			return mutationCheck(c, "legal", failure)
		}
		if e = v.record(ctx, a, id, f, left.Errno); e != nil {
			return mutationCheck(c, "legal", e)
		}
	}
	if err = c.Checks.Bool("legal", true, true); err != nil {
		return err
	}
	if err = requireOverlap(c, "overlap", overlap); err != nil {
		return err
	}
	published := time.Now()
	ctx, err = begin("核验独立端和预热端")
	if err != nil {
		return err
	}
	if err = mutationCheck(c, "cold", v.verify(ctx, cold, id, true)); err != nil {
		return err
	}
	if err = finalConsistencyBarrierAt(ctx, c, "final", published); err != nil {
		return err
	}
	ownerErr, peerErr := v.verify(ctx, a, id, false), v.verify(ctx, b, id, false)
	if len(v.denied) > 0 && ownerErr == nil && peerErr == nil {
		for _, f := range fixtures {
			op, e := a.MetadataProbe(ctx, "mc_restore", f.name, "", f.leaf.ino)
			if ownerErr = operation("restore "+f.name, op, e); ownerErr != nil {
				break
			}
			if ownerErr = f.leaf.verify(ctx, a, f.name); ownerErr != nil {
				break
			}
		}
	}
	return errors.Join(mutationCheck(c, "owner", ownerErr), mutationCheck(c, "peer", peerErr))
}
