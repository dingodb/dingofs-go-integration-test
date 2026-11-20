# Next 20 Filesystem Semantics Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the approved twenty normal-operation cases for metadata manifests, links, xattr, subdirectory mounts, quota, dirstat, warmup, and trash in the unified `dingofs-test` framework.

**Architecture:** Extend the existing typed helper protocol for namespace-local POSIX operations, extend Managed resources for subdirectory mounts, and add a separate allowlisted control-plane controller with journaled state restoration. Implement cases by capability family, then bind every case to an explicit Managed Group and retain the distinction between local contract tests and real-cluster acceptance.

**Tech Stack:** Go 1.25, Linux `os.Root`/`syscall`, JSON line helper protocol, YAML suite/environment configuration, existing DingoFS Managed driver and report/check ledger.

**Spec:** `docs/superpowers/specs/2026-11-11-next-20-filesystem-semantics-design.md`

## Global Constraints

- Do not add arbitrary shell execution to CaseContext, executor, or control-plane interfaces.
- POSIX operations accept only validated relative paths beneath the owned test namespace; reject absolute paths, `..`, unknown objects, and symlink escape.
- Xattr operations allow only `user.*` keys and values no larger than 64 KiB.
- Quota, dirstat, and trash mutation require `mutable_test_filesystem: true` and journaled baseline restoration.
- Warmup file lists may reference only files in the current test instance.
- A local PASS is not a real-cluster PASS; archive raw cluster reports before changing acceptance status.
- Use `/usr/local/go/bin/go` with writable `GOCACHE` and `GOMODCACHE` under `/tmp` in this sandbox.

## Review Focus

- A path swapped to a symlink between validation and syscall must be rejected and retain the namespace; pin this in Task 1 protocol integration tests.
- A helper response exceeding xattr, manifest, or frame limits must mark the transport broken; pin this in Tasks 1 and 2.
- A subdirectory mount whose mountinfo root or inode differs from the prepared directory must fail before the Case runs; pin this in Task 4.
- A quota/trash/dirstat restore failure must quarantine the environment and prevent later mutable Groups; pin this in Task 6.
- Duplicate, partial, or stale control command output must never be parsed as success; pin this in Tasks 7–9.

---

### Task 1: Safe link, symlink, lstat, and xattr protocol

**Files:**
- Create: `internal/drivers/posix/link_xattr_linux.go`
- Create: `internal/drivers/posix/link_xattr_linux_test.go`
- Modify: `internal/executor/protocol.go`
- Modify: `internal/executor/supervisor_linux.go`
- Modify: `internal/executor/helper_linux.go`
- Test: `internal/executor/link_xattr_integration_test.go`
- Modify: `internal/cases/catalog.go`

**Interfaces:**
- Consumes: existing `posix.Root`, protocol sequence checks, `executor.OpResult`, and owned-object identity tracking.
- Produces: `LinkClient`, `SymlinkClient`, and `XattrClient` Case interfaces backed by `Supervisor.Link`, `Symlink`, `Readlink`, `Lstat`, `SetXattr`, `GetXattr`, `ListXattr`, and `RemoveXattr`.

- [ ] **Step 1: Write failing POSIX driver tests**

Add tests named `TestRootHardlinkTracksBothNames`, `TestRootSymlinkLifecycleStaysInsideNamespace`, `TestRootXattrLifecycle`, and `TestRootLinkXattrRejectsUnsafePaths`. Assert inode/nlink identity, readlink text, `user.test` set/get/list/remove, 64 KiB acceptance, 64 KiB+1 rejection, absolute/parent path rejection, and symlink replacement rejection.

- [ ] **Step 2: Run the driver tests and confirm RED**

Run: `GOCACHE=/tmp/go-auto-build GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/drivers/posix -run 'TestRoot(Hardlink|Symlink|Xattr|LinkXattr)' -count=1`

Expected: build failure because the new Root methods do not exist.

