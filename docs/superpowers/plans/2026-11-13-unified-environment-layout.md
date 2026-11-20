# Unified Environment Layout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make Attached and Managed configurations use one strict `environment` resource tree and reject every former top-level or legacy client/cache layout.

**Architecture:** Extend `environmentDocument` so it owns hosts, client defaults and instances, client slots, remote cache, and preparation. Decode both inline and external environments through this one schema, then adapt it to the existing internal binding model so runtime behavior stays unchanged. Migrate all current executable configuration, tooling, tests, and documentation to the new tree without a compatibility normalization layer.

**Tech Stack:** Go, `go.yaml.in/yaml/v3` strict decoding, YAML fixtures, Python configuration rendering tests.

**Spec:** `docs/superpowers/specs/2026-11-13-unified-environment-layout-design.md`

## Global Constraints

- Only the new layout is accepted; no compatibility aliases or silent conversion.
- All environment resources live under `environment` for inline and external configurations.
- `environment.clients` contains exactly `defaults` and `instances` as structural children.
- Cache input uses `environment.remote_cache` with `bindings`, `borrowed_groups`, and `isolated_pools`.
- Runtime resource ownership, binding precedence, locking, and lifecycle behavior remain unchanged.
- Historical reports, evidence snapshots, and explicitly legacy files remain unchanged.

## Review Focus

- An old top-level resource key must fail strict decoding instead of being ignored; Task 1 adds rejection tests for each public old key class.
- Inline environment and external environment must resolve the same shape; Task 1 tests both loading paths.
- Empty Attached or Managed client instances must still inherit client defaults correctly; Task 2 retains and expands binding tests.
- Host inheritance must apply to attached mounts and managed instances after nesting; Task 2 covers both modes.
- Cache nodes and preparation must retain host resolution and lifecycle semantics after nesting; Task 3 covers their resolved values.

---

### Task 1: Strict Unified Environment Schema

**Files:**
- Modify: `internal/config/load.go`
- Modify: `internal/config/environment_file.go`
- Modify: `internal/config/unified.go`
- Test: `internal/config/environment_file_test.go`
- Test: `internal/config/remote_cache_test.go`

**Interfaces:**
- Consumes: YAML decoded by `decodeDocument(io.Reader, any) ([]byte, error)` with `KnownFields(true)`.
- Produces: `environmentDocument` fields for `Hosts`, `Clients.Defaults`, `Clients.Instances`, `ClientSlots`, `RemoteCache`, and `Preparation`; `environmentFileDocument` becomes only the optional document version plus `Environment`.

- [ ] **Step 1: Write failing schema tests**

Add tests that successfully decode the new nested shape through external and inline loaders and assert that old top-level `hosts`, `clients`, `client_slots`, `remote_cache`, `preparation`, cache resource keys, `environment.clients.mounts`, and direct default fields below `environment.clients` return field-not-found errors.

- [ ] **Step 2: Run focused tests and verify failure**

Run: `go test ./internal/config -run 'Environment|RemoteCache|Unified'`

Expected: FAIL because the new nested fields are unknown or old layouts still succeed.

- [ ] **Step 3: Implement the strict document types**

Define `environmentClientDefaultsDocument` and `environmentClientsDocument{Defaults, Instances}` in `internal/config/load.go`. Move environment-owned resource fields into `environmentDocument`, reduce `environmentFileDocument` to version and environment, and replace legacy normalization with one explicit adapter from the nested public model to the existing runtime fields.

- [ ] **Step 4: Use the same adapter for inline and external loading**

Update `internal/config/unified.go` and `readEnvironment` so both paths validate and adapt the same `environmentDocument`. Remove `normalizeClientLayout` and compatibility branches in `normalizeCacheLayout`.

- [ ] **Step 5: Run focused tests**

Run: `go test ./internal/config -run 'Environment|RemoteCache|Unified'`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/config/load.go internal/config/environment_file.go internal/config/unified.go internal/config/environment_file_test.go internal/config/remote_cache_test.go
git commit -m "refactor: unify environment configuration schema"
```

### Task 2: Preserve Client, Host, and Slot Binding Semantics

**Files:**
- Modify: `internal/config/environment_file.go`
- Modify: `internal/config/client_slots.go`
- Test: `internal/config/topology_test.go`
- Test: `internal/config/environment_file_test.go`
- Test: `internal/config/client_slots_test.go`

**Interfaces:**
- Consumes: adapted environment resources produced by Task 1.
- Produces: unchanged `bindEnvironment`, `resolveHosts`, and `bindClientSlots` runtime results for both modes.

- [ ] **Step 1: Rewrite binding fixtures to the new schema and add inheritance assertions**

Cover Attached mount binding, Managed empty-instance default inheritance, per-instance override, host-level binary/work-root inheritance, and client-slot expansion.

- [ ] **Step 2: Run binding tests and verify failures**

Run: `go test ./internal/config -run 'Topology|ClientSlot|BindEnvironment|Host'`

Expected: FAIL wherever binding still reads the former top-level model.

- [ ] **Step 3: Update binding code to consume nested resources**

Keep the existing runtime resolution order, adapting field access only. Ensure copied environments used for slot expansion retain hosts, cache resources, client defaults, and preparation.

- [ ] **Step 4: Run binding tests**

Run: `go test ./internal/config -run 'Topology|ClientSlot|BindEnvironment|Host'`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/config/environment_file.go internal/config/client_slots.go internal/config/topology_test.go internal/config/environment_file_test.go internal/config/client_slots_test.go
git commit -m "refactor: bind clients from unified environments"
```

