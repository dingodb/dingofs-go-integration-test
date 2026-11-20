# Next 20 Inode, Metadata, Xattr, Subdir, and IO Cases

## Intent

Add the next high-priority normal-operation batch derived from the reference integration repository. The batch closes correctness gaps around open file descriptions, inode identity, timestamps, directory enumeration, xattr/inode coupling, nested subdirectory mounts, and bounded IO-pattern integrity. Fault injection, hot upgrade, destructive control-plane mutation, and performance pass/fail thresholds are out of scope.

## Approved Cases

1. `data.write_during_read_consistency`
2. `data.rename_open_fd_persistence`
3. `data.truncate_open_fd_visibility`
4. `data.hardlink_open_fd_lifecycle`
5. `metadata.ctime_cross_client`
6. `metadata.mtime_cross_client`
7. `metadata.directory_attr_roundtrip`
8. `metadata.rename_overwrite_identity`
9. `metadata.unlink_recreate_identity`
10. `metadata.readdir_stat_manifest_consistency`
11. `metadata.three_client_convergence`
12. `metadata.permission_change_visibility`
13. `xattr.rename_preservation`
14. `xattr.cross_directory_move_preservation`
15. `xattr.truncate_preservation`
16. `xattr.hardlink_inode_sharing`
17. `mount_subdir.nested_mapping`
18. `mount_subdir.rename_boundary_visibility`
19. `io.block_size_integrity_matrix`
20. `io.random_sequential_pattern_matrix`

## Approaches Considered

- Semantic correctness first: extend the owned POSIX helper with typed FD, chmod, and timestamp operations and implement exact oracles. Selected because it covers the largest correctness gap without requiring fault infrastructure.
- Workload-first FIO wrappers: faster breadth for block sizes and patterns, but weaker inode/open-FD observability and external-tool parsing risk.
- Lifecycle/control-plane expansion: valuable later, but depends on deployment, multiple identities, and cluster mutation, so it is deferred.

## Architecture

### Typed helper protocol

Extend the existing sequenced helper protocol; do not expose arbitrary shell execution.

New or extended typed operations:

- hold a read/write file description, positional read/write through it, `fstat`, and explicit close;
- rename/unlink while a held FD remains open;
- `chmod` on owned files/directories;
- directory `stat`/`lstat` and stable directory manifest generation;
- bounded deterministic sequential/random positional IO.

All path operations remain beneath the owned instance root using pinned parents and identity checks. Held descriptors are single-session resources and must be closed during helper cleanup. Protocol responses retain the existing frame limit.

### Timestamp rules

Timestamp tests use ordering and identity relationships rather than assuming a particular filesystem clock resolution:

- ctime must not regress and must advance after a mutation once the filesystem reports distinguishable timestamps;
- mtime must advance for data changes but remain stable for rename-only operations where POSIX does not require file mtime changes;
- both clients must observe identical stable values for the same inode after close-to-open publication.

Tests record nanoseconds but permit a bounded wait only to cross the detected timestamp resolution before the mutation. A stale first observation is still a failure.

### Held-FD semantics

Open-FD cases verify both namespace identity and file-description behavior:

- an FD opened before rename continues to identify and read the same inode;
- unlink removes the directory entry but the held FD remains readable until close;
- truncate is visible through existing file descriptions and produces the correct EOF/zero-fill behavior;
- hardlink counts and inode identity are checked before and after unlink/rename transitions.

`write_during_read_consistency` uses fixed-size version records and positional reads. The held descriptor result after a remote overwrite is retained as non-gating diagnostic evidence. The required assertion closes that descriptor, reopens the path, and requires the complete published version, matching the product's close/fsync plus close-to-open boundary.

### Metadata and permissions

Metadata identity cases compare inode, link count, size, mode, mtime, and ctime. Readdir/stat/manifest requires exact set equality and rejects missing, duplicate, type-mismatched, or identity-mismatched entries.

Permission visibility changes mode bits only. It does not require multiple Unix users, chown, sticky-bit enforcement, or privilege escalation. Access checks use owner-readable/owner-writable transitions that the managed client process can safely exercise. UID/GID mapping receives a separate future batch.

### Xattr coupling

The four xattr cases reuse `user.*`-only typed operations. They prove attributes follow the inode across rename/move/truncate/hardlink and do not attach to a pathname independently. Every transition verifies both value and inode identity.

### Subdirectory mounts

The existing local Managed subdirectory resource is extended to accept nested safe relative paths. Cases use a full-mount writer and a nested subdir reader. Rename-boundary coverage includes moves into and out of the mounted subtree; the subdir view must add or remove entries immediately while the full view retains correct identities. Remote subdirectory provisioning remains out of scope until a typed remote preparation operation exists.

### IO matrices

The IO cases are integrity tests, not benchmarks.

- Block sizes: 4 KiB, 128 KiB, 4 MiB, 16 MiB, and 64 MiB.
- Total data is bounded to prevent multi-GiB local tests; large-block cases use a small number of blocks.
- Pattern combinations: sequential-write/sequential-read, sequential-write/random-read, random-write/sequential-read, random-write/random-read.
- Deterministic seed-derived offsets and payloads produce an expected final SHA-256 manifest.
- Throughput and latency are diagnostic only and never determine PASS.

## Client Topology

- Cases 1–10, 12–18: writer/reader independent mounts on the same filesystem.
- Case 11: writer plus two independent readers.
- Cases 19–20: single client for deterministic integrity, with a later cross-client workload batch if needed.
- Subdirectory cases require `client.subdir-mount`; no mutable control capability is needed.

## Failure Oracles

- First close-to-open observation must match; retrying a stale value into PASS is forbidden.
- Inode identity must be nonzero and exact where identity is part of the contract.
- Every held-FD transition checks both the FD and namespace view.
- Timestamp comparisons reject regression and cross-client disagreement.
- Readdir/stat/manifest compares exact cardinality and canonical digest.
- IO compares exact length and SHA-256; a single incorrect byte fails.
- Cleanup failure, leaked held FD, or unsafe path identity change is ERROR and quarantines the session where applicable.

## Configuration and Reporting

Create a dedicated `inode-metadata-io-20` Managed suite with one case per group. Reuse no-cache profiles for semantic cases and explicitly selected cache profiles only where cache invalidation is the subject. Add exact twenty-selection coverage, generated catalog/coverage updates, and a local/cluster audit document.

## Non-goals

- Fault injection, SIGKILL, network partition, hot upgrade, MDS membership, and cache-node lifecycle.
- UID/GID remapping, chown/chgrp, sticky-bit matrices, ACLs, or privileged identities.
- Performance thresholds or 100 GiB stress workloads.
- Remote Managed subdirectory provisioning.
- Weakening the configured-attached requirement for a real DingoFS mount.

## Acceptance

1. Driver and helper RED/GREEN tests cover held-FD cleanup, path swaps, protocol bounds, and deterministic IO.
2. Every handler has a successful contract fixture and at least one corrupt/stale oracle test.
3. All twenty IDs are selected exactly once by the dedicated suite.
4. Documentation generators and offline configuration validation pass.
5. Full `go test ./... -count=1` is reported honestly; unrelated existing failures remain disclosed rather than bypassed.
6. Real-cluster status remains “not run” until raw reports are archived.
