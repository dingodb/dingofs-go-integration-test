# Managed Cache Client Lifecycle Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver ten normal-operation joint cache/client scenarios with content, path, hit and node-usage evidence based on the reference project's verify contracts.

**Architecture:** Extend existing joint resource ownership, single-client lifecycle and typed observations. Share phase evaluators across independently registered scenarios; retain raw phase evidence and release cache resources after verified client cleanup.

**Tech Stack:** Go, YAML definitions, existing executor/helper protocol and cachepath evaluators.

**Spec:** `docs/superpowers/specs/2026-11-11-managed-cache-client-lifecycle-design.md`

**Execution status (2026-11-11):** Tasks 1–8 delivered; final full regression, focused follow-up regression, offline validation and generated-document checks passed. Implementation adaptations and exact evidence are recorded in `.superpowers/sdd/2026-11-11-managed-cache-client-lifecycle/progress.md`. Lifecycle/mutation logic and tests share `joint_cache_normal*` instead of separate handler files. The dedicated joint runner retains all populated evidence without changing unrelated legacy case-ID attachments. Original checklist below preserves the planned steps; completion is tracked in the ledger. Server upload completion remains explicitly INCONCLUSIVE as allowed by Task 6; no live-cluster PASS is claimed.

## Global Constraints

- Normal operations only; no member outage, kill, network injection or recovery scenario.
- One isolated group-scoped cache resource; member1 initially online; generated group binding owned by runner.
- Preserve concurrent unrelated edits. Recheck interfaces before editing; the workspace previously had no usable Git repository. Record test evidence without claiming commits.
- Use `/usr/local/go/bin/go` with `GOCACHE=/tmp/go-auto-build GOMODCACHE=/tmp/go-auto-mod` for commands below.
- Reference: `/mnt/disk3/sun-ai/auto/dingofs-integration-test/testcases/client_test_cases/verify_client/cache/mode/`, and `src/client_test/mixins/io_dd_ops.py` / `cache_usage_ops.py` in that project.
- Client remote-hit evidence does not establish server disk hits; client object_get=0 does not establish zero server backend reads.
- Default payload 64KiB; boundary payload 1MiB+1 is a test boundary, not an asserted filesystem chunk size. Unsupported direct I/O remains inconclusive.
- Missing metrics, counter resets or un attributable traffic cannot pass. Do not poll away a wrong-content result.

## Review Focus

- fill=false first read need not register a client miss: pin reference behavior in Task 1.
- Asynchronous fill may complete after write returns: bound polling and retain baseline in Tasks 1/2.
- Remount resets counters and replaces interfaces: establish new baseline and identity in Task 4.
- Unaligned 1MiB+1 direct reads may be unsupported: no silent buffered-read substitution in Task 5.
- Cleanup failure must retain ownership and prevent PASS: pin release ordering in Tasks 3/4.

### Task 1: Typed phase verification contracts

**Files:** create `internal/cachepath/joint.go`, `internal/cachepath/joint_test.go`; reuse `write_fill.go`, `object.go`, `evaluate.go`.

**Interfaces:** produce `JointMode` (fill CTO, lazy CTO, remote writeback), `JointPhase` (write/read), `JointSnapshot` (existing typed counter snapshots plus epoch), and `EvaluateJointPhase(mode JointMode, phase JointPhase, before, after JointSnapshot) JointPhaseEvidence`. Evidence stores deltas, identity, verdict and reason.

- [ ] Write `TestJointVerifyReferenceMatrix`: fill CTO requires object put and remote fill growth with zero remote stage/local writes; lazy CTO requires object put with all cache/stage writes zero; writeback requires remote stage growth and zero local writes. Reads require remote load>0, local load=0, client object get=0. Only explicitly hit-constrained phases require positive hits and zero misses.
- [ ] Add reset, absent-field, epoch-change and first-lazy-read-without-client-miss fixtures; missing data cannot become numeric zero.
- [ ] Run `go test ./internal/cachepath -run Joint -count=1`; establish RED, implement the typed evaluator, then require GREEN.

### Task 2: Cache-node usage observations

