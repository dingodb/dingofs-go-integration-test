# Managed Client Remote Topology Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Bind the 40 Managed environment's client roles to node40–42 over SSH instead of silently launching them on the controller.

**Architecture:** Add a reusable host inventory and role-named client instances to the existing environment file. Existing suite roles bind automatically by name, so suite files and runtime precedence remain unchanged.

**Tech Stack:** Go configuration loader and YAML.

**Spec:** `docs/superpowers/specs/2026-11-13-unified-environment-layout-design.md`

## Global Constraints

- `client` and `writer` resolve to `dingofs@10.220.32.40` through host `node40`.
- `reader` resolves to `dingofs@10.220.32.41` through host `node41`.
- `reader2` resolves to `dingofs@10.220.32.42` through host `node42`.
- Client settings remain inherited from `environment.clients.settings`.
- Remote-cache topology and lifecycle behavior do not change.

## Review Focus

- Role-name auto-binding must resolve all four roles without explicit suite bindings.
- A single-client managed group must not fall back to the controller.
- Resolved clients must retain the shared binary, work root, runtime, and lifecycle.
- Host aliases must resolve to the exact SSH addresses and preserve `HostName`.
- Remote-cache declarations must remain byte-for-byte semantically unchanged.

---

### Task 1: Pin the 40 role topology with a failing test

**Files:**
- Modify: `internal/config/topology_test.go`
- Modify: `configs/environments/40-dingostore.yaml`

**Interfaces:**
- Consumes: `LoadSelectionEnvironmentFile` role-name auto-binding and host inventory resolution.
- Produces: a 40 environment where every current Managed client role resolves remotely.

- [x] Add a table-driven test loading the real 40 environment with controlled single-, dual-, and three-role suite fixtures and asserting role, `HostName`, SSH address, binary, and work root.
- [x] Run the focused test and verify it fails because the current instances map is empty.
- [x] Add node40–42 host inventory and `client`, `writer`, `reader`, `reader2` instances to `40-dingostore.yaml`.
- [x] Run the focused test and relevant config validation tests to green.

### Task 2: Validate repository behavior and document the decision

**Files:**
- Modify: `.superpowers/sdd/2026-11-13-managed-client-remote-topology/progress.md`
- Verify: `configs/environments/40-dingostore.yaml`

**Interfaces:**
- Consumes: Task 1's fixed role topology.
- Produces: verified current configuration and an evidence ledger.

- [x] Validate representative single-, dual-, and three-client managed suites against the environment without probing the real cluster.
- [x] Run affected config, runner, and CLI tests; distinguish existing profile-contract failures.
- [x] Confirm remote-cache YAML was not modified.
- [x] Request independent review and address Critical or Important findings.
