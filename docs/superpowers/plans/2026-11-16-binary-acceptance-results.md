# Binary Acceptance Results Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep exploratory crash diagnostics runnable while removing `OBSERVED` cases from formal cluster acceptance and its statistics.

**Architecture:** Use the case definition's existing `diagnostic` tag as the single classification boundary. Formal ledger construction filters those definitions before evidence reconciliation and batch selection; suite configuration exposes strict and diagnostic selections separately.

**Tech Stack:** Go 1.24, YAML suite configuration, Go testing.

**Spec:** `docs/superpowers/specs/2026-11-16-binary-acceptance-results-design.md`

## Global Constraints

- Do not reinterpret `OBSERVED` as `PASS`.
- Keep diagnostic definitions and execution support intact.
- Formal totals and headings must derive from the filtered ledger total.
- Preserve existing cluster evidence and generated artifacts until newly generated replacements are verified.

## Review Focus

- A newly added case tagged `diagnostic` must automatically stay out of formal acceptance.
- A non-diagnostic case whose name contains “diagnostic” must remain included; classification is tag-based.
- Batch selection must not reintroduce diagnostic groups through shared suite sources.
- Historical reports containing `OBSERVED` must remain readable and must not become PASS evidence.
- An acceptance catalog with a changed total must render that actual total everywhere.

---

### Task 1: Separate strict and diagnostic crash suite selections

**Files:**
- Modify: `internal/config/crash_diagnostics_test.go`
- Modify: `configs/suites/managed/crash-boundaries.yaml`

**Interfaces:**
- Consumes: existing suite names `crash-boundaries-all` and `crash-diagnostics-all`.
- Produces: `crash-boundaries-all` with five strict groups and `crash-diagnostics-all` with eight diagnostic groups.

- [ ] **Step 1: Change the configuration test expectation first**

Update `TestCrashDiagnosticsAndCombinedSuitesIsolateBoundaries` to require five groups and zero diagnostics in `crash-boundaries-all`, while retaining eight diagnostics in `crash-diagnostics-all`.

- [ ] **Step 2: Run the focused test and verify RED**

Run: `go test ./internal/config -run TestCrashDiagnosticsAndCombinedSuitesIsolateBoundaries -count=1`

Expected: FAIL because `crash-boundaries-all` still contains 12 groups.

- [ ] **Step 3: Remove diagnostic groups from `crash-boundaries-all`**

Keep all diagnostic groups and `crash-diagnostics-all` unchanged; include the strict fdatasync group with the four fsync recovery groups.

- [ ] **Step 4: Run the focused test and verify GREEN**

Run the Step 2 command; expected PASS.

### Task 2: Filter diagnostics from formal acceptance accounting

**Files:**
- Modify: `internal/acceptance/ledger_test.go`
- Modify: `internal/acceptance/ledger.go`

**Interfaces:**
- Produces: `isAcceptanceCase(c cases.Case) bool`, used by `Build` to exclude the `diagnostic` tag.
- Produces: ledger totals and Markdown headings derived from `Summary.Total`.

- [ ] **Step 1: Add failing repository-ledger assertions**

Rename the 127-case test to describe formal acceptance. Assert total and row count are 125, exclusive accounting sums to 125, and neither diagnostic case ID appears.

- [ ] **Step 2: Add a focused classification test**

Assert tag-based filtering excludes a diagnostic-tagged case but includes a non-diagnostic case even if its ID contains the word `diagnostic`.

- [ ] **Step 3: Run the acceptance tests and verify RED**

Run: `go test ./internal/acceptance -count=1`

Expected: FAIL with total 127 and diagnostic rows present.

- [ ] **Step 4: Implement tag-based filtering and dynamic Markdown totals**

Filter `cases.Catalog()` in `Build` using `isAcceptanceCase`; update the Markdown title and accounting sentence to use `l.Summary.Total`.

- [ ] **Step 5: Assert generated batch contains no diagnostic cases or groups**

Extend artifact tests to inspect generated YAML groups and reject case IDs ending in `_diagnostic`.

- [ ] **Step 6: Run acceptance tests and verify GREEN**

Run the Step 3 command; expected PASS.

### Task 3: Regenerate and verify formal acceptance artifacts

**Files:**
- Regenerate: `docs/40-acceptance-ledger-20261116/ledger.json`
- Regenerate: `docs/40-acceptance-ledger-20261116/ledger.md`
- Regenerate: `docs/40-acceptance-ledger-20261116/batch-01.yaml`
- Regenerate: `docs/40-acceptance-ledger-20261116/provenance.json`

**Interfaces:**
- Consumes: the filtered `acceptance.Build` output and fixed runner binary.
- Produces: an auditable 125-case formal ledger and diagnostic-free batch.

- [ ] **Step 1: Build a fresh fixed runner and regenerate artifacts**

Use writable `/tmp` Go caches and `-buildvcs=false`; pass the built program to the ledger generator.

- [ ] **Step 2: Validate generated invariants**

Check total 125, no diagnostic IDs in ledger or batch, and validate the generated batch against its provenance environment.

- [ ] **Step 3: Run the full test suite**

Run: `go test ./... -count=1`

Expected: PASS with zero failures.

- [ ] **Step 4: Rebuild the acceptance ledger from the newly archived live report**

Confirm the five strict crash results are reconciled as current evidence and the eight OBSERVED diagnostics do not appear in formal accounting.
