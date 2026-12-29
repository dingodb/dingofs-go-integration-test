package cachepath

import "fmt"

type JointMode string

const (
	JointLocalCTO       JointMode = "local-read-cto"
	JointLocalWriteback JointMode = "local-read-writeback"
	JointLayeredCTO     JointMode = "layered-fill-cto"
	JointFillCTO        JointMode = "fill-cto"
	JointLazyCTO        JointMode = "lazy-cto"
	JointWriteback      JointMode = "remote-writeback"
)

type JointPhase string

const (
	JointLayeredRead      JointPhase = "layered-remote-read"
	JointLayeredPatchRead JointPhase = "layered-remote-patch-read"
	JointWrite            JointPhase = "write"
	JointLocalFillRead    JointPhase = "local-fill-read"
	JointLocalRefreshRead JointPhase = "local-refresh-read"
	JointOriginRead       JointPhase = "origin-read"
	JointPatchedRead      JointPhase = "patched-read"
	JointLocalRead        JointPhase = "local-read"
	JointRead             JointPhase = "read"
	JointHitRead          JointPhase = "hit-read"
)

func (p JointPhase) IsLayeredRemote() bool {
	return p == JointLayeredRead || p == JointLayeredPatchRead
}

type JointSnapshot struct {
	Read   Snapshot           `json:"read"`
	Write  LocalWriteSnapshot `json:"write"`
	Object ObjectSnapshot     `json:"object"`
}
type JointPhaseEvidence struct {
	CheckID      string             `json:"check_id,omitempty"`
	Path         string             `json:"path,omitempty"`
	PayloadBytes uint64             `json:"payload_bytes,omitempty"`
	StepID       string             `json:"step_id,omitempty"`
	Mode         JointMode          `json:"mode"`
	Phase        JointPhase         `json:"phase"`
	Status       Status             `json:"status"`
	Reason       string             `json:"reason"`
	Before       JointSnapshot      `json:"before"`
	After        JointSnapshot      `json:"after"`
	ReadDelta    Counters           `json:"read_delta"`
	WriteDelta   LocalWriteSnapshot `json:"write_delta"`
	ObjectDelta  ObjectSnapshot     `json:"object_delta"`
}

func ParseJointSnapshot(raw []byte, epoch string) (JointSnapshot, error) {
	var s JointSnapshot
	var err error
	if s.Read, err = Parse(raw, epoch); err != nil {
		return s, err
	}
	if s.Write, err = ParseLocalWrite(raw); err != nil {
		return s, err
	}
	s.Object, err = ParseObjectCounters(raw)
	return s, err
}

