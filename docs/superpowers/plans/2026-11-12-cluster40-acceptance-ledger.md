# Cluster 40 Acceptance Ledger Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a reproducible 127-case cluster-40 acceptance ledger and generate the first 10–20-group gap-validation Suite without running the cluster.

**Architecture:** Add an `internal/acceptance` package that inventories current cases/formal groups, parses historical reports, classifies evidence by exact definition identity, prioritizes gaps, and renders artifacts. Add a small command that invokes it over the repository and writes JSON, Markdown, a self-contained YAML Suite, and provenance metadata.

**Tech Stack:** Go standard library, existing case registry/config/report models, `go.yaml.in/yaml/v3`.

**Spec:** `docs/superpowers/specs/2026-11-12-cluster40-acceptance-ledger-design.md`

## Global Constraints

- Do not connect to or execute cluster 40.
- Exact current evidence requires matching case ID, definition version, and definition SHA-256.
- Preserve report paths and source provenance; never upgrade old evidence to current PASS.
- Generated batch contains 10–20 formal Groups and uses the existing explicit environment/lock workflow.

## Review Focus

- Reports with missing definition metadata must remain old-version evidence.
- A newer FAIL/INCONCLUSIVE must not be hidden by an older PASS.
- Non-cluster-40 reports must not enter the ledger.
- Duplicate case instances and malformed reports must be deterministic and auditable.
- Generated Groups must preserve all formal configuration dependencies and validate with the 40 environment.

---

### Task 1: Evidence classification and formal inventory

**Files:**
- Create: `internal/acceptance/ledger.go`
- Create: `internal/acceptance/ledger_test.go`

**Interfaces:**
- Produces: `Build(root string) (Ledger, error)` with current definition identity, formal Group mappings, evidence history, exclusive coverage status, and gap priority.

- [ ] Write table-driven failing tests for exact-current PASS/FAIL/INCONCLUSIVE, missing metadata, conflicting evidence, non-40 exclusion, and malformed reports.
- [ ] Run `/usr/local/go/bin/go test ./internal/acceptance` and verify RED because the package/API is absent.
- [ ] Implement the minimal scanner and classifier.
- [ ] Run the package tests and verify GREEN.

### Task 2: Artifact and first-batch rendering

**Files:**
- Modify: `internal/acceptance/ledger.go`
- Modify: `internal/acceptance/ledger_test.go`
- Create: `cmd/dingofs-test-runner-acceptance-ledger/main.go`

**Interfaces:**
- Consumes: `Build(root string) (Ledger, error)`.
- Produces: deterministic `ledger.json`, `ledger.md`, `batch-01.yaml`, and `provenance.json` under an output directory.

- [ ] Write failing tests for the 127-accounting invariant, priority order, 10–20 Group cap, preserved Group configuration, and deterministic provenance hashes.
- [ ] Run focused tests and verify RED.
- [ ] Implement renderers and CLI with atomic artifact writes.
- [ ] Run focused tests and verify GREEN.

### Task 3: Generate and validate repository artifacts

**Files:**
- Create: `docs/40-acceptance-ledger-20261112/ledger.json`
- Create: `docs/40-acceptance-ledger-20261112/ledger.md`
- Create: `docs/40-acceptance-ledger-20261112/batch-01.yaml`
- Create: `docs/40-acceptance-ledger-20261112/provenance.json`
- Modify: `configs/suites/README.md`

**Interfaces:**
- Consumes the Task 2 CLI.
- Produces checked-in acceptance artifacts and documented regeneration/validation commands.

- [ ] Run the generator on the repository.
- [ ] Validate the generated Suite with the selected 40 environment and verify it has 10–20 Groups.
- [ ] Run all Go tests and generated-document checks.
- [ ] Inspect accounting totals and provenance, then record any evidence limitations in the Markdown.
