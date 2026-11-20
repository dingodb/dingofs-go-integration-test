# Controlled Case Concurrency Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Run audited independent cases concurrently within one prepared group while preserving isolation, failure handling, and report order.

**Architecture:** Keep groups serial and preserve one Prepare/Close per group. A Runner-owned policy table classifies cases; a bounded scheduler runs only consecutive `NamespaceOnly` cases in parallel and treats all other policies as barriers. Workers return outcomes to one coordinator, which owns report mutation and Session state changes.

**Tech Stack:** Go 1.24, standard library concurrency/context, existing YAML loader, existing Runner/executor/report packages.

**Spec:** `docs/superpowers/specs/2026-10-16-controlled-case-concurrency-design.md`

## Global Constraints

- `run.jobs`: default 1, accepted range 1–4; `run.group_jobs`: omitted or 1 only.
- Groups remain serial; first parallel release covers only `fs.smoke` v1 and `data.overwrite` v1.
- Every case keeps a unique `InstanceID`; all checks and case behavior remain intact.
- `ERROR` or helper cleanup failure stops new dispatch, cancels running group tasks, drains them, then quarantines the group; ordinary `FAIL`/`INCONCLUSIVE` does not.
- `Report.Cases` stays in configuration order; JSON/JUnit status and exit-code meanings stay unchanged.
- No new dependency or cross-process resource coordinator.
- This checkout exposes an empty `.git` directory, so commit steps below run only in a git-enabled checkout; do not recreate repository metadata here.

## File Map

- `internal/config/load.go`, `internal/environment/spec.go`: validate and carry `Jobs`.
- `internal/runner/concurrency_policy.go`: explicit `(scenario ID, version) → policy` table.
- `internal/runner/case_schedule.go`: bounded ordered scheduler and fatal/cancellation behavior.
- `internal/runner/run.go`: adapt existing case execution to scheduler; retain one owner for report/session mutation.
- `internal/report/model.go`: timing, policy and group concurrency fields.
- `internal/config/load_test.go`, `internal/config/suites_v2_test.go`, `internal/runner/concurrency_policy_test.go`, `internal/runner/case_schedule_test.go`, `internal/runner/group_concurrency_test.go`: focused behavior tests.
- `README.md`: document `jobs`, safety boundary, and report fields.

## Review Focus

1. `jobs: 0` or omitted must become 1, while negative or `>4` values fail load: Task 1 tests.
2. A new scenario or bumped definition version must remain exclusive until audited: Task 2 tests.
3. An exclusive task between parallel tasks must prevent later work from overtaking it: Task 3 tests.
4. A fatal completion with other workers active must cancel and drain those workers before Close: Tasks 3 and 4 tests.
5. Two distinct audited cases must produce separate instance IDs and results in original order, even when completion order reverses: Task 4 test.

---

### Task 1: Configured jobs reach Runner

**Files:** Modify `internal/config/load.go`, `internal/environment/spec.go`, `internal/config/load_test.go`, `internal/config/suites_v2_test.go`.

**Interfaces:** Produces `environment.Config.Jobs int` with normalized value 1–4; no other task reads raw YAML jobs.

- [ ] **Step 1: Write failing config tests.** Add `TestJobsValidation` in `load_test.go` using the existing valid fixture: absent/`jobs: 0`/`jobs: 1` load as `Jobs == 1`; `jobs: 4` loads as 4; `jobs: -1` and `jobs: 5` fail; `group_jobs: 2` fails. Add `TestSuiteV2Jobs` in `suites_v2_test.go`, asserting `jobs: 2` survives its merge path.
- [ ] **Step 2: Verify red.** Run `go test ./internal/config -run 'TestJobsValidation|TestSuiteV2Jobs' -count=1`; expect failure on missing `Config.Jobs` or accepted `jobs: 2`.
- [ ] **Step 3: Implement.** Add `Jobs int` to `environment.Config`. In `loadWithLimit`, normalize zero to 1, reject values outside 1–4, preserve the `group_jobs` bound, and assign `out.Jobs`. Keep v1/v2 merge behavior unchanged.
- [ ] **Step 4: Verify green.** Run `go test ./internal/config -count=1`; expect exit 0.
- [ ] **Step 5: Commit in a git-enabled checkout.** `git add internal/config/load.go internal/environment/spec.go internal/config/load_test.go internal/config/suites_v2_test.go && git commit -m "feat: validate and carry case jobs"`.

