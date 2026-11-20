package tests

import (
	"context"
	dingofstest "dingofs-test"
	"testing"
)

func TestPublicAPIRejectsMissingTarget(t *testing.T) {
	r, err := dingofstest.Run(context.Background(), dingofstest.Options{})
	if err == nil || r.Passed() || r.ExitCode() != 2 {
		t.Fatalf("report=%+v error=%v", r, err)
	}
}
func TestEmptyRunCannotPass(t *testing.T) {
	r := dingofstest.Report{}
	if r.Passed() || r.ExitCode() != 3 {
		t.Fatal("empty run accepted")
	}
}
