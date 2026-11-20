# P1 Scenario Expansion Implementation Plan

> **For agentic workers:** Implement task by task with a failing behavior test before code.

**Goal:** Extend the verified two-client suite with sparse seek writes, disjoint positioned writes, and paged readdir during namespace mutations.

**Architecture:** Reuse the existing bounded positioned I/O and paged-directory executor operations. Keep expected content independent from reader results. Add only the role and ownership support needed for truly cross-client disjoint writers; do not claim multiwriter coverage from a single writer.

**Tech Stack:** Go, existing helper protocol and case catalog, YAML suites.

**Spec:** Confirmed P1 order in the conversation; reference scenarios under `/mnt/disk3/sun-ai/auto/dingofs-integration-test`.

## Tasks

- [x] Add a sparse seek-write case: create an empty owned file, pwrite at 64 MiB, check full independent digest, zero-filled hole samples, payload, size and EOF on a separate reader. The corrupt-hole test fails as expected.
- [x] Add a true two-writer disjoint pwrite case after adding a bounded shared-instance positioned write operation. Both client helpers write alternating blocks; the final digest and every block use an independent expected buffer.
- [x] Add paged readdir under concurrent rename/unlink/create, with no duplicate names during scans and final exact manifest/stat/read convergence. Structural duplicate and stale-name checks are covered by unit tests.
- [x] Register YAML definitions, parameter schemas, suite groups, policies, catalogs and docs; run focused and full tests and real 40-cluster acceptance after preflight. The final suite RunID `aae02e4d3a43c90819277fb9e84227ec` passed all three cases.
