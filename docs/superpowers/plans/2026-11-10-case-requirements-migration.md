# Case Requirements Migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Keep executable case resource and consistency requirements in Go, and make YAML operations a validated descriptive index.

**Architecture:** Extend `ExecutionRequirements` with consistency contracts and logical cache members. Move matching, CLI and report snapshot readers to the registered contract. Replace YAML `requirements` with top-level `operations`, which is descriptive and uses canonical names. Reject legacy YAML requirement fields.

**Tech Stack:** Go, yaml.v3, embedded YAML definitions.

**Spec:** User-approved design in the preceding conversation.

## Tasks

- [x] Add and observe a failing test for registered consistency contracts and cache members.
- [x] Extend registration and validation; migrate all matching readers.
- [x] Migrate 55 YAML definitions and fixtures; validate descriptive operations.
- [x] Update CLI, report snapshots, current docs, and tests, while preserving historical report reads.
- [x] Run focused and full verification.

Validation: `go test ./... -count=1` passed; `cases validate` accepted 55 definitions; generated catalog `--check` and affected-package `go vet` passed. Full log: `/tmp/go-auto-requirements-migration-tests.log`. No live cluster commands were run.
