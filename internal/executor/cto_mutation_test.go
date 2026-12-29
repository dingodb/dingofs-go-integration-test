package executor

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestCTOMutationsPublishExactContent(t *testing.T) {
	for _, sync := range []bool{false, true} {
		// A synchronous mutation can wait for local storage under load.
		// This test checks the published bytes and has no latency assertion.
		w, _ := startTestHelperWithTimeout(t, 5*time.Second)
		ctx := context.Background()
		base := bytes.Repeat([]byte("A"), 65536)
		if r, e := w.WriteFile(ctx, "payload", base); e != nil || r.Errno != 0 {
			t.Fatalf("baseline %+v %v", r, e)
		}
		extended := append(bytes.Clone(base[:1024]), make([]byte, 1024)...)
		appended := append(bytes.Clone(extended), "tail"...)
		patched := bytes.Clone(appended)
		copy(patched[1023:], "XY")
		for _, tc := range []struct {
			m    FileMutation
			want []byte
		}{
			{FileMutation{Kind: "truncate", Size: 1024, Sync: sync}, base[:1024]},
			{FileMutation{Kind: "truncate", Size: 2048, Sync: sync}, extended},
			{FileMutation{Kind: "append", Data: []byte("tail"), Sync: sync}, appended},
		} {
			r, e := w.PublishMutation(ctx, "payload", tc.m)
			if e != nil || r.Errno != 0 {
				t.Fatalf("publish %+v %v", r, e)
			}
			got, r, e := w.ReadFile(ctx, "payload")
			if e != nil || r.Errno != 0 || !bytes.Equal(got, tc.want) {
				t.Fatalf("mutation %s got %d want %d %+v %v", tc.m.Kind, len(got), len(tc.want), r, e)
			}
		}
		r, e := w.PublishMutation(ctx, "payload", FileMutation{Kind: "pwrite", Offset: 1023, Data: []byte("XY"), Sync: sync})
		if e != nil || r.Errno != 0 || r.Bytes != 2 {
			t.Fatalf("pwrite %+v %v", r, e)
		}
		got, r, e := w.ReadFile(ctx, "payload")
		if e != nil || r.Errno != 0 || !bytes.Equal(got, patched) {
			t.Fatalf("read after pwrite len=%d want=%d result=%+v err=%v", len(got), len(patched), r, e)
		}
	}
}

func TestCTOMutationRejectsInvalidWithoutChanges(t *testing.T) {
	w, _ := startTestHelper(t)
	ctx := context.Background()
	_, _ = w.WriteFile(ctx, "payload", []byte("safe"))
	for _, m := range []FileMutation{{Kind: "other"}, {Kind: "truncate", Size: -1}, {Kind: "append"}, {Kind: "pwrite", Offset: -1, Data: []byte("x")}, {Kind: "pwrite", Data: make([]byte, 4097)}, {Kind: "append", Data: make([]byte, 65537)}} {
		r, e := w.PublishMutation(ctx, "payload", m)
		if e == nil && r.Errno == 0 {
			t.Fatalf("accepted %+v", m)
		}
	}
	got, r, e := w.ReadFile(ctx, "payload")
	if e != nil || r.Errno != 0 || string(got) != "safe" {
		t.Fatalf("target changed %q %+v %v", got, r, e)
	}
}

func TestCTOMutationLostReplyIsUnknownAndNotRetried(t *testing.T) {
	ctx := context.Background()
	bin, _ := os.Executable()
	mount := t.TempDir()
	w, e := Start(ctx, bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "mutation-lost", ActorID: "mutation-die", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second})
	if e != nil {
		t.Fatal(e)
	}
	_, e = w.WriteFile(ctx, "payload", []byte("base"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.PublishMutation(ctx, "payload", FileMutation{Kind: "append", Data: []byte("tail")}); e == nil {
		t.Fatal("lost reply accepted")
	}
	events := w.Events()
	count := 0
	for _, event := range events {
		if event.Op == "publish_mutation" {
			count++
			if !event.Unknown || event.Publication == nil || event.Publication.Sync || event.Publication.DataLength != 4 {
				t.Fatalf("lost evidence %+v", event)
			}
			event.Publication.Kind = "changed"
		}
	}
	if count != 1 {
		t.Fatalf("mutation retried %d times", count)
	}
	for _, event := range w.Events() {
		if event.Publication != nil && event.Publication.Kind != "append" {
			t.Fatal("publication evidence aliased")
		}
	}
	_ = w.Close(ctx)
	data, e := os.ReadFile(filepath.Join(mount, ".dingofs-test/run/mutation-lost/payload"))
	if e != nil || string(data) != "basetail" {
		t.Fatalf("lost mutation target %q %v", data, e)
	}
}

func TestFirstOpenDigestPreservesMissingTargetErrno(t *testing.T) {
	w, _ := startTestHelper(t)
	_, _, r, e := w.DigestFirstOpen(context.Background(), "missing")
	if e != nil || r.Errno != int(syscall.ENOENT) {
		t.Fatalf("target errno lost %+v %v", r, e)
	}
}
