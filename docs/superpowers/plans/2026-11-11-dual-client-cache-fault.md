# Dual Client Cache Fault Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans for inline implementation and final independent review.

**Goal:** Add strict cross-client overwrite visibility during owned cache member outage and recovery, then validate twice on cluster 40.
**Architecture:** Reuse joint Group lifecycle and fixed resources. One managed writer-reader Group, one isolated cache member, non-writeback, close-to-open only. Writer publishes v1 then v2 after member offline; reader opens exactly once in each of baseline/outage/recovered phases. No retry of stale content and no cache-path attribution claim.
**Tech Stack:** Go, YAML case registry, current joint-cache runner.
**Spec:** User-approved next step in conversation.

## Constraints
- Do not add scheduling features or modify shared cache deployments.
- Live acceptance uses cluster40 lock, dedicated ports/directories, existing test filesystem.
- First read after writer close must match expected version; late recovery cannot repair a failure.

## Review Focus
- Stale v1 during outage or after restart must fail on the first observation.
- Invalid contract, writeback or wrong client roles cannot silently pass.
- Partial fault failure remains subject to existing owned resource cleanup.
- Both clients must use the created cache group.
- Real acceptance retains failed evidence and checks cleanup before reuse.

## Tasks
- [x] Add failing success/stale-read/contract tests; implement handler, YAML, registration and parameter/policy declarations.
- [x] Add dual-client helper integration and config tests; provide paired example and docs.
- [x] Run local regression, race tests and independent review; build artifact.
- [x] Execute cluster40 plan and two runs; archive binding, fault, checks, resource and lock evidence.

## Verification outcome

Cluster40 plan and two consecutive runs passed; both clients bound to the owned cache group, all 13 checks passed, cleanup and environment lock ready verified. See ../../40-dual-joint-cache-20261111-validation.md. Feature regression/race and review completed. Full workspace regression was attempted but concurrent joint_remote additions caused runner policy tests to fail; see archived logs. No unrelated changes were altered.
