# Inode, Metadata, Xattr, Subdir, and IO — 20 Case Coverage Audit

The dedicated `inode-metadata-io-20` Managed suite selects exactly twenty cases in five topology- and domain-based groups. It covers four held-FD cases, eight inode/directory metadata cases, four xattr/inode cases, two nested-subdirectory cases, and two deterministic IO matrices. Cases in each group execute sequentially in one managed-client lifecycle.

## Local implementation evidence

- Held descriptors are inode-pinned, session-scoped, positionally readable/writable, bounded to protocol chunks, and closed during helper cleanup.
- Chmod accepts permission bits only and verifies the unchanged owned inode through a no-follow descriptor.
- Directory cases compare exact entry sets and per-entry identities; three-client cases use two explicit reader roles.
- Xattr cases compare exact `user.*` values before and after namespace or data mutations.
- Nested subdirectory preparation validates every component and rejects symlinks and escaping paths.
- IO generation is deterministic by seed, bounded to 64 MiB, supports sequential, reverse, random-order, and overlapping writes, and compares exact length plus SHA-256.
- Driver, executor, case-contract, parameter-schema, stable-ID, runner-policy, configuration-selection, and generated-document checks provide offline evidence.

## Cluster status

No cluster PASS is claimed by this audit. A cluster result requires execution with `configs/environments/40-dingostore.yaml` and archived raw reports. Configuration validation proves structure and compatibility only; it does not probe or certify a live environment.