**Files:** modify `internal/cachegroup/session_types.go`, `session.go`, `node_linux.go`; add `internal/cachegroup/usage_test.go`.

**Interfaces:** add optional `UsageController` embedding Controller with `DiskUsage(context.Context, string) (DiskUsageSnapshot, error)`. Snapshot includes member identity, indexed used bytes and sample time. Keep existing disk-full observations compatible.

- [ ] Test exact allowed disk-cache used_bytes parsing, index separation, missing/duplicate counters, overflow, identity change and bounded response size.
- [ ] Implement typed local/helper transport observations and persist snapshots in session evidence; accept no arbitrary paths, patterns or shell commands.
- [ ] Test bounded polling against a fixed before-write baseline; positive usage growth is required for fill CTO and scales with payload. Use a named 1-byte minimum for the 64KiB fixture, explicitly a growth assertion rather than full residency proof; retain the reference's >10MB only when using its 50MiB workload.
- [ ] Run `go test ./internal/cachegroup -run 'Usage|CacheVar' -count=1` through RED/GREEN.

### Task 3: Joint binding, profiles and evidence retention

**Files:** modify `internal/environment/session.go`, managed driver resource construction, `internal/config/cache_resources.go`, `internal/cases/execution.go`, `internal/runner/joint_cache.go`, `internal/runner/run.go`, `internal/report/model.go`; extend corresponding joint-cache tests.

**Interfaces:** resource `CacheGroup string` records rendered config; report `CacheBindingEvidence` records expected/actual group and resource identity. Registration carries a typed joint profile requirement consumed by configuration validation. Reports retain ordered `JointPhaseEvidence` entries.

- [ ] Add tests rejecting borrowed/case-scoped resources, missing initial member, wrong generated binding and incompatible profiles before data mutation.
- [ ] Implement typed profile validation for the three modes; preserve the unrelated outage case's existing contract. Record rendered binding and compare with controller evidence.
- [ ] Replace cache-evidence case-ID attachment lists with populated-evidence checks; verify empty evidence stays omitted and every measured phase is retained.
- [ ] Pin cache-before-client preparation and client-before-cache cleanup, with ownership retained on unverified cleanup.
- [ ] Run `go test ./internal/config ./internal/runner ./internal/report -run 'Joint|CacheResult|CacheBinding' -count=1` through RED/GREEN.

### Task 4: Single-client mutation and graceful remount support

**Files:** create `internal/runner/single_remount.go`, `single_remount_test.go`; modify `internal/runner/group_case.go`, `run.go`, `internal/cases/catalog.go`, `execution.go`, and applicability checks.

**Interfaces:** introduce `SingleRemount func(context.Context) (Client, CacheClient, error)` in CaseContext; inject existing typed metadata and truncate interfaces from the executor. Keep joint controller stable across remount.

- [ ] Test remount changes mount identity, preserves rendered group/profile, replaces both client interfaces and starts new metric baselines. Test cleanup failure retains cache ownership.
- [ ] Implement single-client graceful remount routing and capability validation without weakening crash or multi-client constraints.
- [ ] Admit the remote-writeback joint profile only with tested graceful client shutdown ordering. A successful remount read proves readability; do not claim backend flush completion without upload-completion evidence.
- [ ] Run `go test ./internal/runner ./internal/cases ./internal/applicability -run 'SingleRemount|Joint|Execution' -count=1` through RED/GREEN.

### Task 5: Four baseline data-path scenarios

**Files:** create `internal/cases/joint_cache_normal.go`, `joint_cache_normal_test.go`; create YAML definitions and update registry, parameter schemas, contract fixtures, stable IDs and runner policies.

**Interfaces:** shared `runJointReadScenario(context.Context, *CaseContext, jointReadSpec) error` consumes Tasks 1–3. Export handlers for the four IDs below.

