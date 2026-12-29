package cases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"syscall"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

// Build the expected listing from the operations, never from readdir.
type parallelView struct {
	dirs   map[string]uint64
	files  map[string]expectedLeaf
	absent []string
}

func (v parallelView) verify(ctx context.Context, r publicationClient) error {
	entries := map[string][]string{".": nil}
	for p, ino := range v.dirs {
		m, op, e := r.Stat(ctx, p)
		if e = operation("stat "+p, op, e); e != nil {
			return e
		}
		if !m.IsDir || m.IsSymlink || ino == 0 || m.Inode != ino {
			return fmt.Errorf("%s expected directory inode %d, got %+v", p, ino, m)
		}
		entries[path.Dir(p)] = append(entries[path.Dir(p)], path.Base(p))
		entries[p] = nil
	}
	for p := range v.files {
		entries[path.Dir(p)] = append(entries[path.Dir(p)], path.Base(p))
	}
	for p, names := range entries {
		slices.Sort(names)
		if p == "." {
			p = ""
		}
		if e := verifyNamespaceNames(ctx, r, p, names...); e != nil {
			return e
		}
	}
	for p, x := range v.files {
		if e := x.verify(ctx, r, p); e != nil {
			return e
		}
	}
	for _, p := range v.absent {
		if e := missingName(ctx, r, p); e != nil {
			return e
		}
	}
	return nil
}

type parallelNamespace struct {
	*CaseContext
	a, b, c publicationClient
	view    parallelView
	overlap bool
}
type parallelAction func(context.Context, *parallelNamespace) error

func parallelWorkflow(prepare, change parallelAction) func(context.Context, *CaseContext, workflowBegin) error {
	return func(_ context.Context, c *CaseContext, begin workflowBegin) error {
		t := &parallelNamespace{CaseContext: c, view: parallelView{dirs: map[string]uint64{}, files: map[string]expectedLeaf{}}}
		for i, out := range []*publicationClient{&t.a, &t.b, &t.c} {
			peer, ok := c.Clients[fmt.Sprintf("client%d", i+1)].(publicationClient)
			if !ok {
				return fmt.Errorf("missing namespace client %d", i+1)
			}
			*out = peer
		}
		ctx, e := begin("建立并预热双端视图")
		if e != nil {
			return e
		}
		if e = prepare(ctx, t); e != nil {
			return e
		}
		if e = finalConsistencyBarrier(ctx, c, "baseline"); e != nil {
			return e
		}
		if e = mutationCheck(c, "baseline", errors.Join(t.view.verify(ctx, t.a), t.view.verify(ctx, t.b))); e != nil {
			return e
		}
		ctx, e = begin("并发变更并核对每轮结果")
		if e != nil {
			return e
		}
		t.view.absent = nil
		if e = mutationCheck(c, "results", change(ctx, t)); e != nil {
			return e
		}
		if e = requireOverlap(c, "overlap", t.overlap); e != nil {
			return e
		}
		ctx, e = begin("核对三端目录和对象身份")
		if e != nil {
			return e
		}
		if c.caseID == "meta.parallel_create_unlink" || c.caseID == "meta.parallel_rename" {
			published := time.Now()
			if e = mutationCheck(c, "cold", t.view.verify(ctx, t.c)); e != nil {
				return e
			}
			if e = finalConsistencyBarrierAt(ctx, c, "published", published); e != nil {
				return e
			}
			return errors.Join(mutationCheck(c, "owner", t.view.verify(ctx, t.a)), mutationCheck(c, "peer", t.view.verify(ctx, t.b)))
		}
		if e = finalConsistencyBarrier(ctx, c, "published"); e != nil {
			return e
		}
		return errors.Join(mutationCheck(c, "owner", t.view.verify(ctx, t.a)), mutationCheck(c, "peer", t.view.verify(ctx, t.b)), mutationCheck(c, "cold", t.view.verify(ctx, t.c)))
	}
}

