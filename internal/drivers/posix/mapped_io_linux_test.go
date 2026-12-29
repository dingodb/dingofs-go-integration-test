package posix

import "testing"

func TestMappedIORequiresMatchingHeldFile(t *testing.T) {
	for _, q := range []struct {
		id, role, stage string
		round           int
	}{
		{MappedSync, "client1", "msync", 1}, {MappedSync, "client2", "map-read", 1},
		{MappedSync, "client1", "baseline", 4}, {MappedTruncate, "client3", "race", 0},
		{MappedTruncate, "client2", "hold", 1}, {MappedTruncate, "client2", "msync", 0},
	} {
		if _, err := ClientIOName(q.id, q.role, ClientIORequest{Stage: q.stage, Round: q.round}); err == nil {
			t.Fatal("accepted", q)
		}
	}
	a, _ := newLinkXattrRoot(t)
	q := ClientIORequest{Stage: "baseline", Seed: 123}
	v, e := a.RunClientIO(MappedTruncate, "client1", q)
	if e != nil {
		t.Fatal(e)
	}
	q.Inode = v.Inode
	call := func(stage string, ok bool) {
		t.Helper()
		q.Stage = stage
		if _, e := a.RunClientIO(MappedTruncate, "client1", q); (e == nil) != ok {
			t.Fatalf("%s success=%v got %v", stage, ok, e)
		}
	}
	call("race", false)
	call("hold", true)
	call("hold", false)
	call("release", false)
	q.Inode++
	call("race", false)
	q.Inode--
	q.Seed++
	call("race", false)
	q.Seed--
	call("race", true)
	call("race", false)
	call("release", true)
	call("release", false)
}
