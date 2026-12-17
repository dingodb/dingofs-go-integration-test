package cases

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"syscall"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

type failureClient interface {
	Client
	DirectoryClient
	MetadataClient
	ProbeExclusive(context.Context, string) (executor.OpResult, error)
}

func failedOperations(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	client, ok := c.Client.(failureClient)
	if !ok {
		return fmt.Errorf("missing filesystem error probe")
	}
	// Use a fresh parent for each operation. Even an unexpected success in
	// one probe cannot manufacture the expected errno for another probe.
	for i, p := range []struct {
		label, operation string
		errno            syscall.Errno
	}{
		{"exclusive", "排他创建已有文件", syscall.EEXIST},
		{"missing", "打开缺失文件", syscall.ENOENT},
		{"nonempty", "删除非空目录", syscall.ENOTEMPTY},
		{"notdir", "通过普通文件访问子项", syscall.ENOTDIR},
	} {
		step, err := begin(p.operation)
		if err != nil {
			return err
		}
		root := "parent-" + p.label
		path := root + "/item"
		want, err := check.Payload(c.Seed, path, uint64(i+1), 0, 4096)
		if err != nil {
			return err
		}
		if err = createTestDirectory(step, client, root); err != nil {
			return err
		}
		if err = writeTestFile(step, client, path, want); err != nil {
			return err
		}
		before, op, err := client.Stat(step, path)
		if err = operation("stat initial "+path, op, err); err != nil {
			return err
		}
		if before.IsDir || before.Inode == 0 || before.Size != int64(len(want)) {
			return fmt.Errorf("invalid initial file %s", path)
		}
		switch p.errno {
		case syscall.EEXIST:
			op, err = client.ProbeExclusive(step, path)
		case syscall.ENOENT:
			_, op, err = client.ReadFile(step, root+"/missing")
		case syscall.ENOTEMPTY:
			op, err = client.Rmdir(step, root)
		case syscall.ENOTDIR:
			_, op, err = client.ReadFile(step, path+"/child")
		}
		if err != nil {
			return fmt.Errorf("%s probe: %w", p.label, err)
		}
		errnoErr := c.Checks.Errno(p.label+"/errno", int(p.errno), op.Errno)
		names, op, err := client.ReadDirAt(step, root)
		if err = operation("list "+root, op, err); err != nil {
			return errors.Join(errnoErr, err)
		}
		after, op, err := client.Stat(step, path)
		if err = operation("stat after "+path, op, err); err != nil {
			return errors.Join(errnoErr, err)
		}
		got, op, err := client.ReadFile(step, path)
		if err = operation("read after "+path, op, err); err != nil {
			return errors.Join(errnoErr, err)
		}
		if err = errors.Join(errnoErr,
			c.Checks.Bool(p.label+"/listing", true, slices.Equal(names, []string{"item"})),
			c.Checks.Bool(p.label+"/identity", true, before.Inode == after.Inode && !after.IsDir),
			c.Checks.Length(p.label+"/size", before.Size, after.Size),
			c.Checks.Content(p.label+"/content", want, got)); err != nil {
			return err
		}
	}
	return nil
}

func createTestDirectory(ctx context.Context, client DirectoryClient, name string) error {
	op, err := client.Mkdir(ctx, name)
	return operation("mkdir "+name, op, err)
}

func writeTestFile(ctx context.Context, client Client, name string, data []byte) error {
	op, err := client.WriteFile(ctx, name, data)
	if err = operation("write "+name, op, err); err != nil {
		return err
	}
	if op.Bytes != int64(len(data)) {
		return fmt.Errorf("short write %s: %d of %d", name, op.Bytes, len(data))
	}
	return nil
}
