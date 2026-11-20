# Chunk Boundary Partial Overwrite Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a Managed two-client test of partial overwrite and truncate at the 64 MiB chunk boundary, including verification after controlled remount.

**Architecture:** Extend bounded POSIX helper operations, then use streaming SHA-256 and small positioned reads in a six-file case. Generalize the existing remount ownership handoff to a manifest while preserving the single-payload path.

**Tech Stack:** Go, YAML case definitions, Linux POSIX operations, existing runner and helper protocol.

**Spec:** `docs/superpowers/specs/2026-10-12-chunk-boundary-partial-overwrite-design.md`

## Global Constraints

- Six flat files, initial length `64 MiB + 64 KiB`, offsets/target lengths `64 MiB - 1`, `64 MiB`, `64 MiB + 1`, and 4 KiB overwrite segments.
- Independent Managed writer and reader using the existing no-local-cache, no-remote-cache, no-writeback profile; reject Attached mode.
- Full digest bytes across two phases: `805699584`; metadata convergence window: 10 seconds; 40-cluster total timeout: 45 minutes.
- Preserve existing 16 MiB `ReadFile` limit and single-payload remount behavior; no recursive deletion on reclaim failure.
- This workspace has no `.git`; omit commit steps and verify changes in place.

## Review Focus

- Negative or overflowing offset: `PwriteSync` and `ReadAt` reject before touching the file (Task 2 tests).
- Short/partial positioned write: loop until all 4096 bytes are written or return an error (Task 2 test).
- File replacement between ownership check and open/digest: reject mutation or reclaim (Tasks 2 and 4 tests).
- Extra or linked file in reclaim directory: reject ownership and retain directory (Task 4 tests).
- Correct digest with wrong byte count, or vice versa: fail and do not credit verified bytes (Task 1 tests).

---

### Task 1: Digest evidence in check ledger

**Files:** Modify `internal/check/ledger.go`; test `internal/check/ledger_test.go`.

**Interfaces:** Produce `(*Ledger).Digest(key, expectedSHA256, actualSHA256 string, expectedSize, actualSize int64) error`; credit `actualSize` only when both digest and length match.

- [ ] Add failing tests for matching digest/length, mismatched digest, mismatched length, malformed SHA-256, and no credit on failure. Run `go test ./internal/check` and confirm failure.
- [ ] Implement `Digest` with the existing check recording style and strict 64-character hexadecimal SHA-256 validation. Run `go test ./internal/check` and confirm pass.

### Task 2: Bounded owned-file POSIX operations

**Files:** Modify `internal/drivers/posix/root_linux.go`; test `internal/drivers/posix/root_linux_test.go`.

**Interfaces:** Produce `(*Root).PwriteSync(path string, offset int64, data []byte) error`, `(*Root).TruncateSync(path string, size int64) error`, `(*Root).DigestFile(path string) (sha256 string, size int64, err error)`, and `(*Root).ReadAt(path string, offset int64, size int) ([]byte, error)`.

- [ ] Add failing tests for exact three boundary offsets, full digest/size and EOF, invalid offset/size, 4 KiB write/read limits, 65 MiB + 64 KiB digest cap, unowned/linked/replaced files, and a forced short-write path. Run `go test ./internal/drivers/posix` and confirm failure.
- [ ] Implement ownership and identity checks around `O_NOFOLLOW` opens; use one FD for truncate and fsync, loop positioned writes, stream digest to EOF, and return an empty slice at EOF. Run `go test ./internal/drivers/posix` and confirm pass.

### Task 3: Helper protocol and supervisor methods

**Files:** Modify `internal/executor/protocol.go`, `helper_linux.go`, `supervisor_linux.go`; test `internal/executor/protocol_test.go` and `local_linux_test.go`.

**Interfaces:** Produce supervisor `WriteAtSync(ctx context.Context, path string, offset int64, data []byte) (OpResult, error)`, `TruncateSync(ctx context.Context, path string, size int64) (OpResult, error)`, `DigestFile(ctx context.Context, path string) (string, int64, OpResult, error)`, and `ReadAt(ctx context.Context, path string, offset int64, size int) ([]byte, OpResult, error)`. Add frame offset and digest fields; bump protocol and Build identifiers.

