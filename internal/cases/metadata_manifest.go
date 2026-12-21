package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"encoding/hex"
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
	expected, err := plannedManifest(c.Seed, root, count)
	if err != nil {
		return err
	}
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
	var writer executor.ManifestSummary
	var writerErr error
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		summary, op, e := scanStableManifest(ctx, writerManifest, root)
		writer, writerErr = summary, operation("writer manifest", op, e)
	}()
	got, op, e := scanStableManifest(ctx, readerManifest, root)
	readerErr := operation("reader manifest", op, e)
	wg.Wait()
	if writerErr == nil {
		writerErr = mutationCheck(c, "writer-manifest", checkPlannedManifest("writer", writer, expected))
	}
	if readerErr == nil {
		readerErr = mutationCheck(c, "reader-manifest", checkPlannedManifest("reader", got, expected))
	}
	if err = errors.Join(writerErr, readerErr); err != nil {
		return err
	}
	return c.Checks.Bool("metadata-match", true, writer.SHA256 == got.SHA256)
}

// Build the oracle before any filesystem operation. Inode and timestamp
// allocation is unknown in advance and still compared between clients.
func plannedManifest(seed uint64, root string, count int) (executor.ManifestSummary, error) {
	m := executor.ManifestSummary{Entries: int64(count), Files: int64(count)}
	full, segment := sha256.New(), sha256.New()
	for i := 0; i < count; i++ {
		leaf := fmt.Sprintf("f-%05d", i)
		payload, err := check.Payload(seed, root+"/"+leaf, uint64(i+1), 0, 64)
		if err != nil {
			return m, err
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(payload))
		posix.WriteContentRecord(full, leaf, "file", 64, digest)
		posix.WriteContentRecord(segment, leaf, "file", 64, digest)
		if (i+1)%posix.ManifestSegmentSize == 0 || i+1 == count {
			m.ContentSegments = append(m.ContentSegments, hex.EncodeToString(segment.Sum(nil)))
			segment.Reset()
		}
	}
	m.ContentSHA256 = hex.EncodeToString(full.Sum(nil))
	return m, nil
}
func checkPlannedManifest(role string, got, want executor.ManifestSummary) error {
	for i, digest := range want.ContentSegments {
		if i >= len(got.ContentSegments) || got.ContentSegments[i] != digest {
			first := i * posix.ManifestSegmentSize
			return fmt.Errorf("%s manifest differs in expected range f-%05d..f-%05d", role, first, min(first+posix.ManifestSegmentSize, int(want.Entries))-1)
		}
	}
	if got.Entries != want.Entries || got.Files != want.Files || got.Directories != 0 || len(got.ContentSegments) != len(want.ContentSegments) || got.ContentSHA256 != want.ContentSHA256 || len(got.SHA256) != 64 {
		return fmt.Errorf("%s manifest entries=%d files=%d directories=%d content=%s expected %d files content=%s", role, got.Entries, got.Files, got.Directories, got.ContentSHA256, want.Files, want.ContentSHA256)
	}
	return nil
}
