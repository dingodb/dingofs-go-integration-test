# Test Resources and Concurrency Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans inline. User approved implementation; do not ask again between tasks. No Git repository exists in this workspace, so record changes and evidence without commits/worktrees.

**Goal:** Deliver the approved configuration convergence and two-Group pilot, preserving all existing lifecycle and exclusivity boundaries.
**Architecture:** Reuse existing client candidates, independent cache pools and scheduler. Add explanatory scheduling evidence, not a new allocator. Provide self-contained pilot configurations and a fail-closed serial/parallel comparison tool.
**Tech Stack:** Go 1.24, existing YAML loader, Python 3/PyYAML for acceptance orchestration.
**Spec:** ../specs/2026-11-12-test-resources-and-concurrency-design.md

## Global Constraints

- Retain attached formal coverage and all cache cases; no mode renaming, no new allocation DSL.
- Pilot group_jobs=2 and jobs=1; preserve shared-cache, joint, capacity, strict timing and unknown-case protections.
- Existing environment lock, identity checks, leases through cleanup, and quarantine remain in force.
- No upgrades, shared-service reconfiguration, forced lock recovery or borrowed cache clearing.
- Do not describe unavailable field resources or simulated timings as live acceptance.

## Review Focus

- Explanatory evidence must not change scheduling decisions or omit candidate alternatives.
- Configuration simplification must retain selected Case/Profile/role/lifecycle semantics.
- Parallel cache work must use disjoint pools; same pool and cleanup failure remain protected.
- Comparisons must reject different coverage/settings, failures/SKIP and absent actual overlap.
- A failed live probe or quarantined environment must stop dependent runs, not trigger forced cleanup.

## Task 1: Scheduling evidence

Files: internal/runner/{group_resources.go,group_schedule.go,plan.go,run.go}, internal/report/model.go; new internal/runner/scheduling_evidence_test.go.
Interfaces: add explanatory exclusive reasons to groupCandidate; plan candidate claims and final Group scheduling evidence, plus accumulated wait reasons. Keep existing key and Exclusive behavior identical.
- [x] Add failing tests for exclusivity explanations, candidate plan evidence and actual shared-key/capacity/barrier waiting.
- [x] Implement additive JSON fields and deterministic reason collection without changing allocation order.
- [x] Verify runner tests and existing scheduler cancellation/quarantine tests.

## Task 2: Canonical configuration and independent pilots

