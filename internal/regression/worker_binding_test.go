package regression

import (
	"errors"
	"testing"

	"dingofs-test/internal/config"
)

func TestWorkerBindingResolution(t *testing.T) {
	const path = "../../configs/environments/40-dingofs.yaml"
	base, err := readInventory(path)
	if err != nil {
		t.Fatal(err)
	}
	res := &config.WorkerResources{Clients: []string{"client1", "client2"}, Bindings: []string{"shared"}}
	for _, bad := range []route{
		{Worker: "client-control", Controller: "node40", Resources: res},
		{Worker: "client-control", UseMain: true},
		{Worker: "client-control"},
		{Worker: "../bad", Resources: res},
	} {
		if err := bad.resolve(base, "", path); err == nil {
			t.Fatal("accepted invalid worker combination")
		}
	}
	r := route{Worker: "client-control", Resources: res}
	if err := r.resolve(base, "", path); err != nil || r.Controller != "node40" || len(r.snapshot) == 0 {
		t.Fatalf("logical worker resolution: %s %v", r.Controller, err)
	}
	gap := route{Worker: "missing-role", Resources: res}
	var missing config.ResourceGap
	if err := gap.resolve(base, "", path); !errors.As(err, &missing) {
		t.Fatalf("missing role should be a capability gap: %v", err)
	}
}