- [ ] **Step 3: Implement driver methods**

Add exact methods:

```go
func (r *Root) Link(oldName, newName string) error
func (r *Root) Symlink(target, linkName string) error
func (r *Root) Readlink(name string) (string, error)
func (r *Root) Lstat(name string) (FileMetadata, error)
func (r *Root) SetXattr(name, key string, value []byte, flags int) error
func (r *Root) GetXattr(name, key string) ([]byte, error)
func (r *Root) ListXattr(name string) ([]string, error)
func (r *Root) RemoveXattr(name, key string) error
```

Extend POSIX metadata with `Nlink uint64` and `CTimeUnixNano int64`. Use descriptor-relative/no-follow operations and update ownership records only after proving resulting inode identities.

- [ ] **Step 4: Write failing protocol tests**

Test every request/response mapping, errno propagation, duplicate request handling, 64 KiB response limit, oversized readlink/list response, and path identity swap. Assert malformed or oversized responses set `Supervisor.broken`.

- [ ] **Step 5: Implement protocol and Case interfaces**

Add typed frame fields `XattrKey string`, `XattrFlags int`, and bounded `Data`/`Names` responses. Add Supervisor methods matching the Root methods and these interfaces in `catalog.go`:

```go
type LinkClient interface { Link(context.Context, string, string) (executor.OpResult, error) }
type SymlinkClient interface {
    Symlink(context.Context, string, string) (executor.OpResult, error)
    Readlink(context.Context, string) (string, executor.OpResult, error)
    Lstat(context.Context, string) (executor.FileMetadata, executor.OpResult, error)
}
type XattrClient interface {
    SetXattr(context.Context, string, string, []byte, int) (executor.OpResult, error)
    GetXattr(context.Context, string, string) ([]byte, executor.OpResult, error)
    ListXattr(context.Context, string) ([]string, executor.OpResult, error)
    RemoveXattr(context.Context, string, string) (executor.OpResult, error)
}
```

- [ ] **Step 6: Run focused tests and confirm GREEN**

Run the Task 1 driver and executor test packages with `-count=1`. Expected: PASS.

- [ ] **Step 7: Commit**

Commit message: `feat: add safe link symlink and xattr protocol`

### Task 2: Bounded metadata manifest protocol

**Files:**
- Create: `internal/drivers/posix/manifest_linux.go`
- Create: `internal/drivers/posix/manifest_linux_test.go`
- Modify: `internal/executor/protocol.go`
- Modify: `internal/executor/supervisor_linux.go`
- Modify: `internal/executor/helper_linux.go`
- Test: `internal/executor/manifest_integration_test.go`
- Modify: `internal/cases/catalog.go`

**Interfaces:**
- Consumes: Task 1 extended metadata and existing SHA-256 utilities.
- Produces: `ManifestClient.BuildManifest(context.Context, string) (executor.ManifestSummary, executor.OpResult, error)` and `executor.ManifestSummary{Entries, Files, Directories int64; SHA256 string; Samples []ManifestEntry}`.

- [ ] **Step 1: Write failing manifest tests**

Create deterministic trees with 0, 10, and 10,000 entries. Assert lexical path ordering, metadata/content inclusion, identical summaries from two traversals, changed digest after a one-byte or mode change, at most 32 samples, and rejection of traversal outside the owned root.

- [ ] **Step 2: Run tests and confirm RED**

Expected: undefined `BuildManifest` and `ManifestSummary`.

- [ ] **Step 3: Implement streaming summary generation**

Hash one canonical record per entry without returning the full manifest. Include relative path, type, inode, nlink, mode, size, mtime, ctime, and regular-file content SHA-256. Cap entries at 20,000 and samples at 32.

- [ ] **Step 4: Add protocol mapping and response-limit tests**

Add op `build_manifest`; reject invalid 64-character digest, negative counts, excessive samples, duplicate sample paths, or responses over the frame limit.