### Task 3: Preserve Cache and Preparation Semantics

**Files:**
- Modify: `internal/config/cache_resources.go`
- Modify: `internal/config/component_config.go`
- Modify: `internal/config/environment_file.go`
- Test: `internal/config/cache_resources_test.go`
- Test: `internal/config/remote_cache_test.go`

**Interfaces:**
- Consumes: `environment.remote_cache`, `environment.hosts`, and `environment.preparation` from Task 1.
- Produces: the existing internal cache group bindings, borrowed groups, isolated pools/nodes, preparation validation, and host-resolved component configuration.

- [ ] **Step 1: Convert cache test inputs and add resolved-value assertions**

Assert logical bindings, borrowed ownership defaults, isolated pool node expansion, cache-node host inheritance, member-config host resolution, and preparation validation from the nested structure.

- [ ] **Step 2: Run cache tests and verify failures**

Run: `go test ./internal/config -run 'Cache|Preparation|ComponentConfig'`

Expected: FAIL where code still reads top-level environment-file fields.

- [ ] **Step 3: Adapt cache and preparation resolution**

Map the three public remote-cache sections to the current runtime structures after strict decoding and update host-resolution consumers to use environment-owned resources.

- [ ] **Step 4: Run cache tests**

Run: `go test ./internal/config -run 'Cache|Preparation|ComponentConfig'`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/config/cache_resources.go internal/config/component_config.go internal/config/environment_file.go internal/config/cache_resources_test.go internal/config/remote_cache_test.go
git commit -m "refactor: nest cache resources under environment"
```

### Task 4: Migrate Current Configuration and Rendering Tools

**Files:**
- Modify: `configs/environments/*.yaml`
- Modify: `configs/ci/environment.template.yaml`
- Modify: `configs/experiments/**/environment.yaml` except historical evidence snapshots
- Modify: `examples/**/environment.yaml`
- Modify: `examples/*.yaml` containing inline environment resources
- Modify: `internal/runner/testdata/**/environment.yaml`
- Modify: `tools/render_ci_environment.py`
- Modify: `tools/dingofs_environment_adapter.py`
- Test: `tools/test_render_ci_environment.py`
- Test: `tools/test_dingofs_environment_adapter.py`

**Interfaces:**
- Consumes: the strict YAML schema from Tasks 1–3.
- Produces: all current generated and checked-in executable configuration in the unified format.

- [ ] **Step 1: Update tool tests to expect the unified YAML tree**

Assert emitted hosts, client defaults/instances, slots, cache resources, and preparation beneath `environment`.

- [ ] **Step 2: Run Python tests and verify failures**

Run: `python3 -m unittest tools.test_render_ci_environment tools.test_dingofs_environment_adapter`

Expected: FAIL because tools still emit the old hierarchy.

- [ ] **Step 3: Update rendering tools**

Change emitted paths only; preserve values and input contracts.

- [ ] **Step 4: Mechanically migrate current YAML files**

Move all current environment resource declarations into `environment`, split clients into `defaults` and `instances`, and preserve comments and values. Leave `configs/.legacy`, report inputs, and evidence snapshots unchanged.

- [ ] **Step 5: Run tool and configuration tests**

Run: `python3 -m unittest tools.test_render_ci_environment tools.test_dingofs_environment_adapter`

Run: `go test ./internal/config ./internal/runner`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add configs examples internal/runner/testdata tools
git commit -m "chore: migrate environments to unified layout"
```

### Task 5: Update User Documentation and Verify the Repository

**Files:**
- Modify: `docs/environment-yaml-configuration.md`
- Modify: other current docs found by `rg` that prescribe the old environment shape
- Preserve: historical reports and evidence documents

**Interfaces:**
- Consumes: final public schema and migrated examples.
- Produces: one documented format for Attached and Managed environments.

- [ ] **Step 1: Update current documentation**

Document the environment ownership rule, both modes using `clients.settings` and `clients.instances`, strict rejection of the old format, and complete Attached and Managed examples.

- [ ] **Step 2: Search for stale executable guidance**

Run: `rg -n '^(hosts|clients|client_slots|remote_cache|preparation):|clients:\\n[[:space:]]+(binary|mounts):' docs configs examples tools internal --glob '*.md' --glob '*.yaml' --glob '*.py'`

Expected: no stale current guidance or executable input; matches are limited to explicitly historical/legacy evidence.

- [ ] **Step 3: Run formatting and full verification**

Run: `gofmt -w internal/config/*.go`

Run: `go test ./...`

Run: `python3 -m unittest discover -s tools -p 'test_*.py'`

Expected: all commands PASS.

- [ ] **Step 4: Review the final diff for accidental historical-file changes**

Run: `git diff --check && git status --short`

Expected: no whitespace errors; historical reports, evidence snapshots, and legacy files are absent from the changed-file list.

- [ ] **Step 5: Commit**

```bash
git add docs internal/config
git commit -m "docs: describe unified environment layout"
```