func (t *parallelNamespace) race(x, y namespaceCall) (executor.OpResult, executor.OpResult, error) {
	a, b, hit, e := compete(x, y)
	t.overlap = t.overlap || hit
	return a, b, e
}
func (t *parallelNamespace) remember(ctx context.Context, r publicationClient, p string, data []byte) error {
	m, op, e := r.Stat(ctx, p)
	if e = operation("stat winner "+p, op, e); e != nil {
		return e
	}
	if m.Inode == 0 || m.IsDir != (data == nil) || m.IsSymlink {
		return fmt.Errorf("invalid winner %s: %+v", p, m)
	}
	if data == nil {
		t.view.dirs[p] = m.Inode
	} else {
		t.view.files[p] = expectedLeaf{m.Inode, data}
	}
	return nil
}
func (t *parallelNamespace) seedFile(ctx context.Context, w publicationClient, p string) error {
	data, m, e := p0File(ctx, t.CaseContext, w, p)
	if e == nil {
		t.view.files[p] = expectedLeaf{m.Inode, data}
	}
	return e
}
func warmMissing(_ context.Context, t *parallelNamespace) error {
	for i := 0; i < 8; i++ {
		t.view.absent = append(t.view.absent, fmt.Sprintf("claim-%d", i))
	}
	return nil
}

func sameName(aDir, bDir bool) parallelAction {
	return func(ctx context.Context, t *parallelNamespace) error {
		for i := 0; i < 8; i++ {
			p := fmt.Sprintf("claim-%d", i)
			data := [2][]byte{}
			for j, dir := range []bool{aDir, bDir} {
				if !dir {
					b, e := check.Payload(t.Seed, p, uint64(j+1), 0, 4096)
					if e != nil {
						return e
					}
					data[j] = b
				}
			}
			claim := func(w publicationClient, b []byte) namespaceCall {
				return func() (executor.OpResult, error) {
					if b == nil {
						return w.Mkdir(ctx, p)
					}
					return w.WriteFile(ctx, p, b)
				}
			}
			left, right, e := t.race(claim(t.a, data[0]), claim(t.b, data[1]))
			if e != nil {
				return e
			}
			winner, payload := t.a, data[0]
			if left.Errno != 0 {
				winner, payload = t.b, data[1]
				left, right = right, left
			}
			if left.Errno != 0 || left.Bytes != int64(len(payload)) || right.Errno != int(syscall.EEXIST) || right.Bytes != 0 {
				return fmt.Errorf("%s expected one winner and EEXIST, got %+v %+v", p, left, right)
			}
			if e = t.remember(ctx, winner, p, payload); e != nil {
				return e
			}
		}
		return nil
	}
}

func sharedDirectory(rename bool) parallelAction {
	return func(ctx context.Context, t *parallelNamespace) error {
		for i := 0; i < 8; i++ {
			a, b := fmt.Sprintf("left-%d", i), fmt.Sprintf("right-%d", i)
			if e := t.seedFile(ctx, t.a, a); e != nil {
				return e
			}
			if rename {
				if e := t.seedFile(ctx, t.b, b); e != nil {
					return e
				}
				t.view.absent = append(t.view.absent, "to-"+a, "to-"+b)
			} else {
				t.view.absent = append(t.view.absent, b)
			}
		}
		return nil
	}
}
func updateDirectory(rename bool) parallelAction {
	return func(ctx context.Context, t *parallelNamespace) error {
		for i := 0; i < 8; i++ {
			a, b := fmt.Sprintf("left-%d", i), fmt.Sprintf("right-%d", i)
			payload, e := check.Payload(t.Seed, b, 2, 0, 4096)
			if e != nil {
				return e
			}
			x, y, e := t.race(func() (executor.OpResult, error) {
				if rename {
					return t.a.Rename(ctx, a, "to-"+a)
				}
				return t.a.Remove(ctx, a)
			}, func() (executor.OpResult, error) {
				if rename {
					return t.b.Rename(ctx, b, "to-"+b)
				}
				return t.b.WriteFile(ctx, b, payload)
			})
			if e != nil {
				return e
			}
			if e = errors.Join(operation(a, x, nil), operation(b, y, nil)); e != nil {
				return e
			}
			if rename {
				t.view.files["to-"+a] = t.view.files[a]
				t.view.files["to-"+b] = t.view.files[b]
				delete(t.view.files, b)
				t.view.absent = append(t.view.absent, b)
			} else {
				if y.Bytes != int64(len(payload)) {
					return fmt.Errorf("%s short create %d", b, y.Bytes)
				}
				if e = t.remember(ctx, t.b, b, payload); e != nil {
					return e
				}
			}
			// Verify each writer's own paths without touching its peer's warm entries.
			if e = missingName(ctx, t.a, a); e != nil {
				return e
			}
			if rename {
				if e = errors.Join(t.view.files["to-"+a].verify(ctx, t.a, "to-"+a), missingName(ctx, t.b, b), t.view.files["to-"+b].verify(ctx, t.b, "to-"+b)); e != nil {
					return e
				}
			} else if e = t.view.files[b].verify(ctx, t.b, b); e != nil {
				return e
			}
			delete(t.view.files, a)
			t.view.absent = append(t.view.absent, a)
		}
		return nil
	}
}

