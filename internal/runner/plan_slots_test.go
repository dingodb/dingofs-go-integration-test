package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func slotPlanOptions(t *testing.T) Options {
	t.Helper()
	p := filepath.Join(t.TempDir(), "suite.yaml")
	if err := os.WriteFile(p, []byte("version: 3\ngroups:\n  selected:\n    client_slots: [a,b]\n    clients: {client1: {}}\n    cases: [fs.smoke]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return Options{ConfigPath: p, GroupName: "selected"}
}
func TestPlanRejectsLegacySlots(t *testing.T) {
	p, err := Plan(context.Background(), slotPlanOptions(t))
	if err == nil || !strings.Contains(err.Error(), "client_slots") || len(p.Items) != 0 {
		t.Fatalf("%+v %v", p, err)
	}
}
