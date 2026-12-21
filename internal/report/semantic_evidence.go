package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// SemanticEvidence contains allowlisted facts only. It never carries raw log
// lines, absolute paths, user data or a replacement verdict.
type SemanticEvidence struct {
	Owners []OwnerView   `json:",omitempty"`
	Stages []StageCount  `json:",omitempty"`
	Blocks []BlockErrors `json:",omitempty"`
	Race   *RaceCounts   `json:",omitempty"`
}

type OwnerView struct {
	Inode, Client1, Client2 string
}

var statOwners = regexp.MustCompile(`^inode=([1-9][0-9]*) size=[0-9]+ mode=[0-7]+ uid=([0-9]+) gid=([0-9]+) nlink=[0-9]+$`)

// Match both clients' stat calls on the same object within the failing step.
// A file owner is not evidence of the caller's effective UID.
func ownerViews(c CaseResult) []OwnerView {
	if c.Status != Fail || (c.ID != "metadata.denied_mutations" && c.ID != "metadata.directory_access_cycle" && c.ID != "metadata.access_revocation") {
		return nil
	}
	var result []OwnerView
	for _, step := range c.StepExecutions {
		if step.Status != "FAIL" || (step.ID != "grant" && step.ID != "identity") {
			continue
		}
		type object struct{ path, inode string }
		views := map[object]OwnerView{}
		for _, e := range step.HelperEvents {
			if e.Op != "stat" || e.Path == "" || e.Unknown || !e.ResponseKnown || e.Errno != 0 || (e.Actor != "client1" && e.Actor != "client2") {
				continue
			}
			for _, call := range e.Calls {
				m := statOwners.FindStringSubmatch(call.Value)
				if call.API != "Root.Stat" || call.Errno != 0 || m == nil {
					continue
				}
				key := object{e.Path, m[1]}
				v := views[key]
				v.Inode = m[1]
				dst := &v.Client1
				if e.Actor == "client2" {
					dst = &v.Client2
				}
				if owner := m[2] + ":" + m[3]; *dst == "" || *dst == owner {
					*dst = owner
				} else {
					*dst = "多次观测不一致"
				}
				views[key] = v
			}
		}
		for _, v := range views {
			if v.Client1 != "" && v.Client2 != "" {
				result = append(result, v)
			}
		}
	}
	slices.SortFunc(result, func(a, b OwnerView) int { return strings.Compare(a.Inode, b.Inode) })
	return result
}

type StageCount struct {
	Phase             string
	Pending, Uploaded int
	Unknown           bool `json:",omitempty"`
}
type BlockErrors struct {
	ID           string
	Put, Missing int
}
type RaceCounts struct {
	Rename, Unlink, Both, Other int
}

var objectKey = regexp.MustCompile(`key\(([^)\s]+)\)`)
var blockName = regexp.MustCompile(`^[0-9]+_[0-9]+_[0-9]+$`)

// Correlate by complete key within one session, then publish only the block
// number. Counts refer to log entries, not distinct network requests.
func blockErrors(logs []LogExcerpt) []BlockErrors {
	pairs := map[string]BlockErrors{}
	for _, log := range logs {
		for line := range strings.SplitSeq(log.Text, "\n") {
			put := log.Role == "client1" && strings.Contains(line, "AsyncPutObject fail") && strings.Contains(line, "throughput minimum")
			get := log.Role == "client2" && strings.Contains(line, "AsyncGetObject fail") && strings.Contains(line, "NoSuchKey")
			if !put && !get {
				continue
			}
			m := objectKey.FindStringSubmatch(line)
			if m == nil || !blockName.MatchString(filepath.Base(m[1])) {
				continue
			}
			x := pairs[m[1]]
			x.ID = filepath.Base(m[1])
			if put {
				x.Put++
			} else {
				x.Missing++
			}
			pairs[m[1]] = x
		}
	}
	var result []BlockErrors
	for _, v := range pairs {
		if v.Put > 0 && v.Missing > 0 {
			result = append(result, v)
		}
	}
	slices.SortFunc(result, func(a, b BlockErrors) int { return strings.Compare(a.ID, b.ID) })
	return result
}

var journalName = regexp.MustCompile(`^[a-f0-9]{32}-client[0-9]+-events[.]json$`)

// A race result needs both recorded operations on the same source. A missing
// event, duplicate or unknown outcome invalidates the coverage calculation.
func raceCounts(dir string, c CaseResult) *RaceCounts {
	if dir == "" || c.ID != "meta.rename_unlink_race" || !matrixID.MatchString(c.InstanceID) {
		return nil
	}
	pairs := map[string]map[string]int{}
	for _, name := range c.EventJournals {
		if !journalName.MatchString(name) || !strings.HasPrefix(name, c.InstanceID+"-") {
			return nil
		}
		path := filepath.Join(dir, name)
		st, err := os.Lstat(path)
		if err != nil || !st.Mode().IsRegular() || st.Size() > 16<<20 {
			return nil
		}
		raw, err := os.ReadFile(path)
		var events []struct {
			Step     string `json:"step_id"`
			Op, Path string
			Unknown  bool
			Result   struct{ Errno *int }
		}
		if err != nil || json.Unmarshal(raw, &events) != nil {
			return nil
		}
		for _, e := range events {
			if e.Step != "race" || (e.Op != "race_rename" && e.Op != "race_unlink") {
				continue
			}
			if e.Path == "" || e.Unknown || e.Result.Errno == nil {
				return nil
			}
			if pairs[e.Path] == nil {
				pairs[e.Path] = map[string]int{}
			}
			if _, dup := pairs[e.Path][e.Op]; dup {
				return nil
			}
			pairs[e.Path][e.Op] = *e.Result.Errno
		}
	}
	if len(pairs) == 0 {
		return nil
	}
	x := new(RaceCounts)
	for _, p := range pairs {
		if len(p) != 2 {
			return nil
		}
		r, u := p["race_rename"], p["race_unlink"]
		switch {
		case r == 0 && u == 0:
			x.Both++
		case r == 0 && u == 2:
			x.Rename++
		case u == 0 && r == 2:
			x.Unlink++
		default:
			x.Other++
		}
	}
	return x
}

func semanticEvidence(c CaseResult, g GroupResult, dir string) *SemanticEvidence {
	v := SemanticEvidence{Race: raceCounts(dir, c), Owners: ownerViews(c)}
	for _, f := range c.StageFiles {
		v.Stages = append(v.Stages, StageCount{f.Phase, len(f.Pending), len(f.Uploaded), f.Error != ""})
	}
	if strings.HasPrefix(c.ID, "data.writeback_") && c.Status == Fail && c.SessionID != "" && c.SessionID == g.SessionID {
		v.Blocks = blockErrors(g.Logs)
	}
	if v.Race == nil && len(v.Blocks) == 0 && len(v.Stages) == 0 && len(v.Owners) == 0 {
		return nil
	}
	return &v
}