func parentPair(replace bool) parallelAction {
	return func(ctx context.Context, t *parallelNamespace) error {
		for _, p := range []string{"from", "into"} {
			if e := createTestDirectory(ctx, t.a, p); e != nil {
				return e
			}
			if e := t.remember(ctx, t.a, p, nil); e != nil {
				return e
			}
		}
		for i := 0; i < 8; i++ {
			src, dst := fmt.Sprintf("from/item-%d", i), fmt.Sprintf("into/item-%d", i)
			if e := t.seedFile(ctx, t.a, src); e != nil {
				return e
			}
			if replace {
				if e := t.seedFile(ctx, t.a, dst); e != nil {
					return e
				}
			} else {
				t.view.absent = append(t.view.absent, dst)
			}
		}
		return nil
	}
}

func moveAcrossParents(replace bool) parallelAction {
	return func(ctx context.Context, t *parallelNamespace) error {
		w, ok := t.a.(interface {
			RenameReplace(context.Context, string, string) (executor.OpResult, error)
		})
		if replace && !ok {
			return errors.New("missing rename replacement")
		}
		for i := 0; i < 8; i++ {
			src, dst := fmt.Sprintf("from/item-%d", i), fmt.Sprintf("into/item-%d", i)
			file, previous := t.view.files[src], t.view.files[dst]
			var got []byte
			moved, read, e := t.race(func() (executor.OpResult, error) {
				if replace {
					return w.RenameReplace(ctx, src, dst)
				}
				return t.a.Rename(ctx, src, dst)
			}, func() (executor.OpResult, error) {
				b, op, err := t.b.ReadFile(ctx, dst)
				got = b
				return op, err
			})
			if e = operation("move "+src, moved, e); e != nil {
				return e
			}
			valid := read.Errno == 0 && read.Bytes == int64(len(got)) && (bytes.Equal(got, file.data) || replace && bytes.Equal(got, previous.data))
			if !replace && read.Errno == int(syscall.ENOENT) && read.Bytes == 0 && len(got) == 0 {
				valid = true
			}
			if !valid {
				return fmt.Errorf("%s illegal open errno=%d bytes=%d", dst, read.Errno, read.Bytes)
			}
			t.view.files[dst] = file
			delete(t.view.files, src)
			if replace {
				t.view.absent = append(t.view.absent, src)
				continue
			}
			next, e := check.Payload(t.Seed, src, 2, 0, 4096)
			if e != nil {
				return e
			}
			if e = writeTestFile(ctx, t.a, src, next); e != nil {
				return e
			}
			if e = t.remember(ctx, t.a, src, next); e != nil {
				return e
			}
			if t.view.files[src].ino == file.ino {
				return fmt.Errorf("%s aliases moved inode %d", src, file.ino)
			}
		}
		return nil
	}
}
