# Inline S3 Credentials Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make dynamic filesystem creation accept only inline YAML S3 credentials while preventing them from entering JSON evidence.

**Architecture:** `filesystem.S3` owns YAML input and safe JSON output. Validation and lifecycle execution consume the inline values; all repository configuration and documentation migrate to the new schema.

**Tech Stack:** Go, YAML v3, JSON, DingoFS runner

**Spec:** `docs/superpowers/specs/2026-11-13-inline-s3-credentials-design.md`

## Global Constraints

- No compatibility for `access_key_env` or `secret_key_env`.
- JSON output must never contain either plaintext credential.
- The cluster-40 YAML intentionally contains the user-provided credentials.

## Review Focus

- Old environment-reference keys must fail strict YAML validation.
- Empty inline credentials must fail before any command runs.
- Effective group JSON and run reports must redact both fields.
- The actual create command must receive the original unredacted values.
- Existing-mode configurations must remain unaffected.

---

### Task 1: Inline credential model and redaction

**Files:**
- Modify: `internal/filesystem/lifecycle.go`
- Test: `internal/config/filesystem_test.go`
- Test: `internal/filesystem/lifecycle_test.go`
- Test: `internal/runner/filesystem_test.go`

- [ ] Add failing tests for direct YAML fields, rejection of old keys, command propagation, and JSON redaction.
- [ ] Run targeted tests and confirm failure is caused by the missing schema.
- [ ] Replace environment-reference fields with inline credential fields and safe JSON marshaling.
- [ ] Run targeted tests and the complete Go test suite.

### Task 2: Migrate configuration and documentation

**Files:**
- Modify: `configs/ci/environment.template.yaml`
- Modify: `examples/ci-managed-filesystem.yaml`
- Modify: `configs/experiments/40-dynamic-filesystem-smoke.yaml`
- Modify: `docs/filesystem-lifecycle.md`

- [ ] Replace old keys and update usage text.
- [ ] Validate all active YAML configurations and scan generated JSON for the plaintext secret.
- [ ] Build and run the cluster-40 plan/run lifecycle validation.

