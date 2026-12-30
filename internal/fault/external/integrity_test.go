package external

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/fault"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestIntegritySuite(t *testing.T) {
	s := Selection{Suite: "../../../configs/specials/fault/suites/data-integrity.yaml"}
	name, selected, err := s.Select()
	if err != nil || name != "env79-data-integrity" || len(selected) != 21 {
		t.Fatalf("selection %s count %d: %v", name, len(selected), err)
	}
	t.Setenv("DINGOFS_FAULT_REFERENCE_PATH", filepath.Join(t.TempDir(), "missing"))
	e := testEnvironment(t)
	var plans []Plan
	for _, c := range selected {
		if (c.ID == cases.CrashFilesID || c.ID == cases.CrashWritebackID) && c.crashManifest() && c.HighRisk {
			continue
		}
		if c.ID == "TC-FAULT-BACKEND-FAULT-01" || c.Reference != nil || !c.integrity() || !c.HighRisk {
			t.Fatalf("unexpected case %s", c.ID)
		}
		p := Plan{Case: c, env: e, Writer: e.Nodes[0].Host, Reader: e.Nodes[1].Host, Filesystem: "isolated"}
		plans = append(plans, p)
		g := p.group("run", t.TempDir())
		if g.Filesystem != "isolated" || len(g.Clients) != 2 {
			t.Fatal(c.ID)
		}
		for i, client := range g.Clients {
			profile := g.Profiles[client.Profile]
			if c.s3Integrity() {
				flags := client.OverrideFlags
				if flags["storage_get_max_tries"] != "4" || flags["storage_put_max_tries"] != "3" ||
					flags["storage_download_max_tries"] != "" || flags["storage_upload_max_tries"] != "" {
					t.Fatalf("wrong S3 retry flags for %s/%s", c.ID, client.Role)
				}
			}
			stage := i == 0 && (c.ID == "TC-FAULT-INTEGRITY-010" || c.ID == "TC-FAULT-INTEGRITY-011" || c.ID == "TC-FAULT-INTEGRITY-012")
			disk := stage || i == 1 && c.ID == "TC-FAULT-INTEGRITY-009"
			if profile.Writeback != stage || profile.EnableStage != stage || profile.EnableCache != disk || (profile.CacheStore == "disk") != disk || profile.CacheGroup != "" {
				t.Fatal(c.ID, client.Role)
			}
		}
	}
	if err := prepareReferences(t.Context(), plans, ""); err != nil {
		t.Fatal(err)
	}
}

func TestIntegrityLocalActors(t *testing.T) {
	if testing.Short() {
		t.Skip("build test actors")
	}
	helper := filepath.Join(t.TempDir(), "helper")
	cmd := exec.Command("go", "test", "-c", "-o", helper, "../../executor")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	root := t.TempDir()
	actor := func(id string, join bool, operation string) *executor.Supervisor {
		a, err := executor.Start(t.Context(), helper, executor.StartSpec{RunID: "local", SessionID: "local", InstanceID: "fault", ActorID: id, Mount: root, OutputDir: t.TempDir(), CrossHost: true, JoinExisting: join, MetadataCase: operation, RequestTimeout: 10 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := a.Close(context.Background()); err != nil {
				t.Error(err)
			}
		})
		return a
	}
	w := workload{writer: actor("client1", false, "fault.integrity_race"), reader: actor("client2", true, "fault.integrity_race"), record: &journal{}}
	if err := w.publish(t.Context(), "baseline", baselineSize); err != nil {
		t.Fatal(err)
	}
	if err := w.writeProbe(t.Context(), 16<<20); err != nil {
		t.Fatal(err)
	}
	if err := w.verify(t.Context(), "probe", "probe", 16<<20); err != nil {
		t.Fatal(err)
	}
	if err := w.overwriteProbe(t.Context()); err != nil {
		t.Fatalf("valid overwrite rejected by the helper: %v", err)
	}
	if err := w.verify(t.Context(), "probe", "probe", 16<<20); err == nil {
		t.Fatal("successful overwrite left initial data unchanged")
	}
	if err := w.writeProbe(t.Context(), 80<<20); err == nil {
		t.Fatal("ordinary writer accepted oversized probe")
	}
	// Leave the target ledger stale as in a failed settlement, then
	// reconcile both race variants without replaying any mutation.
	for _, truncate := range []bool{true, false} {
		ids, err := w.mutateRace(t.Context(), truncate)
		if err != nil {
			t.Fatal(err)
		}
		r := &raceRecovery{Inodes: ids, Truncate: truncate}
		w.record.RaceRecovery = r
		if err := w.reconcileRace(t.Context()); err != nil || !r.Verified {
			t.Fatalf("reconcile: %v", err)
		}
	}
	for i := 0; i < 10; i++ {
		if err := w.race(t.Context(), i%2 == 0); err != nil {
			t.Fatal(i, err)
		}
	}
	root = t.TempDir()
	upload := workload{writer: actor("client1", false, "fault.partial_upload")}
	if _, err := upload.writer.WriteSeededSyncOpen(t.Context(), "unrelated", 1, 80<<20); err == nil {
		t.Fatal("oversized write outside probe")
	}
	if err := upload.writeProbe(t.Context(), 80<<20); err != nil {
		t.Fatal(err)
	}
}

