package evidence

import (
	"fmt"
	"slices"
	"strings"
	"syscall"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/steptrace"
)

// A read may span several helper frames. Check the one stream between the
// controller's two samples, including the EOF acknowledgement. Never equate
// the number of helper frames with the number of FUSE or block requests.
type measuredRead struct {
	path, actor, epoch string
	start, end         time.Time
	before, after      cachepath.ReadMeter
	size               uint64
	allowOrigin        bool
}

func (m measuredRead) verify(step steptrace.Record) error {
	if m.size == 0 || m.epoch == "" || m.path == "" || m.start.Before(step.StartedAt) || !m.end.After(m.start) || m.end.After(step.At) {
		return fmt.Errorf("invalid read interval or identity at %s", step.ID)
	}
	if !m.before.Valid || !m.after.Valid {
		return fmt.Errorf("missing or invalid VFS or object read counters at %s", step.ID)
	}
	if m.after.VFSBytes < m.before.VFSBytes || m.after.VFSBytes-m.before.VFSBytes != m.size {
		return fmt.Errorf("VFS read mismatch at %s: before=%d after=%d expected=%d", step.ID, m.before.VFSBytes, m.after.VFSBytes, m.size)
	}
	if m.after.ObjectBytes < m.before.ObjectBytes || (!m.allowOrigin && m.after.ObjectBytes != m.before.ObjectBytes) {
		return fmt.Errorf("unexpected client object reads at %s: before=%d after=%d", step.ID, m.before.ObjectBytes, m.after.ObjectBytes)
	}
	var total, seq uint64
	fd := -1
	last := m.start
	var done bool
	for _, e := range step.HelperEvents {
		if e.Op != "read_direct" || e.Started.Before(m.start) || e.Started.After(m.end) {
			continue
		}
		if m.actor == "" {
			m.actor = e.Actor
		}
		if done || e.Actor == "" || e.Actor != m.actor || e.Path != m.path || e.ReadEpoch != m.epoch ||
			e.Unknown || !e.ResponseKnown || e.Errno != 0 || e.Error != "" || e.Started.Before(last) || e.Duration < 0 || e.Started.Add(e.Duration).After(m.end) ||
			e.Seq == 0 || (seq != 0 && e.Seq != seq+1) || e.Offset != int64(total) ||
			e.Bytes < 0 || e.Bytes != int64(e.OutputBytes) || uint64(e.Bytes) > m.size-total || e.ReadFinal != (e.Bytes == 0) {
			return fmt.Errorf("unattributable direct read at %s actor=%s seq=%d", step.ID, e.Actor, e.Seq)
		}
		if seq == 0 && len(e.Calls) > 0 {
			fd = e.Calls[0].FD
		}
		if !validReadCalls(e, fd, seq == 0) {
			return fmt.Errorf("invalid direct I/O evidence at %s actor=%s seq=%d", step.ID, e.Actor, e.Seq)
		}
		last = e.Started.Add(e.Duration)
		total += uint64(e.Bytes)
		seq, done = e.Seq, e.ReadFinal
	}
	if !done || total != m.size {
		return fmt.Errorf("incomplete direct read at %s: observed=%d expected=%d", step.ID, total, m.size)
	}
	return nil
}

// A label alone is insufficient: a buffered open could satisfy the payload
// without issuing the corresponding filesystem request.
func validReadCalls(e steptrace.HelperEvent, fd int, first bool) bool {
	calls := e.Calls
	for _, c := range calls {
		if fd < 0 || c.FD != fd || c.Errno != 0 || c.Error != "" {
			return false
		}
	}
	if first {
		if len(calls) == 0 || calls[0].API != "Root.OpenFileDirect" || calls[0].Flags == nil || *calls[0].Flags&syscall.O_DIRECT == 0 {
			return false
		}
		calls = calls[1:]
	}
	if len(calls) == 0 || calls[0].API != "File.Read" || calls[0].Returned == nil || *calls[0].Returned != e.Bytes || calls[0].EOF != e.ReadFinal {
		return false
	}
	if e.ReadFinal {
		return len(calls) == 2 && calls[1].API == "File.Close"
	}
	return len(calls) == 1
}

// Joint workflows pair a content check with a path check. Tree replacement
// also measures two reads in a single step, with separate named checks.
func jointReadKey(step steptrace.Record, key string) bool {
	if key == "warm/first" || key == "warm/repeat" {
		return true
	}
	for _, sep := range []string{"-", "/"} {
		if base, ok := strings.CutSuffix(key, sep+"path"); ok && slices.Contains(step.Checks, base+sep+"content") {
			return true
		}
	}
	return false
}

