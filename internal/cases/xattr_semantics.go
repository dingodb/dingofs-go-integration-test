package cases

import (
	"context"
	"dingofs-test/internal/check"
	"errors"
	"fmt"
	"slices"
	"syscall"
)

const (
	xattrCreate  = 1
	xattrReplace = 2
)

func xattrClient(c *CaseContext) (XattrClient, error) {
	if c == nil || c.Client == nil || c.Checks == nil {
		return nil, fmt.Errorf("client and checks required")
	}
	x, ok := c.Client.(XattrClient)
	if !ok {
		return nil, fmt.Errorf("client lacks xattr capability")
	}
	return x, nil
}

func createXattrFile(ctx context.Context, c *CaseContext, checkKey string) error {
	r, err := c.Client.WriteFile(ctx, "payload", []byte("xattr-payload"))
	if err = operation("create xattr file", r, err); err != nil {
		return err
	}
	return c.Checks.Bool(checkKey, true, true)
}

func checkXattrValue(ctx context.Context, checks Checks, client XattrClient, path, key, checkID string, want []byte) error {
	got, result, err := client.GetXattr(ctx, path, key)
	if err = operation("get "+key+" on "+path, result, err); err != nil {
		return err
	}
	return checks.Content(checkID, want, got)
}

func XattrCrossClientVisibility(ctx context.Context, c *CaseContext) error {
	return phasesXattrCrossClientVisibility(ctx, c, directMetadataPhase(ctx))
}

func phasesXattrCrossClientVisibility(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("设置扩展属性并跨端读取")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader and checks required")
	}
	writer, ok := c.Client.(XattrClient)
	if !ok {
		return fmt.Errorf("writer lacks xattr capability")
	}
	reader, ok := c.Reader.(XattrClient)
	if !ok {
		return fmt.Errorf("reader lacks xattr capability")
	}
	name, key := c.paramString("filename", "payload"), c.paramString("key", "user.test")
	written, err := c.Client.WriteFile(ctx, name, []byte("xattr-payload"))
	if err = operation("create xattr file", written, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("file-created", true, true); err != nil {
		return err
	}
	for index, value := range [][]byte{[]byte("version-one"), []byte("version-two")} {
		if index == 1 {
			ctx, phaseErr = begin("更新扩展属性并跨端核验新值")
			if phaseErr != nil {
				return phaseErr
			}
		}
		result, e := writer.SetXattr(ctx, name, key, value, 0)
		if err = operation("set xattr", result, e); err != nil {
			return err
		}
		setKey, readKey := "xattr-set", "reader-value"
		if index == 1 {
			setKey, readKey = "xattr-updated", "reader-updated"
		}
		if err = c.Checks.Bool(setKey, true, true); err != nil {
			return err
		}
		if barrierErr := finalConsistencyBarrier(ctx, c, "xattr_semantics"); barrierErr != nil {
			return barrierErr
		}
		got, result, e := reader.GetXattr(ctx, name, key)
		if err = operation("reader get xattr", result, e); err != nil {
			return err
		}
		if err = c.Checks.Content(readKey, value, got); err != nil {
			return err
		}
	}
	ctx, phaseErr = begin("删除扩展属性并跨端确认键消失")
	if phaseErr != nil {
		return phaseErr
	}
	result, e := writer.RemoveXattr(ctx, name, key)
	if err = operation("remove xattr", result, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("xattr-removed", true, true); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "xattr_semantics"); barrierErr != nil {
		return barrierErr
	}
	_, result, e = reader.GetXattr(ctx, name, key)
	if e != nil {
		return e
	}
	return c.Checks.Errno("reader-removed", int(syscall.ENODATA), result.Errno)
}

func XattrLifecycleMatrix(ctx context.Context, c *CaseContext) error {
	return phasesXattrLifecycleMatrix(ctx, c, directMetadataPhase(ctx))
}

