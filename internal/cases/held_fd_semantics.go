package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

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

func classifyHeldVersion(actual, v1, v2 []byte) (string, int) {
	if bytes.Equal(actual, v1) {
		return "FULL_V1", -1
	}
	if bytes.Equal(actual, v2) {
		return "FULL_V2", -1
	}
	if len(actual) != len(v1) || len(v1) != len(v2) {
		return "OTHER", min(len(actual), min(len(v1), len(v2)))
	}
	hasV1, hasV2 := false, false
	for i := range actual {
		switch actual[i] {
		case v1[i]:
			hasV1 = true
		case v2[i]:
			hasV2 = true
		default:
			return "OTHER", i
		}
	}
	if hasV1 && hasV2 {
		return "MIXED_V1_V2", -1
	}
	return "OTHER", 0
}

func recordHeldDiagnostic(c *CaseContext, phase string, actual, v1, v2 []byte) {
	if c.Observations == nil {
		return
	}
	outcome, firstOther := classifyHeldVersion(actual, v1, v2)
	digest := sha256.Sum256(actual)
	detail := "outcome=" + outcome
	if firstOther >= 0 {
		detail += fmt.Sprintf(" first_other_offset=%d", firstOther)
	}
	*c.Observations = append(*c.Observations, report.VisibilityObservation{
		Phase:          phase,
		Attempt:        1,
		Length:         len(actual),
		Digest:         hex.EncodeToString(digest[:]),
		PathMismatches: []string{detail},
	})
}

func WriteDuringReadConsistency(ctx context.Context, c *CaseContext) error {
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
			_, _ = h.CloseHeld(context.WithoutCancel(ctx))
		}
	}()
	first, rr, err := h.ReadHeldAt(ctx, 0, 64<<10)
	if err = operation("read first", rr, err); err != nil {
		return err
	}
	r, err = c.Client.WriteFile(ctx, name, v2)
	if err = operation("publish v2", r, err); err != nil {
		return err
	}
	if c.ConsistencyContract == "final-consistency" {
		if err := finalConsistencyBarrier(ctx, c, "held-rewrite"); err != nil {
			return err
		}
		held, err := readWholeHeld(ctx, h, int(sz))
		if err != nil {
			return err
		}
		recordHeldDiagnostic(c, "held-fd-diagnostic", held, v1, v2)
		r, err = h.CloseHeld(ctx)
		if err = operation("close held before reopen", r, err); err != nil {
			return err
		}
		opened = false
		r, err = h.OpenHeld(ctx, name, false)
		if err = operation("reopen held", r, err); err != nil {
			return err
		}
		opened = true
		got, err := readWholeHeld(ctx, h, int(sz))
		if err != nil {
			return err
		}
		recordHeldDiagnostic(c, "reopened-fd-diagnostic", got, v1, v2)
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
	defer h.CloseHeld(context.WithoutCancel(ctx))
	before, r, err := h.StatHeld(ctx)
	if err = operation("stat held", r, err); err != nil {
		return err
	}
	r, err = c.WriterMetadata.Rename(ctx, name, moved)
	if err = operation("rename", r, err); err != nil {
		return err
	}
	got, err := readWholeHeld(ctx, h, len(data))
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
	if barrierErr := finalConsistencyBarrier(ctx, c, "held_fd_semantics"); barrierErr != nil {
		return barrierErr
	}
	r, err = h.OpenHeld(ctx, name, false)
	if err = operation("open held", r, err); err != nil {
		return err
	}
	defer h.CloseHeld(context.WithoutCancel(ctx))
	r, err = m.Truncate(ctx, name, 3)
	if err = operation("truncate", r, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "held_fd_semantics"); barrierErr != nil {
		return barrierErr
	}
	got, err := readWholeHeld(ctx, h, len(data))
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
	if err = operation("link", r, err); err != nil {
		return err
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "held_fd_semantics"); barrierErr != nil {
		return barrierErr
	}
	r, err = h.OpenHeld(ctx, alias, false)
	if err = operation("open held", r, err); err != nil {
		return err
	}
	defer h.CloseHeld(context.WithoutCancel(ctx))
	for _, p := range []string{name, alias} {
		r, err = c.Client.Remove(ctx, p)
		if err = operation("unlink "+p, r, err); err != nil {
			return err
		}
	}
	if barrierErr := finalConsistencyBarrier(ctx, c, "held_fd_semantics"); barrierErr != nil {
		return barrierErr
	}
	got, err := readWholeHeld(ctx, h, len(data))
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
