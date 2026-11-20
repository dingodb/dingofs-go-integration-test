package preparation

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Re-exec a real subprocess to exercise stdin/stdout and exit failures.
func TestAdapterProcess(t *testing.T) {
	if os.Getenv("DINGO_TEST_ADAPTER") != "1" {
		return
	}
	var q Request
	if err := json.NewDecoder(os.Stdin).Decode(&q); err != nil {
		os.Exit(4)
	}
	dir := os.Getenv("DINGO_TEST_ADAPTER_DIR")
	f, _ := os.OpenFile(filepath.Join(dir, "actions"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	f.WriteString(q.Action + "\n")
	f.Close()
	mode := os.Getenv("DINGO_TEST_ADAPTER_MODE")
	if mode == "timeout" {
		time.Sleep(5 * time.Second)
		os.Exit(1)
	}
	if q.Action == "upgrade" {
		os.WriteFile(filepath.Join(dir, "updated"), []byte("yes"), 0600)
		if mode == "fail" {
			os.Exit(7)
		}
	}
	_, err := os.Stat(filepath.Join(dir, "updated"))
	updated := err == nil
	r := Observation{Version: 1, ClusterID: q.ClusterID}
	for _, c := range q.Components {
		v, token := "old", "process-old"
		if updated {
			v, token = c.TargetVersion, "process-new"
		}
		if mode == "stale" {
			token = "process-old"
		}
		r.Components = append(r.Components, ComponentState{ID: c.ID, Version: v, Healthy: true, State: c.ClientState, RuntimeID: token, Host: c.Host, Binary: c.Binary, Mount: c.Mount})
	}
	if mode == "missing" {
		r.Components = r.Components[:1]
	}
	if mode == "wrong-cluster" {
		r.ClusterID = "other"
	}
	if mode == "unhealthy" {
		r.Components[0].Healthy = false
	}
	if mode == "wrong-version" && updated {
		r.Components[0].Version = "old"
	}
	json.NewEncoder(os.Stdout).Encode(r)
	os.Exit(0)
}
func testSpec(t *testing.T, mode string) (Spec, string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("DINGO_TEST_ADAPTER", "1")
	t.Setenv("DINGO_TEST_ADAPTER_DIR", dir)
	t.Setenv("DINGO_TEST_ADAPTER_MODE", mode)
	return Spec{ClusterID: "test", Adapter: []string{os.Args[0], "-test.run=^TestAdapterProcess$"}, Timeout: "2s", Components: []Component{
		{ID: "server-1", Kind: "server", TargetVersion: "new"}, {ID: "cache-1", Kind: "cache", TargetVersion: "new"}, {ID: "client-1", Kind: "client", TargetVersion: "new", ClientState: "running", Mount: "/mnt/fs"},
	}}, dir
}
func TestKeepNeverUpgrades(t *testing.T) {
	s, d := testSpec(t, "")
	e, err := Execute(context.Background(), s, false)
	if err != nil || e.Status != "READY" || e.Before == nil || e.After != nil {
		t.Fatalf("%+v %v", e, err)
	}
	b, _ := os.ReadFile(filepath.Join(d, "actions"))
	if string(b) != "inspect\n" {
		t.Fatal(string(b))
	}
}
func TestUpgradeVerifiesAllComponents(t *testing.T) {
	s, d := testSpec(t, "")
	e, err := Execute(context.Background(), s, true)
	if err != nil || e.Status != "READY" || e.After == nil || e.After.Components[2].Version != "new" {
		t.Fatalf("%+v %v", e, err)
	}
	b, _ := os.ReadFile(filepath.Join(d, "actions"))
	if string(b) != "inspect\nupgrade\ninspect\n" {
		t.Fatal(string(b))
	}
}
func TestPreparationBlocksIncompleteOrWrongEvidence(t *testing.T) {
	for _, mode := range []string{"missing", "wrong-cluster", "unhealthy", "stale", "wrong-version", "fail", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := testSpec(t, mode)
			if mode == "timeout" {
				s.Timeout = "30ms"
			}
			e, err := Execute(context.Background(), s, true)
			if err == nil || e.Status != "ERROR" {
				t.Fatalf("%+v %v", e, err)
			}
			if mode == "fail" && e.After == nil {
				t.Fatal("partial upgrade observation lost")
			}
		})
	}
}
func TestSpecRequiresExplicitInventory(t *testing.T) {
	s, _ := testSpec(t, "")
	s.Components = append(s.Components, s.Components[0])
	if s.Validate() == nil {
		t.Fatal("duplicate accepted")
	}
	s, _ = testSpec(t, "")
	s.Components[2].ClientState = ""
	if s.Validate() == nil {
		t.Fatal("ambiguous client accepted")
	}
	s, _ = testSpec(t, "")
	s.Adapter[0] = "relative"
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "absolute") {
		t.Fatal(err)
	}
}

func TestAdapterBackgroundChildCannotOutliveFailedProtocol(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "residual")
	adapter := filepath.Join(dir, "adapter")
	// The leader exits while its child retains stdout. WaitDelay alone closes
	// pipes but does not stop that child from continuing an environment change.
	script := "#!/bin/sh\n(sleep 2; echo unsafe > '" + marker + "') &\nexit 1\n"
	if err := os.WriteFile(adapter, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	s := Spec{ClusterID: "qa", Adapter: []string{adapter}, Timeout: "5s", Components: []Component{{ID: "server", Kind: "server", TargetVersion: "v2"}}}
	if _, err := Execute(context.Background(), s, false); err == nil {
		t.Fatal("failed adapter accepted")
	}
	time.Sleep(1500 * time.Millisecond)
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("background child survived adapter completion")
	}
}

func TestObservationMustMatchClientLocation(t *testing.T) {
	s, _ := testSpec(t, "")
	s.Components[2].Mount = "/mnt/expected"
	o := &Observation{Version: 1, ClusterID: s.ClusterID}
	for _, c := range s.Components {
		o.Components = append(o.Components, ComponentState{ID: c.ID, Version: "new", Healthy: true, State: c.ClientState, RuntimeID: "p", Mount: "/mnt/other"})
	}
	if err := verify(s, o, true); err == nil {
		t.Fatal("wrong mount accepted")
	}
}

func TestCancellationAllowsAdapterToReapIndependentCommands(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "terminated")
	adapter := filepath.Join(dir, "adapter")
	script := "#!/bin/sh\ntrap 'echo done > \"" + marker + "\"; exit 2' TERM\nwhile :; do sleep 1; done\n"
	if err := os.WriteFile(adapter, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	s := Spec{ClusterID: "qa", Adapter: []string{adapter}, Timeout: "100ms", Components: []Component{{ID: "mds", Kind: "server", TargetVersion: "v2"}}}
	if _, err := Execute(context.Background(), s, false); err == nil {
		t.Fatal("timeout accepted")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("adapter was killed before its cancellation cleanup could run", err)
	}
}
