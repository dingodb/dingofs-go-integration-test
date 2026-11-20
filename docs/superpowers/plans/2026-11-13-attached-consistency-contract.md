# Attached Consistency Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make Attached cross-host testing declare only verifiable consistency semantics, reject unusable cross-host permissions before Cases run, and retain structured evidence explaining the tested client state.

**Architecture:** Keep Case oracles authoritative: strict close-to-open Cases remain strict and are selected by Managed suites, while the Attached 16 TiKV default selects only bounded-convergence-compatible Cases with a 15-second window. Extend the existing helper handshake and report evidence for execution identity and add a reversible two-client permission probe before group execution. Reuse the existing redacted `config_file` snapshot path for cache configuration evidence.

**Tech Stack:** Go, YAML, existing runner/helper JSON protocol, table-driven Go tests.

**Spec:** `docs/superpowers/specs/2026-11-13-attached-consistency-contract-design.md`

## Global Constraints

- Do not change DingoFS client source or cache semantics.
- Do not make strict close-to-open Cases retry stale first reads.
- Attached mode must not restart, remount, or reconfigure borrowed clients.
- Bounded convergence maximum is 60 seconds; 16 TiKV Attached uses exactly 15 seconds.
- Permission probes report failures but never repair accounts, groups, ACLs, or mount permissions.
- Evidence must not expose configuration secrets; unavailable facts are represented as unknown/omitted, never inferred as strict-CTO capability.
- Client identities remain `client1`, `client2`, `client3`; hosts do not define writer/reader roles.
- The workspace Git metadata is read-only, so implementation checkpoints do not create commits.

## Review Focus

- A strict-only Case accidentally selected by a bounded Attached group must be rejected by existing applicability checks; pin in Task 1.
- A 10-second client TTL that converges just after 10 seconds must fit the 15-second Attached window, while values over 60 seconds must fail; pin in Task 1.
- Different numeric UID/GID values with effective shared write access must pass, while EACCES must quarantine before any Case; pin in Task 4.
- A read-only cross-client Case must not be blocked by a write-only permission requirement; pin in Task 4.
- Client configuration snapshots containing credentials must remain redacted and missing snapshots must remain explicit unknown evidence; pin in Task 5.

---

### Task 1: Consistency Window and Attached Suite Boundary

**Files:**
- Modify: `internal/cases/cross_client.go`
- Modify: `internal/cases/cross_client_test.go`
- Modify: `configs/suites/attached/16-tikv.yaml`
- Modify: `internal/config/formal_suite_test.go`
- Modify: `internal/config/suite_coverage_test.go`

**Interfaces:**
- Consumes: `cases.ExecutionRequirements.ConsistencyContracts` and existing applicability validation.
- Produces: `visibilityWindow(time.Duration) (time.Duration, error)` accepting `(0, 60s]`, defaulting to 10 seconds for backward compatibility; an Attached suite containing only contract-compatible Cases at 15 seconds.

- [x] **Step 1: Write failing window tests**

Add table cases proving `visibilityWindow(15*time.Second)` and `60*time.Second` succeed, `60*time.Second+time.Nanosecond` fails with `(0, 60s]`, and zero still returns 10 seconds.

- [x] **Step 2: Run the focused test and verify failure**

Run: `go test ./internal/cases -run 'TestVisibilityWindow' -count=1`
Expected: FAIL because 15 and 60 seconds exceed the current 10-second maximum.

- [x] **Step 3: Raise only the configured upper bound**

Change `maxConsistencyWindow` to `60 * time.Second`, introduce a separate `defaultConsistencyWindow = 10 * time.Second`, and update the validation error/comment text. Do not change `visibilityProgress` or strict CTO behavior.

- [x] **Step 4: Run Case tests**

Run: `go test ./internal/cases -count=1`
Expected: PASS, including existing first-read stale CTO failures.

- [x] **Step 5: Write failing formal-suite assertions**

Assert every group selected by `tikv-cross-node` in `attached/16-tikv.yaml` has `bounded-convergence`, exactly `15s`, and every selected Case advertises that contract. Assert representative strict Case `data.close_to_open_overwrite_visibility` remains present in `managed/strict-close-to-open.yaml` and absent from the Attached default suite.

- [x] **Step 6: Update the Attached suite**

Set bounded groups to `15s`; remove strict-only groups/Cases from `tikv-cross-node` and `cross-node-file-operations`; retain only Cases whose registered contracts include `bounded-convergence`. Preserve node16/node17 client selection and ordinary mount expectations.

- [x] **Step 7: Verify formal configuration**

Run: `go test ./internal/config -run 'TestFormal|TestSuiteCoverage|Attached' -count=1`
Expected: PASS with no contract-incompatible Case selected.

