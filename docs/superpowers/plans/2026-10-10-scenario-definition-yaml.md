# Scenario Definition YAML Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make every DingoFSTest scenario directly readable as a typed YAML definition while preserving Go handlers as the only executable implementation.

**Architecture:** Embed strict YAML definitions in the binary, validate them against a Go handler registry, and construct the existing runtime `Scenario` values from the joined result. Environment YAML continues to select scenarios and profiles; new CLI commands expose the embedded definitions, while reports retain a definition version and digest for traceability.

**Tech Stack:** Go 1.24, `go.yaml.in/yaml/v3`, `embed.FS`, existing `flag`, JSON/JUnit report code, Go tests.

**Spec:** `docs/superpowers/specs/2026-10-10-scenario-definition-yaml-design.md`

## Global Constraints

- YAML is descriptive and declarative; it must not execute shell, commands, loops, conditions, or concurrency.
- YAML is the only source for scenario metadata, roles, required check keys, and `min_verified_bytes`.
- Go handlers are the only source for executable behavior.
- Environment YAML remains the only source for hosts, client binaries, Profiles, cache groups, ports, and lifecycle settings.
- Scenario IDs remain unchanged so all existing environment files and reports remain compatible.
- Definitions are embedded into the binary; runtime execution must not depend on files beside the executable.
- Unknown YAML fields, duplicate mapping keys, invalid cross-references, orphan definitions, and orphan handlers are fatal definition errors.
- Existing PASS/FAIL/ERROR/INCONCLUSIVE semantics and helper protocol remain unchanged.
- The current workspace is not a Git repository. Commit steps below apply when execution occurs in a Git checkout; in this workspace record the verification checkpoint without running `git commit`.

## Review Focus

- YAML aliases or merge keys must not bypass duplicate-field and unknown-field validation; Task 1 includes a rejection test.
- A definition with `primary` plus `writer`/`reader`, or only one member of the pair, must be rejected; Task 1 tests every invalid role shape.
- `cases show --format yaml` must serialize the normalized definition without exposing handler pointers or runtime-only fields; Task 4 pins the output contract.
- A runner failure before the handler starts must still retain scenario name/version/digest in the case result; Task 6 exercises startup failure metadata.
- Generated documentation must be deterministic across repeated runs and must fail verification when stale; Task 7 tests byte-identical generation and stale-file detection.

---

### Task 1: Typed Definition Model and Strict Validator

**Files:**
- Create: `internal/cases/definition.go`
- Create: `internal/cases/definition_load.go`
- Create: `internal/cases/definition_test.go`
- Create: `internal/cases/testdata/definitions/valid.yaml`
- Create: `internal/cases/testdata/definitions/invalid/*.yaml`

**Interfaces:**
- Produces: `ScenarioDefinition`, `RoleDefinition`, `Requirements`, `StepDefinition`, `VerificationDefinition`.
- Produces: `ParseDefinition(name string, data []byte) (ScenarioDefinition, error)`.
- Produces: `ValidateDefinition(ScenarioDefinition) error`.
- Produces: `ScenarioDefinition.RequiredChecks() []string` and `ScenarioDefinition.Dual() bool`.

- [ ] **Step 1: Write failing parser tests**

Add table-driven tests asserting that the hand-written valid fixture parses with ID `data.example`, two roles, ordered checks `write-complete`, `reader-content`, and `MinVerifiedBytes == 65536`. Add rejection fixtures for unknown fields, duplicate YAML keys, merge keys/aliases, version other than 1, malformed ID, unsupported category/run level, duplicate tags, invalid role shapes, unknown step actor, duplicate step ID, empty `expected`, duplicate check key across steps, negative bytes, empty pass criteria, and empty limitations.

- [ ] **Step 2: Verify RED**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cases -run 'Test(Parse|Validate)Definition' -count=1`

Expected: FAIL because definition types and parsing functions do not exist.

- [ ] **Step 3: Implement the typed model and strict parser**

Use `yaml.Node` for a pre-decode tree walk that rejects aliases, merge keys, and duplicate mapping keys, then decode with `yaml.Decoder.KnownFields(true)`. Keep `Parameters map[string]string`; validate the exact enum and cross-reference rules from the spec. Preserve step and check order.

- [ ] **Step 4: Verify GREEN**

Run the Task 1 command. Expected: PASS.

- [ ] **Step 5: Verify package regression**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cases -count=1`

Expected: PASS.

- [ ] **Step 6: Record checkpoint**

