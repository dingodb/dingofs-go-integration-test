# Filesystem Features Group Consolidation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rename the configuration to filesystem features and consolidate it from 22 one-Case Groups to 9 topology- and side-effect-based Groups with concise stable names.

**Architecture:** Cases that share the same client topology, profile and consistency contract execute sequentially in one managed-client lifecycle. Filesystem-control operations remain separated from ordinary semantics, while warmup and trash retain dedicated Groups because of their distinct side effects.

**Tech Stack:** YAML v3 configuration, Go configuration loader/tests, generated Markdown coverage documentation.

**Spec:** `docs/superpowers/specs/2026-11-12-filesystem-semantics-groups-design.md`

## Global Constraints

- Preserve all 22 Cases and their functional ordering.
- Preserve profiles, bindings, consistency contracts, authorization requirements, `run.timeout`, output path, `jobs`, and `group_jobs`.
- Do not enable additional concurrency.
- Do not provide runtime aliases for old Group or Suite names.
- Keep dated reports, historical snapshots, and machine evidence unchanged.
- The workspace has no usable Git metadata, so replace commit steps with plan-ledger updates.

## Review Focus

- A Case lost or duplicated during many-to-one Group consolidation: assert the exact 22-Case flattened inventory once.
- A cross-client Case accidentally placed in a single-client Group: assert role sets and bindings for all 9 Groups.
- `scope` and `nested/scope` subdir layouts mixed: assert each reader's exact `subdir` value.
- Filesystem-control authorization weakened: run CLI tests for denial without, and acceptance with, `--allow-filesystem-control`.
- Current scripts retain removed names: scan active source/config/current docs while excluding historical artifacts.

---

## Execution status

- Tasks 1–3 are implemented: `filesystem-features.yaml` contains 9 Groups and the exact 22 original Cases; current references and the migration table are updated.
- RED was observed for the missing new file; the focused configuration and CLI authorization tests pass after implementation.
- The filesystem-features file passes validation with `40-dingostore.yaml`; 30 Python tool tests pass.
- Ruling: after this change and a concurrent inode consolidation, the repository-wide Group total was 102 rather than the planned standalone 117. A later, still-invalid Attached expansion adds more Groups, so no final repository-wide total is claimed until that configuration validates. Filesystem-features itself reduces 22 Groups to 9 as specified.
- Final repository-wide verification is currently blocked by an unrelated concurrent edit to `configs/suites/attached/16-tikv.yaml`: `cross-node-file-operations` mixes Cases that reject its single consistency contract. Full `go test ./...`, coverage generation, and validation of all active Suites correctly fail on that Attached contract conflict. This plan does not modify the unrelated Attached design.

### Task 1: Lock the consolidated configuration contract

**Files:**
- Modify: `internal/config/suite_coverage_test.go`
- Modify: `internal/cli/cli_test.go`

**Interfaces:**
- Consumes: YAML loader `LoadSelectionEnvironmentFile` and CLI `plan` behavior.
- Produces: regression expectations for `filesystem-features-all`, the 9 Group IDs, exact Case lists, and authorization behavior.

- [ ] **Step 1: Replace the one-Case expectations with the new contract**

Rename the coverage test to describe 9 Groups and 22 Cases. Assert exact Group-to-Case lists, a flattened list containing each expected Case once, exact client roles/bindings/contracts, and exact subdir reader paths.

- [ ] **Step 2: Update CLI authorization tests to select `quota-control`**

Keep assertions that planning fails without `--allow-filesystem-control` and succeeds with it.

- [ ] **Step 3: Run the tests to verify RED**

Run: `go test ./internal/config ./internal/cli`

Expected: FAIL because `filesystem-features-all` and the 9 new Groups do not exist yet.

### Task 2: Consolidate the YAML configuration

**Files:**
- Rename: `configs/suites/managed/filesystem-semantics.yaml` to `configs/suites/managed/filesystem-features.yaml`

**Interfaces:**
- Consumes: the Group mapping specified by Task 1 and the approved design.
- Produces: Suite `filesystem-features-all` selecting 9 Groups and all 22 Cases.

- [ ] **Step 1: Replace 22 Groups with the 9 approved Groups**

Use `cross-client-core`, `xattr-local`, `xattr-cross-client`, `subdir-scope`, `subdir-nested`, `quota-control`, `dirstat-control`, `warmup-control`, and `trash-control`. Preserve case order, client declarations, profiles and contracts from the source Groups.

- [ ] **Step 2: Rename the Suite**

Replace `filesystem-semantics-20` with `filesystem-features-all`, selecting the 9 Groups in the approved order. Leave the existing run settings unchanged.

- [ ] **Step 3: Run targeted tests to verify GREEN**

Run: `go test ./internal/config ./internal/cli`

Expected: PASS.

### Task 3: Migrate current references and document the rename

**Files:**
- Modify: `internal/config/consolidation_test.go`
- Modify: `configs/environments/README.md`
- Modify: `docs/suite-selection.md` if the Suite is listed there
- Create: `docs/filesystem-features-migration.md`
- Generate: `docs/generated/suite-coverage.md`

**Interfaces:**
- Consumes: new Group and Suite IDs from Task 2.
- Produces: current examples and generated documentation that only use active names, plus a complete old-to-new migration table.

- [ ] **Step 1: Update active code and documentation references**

Map duplicate-coverage expectations to `subdir-nested` and update CLI examples to `quota-control`. Do not edit dated/historical artifacts.

- [ ] **Step 2: Add the migration table**

Document the file rename, all 22 old Group names, their 9 replacements, and `filesystem-semantics-20` to `filesystem-features-all`. State that old names have no runtime alias.

- [ ] **Step 3: Regenerate and check coverage documentation**

Run: `go run ./cmd/dingofs-test-runner-suite-doc && go run ./cmd/dingofs-test-runner-suite-doc --check`

Expected: PASS; coverage reports 117 Groups and 212 Case instances, with the filesystem file showing 9 Groups and 22 Cases.

### Task 4: Verify behavior and repository consistency

**Files:**
- Modify: `docs/superpowers/plans/2026-11-12-filesystem-semantics-groups.md` (completion ledger only)

**Interfaces:**
- Consumes: all prior task outputs.
- Produces: recorded evidence that the migration is complete without coverage or behavior loss.

- [ ] **Step 1: Build the current CLI and validate all active Suite files**

Build a temporary `dingofs-test`; validate Attached Suites with `configs/environments/16-tikv.yaml` and Managed Suites with `configs/environments/40-dingostore.yaml`.

Expected: all 10 active files are valid.

- [ ] **Step 2: Scan for stale active references**

Search source, active configs, and current documentation for the removed Suite and Group names. Exclude test migration mappings, the migration table, dated reports, snapshots, and `.legacy`.

Expected: no unintended active references.

- [ ] **Step 3: Run full verification**

Run: `go test ./...`

Run: `python3 -m unittest discover -s tools -p 'test_*.py'`

Expected: both PASS.

- [ ] **Step 4: Record completion evidence**

Check all plan boxes and append commands, counts, and any approved deviation from the design.
