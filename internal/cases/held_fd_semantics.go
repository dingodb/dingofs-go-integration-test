package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"dingofs-test/internal/report"
)

func heldClient(v any) (HeldFileClient, error) {
	h, ok := v.(HeldFileClient)
	if !ok {
		return nil, fmt.Errorf("client does not support held file descriptions")
	}
	return h, nil
}

func readWholeHeld(ctx context.Context, h HeldFileClient, size int) ([]byte, error) {
	var out []byte
	for off := int64(0); len(out) < size; off = int64(len(out)) {
		n := min(64<<10, size-len(out))
		b, r, err := h.ReadHeldAt(ctx, off, n)
		if err = operation("held positional read", r, err); err != nil {
			return nil, err
		}
		out = append(out, b...)
		if len(b) < n {
			break
		}
	}
	return out, nil
}

type heldVersion struct {
	outcome                       string
	firstOther                    int
	v1Bytes, v2Bytes, commonBytes int
	firstV1, firstV2, switches    int
}

func classifyHeldVersion(actual, v1, v2 []byte) heldVersion {
	if bytes.Equal(actual, v1) {
		return heldVersion{outcome: "FULL_V1", firstOther: -1}
	}
	if bytes.Equal(actual, v2) {
		return heldVersion{outcome: "FULL_V2", firstOther: -1}
	}
	if len(actual) != len(v1) || len(v1) != len(v2) {
		return heldVersion{outcome: "OTHER", firstOther: min(len(actual), min(len(v1), len(v2)))}
	}
	// Count only unambiguous bytes. Keep the evidence bounded even if
	// every other byte changes generation.
	m := heldVersion{outcome: "MIXED_V1_V2", firstOther: -1, firstV1: -1, firstV2: -1}
	last := 0
	for i := range actual {
		switch {
		case actual[i] == v1[i] && actual[i] == v2[i]:
			m.commonBytes++
		case actual[i] == v1[i]:
			if m.firstV1 < 0 {
				m.firstV1 = i
			}
			m.v1Bytes++
			if last == 2 {
				m.switches++
			}
			last = 1
		case actual[i] == v2[i]:
			if m.firstV2 < 0 {
				m.firstV2 = i
			}
			m.v2Bytes++
			if last == 1 {
				m.switches++
			}
			last = 2
		default:
			return heldVersion{outcome: "OTHER", firstOther: i}
		}
	}
	return m
}

func recordHeldDiagnostic(c *CaseContext, phase string, published, started time.Time, actual, v1, v2 []byte) {
	if c.Observations == nil {
		return
	}
	elapsed := time.Since(published)
	version := classifyHeldVersion(actual, v1, v2)
	digest := sha256.Sum256(actual)
	detail := "outcome=" + version.outcome
	if version.firstOther >= 0 {
		detail += fmt.Sprintf(" first_other_offset=%d", version.firstOther)
	}
	details := []string{detail}
	if version.outcome == "MIXED_V1_V2" {
		details = append(details, fmt.Sprintf("v1_bytes=%d v2_bytes=%d common_bytes=%d first_v1=%d first_v2=%d switches=%d",
			version.v1Bytes, version.v2Bytes, version.commonBytes, version.firstV1, version.firstV2, version.switches))
	}
	*c.Observations = append(*c.Observations, report.VisibilityObservation{
		Phase:                phase,
		PhaseStartedUnixNano: published.UnixNano(),
		RoundStartedElapsed:  started.Sub(published),
		Elapsed:              elapsed,
		Attempt:              1,
		Length:               len(actual),
		Digest:               hex.EncodeToString(digest[:]),
		PathMismatches:       details,
	})
}

