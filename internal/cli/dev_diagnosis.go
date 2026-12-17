package cli

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

// Use completion timestamps: parallel cases can be reported in plan order.
type devDiagnosis struct {
	Status, Case, Profile, Scenario, Step, Actor, Reason, Anchor string
	Attempt                                                      int
	At                                                           time.Time
	Check                                                        *steptrace.Check `json:",omitempty"`
}

func (x *devExecution) diagnosis() *devDiagnosis {
	if x.State == "PASS" {
		return nil
	}
	var first, fallback *devDiagnosis
	consider := func(s steptrace.Record, d devDiagnosis) {
		if !oneOf(s.Status, "FAIL", "ERROR", "TIMEOUT", "INCONCLUSIVE") {
			return
		}
		if first != nil && (s.At.IsZero() || !first.At.IsZero() && !s.At.Before(first.At)) {
			return
		}
		d.At, d.Step, d.Actor, d.Status, d.Attempt = s.At, s.ID, s.Actor, s.Status, max(1, s.Attempt)
		if s.Detail != "" {
			d.Reason = s.Detail
		}
		for _, check := range s.Results {
			if !check.Passed {
				d.Check = &check
				break
			}
		}
		if d.Reason == "" && d.Check == nil {
			for _, e := range s.HelperEvents {
				if e.Unknown || !e.ResponseKnown {
					d.Reason = e.Op + " 结果未知"
					break
				}
				if e.Error != "" {
					d.Reason = e.Op + " " + e.Error
					break
				}
			}
		}
		first = &d
	}
	for i, b := range x.Batches {
		for j, c := range b.Cases {
			if c.Status == report.Pass && c.Reason == "" {
				continue
			}
			d := devDiagnosis{Case: c.ID, Profile: c.Profile, Scenario: c.Scenario, Status: string(c.Status), Reason: c.Reason, Anchor: fmt.Sprintf("case-%d-%d", i, j)}
			for k, s := range c.Steps {
				sd := d
				sd.Anchor = fmt.Sprintf("step-%d-%d-%d", i, j, k)
				consider(s, sd)
			}
			if fallback == nil && c.Status != report.Skip && c.Status != report.Observed {
				for _, a := range c.Assertions {
					if !a.Passed {
						d.Check = &steptrace.Check{Key: a.Key, Expected: a.Expected, Actual: a.Actual, Detail: a.Detail}
						break
					}
				}
				if c.Status == report.Pass {
					d.Status = "ERROR"
				}
				fallback = &d
			}
		}
		if fallback == nil && len(b.Problems) > 0 {
			fallback = &devDiagnosis{Status: "ERROR", Reason: b.Problems[0], Anchor: fmt.Sprintf("batch-%d", i)}
		}
	}
	for i, c := range x.Completed {
		consider(c.Step, devDiagnosis{Case: c.Step.CaseID, Anchor: fmt.Sprintf("completed-%d", i)})
	}
	if first != nil {
		return first
	}
	if fallback != nil {
		return fallback
	}
	if len(x.Pending) > 0 {
		s := x.Pending[0]
		return &devDiagnosis{Status: "UNKNOWN", Case: s.CaseID, Step: s.ID, Actor: s.Actor, Attempt: max(1, s.Attempt), Reason: "仅收到开始记录，结果尚未确认", Anchor: "pending-0"}
	}
	if len(x.Problems) > 0 {
		return &devDiagnosis{Status: x.State, Reason: x.Problems[0]}
	}
	return nil
}

type devParameter struct {
	Key                                     string
	Default, Requested, Generated, Observed *string
	Status                                  string
}

