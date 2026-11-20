# 40 Shared Remote Cache Overwrite Implementation Plan

> **For agentic workers:** Implement inline in this workspace. The user approved the concrete next step in this conversation; this workspace has no Git repository or isolated worktree.

**Goal:** On cluster 40, verify cross-client overwrite invalidation when writer and reader both borrow the same remote cache group, including a measured remote-cache baseline for v1 and a measured path for v2.

**Architecture:** Add a distinct dual-client scenario ID that reuses the existing visibility flow. Record v1 cache-path evidence separately from the existing v2 `CachePath` field. Select it from a fifth group in the single 40-cluster YAML, with two independent Managed clients and distinct dummy ports.

**Tech Stack:** Go 1.24, YAML config, JSON reports, DingoFS Managed client helper.

**Spec:** [Current case design](../../../internal/cases/README.md) and the approved next-step description in the conversation; reference scenario `TC-CLIENT-DFS-SCENARIO-026-OVERWRITE` in the old integration-test project.

## Global Constraints

- Only the 40 cluster is in scope; preserve the existing four groups and borrowed `client-gn-auto` members.
- The new scenario first proves remote-cache path for reader v1, then requires v2 content within at most 10 seconds and records reader v2 path evidence.
- Keep the existing case ID and `cache_path` report meaning stable. Use a distinct field for v1 baseline evidence.
- Use 64 KiB deterministic payloads for this first semantic check; the old 4 MiB data-size coverage remains a separate gap.

## Review Focus

- A writer without a remote-only fill profile must be rejected for the new case.
- A reader in a different cache group must be rejected.
- A stale v2 read must be FAIL even when v1 baseline path passed.
- Missing, reset, or noisy v1 metrics must not produce PASS.
- Both baseline and v2 path evidence must survive JSON reporting.

## Task 1: Scenario and evidence

**Files:** `internal/cases/catalog.go`, `internal/cases/remote_cache_visibility.go`, `internal/cases/remote_cache_visibility_test.go`, `internal/report/model.go`, `internal/runner/dual.go`.

- [x] Write a scenario test for a measured v1 baseline and v2 path, including stale and missing-metric cases; run it and observe failure against the current catalog.
- [x] Add a distinct scenario ID, baseline evidence in `CaseContext` and report, and a shared measurement helper that records v1 and v2 checks without changing the old scenario's required checks.
- [x] Run case and runner/report tests; verify the old scenario still passes.

## Task 2: Config, routing, and 40 YAML

**Files:** `internal/config/load.go`, `internal/config/load_test.go`, `internal/runner/run.go`, `configs/local/40-dingostore.yaml`.

- [x] Add a failing config test for the new case: both Managed profiles must be remote-only fill and name the same borrowed cache group.
- [x] Implement validation and route the new ID through the dual-client runner; add a fifth group with both roles using `remote-cache-fill` and ports 11023/11024.
- [x] Run config and runner tests; verify YAML loads with five groups and the existing four stay unchanged.

## Task 3: Verification and documentation

**Files:** `internal/cases/README.md`, `README.md`, `docs/40-shared-remote-cache-overwrite-validation.md`, `docs/40-shared-remote-cache-overwrite-report.json`.

- [x] Document steps, checks, report fields, and the remaining 4 MiB gap.
- [x] Run full local tests, race tests, vet, and build.
- [x] Copy the binary and YAML to node 40; run `plan --group`, then `run --group`; inspect independent mounts, both cache evidence fields, case status, and cleanup.
- [x] Save the original report and a concise validation note; only then mark this plan complete.

**Review:** 独立只读审查未发现 Critical 或 Important 问题。审查指出新场景单测尚未单独覆盖 v1 计数器重置／背景流量和 v2 缺指标；这些路径由 `internal/cachepath/evaluate_test.go` 的共享判定测试及旧场景缺指标测试覆盖，作为后续场景层测试扩展候选。
