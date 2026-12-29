package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/observation"
	"dingofs-test/internal/report"
	"fmt"
	"slices"
	"syscall"
	"time"
)

// WritebackRenamePublish verifies the first open of a warmed destination after
// an fsynced temporary file replaces it.
func WritebackRenamePublish(ctx context.Context, c *CaseContext) error {
	return writebackRenamePublishPhases(ctx, c, directDataPhases(ctx))
}

func writebackRenamePublishPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布并读取原文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader and rename replacement required")
	}
	syncer, ok := c.Client.(SyncClient)
	if !ok {
		return fmt.Errorf("writer lacks fsync publication")
	}
	renamer, ok := c.Client.(RenameReplaceClient)
	if !ok {
		return fmt.Errorf("writer lacks rename replacement")
	}
	size := c.paramSize("version_size", 4096)
	name := c.paramString("filename", "payload")
	v1, e := check.Payload(c.Seed, name, 1, 0, size)
	if e != nil {
		return e
	}
	v2, e := check.Payload(c.Seed, name, 2, 0, size)
	if e != nil {
		return e
	}
	if e = writeStageVersion(ctx, syncer, name, v1); e != nil {
		return e
	}
	if e = c.Checks.Bool("baseline-published", true, true); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, v1, "baseline", c.ConsistencyWindow, "baseline-visible"); e != nil {
		return e
	}
	if e = c.Checks.Bool("baseline-visible", true, true); e != nil {
		return e
	}
	ctx, phaseErr = begin("同步临时文件后改名替换")
	if phaseErr != nil {
		return phaseErr
	}
	if e = writeStageVersion(ctx, syncer, name+"-next", v2); e != nil {
		return e
	}
	if e = c.Checks.Bool("temporary-fsynced", true, true); e != nil {
		return e
	}
	r, x := renamer.RenameReplace(ctx, name+"-next", name)
	if e = operation("rename publish", r, x); e != nil {
		return e
	}
	if e = c.Checks.Bool("rename-published", true, true); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, v2, "published", c.ConsistencyWindow, "first-open-new"); e != nil {
		return e
	}
	if e = c.Checks.Bool("first-open-new", true, true); e != nil {
		return e
	}
	exists, probe, x := c.Reader.Exists(ctx, name+"-next")
	if e = operation("temporary path absent", probe, x); e != nil {
		return e
	}
	return c.Checks.Bool("temporary-absent", false, exists)
}

// WritebackRenameHeldFD distinguishes a retained old descriptor from a new
// first open after rename replacement.
func WritebackRenameHeldFD(ctx context.Context, c *CaseContext) error {
	return writebackRenameHeldFDPhases(ctx, c, directDataPhases(ctx))
}

func writebackRenameHeldFDPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布原文件并保留句柄")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Clients["client3"] == nil || c.Checks == nil {
		return fmt.Errorf("three clients and rename replacement required")
	}
	syncer, ok := c.Client.(SyncClient)
	if !ok {
		return fmt.Errorf("writer lacks fsync publication")
	}
	renamer, ok := c.Client.(RenameReplaceClient)
	if !ok {
		return fmt.Errorf("writer lacks rename replacement")
	}
	held, ok := c.Clients["client3"].(heldReader)
	if !ok {
		return fmt.Errorf("second reader lacks held FD")
	}
	name := c.paramString("filename", "payload")
	size := c.paramSize("version_size", 4096)
	v1, e := check.Payload(c.Seed, name, 1, 0, size)
	if e != nil {
		return e
	}
	v2, e := check.Payload(c.Seed, name, 2, 0, size)
	if e != nil {
		return e
	}
	if e = writeStageVersion(ctx, syncer, name, v1); e != nil {
		return e
	}
	if e = c.Checks.Bool("old-published", true, true); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, v1, "old", c.ConsistencyWindow, "old-warmed"); e != nil {
		return e
	}
	if e = c.Checks.Bool("old-warmed", true, true); e != nil {
		return e
	}
	r, x := held.OpenReadHeld(ctx, name)
	if e = operation("hold old FD", r, x); e != nil {
		return e
	}
	defer held.CloseReadHeld(context.WithoutCancel(ctx))
	if e = c.Checks.Bool("old-fd-held", true, true); e != nil {
		return e
	}
	ctx, phaseErr = begin("替换路径并区分新旧句柄")
	if phaseErr != nil {
		return phaseErr
	}
	if e = writeStageVersion(ctx, syncer, name+"-next", v2); e != nil {
		return e
	}
	if e = c.Checks.Bool("temporary-fsynced", true, true); e != nil {
		return e
	}
	r, x = renamer.RenameReplace(ctx, name+"-next", name)
	if e = operation("rename replacement", r, x); e != nil {
		return e
	}
	if e = c.Checks.Bool("rename-published", true, true); e != nil {
		return e
	}
	published := time.Now()
	old, read, x := held.ReadHeld(ctx)
	if e = operation("read old FD", read, x); e != nil {
		return e
	}
	if e = c.Checks.Content("old-fd-content", v1, old); e != nil {
		return e
	}
	if e = finalConsistencyBarrierAt(ctx, c, "new", published); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, v2, "new", c.ConsistencyWindow, "new-first-open"); e != nil {
		return e
	}
	if e = c.Checks.Bool("new-first-open", true, true); e != nil {
		return e
	}
	closeResult, x := held.CloseReadHeld(ctx)
	return operation("close old FD", closeResult, x)
}

// WritebackRecreateInode holds the old inode alive while checking that a
// recreated path has a distinct inode and fresh content on another mount.
func WritebackRecreateInode(ctx context.Context, c *CaseContext) error {
	return writebackRecreateInodePhases(ctx, c, directDataPhases(ctx))
}

func writebackRecreateInodePhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布原 inode 并保留句柄")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Clients["client3"] == nil || c.Checks == nil {
		return fmt.Errorf("three clients required")
	}
	syncer, ok := c.Client.(SyncClient)
	if !ok {
		return fmt.Errorf("writer lacks fsync publication")
	}
	held, ok := c.Clients["client3"].(heldReader)
	if !ok {
		return fmt.Errorf("second reader lacks held FD")
	}
	writerMeta, ok := c.Client.(MetadataClient)
	if !ok {
		return fmt.Errorf("writer lacks stat")
	}
	readerMeta, ok := c.Reader.(MetadataClient)
	if !ok {
		return fmt.Errorf("reader lacks stat")
	}
	name := c.paramString("filename", "payload")
	size := c.paramSize("version_size", 4096)
	v1, e := check.Payload(c.Seed, name, 1, 0, size)
	if e != nil {
		return e
	}
	v2, e := check.Payload(c.Seed, name, 2, 0, size)
	if e != nil {
		return e
	}
	if e = writeStageVersion(ctx, syncer, name, v1); e != nil {
		return e
	}
	if e = c.Checks.Bool("old-published", true, true); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, v1, "old", c.ConsistencyWindow, "old-visible"); e != nil {
		return e
	}
	if e = c.Checks.Bool("old-visible", true, true); e != nil {
		return e
	}
	old, stat, x := writerMeta.Stat(ctx, name)
	if e = operation("stat old inode", stat, x); e != nil {
		return e
	}
	if old.Inode == 0 {
		return fmt.Errorf("old inode unavailable")
	}
	if e = c.Checks.Bool("old-inode-known", true, true); e != nil {
		return e
	}
	r, x := held.OpenReadHeld(ctx, name)
	if e = operation("hold old inode", r, x); e != nil {
		return e
	}
	defer held.CloseReadHeld(context.WithoutCancel(ctx))
	if e = c.Checks.Bool("old-fd-held", true, true); e != nil {
		return e
	}
	ctx, phaseErr = begin("删除重建后验证 inode 与句柄")
	if phaseErr != nil {
		return phaseErr
	}
	r, x = c.Client.Remove(ctx, name)
	if e = operation("unlink old inode", r, x); e != nil {
		return e
	}
	if err := finalConsistencyBarrier(ctx, c, "unlink-old"); err != nil {
		return err
	}
	exists, probe, x := c.Reader.Exists(ctx, name)
	if e = operation("old path removed", probe, x); e != nil {
		return e
	}
	if e = c.Checks.Bool("path-absent", false, exists); e != nil {
		return e
	}
	if e = writeStageVersion(ctx, syncer, name, v2); e != nil {
		return e
	}
	if e = c.Checks.Bool("new-published", true, true); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, v2, "new", c.ConsistencyWindow, "new-visible"); e != nil {
		return e
	}
	if e = c.Checks.Bool("new-visible", true, true); e != nil {
		return e
	}
	fresh, stat, x := readerMeta.Stat(ctx, name)
	if e = operation("stat new inode", stat, x); e != nil {
		return e
	}
	if e = c.Checks.Bool("inode-changed", true, fresh.Inode != 0 && fresh.Inode != old.Inode); e != nil {
		return e
	}
	data, read, x := held.ReadHeld(ctx)
	if e = operation("read old inode", read, x); e != nil {
		return e
	}
	if e = c.Checks.Content("old-fd-content", v1, data); e != nil {
		return e
	}
	closeResult, x := held.CloseReadHeld(ctx)
	return operation("close old FD", closeResult, x)
}

