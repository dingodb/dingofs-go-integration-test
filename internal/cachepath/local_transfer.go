package cachepath

// CheckLocalTransfer tightens the generic path verdict for a single
// unfragmented local block. Never attribute an asynchronous upload's GET
// or an unrelated reader's bytes to a successful foreground read.
func CheckLocalTransfer(e *JointPhaseEvidence) {
	if e.Status == Inconclusive {
		return
	}
	n := e.PayloadBytes
	w, r, o := e.WriteDelta, e.ReadDelta, e.ObjectDelta
	if n == 0 || w.RemoteCacheBytes != 0 || w.RemotePutBytes != 0 || r.RemoteBytes != 0 {
		e.Status, e.Reason = Fail, "unexpected remote traffic or empty local payload"
		return
	}
	if e.Phase == JointWrite {
		if e.Mode == JointLocalCTO && (w.StageBytes != 0 || o.PutBytes != n) || e.Mode == JointLocalWriteback && w.StageBytes != n {
			e.Status, e.Reason = Fail, "write placement does not match payload"
		}
		return
	}
	a, b := e.Before.Read.Meter, e.After.Read.Meter
	if !a.Valid || !b.Valid || b.VFSBytes < a.VFSBytes || b.VFSBytes-a.VFSBytes != n || w.StageBytes != 0 {
		e.Status, e.Reason = Inconclusive, "read counters missing, reset or contaminated"
		return
	}
	if e.Phase == JointOriginRead {
		// The first demand read and the disk fill may fetch the same block
		// independently. Require one full fill and one VFS-sized read. Do
		// not infer how many FUSE requests comprise that read.
		if w.CacheBytes != n || o.GetBytes != n && o.GetBytes != 2*n || !a.HasGetCount || !b.HasGetCount || b.GetCount <= a.GetCount || o.GetBytes == 2*n && b.GetCount-a.GetCount < 2 {
			e.Status, e.Reason = Inconclusive, "cannot attribute origin traffic to demand and a single disk fill"
		}
		return
	}
	if e.Phase == JointLocalRead && r.LocalBytes != n {
		e.Status, e.Reason = Fail, "read path bytes do not match payload"
	}
}