Files: configs/suites/managed/*.yaml (only redundant mode lines with verified recommended environments), examples/resource-concurrency/{environment.yaml,clients.yaml,cache.yaml}, internal/config/resource_concurrency_test.go, internal/runner/cache_parallel_test.go.
Interfaces: existing YAML only. Two fixed independent client bindings and two disjoint one-member cache pools. Client smoke/overwrite and cache start/restart cases, no shared cache or global-fault policies.
- [x] Snapshot existing suite semantics and confirm post-edit equivalence under their recommended managed environments; preserve case and suite inventories.
- [x] Add behavioral config/engine tests for independent cache Group overlap, cleanup before reuse and conservative joint isolation; run RED before adding pilot inputs or required behavior.
- [x] Add placeholder inventories clearly marked as not live-validated; split independent cache cases into separately schedulable Groups.
- [x] Validate pilots and all existing configurations with applicable environments; keep standalone attached and mixed-mode examples intact.

## Task 3: Paired acceptance runner

Files: tools/run_resource_concurrency.py, tools/test_run_resource_concurrency.py.
Interfaces: explicit binary/config/environment/suite/output/rounds; inputs must be self-contained. Copy/pin inputs and binary; offline validate original YAML before normalization. Produce jobs=1/group_jobs=1 and 2 variants, alternate order for >=3 pairs, use existing plan/run lock protocol and collect report.json and timings.
- [x] RED tests for mismatched coverage/Profile/seed/contracts, failed or skipped cases, cleanup residue, missing overlap and comparable successful reports.
- [x] Implement fail-closed comparison and subprocess execution without arbitrary shell. Per-command logs/exit/status and summary retain evidence even on failure; existing output directories refused.
- [x] Verify Python tests and exercise local CLI help/validation. No claims of improvement from fake resources.

## Task 4: Documentation, field verification and final review

Files: README.md, configs/suites/README.md, docs/{resource-concurrency.md,group-parallel-execution.md,cache-resource-lifecycle.md}, docs/resource-concurrency-20261112-validation.md.
- [x] Explain roles of mode/slot, canonical ownership defaults, pilot entry, interpretation of scheduling reasons and phased rollout. Correct obsolete cache-only/remote-managed claims where relevant.
- [x] Run full Go/Python checks, build frozen binary, and request fresh code review via requesting-code-review skill; fix important issues.
- [x] Read-only probe node40 binary/template/lock/resources. If environment is available, validate two resource sets and run >=3 paired client and pure-cache trials; otherwise record concrete blocker without weakening locks or assertions.
- [x] Report local delivery separately from live acceptance and update plan/ledger with exact evidence and outstanding constraints.

## Execution ledger

- Pre-flight: tasks 2 and 3 share the self-contained pilot format; task 3 consumes additive task-1 scheduling fields but never depends on them to decide test pass/fail.
- Ruling: implement inline because work shares schema/report interfaces; use one fresh final review. User already authorized implementation.
- Ruling: workspace has no Git repository; preserve a task-local pre-edit snapshot and record changed paths instead of committing.
- Initial baseline attempt failed before runner/config setup because the default module cache is read-only. Repeat with GOMODCACHE=/tmp/go-auto-analysis-mod and GOCACHE=/tmp/go-auto-build-cache.

- Task 1: complete — additive scheduling/monotonic execution interval evidence; original allocation decisions unchanged.
- Task 2: complete — 126 redundant modes removed from 9 managed suite files; parsed YAML otherwise identical; new independent client/cache pilots and actual-engine cache overlap test pass.
- Task 3: complete — Python paired runner validates semantic equivalence, actual interval overlap and signal-safe cleanup; six targeted tests pass, including subprocess tests.
- Review: two Important findings (dispatch peak is not actual overlap; SIGTERM cleanup) reproduced RED and fixed GREEN. Fresh reviewer rechecked both and found no remaining important issues.
- Ruling: retain pre-existing internal/control/controller.go:33 duplicate stdout/stderr JSON tag; global go vet reports it, focused vet excludes the unchanged package. No unrelated production fix.
- Live pilot started on node40 under existing cluster40/environment-locks; private root resource-concurrency-20261112-1, client ports11251/11252, cache51351/51352. Both versions f018b8dc2, client base buffer_pool_mb=32 fixed across all paired trials.

- Local final verification: all Go packages PASS; 28 Python tests PASS; targeted runner -race PASS; go vet for runner/report/config PASS; generated case and suite docs --check PASS. bin/dingofs-test updated to the frozen protocol-20 binary; previous binary retained in task-local snapshot.
- Client field trial: six runs, 24 case instances PASS, actual interval peaks 1/2; medians 6.877s -> 3.576s (-48.00%).
- Pure-cache field trial: six runs, 24 case instances PASS, actual interval peaks 1/2; medians 396.883s -> 198.593s (-49.96%). Member offline/delete confirmation and all cleanup waits retained.
- Final audit PASS: all 24 cache sessions closed, no quarantine/cleanup errors, all 24 owned members removed, no owned process/mount/listening pilot port; three borrowed members unchanged, canonical cluster40 environment ready and unlocked. vmstat retained; no swap activity, peak I/O wait 40%, so performance claims remain limited to these paired trials.
- Delivery complete: live summaries, reports, inputs, logs and audit archived in docs/resource-concurrency-20261112-reports/live; exact results and rollout boundaries in [docs/resource-concurrency-20261112-validation.md](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/resource-concurrency-20261112-validation.md). Formal defaults and existing exclusivity policies remain unchanged.
