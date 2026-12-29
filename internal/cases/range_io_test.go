package cases

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
)

func TestRangeIORejectsFalsePass(t *testing.T) {
	for _, tc := range []struct {
		id, role, stage, fault string
		round                  int
		change                 func(*posix.ClientIOEvidence)
	}{
		{posix.DirectBuffered, "client1", "direct-write", "missing-direct", 0, func(v *posix.ClientIOEvidence) { v.Flags &^= syscall.O_DIRECT }},
		{posix.DirectBuffered, "client1", "direct-read", "unaligned", 1, func(v *posix.ClientIOEvidence) { v.Aligned4096 = false }},
		{posix.DirectBuffered, "client2", "buffered-read", "direct-fallback", 2, func(v *posix.ClientIOEvidence) { v.Flags |= syscall.O_DIRECT }},
		{posix.DirectBuffered, "client2", "buffered-write", "missing-sync", 3, func(v *posix.ClientIOEvidence) { v.Synced = false }},
		{posix.DirectBuffered, "client1", "direct-read", "short", 3, func(v *posix.ClientIOEvidence) { v.Transfers[0].Returned-- }},
		{posix.Allocate, "client1", "verify", "missing-extension", 1, func(v *posix.ClientIOEvidence) { v.FileSize = 65536 }},
		{posix.KeepSize, "client2", "allocate", "wrong-mode", 1, func(v *posix.ClientIOEvidence) { v.Range.Mode = 0 }},
		{posix.ZeroRange, "client2", "verify", "no-extension", 2, func(v *posix.ClientIOEvidence) { v.FileSize = 65536 }},
		{posix.ZeroKeep, "client2", "verify", "extra-tail", 0, func(v *posix.ClientIOEvidence) { v.EOF = false }},
		{posix.PunchHole, "client1", "verify", "wrong-inode", 1, func(v *posix.ClientIOEvidence) { v.Inode++ }},
		{posix.PunchHole, "client1", "allocate", "wrong-offset", 0, func(v *posix.ClientIOEvidence) { v.Range.Offset++ }},
	} {
		t.Run(tc.id+"/"+tc.fault, func(t *testing.T) {
			test, _ := Lookup(tc.id)
			l, _ := check.New(test.Spec)
			c := clientIOContext(t, l)
			c.Clients[tc.role] = alteredIO{c.Clients[tc.role].(clientIOFixture), func(q posix.ClientIORequest, v *posix.ClientIOEvidence, _ *executor.OperationTiming) {
				if q.Stage == tc.stage && q.Round == tc.round {
					tc.change(v)
				}
			}}
			var mismatch *ConsistencyError
			if err := test.Run(t.Context(), c); !errors.As(err, &mismatch) {
				t.Fatalf("expected consistency failure, got %v", err)
			}
		})
	}
	// Corrupt the file itself after publication, leaving reported evidence intact.
	for _, tc := range []struct {
		id, role, stage string
		offset          int64
	}{
		{posix.DirectBuffered, "client2", "buffered-write", 4095},
		{posix.PunchHole, "client1", "allocate", 32767},
		{posix.PunchHole, "client1", "allocate", 49152},
		{posix.ZeroRange, "client1", "allocate", 16384},
		{posix.ZeroKeep, "client1", "allocate", 65535},
		{posix.Allocate, "client1", "allocate", 81919},
		{posix.KeepSize, "client1", "allocate", 0},
	} {
		t.Run(tc.id+"/corrupt", func(t *testing.T) {
			test, _ := Lookup(tc.id)
			l, _ := check.New(test.Spec)
			c := clientIOContext(t, l)
			cl := c.Clients[tc.role].(clientIOFixture)
			c.Clients[tc.role] = alteredIO{cl, func(q posix.ClientIORequest, v *posix.ClientIOEvidence, _ *executor.OperationTiming) {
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
				t.Fatalf("corruption at %d accepted: %v", tc.offset, err)
			}
		})
	}
}

type failedRangeCall struct {
	clientIOFixture
	call  string
	errno syscall.Errno
}

func (f failedRangeCall) RunClientIO(context.Context, string, posix.ClientIORequest, time.Time) (posix.ClientIOEvidence, *executor.OperationTiming, executor.OpResult, error) {
	return posix.ClientIOEvidence{FailedCall: f.call}, nil, executor.OpResult{Errno: int(f.errno)}, nil
}
func TestRangeIOUnsupported(t *testing.T) {
	for _, tc := range []struct {
		id, stage, call string
		errno           syscall.Errno
		blocked         bool
	}{
		{posix.MappedSync, "msync", "mmap", syscall.ENODEV, true},
		{posix.MappedSync, "msync", "msync", syscall.EIO, false},
		{posix.MappedSync, "msync", "msync", syscall.EINVAL, false},
		{posix.DirectBuffered, "direct-write", "open", syscall.EINVAL, true},
		{posix.DirectBuffered, "direct-read", "pread", syscall.EOPNOTSUPP, true},
		{posix.ZeroKeep, "allocate", "fallocate", syscall.EOPNOTSUPP, true},
		{posix.Allocate, "allocate", "fallocate", syscall.ENOSYS, true},
		{posix.PunchHole, "allocate", "fallocate", syscall.EINVAL, false},
		{posix.DirectBuffered, "direct-write", "pwrite", syscall.EIO, false},
		{posix.DirectBuffered, "direct-write", "fsync", syscall.EOPNOTSUPP, false},
	} {
		c := clientIOContext(t, nil)
		c.Clients["client1"] = failedRangeCall{c.Clients["client1"].(clientIOFixture), tc.call, tc.errno}
		r := runClientTask(t.Context(), c, tc.id, tc.stage, clientTask{}, time.Now())
		var unsupported *UnsupportedIOError
		var target *TargetError
		if errors.As(r.err, &unsupported) != tc.blocked || errors.As(r.err, &target) == tc.blocked || r.errno != int(tc.errno) {
			t.Fatalf("%+v got %v", tc, r.err)
		}
	}
}
