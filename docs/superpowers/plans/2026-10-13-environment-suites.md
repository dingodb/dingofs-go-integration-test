# Environment and Suites Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Share one 40-cluster environment definition across domain suite files while preserving each acceptance suite's coverage version and required matrix.

**Architecture:** Add a file-based suite loader that reads a strict environment document and a strict suite document, selects one named suite, then passes a merged document through the existing semantic validator. CLI and runner carry `--suite` and report source evidence. Existing single-file configurations remain supported.

**Tech Stack:** Go, `go.yaml.in/yaml/v3`, standard library, existing `internal/config`, `internal/runner`, and `internal/report` packages.

**Spec:** `docs/superpowers/specs/2026-10-13-environment-suites-design.md`

## Global Constraints

- The new environment file has `version: 1`, `environment`, and optional `cache_groups` only; suite files have `version: 1`, `environment_file`, `groups`, `suites`, optional `profile_files`/`profiles`, and `run`.
- A suite selects exactly its `required` groups; every group in its file belongs to exactly one suite.
- `--suite` is mandatory for suite files and invalid for legacy files; `--group` is optional within a selected suite.
- Both formats retain current strict YAML validation, 1 MiB per-file limit, Profile validation, lifecycle, and runner behavior.
- Preserve all 40-cluster group names, cases, ports, effective binaries, coverage versions, required matrices, and relevant run settings during migration.
- `.git` is a read-only placeholder in this workspace; do not attempt commits here.

## Review Focus

- A symlinked suite file resolves `environment_file` from the real suite directory; test it in Task 1.
- A path or symlink escaping `configs/environments/` is rejected; test it in Task 1.
- An unselected suite with a bad required group is still rejected when loading the file; test it in Task 1.
- `--group` outside the selected suite is rejected; test it in Task 2.
- A suite name used with a legacy file and a missing suite name used with a suite file both fail clearly; test them in Task 2.

---

### Task 1: Strict environment and suite loader

**Files:**
- Create: `internal/config/suites.go`, `internal/config/suites_test.go`
- Modify: `internal/config/load.go` (extract semantic validation of a merged `document`; retain `Load` and `LoadFile` APIs)
- Modify: `internal/environment/spec.go` (selected suite and file source metadata)

**Interfaces:**
- Produce: `LoadSuiteFile(path, suiteName string) (environment.Config, error)`.
- Produce: `LoadSelectedFile(path, suiteName string) (environment.Config, error)`, which dispatches by top-level document kind and rejects a suite name for legacy files or an absent name for suite files.
- Preserve: `Load(r io.Reader) (environment.Config, error)` and `LoadFile(path string) (environment.Config, error)` for legacy documents.
- Add: `environment.Config.SuiteName string`, `EnvironmentSource` and `SuiteSource` path/SHA-256 values.

- [ ] **Step 1: Write failing loader tests** for a valid environment plus two suites, selected group/required/coverage version, invalid membership (missing, duplicate, unassigned), foreign top-level keys, duplicate YAML keys, multi-document/oversized files, missing environment file, traversal/symlink escape, symlinked suite path, and invalid cache group/Profile references after merging.
- [ ] **Step 2: Run** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/config -run TestSuite -count=1`; expect failure before implementation.
- [ ] **Step 3: Implement** `LoadSuiteFile` and source metadata. Reuse the existing strict YAML parser/inspection rules; reject mixed legacy and suite fields; validate all suites before selecting one; construct a `document` containing the selected groups and required matrix before semantic validation. Keep imported Profile paths relative to the suite file.
- [ ] **Step 4: Run** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/config`; expect pass.

### Task 2: CLI selection and report evidence

**Files:**
- Modify: `internal/cli/cli.go`, `internal/cli/cli_test.go`
- Modify: `internal/runner/run.go`, `internal/runner/plan.go`, `internal/runner/plan_test.go`
- Modify: `internal/report/model.go`, `internal/report/model_test.go`

**Interfaces:**
- Add: `runner.Options.SuiteName string` bound to CLI `--suite`.
- Runner consumes `config.LoadSelectedFile(path, suiteName)`; loading a suite file without a name yields a specific error.
- Report and plan identify suite name and coverage version; run report adds environment/suite source path and SHA-256 alongside existing effective Profile parameters.

- [ ] **Step 1: Write failing CLI/runner tests** for `--suite` acceptance, missing/unknown suite, suite plus eligible/ineligible `--group`, legacy `--suite` rejection, selected strict required matrix, and `plan` creating no client config. Add report JSON test for suite identity and both source digests.
- [ ] **Step 2: Run** targeted CLI, runner, and report tests; expect failure.
- [ ] **Step 3: Add** option parsing, loader dispatch, group filtering, and evidence fields. Ensure `plan` and `run` call the same configuration selection path.
- [ ] **Step 4: Run** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/cli ./internal/runner ./internal/report`; expect pass.

### Task 3: Migrate the eight 40-cluster configurations

**Files:**
- Create: `configs/environments/40-dingostore.yaml`
- Create: `configs/suites/40-cache.yaml`, `configs/suites/40-metadata.yaml`, `configs/suites/40-visibility.yaml`
- Create: `docs/40-suite-migration.md`
- Modify: `README.md`, `profiles/README.md`
- Preserve: existing `configs/local/40-*.yaml` as legacy compatibility fixtures until target-cluster acceptance.

**Interfaces:**
- `40-cache.yaml`: `dingostore-regression` (15 groups; old `40-dingostore-v19`, 45m).
- `40-metadata.yaml`: `negative-dentry-publish` (2 groups) and `negative-dentry-isolation` (3 groups).
- `40-visibility.yaml`: `rename-recreate`, `batch-namespace`, `directory-tree-rename`, `append-visibility`, `truncate-append-visibility` (2 groups each).
- All suite files reference `../environments/40-dingostore.yaml`.

- [ ] **Step 1: Capture a comparison fixture** from all eight legacy files: group names, clients, effective binary, Profile values, cases, ports, coverage version, required matrix, run timeout and output.
- [ ] **Step 2: Create** the shared environment and three domain suite files. Use `main` as the environment default binary and explicit `v1` on the two original `v1` groups. Keep Profile names and parameter values; use existing `profiles/metadata-cache-off.yaml` in visibility.
- [ ] **Step 3: Add a migration test** comparing each new named suite to its legacy `LoadFile` result for all values in Step 1. Run it and resolve only proven mismatches.
- [ ] **Step 4: Update** README and migration table with old path → new `--config`/`--suite`, explain legacy files remain readable, and provide `plan`/`run` examples.
- [ ] **Step 5: Run** all migration and config tests; expect exact-equivalence assertions to pass.

### Task 4: Final verification and review

**Files:** No production edits unless verification reveals a defect.

- [ ] **Step 1: Run** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./...`; expect pass.
- [ ] **Step 2: Run** `dingofs-test plan` against each new suite using an accessible binary, or record the exact external binary permission block separately from config parsing.
- [ ] **Step 3: Review** the full change against the spec and migration fixture, fixing any Important defects with a failing test and rerunning the full suite.
