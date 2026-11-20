package executor

import (
	"context"
	"testing"
)

func TestAlreadyCancelledRequestIsNotSent(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := len(s.Events())
	if _, err := s.WriteFile(ctx, "must-not-exist", []byte("x")); err == nil {
		t.Fatal("cancellation ignored")
	}
	if len(s.Events()) != before {
		t.Fatal("cancelled operation was dispatched")
	}
}