- [ ] **Step 5: Run focused tests and confirm GREEN**

Run: `go test ./internal/drivers/posix ./internal/executor -run Manifest -count=1` with writable Go caches. Expected: PASS.

- [ ] **Step 6: Commit**

Commit message: `feat: add bounded metadata manifest protocol`

### Task 3: Cases 1–8 for metadata, links, and xattr

**Files:**
- Create: `internal/cases/metadata_manifest.go`
- Create: `internal/cases/link_semantics.go`
- Create: `internal/cases/xattr_semantics.go`
- Create: corresponding `_test.go` files
- Create: eight YAML files under `internal/cases/definitions/{data,metadata,xattr}/`
- Modify: `internal/cases/registry.go`
- Modify: `internal/cases/data_parameters.go`
- Modify: `internal/cases/contract_test.go`
- Modify: `internal/cases/registry_test.go`
- Modify: `internal/runner/concurrency_policy.go`

**Interfaces:**
- Consumes: Tasks 1–2 interfaces and current writer-reader/multi-reader runner.
- Produces: registered Cases 1–8 with complete check-ledger contracts.

- [ ] **Step 1: Write failing successful-fixture contract tests**

Add fixture support for all eight IDs and assert each emitted check exactly matches its YAML definition.

- [ ] **Step 2: Write failing oracle tests**

Prove rejection of: one missing 10k manifest entry, wrong inode/nlink, symlink target mismatch, stale xattr after update/remove, lost xattr after rename/truncate, leaked xattr after recreate, and one-byte corruption in the near-64-KiB value.

- [ ] **Step 3: Implement handlers and definitions**

Use `metadata.cross_client_manifest_10k`, `data.hardlink_inode_coherence`, `data.symlink_semantics`, and the five approved `xattr.*` IDs. Require exact first observation under close-to-open where two clients participate; do not retry a stale first read into PASS.

- [ ] **Step 4: Register parameters and policies**

Validate `entry_count=10000`, xattr key prefix `user.`, `large_value_size=65535`, and bounded payload sizes. Assign namespace-only policy to single-client lifecycle work and unknown/exclusive policy to cross-client Cases as appropriate.

- [ ] **Step 5: Run Case and runner tests**

Run: `go test ./internal/cases ./internal/runner -run 'Manifest|Hardlink|Symlink|Xattr|Embedded' -count=1`. Expected: PASS.

- [ ] **Step 6: Commit**

Commit message: `feat: add metadata link and xattr cases`

### Task 4: Managed subdirectory mount resources

**Files:**
- Modify: `internal/environment/types.go`
- Modify: `internal/environment/session.go`
- Modify: `internal/drivers/dingofs/driver.go`
- Modify: `internal/config/load.go`
- Modify: `internal/config/validate.go`
- Test: `internal/environment/subdir_session_test.go`
- Test: `internal/drivers/dingofs/subdir_mount_test.go`
- Test: `internal/config/subdir_mount_test.go`
- Modify: `internal/cases/execution.go`
- Modify: `internal/applicability/match.go`

**Interfaces:**
- Consumes: Managed `ClientSpec`, mount identity checks, and Session cleanup journal.
- Produces: `ClientSpec.SubdirSourceRole string`, `ClientSpec.Subdir string`, capability `client.subdir-mount`, and a prepared subdir resource whose mountinfo root/inode is verified.

- [ ] **Step 1: Write failing config tests**

Accept a subdir role referencing one full-mount role in the same Group. Reject attached mode, missing source role, role cycles, absolute/unclean subdir, differing filesystem, and duplicate mount paths.

- [ ] **Step 2: Write failing Session/driver tests**

Assert source role starts first, unique directory is created, subdir mount starts second, root and inode are checked, cleanup stops subdir before source, and partial-start failure cleans only owned resources.

- [ ] **Step 3: Implement configuration and lifecycle**

