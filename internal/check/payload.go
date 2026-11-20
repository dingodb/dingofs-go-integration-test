package check

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

// Payload can be regenerated without consulting the target filesystem.
func Payload(seed uint64, object string, generation, offset uint64, size int) ([]byte, error) {
	if size < 0 || uint64(size) > math.MaxUint64-offset {
		return nil, fmt.Errorf("invalid payload range")
	}
	prefix := make([]byte, 24+len(object)+8)
	binary.BigEndian.PutUint64(prefix, seed)
	binary.BigEndian.PutUint64(prefix[8:], uint64(len(object)))
	copy(prefix[16:], object)
	binary.BigEndian.PutUint64(prefix[16+len(object):], generation)
	out := make([]byte, size)
	for n := 0; n < size; {
		pos := offset + uint64(n)
		binary.BigEndian.PutUint64(prefix[24+len(object):], pos/sha256.Size)
		block := sha256.Sum256(prefix)
		n += copy(out[n:], block[pos%sha256.Size:])
	}
	return out, nil
}
