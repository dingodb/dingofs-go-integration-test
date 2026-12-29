package cachepath

import (
	"strconv"
	"strings"
)

// ReadMeter is independent of the cache path counters. VFS accounts successful
// user reads on this mount, excluding the internal .stats inode. Object reads
// expose client-side fallback even if another request supplied a cache hit.
type ReadMeter struct {
	HasGetCount bool   `json:"has_get_count,omitempty"`
	GetCount    uint64 `json:"get_count,omitempty"`
	Valid       bool   `json:"valid"`
	VFSBytes    uint64 `json:"vfs_bytes"`
	ObjectBytes uint64 `json:"object_bytes"`
}

// Keep the original snapshot for diagnostics on older clients. An unavailable
// meter cannot certify a successful read at acceptance.
func readMeter(raw []byte) ReadMeter {
	var m ReadMeter
	var vfs, object bool
	for line := range strings.SplitSeq(string(raw), "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		var dest *uint64
		var seen *bool
		switch strings.TrimSpace(k) {
		case "dingofs_vfs_read_bps_total_count":
			dest, seen = &m.VFSBytes, &vfs
		case "dingofs_block_read_block_qps_total_count":
			dest, seen = &m.GetCount, &m.HasGetCount
		case objectGetKey:
			dest, seen = &m.ObjectBytes, &object
		default:
			continue
		}
		n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
		if *seen || err != nil {
			return ReadMeter{}
		}
		*dest, *seen = n, true
	}
	m.Valid = vfs && object
	return m
}

// FirstOpenMeterError checks independent byte counts for the cold reader.
// A matching remote counter alone cannot exclude a local or origin read.
func (e Evidence) FirstOpenMeterError(size uint64) string {
	b, a := e.Before.Meter, e.After.Meter
	if !b.Valid || !a.Valid || e.QuietBefore.Meter != b || e.QuietAfter.Meter != b {
		return "missing or noisy VFS/object read meters"
	}
	if a.VFSBytes < b.VFSBytes || a.VFSBytes-b.VFSBytes != size || a.ObjectBytes != b.ObjectBytes {
		return "VFS or object read bytes do not match cold cache read"
	}
	return ""
}
