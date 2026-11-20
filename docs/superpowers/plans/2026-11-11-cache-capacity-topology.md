# Cache Capacity and Topology Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add six normal-operation cache-node cases for multi-directory initialization, configured capacity ratios, independent disk status, and real 5%/10% free-space thresholds.

**Architecture:** Extend isolated cache resources with typed, driver-owned disk layouts and allowlisted vars/log observations. Keep four portable topology cases separate from two local capability-gated threshold cases that use an identity-recorded 500MB loop filesystem with reverse cleanup.

**Tech Stack:** Go 1.25, Linux loop/mount/statfs operations, existing cachegroup helper protocol, YAML case catalog and Managed suite framework.

**Spec:** `docs/superpowers/specs/2026-11-11-cache-capacity-topology-design.md`

## Global Constraints

- Cover normal cache-node operation only; do not inject process, network, or service failures.
- Cache directory paths are generated beneath the exclusive session workspace; definitions cannot supply arbitrary absolute paths.
- Threshold fixtures are local only and require `cache.disk-fixture`.
- The backing file is exactly 500MB and cleanup targets only recorded owned identities.
- Reject root, home, workspace-root, unresolved, symlinked, remote, or broad cleanup targets.
- Vars and logs use fixed allowlists; never expose arbitrary commands, variable names, regexes, or paths to handlers.
- Capacity ratio assertions cover configured values only, not runtime used-byte distribution.
- Threshold cases do not validate client IO degradation or stage-full.
- Use `/usr/local/go/bin/go`, `GOCACHE=/tmp/go-auto-build`, and `GOMODCACHE=/tmp/go-auto-mod`.
- The workspace has no usable Git repository; record RED/GREEN evidence instead of claiming commits unless Git becomes available.

## Review Focus

- Duplicate or symlinked cache directories must be rejected before process start; Task 1 pins both.
- Index 0 evidence must never satisfy index 1 checks; Task 2 pins independent allowlisted lookup.
- Partial fixture setup must clean only the exact resources already created, in reverse order; Task 3 pins every failure boundary.
- A threshold case without `cache.disk-fixture` must be unsupported, never downgraded to configuration validation; Task 5 pins applicability.
- A 5% case must not accidentally accept the 10%/90.00 marker, or vice versa; Task 5 pins cross-threshold rejection.

---

### Task 1: Typed cache disk layouts and configuration validation

**Files:**
- Modify: `internal/cachegroup/session_types.go`
- Modify: `internal/config/cache_resources.go`
- Modify: cache resource YAML document types in `internal/config/`
- Test: `internal/config/cache_resources_test.go`
- Test: `internal/cachegroup/session_test.go`

**Interfaces:**
- Consumes: isolated `cachegroup.Resource`, exclusive cache node `WorkRoot`.
- Produces: `DiskLayout`, `DiskDirectory{Index int, CapacityBytes int64}`, `FreeSpaceRatio float64`, and `Fixture bool` carried into `NodeResource`.

- [ ] Write failing tests for two plain directories, capacities `10240`/`20480`, stable index order, duplicate directories, symlink paths, zero/negative/oversized capacity, fixture without capability, and fixture on a remote node.
- [ ] Run `go test ./internal/config ./internal/cachegroup -run 'DiskLayout|CacheResource' -count=1`; expect missing typed layout fields and validation.
- [ ] Add typed YAML/resource fields and validation; definitions select named layouts while the driver resolves owned absolute paths.
- [ ] Run the focused tests; expect PASS.
- [ ] Record RED/GREEN evidence and commit `feat: add typed cache disk layouts` only if Git becomes usable.

### Task 2: Multi-directory rendering and allowlisted observations

**Files:**
- Modify: `internal/cachegroup/node_linux.go`
- Modify: `internal/cachegroup/node_transport_linux.go`
- Modify: `internal/cachegroup/session.go`
- Modify: `internal/cachegroup/session_types.go`
- Test: `internal/cachegroup/node_linux_test.go`
- Test: `internal/cachegroup/session_test.go`

