# Executable Case Parameters Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development or executing-plans.

**Goal:** Make declared YAML parameters executable and verification expectations input-derived.
**Architecture:** Catalog validates per-case parameters and binds them to a private copied context. Handlers use shared parsed accessors. Per-family validation computes required byte coverage. Fixed descriptive values move to design metadata.
**Tech Stack:** Go 1.24, yaml.v3.
**Spec:** docs/superpowers/specs/2026-11-10-case-parameters-design.md

## Constraints
Preserve case IDs, default behavior and required check IDs. No actual cluster operations. Reject invalid inputs before execution. Keep expected data independent of actual reads.

## Tasks
- [x] Framework: parameter parsing, binding, design metadata, catalog tests for changed YAML and invalid inputs.
- [x] Data/fs: migrate data handlers, constraints and dynamic coverage; test nondefault execution and corruption.
- [x] Cache: migrate cache handlers and definitions; test nondefault data and coverage.
- [x] Metadata: migrate metadata handlers and definitions; test nondefault execution and constraints.
- [x] Integration: update docs/generated catalog, run Go suite, independent review and fix findings.

## Review focus
Unsafe names, zero/oversized allocations, stale hardcoded expected lengths, verification coverage counting errors, recovery filenames matching runner ownership manifests.

## Execution decisions
- Existing user approval covers implementation; no additional approval gate.
- Fixed lifecycle, publication choreography and file layouts are design metadata. Remaining parameters are validated execution inputs.
- Optional explicit min_verified_bytes is an additional floor; parameter-derived coverage cannot be weakened.
- Backend limits are enforced at definition load, including 16MiB full reads, 65MiB+64KiB boundary files, 4KiB positioned writes and 64KiB CTO append increments.
- The workspace does not provide usable Git metadata; changes are applied directly without commits.
- Independent final review reported no remaining important findings.

## Verification
- Full final `go test ./...` passed (cases 200.409s; executor 122.401s; runner 0.751s). Log: /tmp/go-auto-parameters-final.log.
- `go run ./cmd/dingofs-test-runner cases validate`: 53 definitions valid.
- `go run ./cmd/dingofs-test-runner-cases-doc --check`: passed after regeneration.
- Nondefault YAML execution and corruption tests passed across data, cache and metadata families. No live cluster runs.
