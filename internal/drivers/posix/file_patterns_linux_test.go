package posix

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFilePatternLogicalOrderAndCorruption(t *testing.T) {
	root, mount := newLinkXattrRoot(t)
	q := ClientIORequest{Stage: "write", Seed: 20261229}
	v, err := root.RunClientIO(RandomWriteSequentialRead, "client1", q)
	if err != nil || v.Mismatch != "" || len(v.Writes) != 2048 || slices.IsSorted(v.Writes) {
		t.Fatalf("unexpected write: %v %q", err, v.Mismatch)
	}
	name, err := ClientIOName(RandomWriteSequentialRead, "client1", q)
	if err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile(filepath.Join(mount, ".dingofs-test", "run", "link-xattr", name))
	if err != nil || len(image) != 8*mib || fmt.Sprintf("%x", md5.Sum(image)) != v.MD5 || fmt.Sprintf("%x", sha256.Sum256(image)) != v.Digest {
		t.Fatalf("logical file mismatch: %v", err)
	}
	const off = 8*mib - 1
	image[off] ^= 0xff
	if err = root.PwriteSync(name, off, image[off:]); err != nil {
		t.Fatal(err)
	}
	q.Inode, q.Stage = v.Inode, "read"
	r, err := root.RunClientIO(RandomWriteSequentialRead, "client1", q)
	if err != nil || !strings.Contains(r.Mismatch, fmt.Sprintf("first difference %d", off)) {
		t.Fatalf("missed last-byte corruption: %q %v", r.Mismatch, err)
	}
}

func TestFilePatternScope(t *testing.T) {
	for _, test := range []struct {
		id, role, stage string
		round           int
	}{
		{RandomWritePeerRead, "client2", "write", 0}, {RandomWritePeerRead, "client1", "read", 0},
		{RandomWriteSequentialRead, "client1", "shuffled", 0}, {RandomWriteSequentialRead, "client1", "write", 1},
		{ParallelFilesSingle, "client2", "read", 0}, {ParallelFilesSingle, "client1", "check-client2", 0},
		{ParallelFilesTriple, "client1", "shuffled", 1}, {ParallelFilesTriple, "client3", "check-client2", 0},
		{ParallelFilesTriple, "client3", "write", 2},
	} {
		if _, err := ClientIOName(test.id, test.role, ClientIORequest{Stage: test.stage, Round: test.round}); err == nil {
			t.Fatalf("accepted %+v", test)
		}
	}
}
