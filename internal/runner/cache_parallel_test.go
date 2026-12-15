package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPureCachePilotOverlapsIndependentGroupsAndClosesEveryCase(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	root := filepath.Join("testdata", "resource-concurrency")
	entered, release := make(chan string, 4), make(chan struct{})
	var mu sync.Mutex
	var sessions []*fakeCacheController
	e := Engine{CacheFactory: func(ctx context.Context, o cachegroup.SessionOptions) (cachegroup.Controller, error) {
		entered <- o.Pool.Name
		select {
		case <-release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		f := &fakeCacheController{ev: cachegroup.SessionEvidence{SessionID: ID(), GroupName: ID()}}
		mu.Lock()
		sessions = append(sessions, f)
		mu.Unlock()
		return f, nil
	}}
	gate := make(chan bool, 1)
	go func() {
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		seen := map[string]bool{}
		for len(seen) < 2 {
			select {
			case name := <-entered:
				seen[name] = true
			case <-timer.C:
				close(release)
				gate <- false
				return
			}
		}
		close(release)
		gate <- true
	}()
	// YAML output is overridden with a private copy, not by modifying the checked-in fixture.
	body, err := os.ReadFile(filepath.Join(root, "cache.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(t.TempDir(), "cache.yaml")
	body = []byte(strings.Replace(string(body), "run:\n", fmt.Sprintf("run:\n  output: %q\n", t.TempDir()), 1))
	if err := os.WriteFile(configPath, body, 0600); err != nil {
		t.Fatal(err)
	}
	opts := Options{AllowProcessFault: true, ConfigPath: configPath, EnvironmentPath: filepath.Join(root, "environment.yaml"), SuiteName: "pilot", Timeout: 10 * time.Second}
	r, err := e.Run(context.Background(), opts)
	if !<-gate {
		t.Fatal("independent cache preparations did not overlap")
	}
	if err != nil || !r.SuiteComplete || !r.Passed() || r.PeakGroupJobs != 2 {
		t.Fatalf("report=%+v err=%v", r, err)
	}
	index := readProgress(t, r.Environment["output"])
	if !index.Final || len(index.Tasks) != 4 {
		t.Fatal("cache progress missing")
	}
	for i, task := range index.Tasks {
		if task.Session != r.Cases[i].SessionID || task.State != "recorded" || task.Observed != r.Cases[i].Status {
			t.Fatal(task)
		}
	}
	if len(sessions) != 4 || len(r.Cases) != 4 {
		t.Fatalf("case sessions=%d cases=%d", len(sessions), len(r.Cases))
	}
	ids := map[string]bool{}
	for _, s := range sessions {
		if !s.closed || ids[s.ev.SessionID] {
			t.Fatal("case session reused or left open")
		}
		ids[s.ev.SessionID] = true
	}
	for _, g := range r.Groups {
		if g.PrepareCount != 2 || g.CloseCount != 2 || g.Scheduling == nil || len(g.Scheduling.ResourceClaims) == 0 {
			t.Fatalf("missing lifecycle/scheduling evidence: %+v", g)
		}
	}
}
