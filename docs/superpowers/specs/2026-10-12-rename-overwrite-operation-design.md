# Owned rename overwrite operation design

## Intent

The existing `Rename` operation intentionally refuses an existing destination. The new `meta.rename_overwrite_atomicity` scenario needs an explicit operation that atomically replaces an already owned regular file. The current 40 cluster attempt ended with `rename destination exists: target`; this is a framework limitation, not a DingoFS atomicity result.

## Interface and safety

Add a distinct `RenameReplace(oldName, newName)` protocol operation. Keep `Rename` unchanged. The POSIX root accepts replacement only when both names refer to regular files owned by the same test instance and both identities still match their recorded file identities. Reject directories, symlinks, unowned paths, changed identities, identical names, and unsafe paths. Use a single kernel rename syscall to perform replacement; never unlink the destination first. After the syscall, verify the destination is the former source inode before updating ownership. If the result cannot be proven, mark the root unsafe and retain its namespace.

The helper dispatches `rename_replace`; the supervisor exposes `RenameReplace`; the case context receives a dedicated writer interface. Bump the helper protocol version so an older helper cannot silently interpret the new operation. The scenario calls only the explicit replacement operation. Existing rename scenarios continue using `Rename`.

## Evidence and failure handling

The scenario observes each concurrent read as a full version, ENOENT, invalid version, or operation error and records the read observations. A valid run requires at least one read during the writer's replacement loop and a final full version read. A helper or ownership failure is an execution error; a complete but invalid observation is a failed check. On a failure that leaves ownership uncertain, retain the namespace and avoid automatic deletion.

## Verification

Add POSIX tests for successful owned replacement and rejection of unowned or changed targets, directories, and unsafe names. Add a helper protocol test proving replacement works through the supervisor and old protocol versions fail. Re-run the scenario unit test, full Go suite, YAML validation, then the selected 40 group. Inspect cleanup and any retained namespace from the failed exploratory run separately before removing it.
