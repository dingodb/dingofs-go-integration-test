package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"

	"dingofs-test/internal/executor"
)

type singleMetadataClient interface {
	mutationActor
	ModeClient
	LinkClient
	SymlinkClient
	MutationClient
}

func singleStat(ctx context.Context, w publicationClient, name string) (executor.FileMetadata, error) {
	m, op, e := w.Stat(ctx, name)
	return m, operation("stat "+name, op, e)
}

func singleMetadata(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(singleMetadataClient)
	if !ok {
		return errors.New("single metadata client required")
	}
	ctx, e := begin("创建并核对空目录")
	if e != nil {
		return e
	}
	if e = verifyNamespaceNames(ctx, w, ""); e != nil {
		return e
	}
	var dirs []string
	var prev uint64
	for _, name := range []string{"left", "right"} {
		if e = createTestDirectory(ctx, w, name); e != nil {
			return e
		}
		m, err := singleStat(ctx, w, name)
		if err != nil {
			return err
		}
		if !m.IsDir || m.IsSymlink || m.Mode != 0700 || m.Inode == 0 || m.Inode == prev {
			return mutationCheck(c, "mkdir", fmt.Errorf("bad empty directory %s %+v", name, m))
		}
		prev = m.Inode
		dirs = append(dirs, name)
		if e = errors.Join(verifyNamespaceNames(ctx, w, name), verifyNamespaceNames(ctx, w, "", dirs...)); e != nil {
			return mutationCheck(c, "mkdir", e)
		}
	}
	if e = mutationCheck(c, "mkdir", nil); e != nil {
		return e
	}
	ctx, e = begin("创建硬链接并移除一个名称")
	if e != nil {
		return e
	}
	data, file, e := p0File(ctx, c, w, "file")
	if e != nil {
		return e
	}
	leaf := expectedLeaf{file.Inode, data}
	op, e := w.Link(ctx, "file", "alias")
	if e = operation("link", op, e); e != nil {
		return e
	}
	for _, name := range []string{"file", "alias"} {
		m, err := singleStat(ctx, w, name)
		if err != nil {
			return err
		}
		got, read, err := w.ReadFile(ctx, name)
		if err = operation("read "+name, read, err); err != nil {
			return err
		}
		if m.Inode != file.Inode || m.Nlink != 2 || m.IsDir || m.IsSymlink || m.Size != file.Size || read.Bytes != file.Size || !bytes.Equal(got, data) {
			return mutationCheck(c, "hardlink", fmt.Errorf("invalid hardlink %s %+v", name, m))
		}
	}
	op, e = w.Remove(ctx, "alias")
	if e = operation("unlink alias", op, e); e != nil {
		return e
	}
	if e = mutationCheck(c, "hardlink", errors.Join(leaf.verify(ctx, w, "file"), missingName(ctx, w, "alias"), verifyNamespaceNames(ctx, w, "", "file", "left", "right"))); e != nil {
		return e
	}
	ctx, e = begin("移动相对符号链接")
	if e != nil {
		return e
	}
	var targets [2]expectedLeaf
	for i, d := range dirs {
		b, m, err := p0File(ctx, c, w, d+"/item")
		if err != nil {
			return err
		}
		targets[i] = expectedLeaf{m.Inode, b}
	}
	if targets[0].ino == targets[1].ino {
		return errors.New("targets share inode")
	}
	op, e = w.Symlink(ctx, "item", "left/ref")
	if e = operation("symlink", op, e); e != nil {
		return e
	}
	var link uint64
	for i, d := range dirs {
		if i == 1 {
			op, e = w.MetadataProbe(ctx, "md_move_link", "ref", "", link)
			if e = operation("rename symlink", op, e); e != nil {
				return e
			}
			_, op, e = w.Lstat(ctx, "left/ref")
			if e != nil {
				return e
			}
			if op.Errno != int(syscall.ENOENT) {
				return mutationCheck(c, "symlink", fmt.Errorf("old link errno=%d", op.Errno))
			}
		}
		path := d + "/ref"
		m, r, err := w.Lstat(ctx, path)
		if err = operation("lstat link", r, err); err != nil {
			return err
		}
		if i == 0 {
			link = m.Inode
		}
		text, r, err := w.Readlink(ctx, path)
		if err = operation("readlink", r, err); err != nil {
			return err
		}
		dest, r, err := w.StatFollow(ctx, path)
		if err = operation("follow", r, err); err != nil {
			return err
		}
		if link == 0 || m.Inode != link || !m.IsSymlink || text != "item" || dest.Inode != targets[i].ino || dest.Inode == link {
			return mutationCheck(c, "symlink", fmt.Errorf("%s inode=%d text=%q target=%d", path, m.Inode, text, dest.Inode))
		}
		if e = targets[i].verify(ctx, w, d+"/item"); e != nil {
			return mutationCheck(c, "symlink", e)
		}
	}
	if e = mutationCheck(c, "symlink", errors.Join(verifyNamespaceNames(ctx, w, "left", "item"), verifyNamespaceNames(ctx, w, "right", "item", "ref"), targets[0].verify(ctx, w, "left/item"))); e != nil {
		return e
	}
	ctx, e = begin("修改并回读文件权限")
	if e != nil {
		return e
	}
	for _, mode := range []os.FileMode{0640, 0600} {
		op, e = w.Chmod(ctx, "file", mode)
		if e = operation("chmod", op, e); e != nil {
			return e
		}
		m, err := singleStat(ctx, w, "file")
		if err != nil {
			return err
		}
		if m.Mode != uint32(mode) || m.UID != file.UID || m.GID != file.GID || m.ModTimeUnixNano != file.ModTimeUnixNano {
			return mutationCheck(c, "chmod", fmt.Errorf("unexpected attributes %+v", m))
		}
		if e = leaf.verify(ctx, w, "file"); e != nil {
			return mutationCheck(c, "chmod", e)
		}
	}
	if e = mutationCheck(c, "chmod", nil); e != nil {
		return e
	}
	ctx, e = begin("设置时间并保持未指定字段")
	if e != nil {
		return e
	}
	op, e = w.MetadataProbe(ctx, "md_times", "file", "", file.Inode)
	if e = mutationCheck(c, "times", errors.Join(operation("utimensat", op, e), leaf.verify(ctx, w, "file"))); e != nil {
		return e
	}
	ctx, e = begin("截断到零后重新扩展")
	if e != nil {
		return e
	}
	for _, n := range []int64{0, file.Size} {
		op, e = w.Truncate(ctx, "file", n)
		if e = operation("truncate", op, e); e != nil {
			return e
		}
		if e = (expectedLeaf{file.Inode, make([]byte, n)}).verify(ctx, w, "file"); e != nil {
			return mutationCheck(c, "truncate", e)
		}
	}
	return mutationCheck(c, "truncate", nil)
}