func WriteDuringReadConsistency(ctx context.Context, c *CaseContext) error {
	return writeDuringReadPhases(ctx, c, directDataPhases(ctx))
}
func writeDuringReadPhases(_ context.Context, c *CaseContext, begin workflowBegin) error {
	return runOverwriteReopen(c, true, begin)
}
func WriteDuringReadReopenOnly(ctx context.Context, c *CaseContext) error {
	return runOverwriteReopen(c, false, directDataPhases(ctx))
}
func runOverwriteReopen(c *CaseContext, readOld bool, begin workflowBegin) (result error) {
	ctx, err := begin("打开并读取旧版本")
	if err != nil {
		return err
	}
	h, err := heldClient(c.Reader)
	if err != nil {
		return err
	}
	name := c.paramString("filename", "payload")
	sz := c.paramSize("version_size", 4<<20)
	v1 := bytes.Repeat([]byte{0x35}, int(sz))
	v2 := bytes.Repeat([]byte{0xca}, int(sz))
	r, err := c.Client.WriteFile(ctx, name, v1)
	if err = operation("publish v1", r, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "held_fd_semantics"); barrierErr != nil {
		return barrierErr
	}
	r, err = h.OpenHeld(ctx, name, false)
	if err = operation("open held", r, err); err != nil {
		return err
	}
	opened := true
	defer func() {
		if opened {
			closed, closeErr := h.CloseHeld(context.WithoutCancel(ctx))
			result = errors.Join(result, operation("release held file", closed, closeErr))
		}
	}()
	first, rr, err := h.ReadHeldAt(ctx, 0, 64<<10)
	if err = operation("read first", rr, err); err != nil {
		return err
	}
	if c.ConsistencyContract == "final-consistency" {
		if err := c.Checks.Content("v1-prefix-content", v1[:min(len(v1), 64<<10)], first); err != nil {
			return err
		}
	}
	ctx, err = begin("覆盖写入新版本")
	if err != nil {
		return err
	}
	r, err = c.Client.WriteFile(ctx, name, v2)
	published := time.Now()
	if err = operation("publish v2", r, err); err != nil {
		return err
	}
	if c.ConsistencyContract == "final-consistency" {
		if err := c.Checks.Length("overwrite-length", int64(len(v2)), r.Bytes); err != nil {
			return err
		}
		windowOperation := "关闭旧句柄并立即重新打开"
		if readOld {
			windowOperation = "观察覆盖后的旧句柄"
		}
		ctx, err = begin(windowOperation)
		if err != nil {
			return err
		}
		if err := c.waitForUpdate(ctx, "held-rewrite", published); err != nil {
			return err
		}
		if err := finalConsistencyBarrierAt(ctx, c, "held-rewrite", published); err != nil {
			return err
		}
		if readOld {
			heldStart := time.Now()
			held, err := readWholeHeld(ctx, h, int(sz))
			if err != nil {
				return err
			}
			recordHeldDiagnostic(c, "held-fd-diagnostic", published, heldStart, held, v1, v2)
			if err = c.Checks.Bool("held-read", true, true); err != nil {
				return err
			}
			ctx, err = begin("关闭旧句柄并重新打开")
			if err != nil {
				return err
			}
		}
		r, err = h.CloseHeld(ctx)
		if err = operation("close held before reopen", r, err); err != nil {
			return err
		}
		opened = false
		reopenStart := time.Now()
		r, err = h.OpenHeld(ctx, name, false)
		opened = err == nil && r.Errno == 0
		if err == nil {
			if err := c.Checks.Errno("reopened", 0, r.Errno); err != nil {
				return err
			}
		}
		if err = operation("reopen held", r, err); err != nil {
			return err
		}
		ctx, err = begin("通过新句柄校验新版")
		if err != nil {
			return err
		}
		// Include EOF in the length check, so trailing stale bytes fail it.
		got, err := readWholeHeld(ctx, h, len(v2)+1)
		if err != nil {
			return err
		}
		recordHeldDiagnostic(c, "reopened-fd-diagnostic", published, reopenStart, got, v1, v2)
		return errorsJoin(
			c.Checks.Length("reopen-length", int64(len(v2)), int64(len(got))),
			c.Checks.Content("reopen-content", v2, got),
		)
	}
	rest, err := readWholeHeld(ctx, h, int(sz))
	if err != nil {
		return err
	}
	actual := append(first, rest[min(len(rest), len(first)):]...)
	valid := bytes.Equal(actual, v1) || bytes.Equal(actual, v2)
	return c.Checks.Bool("single-version", true, valid)
}

