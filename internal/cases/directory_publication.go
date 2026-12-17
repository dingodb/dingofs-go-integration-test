package cases

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"syscall"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
)

type publicationClient interface {
	Client
	DirectoryClient
	MetadataClient
}

// root is kept out of the data generator so a rename cannot change the oracle.
type publicationTree struct {
	names    []string
	contents [][]byte
}

func preparePublication(ctx context.Context, w publicationClient, seed uint64, root string, generation uint64, count int) (publicationTree, error) {
	var tree publicationTree
	if err := createTestDirectory(ctx, w, root); err != nil {
		return tree, err
	}
	if err := createTestDirectory(ctx, w, root+"/files"); err != nil {
		return tree, err
	}
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("item-%04d.bin", i)
		b, err := check.Payload(seed, name, generation, 0, 4096)
		if err != nil {
			return tree, err
		}
		if err = writeTestFile(ctx, w, root+"/files/"+name, b); err != nil {
			return tree, err
		}
		tree.names = append(tree.names, name)
		tree.contents = append(tree.contents, b)
	}
	return tree, nil
}

// Check individual filenames before comparing bytes. Missing and repeated
// directory entries must not disappear behind an equal total count.
func (tree publicationTree) verify(ctx context.Context, c *CaseContext, r publicationClient, root, label string) error {
	top, op, err := r.ReadDirAt(ctx, root)
	if err = operation("list "+root, op, err); err != nil {
		return err
	}
	names, op, err := r.ReadDirAt(ctx, root+"/files")
	if err = operation("list "+root+"/files", op, err); err != nil {
		return err
	}
	if err = c.Checks.Bool(label+"/names", true, slices.Equal(top, []string{"files"}) && slices.Equal(names, tree.names)); err != nil {
		return fmt.Errorf("tree %s listing %q / %q: %w", root, top, names, err)
	}
	var want, got []byte
	firstMismatch := ""
	for i, name := range tree.names {
		path := root + "/files/" + name
		data, op, err := r.ReadFile(ctx, path)
		if err = operation("read "+path, op, err); err != nil {
			return err
		}
		meta, op, err := r.Stat(ctx, path)
		if err = operation("stat "+path, op, err); err != nil {
			return err
		}
		if firstMismatch == "" && (meta.IsDir || meta.IsSymlink || meta.Size != int64(len(tree.contents[i])) || len(data) != len(tree.contents[i]) || !slices.Equal(tree.contents[i], data)) {
			firstMismatch = path
		}
		want = append(want, tree.contents[i]...)
		got = append(got, data...)
	}
	if err = errors.Join(c.Checks.Bool(label+"/files", true, firstMismatch == ""),
		c.Checks.Content(label+"/bytes", want, got)); err != nil {
		return fmt.Errorf("first inconsistent file %s: %w", firstMismatch, err)
	}
	return nil
}

func publishCold(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return publishAfterPeerWrite(ctx, c, begin, true)
}
func publishParticipant(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	return publishAfterPeerWrite(ctx, c, begin, false)
}

func publishAfterPeerWrite(ctx context.Context, c *CaseContext, begin workflowBegin, cold bool) error {
	w, wok := c.Client.(publicationClient)
	peer, pok := c.Reader.(sharedPositionedWriter)
	r, rok := c.Reader.(publicationClient)
	if cold {
		r, rok = c.Clients["client3"].(publicationClient)
	}
	if !wok || !pok || !rok {
		return fmt.Errorf("missing publication clients")
	}
	step, err := begin("准备临时目录树")
	if err != nil {
		return err
	}
	tree, err := preparePublication(step, w, c.Seed, "staged", 1, 3)
	if err != nil {
		return err
	}
	if err = c.Checks.Length("created", 3, int64(len(tree.names))); err != nil {
		return err
	}
	if err = finalConsistencyBarrier(step, c, "tree-created"); err != nil {
		return err
	}
	step, err = begin("第二端预读并同步覆盖一个文件")
	if err != nil {
		return err
	}
	path := "staged/files/" + tree.names[0]
	old, op, err := c.Reader.ReadFile(step, path)
	if err = operation("prime "+path, op, err); err != nil {
		return err
	}
	if err = c.Checks.Content("peer-before", tree.contents[0], old); err != nil {
		return err
	}
	next, err := check.Payload(c.Seed, tree.names[0], 2, 0, 4096)
	if err != nil {
		return err
	}
	op, err = peer.WriteSharedAtSync(step, path, 0, next)
	if err = operation("modify "+path, op, err); err != nil {
		return err
	}
	if err = c.Checks.Length("peer-write", int64(len(next)), op.Bytes); err != nil {
		return err
	}
	tree.contents[0] = next
	step, err = begin("发布目录并采集新旧根状态")
	if err != nil {
		return err
	}
	op, err = w.Rename(step, "staged", "current")
	published := time.Now()
	if err = operation("rename staged", op, err); err != nil {
		return err
	}
	if err = observePublication(step, c, r, published, cold); err != nil {
		return err
	}
	if err = c.Checks.Bool("sampled", true, true); err != nil {
		return err
	}
	step, err = begin("到期核验旧路径和发布清单")
	if err != nil {
		return err
	}
	if err = finalConsistencyBarrierAt(step, c, "tree-published", published); err != nil {
		return err
	}
	_, op, err = r.Stat(step, "staged")
	if err != nil {
		return err
	}
	oldErr := c.Checks.Errno("old-root", int(syscall.ENOENT), op.Errno)
	_, op, err = r.Stat(step, path)
	if err != nil {
		return errors.Join(oldErr, err)
	}
	leafErr := c.Checks.Errno("old-leaf", int(syscall.ENOENT), op.Errno)
	names, op, err := r.ReadDir(step)
	if err = operation("list parent", op, err); err != nil {
		return errors.Join(oldErr, leafErr, err)
	}
	// Preserve the other views even if a stale dentry was already detected.
	return errors.Join(oldErr, leafErr, c.Checks.Bool("parent", true, slices.Equal(names, []string{"current"})), tree.verify(step, c, r, "current", "published"))
}

