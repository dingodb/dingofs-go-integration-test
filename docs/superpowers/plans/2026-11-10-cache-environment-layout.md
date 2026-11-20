# Cache Environment Layout Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans to implement this plan task by task.

**Goal:** Make borrowed cache groups and isolated test pools distinct and readable in environment YAML.

**Architecture:** Accept `borrowed_groups` and `isolated_pools` in environment files. Each isolated pool owns its named node definitions. Normalize these fields into existing runtime cache groups, pools, and nodes before validation; retain legacy fields for existing fixtures and reject mixed declarations.

**Tech Stack:** Go, yaml.v3, YAML configuration.

**Spec:** User approved the proposed borrowed/isolated layout in the preceding conversation.

## Global Constraints

- Do not change runtime cache ownership or lifecycle semantics.
- Keep existing environment and inline run configurations readable.
- Preserve strict unknown-field validation and report compatibility.

## Review Focus

- New and old cache fields mixed: fail clearly.
- Duplicate node names across isolated pools: fail clearly.
- Host inventory inheritance for inline nodes: preserve.
- Missing pool or node references: fail as before.
- Config selection through both environment_file and --environment: work alike.

### Task 1: Decode and normalize the new environment layout

**Files:** `internal/config/environment_file.go`, `internal/config/cache_resources.go`, `internal/config/unified.go`, `internal/config/cache_resources_test.go`.

- [x] Add failing tests for new borrowed group and inline isolated pool, both load paths, mixed fields, and duplicate nodes.
- [x] Run focused tests and observe expected failure.
- [x] Add YAML document fields and normalization into existing `CacheGroups`, `CachePools`, `CacheNodes` before binding and validation.
- [x] Run focused tests green.

### Task 2: Migrate 40 environments and docs

**Files:** `configs/environments/40-dingostore.yaml`, `configs/environments/40-dingostore-p0.yaml`, `docs/environment-yaml-configuration.md`, `profiles/README.md`.

- [x] Change the two current 40 environment files to `borrowed_groups` and `isolated_pools` with inline nodes.
- [x] Document the two resource lifecycles and example YAML.
- [x] Verify both environment files load through their suites.

### Task 3: Verify regressions

- [x] Run formatting and focused configuration tests.
- [x] Run the full Go test suite; report unrelated preexisting failures explicitly. Full run fails on `TestFormalSuitesRequireExplicitEnvironment` (expects 5 suite files; found 6) and `TestSuiteCoverageDeterministicAndComplete` (stale fixed counts).
