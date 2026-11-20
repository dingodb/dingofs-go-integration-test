# Write-during-read CTO Correction Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make `data.write_during_read_consistency` validate reopen visibility while retaining held-FD behavior as non-gating evidence.

**Architecture:** Add a small deterministic classifier for held-FD bytes, record it through existing visibility observations, then explicitly close and reopen before the required v2 checks. Keep the legacy non-final contract unchanged.

**Tech Stack:** Go, existing case/check/report packages, Go tests, live cluster40 runner.

**Spec:** `docs/superpowers/specs/2026-11-17-write-during-read-cto-design.md`

## Global Constraints

- Do not modify `/mnt/disk3/sun-ai/dingofs`.
- Old-FD observations are diagnostic only.
- Required PASS checks apply only after close and reopen.

## Review Focus

- Old FD returns full v1: classify without failing the case.
- Old FD returns full v2: classify without failing the case.
- Old FD returns mixed v1/v2: retain digest and classification without failing.
- Old FD returns unrelated/short data: classify `OTHER` and retain the first mismatch.
- Reopen still returns stale data: required checks must fail.

---

### Task 1: Reopen behavior and held-FD diagnostics

**Files:**
- Modify: `internal/cases/held_fd_semantics.go`
- Modify: `internal/cases/direct_final_consistency_test.go`
- Test: `internal/cases/held_fd_semantics_test.go`

**Interfaces:**
- Produces: `classifyHeldVersion(actual, v1, v2 []byte) (outcome string, firstOther int)`.
- Consumes: `CaseContext.Observations`, `HeldFileClient`, existing `Checks.Length` and `Checks.Content`.

- [ ] Add failing tests for all four diagnostic classifications, close/reopen call order, and stale-after-reopen failure.
- [ ] Run `go test ./internal/cases -run 'WriteDuringRead|HeldVersion|DirectFinalBoundaries'` and confirm RED.
- [ ] Implement the classifier, diagnostic observation, explicit close/reopen, and required reopen checks.
- [ ] Re-run the targeted tests and confirm GREEN.

### Task 2: Definition and regression verification

**Files:**
- Modify: `internal/cases/definitions/data/write_during_read_consistency.yaml`
- Modify: `docs/superpowers/specs/2026-11-11-next-20-inode-metadata-io-design.md`
- Test: `internal/cases/contract_test.go`

**Interfaces:**
- Consumes: required keys `reopen-length`, `reopen-content` from Task 1.

- [ ] Add/update the contract assertion first and confirm it fails against the old definition.
- [ ] Update the definition and historical design wording to close-to-open plus diagnostic semantics.
- [ ] Run targeted contract/case tests, then `go test ./...`.
- [ ] Build `bin/dingofs-test-runner`, verify `/mnt/disk3/sun-ai/dingofs` remains unchanged from its recorded pre-task status, and run the corrected case on cluster40.
