package posix

import (
	"fmt"
	"strings"
	"testing"
)

func TestRequestSizeCorruptSecondBlock(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	q := ClientIORequest{Stage: "write", Round: 3, Seed: 91}
	w, err := root.RunClientIO(RequestSizesSingle, "client1", q)
	if err != nil || len(w.Transfers) != 2 || w.Transfers[1] != (RequestTransfer{4 << 20, 4 << 20, 4 << 20}) {
		t.Fatalf("expected two 4 MiB pwrite calls, got %d, %v", len(w.Transfers), err)
	}
	name, err := ClientIOName(RequestSizesSingle, "client1", q)
	if err != nil {
		t.Fatal(err)
	}
	const offset = 7 << 20
	original, err := root.ReadAt(name, offset, 1)
	if err != nil || len(original) != 1 {
		t.Fatalf("read byte before corruption: %v", err)
	}
	original[0] ^= 0xff
	if err = root.PwriteSync(name, offset, original); err != nil {
		t.Fatal(err)
	}
	q.Stage, q.Inode = "read", w.Inode
	v, err := root.RunClientIO(RequestSizesSingle, "client1", q)
	if err != nil || !strings.HasPrefix(v.Mismatch, fmt.Sprintf("offset %d ", offset)) {
		t.Fatalf("expected corruption in last MiB, got %q %v", v.Mismatch, err)
	}
}

func TestRequestSizeRoleBoundaries(t *testing.T) {
	for _, test := range []struct {
		id, role, stage string
		round           int
	}{
		{RequestSizesSingle, "client2", "write", 0}, {RequestSizesSingle, "client1", "check-client3", 0},
		{LargeRequestsTriple, "client3", "check-client2", 1}, {LargeRequestsSingle, "client1", "write", 2},
		{RequestSizesTriple, "client1", "write", 4}, {RequestSizesTriple, "client2", "publish", 0},
	} {
		if _, err := ClientIOName(test.id, test.role, ClientIORequest{Stage: test.stage, Round: test.round}); err == nil {
			t.Errorf("accepted %+v", test)
		}
	}
}
