package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"fmt"
)

// TwoWriterTruncateAppend transfers directory ownership normally and verifies
// serial truncate and append publications by a second writer.
func TwoWriterTruncateAppend(ctx context.Context, c *CaseContext) error {
	return twoWriterTruncateAppendPhases(ctx, c, directDataPhases(ctx))
}

func twoWriterTruncateAppendPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("第一写端发布原文件")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Clients["client3"] == nil || c.TransferOwner == nil || c.Checks == nil {
		return fmt.Errorf("three clients and guarded ownership transfer required")
	}
	a, ok := c.Client.(SyncClient)
	if !ok {
		return fmt.Errorf("first writer lacks sync publication")
	}
	name := c.paramString("filename", "payload")
	size := c.paramSize("version_size", 4096)
	v1, e := check.Payload(c.Seed, name, 1, 0, size)
	if e != nil {
		return e
	}
	v2, e := check.Payload(c.Seed, name, 2, 0, size/2)
	if e != nil {
		return e
	}
	tail, e := check.Payload(c.Seed, name, 3, 0, 128)
	if e != nil {
		return e
	}
	token := fmt.Sprintf("%x", sha256.Sum256(append([]byte("serial-owner:"), v1...)))[:32]
	if e = writeStageVersion(ctx, a, ".owner", []byte(token)); e != nil {
		return e
	}
	if e = writeStageVersion(ctx, a, name, v1); e != nil {
		return e
	}
	if e = c.Checks.Bool("writer-a-published", true, true); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, v1, "writer-a", c.ConsistencyWindow, "writer-a-visible"); e != nil {
		return e
	}
	if e = c.Checks.Bool("writer-a-visible", true, true); e != nil {
		return e
	}
	ctx, phaseErr = begin("移交所有权并截断")
	if phaseErr != nil {
		return phaseErr
	}
	owner, e := c.TransferOwner(ctx, "client1", "client3", token, v1)
	if e != nil {
		return e
	}
	if e = c.Checks.Bool("writer-b-owned", true, true); e != nil {
		return e
	}
	b, ok := owner.(SyncClient)
	if !ok {
		return fmt.Errorf("second writer lacks sync publication")
	}
	boundary, ok := owner.(BoundaryClient)
	if !ok {
		return fmt.Errorf("second writer lacks synced truncate")
	}
	mutation, ok := owner.(CTOMutationClient)
	if !ok {
		return fmt.Errorf("second writer lacks synced append")
	}
	r, x := boundary.TruncateSync(ctx, name, 0)
	if e = operation("writer B truncate and sync", r, x); e != nil {
		return e
	}
	if e = c.Checks.Bool("truncate-published", true, true); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, nil, "truncated", c.ConsistencyWindow, "truncate-visible"); e != nil {
		return e
	}
	if e = c.Checks.Bool("truncate-visible", true, true); e != nil {
		return e
	}
	ctx, phaseErr = begin("第二写端重写并验证")
	if phaseErr != nil {
		return phaseErr
	}
	if e = writeStageVersion(ctx, b, name, v2); e != nil {
		return e
	}
	if e = c.Checks.Bool("rewrite-published", true, true); e != nil {
		return e
	}
	if e = verifyGeneration(ctx, c, c.Reader, name, v2, "rewritten", c.ConsistencyWindow, "rewrite-visible"); e != nil {
		return e
	}
	if e = c.Checks.Bool("rewrite-visible", true, true); e != nil {
		return e
	}
	ctx, phaseErr = begin("追加并校验完整内容")
	if phaseErr != nil {
		return phaseErr
	}
	r, x = mutation.PublishMutation(ctx, name, executor.FileMutation{Kind: "append", Data: tail, Sync: true})
	if e = operation("writer B append and sync", r, x); e != nil {
		return e
	}
	if e = c.Checks.Length("append-complete", int64(len(tail)), r.Bytes); e != nil {
		return e
	}
	final := bytes.Clone(v2)
	final = append(final, tail...)
	if e = verifyGeneration(ctx, c, c.Reader, name, final, "appended", c.ConsistencyWindow, "append-visible"); e != nil {
		return e
	}
	return c.Checks.Bool("append-visible", true, true)
}
