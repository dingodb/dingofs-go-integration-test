package config

import (
	"strings"
	"testing"
)

func TestRemovedClientSlotsRejected(t *testing.T) {
	for _, input := range []string{
		strings.Replace(valid, "  local:\n", "  local:\n    client_slots: [a]\n", 1),
		strings.Replace(valid, "environment:\n", "environment:\n  client_slots: {}\n", 1),
	} {
		if _, err := Load(strings.NewReader(input)); err == nil || !strings.Contains(err.Error(), "client_slots") {
			t.Fatalf("expected client_slots rejection: %v", err)
		}
	}
}

func TestGroupJobsRangeAndSingleCandidate(t *testing.T) {
	for _, tc := range []struct {
		setting string
		want    int
		bad     bool
	}{{"", 1, false}, {"  group_jobs: 4\n", 4, false}, {"  group_jobs: -1\n", 0, true}, {"  group_jobs: 5\n", 0, true}, {"  group_jobs: 1.5\n", 0, true}} {
		cfg, err := Load(strings.NewReader(strings.Replace(valid, "run:\n", "run:\n"+tc.setting, 1)))
		if tc.bad {
			if err == nil {
				t.Fatal("accepted invalid group_jobs")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if cfg.GroupJobs != tc.want || len(cfg.GroupCandidates) != len(cfg.Groups) || len(cfg.GroupCandidates[cfg.Groups[0].ID]) != 1 {
			t.Fatal(cfg)
		}
	}
}
