# Fdatasync Open-FD Crash Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Verify that data acknowledged by `fdatasync` survives a precise writer-client SIGKILL while the write FD is still open.

**Architecture:** Add a held `write_datasync` helper operation and a dedicated case. Reuse the existing Managed crash runner for owned PID targeting, restart evidence, a fresh independent reader, and guarded namespace reclaim.

**Tech Stack:** Go, Linux `fdatasync`, existing executor protocol and YAML suite.

**Spec:** Confirmed next case from `dur_client_after_fdatasync_sigkill_no_cache.yaml` in the DingoFS reference repository. This implementation uses a fresh independent reader after client restart; the original reader is not kept mounted through the restart.

## Global Constraints

- Keep the FD open until the writer client has received SIGKILL. Do not issue `ReleaseFile` in the case before the crash callback.
- The crash target must be the owned Managed writer process, verified by the existing runner. Preserve first-read integrity and guarded cleanup semantics.
- Run the scenario with cache store none, stage disabled, and no remote cache group.
- Do not overwrite existing deployed helper binaries.

## Review Focus

- Empty payload must be rejected by the helper API.
- Multi-frame writes must call `fdatasync` only after the final frame and keep the FD open.
- A failed `fdatasync` must fail the case before SIGKILL.
- A corrupt or missing first reader observation must fail without retrying the bad data.
- Interrupted crash or cleanup must retain ownership evidence and not delete an unverified file.

### Task 1: Held fdatasync protocol

**Files:** `internal/executor/helper_linux.go`, `internal/executor/supervisor_linux.go`, `internal/executor/datasync_open_test.go`.

**Interfaces:** `(*Supervisor).WriteFileDataSyncOpen(context.Context, string, []byte) (OpResult, error)`; helper operation `write_datasync`.

- [x] Add a failing protocol test that verifies bytes, an open helper FD, operation name, release behavior and empty input rejection.
- [x] Run that test and observe the expected missing-method failure.
- [x] Implement the operation using `syscall.Fdatasync` on the final frame; keep the FD open and include it in mutation timing/error classification.
- [x] Run focused executor tests.

### Task 2: Crash case and contract

**Files:** `internal/cases/fdatasync_crash_recovery.go`, its test, `catalog.go`, `registry.go`, `crash_diagnostics.go`, `data_parameters.go`, `contract_test.go`, definition YAML and registry ID test.

**Interfaces:** `DataSyncClient.WriteFileDataSyncOpen`; case ID `data.fdatasync_open_crash_recovery`.

- [x] Add a failing case test that asserts the FD is still open when the crash callback runs, and that bad first reads fail.
- [x] Run it red; implement the case with 32 KiB deterministic payload and existing strict CTO observation after restart.
- [x] Register the case with `client.remount` and `client.crash`, mark a non-diagnostic crash boundary, update contract fixture and catalog assertions.
- [x] Run focused case tests.

### Task 3: Configuration and verification

**Files:** `profiles/client-cache-modes.yaml`, `configs/suites/managed/crash-boundaries.yaml`, `internal/runner/concurrency_policy.go`, suite coverage test and generated docs.

- [x] Add a stage-off no-cache profile and a dedicated Group/Suite for this case; leave existing Groups unchanged.
- [x] Update coverage and policy tests, regenerate catalogs and run `go test ./... -count=1`.
- [x] Build and stage a uniquely named helper/config bundle on 40; run plan, then the dedicated Suite.
- [x] Archive the report, inspect cleanup and process residue, and document the result and limits.
