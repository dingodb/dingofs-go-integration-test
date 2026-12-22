package cli

import (
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/testscope"
)

func TestFeatureSelection(t *testing.T) {
	attachedWorkspace(t)
	plan := func(args string) *requestCoverage {
		raw := devQuery(t, "plan --target 40-dingofs-DingoStore --managed "+args, 0)
		var p struct {
			Request *requestCoverage `json:"request_coverage"`
		}
		if err := json.Unmarshal([]byte(raw), &p); err != nil || p.Request == nil {
			t.Fatal(err, raw)
		}
		return p.Request
	}
	for _, row := range []struct{ args, id, profile string }{
		{"--feature overwrite", "data.overwrite", "single.no-cache.stage-on"},
		{"--feature rename", "meta.rename_visibility", "dual.no-cache.stage-on"},
		{"--feature rename --case meta.batch_namespace_visibility", "meta.batch_namespace_visibility", "dual.no-cache.stage-on"},
		{"--feature cache-node-read", "cache.joint_remote_node_read", "single.isolated-remote.fill-on-read"},
		{"--feature cache-refresh", "cache.refresh_local_overwrite", "dual.local-read.stage-on"},
		{"--feature overwrite --case data.overwrite --environment-profile single.local-read.stage-on", "data.overwrite", "single.local-read.stage-on"},
	} {
		q := plan(row.args)
		if len(q.Required) != 1 || q.Required[0].Case != row.id || q.Required[0].Profile != row.profile {
			t.Fatalf("%s: %+v", row.args, q.Required)
		}
	}
	q := plan("--feature overwrite --feature cache-refresh --feature overwrite --module client-cache --case cache.refresh_local_overwrite")
	if len(q.Required) != 1 || !slices.Contains(q.Required[0].Reasons, "feature:cache-refresh") || !slices.Contains(q.Required[0].Reasons, "feature:overwrite") {
		t.Fatal(q.Required)
	}
	if q = plan("--feature overwrite --case data.overwrite --all-profiles"); len(q.Required) != 11 {
		t.Fatal(q.Required)
	}
	if q = plan("--feature rename --smoke"); len(q.Required) != 14 {
		t.Fatal(q.Required)
	}
	for _, args := range []string{"--feature unknown", "--feature rename --case data.overwrite", "--feature rename --feature quota --smoke", "--feature rename --require-all", "--feature rename --environment-profile invalid", "--feature rename --all-profiles --environment-profile a", "--all-profiles", "--feature writeback --run-file configs/runs/full.yaml", "--feature cache-member --smoke"} {
		devQuery(t, "plan --managed --target 40-dingofs-DingoStore "+args, 2)
	}
	devQuery(t, "run --target 40-dingofs-DingoStore --managed --feature writeback --allow-process-fault", 2)
}
func TestFeatureQueries(t *testing.T) {
	attachedWorkspace(t)
	devQuery(t, "features validate", 0)
	var rows []featureInfo
	if err := json.Unmarshal([]byte(devQuery(t, "features --format json", 0)), &rows); err != nil || len(rows) < 25 {
		t.Fatal(err, len(rows))
	}
	for _, r := range rows {
		if len(r.Cases) == 0 || r.Ordinary > r.Scenarios || r.Scenarios == 0 {
			t.Fatal(r)
		}
	}
	raw := devQuery(t, "cases --feature rename --module meta-cache", 0)
	if !strings.Contains(raw, "meta.rename_visibility") || strings.Contains(raw, "metadata.rename_overwrite_identity") {
		t.Fatal(raw)
	}
	raw = devQuery(t, "cases --feature cache-node-read", 0)
	if !strings.Contains(raw, "cache.joint_remote_node_read") || strings.Contains(raw, "cache.joint_remote_lazy_fill_read") {
		t.Fatal(raw)
	}
	raw = devQuery(t, "cases --feature rename --attached --target 16-tikv --format json", 0)
	var got compatibilityList
	if err := json.Unmarshal([]byte(raw), &got); err != nil || got.Ready == 0 || got.Blocked == 0 || !slices.ContainsFunc(got.Cases, func(x compatibility) bool { return x.Selected && x.Case == "meta.rename_visibility" }) {
		t.Fatal(err, raw)
	}
	devQuery(t, "plan --mount /mnt/a --feature cache-node-read --smoke", 2)
	devQuery(t, "plan --target 16-tikv --attached --feature rename", 0)
}
func TestFeatureRoutesStayOrdinary(t *testing.T) {
	c, err := testscope.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range c.Excluded {
		if slices.ContainsFunc(c.Selections, func(r testscope.Route) bool { return r.Case == x.Case && r.Profile == x.Profile }) {
			t.Fatal(x)
		}
	}
	steps, err := businessSequence(businessFlags{features: []string{"writeback"}, allProfiles: true}, false, "", "", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	q := freezeRequest(steps)
	if !slices.ContainsFunc(q.Outside, func(g scopeGap) bool { return strings.Contains(g.Reason, "--allow-process-fault") }) {
		t.Fatal(q)
	}
}
