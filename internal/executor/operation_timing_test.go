package executor

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type timingJSON struct {
	Started   int64             `json:"started_unix_nano"`
	Completed int64             `json:"completed_unix_nano"`
	Duration  time.Duration     `json:"duration"`
	Helper    *helperTimingJSON `json:"helper"`
}
type helperTimingJSON struct {
	Started    int64         `json:"started_unix_nano"`
	Completed  int64         `json:"completed_unix_nano"`
	Duration   time.Duration `json:"duration"`
	Validation time.Duration `json:"validation_duration"`
	Operation  time.Duration `json:"operation_duration"`
	Executed   bool          `json:"operation_executed"`
}

func eventTimingJSON(t *testing.T, e Event) *timingJSON {
	t.Helper()
	raw, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Timing  *timingJSON `json:"timing"`
		Path    string      `json:"path"`
		NewPath string      `json:"new_path"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Timing == nil {
		t.Fatalf("request timing missing: %s", raw)
	}
	return got.Timing
}
func TestOperationEventsRecordRequestAndHelperTime(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if _, err := s.WriteFile(ctx, "payload", []byte("trace")); err != nil {
		t.Fatal(err)
	}
	if _, r, err := s.Stat(ctx, "payload"); err != nil || r.Errno != 0 {
		t.Fatalf("stat %+v %v", r, err)
	}
	if _, r, err := s.Stat(ctx, "missing"); err != nil || r.Errno != int(syscall.ENOENT) {
		t.Fatalf("missing stat %+v %v", r, err)
	}
	for _, e := range s.Events() {
		got := eventTimingJSON(t, e)
		if got.Started <= 0 || got.Completed < got.Started || got.Duration <= 0 || got.Helper == nil {
			t.Fatalf("invalid timing %+v", got)
		}
		h := got.Helper
		if h.Started <= 0 || h.Completed < h.Started || h.Duration <= 0 || h.Validation < 0 || h.Operation < 0 || h.Duration < h.Validation+h.Operation || !h.Executed {
			t.Fatalf("invalid helper timing %+v", h)
		}
	}
}
func TestOperationTimingSeparatesReplyWait(t *testing.T) {
	s, mount := startTestHelper(t)
	if err := os.WriteFile(filepath.Join(mount, ".fixture-close-delay-client"), []byte("30ms"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	events := s.Events()
	got := eventTimingJSON(t, events[len(events)-1])
	if got.Helper == nil || got.Duration-got.Helper.Duration < 25*time.Millisecond {
		t.Fatalf("reply wait folded into helper work: %+v", got)
	}
}
func TestOperationTimingLostMutationHasNoHelperProof(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s, err := Start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "s", InstanceID: "i", ActorID: "die", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	if _, err := s.WriteFile(context.Background(), "payload", []byte("trace")); err == nil {
		t.Fatal("lost mutation accepted")
	}
	events := s.Events()
	e := events[len(events)-1]
	got := eventTimingJSON(t, e)
	if !e.Unknown || e.Error == "" || got.Helper != nil {
		t.Fatalf("unknown mutation acquired helper proof: %+v %+v", e, got)
	}
}
func TestHelperTimingSeparatesMountValidation(t *testing.T) {
	spec := StartSpec{RunID: "run", SessionID: "s", InstanceID: "i", ActorID: "a", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second}
	var in, out bytes.Buffer
	for i, op := range []string{"hello", "stat", "close"} {
		f := frame{header: header{Version: Protocol, Build: Build, RunID: "run", SessionID: "s", InstanceID: "i", ActorID: "a", Seq: uint64(i + 1), Op: op}}
		if i == 0 {
			f.Spec = &spec
		}
		if op == "stat" {
			f.Path = "missing"
		}
		if err := encode(&in, f); err != nil {
			t.Fatal(err)
		}
	}
	calls := 0
	err := serve(context.Background(), &in, &out, func(m, o string) (Identity, error) {
		calls++
		if calls == 2 {
			time.Sleep(15 * time.Millisecond)
		}
		return Identity{MountID: 99, Root: m, FSType: "fixture", Source: "temp", HostID: "fixture"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	scan := bufio.NewScanner(&out)
	for scan.Scan() {
		var got struct {
			Op     string
			Timing *helperTimingJSON `json:"operation_timing"`
			Result OpResult
		}
		if err := json.Unmarshal(scan.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Op != "stat" {
			continue
		}
		h := got.Timing
		if got.Result.Errno != int(syscall.ENOENT) || h == nil || h.Validation < 15*time.Millisecond || h.Duration < h.Validation+h.Operation || !h.Executed {
			t.Fatalf("validation not measured separately: %s", scan.Bytes())
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestOperationTraceUsesParentPhaseClock(t *testing.T) {
	s, _ := startTestHelper(t)
	origin := time.Now().Add(-5 * time.Millisecond)
	ctx := WithOperationTrace(context.Background(), "rename", 3, origin)
	if _, _, err := s.Stat(ctx, "missing"); err != nil {
		t.Fatal(err)
	}
	events := s.Events()
	e := events[len(events)-1]
	if e.Phase != "rename" || e.Attempt != 3 || e.Path != "missing" || e.Timing.PhaseOriginUnixNano != origin.UnixNano() || e.Timing.StartedElapsed < 5*time.Millisecond || e.Timing.CompletedElapsed-e.Timing.StartedElapsed != e.Timing.Duration {
		t.Fatalf("phase clock absent or inconsistent: %+v %+v", e, e.Timing)
	}
	if _, _, err := s.Stat(context.Background(), "missing"); err != nil {
		t.Fatal(err)
	}
	events = s.Events()
	e = events[len(events)-1]
	if e.Phase != "" || e.Attempt != 0 || e.Timing.PhaseOriginUnixNano != 0 {
		t.Fatalf("phase leaked between calls: %+v", e)
	}
}
func TestOperationEventsCopyStateWithoutFileContents(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	secret := []byte("marker-only-in-target-data")
	if _, err := s.WriteFile(ctx, "payload", secret); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Stat(ctx, "payload"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Exists(ctx, "payload"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ReadDir(ctx); err != nil {
		t.Fatal(err)
	}
	events := s.Events()
	raw, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, secret) {
		t.Fatal("file contents retained in operation trace")
	}
	found := 0
	for i := range events {
		e := &events[i]
		switch e.Op {
		case "stat":
			if e.Metadata == nil || e.Metadata.Size != int64(len(secret)) || e.Path != "payload" {
				t.Fatalf("stat state absent: %+v", e)
			}
			e.Metadata.Size = -1
			found++
		case "exists":
			if e.Exists == nil || !*e.Exists {
				t.Fatalf("exists state absent: %+v", e)
			}
			*e.Exists = false
			found++
		case "readdir":
			if len(e.Names) != 1 || e.Names[0] != "payload" {
				t.Fatalf("directory state absent: %+v", e)
			}
			e.Names[0] = "mutated"
			found++
		}
		e.Timing.Duration = -1
		if e.Timing.Helper != nil {
			e.Timing.Helper.Duration = -1
		}
	}
	if found != 3 {
		t.Fatalf("state events found %d", found)
	}
	for _, e := range s.Events() {
		if e.Timing.Duration < 0 || e.Timing.Helper != nil && e.Timing.Helper.Duration < 0 || e.Metadata != nil && e.Metadata.Size < 0 || e.Exists != nil && !*e.Exists || len(e.Names) > 0 && e.Names[0] == "mutated" {
			t.Fatalf("caller changed retained evidence: %+v", e)
		}
	}
}

func TestLegacyOperationEventHasNoFabricatedTiming(t *testing.T) {
	var event Event
	if err := json.Unmarshal([]byte(`{"Seq":1,"Op":"stat","Result":{"Bytes":0,"Errno":2},"Unknown":false,"Error":""}`), &event); err != nil {
		t.Fatal(err)
	}
	if event.Timing != nil || event.Metadata != nil || event.Exists != nil || event.Phase != "" || event.Attempt != 0 {
		t.Fatalf("legacy event acquired new evidence: %+v", event)
	}
}
func TestTimingProtocolRejectsOldHandshakeBeforeProbe(t *testing.T) {
	for _, old := range []header{{Version: Protocol - 1, Build: Build}, {Version: Protocol, Build: "dingofs-test-r13"}} {
		old.RunID, old.SessionID, old.InstanceID, old.ActorID, old.Seq, old.Op = "run", "s", "i", "a", 1, "hello"
		spec := StartSpec{RunID: "run", SessionID: "s", InstanceID: "i", ActorID: "a", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second}
		var in, out bytes.Buffer
		if err := encode(&in, frame{header: old, Spec: &spec}); err != nil {
			t.Fatal(err)
		}
		calls := 0
		err := serve(context.Background(), &in, &out, func(string, string) (Identity, error) { calls++; return Identity{}, nil })
		if err == nil || calls != 0 || out.Len() != 0 {
			t.Fatalf("old handshake reached target: err=%v calls=%d out=%q", err, calls, out.String())
		}
	}
}