If Git is available, commit `internal/cases/definition*` and fixtures with message `feat: add strict scenario definition model`.

### Task 2: Embedded Definitions and Handler Registry

**Files:**
- Create: `internal/cases/registry.go`
- Create: `internal/cases/registry_test.go`
- Create: `internal/cases/definitions/fs/smoke.yaml`
- Create: `internal/cases/definitions/data/overwrite.yaml`
- Create: `internal/cases/definitions/data/overwrite_visibility.yaml`
- Create: `internal/cases/definitions/data/unlink_recreate_visibility.yaml`
- Create: `internal/cases/definitions/data/truncate_visibility.yaml`
- Create: `internal/cases/definitions/data/truncate_extend_zero_fill.yaml`
- Create: `internal/cases/definitions/metadata/rename_visibility.yaml`
- Create: `internal/cases/definitions/cache/remote_read.yaml`
- Create: `internal/cases/definitions/cache/remote_overwrite_visibility.yaml`
- Create: `internal/cases/definitions/cache/remote_shared_overwrite_visibility.yaml`
- Modify: `internal/cases/catalog.go`

**Interfaces:**
- Consumes: Task 1 definition types and validator.
- Produces: `DefinitionDigest string`, `Definition ScenarioDefinition` fields on runtime `Scenario`.
- Produces: `LoadCatalog(fs.FS, map[string]Handler) ([]Scenario, error)` for controlled tests.
- Produces: `Catalog() []Scenario`, `Lookup(string) (Scenario, bool)`, and `Definitions() []ScenarioDefinition` backed by embedded YAML.

- [ ] **Step 1: Write failing registry completeness tests**

Test a controlled in-memory FS and handler map for: successful sorted binding, duplicate definition ID, missing handler, orphan handler, and digest equal to the SHA-256 of fixture bytes. Test the embedded production catalog has exactly the current ten stable IDs and every scenario has a non-empty definition and 64-character digest.

- [ ] **Step 2: Verify RED**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cases -run 'Test(LoadCatalog|EmbeddedCatalog)' -count=1`

Expected: FAIL because `LoadCatalog`, handler registry, and embedded definitions do not exist.

- [ ] **Step 3: Add the ten YAML definitions**

Transcribe the actual behavior documented in `internal/cases/README.md` and implemented by each handler. Preserve every current required check key and exact `MinVerifiedBytes`; do not copy mount/unmount lifecycle steps or claim coverage absent from the Go handler.

- [ ] **Step 4: Implement embedding and registry binding**

Define `type Handler func(context.Context, *CaseContext) error`; embed `definitions/**/*.yaml`; bind the ten stable IDs to their existing functions. Derive runtime `Dual` from roles and `check.Spec` from YAML. Make production initialization fail deterministically if embedded definitions are invalid; do not silently return a partial catalog.

- [ ] **Step 5: Remove duplicate catalog truth**

Replace the literal `Catalog()` slice in `catalog.go` with immutable copies of the loaded catalog. Keep the public behavior of `Catalog` and `Lookup` unchanged for config and runner callers.

- [ ] **Step 6: Verify GREEN and compatibility**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cases ./internal/config ./internal/runner -count=1`

Expected: PASS, including current configuration matrices and all existing scenario behavior tests.

- [ ] **Step 7: Record checkpoint**

If Git is available, commit definitions, registry, tests, and catalog migration with message `feat: load scenario catalog from embedded yaml`.

### Task 3: Prove YAML Contracts Against Real Handlers

**Files:**
- Create: `internal/cases/contract_test.go`
- Modify only if a discovered mismatch is real: `internal/cases/definitions/**/*.yaml` or the corresponding existing scenario test utility.

**Interfaces:**
- Consumes: embedded `Catalog`, each `Scenario.Spec`, and existing local test clients.
- Produces: a regression gate proving each handler's successful path satisfies its YAML contract.

- [ ] **Step 1: Write the failing/characterizing contract matrix**

Create one table entry per ten scenario IDs. Invoke each real handler with the existing local clients, metadata clients, mutation clients, and deterministic cache evidence doubles required by that scenario. Assert `Ledger.Finish().Status == PASS`, every YAML check key appears once, and verified bytes meet the YAML minimum. The test must name the scenario on failure.

- [ ] **Step 2: Verify the matrix catches drift**

Temporarily add a fixture-only expected key through a controlled `LoadCatalog` test and prove the ledger finishes `INCONCLUSIVE`; remove the temporary mutation before continuing. This demonstrates the gate detects a YAML contract not emitted by Go.

