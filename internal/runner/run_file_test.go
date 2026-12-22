package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMultiFileRunSchedulesIndependentGroupsTogether(t *testing.T) {
	cfg, err := configuration(Options{RunFile: "../../configs/runs/regular.yaml", EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	// Select two reviewed independent groups from distinct source files.
	var selected = cfg.Groups[:0:0]
	for _, g := range cfg.Groups {
		source := cfg.GroupSources[g.ID]
		if source.EnvironmentProfile == "single.no-cache.stage-on" || source.EnvironmentProfile == "dual.no-cache.stage-on" {
			selected = append(selected, g)
		}
	}
	if len(selected) != 2 {
		t.Fatalf("expected two source groups, got %d", len(selected))
	}
	cfg.Groups = selected
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	go func() {
		for i := 0; i < 2; i++ {
			select {
			case <-entered:
			case <-ctx.Done():
				close(release)
				return
			}
		}
		close(release)
	}()
	out, peak := scheduleGroups(ctx, cfg.GroupJobs, makeGroupTasks(cfg), func(ctx context.Context, _ environment.GroupSpec) report.Report {
		entered <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
		}
		return report.Report{}
	})
	if ctx.Err() != nil || peak != 2 || len(out) != 2 {
		t.Fatalf("groups did not overlap: peak=%d err=%v", peak, ctx.Err())
	}
}

func TestRunFileUsesOneRunAndOneEnvironmentLease(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "multi-run-test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	root := t.TempDir()
	source, err := filepath.Abs("testdata/resource-concurrency/cache.yaml")
	if err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, "run.yaml")
	body := fmt.Sprintf("version: 1\nselections:\n  - {config: %q, suite: pilot}\nrun: {output: %q, timeout: 10s, group_jobs: 2}\n", source, filepath.Join(root, "out"))
	if err := os.WriteFile(manifest, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	e := Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
		return &fakeCacheController{ev: cachegroup.SessionEvidence{SessionID: ID(), GroupName: ID()}}, nil
	}}
	r, err := e.Run(context.Background(), Options{AllowProcessFault: true, RunFile: manifest, EnvironmentPath: "testdata/resource-concurrency/environment.yaml"})
	if err != nil || !r.Passed() || !r.SuiteComplete || len(r.Groups) != 2 || r.EnvironmentLock == nil || r.EnvironmentLock.Status != "ready" || r.Environment["group_sources"] == "" {
		t.Fatalf("run failed: err=%v passed=%v complete=%v groups=%d lock=%+v errors=%v", err, r.Passed(), r.SuiteComplete, len(r.Groups), r.EnvironmentLock, r.Errors)
	}
}