Add the two ClientSpec fields and driver start inputs needed to pass DingoFS subdir mounting options. Record prepared inode and verified mount identity in Resource/report environment data.

- [ ] **Step 4: Run focused tests**

Run config, environment, dingofs driver, applicability, and runner packages. Expected: PASS.

- [ ] **Step 5: Commit**

Commit message: `feat: support managed subdirectory mount roles`

### Task 5: Cases 9–10 for subdirectory mounts

**Files:**
- Create: `internal/cases/subdir_mount.go`
- Create: `internal/cases/subdir_mount_test.go`
- Create: two YAML definitions under `internal/cases/definitions/mount_subdir/`
- Modify: registry, parameter, contract, policy, and registry tests

**Interfaces:**
- Consumes: Task 4 role binding; full role is writer, subdir role is reader, and normal role restart is available for remount.
- Produces: `mount_subdir.bidirectional_visibility` and `mount_subdir.remount_persistence`.

- [ ] **Step 1: Write failing fixtures and stale-read tests**

Assert bidirectional create/overwrite/rename/unlink path mapping, and reject a stale first open after either direction. For remount, assert fsync+close, normal restart, same prepared subdir inode, and first-read digest/size/inode/manifest.

- [ ] **Step 2: Implement both handlers and YAML contracts**

Use relative names at the subdir root and prefixed names at the full mount. Emit checks for both directions and every namespace transition.

- [ ] **Step 3: Run focused tests and confirm GREEN**

Run Case, environment, and runner subdir tests. Expected: PASS.

- [ ] **Step 4: Commit**

Commit message: `feat: add subdirectory mount consistency cases`

### Task 6: Journaled mutable-filesystem control framework

**Files:**
- Create: `internal/control/types.go`
- Create: `internal/control/controller.go`
- Create: `internal/control/controller_test.go`
- Modify: `internal/environment/types.go`
- Modify: `internal/environment/session.go`
- Modify: `internal/config/load.go`
- Modify: `internal/config/validate.go`
- Modify: `internal/report/types.go`
- Modify: `internal/cases/catalog.go`

**Interfaces:**
- Consumes: environment MDS/filesystem identity, endpoint execution model, and Session journal patterns.
- Produces: `control.Controller`, `control.Baseline`, `control.Evidence`, `Environment.MutableTestFilesystem bool`, allowlisted tool paths, and CaseContext controllers for quota/dirstat/warmup/trash.

- [ ] **Step 1: Write failing config tests**

Reject control capabilities without `mutable_test_filesystem: true`, missing absolute tool path, empty MDS/filesystem identity, unsupported command family, shared suite use, and unknown YAML keys.

- [ ] **Step 2: Write failing controller tests with a fake executable**

Assert argv is passed without shell parsing, stdout/stderr are bounded, timeout kills the owned process, filesystem identity is included, baseline is recorded before mutation, and journal is fsynced.

- [ ] **Step 3: Write failing restore/quarantine tests**

Assert successful restore is verified, restore mismatch and tool failure quarantine Session, later mutable Groups are refused, and evidence is attached to reports.

- [ ] **Step 4: Implement control framework**

Define family-specific typed request methods rather than `Run(command string)`. Store journal under the existing output/session directory and never inside the tested filesystem.

- [ ] **Step 5: Run focused tests**

Run: `go test ./internal/control ./internal/config ./internal/environment ./internal/report -count=1`. Expected: PASS.

- [ ] **Step 6: Commit**

Commit message: `feat: add journaled filesystem control framework`

### Task 7: Quota controller and Cases 11–15

**Files:**
- Create: `internal/control/quota.go`
- Create: `internal/control/quota_test.go`
- Create: `internal/cases/quota.go`
- Create: `internal/cases/quota_test.go`
- Create: five YAML definitions under `internal/cases/definitions/quota/`
- Modify: registry, parameters, contracts, policy, applicability, and report tests