### Task 2: Audited scheduling policy

**Files:** Create `internal/runner/concurrency_policy.go`, `internal/runner/concurrency_policy_test.go`.

**Interfaces:** Produce `type casePolicy string` with constants `namespaceOnly`, `observeExclusive`, `lifecycleExclusive`, `unknownPolicy`; `func policyFor(s cases.Scenario) casePolicy`. Task 3 consumes the policy; Task 4 builds tasks from it.

- [ ] **Step 1: Write failing tests.** `TestPolicyForCatalog` asserts `fs.smoke` v1 and `data.overwrite` v1 are `namespaceOnly`, the four remount/recovery IDs named in the spec are `lifecycleExclusive`, every current cache ID is explicitly `observeExclusive`, and all other catalog entries are `unknownPolicy`. `TestPolicyVersionChangeIsExclusive` changes an audited scenario's definition version in memory and expects `unknownPolicy`. Add a catalog sync test that fails when a current ID/version has no explicit table entry, so new cases require a review even though runtime fallback is exclusive.
- [ ] **Step 2: Verify red.** Run `go test ./internal/runner -run 'TestPolicyForCatalog|TestPolicyVersionChangeIsExclusive|TestPolicyCatalogSync' -count=1`; expect undefined policy functions.
- [ ] **Step 3: Implement.** Build an explicit keyed table of all current catalog ID/version pairs; do not classify by prefix at runtime. Return `unknownPolicy` for absent pairs. Keep only the two audited single-client scenarios parallel.
- [ ] **Step 4: Verify green.** Run the same focused command; expect exit 0.
- [ ] **Step 5: Commit in a git-enabled checkout.** `git add internal/runner/concurrency_policy.go internal/runner/concurrency_policy_test.go && git commit -m "feat: classify case concurrency policies"`.

### Task 3: Ordered bounded scheduler

**Files:** Create `internal/runner/case_schedule.go`, `internal/runner/case_schedule_test.go`.

**Interfaces:** Define `caseTask{Index int; Scenario cases.Scenario; InstanceID string; Policy casePolicy}` and `caseOutcome{Index int; Started bool; QueueDuration, RunDuration time.Duration; Result report.CaseResult; Events map[string][]executor.Event; CleanupErr error; InstanceID string}`. Produce `func scheduleCases(ctx context.Context, jobs int, tasks []caseTask, execute func(context.Context, caseTask) caseOutcome) ([]caseOutcome, int)`, returning outcomes indexed by task position and peak active tasks. `Result.Status == report.Error || CleanupErr != nil` is fatal; no worker writes shared report or session data.

- [ ] **Step 1: Write failing tests.** `TestScheduleCasesMaxJobsAndOverlap` uses channels to prove two namespace tasks overlap with `jobs=2` and peak never exceeds 2. `TestScheduleCasesExclusiveBarrier` places an exclusive task between two namespace batches and asserts no later task starts before its completion. `TestScheduleCasesPreservesIndices` completes tasks in reverse order and asserts returned order is input order. `TestScheduleCasesFatalDrains` makes one task fatal while another blocks on its context; asserts cancellation, no later dispatch, and return only after active tasks exit. `TestScheduleCasesCancellation` asserts the same drain on parent cancellation.
- [ ] **Step 2: Verify red.** Run `go test ./internal/runner -run '^TestScheduleCases' -count=1`; expect undefined scheduler symbols.
- [ ] **Step 3: Implement.** Use a completion channel sized to `jobs`, a derived group context, and one coordinator loop. Dispatch consecutive `namespaceOnly` tasks up to the limit, wait before each exclusive task, and never skip over a barrier. Treat `unknownPolicy` as exclusive. Set `Started=false` for unissued tasks and retain their input index. On a returned `report.Error` or non-nil `CleanupErr`, cancel the derived context, stop dispatch, and drain active completions before returning. Measure queue time from task eligibility after Prepare, and run time around `execute`.
- [ ] **Step 4: Verify green and race-free behavior.** Run `go test -race ./internal/runner -run '^TestScheduleCases' -count=1`; expect exit 0.
- [ ] **Step 5: Commit in a git-enabled checkout.** `git add internal/runner/case_schedule.go internal/runner/case_schedule_test.go && git commit -m "feat: schedule audited cases with barriers"`.

