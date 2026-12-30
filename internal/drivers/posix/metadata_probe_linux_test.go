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

func TestMetadataProbePermissionOpen(t *testing.T) {
	mount := t.TempDir()
	w, err := Open(mount, "run", "case")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close(false)
	r, err := OpenShared(mount, "run", "case")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close(false)
	f, err := w.OpenFile("source", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.WriteString("unchanged"); err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	ino := info.Sys().(*syscall.Stat_t).Ino
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if err = w.Link("source", "target"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"source", "target"} {
		if err = r.MetadataProbe("permission_open", name, "", ino); err != nil {
			t.Fatal(err)
		}
		for _, bad := range []struct {
			actor *Root
			path  string
			inode uint64
		}{{r, name, ino + 1}, {w, name, ino}, {r, "../target", ino}} {
			if err = bad.actor.MetadataProbe("permission_open", bad.path, "", bad.inode); err == nil || Errno(err) != 0 {
				t.Fatalf("invalid probe accepted or confused with syscall result: %v", err)
			}
		}
	}
	got, err := w.OpenFile("source", false)
	if err != nil {
		t.Fatal(err)
	}
	defer got.Close()
	b := make([]byte, 32)
	n, err := got.Read(b)
	if err != nil || string(b[:n]) != "unchanged" {
		t.Fatalf("data changed %q, %v", b[:n], err)
	}
}

func TestRenameConflictGuardsAndErrno(t *testing.T) {
	w, err := Open(t.TempDir(), "run", "conflict")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close(false)
	if err = w.Mkdir("source"); err != nil {
		t.Fatal(err)
	}
	f, err := w.OpenFile("plain", true)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	for _, tc := range []struct {
		src, dst string
		want     syscall.Errno
	}{
		{"plain", "source", syscall.EISDIR},
		{"source", "plain", syscall.ENOTDIR},
		{"source", "source/nested", syscall.EINVAL},
		{"source", "../outside", 0},
		{"plain", "unowned", 0},
	} {
		m, err := w.Lstat(tc.src)
		if err != nil {
			t.Fatal(err)
		}
		err = w.MetadataProbe("rename_conflict", tc.src, tc.dst, m.Sys().(*syscall.Stat_t).Ino)
		if err == nil || Errno(err) != int(tc.want) {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
}

func TestPinnedChildProbe(t *testing.T) {
	mount := t.TempDir()
	owner, err := Open(mount, "run", "race")
	if err != nil {
		t.Fatal(err)
	}
	peer, err := OpenShared(mount, "run", "race")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"dir-0", "dir-1"} {
		if err = owner.Mkdir(dir); err != nil {
			t.Fatal(err)
		}
		ino := owner.ownedDirs[dir].Sys().(*syscall.Stat_t).Ino
		for _, x := range []struct {
			r              *Root
			op, name, item string
			id             uint64
		}{
			{peer, "race_child", dir, "item", ino}, {owner, "pin_child", dir, "item", ino}, {peer, "pin_child", dir, "../item", ino}, {peer, "pin_child", dir, "item", ino + 1}, {peer, "pin_child", "dir-8", "item", ino},
		} {
			if e := x.r.MetadataProbe(x.op, x.name, x.item, x.id); e == nil || Errno(e) != 0 {
				t.Fatalf("guard failed: %+v %v", x, e)
			}
		}
		if err = peer.MetadataProbe("pin_child", dir, "item", ino); err != nil {
			t.Fatal(err)
		}
		if dir == "dir-0" {
			if err = owner.Rmdir(dir); err != nil {
				t.Fatal(err)
			}
			if e := peer.MetadataProbe("race_child", dir, "item", ino); !errors.Is(e, syscall.ENOENT) {
				t.Fatalf("unlinked parent: %v", e)
			}
		} else {
			if err = peer.MetadataProbe("race_child", dir, "item", ino); err != nil {
				t.Fatal(err)
			}
			if err = owner.Rmdir(dir); !errors.Is(err, syscall.ENOTEMPTY) {
				t.Fatalf("populated parent: %v", err)
			}
		}
		if e := peer.MetadataProbe("race_child", dir, "item", ino); e == nil || Errno(e) != 0 {
			t.Fatalf("repeat allowed: %v", e)
		}
	}
	if err = peer.Close(true); err != nil {
		t.Fatal(err)
	}
	if err = owner.Close(true); err != nil {
		t.Fatal(err)
	}
}

func TestLinkAndChmodProbeGuards(t *testing.T) {
	mount := t.TempDir()
	w, e := Open(mount, "run", "links")
	if e != nil {
		t.Fatal(e)
	}
	r, e := OpenShared(mount, "run", "links")
	if e != nil {
		t.Fatal(e)
	}
	for _, path := range []string{"source", "target", "protected"} {
		f, e := w.OpenFile(path, true)
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	ino := w.owned["source"].Sys().(*syscall.Stat_t).Ino
	for _, v := range []struct {
		op    string
		errno syscall.Errno
	}{{"link_exists", syscall.EEXIST}, {"link_missing", syscall.ENOENT}} {
		if err := w.MetadataProbe(v.op, "source", "", ino); !errors.Is(err, v.errno) {
			t.Fatalf("%s: %v", v.op, err)
		}
		for _, err := range []error{w.MetadataProbe(v.op, "source", "", ino+1), r.MetadataProbe(v.op, "source", "", ino), w.MetadataProbe(v.op, "source", "target", ino)} {
			if err == nil || Errno(err) != 0 {
				t.Fatalf("link guard: %v", err)
			}
		}
	}
	ino = w.owned["protected"].Sys().(*syscall.Stat_t).Ino
	for _, err := range []error{w.MetadataProbe("deny_chmod", "protected", "", ino), r.MetadataProbe("deny_chmod", "protected", "", ino+1), r.MetadataProbe("deny_chmod", "target", "", ino)} {
		if err == nil || Errno(err) != 0 {
			t.Fatalf("chmod guard: %v", err)
		}
	}
	// Same local uid: exercise the syscall, not the remote permission policy.
	if e = r.MetadataProbe("deny_chmod", "protected", "", ino); e != nil {
		t.Fatal(e)
	}
	if m, e := w.Stat("protected"); e != nil || m.Mode().Perm() != 0666 {
		t.Fatalf("chmod: %v %v", m, e)
	}
	if e = r.Close(true); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(true); e != nil {
		t.Fatal(e)
	}
}

func TestChildProbePreservesReplacement(t *testing.T) {
	mount := t.TempDir()
	owner, err := OpenCrossHostAtWithPermissions(mount, "", "run", "race", 0750, 0640)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close(false)
	peer, err := OpenSharedCrossHostAtWithPermissions(mount, "", "run", "race", 0750, 0640)
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.Mkdir("dir-0"); err != nil {
		t.Fatal(err)
	}
	ino := owner.ownedDirs["dir-0"].Sys().(*syscall.Stat_t).Ino
	for _, op := range []string{"pin_child", "race_child"} {
		if err := peer.MetadataProbe(op, "dir-0", "item", ino); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(mount, CrossHostNamespaceName(0750, 0640), "run", "race", "dir-0", "item")
	if info, e := os.Stat(path); e != nil || info.Mode().Perm() != 0640 {
		t.Fatalf("unexpected child mode: %v %v", info, e)
	}
	if e := os.Rename(path, path+".old"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte("replacement"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := peer.Close(true); e == nil {
		t.Fatal("accepted replaced child")
	}
	if got, e := os.ReadFile(path); e != nil || string(got) != "replacement" {
		t.Fatalf("replacement removed %q: %v", got, e)
	}
}

func TestSingleMetadataProbeGuards(t *testing.T) {
	mount := t.TempDir()
	w, err := Open(mount, "run", "single")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close(false)
	r, err := OpenShared(mount, "run", "single")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close(false)
	for _, name := range []string{"file", "absent"} {
		f, err := w.OpenFile(name, true)
		if err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	ino := w.owned["file"].Sys().(*syscall.Stat_t).Ino
	for _, err := range []error{
		r.MetadataProbe("md_times", "file", "", ino),
		w.MetadataProbe("md_times", "file", "", ino+1),
		w.MetadataProbe("md_stat_child", "../file", "", ino),
		w.MetadataProbe("md_unlink_missing", "file", "absent", ino),
		w.MetadataProbe("md_unlink_missing", "file", "", ino),
	} {
		if err == nil || Errno(err) != 0 {
			t.Fatalf("guard must reject before syscall: %v", err)
		}
	}
	if got, err := w.Stat("absent"); err != nil || !os.SameFile(got, w.owned["absent"]) {
		t.Fatalf("replacement changed: %v %v", got, err)
	}
	if err := w.MetadataProbe("md_unlink_repeat", "file", "", ino); !errors.Is(err, syscall.ENOENT) {
		t.Fatalf("missing unlink syscall: %v", err)
	}
}
