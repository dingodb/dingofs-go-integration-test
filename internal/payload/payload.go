// Package payload generates deterministic file content for filesystem checks.
package payload

import (
	"crypto/sha256"
	"encoding/binary"
)

// Fill writes a range of the identified payload into dst. The caller must
// ensure the end of the range fits in uint64.
func Fill(dst []byte, seed uint64, object string, generation, offset uint64) {
	prefix := make([]byte, 32+len(object))
	binary.BigEndian.PutUint64(prefix, seed)
	binary.BigEndian.PutUint64(prefix[8:], uint64(len(object)))
	copy(prefix[16:], object)
	binary.BigEndian.PutUint64(prefix[16+len(object):], generation)
	for n := 0; n < len(dst); {
		pos := offset + uint64(n)
		binary.BigEndian.PutUint64(prefix[24+len(object):], pos/sha256.Size)
		block := sha256.Sum256(prefix)
		n += copy(dst[n:], block[pos%sha256.Size:])
	}
}

// WorkloadSeed separates identically named objects across tasks. Group and case
// are the unique replay key within a selection. Random session IDs, worker
// slots and dispatch order must not change the workload on --failed-from.
func WorkloadSeed(base uint64, group, id string) uint64 {
	var block [8]byte
	Fill(block[:], base, group, 0, 0)
	Fill(block[:], binary.BigEndian.Uint64(block[:]), id, 1, 0)
	return binary.BigEndian.Uint64(block[:])
}