### Task 2: Cache-Layer Diagnostic Classification

**Files:**
- Modify: `internal/cases/definition.go`
- Modify: `internal/cases/definition_load.go`
- Modify: `internal/cases/definition_test.go`
- Modify: relevant files under `internal/cases/definitions/{data,meta,metadata,xattr}/`
- Modify: `internal/report/markdown.go`
- Modify: `internal/report/markdown_test.go`

**Interfaces:**
- Consumes: embedded Case definition YAML.
- Produces: `CaseDefinition.CacheLayers []string` serialized as `cache_layers`; allowed values `data-page`, `inode-attr`, `dentry-namespace`, `readdir`, `xattr`, `open-fd`.

- [x] **Step 1: Write failing definition validation tests**

Test one valid ordered, duplicate-free layer list and reject unknown or duplicate values. Verify cloning does not alias the input slice.

- [x] **Step 2: Run definition tests and verify failure**

Run: `go test ./internal/cases -run 'Definition|CacheLayer' -count=1`
Expected: FAIL because `cache_layers` is not a recognized definition field.

- [x] **Step 3: Implement the schema field and validation**

Add `CacheLayers []string`, clone it in `cloneDefinition`, and validate against the six-value allowlist with no duplicates. Keep it optional for Cases unrelated to client caching.

- [x] **Step 4: Classify the cross-client consistency definitions**

Assign layers according to the operation observed: content/size to `data-page` plus `inode-attr` where stat is asserted; rename/create/unlink to `dentry-namespace`; directory listing to `readdir`; xattrs to `xattr`; held descriptors to `open-fd`. Do not change handlers, checks, or contracts.

- [x] **Step 5: Expose layers in definition snapshots/Markdown**

Carry the field through the existing definition snapshot and render a concise “缓存层” line only when non-empty.

- [x] **Step 6: Verify catalog and report rendering**

Run: `go test ./internal/cases ./internal/report -count=1`
Expected: PASS and all embedded definitions load.

### Task 3: Helper Execution Identity Evidence

**Files:**
- Modify: `internal/executor/protocol.go`
- Modify: `internal/executor/helper_linux.go`
- Modify: `internal/executor/supervisor_linux.go`
- Modify: `internal/executor/protocol_test.go`
- Modify: `internal/report/model.go`
- Modify: `internal/runner/attached_evidence.go`
- Modify: `internal/runner/plan.go`
- Modify: `internal/runner/group_run.go`
- Test: `internal/executor/group_session_integration_test.go`

**Interfaces:**
- Produces: `executor.ProcessIdentity {User string; UID int; GID int; Groups []int}` on the initial helper handshake; `report.AttachedMount.ProcessIdentity *executor.ProcessIdentity`.
- Consumes: the handshake evidence in plan/run without executing shell identity commands.

- [x] **Step 1: Write failing protocol tests**

Assert the first handshake returns non-negative UID/GID, a non-empty user or explicit numeric fallback, sorted unique supplementary groups, and that later frames cannot replace the recorded identity.

- [x] **Step 2: Run protocol tests and verify failure**

Run: `go test ./internal/executor -run 'Identity|Handshake' -count=1`
Expected: FAIL because process identity is absent.

- [x] **Step 3: Add the bounded process identity structure**

Define `ProcessIdentity`, collect it with `os.Geteuid`, `os.Getegid`, `os.Getgroups`, and `os/user.Current` during the initial hello, sort/deduplicate groups, and store it on `Supervisor`. Bump `executor.Protocol` and `executor.Build` together.

- [x] **Step 4: Add structured plan/run evidence**

Attach process identity to each `AttachedMount`; keep existing mount identity and environment strings for compatibility. Do not treat equal usernames as equal permission identity.

- [x] **Step 5: Verify local and remote session behavior**

Run: `go test ./internal/executor ./internal/runner -run 'Identity|Attached|Handshake' -count=1`
Expected: PASS with stable JSON round trips.

### Task 4: Reversible Cross-Host Permission Preflight

**Files:**
- Create: `internal/runner/cross_host_preflight.go`
- Create: `internal/runner/cross_host_preflight_test.go`
- Modify: `internal/runner/plan.go`
- Modify: `internal/runner/group_run.go`
- Modify: `internal/runner/group_case.go`
- Modify: `internal/executor/protocol.go`
- Modify: `internal/executor/supervisor_linux.go`
- Test: `internal/executor/group_session_integration_test.go`

**Interfaces:**
- Produces: `crossHostAccessRequirement(cases.ExecutionRequirements) AccessRequirement`, with `AccessRead` and `AccessWrite`; `preflightCrossHostAccess(context.Context, ... ) (report.CrossHostAccessEvidence, error)`.
- Consumes: prepared `client1/client2` helper sessions, Case execution requirements, and configured cross-host modes.

