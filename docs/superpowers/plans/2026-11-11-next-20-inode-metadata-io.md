# Next 20 Inode, Metadata, Xattr, Subdir, and IO Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement twenty approved normal-operation cases covering held file descriptions, inode/timestamp metadata, xattr coupling, nested subdirectory views, and deterministic IO integrity.

**Architecture:** Extend the existing owned POSIX helper and sequenced executor protocol with held-FD, chmod, and deterministic positional-IO primitives. Build cases on typed capabilities, then register one explicit Managed group per case and preserve strict first-observation and exact-digest oracles.

**Tech Stack:** Go 1.25, Linux `os.Root`/`syscall`, JSON-line helper protocol, YAML definitions, existing check ledger and Managed runner.

**Spec:** `docs/superpowers/specs/2026-11-11-next-20-inode-metadata-io-design.md`

## Global Constraints

- No arbitrary shell execution in drivers, executor, CaseContext, or handlers.
- All namespace paths are validated relative paths beneath the owned instance root.
- Held descriptors are session-scoped, identity-checked, and closed during cleanup.
- First close-to-open observation is authoritative; a retry cannot turn stale data into PASS.
- Permission coverage changes mode bits only; UID/GID, ACL, sticky-bit, and privilege matrices are excluded.
- IO sizes are `4KiB,128KiB,4MiB,16MiB,64MiB`; performance is diagnostic only.
- Remote Managed subdirectory provisioning remains unsupported.
- Use `/usr/local/go/bin/go` with `GOCACHE=/tmp/go-auto-build` and `GOMODCACHE=/tmp/go-auto-mod`.
- This workspace has an empty `.git` directory; record RED/GREEN evidence in the SDD ledger instead of claiming commits unless Git becomes available.

## Review Focus

- Held FD after rename/unlink must retain the original inode and remain readable; Task 1 pins cleanup and namespace transitions.
- Concurrent read must never assemble bytes from two published versions; Task 2 pins one-byte mixed-version corruption.
- Timestamp resolution must not create false PASS/FAIL; Task 3 pins regression, equality, and resolution crossing.
- Readdir/stat/manifest must reject duplicates and identity mismatch, not only count mismatch; Task 4 pins all three.
- Random IO expected state must account for overlapping writes deterministically; Task 7 pins overlap, seed repeatability, and final digest.

---

### Task 1: Safe held-file-description protocol

**Files:**
- Create: `internal/drivers/posix/held_fd_linux.go`
- Create: `internal/drivers/posix/held_fd_linux_test.go`
- Modify: `internal/executor/protocol.go`
- Modify: `internal/executor/helper_linux.go`
- Modify: `internal/executor/supervisor_linux.go`
- Create: `internal/executor/held_fd_integration_test.go`
- Modify: `internal/cases/catalog.go`

**Interfaces:**
- Consumes: owned `posix.Root`, `executor.FileMetadata`, protocol sequencing and cleanup.
- Produces: `HeldFileClient` with `OpenHeld`, `ReadHeldAt`, `WriteHeldAt`, `StatHeld`, and `CloseHeld`; namespace operations continue through existing clients.

- [ ] Write failing driver tests `TestHeldFDRenameUnlinkIdentity`, `TestHeldFDTruncateEOF`, `TestHeldFDCleanup`, and `TestHeldFDRejectsUnsafePath`.
- [ ] Run `go test ./internal/drivers/posix -run HeldFD -count=1`; expect undefined held-FD APIs.
- [ ] Implement one active held descriptor per helper session, positional IO bounds, identity capture, and unconditional close in helper cleanup.
- [ ] Write protocol tests for invalid state transitions, oversized reads, identity replacement, duplicate close, and helper exit cleanup.
- [ ] Implement typed frame operations and `HeldFileClient`; increment protocol/build constants.
- [ ] Run driver, executor, and cases packages; expect PASS.
- [ ] Record RED/GREEN evidence and commit `feat: add safe held file descriptor protocol` if Git is available.

### Task 2: Cases 1–4 for concurrent IO and held-FD lifecycle

**Files:**
- Create: `internal/cases/held_fd_semantics.go`
- Create: `internal/cases/held_fd_semantics_test.go`
- Create: four YAML files under `internal/cases/definitions/data/`
- Modify: registry, parameter, contract, ID, and runner policy tests.

