package cases

import (
	"context"
	"fmt"

	"dingofs-test/internal/executor"
)

type rsyncClient interface {
	RsyncIncremental(context.Context, string, string) (string, executor.OpResult, error)
}

func RsyncIncremental(ctx context.Context, c *CaseContext) error {
	return runRsyncPhases(ctx, c, "initial", "incremental")
}

func RsyncSmallFileDataset(ctx context.Context, c *CaseContext) error {
	return runRsyncPhases(ctx, c, "dataset")
}

func TarBackupRestore(ctx context.Context, c *CaseContext) error {
	return runRsyncPhases(ctx, c, "archive")
}

func runRsyncPhases(ctx context.Context, c *CaseContext, phases ...string) error {
	if c == nil {
		return fmt.Errorf("rsync context required")
	}
	writer, writerOK := c.Client.(rsyncClient)
	reader, readerOK := c.Reader.(rsyncClient)
	if !writerOK || !readerOK || c.Checks == nil {
		return fmt.Errorf("rsync writer, reader and checks required")
	}
	for _, phase := range phases {
		_, result, err := writer.RsyncIncremental(ctx, "write", phase)
		if err = operation("rsync publish "+phase, result, err); err != nil {
			return err
		}
		if err = finalConsistencyBarrier(ctx, c, phase); err != nil {
			return err
		}
		difference, result, err := reader.RsyncIncremental(ctx, "read", phase)
		if err = operation("rsync compare "+phase, result, err); err != nil {
			return err
		}
		if err = c.Checks.Bool(phase+"-manifest", true, difference == ""); err != nil {
			return fmt.Errorf("%s: %w", difference, err)
		}
	}
	return nil
}
