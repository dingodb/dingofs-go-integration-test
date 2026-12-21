package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/steptrace"
)

func TestReadbackProjection(t *testing.T) {
	obs := VisibilityObservation{Phase: "read", Elapsed: 65 * time.Second, RoundStartedElapsed: 10 * time.Second, Errno: 5}
	c := CaseResult{ID: "data.writeback_restart_recovery", SessionID: "a", Status: Fail, Observations: []VisibilityObservation{obs}, StageFiles: []StageFileEvidence{{Phase: "old-writer-stopped", Pending: []string{"private/path"}, CacheDir: "private-dir"}}}
	g := GroupResult{SessionID: "a", Logs: []LogExcerpt{
		{Role: "client1", Text: "AsyncPutObject fail key(private/123_0_32) throughput minimum"},
		{Role: "client2", Text: "AsyncGetObject fail key(private/123_0_32) NoSuchKey\nAsyncGetObject fail key(other/123_0_32) NoSuchKey"},
	}}
	a := semanticEvidence(c, g, "")
	if len(a.Stages) != 1 || a.Stages[0].Pending != 1 || len(a.Blocks) != 1 || a.Blocks[0].Missing != 1 || a.Blocks[0].ID != "123_0_32" {
		t.Fatal(a)
	}
	raw, _ := json.Marshal(a)
	if strings.Contains(string(raw), "private") {
		t.Fatal(string(raw))
	}
	g.SessionID = "b"
	if len(semanticEvidence(c, g, "").Blocks) != 0 {
		t.Fatal("mixed log sessions")
	}
	var task portalTask
	task.addEvidence(c)
	o := task.Observations[0]
	if o.StartMillis != 10000 || o.Millis != 65000 || strings.Contains(o.Diagnosis.Phase, "第 0 轮") {
		t.Fatal(o)
	}
}

func TestRacePairsNeedBothEvents(t *testing.T) {
	dir := t.TempDir()
	instance := strings.Repeat("a", 32)
	file := instance + "-client1-events.json"
	c := CaseResult{ID: "meta.rename_unlink_race", InstanceID: instance, EventJournals: []string{file}}
	write := func(events string) {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("["+events+"]"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const rename = `{"step_id":"race","path":"src-1","Op":"race_rename","Result":{"Errno":0}}`
	const unlink = `{"step_id":"race","path":"src-1","Op":"race_unlink","Result":{"Errno":0}}`
	write(rename + "," + unlink)
	if r := raceCounts(dir, c); r == nil || r.Both != 1 || r.Rename != 0 || r.Unlink != 0 {
		t.Fatal(r)
	}
	for _, v := range []string{rename, rename + "," + rename, rename + "," + strings.Replace(unlink, "src-1", "src-2", 1), rename + "," + strings.Replace(unlink, `"Errno":0`, "", 1)} {
		write(v)
		if raceCounts(dir, c) != nil {
			t.Fatal("counted incomplete pair", v)
		}
	}
}

func TestFollowupBookIsAtomicAndKeepsOriginalStatus(t *testing.T) {
	id := strings.Repeat("a", 32)
	r := &portalRun{Tasks: []portalTask{{ID: "write", Status: Fail, Observations: []portalObservation{{Phase: "read", Millis: 2000}}}}}
	v := review{Name: id, Full: true, Tasks: []reviewTask{{ID: "write", Run: id, Number: 1, Status: Fail}}, MatrixRuns: []MatrixRun{{ID: id, Snapshot: r}}}
	a := FollowupItem{Run: id, ID: "write", Number: 1, Status: Fail, Samples: []ObservationSample{{Phase: "read", StartMillis: 1000, Millis: 2000}},
		Tracking: &FollowupRecord{Ticket: "A", Result: "未复测"}}
	book := FollowupBook{AsOf: "2026-12-21", MatrixID: id, Items: []FollowupItem{a, a}}
	if v.attachBook(book) == nil || v.Tasks[0].Tracking != nil || r.Tasks[0].Observations[0].StartMillis > 0 {
		t.Fatal("partially accepted duplicate")
	}
	book.Items = book.Items[:1]
	if err := v.attachBook(book); err != nil {
		t.Fatal(err)
	}
	if v.Tasks[0].Status != Fail || r.Tasks[0].Observations[0].StartMillis != 1000 || v.Tasks[0].Tracking.Ticket != "A" {
		t.Fatal("lost evidence")
	}
}

func TestOwnerViewsRequireSameObjectAndConfirmedStat(t *testing.T) {
	stat := func(actor, path, id string) steptrace.HelperEvent {
		return steptrace.HelperEvent{Actor: actor, Op: "stat", Path: path, ResponseKnown: true, Calls: []steptrace.FileCall{
			{API: "Root.Stat", Value: "inode=1128767453168612493 size=4096 mode=0755 uid=" + id + " gid=" + id + " nlink=2"},
		}}
	}
	step := steptrace.Record{Status: "FAIL", HelperEvents: []steptrace.HelperEvent{stat("client1", "dir", "1003"), stat("client2", "dir", "1004")}}
	step.ID = "grant"
	c := CaseResult{ID: "metadata.directory_access_cycle", Status: Fail, StepExecutions: []steptrace.Record{step}}
	if v := ownerViews(c); len(v) != 1 || v[0].Inode != "1128767453168612493" || v[0].Client1 != "1003:1003" || v[0].Client2 != "1004:1004" {
		t.Fatal(v)
	}
	step.HelperEvents[1].Path = "other"
	if len(ownerViews(c)) > 0 {
		t.Fatal("mixed paths")
	}
	step.HelperEvents[1].Path = "dir"
	step.HelperEvents[1].Unknown = true
	if len(ownerViews(c)) > 0 {
		t.Fatal("accepted unknown response")
	}
}
