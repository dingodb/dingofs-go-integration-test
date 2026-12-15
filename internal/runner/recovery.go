package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"

	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/portlease"
	"dingofs-test/internal/report"
)

// An entry is recoverable only between a successful health check for all roles
// and cleanup. A transition that can create a new client first persists a fence.
type recoveryGroup struct {
	Slot    string                `json:"slot"`
	Session string                `json:"session"`
	State   string                `json:"state"`
	Clients []dingofs.ClientClaim `json:"clients,omitempty"`
}
type recoveryInventory struct {
	Version   int                      `json:"version"`
	Run       string                   `json:"run_id"`
	Runner    string                   `json:"runner_sha256"`
	Selection string                   `json:"selection_digest"`
	Groups    map[string]recoveryGroup `json:"groups"`
}
type recoveryKey struct{}
type recoveryTracker struct {
	mu         sync.Mutex
	inventory  recoveryInventory
	candidates map[[2]string]environment.GroupSpec
	lease      *envlock.Lease
	cancel     context.CancelFunc
	err        error
	reconcile  func(context.Context, executor.RemoteEndpoint, dingofs.ClientRecovery) error
}

func trackerFrom(ctx context.Context) *recoveryTracker {
	t, _ := ctx.Value(recoveryKey{}).(*recoveryTracker)
	return t
}

func (e Engine) newTracker(o Options, cfg environment.Config, run, sha string) (*recoveryTracker, error) {
	if !o.AutoRecover {
		return nil, nil
	}
	if o.Upgrade || o.AllowFilesystemControl || o.AllowDiskFixture || o.AllowProcessFault || o.ResumeTasks != nil ||
		o.FailedFrom != "" || o.SequenceSource.Path != "" || e.DriverFactory != nil || cfg.PriorReport != nil ||
		len(cfg.SelectionDigest) != 64 || len(sha) != 64 || !validInstanceID(run) {
		return nil, fmt.Errorf("--auto-recover requires an ordinary managed run without upgrades, control, faults or replay")
	}
	t := &recoveryTracker{
		inventory:  recoveryInventory{1, run, sha, cfg.SelectionDigest, map[string]recoveryGroup{}},
		candidates: map[[2]string]environment.GroupSpec{}, reconcile: dingofs.ReconcileClient,
	}
	for _, task := range makeGroupTasks(cfg) {
		for _, candidate := range task.Candidates {
			g := candidate.Spec
			if g.Mode != "managed" || len(g.Clients) == 0 || g.MutableTestFilesystem || g.FilesystemLifecycle == nil || g.FilesystemLifecycle.Mode != "existing" {
				return nil, fmt.Errorf("--auto-recover requires managed clients on an existing filesystem (group %s)", g.ID)
			}
			for _, cache := range g.CacheResources {
				if cache.Request.Mode != "borrowed" {
					return nil, fmt.Errorf("--auto-recover excludes managed cache resources (%s)", g.ID)
				}
			}
			for _, c := range g.Clients {
				if len(c.PortRange) != 2 || c.Subdir != "" || c.SubdirSourceRole != "" {
					return nil, fmt.Errorf("--auto-recover requires dynamic ports and full mounts (%s/%s)", g.ID, c.Role)
				}
			}
			key := [2]string{g.ID, g.SlotID}
			if _, exists := t.candidates[key]; exists {
				return nil, fmt.Errorf("ambiguous recovery slot %s/%s", g.ID, g.SlotID)
			}
			t.candidates[key] = g
		}
	}
	return t, nil
}

// Serialize transitions across concurrently scheduled groups. Stop dispatch on
// any checkpoint failure. Nothing may start from a failed preparing transition.
func (t *recoveryTracker) update(fn func(map[string]recoveryGroup) error) error {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return t.err
	}
	err := fn(t.inventory.Groups)
	if err == nil {
		err = t.lease.SetInventory(t.inventory)
	}
	if err != nil {
		t.err = fmt.Errorf("persist recovery checkpoint: %w", err)
		t.cancel()
	}
	return t.err
}
func (t *recoveryTracker) preparing(g environment.GroupSpec) error {
	return t.update(func(groups map[string]recoveryGroup) error {
		groups[g.ID] = recoveryGroup{Slot: g.SlotID, Session: g.SessionID, State: "preparing"}
		return nil
	})
}
func (t *recoveryTracker) ready(g environment.GroupSpec, resources []environment.Resource, leases []*executor.PortLease) error {
	return t.update(func(groups map[string]recoveryGroup) error {
		entry := groups[g.ID]
		if entry.State != "preparing" || entry.Session != g.SessionID || len(resources) != len(g.Clients) {
			return fmt.Errorf("incomplete session for %s", g.ID)
		}
		original := t.candidates[[2]string{g.ID, g.SlotID}]
		original.RunID, original.SessionID = g.RunID, g.SessionID
		for i, spec := range g.Clients {
			var proof portlease.Proof
			for _, l := range leases {
				if l.Host == spec.Host && l.Ports[spec.Role] == spec.DummyServerPort {
					proof = l.Proofs[spec.Role]
				}
			}
			n := slices.IndexFunc(resources, func(r environment.Resource) bool { return r.Role == spec.Role })
			if n < 0 || i >= len(original.Clients) {
				return fmt.Errorf("untracked role %s", spec.Role)
			}
			claim, err := dingofs.CaptureClaim(spec, resources[n], proof)
			if err != nil {
				return err
			}
			if _, err = dingofs.RecoveryTarget(original, original.Clients[i], claim); err != nil {
				return err
			}
			entry.Clients = append(entry.Clients, claim)
		}
		entry.State = "ready"
		groups[g.ID] = entry
		return nil
	})
}

