package report

import (
	"bytes"
	"dingofs-test/internal/cachepath"
	"encoding/json"
	"testing"
)

func TestDirectoryEntriesRoundTrip(t *testing.T) {
	in := VisibilityObservation{Phase: "cleanup", DirectoryEntries: map[string][]string{"": {}}, PathMismatches: []string{"old-tree:readdir-ENOENT"}}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var got VisibilityObservation
	if err = json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	names, ok := got.DirectoryEntries[""]
	if !ok || names == nil || len(names) != 0 {
		t.Fatalf("empty directory lost: %s", raw)
	}
	if _, ok = got.DirectoryEntries["old-tree"]; ok || len(got.PathMismatches) != 1 {
		t.Fatalf("absent directory conflated: %s", raw)
	}
	if err = json.Unmarshal([]byte(`{"phase":"baseline","attempt":1,"elapsed":1,"errno":0,"length":0}`), &got); err != nil {
		t.Fatal(err)
	}
}

func TestJSONPreservesBaselineAndLatestCacheEvidence(t *testing.T) {
	in := Report{Cases: []CaseResult{{ID: "data.remote_shared_cache_overwrite_visibility", Status: Pass,
		CachePathBaseline: &cachepath.Evidence{Status: cachepath.Pass, RemoteBytes: 65536, Hits: 2},
		CachePath:         &cachepath.Evidence{Status: cachepath.Pass, RemoteBytes: 131072, Hits: 4},
	}}}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var got Report
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Cases) != 1 || got.Cases[0].CachePathBaseline == nil || got.Cases[0].CachePathBaseline.RemoteBytes != 65536 || got.Cases[0].CachePath == nil || got.Cases[0].CachePath.RemoteBytes != 131072 {
		t.Fatalf("lost per-version cache evidence: %s", raw)
	}
}

func TestExitCode(t *testing.T) {
	for _, tc := range []struct {
		r    Report
		want int
	}{
		{Report{}, 3}, {Report{Cancelled: true}, 130},
		{Report{Cases: []CaseResult{{Status: Pass}}}, 0},
		{Report{Cases: []CaseResult{{Status: Fail}, {Status: Error}}}, 2},
		{Report{Cases: []CaseResult{{Status: Inconclusive}, {Status: Fail}}}, 1},
		{Report{Cases: []CaseResult{{Status: Skip}}}, 3},
		{Report{Cases: []CaseResult{{Status: Status("invalid")}}}, 2},
		{Report{CleanupErrors: []string{"cleanup"}}, 2},
	} {
		if got := tc.r.ExitCode(); got != tc.want {
			t.Errorf("%+v got %d want %d", tc.r, got, tc.want)
		}
		if tc.r.Passed() != (tc.want == 0) {
			t.Error("Passed mismatch")
		}
	}
}

func TestCaseDefinitionMetadataJSONRoundTrip(t *testing.T) {
	in := Report{Cases: []CaseResult{{
		ID:                    "fs.smoke",
		Status:                Pass,
		CaseName:              "基本文件读写",
		CaseDefinitionVersion: 1,
		CaseDefinitionSHA256:  "abc123",
	}}}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var got Report
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Cases[0].CaseName != "基本文件读写" || got.Cases[0].CaseDefinitionVersion != 1 || got.Cases[0].CaseDefinitionSHA256 != "abc123" {
		t.Fatalf("metadata lost: %s", raw)
	}
	if bytes.Contains(raw, []byte("scenario")) || !bytes.Contains(raw, []byte("case_name")) || !bytes.Contains(raw, []byte("case_definition_version")) {
		t.Fatalf("ambiguous metadata keys: %s", raw)
	}

}

func TestObservationTimingRoundTripAndLegacyAbsence(t *testing.T) {
	in := VisibilityObservation{Phase: "rename", Attempt: 2, PhaseStartedUnixNano: 1234567890123, RoundStartedElapsed: 7, Elapsed: 19}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var got VisibilityObservation
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.PhaseStartedUnixNano != in.PhaseStartedUnixNano || got.RoundStartedElapsed != in.RoundStartedElapsed || got.Elapsed != in.Elapsed {
		t.Fatalf("timing changed: %s", raw)
	}
	var old VisibilityObservation
	if err := json.Unmarshal([]byte(`{"phase":"rename","attempt":2,"elapsed":19}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.PhaseStartedUnixNano != 0 || old.RoundStartedElapsed != 0 || old.Elapsed != 19 {
		t.Fatalf("legacy observation acquired timing: %+v", old)
	}
}