**Interfaces:**
- Consumes: Task 6 controller and existing file/directory mutation clients.
- Produces: `QuotaController.Get`, `SetFilesystem`, `SetDirectory`, `Clear`, and Cases 11–15.

- [ ] **Step 1: Write failing quota parser tests**

Parse capacity/inode limits and current usage from complete output. Reject duplicate fields, missing identity, negative values, stale filesystem ID, partial output, and nonzero exit.

- [ ] **Step 2: Implement quota controller**

Use exact typed requests and re-query after every mutation. Preserve baseline for final restore.

- [ ] **Step 3: Write failing Case success and oracle tests**

Cover below/equal/over capacity and inode limits, parent/subdir stricter limit, usage reclaim after truncate/unlink/rmdir/recreate, cross-directory move accounting, and atomic rename failure when target quota is exceeded.

- [ ] **Step 4: Implement Cases and definitions**

Require `control.quota`; use small deterministic byte limits and inode counts so tests do not allocate GiB. Check exact errno from the product contract and exact queried usage deltas.

- [ ] **Step 5: Run focused tests**

Run quota controller, Case contract, config, applicability, and runner tests. Expected: PASS.

- [ ] **Step 6: Commit**

Commit message: `feat: add filesystem and directory quota cases`

### Task 8: Dirstat controller and Cases 16–18

**Files:**
- Create: `internal/control/dirstat.go`
- Create: `internal/control/dirstat_test.go`
- Create: `internal/cases/dirstat.go`
- Create: `internal/cases/dirstat_test.go`
- Create: three YAML definitions under `internal/cases/definitions/dirstat/`
- Modify: registration, parameters, contracts, policy, applicability, and report tests

**Interfaces:**
- Consumes: Task 6 controller and POSIX directory/file operations.
- Produces: `DirStat{Files, Directories, Inodes, Length int64}`, typed `Info`, `InfoRecursive`, and `Sync` calls, and Cases 16–18.

- [ ] **Step 1: Write failing output parser tests**

Accept one complete record for the requested inode/path. Reject duplicate records, missing counters, negative counters, mismatched path/inode, partial output, warning-only output, and nonzero exit.

- [ ] **Step 2: Implement dirstat controller**

Return structured counters and raw evidence digest; do not infer success from command text alone.

- [ ] **Step 3: Write failing handler tests**

Assert exact deltas for mkdir/create/append/truncate/unlink/rmdir, unchanged same-directory rename, source/target/ancestor changes for cross-directory rename, and equality among info, recursive ground truth, and sync results.

- [ ] **Step 4: Implement handlers and definitions**

Use an explicit bounded convergence window only where the product reports asynchronous dirstat flush; record every observation and fail regression or wrong stable values.

- [ ] **Step 5: Run focused tests and confirm GREEN**

Expected: all dirstat, Case contract, and policy tests PASS.

- [ ] **Step 6: Commit**

Commit message: `feat: add directory statistics cases`

### Task 9: Warmup/trash controllers and Cases 19–20

**Files:**
- Create: `internal/control/warmup.go`
- Create: `internal/control/warmup_test.go`
- Create: `internal/control/trash.go`
- Create: `internal/control/trash_test.go`
- Create: `internal/cases/warmup.go`
- Create: `internal/cases/warmup_test.go`
- Create: `internal/cases/trash.go`
- Create: `internal/cases/trash_test.go`
- Create: YAML definitions under `internal/cases/definitions/{warmup,trash}/`
- Modify: registrations, parameters, contracts, policies, applicability, and report tests

**Interfaces:**
- Consumes: Task 6 controller, cache observation, Task 1 inode metadata, and existing digest operations.
- Produces: typed warmup directory/filelist operations, typed trash list/restore operations, and Cases 19–20.

- [ ] **Step 1: Write failing warmup controller tests**

Assert filelist entries are canonical paths within the instance, list file uses safe local temp storage, completion output identifies the request, cache counters are monotonic, and duplicate/partial/stale output is rejected.

