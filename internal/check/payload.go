package check

import (
	"dingofs-test/internal/payload"
	"fmt"
	"math"
)

// Payload can be regenerated without consulting the target filesystem.
func Payload(seed uint64, object string, generation, offset uint64, size int) ([]byte, error) {
	if size < 0 || uint64(size) > math.MaxUint64-offset {
		return nil, fmt.Errorf("invalid payload range")
	}
	out := make([]byte, size)
	payload.Fill(out, seed, object, generation, offset)
	return out, nil
}