- [x] **Step 1: Write failing requirement tests**

Use registered Case metadata to prove a read-only visibility Case requests read access and `data.disjoint_pwrite` requests write access. If current execution requirements cannot distinguish these, add the smallest explicit `CrossClientAccess` enum to `ExecutionRequirements` and validate it instead of inferring from Case names.

- [x] **Step 2: Write failing preflight behavior tests**

Cover: effective shared write succeeds despite different numeric identities; reader EACCES returns evidence with both identities/modes/errno before a Case starts; read-only access does not attempt mutation; probe artifacts are removed on success and failure.

- [x] **Step 3: Run focused tests and verify failure**

Run: `go test ./internal/runner -run 'CrossHost.*Preflight|AccessRequirement' -count=1`
Expected: FAIL because the preflight does not exist.

- [x] **Step 4: Implement the minimal helper operations**

Add protocol operations that create a session-scoped random probe, read it from client2, optionally mutate only the probe, and remove it from client1. Reuse safe relative-path enforcement and operation errno reporting; never chmod outside the session namespace.

- [x] **Step 5: Gate plan and run before Cases**

For Attached or Managed groups whose prepared clients span hosts, run the strongest access requirement among selected runnable Cases. A failed probe marks plan items BLOCKED or the run group Quarantined before `runGroupCases`; include process identities, configured modes, operation and errno in structured evidence/error.

- [x] **Step 6: Verify integration and cleanup**

Run: `go test ./internal/runner ./internal/executor -run 'CrossHost|GroupSession' -count=1`
Expected: PASS; tests confirm zero Case handlers invoked after a failed preflight.

### Task 5: Attached Client Configuration Evidence and Final Verification

**Files:**
- Modify: `configs/environments/16-tikv.yaml`
- Modify: `internal/runner/plan.go`
- Modify: `internal/runner/group_run.go`
- Modify: `internal/report/model.go`
- Modify: `internal/report/markdown.go`
- Modify: `internal/runner/profile_report_test.go`
- Modify: `docs/testing-architecture-sharing.md`

**Interfaces:**
- Consumes: existing `executor.InspectConfigFile(...)(configfile.Snapshot, error)` and environment `clients.instances.*.config_file`.
- Produces: redacted per-client config snapshot evidence in both plan and run reports, with an explicit `status: observed|unknown` and reason when unavailable.

- [x] **Step 1: Write failing evidence tests**

Assert Attached plan and run both contain host/mount/process identity/config snapshot status; a present snapshot exposes SHA256 and allowlisted cache/TTL flags but redacts credentials; an absent or unreadable optional snapshot records `unknown` without claiming CTO capability.

- [x] **Step 2: Run focused tests and verify failure**

Run: `go test ./internal/runner ./internal/report -run 'Attached.*Evidence|ProfileReport|Redact' -count=1`
Expected: FAIL because run reports do not yet carry client configuration snapshots/status.

- [x] **Step 3: Define one shared evidence model**

Move/replace plan-only `ClientConfigEvidence` with `report.ClientConfigEvidence`, add it to `report.Report`, and use the same collector from plan and run. Represent inspection failure as unknown evidence rather than omitting the client; keep malformed configured paths as configuration errors.

- [x] **Step 4: Configure known 16 TiKV client config paths**

Resolve the actual node16/node17 `client.conf` paths read-only and set `config_file` per instance only when verified. If either cannot be resolved reliably, leave its path unset and rely on explicit unknown evidence; do not guess or change the running process.

- [x] **Step 5: Document the contract split and evidence semantics**

Update architecture documentation with the 60-second maximum, 15-second cluster16 baseline, Managed strict-CTO ownership, permission-preflight behavior, and the rule that unknown Attached configuration never proves strict CTO.

- [x] **Step 6: Run targeted packages**

Run: `go test ./internal/cases ./internal/config ./internal/executor ./internal/runner ./internal/report -count=1`
Expected: PASS.

- [x] **Step 7: Run formatting and full regression**

Run: `gofmt -w` on modified Go files, then `go test ./... -count=1`.
Expected: PASS with no race-independent test failures.

- [x] **Step 8: Validate formal configs without mutating remote clients**

Run the repository's config validation/plan command for `configs/suites/attached/16-tikv.yaml` and `configs/environments/16-tikv.yaml`; do not invoke `run`, remount, restart, chmod, or cleanup remote state during this implementation checkpoint.
Expected: all selected Attached items READY only when mount, configuration evidence policy, and permission preflight pass; otherwise BLOCKED with a specific preflight/evidence reason.
