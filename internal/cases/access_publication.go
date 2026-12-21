package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"syscall"

	"dingofs-test/internal/executor"
)

func init() {
	maskSteps := []workflowStep{
		{Operation: "创建文件和目录并核对默认权限", Checks: []string{"users", "owner-modes"}},
		{Operation: "跨端核对属主与实际访问", Checks: []string{"peer-modes", "public-access", "private-access"}},
	}
	for _, m := range []struct {
		id            string
		group, setgid bool
	}{
		{"metadata.creation_mask", false, false}, {"metadata.group_mask", true, false}, {"metadata.setgid_directory", true, true},
	} {
		registerConsistencyCase(m.id, func(ctx context.Context, c *CaseContext, begin workflowBegin) error {
			return creationMask(ctx, c, begin, m.group, m.setgid)
		}, pairRegistration, []string{"metadata", "meta-permissions", "multi-client"}, maskSteps)
	}
	steps := []workflowStep{
		{Operation: "建立跨端权限基线", Checks: []string{"users", "baseline"}},
		{Operation: "收紧目标权限并核验访问", Checks: []string{"restricted", "owner"}},
		{Operation: "重新授权并核对读回", Checks: []string{"restored"}},
	}
	registerConsistencyCase("metadata.alias_permission", permissionPublication(false), pairRegistration, []string{"metadata", "meta-permissions", "multi-client"}, steps)
	registerConsistencyCase("metadata.replace_permission", permissionPublication(true), pairRegistration, []string{"metadata", "meta-permissions", "multi-client", "rename"}, steps)
}

type permissionWriter interface {
	identityClient
	ModeClient
}

func permissionActors(c *CaseContext) (permissionWriter, identityClient, error) {
	w, ok := c.Client.(permissionWriter)
	r, rok := c.Reader.(identityClient)
	if !ok || !rok {
		return nil, nil, errors.New("missing process identity or chmod capability")
	}
	a, b := w.ProcessIdentity(), r.ProcessIdentity()
	same := mappedOwner(a, b)
	other := a.User != b.User && a.UID != b.UID && a.GID != b.GID && !slices.Contains(b.Groups, a.GID)
	eligible := a.UID > 0 && b.UID > 0 && a.User != "" && b.User != "" && (same || other)
	if err := c.Checks.Bool("users", true, eligible); err != nil {
		return nil, nil, fmt.Errorf("require mapped owner or unrelated non-root helpers and groups, writer=%+v reader=%+v: %w", a, b, err)
	}
	return w, r, nil
}

// Compare account names from the independent helper handshakes, never infer
// the expected owner or access outcome from the file under test.
func mappedOwner(a, b executor.ProcessIdentity) bool {
	return a.User != "" && a.User == b.User && a.PrimaryGroup != "" && a.PrimaryGroup == b.PrimaryGroup
}
func permissionStat(ctx context.Context, cl identityClient, path string, owner executor.ProcessIdentity, mode uint32, dir bool, ino uint64) (executor.FileMetadata, error) {
	if local := cl.ProcessIdentity(); mappedOwner(owner, local) {
		owner = local
	}
	m, op, e := cl.Stat(ctx, path)
	if e = operation("stat "+path, op, e); e != nil {
		return m, e
	}
	if m.Inode == 0 || ino != 0 && m.Inode != ino || m.IsSymlink || m.IsDir != dir || m.Mode != mode || int(m.UID) != owner.UID || int(m.GID) != owner.GID {
		return m, fmt.Errorf("%s expected owner %d:%d mode %04o dir=%t inode=%d, got %+v", path, owner.UID, owner.GID, mode, dir, ino, m)
	}
	return m, nil
}