// The one-second diagnostic starts on the observer. The separate final
// assertion is anchored to the writer's rename response, never to this loop.
func observePublication(ctx context.Context, c *CaseContext, r publicationClient, published time.Time, cold bool) error {
	start := time.Now()
	for round := 1; ; round++ {
		before := time.Since(published)
		_, old, e := r.Stat(ctx, "staged")
		if e != nil {
			return e
		}
		if old.Errno != 0 && old.Errno != int(syscall.ENOENT) {
			return operation("stat old root", old, nil)
		}
		oldDone := time.Since(published)
		_, next, e := r.Stat(ctx, "current")
		if e != nil {
			return e
		}
		if next.Errno != 0 && next.Errno != int(syscall.ENOENT) {
			return operation("stat new root", next, nil)
		}
		oldPresent, newPresent := old.Errno == 0, next.Errno == 0
		if c.Observations != nil {
			*c.Observations = append(*c.Observations, report.VisibilityObservation{Phase: "publication/old", PhaseStartedUnixNano: published.UnixNano(), Attempt: round, RoundStartedElapsed: before, Elapsed: oldDone, OldExists: &oldPresent, Errno: old.Errno},
				report.VisibilityObservation{Phase: "publication/new", PhaseStartedUnixNano: published.UnixNano(), Attempt: round, RoundStartedElapsed: oldDone, Elapsed: time.Since(published), Exists: &newPresent, Errno: next.Errno})
		}
		if cold || (!oldPresent && newPresent) || before >= start.Sub(published)+time.Second {
			return nil
		}
		if err := pauseForVisibility(ctx, 50*time.Millisecond); err != nil {
			return err
		}
	}
}

func replaceWarmTree(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	w, wok := c.Client.(publicationClient)
	r, rok := c.Reader.(publicationClient)
	if !wok || !rok {
		return fmt.Errorf("missing tree clients")
	}
	step, err := begin("准备两代同名文件并预热旧树")
	if err != nil {
		return err
	}
	old, err := preparePublication(step, w, c.Seed, "current", 1, 48)
	if err != nil {
		return err
	}
	next, err := preparePublication(step, w, c.Seed, "staged", 2, 48)
	if err != nil {
		return err
	}
	if err = finalConsistencyBarrier(step, c, "warm-tree"); err != nil {
		return err
	}
	if err = old.verify(step, c, r, "current", "warm"); err != nil {
		return err
	}
	step, err = begin("移走旧树并替换为新版")
	if err != nil {
		return err
	}
	op, err := w.Rename(step, "current", "previous")
	if err = operation("move current", op, err); err != nil {
		return err
	}
	op, err = w.Rename(step, "staged", "current")
	published := time.Now()
	if err = operation("move staged", op, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("replaced", true, true); err != nil {
		return err
	}
	step, err = begin("对照新旧两棵树的完整内容")
	if err != nil {
		return err
	}
	if err = finalConsistencyBarrierAt(step, c, "warm-replaced", published); err != nil {
		return err
	}
	names, op, err := r.ReadDir(step)
	if err = operation("list replacement parent", op, err); err != nil {
		return err
	}
	return errors.Join(c.Checks.Bool("parent", true, slices.Equal(names, []string{"current", "previous"})),
		next.verify(step, c, r, "current", "current"), old.verify(step, c, r, "previous", "previous"))
}
