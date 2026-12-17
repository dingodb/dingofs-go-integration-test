package posix

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestMetadataProbeOwnership(t *testing.T) {
	m := t.TempDir()
	w, e := Open(m, "run", "case")
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close(false)
	r, e := OpenShared(m, "run", "case")
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close(false)
	f, e := w.OpenFile("src-0", true)
	if e != nil {
		t.Fatal(e)
	}
	info, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
	ino := info.Sys().(*syscall.Stat_t).Ino
	for _, x := range []struct {
		actor            *Root
		op, path, target string
		ino              uint64
	}{
		{w, "race_unlink", "src-0", "", ino},
		{r, "race_unlink", "../src-0", "", ino},
		{r, "race_unlink", "src-0", "", ino + 1},
		{w, "race_rename", "src-0", "../outside", ino},
		{w, "race_rename", "src-0", "dst-1", ino},
		{r, "deny_unlink", "src-0", "", ino},
		{r, "deny_write", "protected", "", ino},
		{r, "unknown", "src-0", "", ino},
	} {
		if err := x.actor.MetadataProbe(x.op, x.path, x.target, x.ino); err == nil || Errno(err) != 0 {
			t.Fatalf("guard %s returned syscall result %v", x.op, err)
		}
	}
	if e = w.MetadataProbe("race_rename", "src-0", "dst-0", ino); e != nil {
		t.Fatal(e)
	}
	if e = r.MetadataProbe("race_unlink", "src-0", "", ino); !errors.Is(e, syscall.ENOENT) {
		t.Fatal(e)
	}
	if e = w.Remove("dst-0"); e != nil {
		t.Fatal(e)
	}
}
func TestMetadataProbeRefusesSymlink(t *testing.T) {
	m := t.TempDir()
	w, e := Open(m, "run", "case")
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close(false)
	r, e := OpenShared(m, "run", "case")
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close(false)
	link := filepath.Join(Namespace(m, "run", "case"), "protected")
	if e = os.Symlink("other", link); e != nil {
		t.Fatal(e)
	}
	s, e := os.Lstat(link)
	if e != nil {
		t.Fatal(e)
	}
	if e = r.MetadataProbe("deny_write", "protected", "", s.Sys().(*syscall.Stat_t).Ino); e == nil || Errno(e) != 0 {
		t.Fatal(e)
	}
}
