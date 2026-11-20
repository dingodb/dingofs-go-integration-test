package check

import (
	"bytes"
	"dingofs-test/internal/report"
	"math"
	"strings"
	"testing"
	"time"
)

func TestContractIsCopiedAndMissingCheckCannotPass(t *testing.T) {
	s := Spec{Required: []string{"content/v1", "content/v2"}}
	l, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	s.Required[1] = "content/v1"
	if err = l.Content("content/v1", []byte("v1"), []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if got := l.Finish(); got.Status != report.Inconclusive {
		t.Fatalf("got %s", got.Status)
	}
}
func TestLedgerVerdicts(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func(*Ledger)
		want report.Status
	}{
		{"corrupt", func(l *Ledger) { _ = l.Content("a", []byte{1}, []byte{0}) }, report.Fail},
		{"missing", func(l *Ledger) {}, report.Inconclusive},
		{"duplicate", func(l *Ledger) { _ = l.Bool("a", true, true); _ = l.Bool("a", true, true) }, report.Error},
		{"unknown", func(l *Ledger) { _ = l.Bool("b", true, true) }, report.Error},
		{"errno", func(l *Ledger) { _ = l.Errno("a", 2, 2) }, report.Pass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, _ := New(Spec{Required: []string{"a"}})
			tc.run(l)
			if got := l.Finish().Status; got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}
func TestLedgerContractAndFreeze(t *testing.T) {
	for _, s := range []Spec{{}, {Required: []string{""}}, {Required: []string{"a", "a"}}} {
		if _, err := New(s); err == nil {
			t.Errorf("accepted %+v", s)
		}
	}
	l, _ := New(Spec{Required: []string{"a"}})
	_ = l.Content("a", []byte{1}, []byte{1})
	a := l.Finish()
	if a.Status != report.Pass {
		t.Fatal(a)
	}
	a.Required[0] = "evil"
	a.Checks[0].Passed = false
	b := l.Finish()
	if b.Required[0] != "a" || !b.Checks[0].Passed {
		t.Fatal("mutable snapshot")
	}
	if l.Bool("a", true, true) == nil {
		t.Fatal("write after finish")
	}
}
func TestDurationCheckReportsConvergenceWindow(t *testing.T) {
	for _, tc := range []struct {
		name   string
		actual time.Duration
		want   report.Status
	}{
		{"within", 9 * time.Second, report.Pass},
		{"late", 11 * time.Second, report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, err := New(Spec{Required: []string{"converged"}})
			if err != nil {
				t.Fatal(err)
			}
			_ = l.Duration("converged", 10*time.Second, tc.actual)
			r := l.Finish()
			if r.Status != tc.want || len(r.Checks) != 1 || !strings.Contains(r.Checks[0].Detail, tc.actual.String()) || !strings.Contains(r.Checks[0].Detail, "10s") {
				t.Fatalf("duration result=%+v", r)
			}
		})
	}
}

func TestDigestCreditsOnlyMatchingCompleteFile(t *testing.T) {
	hash := strings.Repeat("a", 64)
	for _, tc := range []struct {
		name                     string
		actualHash               string
		expectedSize, actualSize int64
		want                     report.Status
		credit                   int64
	}{
		{"match", hash, 4096, 4096, report.Pass, 4096},
		{"hash", strings.Repeat("b", 64), 4096, 4096, report.Fail, 0},
		{"size", hash, 4096, 4095, report.Fail, 0},
		{"malformed", "bad", 4096, 4096, report.Fail, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, _ := New(Spec{Required: []string{"digest"}})
			_ = l.Digest("digest", hash, tc.actualHash, tc.expectedSize, tc.actualSize)
			r := l.Finish()
			if r.Status != tc.want || r.VerifiedBytes != tc.credit {
				t.Fatalf("result=%+v", r)
			}
		})
	}
}
func TestPayload(t *testing.T) {
	a, err := Payload(1, "object", 1, 0, 140)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Payload(1, "object", 1, 31, 70)
	if !bytes.Equal(a[31:101], b) {
		t.Fatal("offset mismatch")
	}
	c, _ := Payload(1, "object", 2, 0, 140)
	if bytes.Equal(a, c) {
		t.Fatal("generation ignored")
	}
	c, _ = Payload(1, "other", 1, 0, 140)
	if bytes.Equal(a, c) {
		t.Fatal("object ignored")
	}
	if _, err = Payload(1, "o", 1, 0, -1); err == nil {
		t.Fatal("negative size")
	}
	if _, err = Payload(1, "o", 1, math.MaxUint64, 2); err == nil {
		t.Fatal("overflow")
	}
	if b, err = Payload(1, "o", 1, 0, 0); err != nil || len(b) != 0 {
		t.Fatal("zero size")
	}
}