// Bind the exception to the catalog check. A report cannot opt a warm
// read, a non-layered workflow or the metadata swap case into prefetch.
func layeredPhase(id, key string) cachepath.JointPhase {
	switch id {
	case "cache.layered_read":
		if key == "cold-path" || key == "evicted-path" || key == "updated-path" {
			return cachepath.JointLayeredRead
		}
	case "cache.refresh_layered_recreate", "cache.refresh_layered_replace", "cache.refresh_layered_cycles":
		if strings.HasSuffix(key, "/first/path") {
			return cachepath.JointLayeredRead
		}
	case "cache.layered_path_isolation":
		if key == "left-first/path" || key == "right-first/path" || key == "left-updated/path" {
			return cachepath.JointLayeredRead
		}
	case "cache.layered_peer_handoff":
		switch key {
		case "a-after/path":
			return cachepath.JointLayeredPatchRead
		case "a-after-warm/path":
			return cachepath.JointPatchedRead
		case "b-before/path", "b-final/path":
			return cachepath.JointLayeredRead
		}
	default:
		return ""
	}
	return cachepath.JointLocalRead
}

func verifyJointRead(id string, phases []cachepath.JointPhaseEvidence, step steptrace.Record, key string, previous time.Time) (time.Time, error) {
	var selected *cachepath.JointPhaseEvidence
	for i := range phases {
		p := &phases[i]
		if p.StepID != step.ID || p.CheckID != key {
			continue
		}
		if selected != nil {
			return previous, fmt.Errorf("duplicate joint read %s/%s", step.ID, key)
		}
		selected = p
	}
	if selected == nil || selected.Phase == cachepath.JointWrite || selected.Status != cachepath.Pass {
		return previous, fmt.Errorf("missing joint read %s/%s", step.ID, key)
	}
	p := selected
	want := layeredPhase(id, key)
	if (want != "" && (p.Mode != cachepath.JointLayeredCTO || p.Phase != want)) || (want == "" && p.Phase.IsLayeredRemote()) {
		return previous, fmt.Errorf("unexpected layered phase for %s/%s", id, key)
	}
	a, b := p.Before.Read, p.After.Read
	got := cachepath.EvaluateJointPhase(p.Mode, p.Phase, p.Before, p.After)
	if got.Status != cachepath.Pass || got.ReadDelta != p.ReadDelta || got.ObjectDelta != p.ObjectDelta || got.WriteDelta != p.WriteDelta ||
		a.CapturedAt.Before(previous) || a.Meter.ObjectBytes != p.Before.Object.GetBytes || b.Meter.ObjectBytes != p.After.Object.GetBytes {
		return previous, fmt.Errorf("inconsistent joint read %s/%s", step.ID, key)
	}
	if want != "" && (!a.Meter.HasGetCount || !b.Meter.HasGetCount || (got.ObjectDelta.GetBytes == 0 && a.Meter.GetCount != b.Meter.GetCount)) {
		return previous, fmt.Errorf("missing or unexpected object GET count at %s/%s", step.ID, key)
	}
	localHot := cases.IsLocalHotCase(id)
	if localHot || id == "cache.local_expire_refill" {
		phase := cachepath.JointLocalRefreshRead
		if !localHot {
			phase = cachepath.JointLocalRead
		}
		switch key {
		case "cold-path", "refill-path":
			phase = cachepath.JointLocalFillRead
		case "warm-path":
			phase = cachepath.JointLocalRead
		}
		if p.Mode != cachepath.JointLocalCTO || p.Phase != phase || a.Epoch != phases[0].Before.Read.Epoch {
			return previous, fmt.Errorf("unexpected local cache phase or mount at %s/%s", id, key)
		}
	} else if p.Phase == cachepath.JointLocalFillRead || p.Phase == cachepath.JointLocalRefreshRead {
		return previous, fmt.Errorf("unexpected local cache read at %s/%s", id, key)
	}
	origin := p.Phase == cachepath.JointOriginRead || p.Phase == cachepath.JointLocalFillRead || p.Phase == cachepath.JointLocalRefreshRead
	if !origin && (got.ReadDelta.LocalBytes > p.PayloadBytes || got.ReadDelta.RemoteBytes != p.PayloadBytes-got.ReadDelta.LocalBytes) {
		return previous, fmt.Errorf("unexpected cache traffic for %s/%s", step.ID, key)
	}
	m := measuredRead{path: p.Path, actor: step.Actor, epoch: a.Epoch, start: a.CapturedAt, end: b.CapturedAt, before: a.Meter, after: b.Meter, size: p.PayloadBytes, allowOrigin: origin || want.IsLayeredRemote()}
	return b.CapturedAt, m.verify(step)
}
