package cases

import (
	"context"
	"dingofs-test/internal/control"
	"dingofs-test/internal/report"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestDirStatMismatchReportsMaintainedAndStrictValues(t *testing.T) {
	maintained := control.DirStat{Files: 1, Directories: 1, Inodes: 2, Length: 4096}
	strict := control.DirStat{Files: 2, Directories: 1, Inodes: 3, Length: 8192}
	err := dirStatMismatch(maintained, strict)
	if err == nil {
		t.Fatal("mismatch accepted")
	}
	for _, want := range []string{
		"maintained(files=1 directories=1 inodes=2 length=4096)",
		"strict(files=2 directories=1 inodes=3 length=8192)",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q missing %q", err, want)
		}
	}
}

func TestDirStatDescendantsRemovesStrictScanRoot(t *testing.T) {
	strict := control.DirStat{Files: 1, Directories: 2, Inodes: 3, Length: 1024}
	got := dirStatDescendants(strict)
	if got.Files != 1 || got.Directories != 1 || got.Inodes != 2 || got.Length != 1024 {
		t.Fatalf("descendants=%+v", got)
	}
}

type dirStatFault struct {
	*semanticsControl
	mode       string
	repairs    []string
	staleReads int
}

func (f *dirStatFault) DirInfo(ctx context.Context, name string) (control.DirStat, error) {
	stat, err := f.semanticsControl.DirInfo(ctx, name)
	switch f.mode {
	case "wrong-root":
		if name == "scope" && stat.Files != 0 {
			stat.Length++
		}
	case "stale-source":
		if name == "source" && f.client.data["scope/renamed"] != nil {
			stat.Files, stat.Inodes, stat.Length = 1, 1, 1024
		}
	case "wrong-child":
		if name == "scope/child" {
			stat.Length = 0
		}
	case "stale-once":
		if stat.Files != 0 && f.staleReads == 0 {
			f.staleReads++
			stat.Length = 0
		}
	case "transport":
		if stat.Files != 0 {
			return control.DirStat{}, errors.New("cannot read counters")
		}
	}
	return stat, err
}

func (f *dirStatFault) DirSync(ctx context.Context, name string) (control.DirStat, error) {
	f.repairs = append(f.repairs, name)
	// Simulate repair returning the correct values even when live counts were wrong.
	stat, err := f.semanticsControl.DirSync(ctx, name)
	if f.mode == "bad-repair" {
		stat.Inodes++
	}
	return stat, err
}

func (f *dirStatFault) DirInfoRecursive(ctx context.Context, name string) (control.DirStat, error) {
	stat, err := f.semanticsControl.DirInfoRecursive(ctx, name)
	if f.mode == "shallow-scan" {
		stat.Files, stat.Inodes, stat.Length = 1, 3, 1024
	}
	return stat, err
}

func TestDirStatAccountingRejectsIncorrectCounters(t *testing.T) {
	for _, tt := range []struct {
		mode    string
		run     func(context.Context, *CaseContext) error
		want    string
		repairs int
	}{
		{"wrong-root", DirStatBasicDelta, "scope before repair", 0},
		{"stale-source", DirStatRenameAccounting, "source before repair", 0},
		{"wrong-child", DirStatRecursiveReconcile, "scope/child before repair", 0},
		{"bad-repair", DirStatBasicDelta, "scope after repair", 1},
		{"shallow-scan", DirStatRecursiveReconcile, "dirstat mismatch", 2},
	} {
		t.Run(tt.mode, func(t *testing.T) {
			client := newSemanticsClient()
			f := &dirStatFault{semanticsControl: &semanticsControl{client: client}, mode: tt.mode}
			ledger := semanticsLedger(t, "baseline", "delta", "reconciled")
			err := tt.run(context.Background(), &CaseContext{Client: client, DirStat: f, Checks: ledger, ConsistencyWindow: time.Millisecond})
			if err == nil || !strings.Contains(err.Error(), tt.want) || ledger.Finish().Status != report.Fail || len(f.repairs) != tt.repairs {
				t.Fatalf("err=%v result=%+v repairs=%v", err, ledger.Finish(), f.repairs)
			}
		})
	}
}

func TestDirStatAccountingRetriesOnlyStaleCounts(t *testing.T) {
	for _, mode := range []string{"stale-once", "transport"} {
		t.Run(mode, func(t *testing.T) {
			client := newSemanticsClient()
			f := &dirStatFault{semanticsControl: &semanticsControl{client: client}, mode: mode}
			ledger := semanticsLedger(t, "baseline", "delta", "reconciled")
			err := DirStatBasicDelta(context.Background(), &CaseContext{Client: client, DirStat: f, Checks: ledger, ConsistencyWindow: time.Second})
			result := ledger.Finish()
			if mode == "transport" {
				if err == nil || !strings.Contains(err.Error(), "cannot read counters") || len(f.repairs) != 0 || result.Status != report.Inconclusive {
					t.Fatalf("err=%v result=%+v repairs=%v", err, result, f.repairs)
				}
			} else if err != nil || result.Status != report.Pass || len(f.repairs) != 1 || f.staleReads != 1 {
				t.Fatalf("err=%v result=%+v repairs=%v", err, result, f.repairs)
			}
		})
	}
}