// EvaluateJointPhase mirrors the reference verify fields. A remote read does
// not imply a server disk hit. Layered reads also require client-visible hits.
func EvaluateJointPhase(mode JointMode, phase JointPhase, before, after JointSnapshot) JointPhaseEvidence {
	e := JointPhaseEvidence{Mode: mode, Phase: phase, Status: Inconclusive, Before: before, After: after}
	if mode != JointLocalCTO && mode != JointLocalWriteback && mode != JointLayeredCTO && mode != JointFillCTO && mode != JointLazyCTO && mode != JointWriteback {
		e.Reason = "unknown joint mode"
		return e
	}
	v := before.Read.Version
	if v == "" || before.Read.Epoch == "" || before.Read.Epoch != after.Read.Epoch || after.Read.Version != v || before.Write.Version != v || after.Write.Version != v || before.Object.Version != v || after.Object.Version != v {
		e.Reason = "missing or changed metric identity"
		return e
	}
	r, ok := delta(before.Read.Counters, after.Read.Counters)
	b, a := before.Write, after.Write
	ob, oa := before.Object, after.Object
	if !ok || a.StageBytes < b.StageBytes || a.CacheBytes < b.CacheBytes || a.RemoteCacheBytes < b.RemoteCacheBytes || a.RemotePutBytes < b.RemotePutBytes || oa.GetBytes < ob.GetBytes || oa.PutBytes < ob.PutBytes {
		e.Reason = "joint counter reset"
		return e
	}
	e.ReadDelta = r
	w := LocalWriteSnapshot{StageBytes: a.StageBytes - b.StageBytes, CacheBytes: a.CacheBytes - b.CacheBytes, RemoteCacheBytes: a.RemoteCacheBytes - b.RemoteCacheBytes, RemotePutBytes: a.RemotePutBytes - b.RemotePutBytes}
	o := ObjectSnapshot{GetBytes: oa.GetBytes - ob.GetBytes, PutBytes: oa.PutBytes - ob.PutBytes}
	e.WriteDelta, e.ObjectDelta = w, o
	valid := false
	switch phase {
	case JointWrite:
		valid = w.StageBytes == 0 && w.CacheBytes == 0
		switch mode {
		case JointLocalWriteback:
			valid = w.StageBytes > 0 && w.RemoteCacheBytes == 0 && w.RemotePutBytes == 0
		case JointLayeredCTO, JointFillCTO:
			valid = valid && o.PutBytes > 0 && w.RemoteCacheBytes > 0 && w.RemotePutBytes == 0
		case JointLazyCTO:
			valid = valid && o.PutBytes > 0 && w.RemoteCacheBytes == 0 && w.RemotePutBytes == 0
		case JointWriteback:
			valid = valid && w.RemotePutBytes > 0
		}
	case JointLocalFillRead, JointLocalRefreshRead:
		// A partial mutation can reuse cached extents while fetching new ones.
		x, y := before.Read.Meter, after.Read.Meter
		if !x.Valid || !y.Valid || y.VFSBytes < x.VFSBytes || x.ObjectBytes != ob.GetBytes || y.ObjectBytes != oa.GetBytes {
			e.Reason = "missing or inconsistent local read meters"
			return e
		}
		size := y.VFSBytes - x.VFSBytes
		valid = mode == JointLocalCTO && size > 0 && r.RemoteBytes == 0 && r.LocalBytes <= size && o.GetBytes >= size-r.LocalBytes
		if phase == JointLocalFillRead {
			valid = valid && o.GetBytes >= size && w.CacheBytes > 0
		}
	case JointOriginRead:
		valid = (mode == JointLocalCTO || mode == JointLocalWriteback) && o.GetBytes > 0 && r.LocalBytes == 0 && r.RemoteBytes == 0
	case JointPatchedRead:
		// The new 4 KiB extent is cacheable independently of the old suffix.
		valid = mode == JointLayeredCTO && r.LocalBytes >= 4096 && r.Misses == 0 && (r.RemoteBytes == 0 || r.Hits > 0) && o.GetBytes == 0
	case JointLocalRead:
		valid = (mode == JointLayeredCTO || mode == JointLocalCTO || mode == JointLocalWriteback) && r.LocalBytes > 0 && r.RemoteBytes == 0 && o.GetBytes == 0
	case JointLayeredRead, JointLayeredPatchRead:
		// The demand read must be a full remote hit on its own. The VFS
		// prefetcher can independently fetch one block into local disk.
		fill := r.RemoteBytes
		if phase == JointLayeredPatchRead {
			// The peer replaced only the first extent. Prefetch selects one block.
			fill = 4096
		}
		valid = mode == JointLayeredCTO && r.RemoteBytes >= fill && fill > 0 && r.LocalBytes == 0 && r.Hits > 0 && r.Misses == 0 &&
			w.StageBytes == 0 && w.RemoteCacheBytes == 0 && w.RemotePutBytes == 0 && o.PutBytes == 0 &&
			(w.CacheBytes == 0 || w.CacheBytes == fill)
		x, y := before.Read.Meter, after.Read.Meter
		if !x.Valid || !y.Valid || !x.HasGetCount || !y.HasGetCount || y.GetCount < x.GetCount ||
			x.ObjectBytes != ob.GetBytes || y.ObjectBytes != oa.GetBytes || y.VFSBytes < x.VFSBytes {
			e.Reason = "missing, reset or inconsistent layered read meters"
			return e
		}
		requests := y.GetCount - x.GetCount
		valid = valid && y.VFSBytes-x.VFSBytes == r.RemoteBytes &&
			((requests == 0 && o.GetBytes == 0) ||
				(requests == 1 && o.GetBytes == fill && w.CacheBytes == fill))
	case JointRead, JointHitRead:
		valid = r.RemoteBytes > 0 && r.LocalBytes == 0 && o.GetBytes == 0
		if phase == JointHitRead {
			valid = valid && r.Hits > 0 && r.Misses == 0
		}
	default:
		e.Reason = "unknown joint phase"
		return e
	}
	e.Status = Fail
	if valid {
		e.Status = Pass
	}
	e.Reason = fmt.Sprintf("reference verify %s/%s: %s", mode, phase, e.Status)
	return e
}
