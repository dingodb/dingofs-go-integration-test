package cachegroup

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func pval[T any](v T) *T { return &v }
func TestQuerySnapshotSeparatesHealthFromObservation(t *testing.T) {
	raw := strings.Replace(goodMembers, `"state":1`, `"state":3`, 1)
	s, err := query(context.Background(), cacheSpec(), "mds", true, func(_ context.Context, _ string, args []string, _ string) (string, error) {
		if strings.Contains(strings.Join(args, " "), "--group") {
			t.Fatal("global query filtered by group")
		}
		return raw, nil
	})
	if err != nil || !s.Global || len(s.Members) != 2 || s.Members[0].State != 3 || s.Members[0].Locked == nil || !*s.Members[0].Locked || (s.Members[1].Locked == nil || *s.Members[1].Locked) {
		t.Fatalf("snapshot=%+v err=%v", s, err)
	}
	if err := CheckSnapshot(s, Expectation{GroupName: "client-gn-auto", Count: pval(2), Members: map[string]MemberExpectation{"a": {State: pval(3), Locked: pval(true)}}}); err != nil {
		t.Fatal(err)
	}
	if err := CheckSnapshot(s, Expectation{Members: map[string]MemberExpectation{"b": {Locked: pval(false)}}}); err != nil {
		t.Fatalf("omitted protobuf false not restored: %v", err)
	}
}
func TestQuerySnapshotEmptyIsNotTransportOrAPIError(t *testing.T) {
	for _, raw := range []string{`{"error":{"code":0},"result":{"members":[]}}`, `{"error":{"code":0},"result":{"members":null}}`, `{"error":{"code":5},"result":{"members":[]}}`, `{}`} {
		s, err := parseSnapshot([]byte(raw), "g", false)
		if strings.Contains(raw, `"members":[]`) && strings.Contains(raw, `"code":0`) {
			if err != nil || CheckSnapshot(s, Expectation{GroupName: "g", Count: pval(0)}) != nil {
				t.Fatalf("empty not accepted: %v", err)
			}
		} else if err == nil {
			t.Fatal("malformed/API error accepted")
		}
	}
	_, err := query(context.Background(), cacheSpec(), "mds", false, func(context.Context, string, []string, string) (string, error) {
		return "", errors.New("query unavailable")
	})
	if err == nil {
		t.Fatal("query failure accepted")
	}
}
func TestSnapshotDistinguishesGroupLeaveFromGlobalDelete(t *testing.T) {
	s := Snapshot{Global: true, Members: []Member{{ID: "a", GroupName: "other", Endpoint: "127.0.0.1:1", State: 3, Weight: 100}}}
	if err := CheckSnapshot(s, Expectation{GroupName: "g", Count: pval(0), Members: map[string]MemberExpectation{"a": {InGroup: pval(false), Exists: pval(true)}}}); err != nil {
		t.Fatal(err)
	}
	if err := CheckSnapshot(s, Expectation{Members: map[string]MemberExpectation{"a": {Exists: pval(false)}}}); err == nil {
		t.Fatal("orphan accepted as deleted")
	}
	s = Snapshot{GroupName: "g", Members: []Member{}}
	if err := CheckSnapshot(s, Expectation{Members: map[string]MemberExpectation{"a": {Exists: pval(false)}}}); err == nil {
		t.Fatal("filtered query proved global deletion")
	}
	if err := CheckSnapshot(s, Expectation{GroupName: "g", Members: map[string]MemberExpectation{"a": {InGroup: pval(false)}}}); err != nil {
		t.Fatal(err)
	}
}

