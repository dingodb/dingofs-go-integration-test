# Case-Level Parallelism Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Safely run independently scoped Cases concurrently inside regular Groups with `jobs: 2`, while preserving exclusive barriers for metrics, lifecycle, cache state, and unknown definitions.

**Architecture:** Keep the existing ordered Case scheduler and its exclusive barriers. Promote only audited `(Case ID, definition version)` entries from `unknownPolicy` to `namespaceOnly`; a missing or changed definition remains exclusive automatically. Configuration enables two Case workers, while the policy table—not YAML authorship—decides which Cases can overlap.

**Tech Stack:** Go 1.24, YAML v3 configuration, existing runner scheduler and report model.

**Spec:** `docs/superpowers/specs/2026-11-13-case-level-parallelism-design.md`

## Global Constraints

- Do not modify DingoFS source code.
- Do not weaken assertions, extend consistency windows, or reclassify metric/lifecycle/cache-state Cases to obtain concurrency.
- Policy identity is exactly `(Case ID, definition version)`; unknown IDs and new versions remain exclusive.
- `regular.yaml` keeps `group_jobs: 2`; its three selected managed suite files use `jobs: 2`.
- Real-cluster validation starts with a small selected Group and proceeds to full regular only after offline verification passes.

## Review Focus

- A catalog definition version bump must become `Unknown`, never inherit an older parallel-safe decision; pin this in `TestPolicyVersionChangeDefaultsExclusive`.
- An exclusive Case between two safe runs must remain a barrier and prevent overtaking; pin this in `TestScheduleCasesExclusiveBarrier`.
- A fatal concurrent Case must cancel and drain its sibling before cleanup; retain `TestScheduleCasesFatalDrains` and `TestGroupFatalCancelsAndDrainsBeforeClose`.
- Metrics Cases adjacent to safe Cases must report `PeakJobs` without overlapping the metric observation; pin this in a mixed-policy scheduler test.
- Suite configuration drift must not silently reset `jobs` or `group_jobs`; pin exact values in a regular-run configuration test.

---

### Task 1: Audit and Version the Regular Case Policies

**Files:**
- Modify: `internal/runner/concurrency_policy.go`
- Modify: `internal/runner/concurrency_policy_test.go`
- Reference: `internal/cases/definitions/**`
- Reference: `configs/suites/managed/single-client-cache-modes.yaml`
- Reference: `configs/suites/managed/cross-client-consistency.yaml`
- Reference: `configs/suites/managed/cache-consistency.yaml`

**Interfaces:**
- Consumes: `policyKey{id string, version int}` and `policyFor(cases.Case) casePolicy`.
- Produces: audited `namespaceOnly` entries consumed unchanged by `scheduleCases`; all metric and lifecycle entries retain their current exclusive policy.

- [ ] **Step 1: Write failing policy tests for the audited regular Cases**

Extend `TestCasePolicies` (or add `TestRegularNamespaceCasePolicies`) to require `namespaceOnly` for the regular data and metadata Cases that only use their InstanceID namespace: `data.append_visibility`, `data.fsync_visibility`, `data.close_to_open_visibility`, `data.overwrite_visibility`, `data.unlink_recreate_visibility`, `data.truncate_append_visibility`, `data.truncate_visibility`, `data.truncate_extend_zero_fill`, `meta.negative_dentry_create_publish`, `meta.single_dir_create_visibility`, `meta.directory_tree_rename_visibility`, `meta.deep_path_functionality`, `meta.rename_visibility`, `meta.rename_overwrite_atomicity`, `meta.batch_namespace_visibility`, `meta.rename_recreate_old_visibility`, and `meta.negative_dentry_rename_publish`, all at definition version 1. Assert the remote metric evidence Cases remain `observeExclusive` and remount/restart/crash Cases remain `lifecycleExclusive`.

- [ ] **Step 2: Run the policy tests and verify they fail**

Run: `go test ./internal/runner -run 'TestCasePolicies|TestRegularNamespaceCasePolicies|TestPolicyVersionChangeDefaultsExclusive' -count=1`

Expected: FAIL because the audited regular Cases still resolve to `Unknown`.

- [ ] **Step 3: Inspect every promoted handler for scoped paths and side effects**

Trace each Case implementation and definition snapshot. Record a concise source comment for the audited block stating that handlers use the per-Case InstanceID namespace and do not read global metrics or change lifecycle. If any handler violates the spec, leave it `unknownPolicy` and add a test documenting the conservative result.

- [ ] **Step 4: Promote only verified entries to `namespaceOnly`**

Change the exact versioned entries in `casePolicies`; do not introduce prefix matching or YAML overrides. Keep all `cache.*`, `data.remote_*` metric evidence, remount/restart/crash, joint-cache, cache-node, capacity, and management policies unchanged.

- [ ] **Step 5: Run policy and catalog completeness tests**

Run: `go test ./internal/runner -run 'TestCasePolicies|TestRegularNamespaceCasePolicies|TestPolicyVersionChangeDefaultsExclusive|TestCatalogPoliciesAreExplicit' -count=1`

Expected: PASS.

### Task 2: Prove Mixed Case Scheduling and Reporting

**Files:**
- Modify: `internal/runner/case_schedule_test.go`
- Modify: `internal/runner/group_concurrency_test.go` only if report-level evidence is not already covered
- Modify: `internal/runner/case_schedule.go` only if a test exposes a scheduler defect

