# Strict CTO Mutations Implementation Plan

> Execute inline with superpowers:executing-plans; TDD and final independent review.

**Goal:** Four warmed strict CTO mutations with close-only and fsync+close publication.
**Architecture:** Bounded owned-file mutation through helper; digest-first strict observer; four embedded scenarios in existing four-mode suite.
**Tech Stack:** Go, embedded YAML, POSIX, existing executor/runner.
**Spec:** ../specs/2026-11-06-strict-cto-mutations-design.md

## Global Constraints

Keep default caches, 10s window, 200ms stability and existing case meanings. No shared deployment replacement. Git unavailable: snapshot existing source in /tmp and archive patch/hashes instead of Git metadata.

## Review Focus

Lost mutation reply must be Unknown/no retry; close failure must propagate; old content and fresh metadata must fail on first read; EOF must reject extra bytes; cross-chunk expected digest must include untouched bytes.

- [x] Write real helper mutation tests RED; implement owned, bounded mutation with explicit fsync/close and protocol17/r15; GREEN.
- [x] Write four-scenario first-read negative tests RED; implement independently generated expected states and digest-first strict observer; GREEN.
- [x] Extend suite and catalog/policy/runner binding; four modes × six scenarios; config tests.
- [x] Full Go tests and relevant race, portable build, independent review, patch/hash evidence.
- [x] Independent live run if cluster reachable; preserve any FAIL/ERROR/INCONCLUSIVE and cleanup audit; archive report.

Ruling: User confirmed concrete scope and persistent direct execution; implement inline without repeated approvals. Existing local HTTP sandbox failures are established baseline and will be independently checked on remote when possible.

Final: 24 live PASS (16 new/8 existing), 4 Closed, no execution/cleanup error; 48 new generation first observations verified. Local full Go only two established sandbox HTTP EPERM failures; remote complete POSIX PASS. Cases race PASS; executor+POSIX race rerun PASS with integration total budget180s, scenario10s unchanged. Independent review P1/P2 fixed and rereview0 blockers. Patch reconstruction and original17 product hashes verified.
