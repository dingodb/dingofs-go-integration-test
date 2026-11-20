# Case-scoped Managed Subdirectory Mount Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Dynamically mount managed subdirectory clients inside an isolated root for each Case so full-view and subtree-view semantics are both real and safely cleaned.

**Architecture:** Group preparation defers clients that declare `subdir_source_role`. A Case-scoped lifecycle creates the owned root through the source client, starts the dependent client with an effective Case-specific `fuse_subdir`, runs helpers against the full and subtree views, then stops the dependent client and removes the root.

**Tech Stack:** Go 1.24, Linux FUSE/DingoFS client lifecycle, descriptor-relative POSIX helpers.

**Spec:** `docs/superpowers/specs/2026-11-13-case-scoped-subdir-mount-design.md`

## Global Constraints

- Do not modify `/mnt/disk3/sun-ai/dingofs`.
- Do not weaken safe-relative-path, mount identity, ownership, journaling, quarantine, or cleanup checks.
- Preserve existing behavior for groups without `subdir_source_role`.
- Continue using dynamic client ports.
- Do not recover a quarantined cluster without auditing its resource journal and residual resources.

## Review Focus

- Reader startup failure must clean the Case root or quarantine on uncertainty.
- Cancellation between mount and helper startup must still stop the reader.
- Remount must retain the same effective subtree and observe a new mount identity.
- Nested subdirectories must not permit `..`, absolute paths, or symlink traversal.
- Ordinary and attached Groups must not enter the deferred lifecycle.

---

### Task 1: Represent and Validate Deferred Subdirectory Clients

**Files:**
- Modify: `internal/environment/spec.go`
- Modify: `internal/config/load.go`
- Test: `internal/config/*subdir*_test.go`

**Interfaces:**
- Produces: `GroupSpec` methods that identify a dependent client and its source, and validate a single unambiguous Case topology.

- [ ] Add failing tests for an ordinary group, one deferred reader, unsafe paths, different subtrees for one source, and chained deferred sources.
- [ ] Run focused config tests and confirm the missing topology behavior fails.
- [ ] Implement minimal topology derivation and validation without changing YAML fields.
- [ ] Run `go test -count=1 ./internal/config ./internal/environment`.

### Task 2: Defer Dependent Clients During Group Preparation

**Files:**
- Modify: `internal/environment/session.go` and the concrete managed-session preparation path
- Modify: `internal/drivers/dingofs/process_linux.go`
- Test: `internal/runner/preparation_test.go` or the closest session lifecycle test

**Interfaces:**
- Consumes: Task 1 topology methods.
- Produces: a prepared Group session containing the source resource while retaining enough client configuration to start a dependent role for one Case.

- [ ] Add a failing lifecycle test proving writer starts and reader does not start during Group preparation.
- [ ] Add a failing test proving ordinary writer/reader preparation is unchanged.
- [ ] Implement deferred preparation and explicit Case-role start/stop entry points.
- [ ] Verify journal states distinguish deferred, started, stopped and cleanup-unknown.
- [ ] Run `go test -count=1 ./internal/environment ./internal/drivers/dingofs ./internal/runner`.

### Task 3: Create the Isolated Case Root and Start the Reader

**Files:**
- Modify: `internal/executor/protocol.go`
- Modify: `internal/executor/helper_linux.go`
- Modify: `internal/executor/supervisor_linux.go`
- Modify: `internal/runner/group_case.go`
- Test: `internal/executor/subdir_case_root_integration_test.go`
- Test: `internal/runner/group_case_test.go`

**Interfaces:**
- Consumes: Task 2 Case-role lifecycle.
- Produces: writer full-view and reader subtree-view clients for `Case.Run`, plus deterministic cleanup.

- [ ] Add an integration test that creates `scope`, writes `scope/forward` through the full view, and reads `forward` through the subtree view.
- [ ] Add reverse-write and cross-boundary rename assertions.
- [ ] Add startup-failure and cancellation cleanup tests.
- [ ] Implement Case-root preparation using descriptor-relative safe operations.
- [ ] Start the deferred reader with effective `fuse_subdir=<case-root>/<configured-subdir>`.
- [ ] Run the Case with helpers rooted at the respective views, then stop reader before deleting the writer-owned root.
- [ ] Run focused executor and runner tests.

### Task 4: Preserve Case View Across Reader Remount

**Files:**
- Modify: existing runner remount implementation
- Test: `internal/runner/remount_parameters_test.go`
- Test: `internal/executor/subdir_case_root_integration_test.go`

**Interfaces:**
- Consumes: Task 3 effective subtree.
- Produces: a restarted reader using the same effective subtree and a newly validated mount identity.

- [ ] Add a failing remount test that verifies the effective subtree is unchanged and mount ID changes.
- [ ] Implement the minimal restart propagation.
- [ ] Run `go test -count=1 ./internal/runner ./internal/executor`.

### Task 5: Verification and Cluster 40 Acceptance

**Files:**
- Modify tests only for real uncovered contracts.

- [ ] Run `go test -count=1 ./...` with `.tools/go1.24.13/bin/go`.
- [ ] Build `cmd/dingofs-test-runner` using `-buildvcs=false` and record SHA-256.
- [ ] Confirm cluster 40 is ready; plan and run `subdir-scope`.
- [ ] Audit report, resource journal and lock status.
- [ ] Plan and run `subdir-nested`.
- [ ] Audit report, resource journal and lock status; report exact case outcomes.