**Interfaces:**
- Consumes: Task 1 disk layout.
- Produces: `Controller.CacheVar(context.Context, role, name string) (string, error)` and `Controller.CacheLogContains(context.Context, role, marker string) (bool, error)` plus evidence containing resolved directories and capacities.

- [ ] Write RED tests for exact `--cache_dir=path0,path1` and `--cache_dir=path0:10240,path1:20480` rendering, deterministic order, and no shell interpolation.
- [ ] Write RED tests allowing only `dingofs_disk_cache_0_cache_full` and `_1_cache_full`, rejecting other names and proving index separation.
- [ ] Write RED tests allowing only the fixed high-usage marker, `90.00`, and `95.00`; reject arbitrary patterns and cap returned evidence.
- [ ] Implement helper protocol operations that read the cache vars endpoint and bounded owned log without executing a shell.
- [ ] Extend session evidence with normalized directories, capacities, observed vars, and log markers.
- [ ] Run `go test ./internal/cachegroup -run 'CacheDir|CacheVar|CacheLog' -count=1`; expect PASS.
- [ ] Record evidence and commit `feat: observe cache disk instances safely` only if possible.

### Task 3: Capability-gated local disk fixture

**Files:**
- Create: `internal/cachegroup/disk_fixture_linux.go`
- Create: `internal/cachegroup/disk_fixture_linux_test.go`
- Modify: `internal/cachegroup/node_linux.go`
- Modify: `internal/cachegroup/session.go`
- Modify: `internal/cachegroup/session_types.go`

**Interfaces:**
- Consumes: Task 1 `Fixture`, `FreeSpaceRatio`, local node workspace and cleanup timeout.
- Produces: `DiskFixtureEvidence{BackingFile, LoopDevice, MountPoint string; Device uint64; FreeRatio float64; SizeBytes int64}` and an idempotent reverse cleanup operation.

- [ ] Write failing lifecycle tests with injectable privileged operations for backing-file creation, loop allocation, filesystem creation, mount, statfs-based fill, and exact evidence.
- [ ] Add one failure test after each setup boundary; assert cleanup order is filler → unmount → detach loop → remove mount/backing file and never touches an unrecorded target.
- [ ] Add rejection tests for remote nodes, symlinked work roots, `/`, home, workspace root, unresolved loop identity, and a backing size other than exactly 500MB.
- [ ] Implement the fixture behind a narrow operation interface; production uses validated absolute binaries/arguments without a shell.
- [ ] Calculate fill bytes from statfs so free ratio is below the requested threshold while retaining at least 10MB; verify the achieved ratio before cache start.
- [ ] Run `go test ./internal/cachegroup -run DiskFixture -count=1`; expect PASS without requiring a real loop device.
- [ ] Record evidence and commit `feat: add isolated cache disk fixture` only if possible.

### Task 4: Four portable capacity/topology cases

**Files:**
- Create: `internal/cases/cache_disk_topology.go`
- Create: `internal/cases/cache_disk_topology_test.go`
- Create four YAML files under `internal/cases/definitions/cache_node/`
- Modify: `internal/cases/catalog.go`
- Modify: `internal/cases/registry.go`
- Modify: case parameter, contract, stable-ID tests.
- Modify: `internal/runner/concurrency_policy.go`

**Interfaces:**
- Consumes: Task 2 controller observations and evidence.
- Produces: the first four approved case IDs.

- [ ] Write handler success tests and failing oracles for missing second directory, duplicate index, wrong `cache_full`, wrong capacity, reversed order, and a ratio other than exactly 1:2.
- [ ] Run `go test ./internal/cases -run CacheDiskTopology -count=1`; expect undefined handlers and RED.
- [ ] Implement the four handlers: start `member1`, wait for one online member, assert two independent vars equal `0`, and compare exact capacities or reduced ratio as required.
- [ ] Add definitions, no-extra-parameter schemas, cache member requirements, explicit lifecycle policies, and successful contract fixtures.
- [ ] Run cases, cachegroup, and runner focused tests; expect PASS.
- [ ] Record evidence and commit `feat: add cache disk topology cases` only if possible.