func TestIntegrityProxyEvidence(t *testing.T) {
	c := &client{run: "run1", id: "id1", scenario: Case{Scene: "s3_get_delay_response_twice"}, env: testEnvironment(t)}
	j := journal{Plan: Plan{Case: c.scenario}}
	for _, tt := range []struct {
		hits, retries int
		pass          bool
	}{{0, 0, false}, {1, 1, false}, {2, 0, false}, {2, 1, true}} {
		c.invoke = func(context.Context, ...string) ([]byte, error) {
			return []byte(fmt.Sprintf("CHAOS_RESULT="+`{"status":"active","observed_status":"active","execution_id":"id1","owner":"go-auto-fault","owner_run_id":"run1","scene":"s3_get_delay_response_twice","tasks":[{"state":{"hit_count":%d,"retry_count":%d}}]}`, tt.hits, tt.retries)), nil
		}
		if err := j.confirmProxy(t.Context(), c); (err == nil) != tt.pass {
			t.Fatal(tt, err)
		}
	}
	if expectedIO(nil) == nil || expectedIO(syscall.EIO) != nil || expectedIO(errors.Join(syscall.EIO, executor.ErrMutationUnknown)) == nil {
		t.Fatal("EIO classification")
	}
}

func TestIntegrityRollingSummary(t *testing.T) {
	good := []byte(`{"status":"finished","selected_scenes":["scene"],"total_steps":3,"failed_steps":0,"recovery_failed_steps":0}`)
	if validateRolling(good, "scene") != nil || validateRolling(good, "other") == nil || validateRolling([]byte("{}"), "scene") == nil {
		t.Fatal("wrong summary verdict")
	}
}

func TestRollingReleaseEvidence(t *testing.T) {
	j := journal{}
	for i, e := range []event{
		{Phase: "cleanup", Action: "result"},
		{Phase: "recover", Action: "result", Error: "missing summary"},
		{Phase: "cleanup", Action: "result"},
		{Phase: "recover", Action: "result"},
		{Phase: "cleanup", Action: "result", Error: "busy"},
		{Phase: "cleanup", Action: "result"},
		{Phase: "inject", Action: "intent"},
	} {
		j.Events = append(j.Events, e)
		if j.rollingReleased() != (i == 5) {
			t.Fatal(i)
		}
	}
}

func TestCorruptGETEvidenceAfterRecovery(t *testing.T) {
	j := journal{Plan: Plan{Case: Case{Plan: cases.IntegrityS3Plan, Scene: "s3_get_corrupt_middle"}}, ProxyHits: 1,
		Reads:  []readCheck{{"probe", "expected", "bad", 16 << 20, 16 << 20}},
		Events: []event{{Phase: fault.Recover, Action: "result", Error: "failed"}}}
	if j.needsGETDiagnostics() {
		t.Fatal("unsafe diagnostic before recovery")
	}
	j.Events[0].Error = ""
	if !j.needsGETDiagnostics() {
		t.Fatal("missing diagnostics")
	}
	bad := errors.New("bad digest")
	restarted := false
	verify := func(_ context.Context, name, original string, size int) error {
		if name != "probe" || original != "probe" || size != 16<<20 {
			t.Fatal("wrong target")
		}
		r := j.Reads[0]
		if restarted {
			r.SHA256 = r.ExpectedSHA256
		}
		j.Reads = append(j.Reads, r)
		if !restarted {
			return bad
		}
		return nil
	}
	err := j.diagnoseGET(context.Background(), verify, func(context.Context) error { restarted = true; return nil })
	if !errors.Is(err, bad) || len(j.Reads) != 3 || j.Reads[0].Name != "probe" || j.Reads[1].Name != "probe-after-recovery" || j.Reads[2].Name != "probe-after-restart" || j.needsGETDiagnostics() {
		t.Fatal(err, j.Reads)
	}
}
