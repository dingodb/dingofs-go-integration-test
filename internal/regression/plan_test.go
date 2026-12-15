package regression

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
)

func TestFullPlan(t *testing.T) {
	p, err := Build(context.Background(), "../../configs/runs/full.yaml", "../../configs/environments/40-dingostore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if p.Unique != len(cases.Definitions()) || p.Unsupported != 7 || p.Tasks != 274 {
		t.Fatalf("unique=%d tasks=%d blocked=%d", p.Unique, p.Tasks, p.Unsupported)
	}
	var fault, control, disk int
	for _, b := range p.Batches {
		if b.Fault {
			fault += len(b.Tasks)
		}
		if b.DiskFixture {
			disk += len(b.Tasks)
		}
		if b.Control && b.Tasks[0].Unsupported == "" {
			control += len(b.Tasks)
		}
	}
	if p.Pairs != 250 || len(p.Batches) != 33 || fault != 25 || control != 3 || disk != 2 {
		t.Fatalf("unexpected plan: %d pairs, %d batches, grants fault=%d, control=%d, disk=%d", p.Pairs, len(p.Batches), fault, control, disk)
	}
}

func TestWorkerInputs(t *testing.T) {
	p, err := Build(t.Context(), "../../configs/runs/full.yaml", "../../configs/environments/40-dingostore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := State{Plan: p}
	for _, b := range p.Batches {
		if b.Controller == "" {
			continue
		}
		w, err := s.payload(b, b.options(), "test")
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		for name, data := range w.Files {
			if bytes.Contains(data, []byte("ssh_password")) || strings.Contains(name, "40-dingostore.yaml") {
				t.Fatal("controller inventory forwarded")
			}
			dest := filepath.Join(dir, name)
			if err = os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(dest, data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		local := Batch{Suite: b.Suite, Config: filepath.Join(dir, w.Config), target: route{Environment: filepath.Join(dir, w.Environment)}}
		if err = local.compile(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(local.Tasks, b.Tasks) {
			t.Fatal("worker task identities changed")
		}
	}
}

func TestPermissionFollowsBoundDiskFixture(t *testing.T) {
	raw, err := os.ReadFile("../../configs/suites/managed/cache-capacity.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// A normally unprivileged single-member case can be assigned a disk layout
	// that creates a loop device. Permissions follow that resource, not the ID.
	path := filepath.Join(t.TempDir(), "capacity.yaml")
	suite := strings.ReplaceAll(string(raw), "cache_node.free_space_threshold_10pct", "cache_node.multi_cache_dirs_initialization")
	if err = os.WriteFile(path, []byte(suite), 0600); err != nil {
		t.Fatal(err)
	}
	b := Batch{Config: path, Suite: "privileged-integration", Profile: "threshold-10pct", target: route{Environment: "../../configs/environments/40-dingostore-capacity-local.yaml"}}
	if err = b.compile(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !b.DiskFixture || len(b.Tasks) != 1 || b.Tasks[0].Case != "cache_node.multi_cache_dirs_initialization" {
		t.Fatal("bound fixture missing from authorization check")
	}
}
