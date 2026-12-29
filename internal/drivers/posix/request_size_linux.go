package posix

import (
	"bytes"
	"fmt"
	"syscall"
)

const (
	RequestSizesSingle  = "io.request_sizes_single"
	RequestSizesTriple  = "io.request_sizes_triple"
	LargeRequestsSingle = "io.large_requests_single"
	LargeRequestsTriple = "io.large_requests_triple"
)

// Only the catalog can select a size. Keep the largest allocations out of
// the small-request cases and never accept sizes or paths over the wire.
func RequestSizes(id string) []int {
	switch id {
	case RequestSizesSingle, RequestSizesTriple:
		return []int{4 << 10, 128 << 10, 256 << 10, 4 << 20}
	case LargeRequestsSingle, LargeRequestsTriple:
		return []int{16 << 20, 64 << 20}
	default:
		return nil
	}
}

func SingleRequestSizes(id string) bool {
	return id == RequestSizesSingle || id == LargeRequestsSingle
}

type RequestTransfer struct {
	Offset, Requested, Returned int
}

func sizePlan(id string, actor int, q ClientIORequest) (clientIOPlan, error) {
	sizes := RequestSizes(id)
	if q.Round < 0 || q.Round >= len(sizes) || actor < 0 || actor > 2 || SingleRequestSizes(id) && actor != 0 {
		return clientIOPlan{}, fmt.Errorf("invalid request matrix actor or round")
	}
	block := sizes[q.Round]
	p := clientIOPlan{block: block, blocks: max(2, 4*mib/block), direct: true}
	owner := actor
	switch q.Stage {
	case "write":
		p.write, p.create, p.sync = true, true, true
	case "read":
		// Same actor reopens its own file after all writers have closed.
	case "check-client2", "check-client3":
		if actor != 0 || SingleRequestSizes(id) {
			return p, fmt.Errorf("invalid peer verification")
		}
		owner = clientActor(q.Stage[len("check-"):])
		p.adopt = true
	default:
		return p, fmt.Errorf("invalid request matrix phase")
	}
	p.name = fmt.Sprintf("request-%d-client%d", block, owner+1)
	// Distinct per-file content exposes even an equal-length file swap.
	p.requestSeed = uint64(block) * uint64(4+owner)
	return p, nil
}

// The last aligned 4 KiB are deliberately read with a request extending
// beyond EOF. Probe EOF separately. Neither read contributes to the digest.
func checkRequestTail(fd int, p clientIOPlan, seed uint64, buf []byte, v *ClientIOEvidence) error {
	end := p.block * p.blocks
	var want [4096]byte
	fillDeterministic(want[:], seed, int64(end-len(want)))
	for _, off := range []int{end - len(want), end} {
		size := p.block
		if off < end {
			size = max(size, 2*len(want))
		}
		clear(buf[:size])
		n, e := syscall.Pread(fd, buf[:size], int64(off))
		v.Transfers = append(v.Transfers, RequestTransfer{off, size, n})
		if e != nil {
			return fmt.Errorf("pread tail offset %d: %w", off, e)
		}
		if n != end-off || !bytes.Equal(buf[:n], want[:end-off]) {
			v.Mismatch = fmt.Sprintf("tail offset %d request %d returned %d want %d bytes of known content", off, size, n, end-off)
			return nil
		}
	}
	v.EOF = true
	return nil
}