func phasesXattrLifecycleMatrix(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建属性并核验初值")
	if phaseErr != nil {
		return phaseErr
	}
	x, err := xattrClient(c)
	if err != nil {
		return err
	}
	if err = createXattrFile(ctx, c, "file-created"); err != nil {
		return err
	}
	key := "user.lifecycle"
	r, e := x.SetXattr(ctx, "payload", key, []byte("one"), xattrCreate)
	if err = operation("create xattr", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("create", true, true); err != nil {
		return err
	}
	value, r, e := x.GetXattr(ctx, "payload", key)
	if err = operation("get created xattr", r, e); err != nil {
		return err
	}
	if err = c.Checks.Content("create-visible", []byte("one"), value); err != nil {
		return err
	}
	ctx, phaseErr = begin("替换属性并核验新值")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = x.SetXattr(ctx, "payload", key, []byte("two"), xattrReplace)
	if err = operation("replace xattr", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("replace", true, true); err != nil {
		return err
	}
	value, r, e = x.GetXattr(ctx, "payload", key)
	if err = operation("get replaced xattr", r, e); err != nil {
		return err
	}
	if err = c.Checks.Content("replace-visible", []byte("two"), value); err != nil {
		return err
	}
	ctx, phaseErr = begin("列举并删除属性")
	if phaseErr != nil {
		return phaseErr
	}
	names, r, e := x.ListXattr(ctx, "payload")
	if err = operation("list xattrs", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("listed", true, slices.Contains(names, key)); err != nil {
		return err
	}
	r, e = x.RemoveXattr(ctx, "payload", key)
	if err = operation("remove xattr", r, e); err != nil {
		return err
	}
	_, r, e = x.GetXattr(ctx, "payload", key)
	if e != nil {
		return e
	}
	return c.Checks.Errno("removed", int(syscall.ENODATA), r.Errno)
}

func XattrNamespaceMutationMatrix(ctx context.Context, c *CaseContext) error {
	return phasesXattrNamespaceMutationMatrix(ctx, c, directMetadataPhase(ctx))
}

func phasesXattrNamespaceMutationMatrix(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建并列举三个扩展属性")
	if phaseErr != nil {
		return phaseErr
	}
	x, err := xattrClient(c)
	if err != nil {
		return err
	}
	if err = createXattrFile(ctx, c, "file-created"); err != nil {
		return err
	}
	keys := []string{"user.alpha", "user.middle", "user.omega"}
	for i, key := range keys {
		r, e := x.SetXattr(ctx, "payload", key, []byte{byte('a' + i)}, 0)
		if err = operation("create namespace xattr", r, e); err != nil {
			return err
		}
	}
	if err = c.Checks.Bool("keys-created", true, true); err != nil {
		return err
	}
	names, r, e := x.ListXattr(ctx, "payload")
	if err = operation("list namespace xattrs", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("keys-listed", true, slices.Equal(names, keys)); err != nil {
		return err
	}
	ctx, phaseErr = begin("替换中间键并核验三个值")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = x.SetXattr(ctx, "payload", keys[1], []byte("updated"), xattrReplace)
	if err = operation("update middle xattr", r, e); err != nil {
		return err
	}
	if err = checkXattrValue(ctx, c.Checks, x, "payload", keys[1], "middle-updated", []byte("updated")); err != nil {
		return err
	}
	if err = checkXattrValue(ctx, c.Checks, x, "payload", keys[0], "alpha-unchanged", []byte("a")); err != nil {
		return err
	}
	if err = checkXattrValue(ctx, c.Checks, x, "payload", keys[2], "omega-unchanged", []byte("c")); err != nil {
		return err
	}
	ctx, phaseErr = begin("删除首键并核验剩余属性")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = x.RemoveXattr(ctx, "payload", keys[0])
	if err = operation("remove edge xattr", r, e); err != nil {
		return err
	}
	_, r, e = x.GetXattr(ctx, "payload", keys[0])
	if e != nil {
		return e
	}
	if err = c.Checks.Errno("edge-removed", int(syscall.ENODATA), r.Errno); err != nil {
		return err
	}
	names, r, e = x.ListXattr(ctx, "payload")
	if err = operation("list final xattrs", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("final-list", true, slices.Equal(names, keys[1:])); err != nil {
		return err
	}
	if err = checkXattrValue(ctx, c.Checks, x, "payload", keys[1], "final-middle", []byte("updated")); err != nil {
		return err
	}
	if err = checkXattrValue(ctx, c.Checks, x, "payload", keys[2], "final-omega", []byte("c")); err != nil {
		return err
	}
	ctx, phaseErr = begin("验证属性操作失败后原键值不变")
	if phaseErr != nil {
		return phaseErr
	}
	// Keep both probes independent. A false success may have changed the
	// target. Still inspect its keys and values and run the other probe.
	probe := func(id, key string, flags int, errno syscall.Errno) error {
		path := "probe-" + id
		if err := writeTestFile(ctx, c.Client, path, []byte("xattr")); err != nil {
			return err
		}
		for i, k := range keys {
			r, e := x.SetXattr(ctx, path, k, []byte{byte('a' + i)}, 0)
			if err := operation("seed "+k, r, e); err != nil {
				return err
			}
		}
		r, e := x.SetXattr(ctx, path, key, []byte("unexpected"), flags)
		if e != nil {
			return e
		}
		result := c.Checks.Errno(id+"/errno", int(errno), r.Errno)
		list, op, e := x.ListXattr(ctx, path)
		if err := operation("list after "+id, op, e); err != nil {
			return errors.Join(result, err)
		}
		if err := c.Checks.Bool(id+"/keys", true, slices.Equal(list, keys)); err != nil {
			result = errors.Join(result, fmt.Errorf("%w: expected keys %q, got %q", err, keys, list))
		}
		for i, k := range keys {
			result = errors.Join(result, checkXattrValue(ctx, c.Checks, x, path, k, id+"/"+k, []byte{byte('a' + i)}))
		}
		return result
	}
	return errors.Join(probe("duplicate", keys[1], xattrCreate, syscall.EEXIST),
		probe("missing", "user.missing", xattrReplace, syscall.ENODATA))
}

func XattrUnlinkRecreateIsolation(ctx context.Context, c *CaseContext) error {
	return phasesXattrUnlinkRecreateIsolation(ctx, c, directMetadataPhase(ctx))
}

func phasesXattrUnlinkRecreateIsolation(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建带旧属性的文件并删除")
	if phaseErr != nil {
		return phaseErr
	}
	x, err := xattrClient(c)
	if err != nil {
		return err
	}
	if err = createXattrFile(ctx, c, "old-created"); err != nil {
		return err
	}
	key := "user.generation"
	r, e := x.SetXattr(ctx, "payload", key, []byte("old"), 0)
	if err = operation("set old xattr", r, e); err != nil {
		return err
	}
	if err = checkXattrValue(ctx, c.Checks, x, "payload", key, "old-value", []byte("old")); err != nil {
		return err
	}
	r, e = c.Client.Remove(ctx, "payload")
	if err = operation("unlink old file", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("unlinked", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("同名重建并核验属性隔离")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = c.Client.WriteFile(ctx, "payload", []byte("new-generation"))
	if err = operation("recreate file", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("recreated", true, true); err != nil {
		return err
	}
	_, r, e = x.GetXattr(ctx, "payload", key)
	if e != nil {
		return e
	}
	if err = c.Checks.Errno("old-xattr-absent", int(syscall.ENODATA), r.Errno); err != nil {
		return err
	}
	r, e = x.SetXattr(ctx, "payload", key, []byte("new"), xattrCreate)
	if err = operation("set new xattr", r, e); err != nil {
		return err
	}
	value, r, e := x.GetXattr(ctx, "payload", key)
	if err = operation("get new xattr", r, e); err != nil {
		return err
	}
	return c.Checks.Content("new-value", []byte("new"), value)
}

func XattrLargeValueBoundary(ctx context.Context, c *CaseContext) error {
	return phasesXattrLargeValueBoundary(ctx, c, directMetadataPhase(ctx))
}

func phasesXattrLargeValueBoundary(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建用于大属性测试的文件")
	if phaseErr != nil {
		return phaseErr
	}
	x, err := xattrClient(c)
	if err != nil {
		return err
	}
	if err = createXattrFile(ctx, c, "file-created"); err != nil {
		return err
	}
	ctx, phaseErr = begin("写入指定长度的扩展属性")
	if phaseErr != nil {
		return phaseErr
	}
	size := c.paramSize("value_size", 65535)
	if size < 1 || size > 65535 {
		return fmt.Errorf("invalid value_size %d", size)
	}
	value, err := check.Payload(c.Seed, "large-xattr", 1, 0, size)
	if err != nil {
		return err
	}
	r, e := x.SetXattr(ctx, "payload", "user.large", value, 0)
	if err = operation("set large xattr", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("large-set", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("读回并核对大属性的全部字节")
	if phaseErr != nil {
		return phaseErr
	}
	actual, r, e := x.GetXattr(ctx, "payload", "user.large")
	if err = operation("get large xattr", r, e); err != nil {
		return err
	}
	return c.Checks.Content("large-content", value, actual)
}
