# Twenty Normal Consistency Scenarios Implementation Plan

**Goal:** Add the twenty approved normal-operation scenarios as independently reportable cases and Managed suites, without fault injection.

**Architecture:** Reuse existing executor operations and strict first-open checks. Add normal lifecycle control for the stale-stage case and expose three independently mounted clients to applicable cases. Keep each scenario's oracle explicit in its definition and handler; distinguish cache-mode coverage from a new behavior check.

**Scope:** In priority order: writeback stale stage, generation invalidation, immediate rename, warmed small-file rename, fsync visibility, strict serial matrix, remote invalidation, remote tree rename, writeback chunk boundary, size transitions, truncate append, unlink recreate, rename replace, remote serial matrix, remote metadata matrix, readcache invalidation, readcache chunk boundary, readcache serial matrix, layered generation invalidation, no-cache size transitions.

## Review Focus

- Require evidence of a pending old stage before judging stale-stage drain behavior; otherwise report inconclusive.
- Reject a wrong first read after a completed publication; later convergence must not erase the violation.
- Preserve independent mount/cache identities for hot and cold readers.
- Keep each case's expected bytes, inode/path state, size and EOF tied to its specific operation sequence.
- Report normal unmount/restart failures as lifecycle errors, with guarded cleanup.

## Tasks

1. Add role-aware three-client execution and normal per-role unmount/restart support, with failing lifecycle tests first.
2. Add writeback version-publication core and tests for stale stage, generation invalidation, rename publication, warmed old FD, fsync visibility and strict serial matrix.
3. Add remote cache invalidation, tree rename, serial matrix and metadata matrix handlers and tests.
4. Add chunk-boundary, size-transition, truncate-append, unlink-recreate and rename-replace handlers and tests for the indicated profiles.
5. Add local readcache invalidation, boundary and serial matrix handlers and tests.
6. Add layered-cache generation handler and no-cache size-transition baseline, with tests.
7. Reuse an existing case only where its operation sequence and oracle match the approved scenario; add definitions and registrations for the remaining gaps. Add profile/group selections and generated docs. Assert all twenty scenario instances are selected in dedicated suites and no Group silently inherits a different cache mode.
8. Run focused tests, full `go test ./... -count=1`, generated-doc checks and Managed plan. Execute live suites where environment and lifecycle capabilities permit; archive raw reports and disclose unvalidated cases.

## Case Acceptance Rule

Each scenario must run a nonempty operation sequence and verify its own expected state through an independent mount. Existing cases can cover a scenario when their operation sequence and oracle already match; a YAML alias that omits the distinguishing behavior does not count.