**Interfaces:**
- Consumes: Task 1 `HeldFileClient`, existing link/rename/truncate clients.
- Produces: cases 1–4 from the approved list.

- [ ] Write success fixtures plus failing oracles for mixed-version read, wrong held inode after rename, stale length after truncate, and premature data loss after final unlink.
- [ ] Run focused tests; expect undefined handlers and RED.
- [ ] Implement `WriteDuringReadConsistency`, `RenameOpenFDPersistence`, `TruncateOpenFDVisibility`, and `HardlinkOpenFDLifecycle` with exact inode/content checks.
- [ ] Add YAML contracts, bounded parameters, registrations, and explicit policies.
- [ ] Run `go test ./internal/cases ./internal/runner -run 'Held|WriteDuring|Embedded' -count=1`; expect PASS.
- [ ] Record evidence and commit `feat: add held descriptor consistency cases` if possible.

### Task 3: Chmod and timestamp protocol plus Cases 5–9

**Files:**
- Create: `internal/drivers/posix/metadata_mutation_linux.go`
- Test: `internal/drivers/posix/metadata_mutation_linux_test.go`
- Modify: executor protocol/helper/supervisor.
- Create: `internal/cases/inode_metadata_semantics.go`
- Test: `internal/cases/inode_metadata_semantics_test.go`
- Create: five YAML files under `internal/cases/definitions/metadata/`
- Modify: standard catalog/parameter/contract/policy tests.

**Interfaces:**
- Consumes: `FileMetadata{Inode,Mode,Size,ModTimeUnixNano,CTimeUnixNano}` and close-to-open pair runner.
- Produces: `ModeClient.Chmod`, directory metadata access, and cases 5–9.

- [ ] Write RED driver/protocol tests for owned file/directory chmod, symlink rejection, swapped parent, and metadata response validation.
- [ ] Implement descriptor-relative chmod and directory metadata transport.
- [ ] Write handler oracle tests for ctime regression, unchanged data mtime, directory mode mismatch, reused overwrite inode, and reused unlink/recreate inode.
- [ ] Implement timestamp-resolution crossing helper and the five handlers without stale-read retry.
- [ ] Add definitions and registry plumbing; run driver/executor/case/runner tests to GREEN.
- [ ] Record evidence and commit `feat: add inode timestamp identity cases` if possible.

### Task 4: Exact directory-set Cases 10–12

**Files:**
- Create: `internal/cases/directory_identity_semantics.go`
- Test: `internal/cases/directory_identity_semantics_test.go`
- Create: three metadata YAML definitions.
- Modify: catalog/parameter/contract/policy/applicability tests.

**Interfaces:**
- Consumes: manifest, paged readdir, metadata, chmod, and multi-reader capabilities.
- Produces: cases 10–12, with case 11 requiring two independent readers.

- [ ] Write RED oracles for missing entry, duplicate entry, wrong type/inode, stale second reader, and unchanged reader mode after chmod.
- [ ] Implement canonical readdir/stat/manifest comparison and three-client first-observation comparison.
- [ ] Add exact definitions, registrations, and role requirements.
- [ ] Run focused Case, applicability, and runner tests; expect PASS.
- [ ] Record evidence and commit `feat: add directory identity consistency cases` if possible.

### Task 5: Xattr/inode coupling Cases 13–16

**Files:**
- Create: `internal/cases/xattr_inode_semantics.go`
- Test: `internal/cases/xattr_inode_semantics_test.go`
- Create: four YAML files under `internal/cases/definitions/xattr/`
- Modify: standard registry/contract/policy tests.

**Interfaces:**
- Consumes: existing `XattrClient`, `LinkClient`, rename and truncate capabilities.
- Produces: cases 13–16.

- [ ] Write failing oracles for lost value after rename/move/truncate and divergent hardlink values/inodes.
- [ ] Implement every transition with pre/post inode and exact xattr value checks on both clients.
- [ ] Add definitions, registrations, and no-extra-parameter schemas.
- [ ] Run `go test ./internal/cases ./internal/runner -run 'Xattr.*(Rename|Move|Truncate|Hardlink)|Embedded' -count=1`; expect PASS.
- [ ] Record evidence and commit `feat: add xattr inode coupling cases` if possible.

