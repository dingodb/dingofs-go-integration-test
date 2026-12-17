package cases

import (
	"context"
	"fmt"
	"time"

	"dingofs-test/internal/executor"
)

type rsyncClient interface {
	RsyncIncremental(context.Context, string, string) (string, executor.OpResult, error)
}

func RsyncIncremental(ctx context.Context, c *CaseContext) error {
	return runRsyncPhases(ctx, c, "initial", "incremental")
}

func RsyncSmallFileDataset(ctx context.Context, c *CaseContext) error {
	return phasesRsyncSmallFileDataset(ctx, c, directMetadataPhase(ctx))
}

func phasesRsyncSmallFileDataset(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return runTransfer(ctx, c, "dataset", "导入小文件数据集", begin)
}

func TarBackupRestore(ctx context.Context, c *CaseContext) error {
	return phasesTarBackupRestore(ctx, c, directMetadataPhase(ctx))
}

func phasesTarBackupRestore(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return runTransfer(ctx, c, "archive", "恢复 tar 归档", begin)
}

func runRsyncPhases(ctx context.Context, c *CaseContext, phases ...string) error {
	for _, phase := range phases {
		if err := runTransfer(ctx, c, phase, "", nil); err != nil {
			return err
		}
	}
	return nil
}

func runTransfer(ctx context.Context, c *CaseContext, phase, publish string, begin workflowBegin) error {
	if c == nil {
		return fmt.Errorf("rsync context required")
	}
	var err error
	if begin != nil {
		ctx, err = begin(publish)
		if err != nil {
			return err
		}
	}
	writer, writerOK := c.Client.(rsyncClient)
	reader, readerOK := c.Reader.(rsyncClient)
	if !writerOK || !readerOK || c.Checks == nil {
		return fmt.Errorf("rsync writer, reader and checks required")
	}
	_, result, err := writer.RsyncIncremental(ctx, "write", phase)
	if err = operation("rsync publish "+phase, result, err); err != nil {
		return err
	}
	published := time.Now()
	if begin != nil {
		if err := c.Checks.Errno("published", 0, result.Errno); err != nil {
			return err
		}
		ctx, err = begin("核验读端目录树清单")
		if err != nil {
			return err
		}
	}
	if err = finalConsistencyBarrierAt(ctx, c, phase, published); err != nil {
		return err
	}
	difference, result, err := reader.RsyncIncremental(ctx, "read", phase)
	if err = operation("rsync compare "+phase, result, err); err != nil {
		return err
	}
	if err = c.Checks.Bool(phase+"-manifest", true, difference == ""); err != nil {
		return fmt.Errorf("%s: %w", difference, err)
	}
	return nil
}

func directoryMtime(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	step, err := begin("同步目录并立即查询时间")
	if err != nil {
		return err
	}
	client, ok := c.Client.(rsyncClient)
	if !ok {
		return fmt.Errorf("missing rsync capability")
	}
	difference, op, err := client.RsyncIncremental(step, "write", "directory-mtime")
	if err = operation("directory mtime import", op, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("mtime-first-stat", true, difference == ""); err != nil {
		return fmt.Errorf("%s: %w", difference, err)
	}
	step, err = begin("校验同步后的两个子文件")
	if err != nil {
		return err
	}
	dir, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("missing directory capability")
	}
	names, op, err := dir.ReadDirAt(step, "rsync-tree")
	if err = operation("rsync listing", op, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("exact-list", true, len(names) == 2 && names[0] == "alpha" && names[1] == "beta"); err != nil {
		return err
	}
	for _, name := range []string{"alpha", "beta"} {
		data, op, err := c.Client.ReadFile(step, "rsync-tree/"+name)
		if err = operation("rsync read "+name, op, err); err != nil {
			return err
		}
		if err = c.Checks.Content("content/"+name, []byte(name), data); err != nil {
			return err
		}
	}
	return nil
}