// Fence uncertain worker cleanup immediately, including while collecting logs.
func (t *recoveryTracker) unsafe(id string) {
	_ = t.update(func(groups map[string]recoveryGroup) error {
		entry := groups[id]
		entry.State = "unsafe"
		groups[id] = entry
		return nil
	})
}

// A clean shutdown needs no later action. For a timeout, retain the complete
// proofs so the next owner can independently check and retire port records.
// All other quarantine causes remain manual.
func (t *recoveryTracker) finish(g environment.GroupSpec, r report.Report) {
	_ = t.update(func(groups map[string]recoveryGroup) error {
		entry := groups[g.ID]
		if len(r.Groups) == 1 && r.Groups[0].SessionID == entry.Session {
			if environmentReusable(r) {
				delete(groups, g.ID)
				return nil
			}
			if entry.State == "ready" && recoverableTimeout(r) {
				return nil
			}
		}
		entry.State = "unsafe"
		groups[g.ID] = entry
		return nil
	})
}

func recoverableTimeout(r report.Report) bool {
	group := r.Groups[0]
	n := group.ClientLifecycle
	if group.State != "Quarantined" || len(r.CleanupErrors)+len(r.Errors)+len(group.Errors) > 0 || n == nil ||
		n.Started == 0 || n.Started != n.Released || n.ReadyMounts != n.ReleasedMounts || n.ReadyMounts != n.Started {
		return false
	}
	timeout := false
	for _, c := range r.Cases {
		switch c.Status {
		case report.Timeout, report.CancelledStatus:
			timeout = true
		case report.Skip, report.Pass, report.Fail:
		default:
			return false
		}
	}
	return timeout
}

func (t *recoveryTracker) verify(ctx context.Context, owner envlock.Owner, raw json.RawMessage) error {
	var old recoveryInventory
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&old); err != nil {
		return err
	}
	if old.Version != 1 || old.Run != owner.RunID || !validInstanceID(old.Run) || old.Groups == nil ||
		old.Runner != t.inventory.Runner || old.Selection != t.inventory.Selection {
		return fmt.Errorf("previous run, runner binary or resolved selection differs")
	}
	type action struct {
		endpoint executor.RemoteEndpoint
		request  dingofs.ClientRecovery
	}
	var actions []action
	for id, entry := range old.Groups {
		g, ok := t.candidates[[2]string{id, entry.Slot}]
		if !ok || entry.State != "ready" || !validInstanceID(entry.Session) || len(entry.Clients) != len(g.Clients) {
			return fmt.Errorf("group %s has unverified resources (stage %s)", id, entry.State)
		}
		g.RunID, g.SessionID = old.Run, entry.Session
		for i, c := range g.Clients {
			q, err := dingofs.RecoveryTarget(g, c, entry.Clients[i])
			if err != nil {
				return fmt.Errorf("%s/%s: %w", id, c.Role, err)
			}
			actions = append(actions, action{remoteEndpoint(g, c), q})
		}
	}
	// Every host passes inspection before the first unmount. Every client
	// must be gone before the first reservation can be retired.
	for _, phase := range []string{"inspect", "stop", "release"} {
		for _, a := range actions {
			if err := ctx.Err(); err != nil {
				return err
			}
			a.request.Phase = phase
			if err := t.reconcile(ctx, a.endpoint, a.request); err != nil {
				return fmt.Errorf("%s session=%s role=%s port=%d: %w", phase, a.request.Session, a.request.Claim.Role, a.request.Claim.Port, err)
			}
		}
	}
	return nil
}
