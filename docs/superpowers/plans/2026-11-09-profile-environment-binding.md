# Profile Environment Binding Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Reuse client profiles across environments without embedding a physical cache group name.

**Architecture:** Add mutually exclusive profile cache_group_ref and legacy cache_group. Resolve logical references through environment cache_group_bindings into existing runtime ProfileSpec.CacheGroup. Validate all profile definitions, but require resource resolution only for profiles referenced by configured groups. Entire-document group validation remains intact before CLI selection.

**Tech Stack:** Go, strict YAML v3 parser, existing config tests and CLI validation.

**Spec:** User-approved analysis in this conversation: retain imports and duplicate rejection, split general parameters from physical environment, retain Attached ownership semantics.

## Global Constraints
- No live cluster operations. Keep legacy direct cache_group and old profile file compatible.
- Environment override replaces bindings completely; never merge physical resources from two environments.
- Imported file path restrictions, duplicate rejection and source SHA256 remain unchanged.
- Attached cannot apply profiles. Mixed mode strips Managed-only bindings for Attached validation.

## Review Focus
- Missing, empty, malformed, conflicting refs and bindings must fail clearly.
- Changing --environment must change actual resolved cache group with no suite edits.
- Unused valid library profiles must not require absent resources; malformed definitions still fail.
- Legacy suite runtime profiles must be unchanged after migration.
- Referenced environment files must own bindings; inline bindings cannot shadow them.

### Task 1: Binding and validation
- [x] Add failing tests in internal/config/profile_bindings_test.go for the above inputs, external override and mixed modes.
- [x] Add profile field and environment/document binding maps; resolve only used profiles into runtime specs. Verify config tests.

### Task 2: Migrate presets and document usage
- [x] Split profiles/client-cache-modes.yaml and profiles/client-metadata-cache.yaml; keep legacy 40-dingostore.yaml for old consumers.
- [x] Migrate four current suites, add environment binding, preserve effective profile values using existing migration tests.
- [x] Update profiles/README.md and configuration guide with concrete examples and full-document validation boundary.

### Task 3: Verification and review
- [x] Run config and runner/integration tests, build, vet, and offline validate all migrated suites plus Attached example.
- [x] Review changes with a fresh reviewer and fix substantive findings.

Workspace has no usable Git metadata; edit current authorized workspace without committing. User already authorized implementation; no additional approval gate.

## Verification record

- New binding tests first failed on unknown YAML fields, then passed after implementation.
- Config, runner, environment, DingoFS driver, CLI, executor, report and integration tests passed. Existing execution-baseline test passed after migration.
- Build and targeted go vet passed; four migrated suites and local Attached/Managed examples validated offline.
- Fresh reviewer found no blockers and independently confirmed all 17 effective profiles match the legacy definitions after resolving shared.
- Runtime profile collection excludes wholly unused definitions; source/effective hashes can change while selected client parameters remain identical. This is documented in profiles/README.md.
- No live cluster operations; no Git commit in this workspace.
