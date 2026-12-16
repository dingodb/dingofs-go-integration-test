package report

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestLegacyReviewWindowUsesAllVerifiedAttempts(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const tasks = "source,id,profile,status,first,history,detail,run_id\n" +
		"daily,read,disk,PASS,ERROR,ERROR > PASS,,second\n" +
		"daily,write,disk,PASS,PASS,PASS,,second\n" +
		"admin,quota,quota,BLOCKED,BLOCKED,BLOCKED,,\n"
	const attempts = "selection,id,profile,status,run_id,instance,dispatched,start\n" +
		"control,read,disk,PASS,extra,1,1,2030-01-01\n" +
		"daily,read,disk,ERROR,first,1,1,2000-01-01\n" +
		"daily,read,disk,PASS,second,1,1,2000-01-01\n"
	write("tasks.csv", tasks)
	start := time.Date(2026, 12, 14, 20, 32, 32, 0, beijing)
	end := start.Add(6*time.Hour + 50*time.Minute)
	runs := []HistoryRun{
		{ID: "extra", Start: start.Add(-time.Hour), At: end.Add(time.Hour), portal: &portalRun{Tasks: []portalTask{
			{ID: "read", Profile: "disk", Status: Pass, Started: true, Instance: "1"},
		}}},
		{ID: "second", Start: end.Add(-time.Minute), At: end, portal: &portalRun{Tasks: []portalTask{
			{ID: "read", Profile: "disk", Status: Pass, Started: true, Instance: "1"},
			{ID: "write", Profile: "disk", Status: Pass, Started: true, Instance: "2"},
		}}},
		{ID: "first", Start: start, At: start.Add(time.Minute), portal: &portalRun{Tasks: []portalTask{
			{ID: "read", Profile: "disk", Status: Error, Started: true, Instance: "1"},
		}}},
	}
	load := func() review {
		t.Helper()
		h := History{Runs: runs}
		h.loadReviews(dir, []string{filepath.Join(dir, "tasks.csv")})
		if len(h.reviews) != 1 || len(h.Warnings) != 0 {
			t.Fatalf("lost review: %v", h.Warnings)
		}
		return h.reviews[0]
	}
	for _, log := range []string{"", attempts} {
		if log != "" {
			write("attempts.csv", log)
		}
		v := load()
		if len(v.SourceRuns) != 0 || !v.Start.IsZero() || !v.End.IsZero() {
			t.Fatal("a missing or partial attempt log cannot establish a time range")
		}
	}
	write("attempts.csv", attempts+"daily,write,disk,PASS,second,2,1,2000-01-01\n")
	v := load()
	if !slices.Equal(v.SourceRuns, []string{"first", "second"}) || !v.Start.Equal(start) || !v.End.Equal(end) {
		t.Fatalf("incorrect review window: %v from %v to %v", v.SourceRuns, v.Start, v.End)
	}
	for _, at := range []time.Time{{}, start.Add(-time.Minute)} {
		runs[2].At = at
		v = load()
		if len(v.SourceRuns) != 2 || !v.Start.IsZero() || !v.End.IsZero() {
			t.Fatal("missing or invalid timestamps must suppress the span, retaining version sources")
		}
	}
}