func RenameOpenFDPersistence(ctx context.Context, c *CaseContext) error {
	return renameOpenFDPhases(ctx, c, directDataPhases(ctx))
}
func renameOpenFDPhases(ctx context.Context, c *CaseContext, begin workflowBegin) (result error) {
	ctx, err := begin("记录打开句柄的初始状态")
	if err != nil {
		return err
	}

	h, err := heldClient(c.Client)
	if err != nil {
		return err
	}
	name := c.paramString("filename", "payload")
	moved := name + "-moved"
	data := []byte("held-rename-content")
	r, err := c.Client.WriteFile(ctx, name, data)
	if err = operation("create", r, err); err != nil {
		return err
	}
	r, err = h.OpenHeld(ctx, name, false)
	if err = operation("open held", r, err); err != nil {
		return err
	}
	defer func() {
		closed, closeErr := h.CloseHeld(context.WithoutCancel(ctx))
		result = errors.Join(result, operation("release held file", closed, closeErr))
	}()
	before, r, err := h.StatHeld(ctx)
	if err = operation("stat held", r, err); err != nil {
		return err
	}
	if err = c.Checks.Length("original-size", int64(len(data)), before.Size); err != nil {
		return err
	}
	ctx, err = begin("改名并保留原句柄")
	if err != nil {
		return err
	}
	r, err = c.WriterMetadata.Rename(ctx, name, moved)
	if err = operation("rename", r, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("renamed", 0, r.Errno); err != nil {
		return err
	}
	ctx, err = begin("通过原句柄核对内容和身份")
	if err != nil {
		return err
	}
	got, err := readWholeHeld(ctx, h, len(data)+1)
	if err != nil {
		return err
	}
	after, r, err := h.StatHeld(ctx)
	if err = operation("stat held after", r, err); err != nil {
		return err
	}
	return errorsJoin(c.Checks.Content("held-content", data, got), c.Checks.Bool("held-inode", true, before.Inode == after.Inode))
}

func TruncateOpenFDVisibility(ctx context.Context, c *CaseContext) error {
	return truncateOpenFDPhases(ctx, c, directDataPhases(ctx))
}
func truncateOpenFDPhases(ctx context.Context, c *CaseContext, begin workflowBegin) (result error) {
	ctx, err := begin("发布文件并保留读句柄")
	if err != nil {
		return err
	}

	h, err := heldClient(c.Reader)
	if err != nil {
		return err
	}
	m, ok := c.Client.(MutationClient)
	if !ok {
		return fmt.Errorf("writer truncate required")
	}
	name := c.paramString("filename", "payload")
	data := []byte("abcdefgh")
	r, err := c.Client.WriteFile(ctx, name, data)
	if err = operation("create", r, err); err != nil {
		return err
	}
	// Open before truncation. Only the mutation starts the reader's inode TTL.
	r, err = h.OpenHeld(ctx, name, false)
	if err = operation("open held", r, err); err != nil {
		return err
	}
	defer func() {
		closed, closeErr := h.CloseHeld(context.WithoutCancel(ctx))
		result = errors.Join(result, operation("release held file", closed, closeErr))
	}()
	if err = c.Checks.Errno("opened", 0, r.Errno); err != nil {
		return err
	}
	ctx, err = begin("将文件截断至三字节")
	if err != nil {
		return err
	}
	r, err = m.Truncate(ctx, name, 3)
	published := time.Now()
	if err = operation("truncate", r, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("truncated", 0, r.Errno); err != nil {
		return err
	}
	ctx, err = begin("从原句柄核对截断结果")
	if err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "truncate", published); barrierErr != nil {
		return barrierErr
	}
	got, err := readWholeHeld(ctx, h, len(data)+1)
	if err != nil {
		return err
	}
	meta, r, err := h.StatHeld(ctx)
	if err = operation("stat held", r, err); err != nil {
		return err
	}
	return errorsJoin(c.Checks.Content("truncated-content", []byte("abc"), got), c.Checks.Length("truncated-size", 3, meta.Size))
}

func HardlinkOpenFDLifecycle(ctx context.Context, c *CaseContext) error {
	return hardlinkOpenFDPhases(ctx, c, directDataPhases(ctx))
}
func hardlinkOpenFDPhases(ctx context.Context, c *CaseContext, begin workflowBegin) (result error) {
	ctx, err := begin("发布文件并创建硬链接")
	if err != nil {
		return err
	}

	h, err := heldClient(c.Reader)
	if err != nil {
		return err
	}
	l, ok := c.Client.(LinkClient)
	if !ok {
		return fmt.Errorf("hardlink support required")
	}
	name, alias := "payload", "alias"
	data := []byte("hardlink-held-content")
	r, err := c.Client.WriteFile(ctx, name, data)
	if err = operation("create", r, err); err != nil {
		return err
	}
	r, err = l.Link(ctx, name, alias)
	linkedAt := time.Now()
	if err = operation("link", r, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("linked", 0, r.Errno); err != nil {
		return err
	}
	ctx, err = begin("通过别名保留读句柄")
	if err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "held_fd_semantics", linkedAt); barrierErr != nil {
		return barrierErr
	}
	r, err = h.OpenHeld(ctx, alias, false)
	if err = operation("open held", r, err); err != nil {
		return err
	}
	defer func() {
		closed, closeErr := h.CloseHeld(context.WithoutCancel(ctx))
		result = errors.Join(result, operation("release held file", closed, closeErr))
	}()
	if err = c.Checks.Errno("opened", 0, r.Errno); err != nil {
		return err
	}
	ctx, err = begin("删除原路径和硬链接")
	if err != nil {
		return err
	}
	r, err = c.Client.Remove(ctx, name)
	if err = operation("unlink original", r, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("unlinked-original", 0, r.Errno); err != nil {
		return err
	}
	r, err = c.Client.Remove(ctx, alias)
	unlinkedAt := time.Now()
	if err = operation("unlink alias", r, err); err != nil {
		return err
	}
	if err = c.Checks.Errno("unlinked-alias", 0, r.Errno); err != nil {
		return err
	}
	ctx, err = begin("删除后从原句柄读回数据")
	if err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "held_fd_semantics", unlinkedAt); barrierErr != nil {
		return barrierErr
	}
	got, err := readWholeHeld(ctx, h, len(data)+1)
	if err != nil {
		return err
	}
	return c.Checks.Content("held-content", data, got)
}

func errorsJoin(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
