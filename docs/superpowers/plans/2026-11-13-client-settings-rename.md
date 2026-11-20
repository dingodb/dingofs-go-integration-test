# Client Settings Rename Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rename the public YAML path `environment.clients.defaults` to `environment.clients.settings` everywhere, with no compatibility alias and no runtime behavior change.

**Architecture:** Rename the YAML-facing document field while retaining the existing internal adapter into runtime configuration. Migrate every executable configuration, fixture, renderer, and document, then reject `defaults` with a destination-aware error.

**Tech Stack:** Go, YAML v3, Python unittest, repository YAML and Markdown.

**Spec:** `docs/superpowers/specs/2026-11-13-unified-environment-layout-design.md`

## Global Constraints

- Only `environment.clients.settings` is accepted; `environment.clients.defaults` is rejected.
- Parsed runtime values and precedence remain unchanged.
- Current executable inputs are migrated; historical evidence and explicit legacy fixtures remain untouched.
- Git operations remain unavailable in the current sandbox because `.git` is masked read-only.

## Review Focus

- A `defaults` key must fail with an error naming `environment.clients.settings`.
- Inline and external environments must decode `settings` identically.
- Empty `settings` must not change Attached client binding.
- Managed binary, base config, runtime, work root, helper, and lifecycle values must survive adaptation.
- Rendered CI YAML must emit `settings`, never `defaults`.

---

### Task 1: Rename the public decoder field

**Files:**
- Modify: `internal/config/load.go`
- Modify: `internal/config/environment_file.go`
- Modify: `internal/config/unified.go`
- Test: `internal/config/environment_file_test.go`

**Interfaces:**
- Consumes: the existing `environmentClientsDocument` and `adaptEnvironmentLayout` adapter.
- Produces: `environment.clients.settings` decoding and an explicit rejection error for `environment.clients.defaults`.

- [x] Add tests for successful `settings` decoding and destination-aware `defaults` rejection.
- [x] Run the focused tests and verify they fail against the current decoder.
- [x] Rename the YAML-facing field and update the adapter and legacy-layout validation.
- [x] Run focused and full `internal/config` tests, recording unrelated baseline failures separately.

### Task 2: Migrate repository inputs and tooling

**Files:**
- Modify: current YAML under `configs/`, `examples/`, and `internal/runner/testdata/`.
- Modify: `tools/render_ci_environment.py`
- Modify: relevant Python and Go fixtures/tests.

**Interfaces:**
- Consumes: the `settings` schema from Task 1.
- Produces: current repository inputs and generated YAML containing no `clients.defaults`.

- [x] Change current inputs and expected output from `defaults` to `settings`, excluding evidence and explicit legacy fixtures.
- [x] Update the CI renderer and its expected output tests.
- [x] Run config, runner, CLI, executor compile, and Python tool tests.
- [x] Scan current YAML and renderer output for remaining `clients.defaults` declarations.

### Task 3: Update documentation and final verification

**Files:**
- Modify: `README.md`
- Modify: relevant Markdown under `docs/`
- Modify: `.superpowers/sdd/2026-11-13-unified-environment-layout/progress.md`

**Interfaces:**
- Consumes: the final public schema and verification evidence from Tasks 1–2.
- Produces: documentation that exclusively teaches `clients.settings` and an accurate verification ledger.

- [x] Replace current documentation examples and prose with `clients.settings`, retaining explicit old-format rejection notes where useful.
- [x] Scan current docs, YAML, Python, and Go fixtures for accidental live uses of `clients.defaults`.
- [x] Run the affected verification commands and record exact pass/fail results in the ledger.
- [x] Request an independent review and address findings before completion.
