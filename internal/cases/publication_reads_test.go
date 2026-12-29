package cases

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type publicationReadFixture struct {
	writableHeldFixture
	role     string
	root     *posix.Root
	baseline *os.File
	reads    int
	alter    func(int, []byte) []byte
	fault    string
}

func (f *publicationReadFixture) WriteFileSyncOpen(_ context.Context, name string, b []byte) (executor.OpResult, error) {
	file, e := f.root.OpenFile(name, true)
	if e != nil {
		return executor.OpResult{}, e
	}
	f.baseline = file
	n, e := file.Write(b)
	if e == nil {
		e = file.Sync()
	}
	return executor.OpResult{Bytes: int64(n)}, e
}
func (f *publicationReadFixture) ReleaseFile(context.Context) (executor.OpResult, error) {
	return executor.OpResult{}, f.baseline.Close()
}
func (f *publicationReadFixture) ReadFirstFile(ctx context.Context) ([]byte, executor.OpResult, error) {
	f.reads++
	b, r, e := f.ReadFile(ctx, "payload")
	if f.alter != nil {
		b = f.alter(f.reads, b)
		r.Bytes = int64(len(b))
	}
	return b, r, e
}
func (f *publicationReadFixture) CommitHistory(_ context.Context, m posix.HistoryMutation, data []byte) (posix.HistoryCommit, executor.OpResult, error) {
	v, e := f.root.CommitHistory(f.role, m, data)
	if f.fault == "sync" {
		v.Synced = false
	}
	if f.fault == "close" {
		v.Closed = false
	}
	return v, executor.OpResult{Bytes: v.Bytes}, e
}

func publicationReadContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	c := publicationContext(t, l)
	for role, client := range c.Clients {
		p := client.(*publicationFixture)
		c.Clients[role] = &publicationReadFixture{writableHeldFixture: writableHeldFixture{&heldLocal{localClient: p.localClient}}, role: role, root: p.root}
	}
	c.Client, c.Reader = c.Clients["client1"], c.Clients["client2"]
	c.Observations = &[]report.VisibilityObservation{}
	c.ConsistencyWindow = 100 * time.Millisecond
	c.FreshHistoryRead = func(ctx context.Context, role string, phase int) (executor.HistoryRead, error) {
		b, r, e := c.Clients[role].ReadFile(ctx, "payload")
		return executor.HistoryRead{PID: 100 + phase, ResidentPID: 1, Data: b, Result: r}, e
	}
	return c
}

func TestPublicationReadsRejectFalsePass(t *testing.T) {
	for _, test := range []struct{ id, fault string }{
		{HeldReopenFirst, "old prefix"}, {FsyncOpenSample, "torn"}, {FsyncOpenSample, "short"}, {FsyncOpenSample, "old final"},
		{posix.CloseHistory, "sync"}, {posix.CloseHistory, "close"}, {posix.CloseHistory, "stale block"}, {posix.CloseHistory, "wrong EOF"}, {posix.CloseHistory, "process reuse"},
	} {
		t.Run(test.id+"/"+test.fault, func(t *testing.T) {
			tc, _ := Lookup(test.id)
			l, _ := check.New(tc.Spec)
			c := publicationReadContext(t, l, test.id)
			a, b := c.Client.(*publicationReadFixture), c.Reader.(*publicationReadFixture)
			b.fault = test.fault
			b.alter = func(n int, data []byte) []byte {
				switch {
				case test.fault == "old prefix":
					copy(data, bytes.Repeat([]byte{0x35}, prefixSize))
				case test.fault == "torn" && n == 2:
					data[prefixSize] = 'A'
				case test.fault == "short" && n == 2:
					return data[:len(data)-1]
				case test.fault == "old final" && n == 3:
					return bytes.Repeat([]byte{'A'}, len(data))
				}
				return data
			}
			read := c.FreshHistoryRead
			c.FreshHistoryRead = func(ctx context.Context, role string, phase int) (executor.HistoryRead, error) {
				v, e := read(ctx, role, phase)
				switch {
				case test.fault == "process reuse" && phase == 4:
					v.PID = 102
				case test.fault == "stale block" && phase == 12:
					copy(v.Data[historyBlock:], closeHistoryBlock(c.Seed, 4, 1))
				case test.fault == "wrong EOF" && phase == 20:
					v.Data = append(v.Data, 0)
					v.Result.Bytes++
				}
				return v, e
			}
			err := tc.Run(t.Context(), c)
			if a.file != nil || b.file != nil {
				t.Fatal("leaked held file")
			}
			var gap *InconclusiveError
			if test.fault == "process reuse" {
				if !errors.As(err, &gap) || l.Finish().Status == report.Pass {
					t.Fatalf("expected inconclusive: %v", err)
				}
			} else if err == nil || l.Finish().Status != report.Fail {
				t.Fatalf("expected content or confirmation failure: %v", err)
			}
		})
	}
}

func TestPublicationReadsOldThenNew(t *testing.T) {
	tc, _ := Lookup(FsyncOpenSample)
	l, _ := check.New(tc.Spec)
	c := publicationReadContext(t, l, tc.ID)
	a, b := c.Client.(*publicationReadFixture), c.Reader.(*publicationReadFixture)
	b.alter = func(n int, data []byte) []byte {
		if n >= 2 && a.file == nil {
			t.Fatal("writer closed before reader")
		}
		if n == 2 {
			return bytes.Repeat([]byte{'A'}, len(data))
		}
		return data
	}
	if err := tc.Run(t.Context(), c); err != nil || l.Finish().Status != report.Pass || b.reads != 3 || a.file != nil {
		t.Fatalf("unexpected fsync sequence: %v", err)
	}
	var first, final string
	for _, o := range *c.Observations {
		if o.Phase == "sync/first" {
			first = o.Digest
		}
		if o.Phase == "sync/final" {
			final = o.Digest
			if o.RoundStartedElapsed < c.ConsistencyWindow {
				t.Fatal("early final read")
			}
		}
	}
	if first == "" || final == "" || first == final {
		t.Fatal("first sample overwritten")
	}
}
