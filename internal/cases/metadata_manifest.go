package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"sync"
)

func MetadataCrossClientManifest(ctx context.Context, c *CaseContext) error {
	return phasesMetadataCrossClientManifest(ctx, c, directMetadataPhase(ctx))
}

func phasesMetadataCrossClientManifest(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建清单数据集")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader and checks required")
	}
	writerManifest, ok := c.Client.(ManifestClient)
	if !ok {
		return fmt.Errorf("writer lacks manifest capability")
	}
	readerManifest, ok := c.Reader.(ManifestClient)
	if !ok {
		return fmt.Errorf("reader lacks manifest capability")
	}
	directory, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("writer lacks directory capability")
	}
	count := c.paramInt("entry_count", 10000)
	if count < 1 || count > 10000 {
		return fmt.Errorf("invalid entry_count %d", count)
	}
	root := c.paramString("directory", "manifest")
	result, err := directory.Mkdir(ctx, root)
	if err = operation("create manifest root", result, err); err != nil {
		return err
	}
	if batch, ok := c.Client.(interface {
		CreateManifestFiles(context.Context, string, uint64, int) (executor.OpResult, error)
	}); ok {
		written, e := batch.CreateManifestFiles(ctx, root, c.Seed, count)
		if e = operation("create manifest files", written, e); e != nil {
			return e
		}
	} else {
		for i := 0; i < count; i++ {
			name := fmt.Sprintf("%s/f-%05d", root, i)
			payload, e := check.Payload(c.Seed, name, uint64(i+1), 0, 64)
			if e != nil {
				return e
			}
			written, e := c.Client.WriteFile(ctx, name, payload)
			if e = operation("create manifest file", written, e); e != nil {
				return fmt.Errorf("entry %d: %w", i, e)
			}
		}
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "metadata_manifest"); barrierErr != nil {
		return barrierErr
	}
	if err = c.Checks.Bool("writer-created", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("生成并比对两端清单")
	if phaseErr != nil {
		return phaseErr
	}
	// All writes and the publication barrier are complete. Scan the stable
	// tree on independent helpers. Join both before updating checks or
	// allowing either helper to clean up the tree, even on failure.
	var want executor.ManifestSummary
	var writerErr error
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		summary, op, e := writerManifest.BuildManifest(ctx, root)
		want, writerErr = summary, operation("writer manifest", op, e)
	}()
	got, op, e := readerManifest.BuildManifest(ctx, root)
	readerErr := operation("reader manifest", op, e)
	wg.Wait()
	if writerErr == nil {
		writerErr = c.Checks.Bool("writer-manifest", true, want.Entries == int64(count) && len(want.SHA256) == 64)
	}
	if err = errors.Join(writerErr, readerErr); err != nil {
		return err
	}
	equal := got.Entries == want.Entries && got.Files == want.Files && got.Directories == want.Directories && got.SHA256 == want.SHA256
	return c.Checks.Bool("reader-manifest", true, equal)
}
