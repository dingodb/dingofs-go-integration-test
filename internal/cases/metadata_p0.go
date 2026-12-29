package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"syscall"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

func p0File(ctx context.Context, c *CaseContext, w publicationClient, path string) ([]byte, executor.FileMetadata, error) {
	data, err := check.Payload(c.Seed, path, 1, 0, 4096)
	if err == nil {
		err = writeTestFile(ctx, w, path, data)
	}
	if err != nil {
		return nil, executor.FileMetadata{}, err
	}
	m, op, err := w.Stat(ctx, path)
	if err = operation("stat "+path, op, err); err != nil {
		return nil, m, err
	}
	if m.Inode == 0 || m.IsDir || m.IsSymlink || m.Nlink != 1 || m.Size != int64(len(data)) {
		return nil, m, fmt.Errorf("invalid baseline %s: %+v", path, m)
	}
	return data, m, nil
}

func crossParentLifecycle(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(publicationClient)
	if !ok {
		return errors.New("missing directory client")
	}
	ctx, err := begin("创建双目录与源文件")
	if err != nil {
		return err
	}
	for _, dir := range []string{"left", "right"} {
		if err = createTestDirectory(ctx, w, dir); err != nil {
			return err
		}
	}
	const src, dst = "left/a", "right/b"
	data, before, err := p0File(ctx, c, w, src)
	if err != nil {
		return err
	}
	names, op, err := w.ReadDirAt(ctx, "left")
	if err = operation("list left", op, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("source", true, slices.Equal(names, []string{"a"})); err != nil {
		return err
	}
	ctx, err = begin("跨父目录移动并改名")
	if err != nil {
		return err
	}
	op, err = w.Rename(ctx, src, dst)
	if err = operation("rename", op, err); err != nil {
		return err
	}
	_, old, err := w.Stat(ctx, src)
	if err != nil {
		return err
	}
	l, op, err := w.ReadDirAt(ctx, "left")
	if err = operation("list left", op, err); err != nil {
		return err
	}
	r, op, err := w.ReadDirAt(ctx, "right")
	if err = operation("list right", op, err); err != nil {
		return err
	}
	after, op, err := w.Stat(ctx, dst)
	if err = operation("stat "+dst, op, err); err != nil {
		return err
	}
	got, op, err := w.ReadFile(ctx, dst)
	if err = operation("read "+dst, op, err); err != nil {
		return err
	}
	// Rename can update ctime, but must preserve the rest of the file attributes.
	before.CTimeUnixNano = after.CTimeUnixNano
	if err = errors.Join(c.Checks.Errno("old", int(syscall.ENOENT), old.Errno), c.Checks.Bool("parents", true, len(l) == 0 && slices.Equal(r, []string{"b"})), c.Checks.Bool("identity", true, before == after), c.Checks.Content("content", data, got)); err != nil {
		return err
	}
	ctx, err = begin("删除文件并移除空目录")
	if err != nil {
		return err
	}
	op, err = w.Remove(ctx, dst)
	if err = operation("unlink", op, err); err != nil {
		return err
	}
	_, op, err = w.Stat(ctx, dst)
	if err != nil {
		return err
	}
	if err = c.Checks.Errno("gone", int(syscall.ENOENT), op.Errno); err != nil {
		return err
	}
	for _, dir := range []string{"left", "right"} {
		op, err = w.Rmdir(ctx, dir)
		if err = operation("rmdir "+dir, op, err); err != nil {
			return err
		}
	}
	names, op, err = w.ReadDir(ctx)
	if err = operation("list root", op, err); err != nil {
		return err
	}
	return c.Checks.Bool("empty", true, len(names) == 0)
}

func directoryFailureIntegrity(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(publicationClient)
	if !ok {
		return errors.New("missing directory client")
	}
	ctx, err := begin("重复创建已有目录")
	if err != nil {
		return err
	}
	if err = createTestDirectory(ctx, w, "parent"); err != nil {
		return err
	}
	data, file, err := p0File(ctx, c, w, "parent/item")
	if err != nil {
		return err
	}
	dir, op, err := w.Stat(ctx, "parent")
	if err = operation("stat parent", op, err); err != nil {
		return err
	}
	if !dir.IsDir || dir.Inode == 0 {
		return fmt.Errorf("invalid parent: %+v", dir)
	}
	for _, probe := range []struct {
		id   string
		want syscall.Errno
		call func(context.Context, string) (executor.OpResult, error)
	}{
		{"duplicate", syscall.EEXIST, w.Mkdir}, {"nonempty", syscall.ENOTEMPTY, w.Rmdir},
	} {
		if probe.id == "nonempty" {
			ctx, err = begin("删除非空目录并复核")
			if err != nil {
				return err
			}
		}
		op, err = probe.call(ctx, "parent")
		if err != nil {
			return err
		}
		errno := c.Checks.Errno(probe.id+"/errno", int(probe.want), op.Errno)
		root, op, err := w.ReadDir(ctx)
		if err = operation("list root", op, err); err != nil {
			return errors.Join(errno, err)
		}
		names, op, err := w.ReadDirAt(ctx, "parent")
		if err = operation("list parent", op, err); err != nil {
			return errors.Join(errno, err)
		}
		d, op, err := w.Stat(ctx, "parent")
		if err = operation("stat parent", op, err); err != nil {
			return errors.Join(errno, err)
		}
		f, op, err := w.Stat(ctx, "parent/item")
		if err = operation("stat item", op, err); err != nil {
			return errors.Join(errno, err)
		}
		got, op, err := w.ReadFile(ctx, "parent/item")
		if err = operation("read item", op, err); err != nil {
			return errors.Join(errno, err)
		}
		state := d == dir && f == file && slices.Equal(root, []string{"parent"}) && slices.Equal(names, []string{"item"})
		if err = errors.Join(errno, c.Checks.Bool(probe.id+"/state", true, state), c.Checks.Content(probe.id+"/content", data, got)); err != nil {
			return err
		}
	}
	return nil
}

type identityClient interface {
	publicationClient
	ProcessIdentity() executor.ProcessIdentity
}

// A mount can map the same account to different numeric IDs. Only classify
// a confirmed collision on the same object as an unmet test prerequisite.
// Unexpected ownership changes between distinct users remain test failures.
func mappedPermissionOwner(writer, reader executor.ProcessIdentity, local, peer executor.FileMetadata) error {
	if writer.User != "" && writer.User == reader.User &&
		local.Inode != 0 && local.Inode == peer.Inode && int(local.UID) == writer.UID && int(peer.UID) == reader.UID {
		return &InconclusiveError{Reason: fmt.Sprintf("permission prerequisite: reader is the mapped owner (writer uid=%d, reader uid=%d, inode=%d, owner on reader=%d:%d). Use a different non-root account outside the owning group", writer.UID, reader.UID, peer.Inode, peer.UID, peer.GID)}
	}
	return nil
}

func accessRevocation(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(interface {
		identityClient
		ModeClient
	})
	r, rok := c.Reader.(identityClient)
	if !ok || !rok {
		return errors.New("missing helper identity or chmod support")
	}
	ctx, err := begin("核实两端身份并授权读取")
	if err != nil {
		return err
	}
	a, b := w.ProcessIdentity(), r.ProcessIdentity()
	const path = "private"
	data, m, err := p0File(ctx, c, w, path)
	if err != nil {
		return err
	}
	distinct := a.UID > 0 && b.UID > 0 && a.UID != b.UID && a.GID != b.GID && int(m.UID) == a.UID && int(m.GID) == a.GID && !slices.Contains(b.Groups, a.GID)
	var readerOwner executor.FileMetadata
	for _, stage := range []struct {
		op, key string
		mode    os.FileMode
	}{
		{"", "granted", 0644}, {"撤销其他用户读取权限", "denied", 0600}, {"恢复其他用户读取权限", "restored", 0644},
	} {
		if stage.op != "" {
			ctx, err = begin(stage.op)
			if err != nil {
				return err
			}
		}
		op, err := w.Chmod(ctx, path, stage.mode)
		if err = operation("chmod", op, err); err != nil {
			return err
		}
		if err = finalConsistencyBarrier(ctx, c, stage.key); err != nil {
			return err
		}
		got, read, err := r.ReadFile(ctx, path)
		if err != nil {
			return err
		}
		current, op, err := r.Stat(ctx, path)
		if err = operation("reader stat", op, err); err != nil {
			return err
		}
		// UID mapping is per mount. Different local UIDs can still refer to
		// the same account. Enforce the "other" class in the reader's view.
		if stage.key == "granted" {
			if current.Mode == uint32(stage.mode) && current.Size == m.Size {
				if err := mappedPermissionOwner(a, b, m, current); err != nil {
					return err
				}
			}
			readerOwner = current
			distinct = distinct && int(current.UID) != b.UID && int(current.GID) != b.GID && !slices.Contains(b.Groups, int(current.GID))
			if err = c.Checks.Bool("users", true, distinct); err != nil {
				return fmt.Errorf("need distinct non-root identities, check UID/GID mapping: writer=%+v reader=%+v file on writer=%d:%d on reader=%d:%d: %w", a, b, m.UID, m.GID, current.UID, current.GID, err)
			}
		}
		if current.Inode != m.Inode || current.Mode != uint32(stage.mode) || current.UID != readerOwner.UID || current.GID != readerOwner.GID || current.Size != m.Size {
			return fmt.Errorf("reader expected inode %d mode %04o owner %d:%d size %d, got %+v", m.Inode, stage.mode, readerOwner.UID, readerOwner.GID, m.Size, current)
		}
		if stage.mode == 0600 {
			owner, op, err := w.ReadFile(ctx, path)
			if err = operation("owner read", op, err); err != nil {
				return err
			}
			err = errors.Join(c.Checks.Errno("denied", int(syscall.EACCES), read.Errno), c.Checks.Bool("private", true, len(got) == 0 && read.Bytes == 0 && bytes.Equal(owner, data)))
			if err != nil {
				return err
			}
		} else {
			if err = operation("reader open", read, nil); err != nil {
				return err
			}
			if err = c.Checks.Content(stage.key, data, got); err != nil {
				return err
			}
		}
	}
	return nil
}

// Use the controller's monotonic clock for both request intervals. This does
// not assume synchronized clocks or claim simultaneous server execution.
func raceOpen(ctx context.Context, w, r Client, path string, want []byte) (bool, error) {
	ready, start, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var from, to time.Time
	var mutation error
	go func() {
		defer close(done)
		close(ready)
		<-start
		from = time.Now()
		op, err := w.Remove(ctx, path)
		to = time.Now()
		mutation = operation("unlink "+path, op, err)
	}()
	<-ready
	close(start)
	opened := time.Now()
	got, read, err := r.ReadFile(ctx, path)
	end := time.Now()
	<-done
	if err != nil || mutation != nil {
		return false, errors.Join(err, mutation)
	}
	valid := read.Errno == 0 && read.Bytes == int64(len(want)) && bytes.Equal(got, want) || read.Errno == int(syscall.ENOENT) && read.Bytes == 0 && len(got) == 0
	if !valid {
		return false, fmt.Errorf("%s: unexpected concurrent read errno=%d bytes=%d content length=%d", path, read.Errno, read.Bytes, len(got))
	}
	return from.Before(end) && opened.Before(to), nil
}

func unlinkOpenRace(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(publicationClient)
	r, rok := c.Reader.(publicationClient)
	if !ok || !rok {
		return errors.New("missing metadata clients")
	}
	ctx, err := begin("双端准备并预读八个文件")
	if err != nil {
		return err
	}
	var names [8]string
	var data [8][]byte
	for i := range names {
		names[i] = fmt.Sprintf("entry-%d", i)
		data[i], _, err = p0File(ctx, c, w, names[i])
		if err != nil {
			return err
		}
	}
	if err = finalConsistencyBarrier(ctx, c, "warm"); err != nil {
		return err
	}
	valid := true
	for i, path := range names {
		got, op, err := r.ReadFile(ctx, path)
		if err = operation("warm "+path, op, err); err != nil {
			return err
		}
		valid = valid && bytes.Equal(got, data[i])
	}
	if err = c.Checks.Bool("warm", true, valid); err != nil {
		return err
	}
	ctx, err = begin("跨端并发删除与打开")
	if err != nil {
		return err
	}
	overlap := false
	for i, path := range names {
		hit, e := raceOpen(ctx, w, r, path, data[i])
		if e != nil {
			return errors.Join(e, c.Checks.Bool("legal", true, false))
		}
		overlap = overlap || hit
	}
	if err = errors.Join(requireOverlap(c, "overlap", overlap), c.Checks.Bool("legal", true, true)); err != nil {
		return err
	}
	ctx, err = begin("核对双端删除终态")
	if err != nil {
		return err
	}
	published := time.Now()
	var result error
	for _, peer := range []struct {
		role   string
		client publicationClient
	}{{"writer", w}, {"reader", r}} {
		if peer.role == "reader" {
			if err = finalConsistencyBarrierAt(ctx, c, "unlink", published); err != nil {
				return errors.Join(result, err)
			}
		}
		list, op, err := peer.client.ReadDir(ctx)
		if err = operation("list "+peer.role, op, err); err != nil {
			return err
		}
		absent := len(list) == 0
		for _, path := range names {
			_, stat, e := peer.client.Stat(ctx, path)
			if e != nil {
				return e
			}
			got, read, e := peer.client.ReadFile(ctx, path)
			if e != nil {
				return e
			}
			absent = absent && stat.Errno == int(syscall.ENOENT) && read.Errno == int(syscall.ENOENT) && len(got) == 0 && read.Bytes == 0
		}
		result = errors.Join(result, c.Checks.Bool(peer.role, true, absent))
	}
	return result
}
