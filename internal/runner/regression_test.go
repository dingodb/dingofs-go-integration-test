package runner

import (
	"dingofs-test/internal/environment"
	"testing"
)

func TestNarrowManagedOriginalScopeAndSlots(t *testing.T) {
	groups := []environment.GroupSpec{{ID: "one", Mode: "managed", Cases: []string{"fs.smoke", "data.overwrite"}}, {ID: "two", Mode: "managed", Cases: []string{"fs.smoke", "data.overwrite"}}}
	a, b := groups[1], groups[1]
	a.SlotID = "a"
	b.SlotID = "b"
	cfg := environment.Config{Groups: groups, Required: map[string][]string{}, GroupCandidates: map[string][]environment.GroupSpec{"two": {a, b}}}
	if err := resolveSelection(&cfg, Options{}); err != nil {
		t.Fatal(err)
	}
	o := Options{ResumeTasks: []TaskRef{{Group: "two", Case: "fs.smoke", Slot: "b"}}, ExpectedDigest: "stale"}
	if err := resolveSelection(&cfg, o); err == nil {
		t.Fatal("changed selection accepted")
	}
	if err := narrowManaged(&cfg, o.ResumeTasks); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || cfg.Groups[0].SlotID != "b" || len(cfg.Groups[0].Cases) != 1 || cfg.Groups[0].Cases[0] != "fs.smoke" || len(cfg.GroupCandidates["two"]) != 1 {
		t.Fatal("replayed passing tasks or changed slot")
	}
	if err := narrowManaged(&cfg, []TaskRef{{Group: "two", Case: "fs.smoke", Slot: "a"}}); err == nil {
		t.Fatal("unavailable original slot accepted")
	}
}
