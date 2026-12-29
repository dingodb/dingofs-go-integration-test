package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"time"
)

// Mount IDs may be reused after unmount; require a new process and path on the same filesystem.
func validateSingleRemount(a, b environment.Resource) error {
	if !a.Owned || !b.Owned || a.MountID == 0 || b.MountID == 0 || a.PID == 0 || b.PID == 0 || a.Path == "" || b.Path == "" || a.Path == b.Path || a.Identity.Source == "" || a.Identity.Source != b.Identity.Source || a.Identity.Root != b.Identity.Root || a.HostID == "" || a.HostID != b.HostID || a.StartToken == "" || b.StartToken == "" || a.StartToken == b.StartToken || a.CacheGroup == "" || a.CacheGroup != b.CacheGroup {
		return fmt.Errorf("single remount identity or group binding invalid")
	}
	return nil
}

func runJointNormalCase(ctx context.Context, helper string, endpoint executor.RemoteEndpoint, spec executor.StartSpec, testCase cases.Case, seed uint64, session *environment.Session, resource environment.Resource) (result report.CaseResult, events []executor.Event, cleanupErr error) {
	ledger, _ := check.New(testCase.Spec)
	ctx, journal, journalErr := newStepJournal(ctx, spec, testCase, ledger)
	dispatched := false
	var phases []cachepath.JointPhaseEvidence
	var nodeReads []cachegroup.NodeReadEvidence
	var usage []cachegroup.DiskUsageSnapshot
	var bindings []report.CacheBindingEvidence
	c := attachControlContext(ctx, &cases.CaseContext{Checks: ledger, Seed: seed, JointPhases: &phases, NodeReads: &nodeReads, CacheUsage: &usage, CacheBindings: &bindings})
	// The registered handler binds parameters on a copied CaseContext.
	// Allocate before that copy so both runner and handler retain evidence.
	if testCase.ID == "cache.joint_remote_expire_refill" {
		c.ClearEvidence = &cachepath.CacheClearEvidence{}
	}
	if testCase.Execution.JointMode == cachepath.JointWriteback {
		c.ServerFlush = &cachegroup.FlushEvidence{}
	}
	finish := func(err error) report.CaseResult {
		r := ledger.Finish()
		addCaseMetadata(&r, testCase)
		r.ID = testCase.ID
		r.InstanceID = spec.InstanceID
		r.SessionID = spec.SessionID
		r.JointPhases = phases
		r.CacheClear = c.ClearEvidence
		r.NodeReads = nodeReads
		r.CacheUsage = usage
		r.CacheBindings = bindings
		r.ServerFlush = c.ServerFlush
		r = applyCaseError(r, err)
		journal.finish(ctx, &r, dispatched)
		return r
	}
	if journalErr != nil {
		return finish(journalErr), nil, nil
	}
	if c.CacheControl == nil || session == nil {
		return finish(fmt.Errorf("joint managed session unavailable")), nil, nil
	}
	binding, err := jointBinding(c.CacheControl.Evidence().GroupName, resource)
	bindings = append(bindings, binding)
	if err != nil {
		return finish(err), nil, nil
	}
	active, err := executor.StartOnEndpoint(ctx, helper, endpoint, spec)
	if err != nil {
		return finish(err), nil, err
	}
	c.Client, c.Cache = active, active
	c.WriterMetadata, c.ReaderMetadata, c.WriterMutation = active, active, active
	c.SingleRemount = func(ctx context.Context, name string, expected []byte) (cases.Client, cases.CacheClient, error) {
		token := ID()
		marker, e := active.WriteFileSyncOpen(ctx, ".owner", []byte(token))
		if e != nil || marker.Errno != 0 || marker.Bytes != int64(len(token)) {
			return nil, nil, fmt.Errorf("remount marker write failed: %v errno=%d", e, marker.Errno)
		}
		op, e := active.ReleaseFile(ctx)
		if e != nil || op.Errno != 0 {
			return nil, nil, fmt.Errorf("remount marker release failed: %v", e)
		}
		active.Retain()
		clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		e = active.Close(clean)
		cancel()
		events = append(events, active.Events()...)
		if e != nil {
			session.HoldCleanup(e)
			return nil, nil, e
		}
		active = nil
		if e = session.Restart(ctx); e != nil {
			session.HoldCleanup(e)
			return nil, nil, e
		}
		resources := session.Resources()
		if len(resources) != 1 {
			e = fmt.Errorf("single remount returned %d resources", len(resources))
			session.HoldCleanup(e)
			return nil, nil, e
		}
		replacement := resources[0]
		if e = validateSingleRemount(resource, replacement); e != nil {
			session.HoldCleanup(e)
			return nil, nil, e
		}
		bound, e := jointBinding(c.CacheControl.Evidence().GroupName, replacement)
		bindings = append(bindings, bound)
		if e != nil {
			session.HoldCleanup(e)
			return nil, nil, e
		}
		spec.Mount, spec.ExpectedMountID, spec.ExpectedIdentity = replacement.Path, replacement.MountID, &replacement.Identity
		spec.Reclaim, spec.ReclaimToken = true, token
		setReclaimExpected(&spec, name, expected)
		active, e = executor.StartOnEndpoint(ctx, helper, endpoint, spec)
		if e != nil {
			session.HoldCleanup(e)
			return nil, nil, e
		}
		resource = replacement
		return active, active, nil
	}
	dispatched = true
	err = testCase.Run(ctx, c)
	if active != nil {
		if err != nil {
			active.Retain()
		}
		clean, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cleanupErr = active.Close(clean)
		cancel()
		events = append(events, active.Events()...)
	}
	if cleanupErr != nil {
		session.HoldCleanup(cleanupErr)
	}
	return finish(err), events, errors.Join(cleanupErr, session.UnsafeReason())
}
