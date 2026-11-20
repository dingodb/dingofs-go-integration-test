# Cluster 40 Current-Version Rerun Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Execute the 23 cluster-40 cases that currently have only old-version evidence, then analyze every FAIL and INCONCLUSIVE result.

**Architecture:** Use the existing managed cluster-40 environment lock and execute serial batches through existing Suite/Group definitions. Preserve each run report and resource evidence, then regenerate the offline 125-case ledger and extract non-PASS diagnostics without changing case implementations.

**Tech Stack:** `dingofs-test-runner`, YAML managed suites, JSON reports, `jq`, cluster-40 environment lock.

**Spec:** User request in this conversation; baseline inventory is the freshly regenerated 125-case ledger from 2026-11-18.

## Global Constraints

- Use `configs/environments/40-dingostore.yaml` and the existing `cluster40` shared lock.
- Run serially (`group_jobs: 1`) and stop to audit resources if a run quarantines the environment.
- Do not include the seven quota/warmup/trash cases blocked by environment capability.
- Preserve report, event, resource, client, and cache-session evidence.
- Treat a process exit code of zero as insufficient; verify per-case status and cleanup state.

## Review Focus

- Current definition SHA mismatch: regenerated ledger must recognize new evidence.
- Historical non-PASS dominance: report both fresh-run status and conservative global-ledger status.
- Duplicate cases across profiles: count unique case IDs separately from Group executions.
- Fault-case cleanup: verify all owned clients/cache members stop and the environment lock returns to `ready`.
- CI-only outage case: label `cache.member_outage_overwrite_visibility` separately from formal managed-Suite coverage.

---

### Task 1: Preflight and freeze the 23-case inventory

**Files:**
- Read: `configs/environments/40-dingostore.yaml`
- Read: `configs/suites/managed/cache-member-lifecycle.yaml`
- Read: `configs/suites/managed/cache-consistency.yaml`
- Read: `configs/suites/managed/crash-boundaries.yaml`
- Read: `configs/ci/client-cache-integration.yaml`

- [ ] Run a fresh offline ledger and assert exactly 23 `OLD_VERSION_ONLY` cases and 7 `NEVER_EXECUTED` cases.
- [ ] Plan every selected Group against cluster 40 and require all selected cases to be `READY`.
- [ ] Confirm the environment lock is `ready` before the first run.

### Task 2: Execute cache-member lifecycle cases

**Files:**
- Evidence: runner-generated output directory for `cache-member-lifecycle.yaml/member-lifecycle`

- [ ] Run `member-lifecycle` serially and collect the five target member operations plus any required setup/restart cases in the Group.
- [ ] Verify each target case status, cache-session closure, and environment-lock state.

### Task 3: Execute consistency and writeback cases

**Files:**
- Evidence: runner-generated output directories for selected Groups in `cache-consistency.yaml`

- [ ] Run the minimal existing Suites/Groups covering generation, overwrite, remote invalidation, serial matrix, size transitions, two-writer, rename, recreate, stale-stage, restart, persistence, and remote metadata cases.
- [ ] Record unique target cases separately from repeated profile executions.
- [ ] After each run, verify report completeness and cleanup before continuing.

### Task 4: Execute crash-recovery cases

**Files:**
- Evidence: runner-generated output directories for `crash-boundaries.yaml`

- [ ] Run `fdatasync-open-no-cache` and `crash-recovery-all` serially.
- [ ] Verify both current-version case IDs are represented and all fault-owned resources are closed.

### Task 5: Execute the CI-only cache-outage overwrite case

**Files:**
- Evidence: runner-generated output directory for `configs/ci/client-cache-integration.yaml/member-outage-overwrite`

- [ ] Plan the single Group with the normal cluster-40 environment and require `READY`.
- [ ] Run the Group serially with its isolated `lifecycle-tests` cache session.
- [ ] Verify client/cache cleanup and label the result as CI-entry evidence, not formal managed-Suite coverage.

### Task 6: Analyze results and regenerate statistics

**Files:**
- Read: all reports produced by Tasks 2–5
- Create: a run-local analysis summary beside the evidence outputs if the runner does not already provide one

- [ ] Aggregate fresh results by unique case ID: PASS, FAIL, INCONCLUSIVE, and missing.
- [ ] For each FAIL/INCONCLUSIVE, extract failed check, observed/expected values, phase timing, client events, cache-session state, and cleanup errors.
- [ ] Regenerate the 125-case offline ledger and compare `OLD_VERSION_ONLY`, `NEVER_EXECUTED`, and status counts with the preflight baseline.
- [ ] Verify the cluster40 lock is `ready`, no session is quarantined, and no selected target lacks a report before reporting completion.
