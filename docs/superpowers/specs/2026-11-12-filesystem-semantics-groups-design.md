# Filesystem features Group consolidation

## Intent

Rename the broadly scoped configuration to `configs/suites/managed/filesystem-features.yaml` and simplify it by making each Group represent a distinct client topology or filesystem-control boundary instead of a single Case. Reduce repeated managed-client lifecycles without reducing Case coverage.

## Goals

- Consolidate 22 one-Case Groups into 9 purpose-based Groups.
- Remove the redundant `semantics-` prefix from Group names.
- Rename Suite `filesystem-semantics-20` to the clear, stable `filesystem-features-all` name.
- Preserve all 22 Cases, their order within each functional area, profiles, bindings, consistency contracts, authorization requirements, run timeout, output path, and concurrency settings.
- Update current code, tests, generated coverage, and current documentation references; retain dated reports and historical snapshots unchanged.

## Non-goals

- Do not change Case implementations or assertions.
- Do not enable additional Group concurrency in this change.
- Do not combine ordinary semantics tests with filesystem-control tests.
- Do not provide runtime aliases for the old Group or Suite names.

## Selected design

| New Group | Cases | Boundary |
| --- | --- | --- |
| `cross-client-core` | manifest, hardlink, symlink | two clients; close-to-open |
| `xattr-local` | lifecycle, namespace mutation, unlink/recreate, large value | one client |
| `xattr-cross-client` | cross-client visibility | two clients; close-to-open |
| `subdir-scope` | bidirectional visibility, remount persistence | reader mounted at `scope` |
| `subdir-nested` | nested mapping, rename boundary | reader mounted at `nested/scope` |
| `quota-control` | five quota Cases | filesystem-control authorization; one client |
| `dirstat-control` | three dirstat Cases | filesystem-control authorization; one client |
| `warmup-control` | warmup matrix | isolated high-side-effect control operation |
| `trash-control` | delete/restore integrity | isolated high-side-effect control operation |

Cases in a Group run sequentially in one managed-client lifecycle. The management Groups remain separate from ordinary Groups. Warmup and trash remain individually selectable because of their distinct side effects and diagnostic value.

## Approaches considered

- **Selected: rename the file/Suite to `filesystem-features`, remove `semantics-`, and use responsibility names.** “Features” covers both filesystem behavior and management capabilities; short CLI names retain meaningful topology and `control` boundaries.
- Keep `semantics-` while consolidating. Lower naming migration, but preserves a redundant prefix and does not meet the simplification goal.
- Rename everything to `filesystem-*`. Explicit in isolation, but repeats the config file context and produces the longest CLI names.

## Compatibility and verification

The rename is intentionally explicit: automation using `--group semantics-*` or `--suite filesystem-semantics-20` must migrate. Add a migration table to current documentation. Verify exact Case inventory and order, client topology, contracts, control authorization, generated coverage, all active Suite validation, and the full test suite.
