package cachegroup

import (
	"cmp"
	"context"
	"dingofs-test/internal/executor"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"slices"
	"time"
)

// Snapshot records query scope explicitly: a filtered absence cannot prove deletion.
type Snapshot struct {
	Members    []Member  `json:"members"`
	CapturedAt time.Time `json:"captured_at"`
	GroupName  string    `json:"group_name,omitempty"`
	Global     bool      `json:"global"`
}
type Expectation struct {
	GroupName          string
	Count, OnlineCount *int
	Members            map[string]MemberExpectation
}
type MemberExpectation struct {
	Exists, InGroup *bool
	State           *int
	Locked          *bool
	Weight          *float64
}

// Query collects state without imposing the borrowed group's healthy baseline.
func Query(ctx context.Context, spec Spec, mds string, global bool) (Snapshot, error) {
	return query(ctx, spec, mds, global, executor.Command)
}
func query(ctx context.Context, spec Spec, mds string, global bool, command commandFunc) (Snapshot, error) {
	return queryWithBudget(ctx, spec, mds, global, command, 5*time.Second)
}

// A healthy list on cluster40 took 10.17s while the other slot was busy.
// Give lifecycle reads room for a slow response without extending the parent
// wait or cleanup deadline. Borrowed probes retain their shorter budget.
func queryOwned(ctx context.Context, spec Spec, mds string, global bool) (Snapshot, error) {
	return queryWithBudget(ctx, spec, mds, global, executor.Command, 20*time.Second)
}
func queryWithBudget(ctx context.Context, spec Spec, mds string, global bool, command commandFunc, budget time.Duration) (Snapshot, error) {
	bounded, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	args := []string{"cache", "member", "list", "--mdsaddr", mds}
	if !global {
		if spec.Name == "" {
			return Snapshot{}, fmt.Errorf("group query requires a group name")
		}
		args = append(args, "--group", spec.Name)
	}
	args = append(args, "--format", "json")
	raw, err := spec.readMembers(bounded, args, command)
	if err != nil {
		return Snapshot{}, fmt.Errorf("cache member query failed: %w", err)
	}
	return parseSnapshot(dingoMemberDefaults([]byte(raw)), spec.Name, global)
}

// dingoMemberDefaults adapts the dingo CLI protobuf JSON contract: false
// locked, numeric zero state/weight, and empty group_name are omitted. Keep parseSnapshot strict for
// generic evidence, and do not normalize explicit null or malformed fields.
func dingoMemberDefaults(raw []byte) []byte {
	if len(raw) > 1<<20 {
		return raw
	}
	var top map[string]json.RawMessage
	if json.Unmarshal(raw, &top) != nil {
		return raw
	}
	var result map[string]json.RawMessage
	if json.Unmarshal(top["result"], &result) != nil {
		return raw
	}
	var members []map[string]json.RawMessage
	if json.Unmarshal(result["members"], &members) != nil {
		return raw
	}
	for _, m := range members {
		if m == nil {
			continue
		}
		for _, key := range []string{"state", "weight"} {
			if _, ok := m[key]; !ok {
				m[key] = json.RawMessage("0")
			}
		}
		if _, ok := m["locked"]; !ok {
			m["locked"] = json.RawMessage("false")
		}
		if _, ok := m["group_name"]; !ok {
			m["group_name"] = json.RawMessage(`""`)
		}
	}
	b, err := json.Marshal(members)
	if err != nil {
		return raw
	}
	result["members"] = b
	b, err = json.Marshal(result)
	if err != nil {
		return raw
	}
	top["result"] = b
	b, err = json.Marshal(top)
	if err != nil {
		return raw
	}
	return b
}