### Task 6: Nested subdirectory Cases 17–18

**Files:**
- Modify: `internal/drivers/dingofs/process_linux.go`
- Test: `internal/drivers/dingofs/subdir_mount_test.go`
- Create: `internal/cases/subdir_nested.go`
- Test: `internal/cases/subdir_nested_test.go`
- Create: two YAML files under `internal/cases/definitions/mount_subdir/`
- Modify: config selection and standard registry tests.

**Interfaces:**
- Consumes: local Managed `ClientSpec.Subdir`, source inode verification, pair runner.
- Produces: nested safe path preparation and cases 17–18.

- [ ] Write RED tests for nested component creation/order, symlink component rejection, and root/inode mismatch.
- [ ] Extend local preparation while retaining reverse cleanup and remote rejection.
- [ ] Write stale-entry oracles for rename into/out of the mounted subtree and nested path mapping.
- [ ] Implement handlers, definitions, registrations, and dedicated group topology.
- [ ] Run config, driver, case, and runner tests; expect PASS.
- [ ] Record evidence and commit `feat: add nested subdirectory consistency cases` if possible.

### Task 7: Deterministic positional IO engine and Cases 19–20

**Files:**
- Create: `internal/drivers/posix/io_matrix_linux.go`
- Test: `internal/drivers/posix/io_matrix_linux_test.go`
- Modify: executor protocol/helper/supervisor.
- Create: `internal/cases/io_integrity_matrix.go`
- Test: `internal/cases/io_integrity_matrix_test.go`
- Create: two YAML files under `internal/cases/definitions/io/`
- Modify: standard registry/parameter/contract/policy tests.

**Interfaces:**
- Consumes: deterministic seed, positional write/read, digest and frame chunking.
- Produces: bounded `IOPatternClient` and cases 19–20.

- [ ] Write RED engine tests for the five exact block sizes, four patterns, overlapping random writes, repeated seeds, partial syscalls, and one-byte digest corruption.
- [ ] Implement chunked positional IO without allocating more than one block plus the expected-state buffer; cap total case data explicitly.
- [ ] Implement block-size and pattern handlers with exact length/SHA-256 and diagnostic timing.
- [ ] Add bounded list parameters, definitions, registrations, and policies.
- [ ] Run driver/executor/case/runner tests; expect PASS.
- [ ] Record evidence and commit `feat: add deterministic io integrity matrices` if possible.

### Task 8: Dedicated suite, docs, audit, and final verification

**Files:**
- Create: `configs/suites/managed/inode-metadata-io-20.yaml`
- Modify or create: compatible local Managed environment selection.
- Modify: `internal/config/suite_coverage_test.go`
- Regenerate: `docs/generated/case-catalog.md`, `docs/generated/suite-coverage.md`
- Create: `docs/inode-metadata-io-20-coverage-audit.md`

**Interfaces:**
- Consumes: all twenty registered cases and required capabilities.
- Produces: exactly twenty selected groups and documented local/cluster status.

- [ ] Write failing `TestInodeMetadataIOTwentyScenariosSelected` with the exact twenty group/ID pairs.
- [ ] Add the dedicated suite with one case per group and safe profiles/topologies.
- [ ] Generate both docs and run both `--check` commands.
- [ ] Run offline `dingofs-test validate`; expect `VALID (configuration only; environment not probed)`.
- [ ] Run all modified packages, then `go test ./... -count=1`; disclose the known configured-attached temp-directory failures if still present.
- [ ] Update audit with local evidence; do not mark cluster PASS without archived raw reports.
- [ ] Record final evidence and commit `test: add inode metadata io twenty suite` if possible.

## Self-Review Result

- Spec coverage: all twenty IDs map exactly to Tasks 2–7; suite and acceptance map to Task 8.
- Type consistency: Task 1 produces held-FD APIs consumed by Task 2; Task 3 produces chmod/metadata APIs consumed by Task 4; existing xattr/subdir APIs are reused by Tasks 5–6.
- Review focus: held identity, mixed reads, timestamp resolution, exact directory sets, and overlapping random writes each have an owning RED test.
- Proportion: eight independently testable deliverables, with protocol primitives separated from handlers and suite work.
