package posix

import (
	"syscall"
	"testing"
)

func TestAtomicProbeBoundToFixtureAndActor(t *testing.T) {
	r, err := Open(t.TempDir(), "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close(true)
	f, err := r.OpenFile("mc-0", true)
	if err != nil {
		t.Fatal(err)
	}
	st, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	ino := st.Sys().(*syscall.Stat_t).Ino
	const id = "meta.rename_rename_race"
	reject := func(caseID, role, action, name string, inode uint64) {
		t.Helper()
		if e := r.AtomicProbe(caseID, role, action, name, inode); e == nil {
			t.Fatalf("unexpected permit %s %s %s %s %d", caseID, role, action, name, inode)
		}
	}
	reject(id, "client1", "mc_rename", "mc-0", ino)
	for _, path := range []string{"", "../x", "mc-8", "mc-0/x", "/tmp"} {
		reject(id, "client1", "mc_prepare", path, ino)
	}
	reject(id, "client1", "mc_prepare", "mc-0", ino+1)
	reject(id, "client2", "mc_prepare", "mc-0", ino)
	reject(id, "client3", "mc_prepare", "mc-0", ino)
	if err = r.AtomicProbe(id, "client1", "mc_prepare", "mc-0", ino); err != nil {
		t.Fatal(err)
	}
	reject(id, "client1", "mc_prepare", "mc-0", ino)
	reject(id, "client1", "mc_alternate", "mc-0", ino)
	reject(id, "client1", "mc_rename", "mc-0", ino+1)
	reject("meta.rename_create_race", "client1", "mc_rename", "mc-0", ino)
	if err = r.AtomicProbe(id, "client1", "mc_rename", "mc-0", ino); err != nil {
		t.Fatal(err)
	}
	reject(id, "client1", "mc_rename", "mc-0", ino)
}
