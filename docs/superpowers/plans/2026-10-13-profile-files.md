# Profile Files Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Allow Managed environment YAML to import reusable Profile definitions from `profiles/` while retaining inline definitions.

**Architecture:** `config.LoadFile(path)` resolves and validates `profile_files`, merges their Profile maps with inline definitions, then calls the existing semantic validator. `config.Load(io.Reader)` remains the inline-only API. Runner loads named configurations through `LoadFile`. Runtime rendering remains unchanged.

**Tech Stack:** Go, `go.yaml.in/yaml/v3`, standard library.

**Spec:** `docs/superpowers/specs/2026-10-13-profile-files-design.md`

## Global Constraints

- Relative imports resolve from the environment YAML directory and remain inside this repository's `profiles/` directory after symlink resolution.
- One YAML document per file, `version: 1`, strict known fields, no duplicate keys, and a 1 MiB limit per file.
- External and inline Profile names must be unique; `cache_group` resolves against the environment YAML.
- Attached mode cannot use profiles; `plan` does not create `client.conf`.
- The workspace `.git` is read-only and not a functional repository; omit commit steps until a usable checkout is available.

## Review Focus

- A relative import from a symlinked environment file must use the real file directory; test path resolution.
- Symlinks in an imported path cannot escape `profiles/`; test the resolved destination.
- Two imported files defining the same name must fail with both source paths in the error.
- `profile_files: []` plus inline profiles remains valid; test the empty list.
- A linked Profile referencing an undeclared `cache_group` must fail in the existing semantic validator.

---

### Task 1: Parse and merge external Profile files

**Files:**
- Create: `internal/config/profile_files.go`
- Modify: `internal/config/load.go`
- Create: `internal/config/profile_files_test.go`

**Interfaces:**
- Produce: `LoadFile(path string) (environment.Config, error)`.
- Keep: `Load(r io.Reader) (environment.Config, error)`; reject nonempty `profile_files` because it has no base path.
- Internal: `loadProfiles(path string, refs []string) (map[string]profileDocument, []ProfileSource, error)`; `ProfileSource` carries relative path and SHA-256 content digest.

- [ ] **Step 1: Write failing tests** for `LoadFile` with one imported Profile, mixed imported/inline Profiles, empty `profile_files`, duplicate names within and across sources, missing and absolute paths, `../` traversal, symlink escape, oversized/multidocument/duplicate-key/unknown-field imports, and invalid `cache_group`.
- [ ] **Step 2: Run** `go test ./internal/config -run 'TestLoadFile|TestProfileFiles'`; expect the new tests to fail.
- [ ] **Step 3: Add** top-level `profile_files` to the environment document and a strict `version`/`profiles` external document type. Extract the existing semantic validation into a helper accepting the merged `document`; implement `LoadFile` and `loadProfiles` using the same YAML inspection and size rules as `Load`.
- [ ] **Step 4: Run** `go test ./internal/config`; expect all tests to pass.

### Task 2: Wire CLI and preserve evidence

**Files:**
- Modify: `internal/runner/run.go`
- Modify: `internal/environment/spec.go` and the report/config signature path if required to carry `ProfileSource`.
- Test: relevant runner and report tests.

**Interfaces:**
- Consume: `config.LoadFile(path string) (environment.Config, error)`.
- Preserve final `ProfileSpec` values already used by `dingofs.Render` and signatures; expose source path and digest in the run artifact without replacing effective-value evidence.

- [ ] **Step 1: Write failing runner tests** proving `--config` accepts an imported Profile and that `plan` does not create a client config. Write a report test asserting imported source path and digest appear beside effective parameters.
- [ ] **Step 2: Run** the targeted runner/report tests; expect failure.
- [ ] **Step 3: Change** the runner configuration path to `config.LoadFile(o.ConfigPath)` and propagate source metadata through the smallest existing report structure that represents configuration evidence.
- [ ] **Step 4: Run** `go test ./internal/runner ./internal/report`; expect pass.

### Task 3: Migrate shared definitions and document format

**Files:**
- Create: `profiles/metadata-cache-off.yaml`
- Modify: `configs/local/40-append-visibility.yaml`, `40-batch-namespace.yaml`, `40-directory-tree-rename.yaml`, `40-rename-recreate.yaml`, `40-truncate-append-visibility.yaml`
- Modify: `profiles/README.md`, `examples/local-managed.yaml`

**Interfaces:**
- Consume: `profile_files: [../../profiles/metadata-cache-off.yaml]`.

- [ ] **Step 1: Capture** the effective `baseline` and `reader-metadata-off` values from each target YAML and check they are identical before extraction; if not, split them into accurately named presets.
- [ ] **Step 2: Create** the shared Profile file and replace repeated inline definitions with explicit `profile_files` references. Keep environment-specific Profiles inline.
- [ ] **Step 3: Update** the README and example with path rules, mixing behavior, duplicate-name rejection, and the distinction between source YAML and generated `client.conf`.
- [ ] **Step 4: Run** `go test ./internal/config ./internal/runner ./internal/report` and run the CLI `plan` command against each migrated YAML; expect no parse errors and unchanged effective Profile values.

### Task 4: Final verification

**Files:** No production edits unless verification reveals a defect.

- [ ] **Step 1: Run** `go test ./...`; expect pass.
- [ ] **Step 2: Review** the diff against the spec, confirm no runtime config or mount behavior changed, and report any unverified deployment dependency.
