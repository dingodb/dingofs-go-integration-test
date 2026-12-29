package cases

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
)

func TestMappedIORejectsFalsePass(t *testing.T) {
	for _, tc := range []struct {
		id, role, stage, fault string
		n                      int
		change                 func(*posix.ClientIOEvidence)
	}{
		{posix.MappedSync, "client1", "msync", "private", 0, func(v *posix.ClientIOEvidence) { v.Mapping.Flags = syscall.MAP_PRIVATE }},
		{posix.MappedSync, "client2", "msync", "async", 1, func(v *posix.ClientIOEvidence) { v.Mapping.SyncFlags = syscall.MS_ASYNC }},
		{posix.MappedSync, "client1", "msync", "partial", 2, func(v *posix.ClientIOEvidence) { v.Mapping.SyncBytes -= 4096 }},
		{posix.MappedSync, "client1", "read", "missing-eof", 3, func(v *posix.ClientIOEvidence) { v.EOF = false }},
		{posix.MappedSync, "client2", "map-read", "missing-map", 0, func(v *posix.ClientIOEvidence) { v.Mapping = nil }},
		{posix.MappedSync, "client1", "map-read", "stale", 1, func(v *posix.ClientIOEvidence) { v.Digest = "stale" }},
		{posix.MappedTruncate, "client1", "hold", "released-early", 0, func(v *posix.ClientIOEvidence) { v.Mapping.Released = true }},
		{posix.MappedTruncate, "client2", "hold", "other-inode", 0, func(v *posix.ClientIOEvidence) { v.Inode++ }},
		{posix.MappedTruncate, "client1", "race", "wrong-prefix", 0, func(v *posix.ClientIOEvidence) { v.Mapping.SyncBytes++ }},
		{posix.MappedTruncate, "client2", "race", "wrong-size", 0, func(v *posix.ClientIOEvidence) { v.Mapping.TruncateTo++ }},
		{posix.MappedTruncate, "client2", "race", "missing-fsync", 0, func(v *posix.ClientIOEvidence) { v.Synced = false }},
		{posix.MappedTruncate, "client1", "release", "missing-unmap", 0, func(v *posix.ClientIOEvidence) { v.Mapping.Released = false }},
		{posix.MappedTruncate, "client2", "map-read", "wrong-extent", 0, func(v *posix.ClientIOEvidence) { v.Mapping.Length-- }},
	} {
		t.Run(tc.fault, func(t *testing.T) {
			test, _ := Lookup(tc.id)
			l, _ := check.New(test.Spec)
			c := clientIOContext(t, l)
			c.Clients[tc.role] = alteredIO{c.Clients[tc.role].(clientIOFixture), func(q posix.ClientIORequest, v *posix.ClientIOEvidence, _ *executor.OperationTiming) {
				if q.Stage == tc.stage && q.Round == tc.n {
					tc.change(v)
				}
			}}
			var mismatch *ConsistencyError
			if err := test.Run(t.Context(), c); !errors.As(err, &mismatch) {
				t.Fatalf("expected consistency failure, got %v", err)
			}
		})
	}
	for _, tc := range []struct {
		id, stage string
		offset    int64
	}{
		{posix.MappedSync, "msync", 4095},
		{posix.MappedTruncate, "release", 4095},
		{posix.MappedTruncate, "release", 4096},
		{posix.MappedTruncate, "read", 16383},
	} {
		t.Run(tc.id+"/corrupt", func(t *testing.T) {
			test, _ := Lookup(tc.id)
			l, _ := check.New(test.Spec)
			c := clientIOContext(t, l)
			cl := c.Clients["client1"].(clientIOFixture)
			c.Clients["client1"] = alteredIO{cl, func(q posix.ClientIORequest, v *posix.ClientIOEvidence, _ *executor.OperationTiming) {
				if q.Stage != tc.stage || q.Round != 0 {
					return
				}
				f, e := os.OpenFile(filepath.Join(cl.dir, "range-0"), os.O_RDWR, 0)
				if e != nil {
					t.Fatal(e)
				}
				defer f.Close()
				b := make([]byte, 1)
				if _, e = f.ReadAt(b, tc.offset); e != nil {
					t.Fatal(e)
				}
				b[0] ^= 1
				if _, e = f.WriteAt(b, tc.offset); e != nil {
					t.Fatal(e)
				}
			}}
			var mismatch *ConsistencyError
			if err := test.Run(t.Context(), c); !errors.As(err, &mismatch) {
				t.Fatalf("corruption at %d got %v", tc.offset, err)
			}
		})
	}
}
