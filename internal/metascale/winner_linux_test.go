package metascale

import (
	"syscall"
	"testing"
)

func TestMetadataL6Winner(t *testing.T) {
	for _, pair := range [][2]error{{nil, nil}, {syscall.ENOENT, syscall.ENOENT}, {nil, syscall.EIO}, {syscall.EEXIST, nil}} {
		if _, err := l6Winner(l6Result{err: pair[0]}, l6Result{err: pair[1]}, syscall.ENOENT); err == nil {
			t.Fatalf("accepted %v", pair)
		}
	}
}
