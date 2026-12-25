package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

// Use real catalog routes and offline plans. Only the assertion outcomes are
// synthetic, with the first fsync profile failing and all other items passing.
func retryFixture(t *testing.T, attached bool) *devExecution {
	t.Helper()
	return retryFixtureCases(t, attached, false)
}
func retryFixtureCases(t *testing.T, attached, joint bool) *devExecution {
	t.Helper()
	x, e := newExecution(nil)
	if e != nil {
		t.Fatal(e)
	}
	o := runner.Options{EnvironmentPath: devInventory, RequireSuite: true, DryRun: true, ExecutionID: x.ID}
	b := businessFlags{standalone: true, caseIDs: []string{"data.fsync_visibility", "data.append_visibility"}}
	var steps []sequenceStep
	if attached {
		path, n, err := resolveBorrowed(devOptions{mount: "node40:/a", secondMount: "node41:/a"}, &o)
		if err != nil {
			t.Fatal(err)
		}
		steps, e = attachedSequence(b, false, "", path, "", o.EnvironmentPath, n, io.Discard)
	} else {
		d := developmentFlags{client: componentFlags{binary: "node:/old/client", flags: []string{"log_v=2"}}}
		if joint {
			b.caseIDs = []string{"data.fsync_visibility", "cache.joint_remote_delete_recreate"}
			d.cache = componentFlags{binary: "node:/old/cache", flags: []string{"log_v=3"}}
		}
		if err := d.resolve(&o); err != nil {
			t.Fatal(err)
		}
		steps, e = businessSequence(b, false, "", o.EnvironmentPath, io.Discard)
	}
	if e != nil {
		t.Fatal(e)
	}
	x.Environment = o.EnvironmentPath
	x.retry = captureRetry(o, steps)
	x.Request = freezeRequest(steps)
	failed := false
	for i, s := range steps {
		p, err := runner.Plan(t.Context(), s.options(o))
		if err != nil {
			t.Fatal(err)
		}
		if err = x.Request.bind(i+1, p); err != nil {
			t.Fatal(err)
		}
		sel := plannedSelection{Suite: s.Suite, Profile: s.profile, Cases: s.ids}
		for _, target := range p.DevelopmentTargets {
			sel.Components = append(sel.Components, target.Component)
		}
		x.Planned = append(x.Planned, sel)
		batch := devBatch{Clean: true}
		if attached {
			for range 2 {
				var a report.AttachedMount
				a.Identity.Source = "DingoFS:dingofs-devtest40-minio-bj"
				a.Identity.Root = "/"
				batch.Mounts = append(batch.Mounts, a)
			}
		}
		for j := range x.Request.Required {
			item := &x.Request.Required[j]
			if item.Batch != i+1 {
				continue
			}
			status := report.Pass
			if item.Case == "data.fsync_visibility" && !failed || joint && item.Case == "cache.joint_remote_delete_recreate" {
				status = report.Fail
				failed = true
			}
			item.Status = string(status)
			batch.Cases = append(batch.Cases, devCase{ID: item.Case, Scenario: item.Scenario, Status: status})
		}
		x.Batches = append(x.Batches, batch)
	}
	if !failed || x.finish(1, io.Discard) != 1 || !strings.HasPrefix(x.RetryHint, "./devtest rerun ") {
		t.Fatal(x.RetryHint)
	}
	return x
}

