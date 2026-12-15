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
