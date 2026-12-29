package cases

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type scriptedWindow struct {
	localClient
	calls                  int
	staleFirst, staleFinal bool
}

func (r *scriptedWindow) DigestFirstOpen(ctx context.Context, p string) (string, int64, executor.OpResult, error) {
	data, op, err := r.ReadFile(ctx, p)
	r.calls++
	if r.calls == 2 && r.staleFirst || r.calls == 3 && r.staleFinal {
		for i := range data {
			data[i] = 0x31
		}
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), int64(len(data)), op, err
}

func TestFunctionalCoverageReopenKeepsFirstEvidence(t *testing.T) {
	for _, staleFinal := range []bool{false, true} {
		tc, _ := Lookup("data.reopen_sample")
		l, _ := check.New(tc.Spec)
		r := &scriptedWindow{localClient: localClient{t.TempDir()}, staleFirst: !staleFinal, staleFinal: staleFinal}
		var samples []report.VisibilityObservation
		c := &CaseContext{Client: r, Reader: r, ReaderCTO: r, Checks: l, ConsistencyContract: "final-consistency", ConsistencyWindow: 30 * time.Millisecond, Observations: &samples}
		err := tc.Run(t.Context(), c)
		if (err != nil) != staleFinal || (l.Finish().Status == report.Pass) == staleFinal || r.calls != 3 {
			t.Fatalf("staleFinal=%v err=%v opens=%d", staleFinal, err, r.calls)
		}
		var first, last string
		for _, v := range samples {
			switch v.Phase {
			case "reopen/first":
				first = v.Digest
			case "reopen/final":
				last = v.Digest
			}
		}
		if first == "" || last == "" || first == last {
			t.Fatalf("lost first or final observation: %+v", samples)
		}
	}
}

type badOffsets struct{ localClient }

func (b badOffsets) ProbeOffsets(context.Context) (posix.OffsetProbe, executor.OpResult, error) {
	return posix.OffsetProbe{WriteErrno: int(syscall.EBADF), WriteCount: -1, Seek: 2, AfterZero: 2, AfterPread: 6, Pread: []byte("ef"), Sequential: []byte("cdefgh"), ReadOnly: []byte("abcdefgh"), SameInode: true}, executor.OpResult{}, nil
}
func TestFunctionalCoverageOffsetMovement(t *testing.T) {
	tc, _ := Lookup("fs.open_offsets_eof")
	l, _ := check.New(tc.Spec)
	err := tc.Run(t.Context(), &CaseContext{Client: badOffsets{localClient{t.TempDir()}}, Checks: l})
	if err == nil || l.Finish().Status != report.Fail {
		t.Fatal("pread changed sequential offset without failing")
	}
}

type ownedFixture struct{ *jointFixture }

func (f ownedFixture) WriteFile(_ context.Context, p string, data []byte) (executor.OpResult, error) {
	file, e := f.root.OpenFile(p, true)
	if e != nil {
		return executor.OpResult{}, e
	}
	n, e := file.Write(data)
	return executor.OpResult{Bytes: int64(n)}, errors.Join(e, file.Close())
}
func (f ownedFixture) Mkdir(_ context.Context, p string) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.Mkdir(p)
}
func (f ownedFixture) Rename(_ context.Context, p, q string) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.Rename(p, q)
}
func (f ownedFixture) ProbeBasicIO(_ context.Context, id string, seed uint64) (posix.BasicIOEvidence, executor.OpResult, error) {
	v, err := f.root.ProbeBasicIO(id, seed)
	return v, executor.OpResult{}, err
}

func (f ownedFixture) DigestFile(_ context.Context, name string) (string, int64, executor.OpResult, error) {
	digest, n, err := f.root.DigestFile(name)
	return digest, n, executor.OpResult{Bytes: n}, err
}

func (f ownedFixture) ProbeOffsets(context.Context) (posix.OffsetProbe, executor.OpResult, error) {
	evidence, e := f.root.ProbeOffsets()
	return evidence, executor.OpResult{}, e
}
func (f ownedFixture) AcceptPublication(_ context.Context, x posix.PublicationChange) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.AcceptPublication(x)
}
func (f ownedFixture) ChangePublication(_ context.Context, x posix.PublicationChange, b []byte) (uint64, executor.OpResult, error) {
	ino, e := f.root.ChangePublication(x, b)
	return ino, executor.OpResult{}, e
}

type writableHeldFixture struct{ *heldLocal }

func (h writableHeldFixture) SyncHeld(context.Context) (executor.OpResult, error) {
	return executor.OpResult{}, h.file.Sync()
}
func functionalContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	t.Helper()
	c := jointPublicationContext(t, l, id)
	a, b := ownedFixture{c.Client.(*jointFixture)}, ownedFixture{c.Reader.(*jointFixture)}
	c.Client, c.Reader = a, b
	c.WriterMetadata = a
	switch id {
	case "data.rename_held_write":
		h := writableHeldFixture{&heldLocal{localClient: a.localClient}}
		c.Client, c.WriterMetadata = h, h
	case "data.reopen_quiet", "data.reopen_sample":
		r := &scriptedWindow{localClient: a.localClient}
		c.Client, c.ReaderCTO = r, r
		c.ConsistencyWindow = 30 * time.Millisecond
	}
	c.Clients["client1"], c.Clients["client2"] = c.Client, c.Reader
	return c
}

// A successful return count alone cannot prove the held inode was changed.
type droppedHeldWrite struct{ writableHeldFixture }

func (d droppedHeldWrite) WriteHeldAt(_ context.Context, _ int64, b []byte) (executor.OpResult, error) {
	return executor.OpResult{Bytes: int64(len(b))}, nil
}

func TestFunctionalCoverageHeldAndColdCounterexamples(t *testing.T) {
	for _, id := range []string{"data.rename_held_write", "meta.publish_peer_changes"} {
		t.Run(id, func(t *testing.T) {
			tc, _ := Lookup(id)
			l, _ := check.New(tc.Spec)
			c := functionalContext(t, l, id)
			if id == "data.rename_held_write" {
				c.Client = droppedHeldWrite{c.Client.(writableHeldFixture)}
				c.Clients["client1"] = c.Client
			} else {
				c.Clients["client3"].(*jointFixture).fault = "stale-root"
			}
			if e := tc.Run(t.Context(), c); e == nil || l.Finish().Status != report.Fail {
				t.Fatalf("false pass for %s, err=%v", id, e)
			}
		})
	}
}