func TestRetryManagedExactProfile(t *testing.T) {
	attachedWorkspace(t)
	x := retryFixture(t, false)
	if len(x.Request.Required) < 3 {
		t.Fatal("need a multi-profile fixture")
	}
	before, _ := os.ReadFile(filepath.Join(x.dir, "report.json"))
	var out, log bytes.Buffer
	record := &executionRecord{}
	ctx := context.WithValue(t.Context(), recordKey{}, record)
	if code := devMain(ctx, []string{"rerun", filepath.Join(x.dir, "report.html"), "--dry-run", "--client-binary", "node:/new/client"}, &out, &log); code != 0 {
		t.Fatal(code, log.String(), out.String())
	}
	if record.Planned != 1 {
		t.Fatalf("rerun planned %d batches, want only the failed profile", record.Planned)
	}
	all := out.String() + log.String()
	for _, want := range []string{"/new/client", "log_v:2", "1 个测试场景", "data.fsync_visibility"} {
		if !strings.Contains(all, want) {
			t.Fatalf("missing %q in %s", want, all)
		}
	}
	for _, bad := range []string{"data.append_visibility", "/old/client", "dual.local-writeback.default-suffix"} {
		if strings.Contains(all, bad) {
			t.Fatal(all)
		}
	}
	after, _ := os.ReadFile(filepath.Join(x.dir, "report.json"))
	if !bytes.Equal(before, after) {
		t.Fatal("source report changed")
	}
	devQuery(t, "rerun "+x.ID+" --dry-run --allow-process-fault", 2)
}
func TestRetryAttachedAndDrift(t *testing.T) {
	attachedWorkspace(t)
	x := retryFixture(t, true)
	out := devQuery(t, "rerun "+x.ID+" --dry-run", 0)
	if !strings.Contains(out, "DingoFS:dingofs-devtest40-minio-bj") || !strings.Contains(out, "node40") || !strings.Contains(out, "node41") || !strings.Contains(out, "1 个测试场景") {
		t.Fatal(out)
	}
	devQuery(t, "rerun "+x.ID+" --client-binary /other", 2)
	r, err := loadRetry(x.ID)
	if err != nil {
		t.Fatal(err)
	}
	r.Binding = "different"
	data, _ := json.Marshal(r)
	if err = os.WriteFile(filepath.Join(retryDir, x.ID+".json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	devQuery(t, "rerun "+x.ID+" --dry-run", 2)
	r.Binding = x.retry.Binding
	r.Failed[0].Scenario = "changed"
	data, _ = json.Marshal(r)
	if err = os.WriteFile(filepath.Join(retryDir, x.ID+".json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	devQuery(t, "rerun "+x.ID+" --dry-run", 2)
	devQuery(t, "rerun ../other/report.html --dry-run", 2)
}
func TestRetryRejectsHiddenAndNoFailures(t *testing.T) {
	attachedWorkspace(t)
	x := retryFixture(t, false)
	var o runner.Options
	d := developmentFlags{client: componentFlags{flags: []string{"secret_key=do-not-store"}}}
	if e := d.resolve(&o); e != nil {
		t.Fatal(e)
	}
	c := retryFlags(o.Development.Client)
	raw, _ := json.Marshal(c)
	if !c.Hidden || bytes.Contains(raw, []byte("do-not-store")) {
		t.Fatal(string(raw))
	}
	for i := range x.Request.Required {
		x.Request.Required[i].Status = "PASS"
	}
	if err := x.save(); err != nil {
		t.Fatal(err)
	}
	devQuery(t, "rerun "+x.ID+" --dry-run", 2)
}

func TestRetryComparison(t *testing.T) {
	attachedWorkspace(t)
	orig := retryFixture(t, false)
	x, err := newExecution(nil)
	if err != nil {
		t.Fatal(err)
	}
	x.RetryOf = orig.ID
	item := orig.retry.Failed[0]
	item.Batch = 1
	item.Status = "PASS"
	x.Request = &requestCoverage{Required: []requestItem{item}, Passed: 1}
	x.Planned = []plannedSelection{{Profile: item.Profile}}
	x.Batches = []devBatch{{Clean: true}}
	var log bytes.Buffer
	if x.finish(0, &log) != 0 || !strings.Contains(log.String(), "FAIL → PASS") {
		t.Fatal(log.String())
	}
	page, e := os.ReadFile(filepath.Join(x.dir, "report.html"))
	if e != nil || !bytes.Contains(page, []byte("../"+orig.ID+"/report.html")) || !bytes.Contains(page, []byte("<td>FAIL</td><td>PASS</td>")) {
		t.Fatal(e, string(page))
	}
}

func TestRetryMultipleProfilesAndComponents(t *testing.T) {
	attachedWorkspace(t)
	x := retryFixtureCases(t, false, true)
	var out, log bytes.Buffer
	if code := devMain(t.Context(), []string{"rerun", x.ID, "--dry-run", "--cache-binary", "node:/new/cache"}, &out, &log); code != 0 {
		t.Fatal(code, log.String(), out.String())
	}
	all := out.String() + log.String()
	for _, want := range []string{"/new/cache", "/old/client", "log_v:2", "log_v:3", "2 个测试场景", "data.fsync_visibility", "cache.joint_remote_delete_recreate"} {
		if !strings.Contains(all, want) {
			t.Fatalf("missing %q in %s", want, all)
		}
	}
	if strings.Contains(all, "/old/cache") {
		t.Fatal(all)
	}
}

func TestLegacyDevHistoryAndRetry(t *testing.T) {
	attachedWorkspace(t)
	x := retryFixture(t, false)
	if err := os.MkdirAll("results", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(devReportRoot, legacyDevRoot); err != nil {
		t.Fatal(err)
	}
	if _, err := loadRetry(x.ID); err != nil {
		t.Fatal(err)
	}
	if err := importExecutions(io.Discard); err != nil {
		t.Fatal(err)
	}
	if got, err := queryExecution(x.ID, "", ""); err != nil || got.Type != "devtest" {
		t.Fatal(err, got.Type)
	}
	var out, log bytes.Buffer
	if code := devMain(t.Context(), []string{"rerun", x.ID[:8], "--dry-run", "--client-binary", "node:/new/client"}, &out, &log); code != 0 {
		t.Fatal(code, log.String())
	}
	if code := devMain(t.Context(), []string{"rerun", filepath.Join(legacyDevRoot, x.ID, "report.html"), "--dry-run", "--client-binary", "node:/new/client"}, &out, &log); code != 0 {
		t.Fatal(code, log.String())
	}
}

func TestRetryRenamedPublicInventory(t *testing.T) {
	attachedWorkspace(t)
	current, err := publicEnvironment(defaultDevTarget)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := fileFingerprint(current)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(devEnvironmentDir, "16-TiKV.yaml")
	recipe := retryRecipe{Environment: old, Inventory: "changed"}
	if err := recipe.resolveInventory(); err == nil || recipe.Environment != old {
		t.Fatal("accepted changed inventory")
	}
	recipe.Inventory = digest
	if err := recipe.resolveInventory(); err != nil || recipe.Environment != current {
		t.Fatal(err, recipe.Environment)
	}
}

func TestRerunBeforeInventoryRename(t *testing.T) {
	attachedWorkspace(t)
	x := retryFixture(t, true)
	// Recreate the two local records written by the previous runner.
	for _, path := range []string{filepath.Join(devReportRoot, x.ID, "report.json"), filepath.Join(retryDir, x.ID+".json")} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		old := bytes.ReplaceAll(data, []byte("environments/40-dingofs.yaml"), []byte("environments/40-dingofs-DingoStore.yaml"))
		if bytes.Equal(data, old) {
			t.Fatalf("no environment reference in %s", path)
		}
		if err = os.WriteFile(path, old, 0600); err != nil {
			t.Fatal(err)
		}
	}
	devQuery(t, "rerun "+x.ID+" --dry-run", 0)
}
