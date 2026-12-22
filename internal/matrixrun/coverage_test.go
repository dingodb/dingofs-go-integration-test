package matrixrun

import (
	"testing"
)

func TestMatrixMergeCountsByID(t *testing.T) {
	rows := table{}
	a := Pair{"test", "local"}
	b := Pair{"test", "remote"}
	for id, p := range map[string]Pair{"s1": a, "s2": b} {
		row, err := rows.add(id, p, "managed/example#test")
		if err != nil {
			t.Fatal(err)
		}
		row.CacheSource = "example"
	}
	c := &Coverage{Targets: []Scenario{{Pair: a, ID: "s1", Covered: true}, {Pair: b, ID: "s2"}},
		baselineItems: []baselineItem{
			{a, "s1", "required", nil}, {Pair{"test", "alias"}, "s1", "required", nil},
			{b, "other", "required", nil}, {a, "observed", "observation", nil}, {b, "gap", "unsupported", nil},
		}}
	if err := rows.merge("full", c); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 || len(rows["s1"].Profiles) != 2 || rows["s1"].Plans["full"].Required() != 2 ||
		rows["s2"].Plans["full"].Supplement != 1 || rows["other"].Plans["full"].Target ||
		rows["observed"].Plans["full"].Required() != 0 || rows["gap"].Plans["full"].Required() != 0 {
		t.Fatal("lost a repeated task, counted a non-assertion or joined by profile instead of scenario")
	}
	if err := rows.merge("daily", &Coverage{Targets: []Scenario{{Pair: a, ID: "s1", Covered: true}}}); err == nil {
		t.Fatal("credited missing baseline")
	}
	if err := rows.merge("daily", &Coverage{Targets: []Scenario{{Pair: a, ID: "unknown"}}}); err == nil {
		t.Fatal("accepted unregistered scenario")
	}
}

func TestMatrixBaselineAndSupplements(t *testing.T) {
	rows, err := Matrix(t.Context(), "../..", "", Query{})
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	seen := map[string]bool{}
	for _, r := range rows {
		if seen[r.ID] || r.Module == "" || len(r.Suites) == 0 {
			t.Fatalf("bad row: %+v", r)
		}
		seen[r.ID] = true
		if r.CacheSource == "" {
			continue
		}
		for _, tier := range []string{"full", "release"} {
			c := r.Plans[tier]
			if !c.Target || c.Required() == 0 || c.Baseline*c.Supplement != 0 {
				t.Fatalf("invalid target %s %+v", tier, r)
			}
		}
		if r.Plans["pr"].Target && !r.Plans["daily"].Target {
			t.Fatalf("PR outside daily: %+v", r)
		}
		counts[r.Case]++
	}
	for _, id := range []string{"io.random_sequential_pattern_matrix", "io.block_size_integrity_matrix", "data.append_visibility", "data.sparse_seek_write", "data.truncate_extend_zero_fill", "data.disjoint_pwrite", "meta.directory_tree_rename_visibility", "data.fdatasync_replace"} {
		if counts[id] != 5 {
			t.Fatalf("%s covers %d modes", id, counts[id])
		}
	}
	if counts["data.overwrite_visibility"] != 6 {
		t.Fatal("asymmetric overwrite control missing")
	}
}
