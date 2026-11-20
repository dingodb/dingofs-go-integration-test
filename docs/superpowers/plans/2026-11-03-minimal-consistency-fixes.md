# Minimal Consistency Fixes Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans to implement the already approved tasks inline, with test-driven-development and verification-before-completion.

**Goal:** Correct four demonstrated validation/test defects without expanding the framework.

**Architecture:** Keep the existing loader, supervisor protocol, scenario handlers and scheduler. Add contract validation at configuration load; repair mutation evidence and the test fixture; constrain rename reads by the publication progress observed when each read completes.

**Tech Stack:** Go 1.24, standard library, existing yaml.v3 dependency.

**Spec:** The four changes approved in this conversation; existing boundaries in `dingofs-test-design.md` and `docs/superpowers/specs/2026-10-16-controlled-case-concurrency-design.md`.

## Global Constraints

- Preserve bounded-convergence defaults, first-read close-to-open behavior, `jobs=1–4`, and `group_jobs=1`.
- Preserve the 10-second maximum consistency window and rename workload of 200 rounds with 1 MiB versions.
- No new dependencies, distributed leases, generic actor runtime, or history checker.
- This directory has no Git metadata: retain before snapshots, a progress ledger and unified diffs in `/tmp`.

## Review Focus

- Omitted contracts still default to bounded-convergence.
- Every selected case must support the chosen contract, including mixed lists and v2 suites.
- Lost mutation replies remain unknown and are not retried; target errno remains a known result.
- A read may observe a version whose rename request overlaps it, before the rename reply.
- Unpublished future content must not be accepted merely because its bytes were precomputed.

## Task 1: Validate case contract compatibility

Files: `internal/config/load.go`, `internal/config/load_test.go`, `internal/config/suites_v2_test.go`.

- [x] Add `TestLoadCaseConsistencyContracts` and `TestSuiteV2RejectsUnsupportedCaseContract`; unsupported combinations fail and supported/default combinations retain their contract.
- [x] Run these tests and confirm rejection assertions fail before implementation.
- [x] Validate `Scenario.Definition.Requirements.ConsistencyContracts` in the existing case selection loop; identify group, case and contract in errors.
- [x] Run configuration tests.

## Task 2: Preserve unknown mutation outcomes

Files: `internal/executor/supervisor_linux.go`, `internal/executor/protocol_test.go`.

- [x] Add real-helper tests that drop replies after `write_sync` and `rename_replace`; assert one request, unknown event, and the completed target-side mutation.
- [x] Observe the missing unknown classification, then extend the existing mutation operation list.
- [x] Run mutation/protocol tests, including known errno and cancellation paths.

## Task 3: Remove redundant fixture decoding

File: `internal/executor/protocol_test.go`.

- [x] Retain the reproduced original race failures and the temporary-overlay comparison as the regression evidence.
- [x] Decode each response once in `faultWriter.Write`, preserving all fault branches.
- [x] Run the two remount integration tests and fault injection tests with race enabled, without overlay, unchanged payloads/deadlines/assertions.

## Task 4: Bound rename observations by publication progress

Files: `internal/cases/rename_overwrite_atomicity.go`, its tests, and the two rename scenario definition files.

- [x] Add `TestRenameOverwriteRejectsUnpublishedVersion` and `TestRenameOverwriteAllowsInFlightVersion` using real local files and controlled publication boundaries.
- [x] Confirm the future-version rejection test fails on the original implementation.
- [x] Record the latest generation immediately before issuing rename; capture it immediately after each read, before signaling readiness; restrict accepted versions accordingly.
- [x] Run both metadata/cache atomicity tests and document the observation boundary in existing scenario definitions.

## Final verification

- [x] Run `go test ./... -count=1` and `go vet ./...`.
- [x] Run race checks for affected packages and scheduler/environment dependencies.
- [x] Review the snapshot diff with a fresh reviewer; address material findings with regression tests.
- [x] Build the helper and perform a small run on an available existing test environment, recording the exact selected scope and result.