- [ ] Test and implement `cache.joint_remote_fill_write_read`: exact content, fill growth, node usage growth, bounded fill convergence, measured client hit=100%, zero local load/client object get.
- [ ] Test and implement `cache.joint_remote_lazy_fill_read`: match the reference write and two-read contracts without requiring first-read miss.
- [ ] Test and implement `cache.joint_remote_repeated_hit`: warmup followed by three independently measured hit windows.
- [ ] Test and implement `cache.joint_remote_direct_read`: exact 1MiB+1 payload and direct-read path; EINVAL/EOPNOTSUPP is inconclusive.
- [ ] Each case tests wrong content, wrong deltas, absent metrics and deletion verification; register cache.observe/member.observe/member.control plus member1 and cacheLifecycleExclusive.
- [ ] Run `go test ./internal/cases ./internal/runner -run 'JointNormal|Policy|StableCaseIDs' -count=1` through RED/GREEN.

### Task 6: Two normal lifecycle scenarios

**Files:** create `internal/cases/joint_cache_lifecycle.go`, `joint_cache_lifecycle_test.go`; add definitions and registrations as in Task 5.

**Interfaces:** handlers consume SingleRemount and phase evidence; resource controller identity must remain unchanged.

- [ ] Test and implement `cache.joint_remote_remount_persistence`: fill, graceful remount, new mount baseline, exact bytes and valid remote read path.
- [ ] Test and implement `cache.joint_remote_writeback_flush`: remote-stage write placement, graceful remount and complete subsequent read. Require explicit supported upload-completion evidence before asserting flush-to-backend; if unavailable, report that assertion inconclusive instead of inferring it from readable data.
- [ ] Register client.remount in addition to joint capabilities. Test stale interfaces, unchanged mount identity, wrong group binding and stage/client object counter mismatches.
- [ ] Run `go test ./internal/cases ./internal/runner -run 'JointLifecycle|SingleRemount' -count=1` through RED/GREEN.

### Task 7: Four cache refresh scenarios

**Files:** create `internal/cases/joint_cache_mutation.go`, `joint_cache_mutation_test.go`; add four definitions and registration contracts.

**Interfaces:** `runJointMutation(context.Context, *CaseContext, jointMutationKind) error` uses typed client operations and fresh phase snapshots.

- [ ] Test and implement `cache.joint_remote_overwrite_refresh`: warm v1, same-length overwrite v2, require v2 thereafter.
- [ ] Test and implement `cache.joint_remote_truncate_refresh`: warm 64KiB v1, truncate to 32KiB, require exact v1 prefix, size and EOF.
- [ ] Test and implement `cache.joint_remote_rename_visibility`: old path absent, destination content unchanged, remote path verified.
- [ ] Test and implement `cache.joint_remote_delete_recreate`: delete warmed 64KiB v1, recreate 32KiB v2, reject old bytes/length.
- [ ] Verify content on the first post-mutation read; allow a cold remote path there. Require hit only after explicit warmup and attributable measurement. Test stale content never becomes PASS through retries.
- [ ] Run `go test ./internal/cases -run JointMutation -count=1` through RED/GREEN.

### Task 8: Suite, audits and final checks

**Files:** create `configs/suites/managed/cache-client-lifecycle-10.yaml`, compatible environment example, `docs/cache-client-lifecycle-10-coverage-audit.md`; update config selection/inventory tests and generated docs.

- [ ] Add exactly ten group/case selection assertions, grouped baseline/lifecycle/mutation suite entries and explicit profile/resource requirements. Test every definition's complete check ledger.
- [ ] Document each reference YAML verify field, source metric, phase, expected delta and evidence limitation. Audit distinguishes client hit, node growth, and any independently verified server upload/backend evidence.
- [ ] Generate both docs with `go run ./cmd/dingofs-test-runner-cases-doc` and `go run ./cmd/dingofs-test-runner-suite-doc`; require both `--check` commands to exit 0.
- [ ] Run CLI offline validate for the dedicated suite/environment; require `VALID (configuration only; environment not probed)`.
- [ ] Run `go test ./... -count=1`; investigate failures against current workspace state. Archive command results; do not claim live PASS without actual reports.

## Self-review

All ten IDs map to Tasks 5–7. Reference verify contracts map to Tasks 1/2; ownership/profile/report requirements to Task 3; remount and mutation interface gaps to Task 4. Suite and evidence audit map to Task 8. The five review-focus conditions have owning tests. Lazy fill no longer assumes a client miss; server backend completion remains a separately evidenced assertion.