- [ ] **Step 3: Run the production contract matrix**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cases -run TestEmbeddedDefinitionsMatchSuccessfulHandlers -count=1`

Expected: PASS. If a mismatch appears, compare with actual handler behavior and the approved spec; correct the inaccurate source rather than weakening the assertion.

- [ ] **Step 4: Run all case tests**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cases -count=1`

Expected: PASS.

- [ ] **Step 5: Record checkpoint**

If Git is available, commit the contract matrix with message `test: enforce yaml scenario contracts`.

### Task 4: Cases CLI

**Files:**
- Create: `internal/cli/cases.go`
- Create: `internal/cli/cases_test.go`
- Modify: `internal/cli/cli.go`

**Interfaces:**
- Consumes: `cases.Definitions()` and the production catalog validation result.
- Produces: `dingofs-test cases list`, `cases show <id>`, and `cases validate`.
- Produces formats: list supports `table|json|yaml`; show supports human text, `json`, or `yaml`.

- [ ] **Step 1: Write failing CLI behavior tests**

Test: stable ID sorting; intersection filtering by `--tag`, `--category`, and `--run-level`; empty filtered result exits 0; `show` human output contains name, ordered step descriptions, expected checks, pass criteria, and limitations; `show --format yaml` round-trips as a normalized `ScenarioDefinition` without runtime fields; JSON output decodes; unknown ID exits 2 with deterministic nearest ID suggestions; invalid format and duplicate options exit 2; `validate` reports ten definitions and exits 0.

- [ ] **Step 2: Verify RED**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cli -run TestCases -count=1`

Expected: FAIL because the command is unknown.

- [ ] **Step 3: Implement cases command dispatch**

Dispatch `cases` before the existing run/plan flag parser. Use isolated `flag.FlagSet` values per subcommand, reject repeated scalar options using the existing duplicate-option convention, and keep output deterministic. Implement nearest suggestions with a small internal edit-distance helper used only for stable IDs.

- [ ] **Step 4: Update top-level usage text**

Include the three cases subcommands without changing current run/plan syntax.

- [ ] **Step 5: Verify GREEN and CLI regression**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cli -count=1`

Expected: PASS.

- [ ] **Step 6: Record checkpoint**

If Git is available, commit CLI files with message `feat: expose scenario definitions in cli`.

### Task 5: Descriptive Plan Output

**Files:**
- Modify: `internal/runner/plan.go`
- Modify: `internal/runner/plan_test.go`
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`

**Interfaces:**
- Consumes: `cases.Lookup` definition metadata.
- Produces: optional `Name` and `Description` fields on `PlanItem`.
- Produces: `runner.Options.Describe bool` selected by `plan --describe` only.

- [ ] **Step 1: Write failing plan tests**

Assert ordinary `Plan` leaves descriptive fields empty for compatibility, while `Describe: true` attaches the YAML name and a normalized one-line description to READY and MISSING items. Test `run --describe` is rejected and repeated `--describe` is rejected.

- [ ] **Step 2: Verify RED**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/runner ./internal/cli -run 'Test.*Describe' -count=1`

Expected: FAIL because the option and fields do not exist.

- [ ] **Step 3: Implement plan descriptions**

Add the option and fields, populate them only when requested, and collapse YAML description whitespace to a single line. Preserve current JSON field names and omit empty descriptive fields.

- [ ] **Step 4: Verify GREEN**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/runner ./internal/cli -count=1`

Expected: PASS.

- [ ] **Step 5: Record checkpoint**

If Git is available, commit with message `feat: describe scenarios in plan output`.

### Task 6: Definition Traceability in Reports

**Files:**
- Modify: `internal/report/model.go`
- Modify: `internal/report/model_test.go`
- Modify: `internal/runner/run.go`
- Modify: `internal/runner/dual.go`
- Modify: `internal/runner/runner_integration_test.go`

**Interfaces:**
- Consumes: runtime `Scenario.Definition` and `Scenario.DefinitionDigest`.
- Produces on `report.CaseResult`: `ScenarioName string`, `ScenarioDefinitionVersion int`, `ScenarioDefinitionSHA256 string` with explicit snake_case JSON tags and `omitempty`.

- [ ] **Step 1: Write failing report and runner tests**

Test JSON round-trip of all three fields. Test successful single and dual cases copy metadata. Test a helper startup failure still preserves metadata because it comes from the selected scenario before handler execution. Test old JSON without these fields still decodes.

- [ ] **Step 2: Verify RED**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/report ./internal/runner -run 'Test.*ScenarioDefinition' -count=1`

