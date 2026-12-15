package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/observation"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// WritebackStaleStageNoReplay verifies that draining an older writer's local
// stage cannot replace a later fsynced version published by another client.
func WritebackStaleStageNoReplay(ctx context.Context, c *CaseContext) error {
	return writebackStaleStageNoReplayPhases(ctx, c, directDataPhases(ctx))
}

func writebackStaleStageNoReplayPhases(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("发布旧版并确认旧块待上传")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.Clients["client3"] == nil || c.Checks == nil || c.StageFileCheckpoint == nil || c.PrepareOwnerTransfer == nil || c.TransferOwner == nil || c.StopClient == nil || c.RestartClient == nil {
		return fmt.Errorf("three clients, stage observation and normal lifecycle control required")
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("stale stage requires close-to-open contract")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	size := c.paramSize("version_size", 8<<20)
	name := c.paramString("filename", "payload")
	v1, err := check.Payload(c.Seed, name, 1, 0, size)
	if err != nil {
		return err
	}
	v2, err := check.Payload(c.Seed, name, 2, 0, size)
	if err != nil {
		return err
	}
	if bytes.Equal(v1, v2) {
		return fmt.Errorf("versions must differ")
	}
	a, ok := c.Client.(SyncClient)
	if !ok {
		return fmt.Errorf("old writer lacks sync operations")
	}
	token := fmt.Sprintf("%x", sha256.Sum256(append([]byte("stage-owner:"), v1...)))[:32]
	if err = writeStageVersion(ctx, a, ".owner", []byte(token)); err != nil {
		return err
	}
	if err = writeStageVersion(ctx, a, name, v1); err != nil {
		return err
	}
	if err = c.Checks.Bool("v1-published", true, true); err != nil {
		return err
	}
	if err = checkStageReader(ctx, c, name, v1, window, "v1-visible"); err != nil {
		return err
	}
	if err = c.PrepareOwnerTransfer(ctx, token, v1); err != nil {
		return fmt.Errorf("verify V1 on new writer before rewrite: %w", err)
	}
	observation.Capture(ctx, "before-stage-write", "client1")
	if _, err = c.StageFileCheckpoint(ctx, "before-rewrite"); err != nil {
		return &InconclusiveError{Reason: err.Error()}
	}
	finishSample := observation.During(ctx, "stage-write", "client1")
	stagedWrite, e := c.Client.WriteFile(ctx, name, v1)
	finishSample()
	if err = operation("old writer stage rewrite", stagedWrite, e); err != nil {
		return err
	}
	if err = c.Checks.Length("old-stage-write", int64(len(v1)), stagedWrite.Bytes); err != nil {
		return err
	}
	staged, err := c.StageFileCheckpoint(ctx, "before-transfer")
	if err != nil {
		return &InconclusiveError{Reason: "old writer stage cannot be observed: " + err.Error()}
	}
	if staged == 0 {
		return &InconclusiveError{Reason: "old writer has no staged blocks before ownership transfer"}
	}
	if err = c.Checks.Bool("stage-pending", true, true); err != nil {
		return err
	}
	ctx, phaseErr = begin("移交所有权并发布新版")
	if phaseErr != nil {
		return phaseErr
	}
	owner, err := c.TransferOwner(ctx, "client1", "client3", token, v1)
	if err != nil {
		return fmt.Errorf("transfer publication ownership: %w", err)
	}
	b, ok := owner.(SyncClient)
	if !ok {
		return fmt.Errorf("new writer lacks sync operations")
	}
	if err = writeStageVersion(ctx, b, name, v2); err != nil {
		return err
	}
	if err = c.Checks.Bool("v2-published", true, true); err != nil {
		return err
	}
	{
		n, e := c.StageFileCheckpoint(ctx, "after-v2-publish")
		if e != nil {
			return &InconclusiveError{Reason: e.Error()}
		}
		if n == 0 {
			return &InconclusiveError{Reason: "no tracked V1 block remained staged after V2 publication"}
		}
	}
	if err = checkStageReader(ctx, c, name, v2, window, "v2-visible"); err != nil {
		return err
	}
	ctx, phaseErr = begin("卸载旧写端并确认新版稳定")
	if phaseErr != nil {
		return phaseErr
	}
	if err = c.StopClient(ctx, "client1"); err != nil {
		return fmt.Errorf("normal old-writer unmount: %w", err)
	}
	if err = c.Checks.Bool("old-writer-stopped", true, true); err != nil {
		return err
	}
	{
		n, e := c.StageFileCheckpoint(ctx, "old-writer-stopped")
		if e != nil {
			return &InconclusiveError{Reason: e.Error()}
		}
		if n == 0 {
			return &InconclusiveError{Reason: "old writer did not confirm a successful PUT for the V1 blocks tracked after V2 publication"}
		}
	}
	count := 20
	if raw := c.paramString("read_count", ""); raw != "" {
		count, err = strconv.Atoi(raw)
		if err != nil || count < 2 || count > 100 {
			return fmt.Errorf("invalid read_count %q", raw)
		}
	}
	for i := 0; i < count; i++ {
		actual, result, e := c.Reader.ReadFile(ctx, name)
		if e = operation("cold reader after stage drain", result, e); e != nil {
			return e
		}
		if result.Errno != 0 || !bytes.Equal(actual, v2) {
			return errors.Join(c.Checks.Content("v2-stable", v2, actual), fmt.Errorf("stale or incomplete version after old stage drain at read %d", i+1))
		}
		if i+1 < count {
			timer := time.NewTimer(100 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	if err = c.Checks.Bool("v2-stable", true, true); err != nil {
		return err
	}
	cold, err := c.RestartClient(ctx, "client2")
	if err != nil {
		return fmt.Errorf("normal cold-reader remount: %w", err)
	}
	if err = c.Checks.Bool("cold-reader-remounted", true, true); err != nil {
		return err
	}
	got, result, e := cold.ReadFile(ctx, name)
	if err = operation("cold reader first open after remount", result, e); err != nil {
		return err
	}
	return c.Checks.Content("v2-after-remount", v2, got)
}

func writeStageVersion(ctx context.Context, client SyncClient, name string, data []byte) (err error) {
	r, e := client.WriteFileSyncOpen(ctx, name, data)
	if err = operation("write and fsync "+name, r, e); err != nil {
		return err
	}
	if r.Bytes != int64(len(data)) {
		return fmt.Errorf("short synced write %s: %d/%d", name, r.Bytes, len(data))
	}
	r, e = client.ReleaseFile(ctx)
	return operation("close synced "+name, r, e)
}

func checkStageReader(ctx context.Context, c *CaseContext, name string, want []byte, window time.Duration, key string) error {
	got, _, _, err := waitContent(ctx, c.Reader, name, want, window, time.Now(), c.ConsistencyContract, key, c.Observations)
	if err != nil {
		return err
	}
	return c.Checks.Content(key, want, got)
}