func TestQuerySnapshotRejectsAmbiguousOrWrongScopeResponses(t *testing.T) {
	for _, raw := range []string{
		strings.Replace(goodMembers, `"member_id":"b"`, `"member_id":"a"`, 1),
		strings.Replace(goodMembers, `"group_name":"client-gn-auto"`, `"group_name":"other"`, 1),
		strings.Replace(goodMembers, `"locked":true`, `"locked":"false"`, 1),
	} {
		if _, err := parseSnapshot([]byte(raw), "client-gn-auto", false); err == nil {
			t.Fatal("ambiguous response accepted")
		}
	}
	_, err := query(context.Background(), cacheSpec(), "mds", false, func(ctx context.Context, _ string, _ []string, _ string) (string, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("query has no deadline")
		}
		return goodMembers, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGlobalSnapshotRequiresExplicitGroupNameForLeaveEvidence(t *testing.T) {
	const member = `{"member_id":"a","ip":"127.0.0.1","port":51020,"state":3,"weight":100%s}`
	for _, field := range []string{"", `,"group_name":null`, `,"group_name":""`} {
		raw := fmt.Sprintf(`{"error":{"code":0},"result":{"members":[`+member+`]}}`, field)
		snapshot, err := parseSnapshot([]byte(raw), "g", true)
		if field != `,"group_name":""` {
			if err == nil {
				t.Errorf("missing/null group_name accepted as leave evidence: %+v", snapshot)
			}
			continue
		}
		if err != nil {
			t.Fatalf("explicit empty group rejected: %v", err)
		}
		if err := CheckSnapshot(snapshot, Expectation{GroupName: "g", Count: pval(0), Members: map[string]MemberExpectation{"a": {InGroup: pval(false), Exists: pval(true)}}}); err != nil {
			t.Fatalf("explicit ungrouped member not accepted: %v", err)
		}
	}
}

func TestSnapshotStateMismatchDistinctFromInvalidEvidence(t *testing.T) {
	s := Snapshot{Global: true, Members: []Member{{ID: "a", GroupName: "g", State: 3, Weight: 100}}}
	var assertion *StateAssertionError
	err := CheckSnapshot(s, Expectation{GroupName: "g", Count: pval(0)})
	if !errors.As(err, &assertion) {
		t.Fatalf("state mismatch not typed: %v", err)
	}
	err = CheckSnapshot(s, Expectation{GroupName: "g", Members: map[string]MemberExpectation{"a": {Locked: pval(false)}}})
	if err == nil || errors.As(err, &assertion) {
		t.Fatalf("missing locked reported as product mismatch: %v", err)
	}
}

func TestDingoQueryRestoresOmittedProtoDefaults(t *testing.T) {
	raw := `{"error":{"code":0},"result":{"members":[{"member_id":"a","ip":"127.0.0.1","port":51231,"state":3,"weight":100}]}}`
	s, err := query(context.Background(), cacheSpec(), "mds", true, func(context.Context, string, []string, string) (string, error) { return raw, nil })
	if err != nil {
		t.Fatal(err)
	}
	if err = CheckSnapshot(s, Expectation{GroupName: "g", Members: map[string]MemberExpectation{"a": {Exists: pval(true), InGroup: pval(false), Locked: pval(false)}}}); err != nil {
		t.Fatal(err)
	}
}

func TestDingoQueryDoesNotRepairInvalidProtoFields(t *testing.T) {
	for _, fields := range []string{`"locked":null,"group_name":"g"`, `"locked":false,"group_name":null`, `"locked":"false","group_name":"g"`, `"locked":false,"group_name":123`} {
		raw := `{"error":{"code":0},"result":{"members":[{"member_id":"a","ip":"127.0.0.1","port":51231,"state":3,"weight":100,` + fields + `}]}}`
		s, err := query(context.Background(), cacheSpec(), "mds", true, func(context.Context, string, []string, string) (string, error) { return raw, nil })
		if err == nil {
			err = CheckSnapshot(s, Expectation{Members: map[string]MemberExpectation{"a": {Locked: pval(false)}}})
		}
		if err == nil {
			t.Fatalf("invalid fields repaired: %s", fields)
		}
	}
}

func TestDingoQueryWaitsForInitiallyUnknownMember(t *testing.T) {
	raw := `{"error":{"code":0},"result":{"members":[{"member_id":"a","ip":"127.0.0.1","port":51231,"group_name":"g","locked":true}]}}`
	s, err := query(context.Background(), cacheSpec(), "mds", true, func(context.Context, string, []string, string) (string, error) { return raw, nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Members) != 1 || s.Members[0].State != 0 || s.Members[0].Weight != 0 {
		t.Fatalf("bad defaults: %+v", s)
	}
	var assertion *StateAssertionError
	if err = CheckSnapshot(s, Expectation{Members: map[string]MemberExpectation{"a": {State: pval(1)}}}); !errors.As(err, &assertion) {
		t.Fatalf("unknown must remain a not-online assertion: %v", err)
	}
}

func TestOwnedQueryBudgetHonorsShorterDeadline(t *testing.T) {
	parent, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	for _, tc := range []struct {
		ctx  context.Context
		want time.Duration
	}{{parent, time.Second}, {context.Background(), 20 * time.Second}} {
		called := false
		_, err := queryWithBudget(tc.ctx, cacheSpec(), "mds", true, func(ctx context.Context, _ string, _ []string, _ string) (string, error) {
			called = true
			deadline, ok := ctx.Deadline()
			left := time.Until(deadline)
			if !ok || left > tc.want || left < tc.want-time.Second {
				t.Fatalf("deadline remaining=%s", left)
			}
			return "", context.DeadlineExceeded
		}, 20*time.Second)
		if !called || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	}
}