Expected: FAIL because report fields do not exist.

- [ ] **Step 3: Implement report propagation**

Set metadata in the common result initialization paths in `runCase` and `runDualCase`, including early startup failure closures. Do not copy description or steps into reports and do not change report schema version solely for optional additive fields.

- [ ] **Step 4: Verify GREEN and JUnit compatibility**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/report ./internal/runner -count=1`

Expected: PASS.

- [ ] **Step 5: Record checkpoint**

If Git is available, commit with message `feat: trace scenario definitions in reports`.

### Task 7: Deterministic Scenario Index Generation

**Files:**
- Create: `internal/cases/docgen.go`
- Create: `internal/cases/docgen_test.go`
- Create: `cmd/dingofs-test-runner-cases-doc/main.go`
- Create: `docs/generated/scenario-catalog.md`
- Modify: `internal/cases/README.md`
- Modify: `README.md`

**Interfaces:**
- Consumes: `cases.Definitions()`.
- Produces: `RenderCatalogMarkdown([]ScenarioDefinition) ([]byte, error)`.
- Produces: generator command supporting `--output PATH` and `--check`.

- [ ] **Step 1: Write failing generator tests**

Assert category ordering, stable ID ordering, relative links to every definition YAML, generated-file warning, no full step duplication, byte-identical repeated renders, and `--check` failure when the target contains stale bytes.

- [ ] **Step 2: Verify RED**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cases -run TestRenderCatalog -count=1`

Expected: FAIL because the renderer does not exist.

- [ ] **Step 3: Implement renderer and generator**

Generate only the category tables defined by the spec: ID, name, run level, roles, tags, and YAML link. Make `--check` compare exact bytes without rewriting.

- [ ] **Step 4: Generate and link the catalog**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go run ./cmd/dingofs-test-runner-cases-doc --output docs/generated/scenario-catalog.md`

Update the two README files to link to the generated catalog and remove only the manually duplicated overview table; retain detailed judgment boundaries and comparison notes.

- [ ] **Step 5: Verify generated output is current**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go run ./cmd/dingofs-test-runner-cases-doc --output docs/generated/scenario-catalog.md --check`

Expected: exit 0 with no rewrite.

- [ ] **Step 6: Record checkpoint**

If Git is available, commit with message `docs: generate scenario catalog from yaml`.

### Task 8: Full Verification and Migration Audit

**Files:**
- Modify only for verified defects found by the commands below.

**Interfaces:**
- Consumes all previous tasks.
- Produces final evidence that definitions, handlers, CLI, runner, reports, documentation, and existing environment configurations remain coherent.

- [ ] **Step 1: Build the verification binary**

Run: `GOCACHE=/tmp/go-auto-build-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go build -buildvcs=false -o /tmp/dingofs-test-scenario-yaml ./cmd/dingofs-test-runner`

Expected: exit 0.

- [ ] **Step 2: Audit the ten stable IDs**

Run `dingofs-test cases list --format json` from the newly built binary and compare the exact ID set with all `groups[].cases` and `run.required` IDs under `configs/`. Any unknown or missing ID is a failure.

- [ ] **Step 3: Validate definitions and generated docs**

Run:

```text
/tmp/dingofs-test-scenario-yaml cases validate
GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go run ./cmd/dingofs-test-runner-cases-doc --output docs/generated/scenario-catalog.md --check
```

Expected: ten valid definitions and current generated bytes.

- [ ] **Step 4: Run the full test suite**

Run: `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test -count=1 ./...`

Expected: all packages PASS.

- [ ] **Step 5: Run race detection**

Run: `GOCACHE=/tmp/go-auto-race-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test -race -count=1 ./...`

Expected: all packages PASS with no race report.

- [ ] **Step 6: Run vet**

Run:

```text
GOCACHE=/tmp/go-auto-vet-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go vet ./...
```

Expected: exit 0.

- [ ] **Step 7: Exercise the user-facing output**

Run:

```text
/tmp/dingofs-test-scenario-yaml cases show data.unlink_recreate_visibility
/tmp/dingofs-test-scenario-yaml cases list --tag cache-invalidation
```

Confirm the first output directly shows purpose, roles, ordered steps, checks, pass criteria, and limitations; confirm the filtered list contains only matching definitions.

- [ ] **Step 8: Final checkpoint**

If Git is available, commit any final verified corrections with message `feat: complete scenario yaml catalog`.
