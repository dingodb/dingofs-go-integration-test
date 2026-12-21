package cachegroup

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
	"fmt"
	"slices"
	"time"
)

type MemberConfig struct {
	ConfigFile string
	Endpoint   executor.RemoteEndpoint
}

type MemberConfigEvidence struct {
	Host     string               `json:"host,omitempty"`
	Snapshot *configfile.Snapshot `json:"snapshot,omitempty"`
	Error    string               `json:"error,omitempty"`
}

type Status string

type Spec struct {
	QueryEndpoint                executor.RemoteEndpoint `json:"-" yaml:"-"`
	Name, Ownership, DingoBinary string
	ExpectedMembers              []string
	MemberConfigs                map[string]MemberConfig `json:"member_configs,omitempty"`
}

const (
	Ready   Status = "READY"
	Blocked Status = "BLOCKED"
)

type Member struct {
	Locked    *bool   `json:"locked,omitempty"`
	ID        string  `json:"id"`
	Endpoint  string  `json:"endpoint"`
	State     int     `json:"state"`
	Weight    float64 `json:"weight"`
	GroupName string  `json:"group_name"`
}

type Evidence struct {
	MemberConfigs   map[string]MemberConfigEvidence `json:"member_configs,omitempty"`
	Name            string                          `json:"name"`
	Ownership       string                          `json:"ownership"`
	DingoBinary     string                          `json:"dingo_binary"`
	MDS             string                          `json:"mds"`
	ExpectedMembers []string                        `json:"expected_members"`
	ObservedMembers []Member                        `json:"observed_members"`
	CapturedAt      time.Time                       `json:"captured_at"`
	Status          Status                          `json:"status"`
	Reason          string                          `json:"reason"`
}

type commandFunc func(context.Context, string, []string, string) (string, error)

func Observe(ctx context.Context, spec Spec, mds string) Evidence {
	return observe(ctx, spec, mds, executor.Command)
}

func observe(ctx context.Context, spec Spec, mds string, command commandFunc) Evidence {
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := []string{"cache", "member", "list", "--mdsaddr", mds, "--group", spec.Name, "--format", "json"}
	raw, err := spec.readMembers(bounded, args, command)
	if err != nil {
		e := base(spec, mds)
		e.Reason = fmt.Sprintf("cache member query failed: %v", err)
		return e
	}
	e := Evaluate(spec, mds, []byte(raw))
	if e.Status != Ready || len(spec.MemberConfigs) == 0 {
		return e
	}
	e.MemberConfigs = make(map[string]MemberConfigEvidence, len(spec.MemberConfigs))
	keys := make([]string, 0, len(spec.MemberConfigs))
	for endpoint := range spec.MemberConfigs {
		keys = append(keys, endpoint)
	}
	slices.Sort(keys)
	for _, endpoint := range keys {
		source := spec.MemberConfigs[endpoint]
		evidence := MemberConfigEvidence{Host: source.Endpoint.Host}
		if !slices.Contains(spec.ExpectedMembers, endpoint) {
			evidence.Error = "configuration endpoint is not an expected member"
		} else {
			snapshot, err := executor.InspectConfigFile(ctx, "", source.Endpoint, source.ConfigFile)
			if err != nil {
				evidence.Error = err.Error()
			} else {
				evidence.Snapshot = &snapshot
			}
		}
		e.MemberConfigs[endpoint] = evidence
		if evidence.Error != "" {
			e.Status = Blocked
			e.Reason += fmt.Sprintf("; cache member %s config snapshot failed: %s", endpoint, evidence.Error)
		}
	}
	return e
}

func base(spec Spec, mds string) Evidence {
	return Evidence{Name: spec.Name, Ownership: spec.Ownership, DingoBinary: spec.DingoBinary, MDS: mds, ExpectedMembers: slices.Clone(spec.ExpectedMembers), CapturedAt: time.Now().UTC(), Status: Blocked}
}

func Evaluate(spec Spec, mds string, raw []byte) Evidence {
	e := base(spec, mds)
	snapshot, err := parseSnapshot(raw, spec.Name, false)
	if err != nil {
		e.Reason = err.Error()
		return e
	}
	e.ObservedMembers = snapshot.Members
	want := make(map[string]bool, len(spec.ExpectedMembers))
	for _, endpoint := range spec.ExpectedMembers {
		want[endpoint] = true
	}
	for _, member := range snapshot.Members {
		if !want[member.Endpoint] {
			e.Reason = fmt.Sprintf("unexpected cache member %s", member.Endpoint)
			return e
		}
		if member.State != 1 || member.Weight <= 0 {
			e.Reason = fmt.Sprintf("cache member %s is offline or has no weight", member.Endpoint)
			return e
		}
	}
	if len(snapshot.Members) != len(want) {
		e.Reason = fmt.Sprintf("cache group %s has %d of %d expected members", spec.Name, len(snapshot.Members), len(want))
		return e
	}
	e.Status, e.Reason = Ready, "expected cache members are online with positive weight"
	return e
}

func (s Spec) readMembers(ctx context.Context, args []string, local commandFunc) (string, error) {
	if s.QueryEndpoint.Host != "" {
		return executor.DingoQuery(ctx, s.QueryEndpoint, s.DingoBinary, args)
	}
	return local(ctx, s.DingoBinary, args, "")
}
