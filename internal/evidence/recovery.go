package evidence

import (
	"errors"
	"slices"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
)

// A successful read alone cannot establish that the intended fault or replay
// occurred. Cross-check the recorded boundary against the original writer.
func recovery(c report.CaseResult) error {
	if c.ID == cases.RandomOverwriteRemount || c.ID == cases.RandomOverwriteDrained {
		return randomRemountEvidence(c)
	}
	m := c.Remount
	if cases.CrashBoundary(c.ID) != "" {
		if m == nil || m.Crash == nil {
			return errors.New("missing client crash evidence")
		}
		f := m.Crash
		if f.Signal != "SIGKILL" || f.Target != m.BeforeWriter || f.Target.PID <= 0 || f.Target.StartToken == "" || f.StartedAt.IsZero() || f.ExitedAt == nil || f.ExitedAt.Before(f.StartedAt) || !f.HelpersExited || f.CacheAfter == nil || f.CacheBefore != *f.CacheAfter || m.AfterWriter.PID <= 0 || m.BeforeWriter == m.AfterWriter {
			return errors.New("unverified crash, writer replacement or cache identity")
		}
	}
	if c.ID != "data.writeback_restart_recovery" {
		return nil
	}
	if m == nil || m.StageBefore == nil || *m.StageBefore == 0 || m.StageAfter == nil || *m.StageAfter != 0 || m.CacheBefore == "" || m.CacheBefore != m.CacheAfter {
		return errors.New("missing writeback backlog, cache reuse or drain evidence")
	}
	var base, pending, handoff []string
	phase := 0
	for _, s := range c.StageFiles {
		if s.Error != "" || s.CacheDir != m.CacheBefore {
			return errors.New("unverified stage observation")
		}
		writer := m.BeforeWriter
		if s.Phase == "replacement-writer" {
			writer = m.AfterWriter
		}
		if s.PID != writer.PID || s.StartToken != writer.StartToken || s.HostID != writer.HostID {
			return errors.New("stage observation belongs to a different writer")
		}
		switch {
		case phase == 0 && s.Phase == "before-rewrite":
			base = s.Pending
			phase++
		case phase == 1 && s.Phase == "before-restart":
			for _, k := range s.Pending {
				if !slices.Contains(base, k) {
					pending = append(pending, k)
				}
			}
			if uint64(len(pending)) != *m.StageBefore {
				return errors.New("stage backlog differs from the tracked blocks")
			}
			phase++
		case phase == 2 && s.Phase == "old-writer-stopped":
			for _, k := range pending {
				if slices.Contains(s.Pending, k) {
					handoff = append(handoff, k)
				}
			}
			phase++
		case phase >= 3 && s.Phase == "replacement-writer":
			phase = 3
			if len(handoff) > 0 && len(s.Pending) == 0 && !slices.ContainsFunc(handoff, func(k string) bool { return !slices.Contains(s.Uploaded, k) }) {
				phase = 4
			}
		default:
			return errors.New("unexpected writeback observation order")
		}
	}
	if phase != 4 {
		return errors.New("no confirmed block handoff and replay by replacement writer")
	}
	return nil
}

// A new mount number by itself says nothing about cache reuse. A mount ID
// can also be recycled after a successful unmount, so check process lifetimes,
// paths and both cache directories independently.
func randomRemountEvidence(c report.CaseResult) error {
	m := c.Remount
	if m == nil || m.Crash != nil {
		return errors.New("missing normal remount evidence")
	}
	type client struct {
		report.ClientLifecycleIdentity
		cache string
	}
	seen := map[string]bool{}
	for _, pair := range [][2]client{
		{{m.BeforeWriter, m.CacheBefore}, {m.AfterWriter, m.CacheAfter}},
		{{m.BeforeReader, m.ReaderCacheBefore}, {m.AfterReader, m.ReaderCacheAfter}},
	} {
		a, b := pair[0], pair[1]
		if a.HostID != b.HostID || a.Source != b.Source || a.PID == b.PID && a.StartToken == b.StartToken {
			return errors.New("remount did not replace both clients on the original filesystem")
		}
		for _, v := range pair {
			if v.HostID == "" || v.PID <= 0 || v.StartToken == "" || v.MountID == 0 || v.Source == "" {
				return errors.New("missing remount identity")
			}
			for _, path := range []string{v.MountPath, v.cache} {
				key := v.HostID + "\x00" + path
				if path == "" || seen[key] {
					return errors.New("missing or reused mount/cache path")
				}
				seen[key] = true
			}
		}
	}
	if c.ID == cases.RandomOverwriteRemount {
		if m.CacheMode != "fresh-on-close" || m.StageBefore != nil || m.StageAfter != nil || len(c.StageFiles) > 0 {
			return errors.New("unexpected stage wait in close-only remount")
		}
		return nil
	}
	if m.CacheMode != "fresh-after-stage-drain" || m.StageBefore == nil || *m.StageBefore != 0 || m.StageAfter == nil || *m.StageAfter != 0 || len(c.StageFiles) != 2 {
		return errors.New("missing empty stage before or after remount")
	}
	for i, s := range c.StageFiles {
		if s.Phase != []string{"writer-before-publish", "writer-drained"}[i] || s.At.IsZero() || s.Error != "" || s.HostID != m.BeforeWriter.HostID || s.PID != m.BeforeWriter.PID || s.StartToken != m.BeforeWriter.StartToken || s.CacheDir != m.CacheBefore || len(s.Pending) != 0 {
			return errors.New("invalid writer drain evidence")
		}
	}
	before, after := c.StageFiles[0], c.StageFiles[1]
	if !after.At.After(before.At) {
		return errors.New("out-of-order stage snapshots")
	}
	for _, k := range after.Uploaded {
		if k != "" && !slices.Contains(before.Uploaded, k) {
			return nil
		}
	}
	return errors.New("no new writer upload before remount")
}
