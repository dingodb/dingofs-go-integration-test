# Joint Client Cache Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans; implement inline with tests and a final independent review.

**Goal:** Support a managed client group bound to its own isolated cache, without Case-level resource scheduling.
**Architecture:** One case per joint Group; isolated cache scope group; Group claims remain exclusive. Prepare filesystem, cache, then clients. Close clients before cache; quarantine uncertain cleanup. Resolve profile cache_group_ref against the Group's isolated resource and inject the real name into a cloned profile map.
**Tech Stack:** Go, existing YAML registry, cachegroup.Controller and environment.Session.
**Spec:** User-approved simplified design in this conversation.

## Global Constraints
- Existing attached/borrowed and client-free scope: case behavior must remain compatible.
- No real-cluster deployment or cleanup.
- No new slot allocator or Case-level scheduling.
- Joint Groups require managed mode, one isolated cache resource and one case; serial execution.
- Demonstration case verifies file integrity across a cache member outage, not cache-hit attribution or writeback durability.

## Review Focus
- A dynamic profile reference must never resolve in a Group lacking that isolated resource.
- Cache preparation failure must not start clients and must clean partial cache resources.
- Client cleanup uncertainty must not remove cache resources still potentially in use.
- Cancellation must use an independent cleanup context.
- Online plan probes only, and reports a placeholder rather than creating a cache.

## Tasks
- [x] Configuration: tests for managed scope group, dynamic ref, exactly one case, invalid attached/mixed bindings; implement validation and retain pure-cache behavior.
- [x] Lifecycle: tests for binding, prepare order, teardown order/failures and exclusive scheduling; implement a focused joint-cache helper and integrate with group_run.go, plan and context propagation.
- [x] Fault case: add cache.member_outage_read with baseline payload, member kill/offline, read verification, restart and read verification; register YAML and add success/corruption fixtures.
- [x] Docs and verification: runnable configuration example, targeted tests, full regression, independent review, build.

Ruling: Proceed inline without another approval round; user explicitly confirmed this simplified design.

Ruling: When client cleanup is unverified, stop owned cache processes but retain data, member metadata and durable ownership for recovery. This avoids leaked helpers while preventing unsafe deletion/reuse. Independent review confirmed ownership markers remain protective. Added readiness, cleanup-failure, cross-Group profile-reference and no-allocation plan tests following review.

Validation completed 2026-11-11: go test -buildvcs=false ./... passed (cases 256.329s, executor 130.416s). Targeted joint lifecycle/config/case/helper tests and retention tests passed under -race. go vet passed for config, runner, cachegroup, cases. Binary rebuilt; paired example validated through CLI. First full regression identified missing parameter schema and outdated generic contract expectations; fixed and second full regression passed. No live cluster accessed.