- [ ] Add failing local-helper tests for four operations, EOF, bounds rejection, and incompatible handshake; verify with `go test ./internal/executor`.
- [ ] Add the helper switch branches and supervisor request/response methods. Preserve event recording and unknown-mutation treatment for interrupted `pwrite_sync`/`truncate_sync`. Run `go test ./internal/executor` and confirm pass.

### Task 4: Safe six-file reclaim

**Files:** Modify `internal/drivers/posix/root_linux.go`, `internal/executor/protocol.go`, `helper_linux.go`; test `internal/drivers/posix/root_linux_test.go` and `internal/executor/local_linux_test.go`.

**Interfaces:** Produce `posix.FileClaim{Name string; Size int64; SHA256 string}` and `posix.OpenReclaimedManifestAt(mount, subdir, runID, instanceID, token string, files []FileClaim) (*Root, error)`; add `StartSpec.ReclaimFiles []posix.FileClaim` while retaining existing single-file fields.

- [ ] Add failing reclaim tests for exact six files plus `.owner`, missing/extra/link/modified files, wrong token, and digest-time identity change; confirm rejected claims leave files present.
- [ ] Implement exact directory-entry comparison and streaming size/digest checks before ownership transfer. Route legacy `payload` reclaim through the same engine without changing its external behavior. Run POSIX and executor tests.

### Task 5: Remount manifest callback and identity verification

**Files:** Modify `internal/cases/catalog.go`, `internal/runner/remount.go`; create `internal/runner/remount_manifest_test.go`.

**Interfaces:** Produce `cases.ExpectedFile{Name string; Size int64; SHA256 string}` and `CaseContext.RemountFiles func(context.Context, []ExpectedFile) (Client, bool, error)`; keep `Remount` for existing cases.

- [ ] Add failing runner tests for manifest transfer, PID/start-time/mount-ID/source change, restart failure isolation, and old single-payload behavior. Run `go test ./internal/runner`.
- [ ] Generalize the current restart closure, write and fsync `.owner`, pass six claims to the new writer helper, then start reader. Preserve current report identity evidence and cleanup policy. Run `go test ./internal/runner`.

### Task 6: Deterministic boundary case and YAML contract

**Files:** Create `internal/cases/chunk_boundary_partial_overwrite.go`, `internal/cases/chunk_boundary_partial_overwrite_test.go`, `internal/cases/definitions/data/chunk_boundary_partial_overwrite.yaml`; modify `internal/cases/catalog.go`, `registry.go` and any case definition index as needed.

**Interfaces:** Add case ID `data.chunk_boundary_partial_overwrite`; use Task 3 methods and Task 5 `RemountFiles`. Expected hashes are computed from the deterministic six-file plan, independent of observed file contents.

- [ ] Add failing case tests with a small parameterized boundary fixture for all six plans, expected digests, guards, EOF, metadata-before-digest convergence, and two-phase `805699584` byte accounting. Run `go test ./internal/cases`.
- [ ] Implement six synchronized writes, three 4 KiB positioned writes, three synchronized truncates, first-phase reader checks, controlled remount, and identical second-phase checks. Required YAML checks name each file's size/digest/guard-or-EOF in both phases; set `min_verified_bytes: 805699584`. Run case tests and the catalog validator.

### Task 7: Runner and 40-cluster admission

**Files:** Modify `internal/runner/run.go`, `internal/config/load.go` and tests; modify the 40-cluster YAML and coverage inventory/documentation that currently lists the legacy gap.

**Interfaces:** Dispatch the new ID through the remount runner; reject Attached mode; add the case to the no-cache consistency group and strict required list; bump coverage version to v17 and timeout to `45m`.

- [ ] Add failing config/runner tests for Managed admission, Attached rejection, and required-case resolution. Run `go test ./internal/config ./internal/runner`.
- [ ] Wire dispatch and YAML, update coverage documentation with the flat-layout difference. Run `go test ./...`, `go vet ./...`, catalog validation, and 40-cluster `plan`.
- [ ] Create a temporary selected-case 40-cluster config, run only `data.chunk_boundary_partial_overwrite`, inspect report and logs for all six files/two phases, remount identities, `805699584` verified bytes, and cleanup. Promote coverage status only after this passes.