func accessRead(ctx context.Context, cl Client, path string, want []byte, denied bool) error {
	got, op, e := cl.ReadFile(ctx, path)
	if e != nil {
		return e
	}
	if denied {
		if op.Errno != int(syscall.EACCES) || len(got) != 0 || op.Bytes != 0 {
			return fmt.Errorf("%s expected EACCES with no data, got errno=%d bytes=%d payload=%d", path, op.Errno, op.Bytes, len(got))
		}
		return nil
	}
	if e = exactTransfer(path, op, nil, len(want)); e != nil {
		return e
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("%s returned wrong content", path)
	}
	return nil
}

func creationMask(_ context.Context, c *CaseContext, begin workflowBegin, group, setgid bool) error {
	ctx, e := begin("创建文件和目录并核对默认权限")
	if e != nil {
		return e
	}
	w, r, e := permissionActors(c)
	if e != nil {
		return e
	}
	creator, ok := w.(interface {
		CreateMaskedEntries(context.Context) (executor.OpResult, error)
	})
	if !ok {
		return errors.New("missing masked creation capability")
	}
	op, e := w.Mkdir(ctx, "mask")
	if e = operation("mkdir mask", op, e); e != nil {
		return e
	}
	op, e = w.Chmod(ctx, "mask", 0755)
	if e = operation("chmod parent", op, e); e != nil {
		return e
	}
	op, e = creator.CreateMaskedEntries(ctx)
	if e = operation("create masked file and directory pairs", op, e); e != nil {
		return e
	}
	public, private := uint32(0644), uint32(0600)
	if group {
		public, private = 0664, 0640
	}
	ids := map[string]uint64{}
	verify := func(cl identityClient) error {
		for _, x := range []struct {
			path string
			mode uint32
			dir  bool
		}{
			{"mask", 0755, true}, {"mask/public", public, false}, {"mask/public-dir", public | 0111, true}, {"mask/private", private, false}, {"mask/private-dir", private | (private >> 2 & 0111), true},
		} {
			m, err := permissionStat(ctx, cl, x.path, w.ProcessIdentity(), x.mode, x.dir, ids[x.path])
			if err != nil {
				return err
			}
			if m.SetGID != (setgid && x.dir) {
				return fmt.Errorf("%s setgid=%t want %t", x.path, m.SetGID, setgid && x.dir)
			}
			for path, id := range ids {
				if path != x.path && m.Inode == id {
					return fmt.Errorf("unexpected shared inode %d for %s and %s", id, path, x.path)
				}
			}
			ids[x.path] = m.Inode
		}
		return nil
	}
	if e = mutationCheck(c, "owner-modes", errors.Join(verify(w), accessRead(ctx, w, "mask/private", []byte("private"), false), accessRead(ctx, w, "mask/public", []byte("public"), false))); e != nil {
		return e
	}
	ctx, e = begin("跨端核对属主与实际访问")
	if e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, c, "masked-creation"); e != nil {
		return e
	}
	if e = mutationCheck(c, "peer-modes", verify(r)); e != nil {
		return e
	}
	for _, name := range []string{"public", "private"} {
		denied := name == "private" && !mappedOwner(w.ProcessIdentity(), r.ProcessIdentity())
		names, op, err := r.ReadDirAt(ctx, "mask/"+name+"-dir")
		want := 0
		if denied {
			want = int(syscall.EACCES)
		}
		if err == nil && (op.Errno != want || len(names) != 0) {
			err = fmt.Errorf("%s-dir expected errno=%d and no entries, got errno=%d names=%v", name, want, op.Errno, names)
		}
		if e = mutationCheck(c, name+"-access", errors.Join(err, accessRead(ctx, r, "mask/"+name, []byte(name), denied))); e != nil {
			return e
		}
	}
	return nil
}

