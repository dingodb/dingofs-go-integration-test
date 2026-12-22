package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
)

// The reader has already seen the original size. A sparse extension must not
// expose any bytes discarded by the preceding shrink, even inside the old EOF.
func shrinkSparsePatch(ctx context.Context, t *transitionRun) error {
	f := &t.files[0]
	const cut, offset = 4097, 12291
	op, e := t.a.TruncateSync(ctx, f.name, cut)
	if e = operation("shrink before sparse write", op, e); e != nil {
		return e
	}
	patch := bytes.Repeat([]byte{0xd3}, 257)
	op, e = t.a.WriteAtSync(ctx, f.name, offset, patch)
	if e = exactTransfer(f.name, op, e, len(patch)); e != nil {
		return e
	}
	want := make([]byte, offset+len(patch))
	copy(want, f.want[:cut])
	copy(want[offset:], patch)
	f.want = want
	return nil
}

// Verify the empty generation before handing the same object to the peer.
// The old owner also reopens after the short replacement is published.
func emptyPeerRewrite(ctx context.Context, t *transitionRun) error {
	w, ok := t.b.(sharedPositionedWriter)
	if !ok {
		return errors.New("missing shared writer")
	}
	f := &t.files[0]
	op, e := t.a.TruncateSync(ctx, f.name, 0)
	if e = operation("truncate to zero", op, e); e != nil {
		return e
	}
	f.want = nil
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "empty"); e != nil {
		return e
	}
	if e = errors.Join(t.verify(ctx, t.b), t.verify(ctx, t.c)); e != nil {
		return fmt.Errorf("empty generation: %w", e)
	}
	data := bytes.Repeat([]byte{0x95}, 513)
	op, e = w.WriteSharedAtSync(ctx, f.name, 0, data)
	if e = exactTransfer(f.name, op, e, len(data)); e != nil {
		return e
	}
	f.want = bytes.Clone(data)
	return nil
}

func seamHandoff(ctx context.Context, t *transitionRun) error {
	w, ok := t.b.(sharedPositionedWriter)
	if !ok {
		return errors.New("missing shared writer")
	}
	f := &t.files[0]
	const seam = 4 << 20
	first := bytes.Repeat([]byte{0x43}, 4096)
	op, e := t.a.WriteAtSync(ctx, f.name, seam-2048, first)
	if e = exactTransfer(f.name, op, e, len(first)); e != nil {
		return e
	}
	copy(f.want[seam-2048:], first)
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "first-patch"); e != nil {
		return e
	}
	if e = t.verify(ctx, t.b); e != nil {
		return fmt.Errorf("before handoff: %w", e)
	}
	second := bytes.Repeat([]byte{0xb7}, 1025)
	op, e = w.WriteSharedAtSync(ctx, f.name, seam-513, second)
	if e = exactTransfer(f.name, op, e, len(second)); e != nil {
		return e
	}
	copy(f.want[seam-513:], second)
	return nil
}

func checkLinkedPath(ctx context.Context, client transitionClient, name string, inode, links uint64) error {
	m, op, e := client.Stat(ctx, name)
	if e = operation("stat "+name, op, e); e != nil {
		return e
	}
	if inode == 0 || m.Inode != inode || m.Nlink != links {
		return fmt.Errorf("%s inode/nlink got %d/%d want %d/%d", name, m.Inode, m.Nlink, inode, links)
	}
	return nil
}