func parseSnapshot(raw []byte, group string, global bool) (Snapshot, error) {
	s := Snapshot{CapturedAt: time.Now().UTC(), GroupName: group, Global: global, Members: []Member{}}
	if len(raw) == 0 || len(raw) > 1<<20 {
		return s, fmt.Errorf("cache member response is empty or exceeds 1 MiB")
	}
	var r struct {
		Error *struct {
			Code *int `json:"code"`
		} `json:"error"`
		Result *struct {
			Members *[]struct {
				ID        string   `json:"member_id"`
				IP        string   `json:"ip"`
				Port      *int     `json:"port"`
				State     *int     `json:"state"`
				Weight    *float64 `json:"weight"`
				Locked    *bool    `json:"locked"`
				GroupName *string  `json:"group_name"`
			} `json:"members"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return s, fmt.Errorf("invalid cache member JSON")
	}
	if r.Error == nil || r.Error.Code == nil || *r.Error.Code != 0 || r.Result == nil || r.Result.Members == nil {
		return s, fmt.Errorf("cache member response missing success status or members")
	}
	ids, endpoints := map[string]bool{}, map[string]bool{}
	for _, m := range *r.Result.Members {
		if m.GroupName == nil || m.Port == nil || m.State == nil || m.Weight == nil || m.ID == "" || net.ParseIP(m.IP) == nil || *m.Port < 1 || *m.Port > 65535 || math.IsNaN(*m.Weight) || math.IsInf(*m.Weight, 0) {
			return s, fmt.Errorf("cache member identity or health field missing")
		}
		endpoint := net.JoinHostPort(m.IP, fmt.Sprint(*m.Port))
		// Global lists may contain old offline identities at a reused endpoint. IDs remain unique.
		if ids[m.ID] || !global && endpoints[endpoint] {
			return s, fmt.Errorf("duplicate cache member identity")
		}
		if !global && *m.GroupName != group {
			return s, fmt.Errorf("cache member returned outside requested group")
		}
		ids[m.ID], endpoints[endpoint] = true, true
		s.Members = append(s.Members, Member{ID: m.ID, Endpoint: endpoint, State: *m.State, Weight: *m.Weight, Locked: m.Locked, GroupName: *m.GroupName})
	}
	slices.SortFunc(s.Members, func(a, b Member) int {
		if c := cmp.Compare(a.Endpoint, b.Endpoint); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return s, nil
}

// StateAssertionError identifies a valid observation that contradicts an expected
// product state. Transport, decoding, scope and missing-field errors are not assertions.
type StateAssertionError struct{ Err error }

func (e *StateAssertionError) Error() string { return e.Err.Error() }
func (e *StateAssertionError) Unwrap() error { return e.Err }
func stateAssertionf(format string, args ...any) error {
	return &StateAssertionError{Err: fmt.Errorf(format, args...)}
}

// CheckSnapshot checks an observation; it never turns transport failure into absence.
// Member keys here are actual IDs. Session.Wait resolves logical role keys first.
func CheckSnapshot(s Snapshot, want Expectation) error {
	if !s.Global && want.GroupName != s.GroupName {
		return fmt.Errorf("snapshot scope does not match requested group")
	}
	if want.Count != nil && *want.Count < 0 || want.OnlineCount != nil && *want.OnlineCount < 0 {
		return fmt.Errorf("negative member count expectation")
	}
	members := map[string]Member{}
	count, online := 0, 0
	for _, m := range s.Members {
		if _, exists := members[m.ID]; exists || m.ID == "" {
			return fmt.Errorf("invalid or duplicate member identity")
		}
		members[m.ID] = m
		if want.GroupName == "" || m.GroupName == want.GroupName {
			count++
			if m.State == 1 {
				online++
			}
		}
	}
	if want.Count != nil && count != *want.Count {
		return stateAssertionf("member count: got %d want %d", count, *want.Count)
	}
	if want.OnlineCount != nil && online != *want.OnlineCount {
		return stateAssertionf("online member count: got %d want %d", online, *want.OnlineCount)
	}
	keys := make([]string, 0, len(want.Members))
	for id := range want.Members {
		keys = append(keys, id)
	}
	slices.Sort(keys)
	for _, id := range keys {
		w := want.Members[id]
		m, exists := members[id]
		if id == "" {
			return fmt.Errorf("empty expected member identity")
		}
		if w.Exists != nil {
			if !*w.Exists && !s.Global {
				return fmt.Errorf("global snapshot required to prove member deletion")
			}
			if exists != *w.Exists {
				return stateAssertionf("member %s existence: got %t want %t", id, exists, *w.Exists)
			}
		}
		if w.InGroup != nil {
			if want.GroupName == "" {
				return fmt.Errorf("group membership expectation requires group")
			}
			if in := exists && m.GroupName == want.GroupName; in != *w.InGroup {
				return stateAssertionf("member %s group membership: got %t want %t", id, in, *w.InGroup)
			}
		}
		if w.State != nil || w.Locked != nil || w.Weight != nil {
			if !exists {
				return stateAssertionf("member %s missing for attribute checks", id)
			}
			if w.State != nil && m.State != *w.State {
				return stateAssertionf("member %s state: got %d want %d", id, m.State, *w.State)
			}
			if w.Locked != nil {
				if m.Locked == nil {
					return fmt.Errorf("member %s lock state missing", id)
				}
				if *m.Locked != *w.Locked {
					return stateAssertionf("member %s lock state differs", id)
				}
			}
			if w.Weight != nil {
				if math.IsNaN(*w.Weight) || math.IsInf(*w.Weight, 0) {
					return fmt.Errorf("invalid expected weight")
				}
				if m.Weight != *w.Weight {
					return stateAssertionf("member %s weight differs", id)
				}
			}
		}
	}
	return nil
}
