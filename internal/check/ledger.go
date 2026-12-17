package check

import (
	"bytes"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

type Spec struct {
	Required []string
}
type Ledger struct {
	mu     sync.Mutex
	spec   Spec
	seen   map[string]bool
	result report.CaseResult
	frozen bool
}

func New(s Spec) (*Ledger, error) {
	if len(s.Required) == 0 {
		return nil, fmt.Errorf("invalid check contract")
	}
	seen := map[string]bool{}
	for _, k := range s.Required {
		if k == "" || seen[k] {
			return nil, fmt.Errorf("empty or duplicate check key %q", k)
		}
		seen[k] = true
	}
	s.Required = slices.Clone(s.Required)
	return &Ledger{spec: s, seen: map[string]bool{}, result: report.CaseResult{Required: slices.Clone(s.Required)}}, nil
}
func (l *Ledger) record(key string, ok bool, n int64, detail, expected, actual string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.frozen {
		return fmt.Errorf("check after Finish: %s", key)
	}
	if !slices.Contains(l.spec.Required, key) || l.seen[key] {
		err := fmt.Errorf("unknown or repeated check: %s", key)
		l.result.Errors = append(l.result.Errors, err.Error())
		return err
	}
	l.seen[key] = true
	l.result.Checks = append(l.result.Checks, report.CheckResult{Key: key, Passed: ok, Detail: detail, Expected: expected, Actual: actual})
	if ok {
		l.result.VerifiedBytes += n
		return nil
	}
	return fmt.Errorf("check %s failed: %s", key, detail)
}

// FirstMismatch returns the first differing byte offset, the end of the shorter
// slice if it is a prefix, or -1 when the byte sequences are identical.
func FirstMismatch(expected, actual []byte) int {
	if bytes.Equal(expected, actual) {
		return -1
	}
	shared := min(len(expected), len(actual))
	for i := range shared {
		if expected[i] != actual[i] {
			return i
		}
	}
	return shared
}

func (l *Ledger) Content(key string, expected, actual []byte) error {
	i := FirstMismatch(expected, actual)
	want, got := fmt.Sprint(len(expected)), fmt.Sprint(len(actual))
	detail := fmt.Sprintf("content expected=%s actual=%s", want, got)
	if i >= 0 {
		byteAt := func(data []byte) string {
			if i >= len(data) {
				return "EOF"
			}
			return fmt.Sprintf("0x%02x", data[i])
		}
		expectedByte, actualByte := byteAt(expected), byteAt(actual)
		detail += fmt.Sprintf(" offset=%d expected_byte=%s actual_byte=%s", i, expectedByte, actualByte)
		want = fmt.Sprintf("%d bytes, offset=%d byte=%s", len(expected), i, expectedByte)
		got = fmt.Sprintf("%d bytes, offset=%d byte=%s", len(actual), i, actualByte)
	}
	return l.record(key, i == -1, int64(len(expected)), detail, want, got)
}
func (l *Ledger) Digest(key, expectedSHA256, actualSHA256 string, expectedSize, actualSize int64) error {
	valid := func(s string) bool {
		if len(s) != 64 {
			return false
		}
		for _, c := range s {
			if !strings.ContainsRune("0123456789abcdef", c) {
				return false
			}
		}
		return true
	}
	ok := valid(expectedSHA256) && valid(actualSHA256) && expectedSize >= 0 && actualSize >= 0 && expectedSize == actualSize && expectedSHA256 == actualSHA256
	credit := int64(0)
	if ok {
		credit = actualSize
	}
	return l.record(key, ok, credit, fmt.Sprintf("expected sha256=%s size=%d actual sha256=%s size=%d", expectedSHA256, expectedSize, actualSHA256, actualSize), fmt.Sprintf("%s (%d bytes)", expectedSHA256, expectedSize), fmt.Sprintf("%s (%d bytes)", actualSHA256, actualSize))
}
func (l *Ledger) Length(key string, expected, actual int64) error {
	return l.record(key, expected == actual, 0, fmt.Sprintf("expected=%d actual=%d", expected, actual), fmt.Sprint(expected), fmt.Sprint(actual))
}
func (l *Ledger) Errno(key string, expected, actual int) error {
	return l.record(key, expected == actual, 0, fmt.Sprintf("expected errno=%d actual=%d", expected, actual), fmt.Sprint(expected), fmt.Sprint(actual))
}
func (l *Ledger) Bool(key string, expected, actual bool) error {
	return l.record(key, expected == actual, 0, fmt.Sprintf("expected=%t actual=%t", expected, actual), fmt.Sprint(expected), fmt.Sprint(actual))
}
func (l *Ledger) Duration(key string, max, actual time.Duration) error {
	return l.record(key, max > 0 && actual >= 0 && actual <= max, 0, fmt.Sprintf("max=%s actual=%s", max, actual), max.String(), actual.String())
}

// StepChecks snapshots completed checks without closing the ledger.
func (l *Ledger) StepChecks() []steptrace.Check {
	l.mu.Lock()
	defer l.mu.Unlock()
	checks := make([]steptrace.Check, 0, len(l.result.Checks))
	for _, c := range l.result.Checks {
		checks = append(checks, steptrace.Check{Key: c.Key, Passed: c.Passed, Detail: c.Detail, Expected: c.Expected, Actual: c.Actual})
	}
	return checks
}
func (l *Ledger) Finish() report.CaseResult {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.frozen {
		l.frozen = true
		l.result.Status = report.Pass
		if len(l.seen) < len(l.spec.Required) {
			l.result.Status = report.Inconclusive
		}
		for _, c := range l.result.Checks {
			if !c.Passed {
				l.result.Status = report.Fail
			}
		}
		if len(l.result.Errors) > 0 {
			l.result.Status = report.Error
		}
	}
	r := l.result
	r.Required = slices.Clone(r.Required)
	r.Checks = slices.Clone(r.Checks)
	r.Errors = slices.Clone(r.Errors)
	return r
}
