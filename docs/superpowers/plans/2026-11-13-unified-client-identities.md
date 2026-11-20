# Unified Client Identities Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Use `client1/client2/client3` consistently across environments, suites, case requirements, validation, and reports, with no public role aliases or binding layer.

**Architecture:** Environment instances and Group client keys share the same identity. The loader resolves each selected client by key, while the executor adapts client1/client2/client3 to existing handler fields. Same-host and cross-host placement are expressed by separate environments.

**Tech Stack:** Go, YAML v3, repository YAML and Markdown.

**Spec:** `docs/superpowers/specs/2026-11-13-unified-client-identities-design.md`

## Global Constraints

- Public client identities are `client1`, `client2`, and `client3`.
- `binding`, `writer`, `reader`, `reader2`, and `client_slots` are rejected in current Suite input.
- Missing environment instances never fall back to the controller.
- Single-, two-, and three-client case requirements preserve old fs1/fs2/fs3 semantics.
- Existing unrelated full-suite baseline failures remain outside scope.

## Review Focus

- One-client cases must not acquire client2.
- Two-client cases must reject a Group containing only client1.
- Group client keys must resolve exact Environment instances.
- Executor lifecycle actions and reports must identify client1/client2/client3.
- Attached and Managed configuration must use the same Group client shape.

---

### Task 1: Change the loader contract

**Files:** `internal/config/load.go`, `internal/config/environment_file.go`, `internal/config/*_test.go`

- [x] Add failing tests for direct client identity resolution and rejection of binding/role keys.
- [x] Resolve Group client keys directly against environment instances and remove client-slot expansion from current inputs.
- [x] Run focused config tests.

### Task 2: Change case and executor identities

**Files:** `internal/cases/execution.go`, `internal/executor`, `internal/environment`, related tests.

- [x] Add failing tests for required client1/client2/client3 identities and lifecycle/report labels.
- [x] Adapt executor setup to map numbered clients into existing handler interfaces.
- [x] Run cases, environment, executor compile and focused tests.

### Task 3: Migrate current configuration

**Files:** `configs/suites`, `configs/environments`, `configs/ci`, `examples`, fixtures.

- [x] Replace Group role keys with client1/client2/client3 and remove binding.
- [x] Split topology-specific Groups and provide a same-host environment for subdir Groups.
- [x] Remove current client_slots and migrate Attached groups to direct clients.
- [x] Validate all checked-in current Suite/environment pairs.

### Task 4: Documentation and verification

**Files:** `README.md`, `docs`, progress ledger.

- [x] Document the one-name model and topology-specific environments.
- [x] Scan current inputs for legacy client role/binding/slot syntax.
- [x] Run affected focused Go tests and request independent review.
