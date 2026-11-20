package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDeepPathFunctionality(t *testing.T) {
	dir := t.TempDir()
	writer := appendLocal{treeLocal{localMetadata{localClient{dir}}}}
	reader := treeLocal{localMetadata{localClient{dir}}}
	checks, err := check.New(check.Spec{Required: []string{"initial/depth", "initial/stat", "initial/content", "renamed/old-absent", "renamed/content", "renamed/appended", "removed/absent", "final/converged", "final/content"}})
	if err != nil {
		t.Fatal(err)
	}
	c := &CaseContext{Client: writer, Reader: reader, WriterMetadata: writer, ReaderMetadata: reader, WriterDirectory: writer, ReaderDirectory: reader, WriterAppend: writer, Checks: checks, ConsistencyWindow: time.Second, ConsistencyContract: "bounded-convergence"}
	if err := deepPathFunctionality(context.Background(), c, 3); err != nil {
		t.Fatal(err)
	}
	if result := checks.Finish(); result.Status != report.Pass {
		t.Fatalf("checks: %+v", result)
	}
	if _, err := os.Stat(filepath.Join(dir, "tree_renamed")); !os.IsNotExist(err) {
		t.Fatalf("old tree remains: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "final_tree", "d000", "d001", "d002", "leaf.txt")); err != nil {
		t.Fatal(err)
	}
}
