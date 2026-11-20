package cachepath

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

const (
	objectGetKey = "dingofs_block_read_block_bps_total_count"
	objectPutKey = "dingofs_block_write_block_bps_total_count"
)

type ObjectSnapshot struct {
	Version  string `json:"version"`
	GetBytes uint64 `json:"get_bytes"`
	PutBytes uint64 `json:"put_bytes"`
}

type ObjectEvidence struct {
	Status      Status          `json:"status"`
	Reason      string          `json:"reason"`
	QuietBefore *ObjectSnapshot `json:"quiet_before,omitempty"`
	QuietAfter  *ObjectSnapshot `json:"quiet_after,omitempty"`
	Before      ObjectSnapshot  `json:"before"`
	After       ObjectSnapshot  `json:"after"`
	GetBytes    uint64          `json:"get_bytes"`
	PutBytes    uint64          `json:"put_bytes"`
}

// ParseObjectCounters reads the same cumulative client counters that dingo fs
// stats labels object get/put. Missing metrics never imply zero.
func ParseObjectCounters(raw []byte) (ObjectSnapshot, error) {
	if len(raw) > 1<<20 {
		return ObjectSnapshot{}, fmt.Errorf("object stats exceed 1 MiB")
	}
	wanted := map[string]bool{"dingo_version": true, objectGetKey: true, objectPutKey: true}
	values := map[string]string{}
	scan := bufio.NewScanner(bytes.NewReader(raw))
	scan.Buffer(make([]byte, 4096), 1<<20)
	for scan.Scan() {
		key, value, ok := strings.Cut(scan.Text(), ":")
		key = strings.TrimSpace(key)
		if !ok || !wanted[key] {
			continue
		}
		if _, exists := values[key]; exists {
			return ObjectSnapshot{}, fmt.Errorf("duplicate object metric %s", key)
		}
		values[key] = strings.TrimSpace(value)
	}
	if err := scan.Err(); err != nil {
		return ObjectSnapshot{}, err
	}
	version := strings.Trim(values["dingo_version"], `"`)
	if len(values) != len(wanted) || version == "" {
		return ObjectSnapshot{}, fmt.Errorf("required object metric or version missing")
	}
	get, err := strconv.ParseUint(values[objectGetKey], 10, 64)
	if err != nil {
		return ObjectSnapshot{}, fmt.Errorf("invalid %s: %w", objectGetKey, err)
	}
	put, err := strconv.ParseUint(values[objectPutKey], 10, 64)
	if err != nil {
		return ObjectSnapshot{}, fmt.Errorf("invalid %s: %w", objectPutKey, err)
	}
	return ObjectSnapshot{Version: version, GetBytes: get, PutBytes: put}, nil
}

// EvaluateObjectTransfer checks that the required operation produced bytes.
// These are client counters and cannot prove the request was uniquely caused
// by a particular file when other traffic shares the mount.
func EvaluateObjectTransfer(before, after ObjectSnapshot, needGet, needPut bool) ObjectEvidence {
	e := ObjectEvidence{Status: Inconclusive, Before: before, After: after}
	if before.Version == "" || before.Version != after.Version {
		e.Reason = "object metric identity changed"
		return e
	}
	if after.GetBytes < before.GetBytes || after.PutBytes < before.PutBytes {
		e.Reason = "object counter reset"
		return e
	}
	e.GetBytes, e.PutBytes = after.GetBytes-before.GetBytes, after.PutBytes-before.PutBytes
	if needGet && e.GetBytes == 0 || needPut && e.PutBytes == 0 {
		e.Status = Fail
		e.Reason = "required object transfer absent"
		return e
	}
	e.Status = Pass
	e.Reason = "required client object transfer observed"
	return e
}

// EvaluateObjectBypass checks that this client did not access object storage
// during a remote-cache operation. Remote cache service I/O is not measured.
func EvaluateObjectBypass(before, after ObjectSnapshot) ObjectEvidence {
	e := ObjectEvidence{Status: Inconclusive, Before: before, After: after}
	if before.Version == "" || before.Version != after.Version {
		e.Reason = "object metric identity changed"
		return e
	}
	if after.GetBytes < before.GetBytes || after.PutBytes < before.PutBytes {
		e.Reason = "object counter reset"
		return e
	}
	e.GetBytes, e.PutBytes = after.GetBytes-before.GetBytes, after.PutBytes-before.PutBytes
	if e.GetBytes != 0 || e.PutBytes != 0 {
		e.Status = Fail
		e.Reason = "client accessed object storage during remote-cache operation"
		return e
	}
	e.Status = Pass
	e.Reason = "no client object transfer observed during remote-cache operation"
	return e
}
