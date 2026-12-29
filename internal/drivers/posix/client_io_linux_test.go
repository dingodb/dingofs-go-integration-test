package posix

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestClientIOFirstReadKeepsStaleAndCorruptBlocks(t *testing.T) {
	a, mount := newLinkXattrRoot(t)
	b, err := OpenShared(mount, "run", "link-xattr")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close(false)
	q := ClientIORequest{Stage: "baseline", Round: 3, Seed: ^uint64(0)}
	old, err := a.RunClientIO(RandomHot, "client1", q)
	if err != nil {
		t.Fatal(err)
	}
	q.Inode = old.Inode
	q.Stage = "publish"
	newer, err := a.RunClientIO(RandomHot, "client1", q)
	if err != nil || !newer.Synced || newer.Digest == old.Digest {
		t.Fatal("publish", err)
	}
	// Restore one old block, and corrupt another without changing the size.
	oldBlock := make([]byte, 4096)
	q.Stage = "warm"
	fillDeterministic(oldBlock, clientBlockSeed(RandomHot, q, 0), 0)
	if err = a.PwriteSync("reopen-3", 0, oldBlock); err != nil {
		t.Fatal(err)
	}
	if err = a.PwriteSync("reopen-3", 4096, oldBlock); err != nil {
		t.Fatal(err)
	}
	q.Stage = "first"
	v, err := b.RunClientIO(RandomHot, "client2", q)
	if err != nil || !v.EOF || v.Mismatch == "" || strings.Count(v.Versions, "O") != 1 || strings.Count(v.Versions, "X") != 1 || strings.Count(v.Versions, "N") != 254 {
		t.Fatalf("versions=%s mismatch=%q error=%v", v.Versions, v.Mismatch, err)
	}
	for i, off := range v.Reads {
		if off == 0 && v.Versions[i] != 'O' || off == 4096 && v.Versions[i] != 'X' {
			t.Fatal("generation assigned to wrong offset")
		}
	}
	got, _, err := a.DigestFile("reopen-3")
	if err != nil || v.Digest != got || got == newer.Digest {
		t.Fatal("logical digest", err)
	}
	q.Stage = "final"
	v, err = b.RunClientIO(RandomHot, "client2", q)
	if err != nil || v.Mismatch == "" {
		t.Fatalf("corrupt final read: %+v %v", v, err)
	}
}

func TestClientIORoleAndIdentityBoundaries(t *testing.T) {
	for _, tc := range []struct {
		id, role, stage string
		round           int
	}{
		{RandomQuiet, "client2", "first", 0}, {RandomCold, "client2", "warm", 0}, {RandomHot, "client1", "publish", 4},
		{MixedRanges, "client3", "prepare", 0}, {RotateDirect, "client2", "publish", 0}, {RotateDirect, "client1", "verify", 0},
		{MixedFiles, "client1", "concurrent", 2}, {MixedFiles, "client3", "prepare", 2}, {MixedFiles, "client3", "concurrent", -1},
	} {
		if _, err := ClientIOName(tc.id, tc.role, ClientIORequest{Stage: tc.stage, Round: tc.round}); err == nil {
			t.Errorf("allowed %+v", tc)
		}
	}
	a, mount := newLinkXattrRoot(t)
	b, err := OpenShared(mount, "run", "link-xattr")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close(false)
	data := []byte("unrelated")
	writeOwnedFile(t, a, "partitions", data)
	for _, inode := range []uint64{0, ^uint64(0)} {
		if _, err = b.RunClientIO(MixedRanges, "client2", ClientIORequest{Stage: "concurrent", Inode: inode}); err == nil {
			t.Fatal("wrote without a verified inode")
		}
	}
	got, _, err := a.DigestFile("partitions")
	if err != nil || got != fmt.Sprintf("%x", sha256.Sum256(data)) {
		t.Fatal("unrelated file changed", err)
	}
}

func TestRangeIORejectsUnscopedMutation(t *testing.T) {
	for _, q := range []struct {
		id, role, stage string
		round           int
	}{
		{DirectBuffered, "client2", "direct-write", 0}, {DirectBuffered, "client1", "buffered-write", 0}, {DirectBuffered, "client1", "direct-write", 4},
		{Allocate, "client2", "baseline", 0}, {Allocate, "client2", "allocate", 0}, {KeepSize, "client1", "allocate", 1}, {ZeroKeep, "client1", "allocate", 2},
		{PunchHole, "client3", "allocate", 0}, {ZeroRange, "client1", "allocate", -1}, {ZeroRange, "client1", "allocate", 3},
	} {
		if _, e := ClientIOName(q.id, q.role, ClientIORequest{Stage: q.stage, Round: q.round}); e == nil {
			t.Fatalf("accepted invalid phase %+v", q)
		}
	}
	a, mount := newLinkXattrRoot(t)
	b, e := OpenShared(mount, "run", "link-xattr")
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close(false)
	q := ClientIORequest{Stage: "baseline", Round: 1}
	v, e := a.RunClientIO(PunchHole, "client1", q)
	if e != nil {
		t.Fatal(e)
	}
	q.Stage = "allocate"
	for _, ino := range []uint64{0, v.Inode + 1} {
		q.Inode = ino
		if _, e = b.RunClientIO(PunchHole, "client2", q); e == nil {
			t.Fatal("changed unexpected inode", ino)
		}
	}
	q.Stage, q.Inode = "warm", v.Inode
	if after, e := b.RunClientIO(PunchHole, "client2", q); e != nil || after.Digest != v.Digest {
		t.Fatal("rejected request changed data", e)
	}
}
