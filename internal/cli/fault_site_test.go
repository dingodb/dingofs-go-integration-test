package cli

import (
	"context"
	"errors"
	"testing"

	"dingofs-test/internal/config"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/fault/external"
)

func TestFaultSiteUsesOrdinaryCoordinator(t *testing.T) {
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	site := faultSiteSpec()
	if site.Location() != "ssh://rocky@10.220.70.36:22" || site.Remote.Migration != "" {
		t.Fatal(site.Location())
	}
	for _, id := range []string{"79-rocky", "79-rocky-tikv"} {
		s, err := config.EnvironmentAccess("../../configs/environments/" + id + ".yaml")
		if err != nil || s.Location() != site.Location() || envlock.SiteID(s.ID) != envlock.SiteID(site.ID) {
			t.Fatal(id, err)
		}
	}
}

func TestFaultSiteMutualExclusion(t *testing.T) {
	ctx := t.Context()
	site := envlock.Spec{ID: "79-rocky", Directory: t.TempDir()}
	owner := envlock.Owner{RunID: "ordinary", Action: "run"}
	for _, id := range []string{"79-rocky", "79-rocky-tikv"} {
		ordinary := site
		ordinary.ID = id
		l, err := envlock.AcquireShared(ctx, ordinary, owner, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, op := range []string{"run", "baseline", "recover", "precheck"} {
			err = withFaultSite(ctx, site, op, "", nil, func(context.Context) error { t.Fatal("fault admitted"); return nil })
			if !errors.Is(err, envlock.ErrBusy) {
				t.Fatal(op, err)
			}
		}
		if err = l.Close(true, ""); err != nil {
			t.Fatal(err)
		}
		err = withFaultSite(ctx, site, "run", "", nil, func(ctx context.Context) error {
			if _, err := envlock.Acquire(ctx, ordinary, owner, nil); !errors.Is(err, envlock.ErrBusy) {
				t.Fatal(err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestFaultSiteQuarantine(t *testing.T) {
	ctx := t.Context()
	site := envlock.Spec{ID: "79-rocky", Directory: t.TempDir()}
	state := external.State{OwnerRunID: "pending", Pending: "/pending"}
	status := func(context.Context) (external.State, error) { return state, nil }
	err := withFaultSite(ctx, site, "run", "", status, func(context.Context) error { return errors.New("unconfirmed") })
	if err == nil {
		t.Fatal("lost error")
	}
	if _, err = envlock.Acquire(ctx, site, envlock.Owner{RunID: "normal"}, nil); !errors.Is(err, envlock.ErrRecovery) {
		t.Fatal(err)
	}
	err = withFaultSite(ctx, site, "recover", "wrong", status, func(context.Context) error { t.Fatal("wrong recovery"); return nil })
	if !errors.Is(err, envlock.ErrRecovery) {
		t.Fatal(err)
	}
	err = withFaultSite(ctx, site, "recover", "pending", status, func(context.Context) error { state = external.State{}; return nil })
	if err != nil {
		t.Fatal(err)
	}
	if s, e := envlock.Status(site); e != nil || s.Status != "ready" {
		t.Fatal(s, e)
	}
}
