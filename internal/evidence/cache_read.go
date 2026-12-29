package evidence

import (
	"fmt"
	"strconv"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

// Bind each direct-read claim to that step's own samples. The client may be
// reused across reads, so checking its epoch alone cannot prevent replay.
func verifyCacheRead(tc cases.Case, c report.CaseResult, step steptrace.Record) error {
	if step.ParentID != "" {
		return nil
	}
	if tc.ID == "cache.writeback_suffix" || tc.ID == "cache.writeback_hot_mutation" {
		if err := verifyLocalProbe(tc, c, step); err != nil {
			return err
		}
	}
	var lastRead time.Time
	for _, key := range step.Checks {
		var local *cachepath.LocalEvidence
		var remote *cachepath.Evidence
		var lengthKey string
		switch key {
		case "cold-cache-path":
			if tc.ID != cases.ChunkRemoteFirst || c.ID != tc.ID {
				return fmt.Errorf("unexpected cold read claim at %s", step.ID)
			}
			return verifyColdDigest(c, step)
		case "read-no-cache-path":
			remote, lengthKey = c.CachePath, "read-length"
		case "cache-path":
			remote, lengthKey = c.CachePath, "cache-read-length"
			if c.ID == "cache.remote_read" {
				lengthKey = "read-length"
			}
		case "cache-path/v1":
			remote, lengthKey = c.CachePathBaseline, "cache-read-length/v1"
		case "first-cache-path":
			lengthKey = "first-length"
			switch c.ID {
			case "cache.local_disk_read", "cache.local_disk_writeback_read",
				"cache.local_stage_remote_fill_false_writeback_read", "cache.local_stage_remote_fill_true_writeback_read":
				local = c.LocalCachePathBaseline
			default:
				remote = c.CachePathBaseline
			}
		case "second-local-cache-path":
			local, lengthKey = c.LocalCachePath, "second-local-length"
		case "second-cache-path":
			lengthKey = "second-length"
			if c.ID == "cache.local_disk_read" || c.ID == "cache.local_disk_writeback_read" {
				local = c.LocalCachePath
			} else {
				remote = c.CachePath
			}
		default:
			if jointReadKey(step, key) {
				var err error
				lastRead, err = verifyJointRead(tc.ID, c.JointPhases, step, key, lastRead)
				if err != nil {
					return err
				}
			}
			continue
		}
		size := 0
		for _, result := range step.Results {
			if result.Key == lengthKey && result.Passed && result.Expected == result.Actual {
				size, _ = strconv.Atoi(result.Expected)
			}
		}
		within := func(qb, qa, before, after time.Time) bool {
			return !qb.Before(step.StartedAt) && qa.After(qb) && !before.Before(qa) &&
				after.After(before) && !after.After(step.At)
		}
		valid := false
		m := measuredRead{path: tc.Definition.Parameters["filename"], actor: "client1", size: uint64(size)}
		if tc.Execution.Clients.Mode == cases.WriterReader {
			m.actor = "client2"
		}
		if tc.ID == "meta.remote_cache_rename_overwrite_atomicity" {
			m.path = tc.Definition.Parameters["target"]
		}
		if e := remote; e != nil {
			got := cachepath.Evaluate(e.QuietBefore, e.QuietAfter, e.Before, e.After, size)
			if key == "read-no-cache-path" {
				got = cachepath.EvaluateNoCacheRead(e.QuietBefore, e.QuietAfter, e.Before, e.After)
				m.allowOrigin = true
			}
			m.epoch, m.start, m.end, m.before, m.after = e.Before.Epoch, e.Before.CapturedAt, e.After.CapturedAt, e.Before.Meter, e.After.Meter
			valid = got.Status == cachepath.Pass && got == *e && e.QuietBefore.Meter == e.QuietAfter.Meter && e.QuietAfter.Meter == e.Before.Meter &&
				within(e.QuietBefore.CapturedAt, e.QuietAfter.CapturedAt, e.Before.CapturedAt, e.After.CapturedAt)
		}
		if e := local; e != nil {
			fill := key == "first-cache-path" && c.ID == "cache.local_disk_read"
			m.allowOrigin = fill
			got := cachepath.EvaluateLocal(e.QuietBefore, e.QuietAfter, e.Before, e.After, fill, size)
			m.epoch, m.start, m.end, m.before, m.after = e.Before.Epoch, e.Before.CapturedAt, e.After.CapturedAt, e.Before.Meter, e.After.Meter
			valid = got.Status == cachepath.Pass && got == *e && e.QuietBefore.Meter == e.QuietAfter.Meter && e.QuietAfter.Meter == e.Before.Meter &&
				within(e.QuietBefore.CapturedAt, e.QuietAfter.CapturedAt, e.Before.CapturedAt, e.After.CapturedAt)
		}
		if !valid || size <= 0 {
			return fmt.Errorf("missing, stale or inconsistent cache samples for %s/%s", step.ID, key)
		}
		if err := m.verify(step); err != nil {
			return err
		}
	}
	return nil
}

// The cold reader streams the first open inside a single helper call. A
// preliminary stat or a second direct open would change the observation.
func verifyColdDigest(c report.CaseResult, step steptrace.Record) error {
	const size = cases.ChunkRemoteSize
	e := c.CachePath
	if e == nil || e.Status != cachepath.Pass || e.QuietBefore.CapturedAt.Before(step.StartedAt) || !e.QuietAfter.CapturedAt.After(e.QuietBefore.CapturedAt) || e.Before != e.QuietAfter || !e.After.CapturedAt.After(e.Before.CapturedAt) || e.After.CapturedAt.After(step.At) || cachepath.Evaluate(e.QuietBefore, e.QuietAfter, e.Before, e.After, int(size)) != *e {
		return fmt.Errorf("missing or inconsistent cold cache samples for %s", step.ID)
	}
	if why := e.FirstOpenMeterError(uint64(size)); why != "" {
		return fmt.Errorf("%s: %s", step.ID, why)
	}
	for _, previous := range c.StepExecutions {
		if previous.Index >= step.Index {
			continue
		}
		for _, event := range previous.HelperEvents {
			if event.Actor == "client3" && event.Path == "payload" {
				return fmt.Errorf("cold reader already accessed payload at %s", previous.ID)
			}
		}
	}
	seen := false
	for _, event := range step.HelperEvents {
		if event.Actor != "client3" {
			continue
		}
		if event.Started.Before(e.Before.CapturedAt) {
			if event.Path == "payload" {
				return fmt.Errorf("premature cold access at %s", step.ID)
			}
			continue
		}
		if event.Started.After(e.After.CapturedAt) || event.Op == "cache_stats" {
			continue
		}
		if seen || event.Op != "digest_first_open" || event.Seq == 0 || event.Path != "payload" || event.ReadEpoch != e.Before.Epoch || event.Unknown || !event.ResponseKnown || event.Error != "" || event.Errno != 0 || event.Duration < 0 || event.Started.Add(event.Duration).After(e.After.CapturedAt) || event.Bytes != size || len(event.Calls) != 1 {
			return fmt.Errorf("unattributable cold first open at %s", step.ID)
		}
		call := event.Calls[0]
		if call.API != "Root.DigestFirstOpen" || call.Errno != 0 || call.Error != "" || call.Returned == nil || *call.Returned != size {
			return fmt.Errorf("missing cold digest result at %s", step.ID)
		}
		seen = true
	}
	if !seen {
		return fmt.Errorf("missing cold first open at %s", step.ID)
	}
	return nil
}

// Bind every probe's write and both reads to the selected file, mode and
// counters. A different suffix's successful measurements cannot be reused.
func verifyLocalProbe(tc cases.Case, c report.CaseResult, step steptrace.Record) error {
	if len(c.JointPhases) != 3*len(tc.Definition.Steps) {
		return fmt.Errorf("missing or duplicate local probe phases")
	}
	mode := cachepath.JointLocalWriteback
	if tc.ID == "cache.writeback_suffix" && step.ID == "dat" {
		mode = cachepath.JointLocalCTO
	}
	var prev time.Time
	i := 0
	for _, p := range c.JointPhases {
		if p.StepID != step.ID {
			continue
		}
		if i >= 3 {
			return fmt.Errorf("extra measurements for %s", step.ID)
		}
		key := step.ID + []string{"/placement", "/first/path", "/repeat/path"}[i]
		phase := cachepath.JointLocalRead
		if i == 0 {
			phase = cachepath.JointWrite
		} else if i == 1 && mode == cachepath.JointLocalCTO {
			phase = cachepath.JointOriginRead
		}
		base := c.JointPhases[0].Before.Read
		sameClient := p.Before.Read.Epoch == base.Epoch && p.Before.Read.Version == base.Version
		inStep := !p.Before.Read.CapturedAt.Before(step.StartedAt) && !p.Before.Read.CapturedAt.Before(prev) &&
			!p.After.Read.CapturedAt.After(step.At) && p.After.Read.CapturedAt.After(p.Before.Read.CapturedAt)
		if p.Path != tc.Definition.Parameters["filename"]+"."+step.ID || p.Mode != mode || p.Phase != phase ||
			p.CheckID != key || p.Status != cachepath.Pass || !sameClient || !inStep {
			return fmt.Errorf("wrong local probe measurement at %s", key)
		}
		actual := cachepath.EvaluateJointPhase(mode, phase, p.Before, p.After)
		actual.PayloadBytes = p.PayloadBytes
		cachepath.CheckLocalTransfer(&actual)
		if actual.Status != cachepath.Pass || actual.ReadDelta != p.ReadDelta || actual.WriteDelta != p.WriteDelta || actual.ObjectDelta != p.ObjectDelta || p.PayloadBytes != c.JointPhases[0].PayloadBytes {
			return fmt.Errorf("local probe counter mismatch at %s", key)
		}
		prev = p.After.Read.CapturedAt
		i++
	}
	if i != 3 {
		return fmt.Errorf("incomplete measurements for %s", step.ID)
	}
	return nil
}
