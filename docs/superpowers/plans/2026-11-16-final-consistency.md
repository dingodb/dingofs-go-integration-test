# Cross-client final consistency implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development for the shared observation task and review; continue implementation without additional approval.

**Goal:** 全部跨客户端统一 10 秒最终一致性，包括原严格 CTO 专项。

**Architecture:** Production configuration uses `final-consistency` and exactly `10s`. Each publication phase checks the final state at the boundary; intermediate content and metadata mismatches are evidence only. Direct cross-client checks receive an explicit publication barrier. Existing case IDs remain compatible, but names and reports describe final consistency.

**Tech Stack:** Go, YAML, SSH attached test runner.

**Spec:** User confirmation in this session: “全部跨客户端统一 10 秒”.

## Global Constraints

- No strict first-open claims for cross-client tests.
- Permission, transport and writer failures still fail immediately.
- Single-client and crash durability requirements remain unchanged.
- Boundary RPC completion can occur after 10 seconds; report actual observation times, never claim exact first convergence.
- Do not edit historical evidence or the sibling DingoFS source tree.

## Review Focus

- Early match followed by regression must not pass early.
- Unknown intermediate bytes must not fail before the boundary.
- Final mismatch must fail; transport failures must not be retried as consistency.
- Multiple readers and bidirectional writers need the same publication boundary.
- Legacy CTO labels and configurable longer windows must not misrepresent results.

### Task 1: Shared observation loops

- [x] Update shared visibility helpers and their callers to use boundary observations for `final-consistency`.
- [x] Add scaled-duration unit tests for intermediate corruption, regression, final mismatch, cancellation and operation errors.
- [x] Preserve real timing in observations and avoid a duration assertion rejecting normal boundary RPC latency.

### Task 2: Direct observations and contract migration

- [x] Audit direct metadata, xattr, held-FD, multi-reader and former strict CTO assertions; wait for publication before final checks.
- [x] Set production configuration and execution requirements to final-consistency / 10s.
- [x] Update case names, descriptions, suite documentation and generated references.
- [x] Run Go checks and a fresh 16-tikv truncate/rewrite/append attached test.

### Task 3: Review and evidence

- [x] Review the migration for unhandled direct assertions and timing mistakes.
- [x] Record completed verification and any unexecuted managed scenarios.

## Execution ledger

- Workspace is not a Git checkout; no worktree or commit is possible. Preserve existing changes and historical reports.
- User already explicitly authorized implementation; no further approval gate is needed.

- Shared and whole-migration reviews complete; missing initial barriers, concurrent-listing assertions and timestamp fields corrected and re-reviewed.
- Production runner rebuilt at `bin/dingofs-test-runner`; generated references checked.
- Config, runner, report, CLI and applicability package tests pass. Focused final-consistency cases pass. Four former CTO mutation scenarios pass real helper integration (130.977s). All packages compile.
- Earlier full cases regression found only the old registry-contract expectation; updated it and its focused test passes. The entire cases package was not repeated after that assertion-only fix; additional behavior fixes were tested with focused final/readdir/unlink/single-dir cases.
- Live node16/node17 formal case repeated twice: FAIL, final rewrite observation still all zeros at 10s. Evidence and limits: `docs/cross-client-final-consistency-20261116.md`.
- No DingoFS source modification or managed-cluster execution. Migration complete; filesystem inconsistency remains an open product defect.
