package check

import (
	"strings"
	"testing"
)

func TestContentIdentifiesFirstIncorrectByte(t *testing.T) {
	l, err := New(Spec{Required: []string{"content/v2"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Content("content/v2", []byte{0, 2, 3}, []byte{0, 5, 8}); err == nil {
		t.Fatal("accepted mismatched content")
	}
	r := l.Finish()
	if got := r.Checks[0]; !strings.Contains(got.Expected, "0x02") || !strings.Contains(got.Actual, "0x05") {
		t.Fatalf("structured mismatch values: %+v", got)
	}
	if got := r.Checks[0].Detail; !strings.Contains(got, "offset=1 expected_byte=0x02 actual_byte=0x05") || r.VerifiedBytes != 0 {
		t.Fatalf("mismatch detail=%q verified bytes=%d", got, r.VerifiedBytes)
	}
}

func TestContentIdentifiesFirstMissingOrExtraByte(t *testing.T) {
	for _, tc := range []struct{ want, got, detail string }{
		{"abc", "ab", "offset=2 expected_byte=0x63 actual_byte=EOF"},
		{"", "x", "offset=0 expected_byte=EOF actual_byte=0x78"},
	} {
		l, err := New(Spec{Required: []string{"content"}})
		if err != nil {
			t.Fatal(err)
		}
		if l.Content("content", []byte(tc.want), []byte(tc.got)) == nil {
			t.Fatal("accepted length mismatch")
		}
		r := l.Finish()
		if !strings.Contains(r.Checks[0].Detail, tc.detail) || r.VerifiedBytes != 0 {
			t.Fatal(r.Checks)
		}
	}
}
