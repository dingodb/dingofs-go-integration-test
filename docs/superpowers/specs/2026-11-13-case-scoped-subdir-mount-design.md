# Case-scoped Managed Subdirectory Mount Design

## Intent

Managed subdirectory Cases must test a real full-mount/subdirectory-mount
relationship without sharing paths with another Case. The framework owns the
mount topology; Cases only express paths relative to their assigned views.

## Goals

- Give every Case a unique full-view root identified by run ID and instance ID.
- Mount the reader at the configured subtree inside that Case root.
- Preserve forward/reverse visibility, nested mapping, remount persistence and
  rename across the real subtree boundary.
- Preserve mount identity validation, resource journaling, quarantine and
  cleanup guarantees.
- Leave groups without `subdir_source_role` unchanged.

## Non-goals

- No DingoFS source changes.
- No support for attached-mode dynamic remounting.
- No compatibility path for the previous double-prefixed helper namespace.
- No parallel execution of Cases that mutate the same subdirectory client.

## Approaches

1. Put the helper namespace below the existing static subdirectory mount. This
   cannot represent paths outside the subtree and is rejected.
2. Add virtual path rewriting inside the helper. This would test the rewriter
   as much as DingoFS and complicate safe cleanup, so it is rejected.
3. Selected: create and mount a real Case-specific subtree. This is slower but
   preserves the exact filesystem semantics under test.

## Lifecycle

For a Group containing a client whose `subdir_source_role` is `writer`:

1. Group preparation starts only the source/full-view client. The dependent
   subdirectory client is recorded as deferred.
2. Before a Case starts, the runner creates an owned Case root under the writer
   mount using the existing run and instance identifiers, then creates the
   configured subtree such as `scope` or `nested/scope` inside it.
3. The runner starts the deferred reader with `fuse_subdir` pointing to that
   exact subtree. Its configured mountpoint and dynamic port allocation remain
   managed by the existing driver.
4. The writer helper opens the Case root; the reader helper opens its FUSE root.
   They use a shared ownership token stored inside the subtree, separate from
   test payload paths. Case operations remain relative to their respective
   views, so writer `scope/file` and reader `file` address the same inode.
5. A Case-requested reader remount restarts the same resource with the same
   Case subtree and validates a new mount identity before rejoining.
6. Case cleanup stops the helper, unmounts and stops the deferred reader, then
   removes the writer-owned Case root. The Group source client remains alive for
   the next Case.

## Scheduling and Failure Handling

Groups with a deferred subdirectory client run Cases serially regardless of the
global job count. Failure to confirm helper shutdown, reader unmount, process
exit, or Case-root deletion quarantines the environment. Journals record the
Case instance, effective `fuse_subdir`, PID, mount ID and every cleanup state.
Recovery is never inferred merely from process exit.

If reader startup fails, cleanup still removes any started reader resource and
the owned Case root. The framework never reuses a Case root after an unknown
cleanup result.

## Configuration

The existing user-facing fields remain unchanged:

```yaml
reader:
  profile: cache-mode-no-cache-stage-off
  subdir_source_role: writer
  subdir: nested/scope
```

`subdir` remains a safe relative path. A deferred client must reference a
non-deferred source on the same endpoint. Multiple dependent clients are
allowed only when they use the same source and subtree; ambiguous topologies
are rejected during configuration loading.

## Verification

- Configuration tests reject ambiguous and unsafe deferred topologies.
- Driver/session tests prove the reader is absent during Group preparation,
  receives the Case-specific `fuse_subdir`, and is fully removed after a Case.
- Executor integration tests prove forward/reverse I/O and boundary rename
  through two real local views.
- Remount tests prove the reader receives a new mount ID but the same subtree.
- Existing non-subdirectory runner, executor and driver tests remain green.
- Cluster 40 `subdir-scope` and `subdir-nested` both pass, have no cleanup
  errors, and leave the environment lock ready.

