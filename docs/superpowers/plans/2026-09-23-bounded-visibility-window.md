# Bounded Cross Client Visibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Accept transient cross-client stale reads for at most ten seconds after each writer mutation, and report convergence time.

**Architecture:** The two-client group accepts an optional `consistency_window` duration, defaulting to `10s` and rejecting values over `10s`. The scenario polls fresh reader operations after each write and delete, tolerates temporary content mismatch or absence, and records elapsed time in the check ledger.

**Tech Stack:** Go, YAML v3, existing framed helper protocol and check ledger.

**Spec:** User requirement on 2026-09-23: inconsistent reads within ten seconds are allowed; convergence later than ten seconds fails.

## Global Constraints

- The deadline starts when the writer's close or remove operation returns.
- Each of the first write, overwrite, and remove has its own maximum ten-second window.
- The reader opens the file for each poll; transient content mismatch is allowed within the window, while transport and system errors fail immediately.
- Existing single-client cases retain their semantics.

## Review Focus

- Reader seeing version 1 briefly after version 2 must pass if version 2 arrives within the window.
- Reader seeing version 1 after the deadline must fail with elapsed evidence.
- Reader seeing unexpected bytes must pass if correct content arrives within the window, and fail if it does not.
- A context deadline shorter than the consistency window must remain an execution error.
- YAML values over `10s`, zero, or malformed must be rejected.

---

### Task 1: Ledger duration evidence

**Files:** `internal/check/ledger.go`, `internal/check/ledger_test.go`, `internal/cases/catalog.go`.

- [x] Write a failing check test that records elapsed and limit durations, passing within the limit and failing above it.
- [x] Run focused tests to verify the new test fails, implement the duration check, and rerun.

### Task 2: Bounded polling

**Files:** `internal/cases/cross_client.go`, `internal/cases/cross_client_test.go`, `internal/cases/catalog.go`.

- [x] Write tests for brief stale data, never-converging data, unexpected bytes, and deletion lag.
- [x] Run tests to verify failure, implement per-mutation polling and check evidence, then rerun.

### Task 3: YAML contract and runner propagation

**Files:** `internal/config/load.go`, `internal/config/load_test.go`, `internal/environment/spec.go`, `internal/runner/run.go`, `internal/runner/dual.go`, `configs/local/16-tikv.yaml`, `configs/local/16-tikv-cross-node.yaml`.

- [x] Write a config test that accepts `10s`, rejects larger/invalid values, and carries the value to the group.
- [x] Run the failing test, implement parsing and propagation, then run focused tests.

### Task 4: Documentation and live verification

**Files:** `docs/p01-p04-usage.md`, `docs/16-tikv-overwrite-visibility.md`, `docs/16-tikv-cross-node-validation.md`.

- [x] Explain the ten-second semantics and update the sample YAML.
- [x] Run `go test ./...`, `go test -race ./...`, `go vet ./...`, and build the static helper.
- [x] Deploy the same helper to 17/18 and execute the committed cross-node YAML with sufficient overall timeout.
- [x] Record the report result, elapsed values, and any remaining issue.

## Verification evidence

- Focused config/case/runner tests, `go test ./...`, `go test -race ./...`, and `go vet ./...` passed on 2026-09-23.
- Static helper SHA-256 `4915bc40297144af55aec074800245b49a8d84c218fe053fd3991ea789e4a664` was verified on controller and nodes 16/17/18.
- Committed YAML plan returned READY. Live 17 writer / 18 reader report `/tmp/dingofs-test-17-18-results/e70257e83b0a9ff1e7908e77f5843a6f/report.json` returned PASS; convergence durations: 14.238933ms, 122.037468ms, 831.121086ms; group Closed without cleanup error.
- Node 16 local normal/RDMA report `/home/sunjj/dingofs-test/16-tikv/results/e20fdaa2da9e9ff8c7228f1cabfc0e9e/report.json` returned PASS for all three cases; visibility convergence durations: 32.055319ms, 234.92157ms, 620.187002ms; groups Closed without cleanup error.
