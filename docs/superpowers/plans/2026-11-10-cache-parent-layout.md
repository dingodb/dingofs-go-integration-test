# Cache Parent Layout Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans to implement this plan task by task.

**Goal:** Group all cache environment declarations under one `cache` key.

**Architecture:** Environment YAML accepts `cache.bindings`, `cache.borrowed_groups`, and `cache.isolated_pools`. Normalize them into existing runtime fields before validation. Preserve existing top-level environment and inline run configuration fields, rejecting a nested declaration mixed with any top-level cache declaration.

**Tech Stack:** Go, yaml.v3, YAML.

**Spec:** User confirmed the `cache` parent layout shown in the preceding answer.

## Global Constraints

- Keep runtime cache ownership and lifecycle semantics unchanged.
- Keep old environment and inline run configurations readable.
- Retain strict unknown-field validation and report compatibility.

## Review Focus

- Nested plus top-level cache fields: reject.
- Missing or invalid nested sections: use existing validation rules.
- Both environment loading paths: resolve identically.
- Legacy top-level declarations: still load.
- Nested pool node host aliases: still resolve.

### Task 1: Parse and normalize `cache`

**Files:** `internal/config/environment_file.go`, `internal/config/cache_resources_test.go`.

- [x] Change focused test to nested layout; run and observe failure.
- [x] Add nested document type and normalize its fields into existing runtime structures.
- [x] Verify focused tests pass, including mixed-field rejection and legacy input.

### Task 2: Migrate examples and docs

**Files:** `configs/environments/40-dingostore.yaml`, `configs/environments/40-dingostore-p0.yaml`, `docs/environment-yaml-configuration.md`, `profiles/README.md`.

- [x] Nest bindings, borrowed groups, and isolated pools under `cache` in both environments.
- [x] Update documentation and examples.
- [x] Validate both environments using the CLI.

### Task 3: Regression verification

- [x] Format Go sources and run focused configuration package tests.
- [x] Run full Go test suite (`go test ./... -count=1`); all packages passed.
