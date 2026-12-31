package tests

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/drivers/posix"
)

// Verify each mount against the creation plan, so matching omissions cannot pass.
func verifyScalePages(pages [][]string, count, limit int) error {
	seen := make([]bool, count)
	total := 0
	for page, names := range pages {
		if len(names) == 0 || len(names) > limit {
			return fmt.Errorf("page %d contains %d names", page, len(names))
		}
		for _, name := range names {
			if len(name) != 7 || name[0] != 'f' || name[1] < '0' || name[1] > '9' {
				return fmt.Errorf("unexpected name %q", name)
			}
			i, err := strconv.Atoi(name[1:])
			if err != nil || i < 0 || i >= count || seen[i] {
				return fmt.Errorf("unexpected or duplicate entry %q on page %d", name, page)
			}
			seen[i] = true
			total++
		}
	}
	if total != count {
		return fmt.Errorf("found %d of %d names", total, count)
	}
	return nil
}

func scaleResidue(mount, instance string) error {
	path := filepath.Join(mount, ".dingofs-test", "metadata-scale", instance)
	if _, err := os.Lstat(path); !errors.Is(err, syscall.ENOENT) {
		return fmt.Errorf("cleanup not confirmed for %s: %v", path, err)
	}
	return nil
}

func scaleRound(t *testing.T, mounts [2]string, count int, window time.Duration) string {
	t.Helper()
	start := time.Now()
	const run = "metadata-scale"
	name := "round-" + rand.Text()
	t.Logf("instance=%s count=%d", name, count)
	w, err := posix.Open(mounts[0], run, name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		at := time.Now()
		if err := w.Close(true); err != nil {
			t.Errorf("cleanup %s: %v", name, err)
		}
		if err := scaleResidue(mounts[0], name); err != nil {
			t.Error(err)
		}
		t.Logf("cleanup=%s total=%s", time.Since(at), time.Since(start))
	}()
	if err := w.Mkdir("wide"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < count; i++ {
		if err := t.Context().Err(); err != nil {
			t.Fatal(err)
		}
		f, err := w.OpenFile(fmt.Sprintf("wide/f%06d", i), true)
		if err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
		if err := f.Close(); err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
	published := time.Now()
	t.Logf("create=%s", published.Sub(start))
	const limit = 257
	verify := func(role string, r *posix.Root) {
		at := time.Now()
		pages, err := r.ReadDirPagesAt("wide", limit)
		if err != nil {
			t.Fatalf("%s: %v", role, err)
		}
		if err = verifyScalePages(pages, count, limit); err != nil {
			t.Fatalf("%s: %v", role, err)
		}
		t.Logf("%s pages=%d scan=%s", role, len(pages), time.Since(at))
	}
	verify("writer", w)
	time.Sleep(time.Until(published.Add(window)))
	r, err := posix.OpenShared(mounts[1], run, name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := r.Close(false); err != nil {
			t.Error(err)
		}
	}()
	verify("reader", r)
	if window == 0 {
		// Offline boundary fixtures also check reopen and the first absent index.
		for _, root := range []*posix.Root{w, r} {
			verify("reopen", root)
			if _, err := root.Stat(fmt.Sprintf("wide/f%06d", count)); !errors.Is(err, syscall.ENOENT) {
				t.Fatalf("first missing index %d: %v", count, err)
			}
		}
	}
	// Bound the stat workload separately from the exact directory enumeration.
	for i := 0; i <= 32; i++ {
		path := fmt.Sprintf("wide/f%06d", i*(count-1)/32)
		a, ea := w.Stat(path)
		b, eb := r.Stat(path)
		if err := errors.Join(ea, eb); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if !a.Mode().IsRegular() || !b.Mode().IsRegular() || a.Size() != 0 || b.Size() != 0 ||
			a.Sys().(*syscall.Stat_t).Ino != b.Sys().(*syscall.Stat_t).Ino {
			t.Fatalf("inconsistent sample %s: writer=%v reader=%v", path, a, b)
		}
	}
	return name
}

func TestScalePagesRejectBadResults(t *testing.T) {
	for _, pages := range [][][]string{
		{{"f000000"}, {"f000000"}}, {{"f000000"}}, {{"f000000"}, {"f000002"}},
		{{"f000000"}, {"f+00001"}}, {{"f000000", "f000001"}}, {{"f000000"}, {}, {"f000001"}},
	} {
		if verifyScalePages(pages, 2, 1) == nil {
			t.Fatalf("accepted %v", pages)
		}
	}
}

func TestMetadataScaleLocal(t *testing.T) {
	dir := t.TempDir()
	for _, count := range []int{513, 10000} {
		scaleRound(t, [2]string{dir, dir}, count, 0)
	}
	root, err := os.ReadDir(dir + "/.dingofs-test/metadata-scale")
	if err != nil || len(root) != 0 {
		t.Fatalf("unexpected residue: %v %v", root, err)
	}
}
