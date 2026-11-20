# Rename YAML expected to checks Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Rename step-level YAML `expected` to `checks` without changing runtime assertions or historical report format.

**Architecture:** `StepDefinition.Checks` is the sole definition schema field. `RequiredChecks()` still supplies `check.Spec.Required`; report snapshots continue using their existing JSON `checks` field. Strict YAML parsing rejects `expected`.

**Tech Stack:** Go, yaml.v3, embedded YAML definitions.

**Spec:** User-approved field rename in this conversation.

## Tasks

- [x] Add a regression test that accepts `checks`, preserves required check IDs, and rejects old `expected` with a clear error; observe it fail before implementation.
- [x] Rename the Go definition field and all runtime readers; migrate current case YAML, fixtures, and documentation. Keep historical plans and evidence untouched.
- [x] Verify package tests, complete Go suite, CLI definition validation, generated catalog check, and historical report read tests.

Validation: `go test ./... -count=1` ran. Cases, CLI, report, executor and other relevant packages passed; the overall command exited 1 because existing config baselines expect fewer selected cases and runner's concurrency policy lacks registrations for `data.unlink_open_fd` and `meta.readdir_pagination_large_dir`. Focused runner metadata/snapshot/report tests passed. `cases validate` accepted 55 definitions, generated catalog `--check` passed, and affected-package `go vet` passed. Full test log: `/tmp/go-auto-rename-checks-tests.log`.

## Review Focus

- Old `expected` in new YAML must fail even when `checks` is also present.
- Empty or duplicate `checks` must fail as before.
- YAML and Go check IDs must still match for every registered case.
- New reports must keep their `checks` JSON field; historical reports must remain readable.
