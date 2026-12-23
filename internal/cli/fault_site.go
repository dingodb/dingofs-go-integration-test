package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"dingofs-test/internal/config"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/fault/external"
	"dingofs-test/internal/runner"
)

// The external tool uses its own checkout lock. Take the ordinary physical
// site lease first so other controllers and both 79 backends are excluded.
const faultSiteTask = "external-fault/env_79_dingofs"

func faultSiteSpec() envlock.Spec {
	return config.ResolveID(envlock.Spec{ID: "79-rocky", WaitTimeout: "0s"})
}

type faultStatus func(context.Context) (external.State, error)

func withFaultSite(ctx context.Context, s envlock.Spec, op, run string, status faultStatus, action func(context.Context) error) (err error) {
	if err = s.Validate(); err != nil {
		return err
	}
	if envlock.SiteID(s.ID) != "cluster79" {
		return fmt.Errorf("wrong fault site %q", s.ID)
	}
	owner := envlock.Owner{RunID: runner.ID(), Task: faultSiteTask, Action: "run"}
	// An interrupted fault never authorizes a normal regression to reclaim it.
	// Only the separately authorized recover command for the pending journal
	// can take over this specific lease. The tool rechecks the full journal.
	var verify envlock.Verify
	if op == "recover" && run != "" {
		verify = func(ctx context.Context, previous envlock.Owner, raw json.RawMessage) error {
			var checkpoint struct{ Fault string }
			if previous.Task != faultSiteTask || json.Unmarshal(raw, &checkpoint) != nil || checkpoint.Fault != previous.RunID {
				return fmt.Errorf("not an external fault lease")
			}
			state, e := status(ctx)
			if e != nil {
				return e
			}
			if state.OwnerRunID != run || state.Pending == "" {
				return fmt.Errorf("fault recovery does not match pending journal")
			}
			return nil
		}
	}
	lease, err := envlock.AcquireWithRecovery(ctx, s, owner, nil, verify)
	if err != nil {
		return fmt.Errorf("cluster79: %w", err)
	}
	safe := false
	defer func() {
		err = errors.Join(err, lease.Close(safe, "external fault interrupted or cleanup unconfirmed; check fault status"))
	}()
	guarded, cancel := lease.Guard(ctx)
	defer cancel()
	if err = lease.SetInventory(struct{ Fault string }{owner.RunID}); err != nil {
		return err
	}
	err = action(guarded)
	if guarded.Err() != nil {
		return errors.Join(err, guarded.Err())
	}
	safe = err == nil || op == "precheck"
	if !safe {
		state, e := status(guarded)
		safe = e == nil && state.Pending == "" && state.SharedPending == "" && len(state.Unresolved) == 0
		err = errors.Join(err, e)
	}
	return err
}
