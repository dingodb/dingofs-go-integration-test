# Two-client overwrite visibility implementation plan

> For agentic workers: implement inline with test-first steps; this workspace is not a Git repository.

**Goal:** Verify that a second attached DingoFS client sees an initial write, an overwrite, and deletion performed by the first client.

**Architecture:** An attached group with `writer` and `reader` roles selects `data.overwrite_visibility`. The writer helper creates a random per-run namespace; the reader helper joins that namespace through a different mount and cannot write or remove. The runner holds both helpers during the scenario, closes the reader first, then lets the writer clean the namespace. Existing single-client groups keep their behavior.

**Tech Stack:** Go 1.24, YAML v3, Linux FUSE mount identity, existing helper protocol.

**Spec:** `fstest-final-design.md` sections 7 and 8; this plan implements the first attached two-client visibility slice only.

## Global constraints

- Use only explicit attached mount roots; do not start, stop, or reconfigure borrowed clients.
- The two mount roots must identify different FUSE mounts of the same filesystem source and root.
- A reader helper must never create or delete the shared namespace or modify its files.
- Do not convert content correctness into a claim about remote-cache hits or restart durability.
- Keep existing `fs.smoke` and `data.overwrite` results and artifact formats intact.

## Tasks

### Task 1: Configuration and mount identity

**Files:** `internal/config/load.go`, `internal/config/load_test.go`, `internal/runner/plan.go`, `internal/runner/plan_test.go`, `configs/local/16-tikv.yaml`.

- [x] Add a failing loader test: an attached `writer`/`reader` group with `data.overwrite_visibility` loads; duplicate/same mounts, managed dual roles, and missing role fail.
- [x] Accept either one `primary` role with existing cases or exactly `writer`/`reader` with the new case.
- [x] Add a failing plan test showing two distinct fixture mounts are probed and mismatched filesystem identities block the group.
- [x] Probe both attached mounts; require different mount IDs/devices and matching FSType, Source, and Root.
- [x] Add the normal TiKV and RDMA TiKV mounts to a dedicated two-client group in the local YAML.

### Task 2: Shared namespace helper

**Files:** `internal/drivers/posix/root_linux.go`, `internal/drivers/posix/root_linux_test.go`, `internal/executor/protocol.go`, `internal/executor/helper_linux.go`, `internal/executor/protocol_test.go`.

- [x] Add a failing test: the reader opens an existing namespace through a second root, reads writer data, and closing reader leaves the namespace untouched.
- [x] Add a failing test: reader startup fails for missing/unsafe namespace and reader write/remove requests are rejected.
- [x] Add `JoinExisting` to `StartSpec`; it opens an enforced read-only `posix.OpenShared` root for a reader and preserves `posix.Open` for a writer.
- [x] Ensure writer-only cleanup removes the instance after the reader helper has closed.

### Task 3: Scenario and runner

**Files:** `internal/cases/catalog.go`, `internal/cases/cross_client.go`, `internal/cases/cross_client_test.go`, `internal/runner/run.go`, `internal/executor/group_session_integration_test.go`.

- [x] Add a failing scenario test: reader observes version 1 and version 2 (64 KiB each), then absence after deletion; stale version 1 on the second read fails.
- [x] Implement `data.overwrite_visibility` with writer and reader clients in `CaseContext` and required checks for both generations.
- [x] Add a failing runner integration test: two helpers use one instance namespace, report both actor events, and leave no owned test file after success.
- [x] Start writer then reader helper; run the scenario; close reader then writer; retain evidence on failure.

### Task 4: Verification and documentation

**Files:** `docs/p01-p04-usage.md`, `README.md`.

- [x] Run all Go tests and build the CLI with the project's temporary Go cache.
- [x] Run `plan` on node 16 and confirm both mount identities are accepted.
- [x] Run the new two-client group on node 16 and inspect the JSON report and mount state.
- [x] Document what the new case establishes and its limits.