**Interfaces:**
- Consumes: audited `namespaceOnly`, `observeExclusive`, `lifecycleExclusive`, and `unknownPolicy` values.
- Produces: ordered outcomes plus an integer `peak` from `scheduleCases`; exclusive policies remain barriers.

- [ ] **Step 1: Add a failing mixed-policy scheduling test**

Add `TestScheduleCasesSafeRunsAroundObservationBarrier`: tasks are two namespace Cases, one `observeExclusive`, then two namespace Cases with `jobs=2`. Use channels/atomics to prove each safe pair overlaps, the observation starts only after the first pair drains, the second pair starts only after observation completes, and returned peak is exactly 2.

- [ ] **Step 2: Run the mixed scheduler tests**

Run: `go test ./internal/runner -run 'TestScheduleCasesSafeRunsAroundObservationBarrier|TestScheduleCasesExclusiveBarrier|TestScheduleCasesFatalDrains|TestGroupFatalCancelsAndDrainsBeforeClose' -count=1`

Expected: PASS with current scheduler; if the new test fails, treat it as a scheduler bug and use systematic debugging before modifying production code.

- [ ] **Step 3: Add a report-policy assertion**

Extend the existing outcome/report test to assert Case results retain `concurrency_policy`, Group results record `Jobs=2`, and a two-safe-Case execution records `PeakJobs=2`. This must not require a live cluster.

- [ ] **Step 4: Run runner regression tests**

Run: `go test ./internal/runner -count=1`

Expected: PASS.

### Task 3: Enable Two Case Workers in Regular Suites

**Files:**
- Modify: `configs/suites/managed/single-client-cache-modes.yaml`
- Modify: `configs/suites/managed/cross-client-consistency.yaml`
- Modify: `configs/suites/managed/cache-consistency.yaml`
- Modify: `internal/config/run_file_test.go` or the nearest existing regular-run configuration test
- Modify: `docs/multi-suite-runs.md`

**Interfaces:**
- Consumes: source suite `run.jobs` merged by `configs/runs/regular.yaml`.
- Produces: effective `Jobs=2` and `GroupJobs=2` for the regular run.

- [ ] **Step 1: Write a failing configuration test**

Load `configs/runs/regular.yaml` with `configs/environments/40-dingostore.yaml` and assert the merged configuration has `Jobs == 2`, `GroupJobs == 2`, and the same 19 selected Groups. Also assert the three source suites agree on `jobs: 2`.

- [ ] **Step 2: Run the configuration test and verify it fails**

Run: `go test ./internal/config -run 'TestRegularRunCaseAndGroupJobs' -count=1`

Expected: FAIL with effective jobs equal to 1.

- [ ] **Step 3: Change only the three source suite `run.jobs` values to 2**

Keep their source `group_jobs` values unchanged unless the loader requires agreement; `configs/runs/regular.yaml` remains the authoritative `group_jobs: 2` override. Update `docs/multi-suite-runs.md` to explain that Case concurrency is policy-gated and metric/lifecycle barriers remain serial.

- [ ] **Step 4: Run configuration and offline validation**

Run: `go test ./internal/config ./internal/runner -count=1`

Expected: PASS.

Run: `go build -buildvcs=false -o bin/dingofs-test-runner ./cmd/dingofs-test-runner && ./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml`

Expected: build exits 0 and validate prints `VALID (configuration only; environment not probed)`.

### Task 4: Validate Case Concurrency on Cluster 40

**Files:**
- Create only temporary acceptance configuration under `/tmp`; do not commit it
- Evidence: `output/**/report.json`
- Modify: project documentation only if the observed behavior changes the documented contract

**Interfaces:**
- Consumes: rebuilt `bin/dingofs-test-runner`, cluster 40 environment, and `DINGOFS_ENV_LOCK_DIR`.
- Produces: report evidence with `Jobs=2`, `PeakJobs=2`, safe Case overlap, exclusive barriers, clean Group closure, and released environment lock.

- [ ] **Step 1: Run online plan for a small regular Group**

Select one Group with at least two contiguous audited namespace Cases and no destructive lifecycle operation. Run `plan` with the cluster 40 environment and verify READY before starting clients.

- [ ] **Step 2: Run the small acceptance selection**

Execute with `jobs=2`, `group_jobs=1`, and a dedicated output path. Do not rerun or rewrite failed product assertions.

- [ ] **Step 3: Assert the acceptance report evidence**

Use `jq -e` to require Group `Jobs == 2`, `PeakJobs == 2`, overlapping Case execution intervals/queue evidence where represented, Group state `Closed`, no cleanup errors, and environment lock status `ready`. If an exclusive Case is included, require it not to overlap adjacent safe batches.

- [ ] **Step 4: Run the full regular selection only after the small gate passes**

Run `configs/runs/regular.yaml` on cluster 40. Summarize PASS/FAIL without changing DingoFS or weakening tests. Compare wall time and `PeakJobs` against run `f05edb01511bcb33210415a0212911b7`, and report any product failures separately from framework cleanup or isolation errors.

- [ ] **Step 5: Final verification**

Run: `go test ./internal/config ./internal/runner -count=1`

Expected: PASS.

Run: `./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml`

Expected: VALID.

Confirm the cluster environment lock is `ready`, every started Group is `Closed`, no temporary suite YAML remains, and no DingoFS source file was modified.