### Task 4: Runner integration, failure isolation, and reporting

**Files:** Modify `internal/runner/run.go`, `internal/runner/case_schedule.go`, `internal/report/model.go`; create `internal/runner/group_concurrency_test.go`.

**Interfaces:** Consume `caseTask`, `caseOutcome`, and `scheduleCases` from Task 3. `runCase`/`runDualCase`/`runRemountCase` keep their existing signatures. Add `CaseResult.QueueDuration`, `CaseResult.RunDuration`, `CaseResult.ConcurrencyPolicy`; add `GroupResult.Jobs`, `GroupResult.PeakJobs`, `GroupResult.WallDuration`. Timing fields use `time.Duration` JSON numeric nanoseconds, consistent with existing duration fields.

- [ ] **Step 1: Write failing integration tests.** Add `TestGroupParallelCasesKeepReportOrderAndDistinctInstances` using `fs.smoke` and `data.overwrite` with the existing test helper/driver fixture. Add focused coordinator tests `TestGroupFatalCancelsAndDrainsBeforeClose` and `TestGroupAssertionFailContinues` with a controlled `execute` callback that returns `caseOutcome` values. Assert one Prepare/Close per group, `PeakJobs`, stable report order, unique instance IDs, no post-Close worker operation, and unstarted `INCONCLUSIVE` slots after fatal error. Task 3 already proves the exclusive barrier with channels.
- [ ] **Step 2: Verify red.** Run `go test ./internal/runner -run '^TestGroup(Parallel|Fatal|Assertion)' -count=1`; expect test failure before integration.
- [ ] **Step 3: Extract case execution.** Move the body of the existing inner `for _, id := range g.Cases` to one `executeGroupCase(ctx, task, ...) caseOutcome` helper in `run.go` (or a focused `group_case.go` if `run.go` becomes unwieldy). Generate instance IDs before scheduling. The helper may use read-only resource snapshots for parallel tasks; the coordinator refreshes the snapshot after a lifecycle-exclusive remount.
- [ ] **Step 4: Integrate coordinator.** Replace the inner loop with `scheduleCases`. Only the coordinator writes `r.Cases`, event files, `r.CleanupErrors`, and Session quarantine/hold state. Preserve ordinary FAIL/INCONCLUSIVE continuation. Record per-case and group timings. Keep existing pending-case reason for unstarted tasks, with the actual quarantine/cancel cause appended.
- [ ] **Step 5: Verify green and report compatibility.** Run `go test -race ./internal/runner ./internal/report -count=1`; expect exit 0. Run `go test ./... -count=1`; expect exit 0. Inspect one generated JSON/JUnit report from the integration fixture for ordered cases and unchanged exit status.
- [ ] **Step 6: Commit in a git-enabled checkout.** `git add internal/runner/run.go internal/runner/case_schedule.go internal/runner/group_concurrency_test.go internal/report/model.go && git commit -m "feat: run safe group cases concurrently"`.

### Task 5: User guidance and acceptance comparison

**Files:** Modify `README.md`; add a focused acceptance note under `docs/` only after a real cluster comparison is available.

**Interfaces:** No new API. Uses final behavior from Tasks 1–4.

- [ ] **Step 1: Write documentation.** Describe `jobs: 1` default, allowed 1–4 range, `group_jobs: 1`, the initial two parallel case IDs, exclusive behavior for other cases, and the new JSON timing/peak fields. Include a minimal YAML example.
- [ ] **Step 2: Verify local release gate.** Run `go test -race ./internal/config ./internal/runner ./internal/report -count=1` and `go test ./... -count=1`; expect both exit 0. Check `rg -n 'jobs|group_jobs' README.md` shows the documented values.
- [ ] **Step 3: Compare on an authorized real test environment.** Run the same selected cases, Profile, seed, timeout, and checks with `jobs=1` then `jobs=2`; record wall time, verified bytes/check count, Prepare/Close counts, peak jobs, and residual helper/mount/instance state. Record the result in `docs/` and investigate any outcome difference before claiming acceptance. Do not infer I/O overlap solely from goroutine overlap.
- [ ] **Step 4: Commit in a git-enabled checkout.** `git add README.md docs && git commit -m "docs: explain controlled case concurrency and validation"`.
