# Filesystem lifecycle Implementation Plan

> Use superpowers:executing-plans inline; implement and verify each task.

**Goal:** Add explicit existing/create filesystem lifecycle to managed test groups.
**Architecture:** A filesystem package owns bounded CLI calls, validated JSON observations and durable ownership evidence. Config wires policy to groups; runner prepares before clients and cleans after clients.
**Tech Stack:** Go, existing executor, YAML v3.
**Spec:** docs/superpowers/specs/2026-11-11-filesystem-lifecycle.md

## Global Constraints
- No live cluster mutations; credentials referenced through environment variables.
- Legacy configs retain behavior; configured policies fail closed.
- No adoption or deletion on uncertain creation, case failure or client cleanup failure.

## Review Focus
- CLI nonzero exit, error JSON and unsupported JSON must not look like absence.
- Name collisions must never be adopted.
- Cancellation and cleanup failures retain evidence.
- Generated name must propagate through restarts and reports.
- Credentials must not appear in error messages or artifacts.

## Tasks
- [x] Add failing filesystem unit tests for parsing, existing absence, creation collision, cleanup ordering/retention and secret handling; run them.
- [x] Implement internal/filesystem lifecycle and journals; run package tests.
- [x] Wire config validation and managed runner plan/run; add config/runner regression tests.
- [x] Document examples and compatibility; run focused tests, full tests and review changes.

Ruling: user already approved the approach and implementation; continue inline without repeating approval. Workspace has no .git, so edits remain in place and no commits/worktrees are made.

## Verification and review

- filesystem/config/runner full package tests pass: /tmp/go-auto-filesystem-focused-final.log.
- Focused go vet passes: /tmp/go-auto-filesystem-vet.log.
- Independent review fixed journal durability, cleanup uncertainty evidence, legacy plan evidence, and attached-only policy validation. Mixed-mode regressions observed failing before fixes.
- Full-suite attempt found controller fixture failures and example baseline changes; original example was restored and relevant config suite passed. Controller subtests passed on recheck (/tmp/go-auto-filesystem-contract-recheck.log). A subsequent bounded full run timed out in cases/executor at 90s; no full-suite pass is claimed.
- No real DingoFS creation/deletion was executed. Target CLI dialect and actual S3 behavior still require deployment acceptance.
- Existing example preserved; opt-in examples are examples/existing-managed-filesystem.yaml and examples/ci-managed-filesystem.yaml.

## Attached completion (user confirmed final design)

- [x] Validate configured attached mounts as DingoFS without requiring a name. Preserve generic direct --mount via an internal AllowNonDingoFS flag, unavailable in YAML.
- [x] Record structured per-client attached mount evidence in plan/run, merge group reports, render Markdown actual targets.
- [x] Verify optional expected_mount, unnamed config, generic POSIX exception and report formatting; update documentation.


Attached completion verified: environment/runner/report/config/filesystem/cli/tests package tests passed (/tmp/go-auto-attached-verification.log); focused vet passed (/tmp/go-auto-attached-vet.log). Independent review found no concrete issues. No real mount or cluster operations were performed.

## 40-dingofs live acceptance

User explicitly authorized real cluster acceptance. Final create run `43848a3de7aa0257c6f76bb45ac3918e` and existing run `991bcf2fb8df07def267eb6ee5967beb` each passed both smoke/overwrite cases. Target client processes, mounts and port cleared; created filesystem logically DELETED. Two failed-round filesystems intentionally retained, including stale MDS mount records. See docs/40-filesystem-lifecycle-20261111-validation.md.

Live fixes: accept successful Dingo CLI error.code=0 envelopes; initial managed health probe waits ENOENT in supervised helper; normal unmount waits for client natural exit to finish MDS deregistration; delete validates business status rather than process exit alone. Independent code review found no blocking issues. Client graceful-stop timeout retains resources; retrying Stop after a timeout is not part of this acceptance.