func linkedNameReuse(ctx context.Context, t *transitionRun) error {
	l, ok := t.a.(LinkClient)
	if !ok {
		return errors.New("missing link client")
	}
	old := t.files[0]
	original, op, e := t.a.Stat(ctx, old.name)
	if e = operation("original stat", op, e); e != nil {
		return e
	}
	const alias = "retained-link"
	op, e = l.Link(ctx, old.name, alias)
	if e = operation("retain original by alias", op, e); e != nil {
		return e
	}
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "two-links"); e != nil {
		return e
	}
	for _, name := range []string{old.name, alias} {
		if e = checkLinkedPath(ctx, t.b, name, original.Inode, 2); e != nil {
			return e
		}
	}
	t.files = append(t.files, transitionFile{alias, old.want})
	if e = t.verify(ctx, t.b); e != nil {
		return fmt.Errorf("before removal: %w", e)
	}
	op, e = t.a.Remove(ctx, old.name)
	if e = operation("unlink primary", op, e); e != nil {
		return e
	}
	data := bytes.Repeat([]byte{0xda}, len(old.want))
	op, e = t.a.WriteFile(ctx, old.name, data)
	if e = exactTransfer(old.name, op, e, len(data)); e != nil {
		return e
	}
	t.files[0].want = data
	fresh, op, e := t.a.Stat(ctx, old.name)
	if e = operation("recreated stat", op, e); e != nil {
		return e
	}
	if fresh.Inode == 0 || fresh.Inode == original.Inode {
		return fmt.Errorf("recreated inode %d still aliases original %d", fresh.Inode, original.Inode)
	}
	if e = finalConsistencyBarrier(ctx, t.CaseContext, "name-reuse"); e != nil {
		return e
	}
	for i, reader := range []transitionClient{t.b, t.c} {
		if e = errors.Join(checkLinkedPath(ctx, reader, old.name, fresh.Inode, 1), checkLinkedPath(ctx, reader, alias, original.Inode, 1), t.verify(ctx, reader)); e != nil {
			return fmt.Errorf("client%d after name reuse: %w", i+2, e)
		}
	}
	return nil
}

func init() {
	steps := []workflowStep{
		{Operation: "建立基线并预读", Checks: []string{"baseline"}},
		{Operation: "执行变更并检查操作结果", Checks: []string{"mutation"}},
		{Operation: "跨端重新打开并比对完整内容", Checks: []string{"participant", "observer"}},
	}
	registerConsistencyCase("data.replace_linked_pair", transitionWorkflow(replaceLinkedPair, 2, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.rotate_then_patch", transitionWorkflow(rotateThenPatch, 2, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.same_page_writes", transitionWorkflow(samePageWrites, 8, 8192, false, true), peerAndCold, []string{"multi-client", "data", "data-transitions", "concurrency"}, steps)
	registerConsistencyCase("data.truncate_patch_cycles", transitionWorkflow(truncatePatchCycles, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.alias_patch_refresh", transitionWorkflow(aliasPatchRefresh, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.shrink_prefix_race", transitionWorkflow(shrinkPrefixRace, 8, 8192, false, true), peerAndCold, []string{"multi-client", "data", "data-transitions", "concurrency"}, steps)
	registerConsistencyCase("data.replace_alias_race", transitionWorkflow(replaceAliasRace, 2, 8192, false, true), peerAndCold, []string{"multi-client", "data", "data-transitions", "concurrency"}, steps)
	registerConsistencyCase("data.recreate_dual_write", transitionWorkflow(recreateDualWrite, 1, 8192, false, true), peerAndCold, []string{"multi-client", "data", "data-transitions", "concurrency"}, steps)
	registerConsistencyCase("data.sliding_handoff", transitionWorkflow(slidingHandoff, 1, 8192, false, true), peerAndCold, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.deep_tree_move", transitionWorkflow(deepTreeMove, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.mixed_seam_swap", transitionWorkflow(mixedSeamSwap, 1, 4202496, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.mixed_tail_handoff", transitionWorkflow(mixedTailHandoff, 1, 8192, false, true), peerAndCold, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.sync_rename_close", transitionWorkflow(syncRenameClose, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.sparse_double_seam", transitionWorkflow(sparseDoubleSeam, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.negative_alias_publish", transitionWorkflow(negativeAliasPublish, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.held_alias_rename", transitionWorkflow(heldAliasRename, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.alias_append_after_cut", transitionWorkflow(aliasAppendAfterCut, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.fdatasync_replace", transitionWorkflow(dataSyncReplace, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.chunk_cut_regrow", transitionWorkflow(chunkCutRegrow, 1, 8192, false, true), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.shrink_sparse_patch", transitionWorkflow(shrinkSparsePatch, 1, 16384, false), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.seam_handoff", transitionWorkflow(seamHandoff, 1, 4202496, false, true), peerAndCold, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.empty_peer_rewrite", transitionWorkflow(emptyPeerRewrite, 1, 8192, false, true), peerAndCold, []string{"multi-client", "data", "data-transitions"}, steps)
	registerConsistencyCase("data.linked_name_reuse", transitionWorkflow(linkedNameReuse, 1, 8192, false), readersRegistration, []string{"multi-client", "data", "data-transitions"}, steps)
}
