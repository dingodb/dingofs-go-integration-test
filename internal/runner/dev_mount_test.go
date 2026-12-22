package runner

import (
	"testing"
	"time"

	"dingofs-test/internal/config"
)

func TestDevMountProbeTimeout(t *testing.T) {
	target, err := config.NewDevMountTarget("../config/testdata/legacy/dev-selftest-attached.yaml", []config.DevMount{{Path: "/mnt/x"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		target       *config.DevTarget
		budget, want time.Duration
	}{
		{nil, time.Hour, time.Hour},
		{&config.DevTarget{}, time.Hour, time.Hour},
		{target, time.Hour, time.Minute},
		{target, time.Second, time.Second},
	} {
		o := Options{DevTarget: tc.target, Timeout: tc.budget}
		if got := o.mountProbeTimeout(); got != tc.want {
			t.Fatalf("got %v, want %v", got, tc.want)
		}
	}
}