var errnoSteps = []struct {
	key, title string
	want       syscall.Errno
}{
	{"stat", "查询普通文件的子项", syscall.ENOTDIR},
	{"list-file", "列举普通文件", syscall.ENOTDIR},
	{"list-missing", "列举缺失目录", syscall.ENOENT},
	{"missing", "删除从未创建的文件", syscall.ENOENT},
	{"repeat", "重复删除文件", syscall.ENOENT},
	{"negative", "指定负长度截断", syscall.EINVAL},
	{"directory", "截断目录", syscall.EISDIR},
}

func singleErrno(_ context.Context, c *CaseContext, begin workflowBegin) error {
	w, ok := c.Client.(mutationActor)
	if !ok {
		return errors.New("missing metadata probes")
	}
	ctx, e := begin("准备文件与旁路目录")
	if e != nil {
		return e
	}
	data, file, e := p0File(ctx, c, w, "file")
	if e != nil {
		return e
	}
	if e = createTestDirectory(ctx, w, "dir"); e != nil {
		return e
	}
	side, other, e := p0File(ctx, c, w, "dir/item")
	if e != nil {
		return e
	}
	dir, e := singleStat(ctx, w, "dir")
	if e != nil {
		return e
	}
	verify := func() error {
		m, em := singleStat(ctx, w, "file")
		d, ed := singleStat(ctx, w, "dir")
		s, es := singleStat(ctx, w, "dir/item")
		if err := errors.Join(em, ed, es); err != nil {
			return err
		}
		if m != file || d != dir || s != other {
			return fmt.Errorf("objects changed: file=%+v dir=%+v side=%+v", m, d, s)
		}
		return errors.Join(verifyNamespaceNames(ctx, w, "", "dir", "file"), verifyNamespaceNames(ctx, w, "dir", "item"), (expectedLeaf{file.Inode, data}).verify(ctx, w, "file"), (expectedLeaf{other.Inode, side}).verify(ctx, w, "dir/item"))
	}
	if e = mutationCheck(c, "baseline", verify()); e != nil {
		return e
	}
	for _, step := range errnoSteps {
		ctx, e = begin(step.title)
		if e != nil {
			return e
		}
		var op executor.OpResult
		var names []string
		switch step.key {
		case "stat":
			op, e = w.MetadataProbe(ctx, "md_stat_child", "file", "", file.Inode)
		case "list-file":
			names, op, e = w.ReadDirAt(ctx, "file")
		case "list-missing":
			names, op, e = w.ReadDirAt(ctx, "absent")
		case "missing":
			op, e = w.MetadataProbe(ctx, "md_unlink_missing", "file", "", file.Inode)
		case "repeat":
			if _, _, e = p0File(ctx, c, w, "removed"); e != nil {
				return e
			}
			op, e = w.Remove(ctx, "removed")
			if e = operation("first unlink", op, e); e != nil {
				return e
			}
			if e = missingName(ctx, w, "removed"); e != nil {
				return e
			}
			op, e = w.MetadataProbe(ctx, "md_unlink_repeat", "file", "", file.Inode)
		case "negative":
			op, e = w.MetadataProbe(ctx, "md_truncate_negative", "file", "", file.Inode)
		case "directory":
			op, e = w.MetadataProbe(ctx, "md_truncate_dir", "dir", "", dir.Inode)
		}
		if e != nil {
			return e
		}
		state := verify()
		if len(names) != 0 || op.Bytes != 0 {
			state = errors.Join(state, fmt.Errorf("leaked entries=%v bytes=%d", names, op.Bytes))
		}
		if e = errors.Join(c.Checks.Errno(step.key+"/errno", int(step.want), op.Errno), mutationCheck(c, step.key+"/state", state)); e != nil {
			return e
		}
	}
	return nil
}
