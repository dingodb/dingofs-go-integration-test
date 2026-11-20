package cases

import (
	"dingofs-test/internal/control"
	"strings"
	"testing"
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