// A missing observation and a confirmed empty value have different meanings.
func compareDevParameters(check buildCheck, generated, observed map[string]string) []devParameter {
	value := func(m map[string]string, k string) *string {
		if v, ok := m[k]; ok {
			return &v
		}
		return nil
	}
	keys := maps.Clone(generated)
	if keys == nil {
		keys = map[string]string{}
	}
	maps.Copy(keys, check.Requested)
	var result []devParameter
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		r := devParameter{Key: k, Default: value(check.Defaults, k), Requested: value(check.Requested, k), Generated: value(generated, k), Observed: value(observed, k)}
		switch {
		case r.Generated == nil:
			r.Status = "生成配置缺失"
		case *r.Generated == "[REDACTED]" || r.Requested != nil && *r.Requested == "[REDACTED]" || r.Observed != nil && *r.Observed == "[REDACTED]":
			r.Status = "已脱敏"
		case r.Requested != nil && *r.Requested != *r.Generated:
			r.Status = "生成值与请求不符"
		case r.Observed == nil:
			r.Status = "未确认"
		case *r.Generated != *r.Observed:
			r.Status = "实测与生成值不同"
		default:
			r.Status = "一致"
		}
		result = append(result, r)
	}
	return result
}

type devCachePath struct {
	Step, Phase, Status, Reason string
	Read                        *cachepath.Counters           `json:",omitempty"`
	Write                       *cachepath.LocalWriteSnapshot `json:",omitempty"`
	Object                      *cachepath.ObjectSnapshot     `json:",omitempty"`
}

func cachePaths(c report.CaseResult) []devCachePath {
	var rows []devCachePath
	for _, p := range c.JointPhases {
		rows = append(rows, devCachePath{Step: p.StepID, Phase: string(p.Phase), Status: string(p.Status), Reason: p.Reason, Read: &p.ReadDelta, Write: &p.WriteDelta, Object: &p.ObjectDelta})
	}
	if p := c.CachePath; p != nil {
		rows = append(rows, devCachePath{Phase: "缓存读取", Status: string(p.Status), Reason: p.Reason, Read: &cachepath.Counters{RemoteBytes: p.RemoteBytes, LocalBytes: p.LocalBytes, Hits: p.Hits, Misses: p.Misses}})
	}
	for _, w := range []struct {
		name string
		data *cachepath.LocalWriteEvidence
	}{{"本地写入", c.LocalWritePath}, {"写入位置", c.WritePlacementPath}} {
		if p := w.data; p != nil {
			rows = append(rows, devCachePath{Phase: w.name, Status: string(p.Status), Reason: p.Reason, Write: &cachepath.LocalWriteSnapshot{StageBytes: p.StageBytes, CacheBytes: p.CacheBytes, RemoteCacheBytes: p.RemoteCacheBytes, RemotePutBytes: p.RemotePutBytes}})
		}
	}
	for _, o := range []struct {
		name string
		data *cachepath.ObjectEvidence
	}{{"对象读取", c.ObjectReadPath}, {"对象写入", c.ObjectWritePath}} {
		if p := o.data; p != nil {
			rows = append(rows, devCachePath{Phase: o.name, Status: string(p.Status), Reason: p.Reason, Object: &cachepath.ObjectSnapshot{GetBytes: p.GetBytes, PutBytes: p.PutBytes}})
		}
	}
	for i := range rows {
		rows[i].Reason, _ = configfile.RedactConsole([]byte(rows[i].Reason))
	}
	return rows
}

// Sanitize before the checkpoint is written as well as on final reconciliation.
// Keep the runner's copy intact for its own reconciliation.
func diagnosticText(value string) string {
	if value == "" {
		return ""
	}
	clean, note := configfile.RedactConsole([]byte(value))
	if clean == "" && note != "" {
		return note
	}
	return clean
}
func safeStep(s steptrace.Record) steptrace.Record {
	s.Detail = diagnosticText(s.Detail)
	s.Results = slices.Clone(s.Results)
	for i := range s.Results {
		r := &s.Results[i]
		r.Detail, r.Expected, r.Actual = diagnosticText(r.Detail), diagnosticText(r.Expected), diagnosticText(r.Actual)
	}
	s.HelperEvents = slices.Clone(s.HelperEvents)
	for i := range s.HelperEvents {
		e := &s.HelperEvents[i]
		e.Error = diagnosticText(e.Error)
		e.Calls = slices.Clone(e.Calls)
		for j := range e.Calls {
			c := &e.Calls[j]
			c.Error, c.Value = diagnosticText(c.Error), diagnosticText(c.Value)
		}
	}
	return s
}