### Task 5: Two real free-space threshold cases

**Files:**
- Create: `internal/cases/cache_disk_threshold.go`
- Create: `internal/cases/cache_disk_threshold_test.go`
- Create: two YAML files under `internal/cases/definitions/cache_node/`
- Modify: registry, applicability, parameter, contract, stable-ID, and runner policy tests.

**Interfaces:**
- Consumes: Task 2 vars/log observations and Task 3 fixture evidence.
- Produces: `cache_node.free_space_threshold_10pct` and `cache_node.free_space_threshold_5pct`, both requiring `cache.disk-fixture`.

- [ ] Write RED success fixtures asserting achieved ratio below `0.10`/`0.05`, `cache_full=1`, high-usage marker, and `90.00`/`95.00` respectively.
- [ ] Write failure tests for ratio at or above threshold, `cache_full=0`, missing high-usage marker, missing numeric marker, and cross-accepting the other threshold marker.
- [ ] Implement a shared threshold handler parameterized only by the two fixed specifications.
- [ ] Register both cases with local fixture capability and lifecycle exclusivity; add applicability tests proving absent capability yields unsupported before any start action.
- [ ] Run `go test ./internal/cases ./internal/applicability ./internal/runner -run 'CacheDiskThreshold|DiskFixture|Policy' -count=1`; expect PASS.
- [ ] Record evidence and commit `feat: add cache free-space threshold cases` only if possible.

### Task 6: Dedicated suite, generated docs, audit, and verification

**Files:**
- Create: `configs/suites/managed/cache-capacity-topology-6.yaml`
- Create or modify: compatible local Managed environment with explicit disk-fixture capability.
- Modify: `internal/config/suite_coverage_test.go`
- Regenerate: `docs/generated/case-catalog.md`
- Regenerate: `docs/generated/suite-coverage.md`
- Create: `docs/cache-capacity-topology-6-coverage-audit.md`
- Create: `.superpowers/sdd/2026-11-11-cache-capacity-topology/progress.md`

**Interfaces:**
- Consumes: all six registered cases and their resource/capability requirements.
- Produces: exactly six selected group/ID pairs, portable and privileged suite selections, and documented evidence status.

- [ ] Write failing `TestCacheCapacityTopologySixScenariosSelected` asserting exactly six groups and one case per group; threshold groups must declare `cache.disk-fixture`.
- [ ] Add a suite with four portable isolated cache groups and two local fixture groups; keep fixture groups lifecycle-exclusive and non-remote.
- [ ] Generate both documents and run both `--check` commands.
- [ ] Run offline `dingofs-test validate`; expect `VALID (configuration only; environment not probed)`.
- [ ] Write the audit distinguishing unit/config evidence from live privileged execution; do not claim threshold PASS without archived raw reports.
- [ ] Run all modified packages, then `go test ./... -count=1`; fix all regressions before completion.
- [ ] Record final evidence and commit `test: add cache capacity topology suite` only if Git is usable.

## Self-Review Result

- Spec coverage: all six IDs, portable/privileged separation, allowlists, 500MB fixture, exact thresholds, reverse cleanup, suite, and audit map to Tasks 1–6.
- Type consistency: Task 1 layouts feed Tasks 2–3; Tasks 2–3 extend the same controller/evidence consumed by Tasks 4–5; Task 6 consumes all registrations.
- Review focus: duplicate/symlink paths, index separation, partial cleanup, missing capability, and cross-threshold markers each have an owning RED test.
- Proportion: six independently reviewable deliverables; privileged lifecycle is isolated from portable handlers and configuration.
