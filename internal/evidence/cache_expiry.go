package evidence

import (
	"fmt"
	"slices"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/report"
)

// Compare timestamps only within the member. Its clock may differ from FUSE's.
func verifyCacheFill(c report.CaseResult) error {
	if c.Status != report.Pass {
		return nil
	}
	expire := c.ID == "cache.joint_remote_expire_refill"
	if expire || c.ID == "cache.local_expire_refill" {
		if c.CacheClear == nil || !c.CacheClear.Expired() {
			return fmt.Errorf("%s: missing expiry or flag restoration", c.ID)
		}
	}
	if !expire && c.ID != "cache.joint_remote_fill_write_read" {
		return nil
	}
	phases := []string{"warm", "warm"}
	if expire {
		phases = []string{"warm", "refetch", "warm"}
	}
	u, n := c.CacheUsage, c.NodeReads
	if len(u) < 3 || len(n) != len(phases) || len(c.JointPhases) != len(n)+1 || c.CacheSession == nil || len(c.CacheSession.Resources) != 1 {
		return fmt.Errorf("%s: missing member or fill evidence", c.ID)
	}
	owner := c.CacheSession.Resources[0]
	if owner.Role != "member1" || owner.MemberID != u[0].MemberID || c.CacheSession.SessionID != u[0].SessionID || c.CacheSession.GroupName != u[0].GroupName ||
		!u[1].QuietSince(u[0]) || expire && (!u[1].Empty() || c.CacheClear.Port != owner.Node.ListenPort) {
		return fmt.Errorf("%s: wrong member or unstable usage baseline", c.ID)
	}
	const size = 16 << 20
	w := c.JointPhases[0]
	evaluated := cachepath.EvaluateJointPhase(cachepath.JointFillCTO, cachepath.JointWrite, w.Before, w.After)
	if w.Mode != cachepath.JointFillCTO || w.Phase != cachepath.JointWrite || w.PayloadBytes != size ||
		w.Status != cachepath.Pass || evaluated.Status != cachepath.Pass || evaluated.WriteDelta != w.WriteDelta || evaluated.ObjectDelta != w.ObjectDelta {
		return fmt.Errorf("%s: invalid fill write", c.ID)
	}
	for i, r := range n {
		p := c.JointPhases[i+1]
		phase := cachepath.JointHitRead
		if phases[i] == "refetch" {
			phase = cachepath.JointRead
		}
		e := cachegroup.EvaluateNodeRead(phases[i], r.Quiet, r.Before, r.After, size)
		if p.Mode != w.Mode || p.Phase != phase || p.PayloadBytes != size || p.Path != w.Path || p.Before.Read.Epoch != w.Before.Read.Epoch {
			return fmt.Errorf("%s: wrong client path at read %d", c.ID, i+1)
		}
		if r.Before.StartToken != u[0].StartToken || r.Before.MemberID != owner.MemberID || r.Before.SessionID != u[0].SessionID {
			return fmt.Errorf("%s: member changed at read %d", c.ID, i+1)
		}
		if e.Status != "PASS" || r.Status != e.Status || r.Phase != e.Phase || r.Delta != e.Delta ||
			!r.Before.CapturedAt.After(r.Quiet.CapturedAt) || !r.After.CapturedAt.After(r.Before.CapturedAt) {
			return fmt.Errorf("%s: invalid member read %d", c.ID, i+1)
		}
		if i > 0 {
			prev := n[i-1].After
			if !r.Quiet.CapturedAt.After(prev.CapturedAt) || r.Quiet.Version != prev.Version || r.Quiet.NodeReadCounters != prev.NodeReadCounters || !slices.Equal(prev.Disks, r.Quiet.Disks) {
				return fmt.Errorf("%s: unexpected activity before member read %d", c.ID, i+1)
			}
		}
	}
	// The last growth sample preceding the first read cannot include a read fill.
	end := 2
	for end < len(u) && u[end].CapturedAt.Before(n[0].Quiet.CapturedAt) {
		end++
	}
	if end == 2 || !expire && end != len(u) {
		return fmt.Errorf("%s: missing pre-read fill", c.ID)
	}
	if err := verifyGrowth(u[1:end]); err != nil {
		return err
	}
	if expire {
		if len(u) < end+2 || !u[end].Empty() || !u[end].Follows(u[end-1]) || !u[end].CapturedAt.After(n[0].After.CapturedAt) || !u[end].CapturedAt.Before(n[1].Quiet.CapturedAt) ||
			!u[end+1].CapturedAt.After(n[1].After.CapturedAt) || !u[len(u)-1].CapturedAt.Before(n[2].Quiet.CapturedAt) {
			return fmt.Errorf("missing empty member between hit and refetch")
		}
		return verifyGrowth(u[end:])
	}
	return nil
}

func verifyGrowth(samples []cachegroup.DiskUsageSnapshot) error {
	var growth uint64
	for i, sample := range samples[1:] {
		if !sample.CapturedAt.After(samples[i].CapturedAt) {
			return fmt.Errorf("member usage out of order")
		}
		n, err := sample.GrowthSince(samples[0])
		if err != nil {
			return err
		}
		growth = n
	}
	if growth <= cachegroup.RemoteFillThreshold {
		return fmt.Errorf("member fill grew only %d bytes", growth)
	}
	return nil
}
