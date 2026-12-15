package cases

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"
)

// SizeTransitionMatrix checks empty, 4 KiB, 4 MiB and 64 MiB size boundaries
// using a new first-open digest, metadata size and EOF probe after each sync.
func SizeTransitionMatrix(ctx context.Context, c *CaseContext) error {
	return sizeTransitionMatrixPhases(ctx, c, directDataPhases(ctx))
}

func sizeTransitionMatrixPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建一字节初始文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.WriterSync == nil || c.WriterBoundary == nil || c.ReaderCTO == nil || c.ReaderMetadata == nil || c.ReaderBoundary == nil || c.Checks == nil {
		return fmt.Errorf("size transition requires writer sync/boundary and reader integrity operations")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("size transition requires close-to-open contract")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	name := c.paramString("filename", "payload")
	if err = writeStageVersion(ctx, c.WriterSync, name, []byte{0x5a}); err != nil {
		return err
	}
	if err = c.Checks.Bool("initial-created", true, true); err != nil {
		return err
	}
	phases := []struct {
		name, operation string
		size            int
	}{
		{"empty", "截断为空文件并核验", 0},
		{"small", "扩展到小文件并核验零填充", c.paramSize("small_size", 4<<10)},
		{"medium", "扩展到中等文件并核验零填充", c.paramSize("medium_size", 4<<20)},
		{"large", "扩展到大文件并核验零填充", c.paramSize("large_size", 64<<20)},
	}
	for _, p := range phases {
		ctx, phaseErr = begin(p.operation)
		if phaseErr != nil {
			return phaseErr
		}
		r, e := c.WriterBoundary.TruncateSync(ctx, name, int64(p.size))
		if err = operation("writer truncate and sync "+p.name, r, e); err != nil {
			return err
		}
		if err = c.Checks.Bool("publish/"+p.name, true, true); err != nil {
			return err
		}
		zero := make([]byte, p.size)
		sum := sha256.Sum256(zero)
		if err = observeStrictCTO(ctx, c, p.name, fmt.Sprintf("%x", sum), int64(p.size), -1, time.Now(), window); err != nil {
			return err
		}
	}
	return nil
}