- [ ] **Step 2: Implement warmup controller and handler**

Run directory warmup and selective filelist warmup. Check selected payload digests, cache growth lower bound, and an unselected guard file. Treat timing only as diagnostic.

- [ ] **Step 3: Write failing trash controller tests**

Parse entries into `{Bucket, ParentInode, Inode, Name}`; reject ambiguity, identity mismatch, traversal, duplicate matches, stale bucket, partial restore output, and nonzero exit.

- [ ] **Step 4: Implement trash controller and handler**

Delete one current-instance file, identify exactly one trash entry, restore it, verify content/size/digest/inode evidence, and prove the entry is gone. Baseline/restore trash configuration through Task 6.

- [ ] **Step 5: Run focused tests and confirm GREEN**

Run control, cases, cache evidence, config, and report tests. Expected: PASS.

- [ ] **Step 6: Commit**

Commit message: `feat: add warmup and trash integrity cases`

### Task 10: Formal suites, coverage, documentation, and acceptance

**Files:**
- Create: `configs/suites/managed/filesystem-semantics-20.yaml`
- Create or modify: a dedicated environment under `configs/environments/` with explicit mutable/control declarations
- Modify: `internal/config/suite_coverage.go`
- Modify: `internal/config/suite_coverage_test.go`
- Modify: `docs/generated/case-catalog.md`
- Modify: `docs/generated/suite-coverage.md`
- Create: `docs/filesystem-semantics-20-coverage-audit.md`
- Create when run: `docs/<cluster>-filesystem-semantics-20-<date>-reports/`

**Interfaces:**
- Consumes: all previous tasks.
- Produces: twenty explicit Groups, selection tests, generated docs, and raw acceptance evidence.

- [ ] **Step 1: Write the failing twenty-selection test**

Add `TestFilesystemSemanticsTwentyScenariosSelected` with exactly twenty `{group, caseID}` pairs. Assert every selected Group has one expected Case, required roles, exact capabilities, and the intended cache/mutable profile.

- [ ] **Step 2: Add suite and environment configuration**

Use separate Groups per Case. Keep mutable quota/dirstat/trash Groups serial and lifecycle-exclusive. Do not enable mutable Groups in a general shared environment.

- [ ] **Step 3: Generate and check documentation**

Run both catalog and suite doc generators, then their `--check` modes. Update the audit with local/cluster status for each of the twenty Cases.

- [ ] **Step 4: Run focused verification**

Run all new control, driver, executor, environment, Case, config, applicability, report, and runner tests with `-count=1`. Expected: PASS.

- [ ] **Step 5: Run full verification**

Run: `GOCACHE=/tmp/go-auto-build GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./... -count=1`

Expected: all packages PASS.

- [ ] **Step 6: Validate configuration offline**

Run `dingofs-test validate` for the new suite and dedicated environment. Expected: `VALID (configuration only; environment not probed)`.

- [ ] **Step 7: Execute real-cluster acceptance where capabilities are available**

Run plan first, then the non-mutable families, subdir family, quota family, dirstat family, warmup, and trash serially. Archive raw JSON reports and disclose FAIL, ERROR, INCONCLUSIVE, and unavailable capability results without weakening oracles.

- [ ] **Step 8: Commit**

Commit message: `test: add next twenty filesystem semantics suite`

## Self-Review Result

- Spec coverage: all twenty Case IDs map to Tasks 3, 5, 7, 8, and 9; isolation, reporting, and acceptance map to Tasks 4, 6, and 10.
- Type consistency: POSIX interfaces are produced in Tasks 1–2 and consumed by Tasks 3/9; control interfaces are produced in Task 6 and specialized in Tasks 7–9.
- Review focus: every listed risk has an explicit failing test in its owning task.
- Proportion: the plan fixes interfaces, failure oracles, and commands while leaving implementation bodies to the executor.
