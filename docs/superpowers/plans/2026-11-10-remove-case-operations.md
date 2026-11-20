# Remove YAML Operations Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Remove the unused descriptive `operations` list from current case YAML and runtime definitions.

**Architecture:** Delete the definition schema field and all current YAML entries. Strict parsing rejects the retired field. Execution requirements remain in Go; historical report snapshots can still display their saved operation lists.

**Tech Stack:** Go, yaml.v3, embedded YAML definitions.

**Spec:** User-approved removal in this conversation.

## Tasks

- [x] Add a parser regression test and observe failure before implementation.
- [x] Remove schema, validation, CLI and new-report use; migrate all definitions, fixtures and current docs.
- [x] Preserve historical report reading and test it with an old operation list.
- [x] Verify all definitions, generated catalog, affected packages and full Go suite.

Validation: `go test ./... -count=1` passed; `cases validate` accepted 55 definitions; generated catalog `--check` and affected-package `go vet` passed. Full log: `/tmp/go-auto-remove-operations-tests.log`. No live cluster commands were run.
