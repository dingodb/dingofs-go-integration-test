# Cache Capacity and Topology Normal-Operation Design

## Intent

Add six normal-operation cache-node cases derived from the reference integration suite. The cases verify multi-directory initialization, configured capacity ratios, independent per-directory status, and real 5%/10% free-space threshold detection without injecting process, network, or service failures.

## Scope

The batch contains:

1. `cache_node.multi_cache_dirs_initialization`
2. `cache_node.multi_dir_size_ratio_initialization`
3. `cache_node.multi_dir_independent_status`
4. `cache_node.capacity_ratio_configuration`
5. `cache_node.free_space_threshold_10pct`
6. `cache_node.free_space_threshold_5pct`

The first four are portable Managed cache-node regression cases. The final two require a declared local `cache.disk-fixture` capability.

## Goals

- Start one cache member with two explicitly owned cache directories.
- Support plain comma-separated paths and `path:size` entries.
- Verify the member registers online and both disk-cache instances initialize.
- Read an allowlisted cache vars endpoint and validate each indexed `cache_full` value.
- Preserve and report the configured capacity values and their exact 1:2 ratio.
- Trigger real free-space thresholds on an isolated 500MB disk fixture.
- Verify `cache_full=1`, the high-usage log marker, and the configured 90% or 95% usage threshold.
- Guarantee bounded reverse cleanup of files, mount, and loop device.

## Non-goals

- Client IO placement or actual used-byte distribution in a 1:2 ratio.
- Client degradation behavior when remote cache becomes full.
- Stage-full behavior.
- Cache-member failure, restart, shrink/expand, network partition, or recovery.
- Using a production mount, host root filesystem, or arbitrary user path as a fill target.
- Remote privileged disk fixtures.

## Approaches

### Configuration-only validation

This is portable but cannot prove threshold behavior, so it is insufficient for the requested watermarks.

### Loop-device requirement for every case

This matches the reference mechanics but unnecessarily makes ordinary topology initialization depend on privileged host operations.

### Selected: portable initialization plus capability-gated disk fixtures

The first four cases use ordinary owned cache workspaces. The two threshold cases use a separate privileged fixture only when the environment explicitly declares `cache.disk-fixture`. This keeps the ordinary suite portable while retaining real threshold evidence.

## Architecture

### Cache resource specification

Extend cache-member resource configuration with a typed disk layout:

- directory role/index;
- optional capacity bytes;
- free-space ratio for threshold cases;
- fixture request for an isolated 500MB filesystem.

Paths remain driver-generated beneath the exclusive cache session workspace. Case definitions select a named layout; they never supply an arbitrary absolute path.

### Observation interface

Extend the cache controller with bounded, allowlisted observations:

- `CacheVar(role, name)` for indexed `dingofs_disk_cache_<n>_cache_full` values;
- `CacheLogContains(role, pattern)` for fixed high-usage and threshold markers;
- resource evidence containing normalized cache directory paths and configured capacities.

Variable names and log patterns are selected by handlers from constants, not passed through as arbitrary commands or regexes.

### Controlled disk fixture

The fixture lifecycle is:

1. create an exclusive 500MB backing file beneath the managed work root;
2. attach a newly allocated loop device;
3. create a filesystem and mount it at an exclusive fixture directory;
4. calculate the exact fill amount from `statfs` so free space falls below the requested ratio while retaining at least 10MB;
5. start the cache member with the fixture directory and requested ratio;
6. observe vars and bounded logs;
7. stop the cache member;
8. delete filler data, unmount, detach the exact recorded loop device, and remove the owned fixture files.

Every destructive cleanup target is stored as identity-bearing session evidence. Cleanup refuses unresolved, non-owned, root, home, workspace-root, or broad paths. Remote fixtures are rejected.

### Case oracles

`multi_cache_dirs_initialization`:

- member count and online count are one;
- exactly two normalized cache directories are recorded;
- index 0 and index 1 `cache_full` are both `0`.

`multi_dir_size_ratio_initialization`:

- both disk caches initialize with `cache_full=0`;
- capacities are exactly 10240 and 20480 configured units.

`multi_dir_independent_status`:

- both indexed vars are present independently;
- querying one index cannot satisfy the other index's check;
- the member remains online.

`capacity_ratio_configuration`:

- normalized configured capacities reduce exactly to 1:2;
- no assertion is made about runtime used-byte distribution.

`free_space_threshold_10pct`:

- fixture free ratio is below 0.10 before startup;
- index 0 `cache_full=1`;
- log contains the fixed high-usage stop marker and `90.00` threshold marker.

`free_space_threshold_5pct`:

- fixture free ratio is below 0.05 before startup;
- index 0 `cache_full=1`;
- log contains the fixed high-usage stop marker and `95.00` threshold marker.

All observations are bounded by the existing cache control timeout. A stale or missing first valid observation cannot be converted to PASS by changing the expected value; polling is used only for process/metric publication within the declared control timeout.

## Definitions and topology

- Add six YAML definitions under `internal/cases/definitions/cache_node/`.
- Add one explicit Managed group per case.
- Portable groups require `cache.member.observe` and `cache.member.control`.
- Threshold groups additionally require `cache.disk-fixture` and a local cache member.
- Threshold groups are lifecycle-exclusive because they own a mount and loop device; portable groups use cache lifecycle exclusivity already required by cache-node sessions.

## Testing

- Driver tests cover two-directory rendering, `path:size`, ordering, unsafe paths, duplicate paths, and capacity bounds.
- Controller tests cover var allowlisting, index separation, log-marker allowlisting, timeouts, and complete evidence.
- Disk fixture tests use injectable command/statfs boundaries for lifecycle and cleanup ordering; a real loop-device test is capability-gated and is not required for ordinary unit tests.
- Handler tests include success fixtures plus wrong index, wrong ratio, missing log marker, and incorrect threshold failures.
- Config tests assert exactly six group/ID pairs and threshold capability requirements.
- Generated catalog and suite coverage remain deterministic.

## Acceptance

- All six cases are registered with explicit parameter schemas and runner policies.
- Portable cases run without disk-fixture capability.
- Threshold cases skip as unsupported when the capability is absent and never silently downgrade to configuration-only checks.
- Full repository tests pass.
- Offline configuration validation passes, while documentation clearly states that no live-cluster PASS is claimed without archived reports.