// RemoteMetadataMatrix checks namespace and stat updates on a warmed remote
// cache reader after completed write, truncate and rename operations.
func RemoteMetadataMatrix(ctx context.Context, c *CaseContext) error {
	return phasesRemoteMetadataMatrix(ctx, c, directMetadataPhase(ctx))
}

func phasesRemoteMetadataMatrix(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("同步创建并核验元数据")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader and metadata required")
	}
	writerMeta, ok := c.Client.(MetadataClient)
	if !ok {
		return fmt.Errorf("writer lacks metadata")
	}
	readerMeta, ok := c.Reader.(MetadataClient)
	if !ok {
		return fmt.Errorf("reader lacks metadata")
	}
	syncer, ok := c.Client.(SyncClient)
	if !ok {
		return fmt.Errorf("writer lacks fsync publication")
	}
	boundary, ok := c.Client.(BoundaryClient)
	if !ok {
		return fmt.Errorf("writer lacks synced truncate")
	}
	name := c.paramString("filename", "payload")
	size := c.paramSize("version_size", 4096)
	v1, e := check.Payload(c.Seed, name, 1, 0, size)
	if e != nil {
		return e
	}
	v2, e := check.Payload(c.Seed, name, 2, 0, size)
	if e != nil {
		return e
	}
	if e = writeStageVersion(ctx, syncer, name, v1); e != nil {
		return e
	}
	if e = c.Checks.Bool("create-published", true, true); e != nil {
		return e
	}
	if e = verifyMetadataPhase(ctx, c, name, v1, "created"); e != nil {
		return e
	}
	ctx, phaseErr = begin("同步覆盖并核验元数据")
	if phaseErr != nil {
		return phaseErr
	}
	if e = writeStageVersion(ctx, syncer, name, v2); e != nil {
		return e
	}
	if e = c.Checks.Bool("overwrite-published", true, true); e != nil {
		return e
	}
	if e = verifyMetadataPhase(ctx, c, name, v2, "overwritten"); e != nil {
		return e
	}
	ctx, phaseErr = begin("同步截断并核验元数据")
	if phaseErr != nil {
		return phaseErr
	}
	r, x := boundary.TruncateSync(ctx, name, int64(size/2))
	if e = operation("truncate and sync", r, x); e != nil {
		return e
	}
	if e = c.Checks.Bool("truncate-published", true, true); e != nil {
		return e
	}
	if e = verifyMetadataPhase(ctx, c, name, v2[:size/2], "truncated"); e != nil {
		return e
	}
	ctx, phaseErr = begin("改名并核验新旧目录项")
	if phaseErr != nil {
		return phaseErr
	}
	renamed := name + "-moved"
	observation.Capture(ctx, "before-rename", "")
	r, x = writerMeta.Rename(ctx, name, renamed)
	renamedAt := time.Now()
	if e = operation("rename", r, x); e != nil {
		return e
	}
	if e = c.Checks.Bool("rename-published", true, true); e != nil {
		return e
	}
	written, e := writerAtPublication(ctx, c, renamed, int64(size/2), "renamed", renamedAt)
	if e != nil {
		return e
	}
	_, probe, x := readerMeta.Stat(ctx, name)
	if x != nil {
		return x
	}
	firstErrno := probe.Errno
	firstProbeAt := time.Now()
	if e = checkMetadataPhase(ctx, c, renamed, v2[:size/2], "renamed", written); e != nil {
		return e
	}
	if firstErrno == 0 && c.Observations != nil {
		names, dir, dirErr := readerMeta.ReadDir(ctx)
		listed := report.VisibilityObservation{Phase: "rename-old-path-readdir", Attempt: 1, Elapsed: time.Since(renamedAt), Errno: dir.Errno, Names: names}
		if dirErr != nil {
			listed.PathMismatches = []string{dirErr.Error()}
		}
		*c.Observations = append(*c.Observations, listed)
		data, read, readErr := c.Reader.ReadFile(ctx, name)
		opened := report.VisibilityObservation{Phase: "rename-old-path-open-read", Attempt: 1, Elapsed: time.Since(renamedAt), Errno: read.Errno, Length: len(data)}
		if readErr != nil {
			opened.PathMismatches = []string{readErr.Error()}
		}
		*c.Observations = append(*c.Observations, opened)
	}
	if c.Observations != nil {
		*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: "old-path-stat", Attempt: 1, PhaseStartedUnixNano: renamedAt.UnixNano(), Elapsed: firstProbeAt.Sub(renamedAt), Errno: firstErrno})
	}
	observation.Capture(ctx, "after-rename", "")
	if e = c.Checks.Errno("old-path-enoent", int(syscall.ENOENT), firstErrno); e != nil {
		return e
	}
	names, dir, x := readerMeta.ReadDir(ctx)
	if e = operation("reader readdir", dir, x); e != nil {
		return e
	}
	return c.Checks.Bool("directory-renamed", true, slices.Contains(names, renamed) && !slices.Contains(names, name))
}
func verifyMetadataPhase(ctx context.Context, c *CaseContext, name string, want []byte, phase string) error {
	writer, err := writerAtPublication(ctx, c, name, int64(len(want)), phase, time.Now())
	if err != nil {
		return err
	}
	return checkMetadataPhase(ctx, c, name, want, phase, writer)
}