func permissionPublication(replace bool) func(context.Context, *CaseContext, workflowBegin) error {
	return func(_ context.Context, c *CaseContext, begin workflowBegin) error {
		ctx, e := begin("建立跨端权限基线")
		if e != nil {
			return e
		}
		w, r, e := permissionActors(c)
		if e != nil {
			return e
		}
		same := mappedOwner(w.ProcessIdentity(), r.ProcessIdentity())
		data, src, e := p0File(ctx, c, w, "source")
		if e != nil {
			return e
		}
		paths := []string{"target", "source"}
		baseline, old, links := data, src, uint64(2)
		chmod := func(name string, mode os.FileMode) error {
			op, err := w.Chmod(ctx, name, mode)
			return operation("chmod "+name, op, err)
		}
		if replace {
			baseline, old, e = p0File(ctx, c, w, "target")
			if e != nil {
				return e
			}
			if old.Inode == src.Inode || bytes.Equal(data, baseline) {
				return errors.New("replacement must have distinct content and inode")
			}
			paths, links = paths[:1], 1
			if e = chmod("source", 0400); e != nil {
				return e
			}
		} else {
			l, ok := w.(LinkClient)
			if !ok {
				return errors.New("missing hardlink capability")
			}
			op, err := l.Link(ctx, "source", "target")
			if e = operation("link alias", op, err); e != nil {
				return e
			}
		}
		if e = chmod("target", 0644); e != nil {
			return e
		}
		verify := func(cl identityClient, m executor.FileMetadata, want []byte, mode uint32, peer bool) error {
			for _, p := range paths {
				current, err := permissionStat(ctx, cl, p, w.ProcessIdentity(), mode, false, m.Inode)
				if err != nil {
					return err
				}
				if current.Nlink != links || current.Size != int64(len(want)) {
					return fmt.Errorf("%s expected links=%d size=%d got %+v", p, links, len(want), current)
				}
				if same && peer {
					probe, ok := cl.(interface {
						MetadataProbe(context.Context, string, string, string, uint64) (executor.OpResult, error)
					})
					if !ok {
						return errors.New("missing non-truncating open probe")
					}
					op, e := probe.MetadataProbe(ctx, "permission_open", p, "", m.Inode)
					expected := 0
					if mode&0200 == 0 {
						expected = int(syscall.EACCES)
					}
					if e != nil || op.Errno != expected || op.Bytes != 0 {
						return fmt.Errorf("%s write-open expected errno=%d, got %+v error=%v", p, expected, op, e)
					}
				}
				if err = accessRead(ctx, cl, p, want, peer && !same && mode == 0400); err != nil {
					return err
				}
			}
			return nil
		}
		if e = finalConsistencyBarrier(ctx, c, "grant"); e != nil {
			return e
		}
		if e = mutationCheck(c, "baseline", verify(r, old, baseline, 0644, true)); e != nil {
			return e
		}
		ctx, e = begin("收紧目标权限并核验访问")
		if e != nil {
			return e
		}
		if replace {
			renamer, ok := w.(RenameReplaceClient)
			if !ok {
				return errors.New("missing replace capability")
			}
			op, err := renamer.RenameReplace(ctx, "source", "target")
			if e = operation("replace public target", op, err); e != nil {
				return e
			}
		} else if e = chmod("source", 0400); e != nil {
			return e
		}
		if e = finalConsistencyBarrier(ctx, c, "restrict"); e != nil {
			return e
		}
		e = verify(r, src, data, 0400, true)
		if replace {
			_, op, err := r.Stat(ctx, "source")
			if err != nil || op.Errno != int(syscall.ENOENT) {
				e = errors.Join(e, fmt.Errorf("old name expected ENOENT, got errno=%d error=%v", op.Errno, err))
			}
		}
		if e = mutationCheck(c, "restricted", e); e != nil {
			return e
		}
		if e = mutationCheck(c, "owner", verify(w, src, data, 0400, false)); e != nil {
			return e
		}
		ctx, e = begin("重新授权并核对读回")
		if e != nil {
			return e
		}
		if e = chmod("target", 0644); e != nil {
			return e
		}
		if e = finalConsistencyBarrier(ctx, c, "restore"); e != nil {
			return e
		}
		return mutationCheck(c, "restored", verify(r, src, data, 0644, true))
	}
}
