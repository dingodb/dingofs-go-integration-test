package executor

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func TestSeededSyncWriteSendsOneRequestAndHoldsFileUntilRelease(t *testing.T) {
	s, mount := startTestHelper(t)
	const name = "seeded-file.bin"
	const size = (1 << 20) + 17
	const seed = ^uint64(0) - 18
	ctx := context.Background()
	var wire bytes.Buffer
	s.in = struct {
		io.Writer
		io.Closer
	}{io.MultiWriter(s.in, &wire), s.in}
	r, err := s.WriteSeededSyncOpen(ctx, name, seed, size)
	if err != nil || r.Errno != 0 || r.Bytes != size {
		t.Fatalf("seeded write result=%+v err=%v", r, err)
	}
	events := s.Events()[1:]
	if len(events) != 1 || events[0].Op != "write_seeded_sync_open" || events[0].Path != name {
		t.Fatalf("expected one seeded write request, got %+v", events)
	}
	request, err := decode(wire.Bytes())
	if err != nil || request.Seed != seed || request.Size != size || len(request.Data) != 0 {
		t.Fatalf("wire request seed=%d size=%d payload=%d error=%v", request.Seed, request.Size, len(request.Data), err)
	}
	path := filepath.Join(mount, ".dingofs-test", "run-test", "instance-test", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Golden digest of the generation-1 payload, including its partial final block.
	const want = "602202de9f8090fd44fd6a7bf8cfaa84d770dbdeea0e2533ab666eee931349ea"
	if got := digestForTest(data); len(data) != size || got != want {
		t.Fatalf("payload length=%d sha256=%s", len(data), got)
	}
	hasOpenFD := func() bool {
		fdDir := filepath.Join("/proc", strconv.Itoa(s.cmd.Process.Pid), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, fd := range fds {
			if target, err := os.Readlink(filepath.Join(fdDir, fd.Name())); err == nil && target == path {
				return true
			}
		}
		return false
	}
	if !hasOpenFD() {
		t.Fatal("helper closed the fsynced file before release")
	}
	if r, err := s.ReleaseFile(ctx); err != nil || r.Errno != 0 {
		t.Fatalf("release result=%+v err=%v", r, err)
	}
	if hasOpenFD() {
		t.Fatal("helper kept the file open after release")
	}
}

func TestLostSeededWriteAndReleaseResponsesAreUnknown(t *testing.T) {
	for _, op := range []string{"write_seeded_sync_open", "release_file"} {
		t.Run(op, func(t *testing.T) {
			ctx := context.Background()
			bin, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			mount := t.TempDir()
			s, err := Start(ctx, bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "lose-" + op, Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(ctx)
			r, err := s.WriteSeededSyncOpen(ctx, "payload", 42, chunkSize+1)
			if op == "release_file" {
				if err != nil || r.Errno != 0 {
					t.Fatalf("setup write=%+v error=%v", r, err)
				}
				_, err = s.ReleaseFile(ctx)
			}
			if !errors.Is(err, ErrMutationUnknown) {
				t.Errorf("lost %s response error=%v", op, err)
			}
			// An unavailable helper must not replay the operation or attribute a
			// previous request's unknown outcome to this new call.
			if _, err := s.WriteSeededSyncOpen(ctx, "again", 42, 16); err == nil || errors.Is(err, ErrMutationUnknown) {
				t.Errorf("subsequent unsent write error=%v", err)
			}
			count := 0
			for _, ev := range s.Events() {
				if ev.Op == op {
					count++
					if !ev.Unknown || ev.Timing.Helper != nil {
						t.Errorf("lost response event=%+v", ev)
					}
				}
			}
			if count != 1 {
				t.Errorf("got %d %s requests after response loss", count, op)
			}
			info, err := os.Stat(filepath.Join(mount, ".dingofs-test", "run", "instance", "payload"))
			if err != nil || info.Size() != chunkSize+1 {
				t.Fatalf("mutation did not reach target: %v %v", info, err)
			}
		})
	}
}

func TestSeededWriteKnownFailures(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	before := len(s.Events())
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.WriteSeededSyncOpen(cancelled, "payload", 0, 8); !errors.Is(err, context.Canceled) || errors.Is(err, ErrMutationUnknown) {
		t.Fatalf("undispatched cancellation error=%v", err)
	}
	for _, size := range []int{-1, 0, 16<<20 + 1} {
		if _, err := s.WriteSeededSyncOpen(ctx, "payload", 0, size); err == nil || errors.Is(err, ErrMutationUnknown) {
			t.Errorf("invalid size %d error=%v", size, err)
		}
	}
	if got := len(s.Events()); got != before {
		t.Fatalf("dispatched invalid or cancelled requests: %d new events", got-before)
	}
	r, err := s.WriteSeededSyncOpen(ctx, "missing/payload", 0, 8)
	if err != nil || r.Errno != int(syscall.ENOENT) || s.Events()[before].Unknown {
		t.Fatalf("expected known ENOENT, got %+v err=%v events=%+v", r, err, s.Events())
	}
	if err := s.in.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = s.WriteSeededSyncOpen(ctx, "unsent", 0, 8)
	if err == nil || errors.Is(err, ErrMutationUnknown) || s.Events()[before+1].Unknown {
		t.Fatalf("write to closed pipe dispatched no bytes: err=%v events=%+v", err, s.Events())
	}
}

func TestInvalidReplyDoesNotContributeEvidence(t *testing.T) {
	for _, op := range []string{"write_seeded_sync_open", "read", "digest_first_open"} {
		t.Run(op, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			defer w.Close()
			s := &Supervisor{in: w, responses: make(chan received, 1), spec: StartSpec{RequestTimeout: time.Second}}
			s.responses <- received{f: frame{
				header: header{Version: Protocol, Build: Build, Op: op, Seq: 99},
				Result: OpResult{Bytes: 4096, Errno: int(syscall.ENOSPC)}, Data: []byte("stray"), Digest: "stray",
			}}
			ctx := context.Background()
			var result OpResult
			var digest string
			var size int64
			var data []byte
			switch op {
			case "write_seeded_sync_open":
				result, err = s.WriteSeededSyncOpen(ctx, "payload", 0, 4096)
			case "read":
				data, result, err = s.ReadFile(ctx, "payload")
			case "digest_first_open":
				digest, size, result, err = s.DigestFirstOpen(ctx, "payload")
			}
			event := s.Events()[0]
			unknown := op == "write_seeded_sync_open"
			if err == nil || errors.Is(err, ErrMutationUnknown) != unknown || event.Unknown != unknown || result != (OpResult{}) || event.Result != (OpResult{}) || digest != "" || size != 0 || len(data) != 0 {
				t.Fatalf("unexpected evidence from mismatched reply: result=%+v event=%+v digest=%q size=%d data=%q err=%v", result, event, digest, size, data, err)
			}
		})
	}
}
