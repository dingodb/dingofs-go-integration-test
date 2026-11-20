# Rename Replace Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Allow the rename overwrite atomicity scenario to replace an existing target while preserving owned namespace safeguards.

**Architecture:** A separate POSIX root operation verifies both owned regular-file identities, performs one kernel rename, verifies the destination identity, and updates ownership. A distinct helper operation and supervisor method expose it to the scenario without changing existing rename semantics.

**Tech Stack:** Go, Linux POSIX root, supervised helper protocol, YAML scenario catalog.

**Spec:** `docs/superpowers/specs/2026-10-12-rename-overwrite-operation-design.md`

## Global Constraints

- Preserve `Rename` no-replace behavior.
- Replace only two owned regular files in the same test instance.
- Retain namespace when post-syscall identity cannot be proven.

## Review Focus

- Unowned or swapped destination must never be overwritten.
- Directory and symlink destinations must be rejected.
- A failed syscall must preserve ownership maps.
- The helper protocol must reject old versions and builds.
- Cluster rerun must be interpreted separately from the earlier framework ERROR.

### Task 1: POSIX operation

- [ ] Add failing tests for owned replacement and unsafe targets.
- [ ] Implement `Root.RenameReplace` using one kernel rename and identity checks.
- [ ] Run POSIX tests.

### Task 2: Helper and scenario

- [ ] Add failing helper roundtrip test.
- [ ] Add `rename_replace`, supervisor method, and protocol bump.
- [ ] Change scenario to call the explicit method; verify local tests.

### Task 3: Validation

- [ ] Run full Go tests, race test for affected packages, catalog validation and build.
- [ ] Deploy matching binary/YAML to node 40, plan and run selected group.
- [ ] Inspect report, process/mount cleanup and previously retained namespace.