// Capture the writer's view immediately. Only the other mount gets a TTL window.
func writerAtPublication(ctx context.Context, c *CaseContext, name string, size int64, phase string, published time.Time) (executor.FileMetadata, error) {
	writer, wr, x := c.Client.(MetadataClient).Stat(ctx, name)
	if e := operation("writer stat", wr, x); e != nil {
		return writer, e
	}
	if writer.Size != size || writer.IsDir {
		return writer, c.Checks.Bool(phase+"-stat", true, false)
	}
	return writer, finalConsistencyBarrierAt(ctx, c, phase, published)
}

func checkMetadataPhase(ctx context.Context, c *CaseContext, name string, want []byte, phase string, writer executor.FileMetadata) error {
	reader, rr, x := c.Reader.(MetadataClient).Stat(ctx, name)
	if e := operation("reader stat", rr, x); e != nil {
		return e
	}
	if e := c.Checks.Bool(phase+"-stat", true, writer.Size == int64(len(want)) && reader.Size == writer.Size && reader.Mode == writer.Mode && reader.Inode == writer.Inode && !reader.IsDir); e != nil {
		return e
	}
	data, read, x := c.Reader.ReadFile(ctx, name)
	if e := operation("reader content", read, x); e != nil {
		return e
	}
	if e := c.Checks.Content(phase+"-content", want, data); e != nil {
		return e
	}
	names, dir, x := c.Reader.(MetadataClient).ReadDir(ctx)
	if e := operation("reader readdir", dir, x); e != nil {
		return e
	}
	return c.Checks.Bool(phase+"-directory", true, slices.Contains(names, name))
}
