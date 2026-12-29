package runner

import (
	"slices"
	"strconv"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func ctoReaderProof(inode, dentry, chunk int) environment.Resource {
	return environment.Resource{PID: 71, StartToken: "reader", Launch: &executor.LaunchProof{PID: 71, Token: "reader", Observed: map[string]string{
		cases.InodeTTLFlag: strconv.Itoa(inode), cases.DentryTTLFlag: strconv.Itoa(dentry), cases.ChunkTTLFlag: strconv.Itoa(chunk),
		"fuse_attr_cache_timeout_s": "0", "fuse_entry_cache_timeout_s": "0",
	}}}
}

func TestCTOReaderPolicyMatrix(t *testing.T) {
	g := environment.GroupSpec{Mode: "managed"}
	client := environment.ClientSpec{Role: "client2"}
	for _, tc := range []struct {
		id      string
		updated bool
	}{
		{"data.close_to_open_visibility", false},
		{"data.close_to_open_overwrite_visibility", true},
		{"data.close_to_open_shrink_visibility", true},
		{"data.close_to_open_extend_visibility", true},
		{"data.close_to_open_append_visibility", true},
		{"data.close_to_open_chunk_visibility", true},
		{"data.overwrite_reopen_visibility", true},
	} {
		test, ok := cases.Lookup(tc.id)
		if !ok || test.Definition.Publication == nil {
			t.Fatal(tc.id)
		}
		for _, mode := range []string{ctoAuto, ctoStrict} {
			for _, topology := range []cases.ClientMode{cases.SameMountCTO, cases.WriterReader} {
				test.Execution.Clients.Mode = topology
				for _, ttl := range []int{0, 10} {
					p, err := resolveReaderPolicy(t.Context(), Options{CTOMode: mode}, test, g, client, ctoReaderProof(ttl, ttl, ttl))
					want := 0
					if mode == ctoAuto && topology == cases.WriterReader && ttl > 0 && tc.updated {
						want = 11
					}
					if err != nil || p.cto.Mode != mode || p.cto.WindowS != want || p.diagnose {
						t.Fatalf("%s %s %s ttl=%d want=%d got=%+v err=%v", tc.id, mode, topology, ttl, want, p, err)
					}
				}
			}
		}
	}
}
func TestCTOReaderEvidence(t *testing.T) {
	g := environment.GroupSpec{Mode: "managed"}
	client := environment.ClientSpec{Role: "client2"}
	test, _ := cases.Lookup("data.close_to_open_append_visibility")
	resolve := func(r environment.Resource) (*readerPolicy, error) {
		return resolveReaderPolicy(t.Context(), Options{CTOMode: ctoAuto}, test, g, client, r)
	}
	for _, v := range [][4]int{{5, 12, 10, 13}, {20, 10, 10, 20}, {0, 0, 8, 9}, {0, 0, 0, 0}} {
		p, err := resolve(ctoReaderProof(v[0], v[1], v[2]))
		if err != nil || p.cto.WindowS != v[3] || len(p.boundaries) != 3 || p.boundaries[0].Source != "launch" {
			t.Fatalf("%v got %+v %v", v, p, err)
		}
	}
	for _, fault := range []string{"token", "pid", "missing", "bad", "fuse"} {
		r := ctoReaderProof(5, 12, 10)
		switch fault {
		case "token":
			r.StartToken = "changed"
		case "pid":
			r.PID++
		case "missing":
			delete(r.Launch.Observed, cases.ChunkTTLFlag)
		case "bad":
			r.Launch.Observed[cases.DentryTTLFlag] = "invalid"
		case "fuse":
			r.Launch.Observed["fuse_attr_cache_timeout_s"] = "14"
		}
		if _, err := resolve(r); err == nil {
			t.Errorf("accepted %s", fault)
		}
	}
	test.Definition.Publication.CacheLayers = []string{"inode"}
	if p, err := resolve(ctoReaderProof(5, 12, 10)); err != nil || p.cto.WindowS != 5 || len(p.boundaries) != 1 {
		t.Fatal(p, err)
	}
	test, _ = cases.Lookup("data.rename_open_fd_persistence")
	if p, err := resolve(environment.Resource{}); err != nil || p.cto != nil || len(p.boundaries) != 0 {
		t.Fatal(test.ID, p, err)
	}
	// An atomicity case can have a warm-path terminal window independent of CTO.
	test, _ = cases.Lookup("meta.rename_overwrite_atomicity")
	p, err := resolve(ctoReaderProof(5, 12, 10))
	if err != nil || p.cto != nil || len(p.boundaries) != 3 || p.boundaries[0] != cases.NewCacheBoundary("client2", cases.DentryTTLFlag, 12, "launch") {
		t.Fatal(test.ID, p, err)
	}
}
func TestCTOOptionsAndReplay(t *testing.T) {
	for _, o := range []Options{{CTOMode: "unknown"}, {CTOMode: ctoAuto, CTOExpiryControl: true}} {
		if _, err := defaults(o); err == nil {
			t.Fatalf("accepted %+v", o)
		}
	}
	strict, err := defaults(Options{ConfigPath: "matrix.yaml", SuiteName: "cto-matrix"})
	if err != nil || strict.CTOMode != ctoStrict {
		t.Fatal(strict.CTOMode, err)
	}
	auto := Options{CTOMode: ctoAuto, ConfigPath: "matrix.yaml", SuiteName: "cto-matrix"}
	args := replayPlan(auto, report.Report{Cases: []report.CaseResult{{Status: report.Fail}}})
	if !slices.Contains(args, "--cto-mode") || !slices.Contains(args, ctoAuto) {
		t.Fatal(args)
	}
}

func TestCTOScenarioSeparatesUpdatePolicies(t *testing.T) {
	g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1"}, {Role: "client2"}}}
	strict, automatic := environment.Config{}, environment.Config{CTOMode: ctoAuto}
	for _, id := range []string{"data.close_to_open_visibility", "data.close_to_open_append_visibility", "data.overwrite_reopen_visibility", "data.chunk_cache_matrix", "data.unlink_open_fd"} {
		different := id == "data.close_to_open_append_visibility" || id == "data.overwrite_reopen_visibility"
		if (scenarioID(strict, g, id) != scenarioID(automatic, g, id)) != different {
			t.Errorf("wrong strict/auto identity for %s", id)
		}
	}
	g.SameClientCTO = true
	g.Clients = g.Clients[:1]
	const id = "data.close_to_open_append_visibility"
	if scenarioID(strict, g, id) != scenarioID(automatic, g, id) {
		t.Fatal("same-client immediate checks changed identity")
	}
}
