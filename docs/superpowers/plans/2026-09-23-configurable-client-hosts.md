# Configurable Client Hosts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Run attached writer and reader helpers on hosts selected in YAML while preserving existing local behavior.

**Architecture:** Add host metadata to client specs and a remote helper path to attached environments. Route probes, preparation, and cases through a shared local/SSH executor. Compare filesystem identity across hosts before writes; keep reports on the controller.

**Tech Stack:** Go, YAML v3, OpenSSH, existing framed helper protocol.

**Spec:** `docs/superpowers/specs/2026-09-23-configurable-client-hosts-design.md`

## Global Constraints

- No cluster address is embedded in Go code.
- Existing local attached and managed configurations keep working.
- Remote helpers run the same protocol build and require noninteractive SSH.
- Different filesystem sources block before writes.

## Review Focus

- Host values beginning with `-` or containing shell syntax must be rejected.
- A remote helper path must be absolute and shell safe.
- The same mount path on different hosts must be accepted; on one host it must be rejected.
- Remote SSH failure must leave a useful error and never report a passing case.
- Abnormal SSH termination must not claim remote helper cleanup was confirmed.

---

### Task 1: Configuration and identity

**Files:** `internal/config/load.go`, `internal/config/load_test.go`, `internal/environment/spec.go`, `internal/runner/plan.go`, `internal/runner/plan_test.go`.

**Interfaces:** `ClientSpec.Host`, `GroupSpec.RemoteHelper`, `validateAttachedPair(writer, reader Identity, sameHost bool)`.

- [x] Write tests for remote attached YAML, unsafe host/helper, same path on different hosts, and pair identity across hosts.
- [x] Run focused tests and confirm the feature tests fail.
- [x] Add fields, validation, and host-aware pair checks.
- [x] Run focused tests and confirm they pass.

### Task 2: SSH helper transport

**Files:** `internal/executor/supervisor_linux.go`, `internal/executor/remote_linux_test.go`.

**Interfaces:** `StartOn(ctx, localHelper, remoteHelper, host, spec)` starts a local helper when host is empty, or SSH when set.

- [x] Write an integration test using a fake SSH command that verifies destination and protocol operations, plus an SSH failure test.
- [x] Run the tests and confirm failure for missing remote transport.
- [x] Implement command selection, remote exit diagnostics, and conservative residual reporting.
- [x] Run focused tests and confirm they pass.

### Task 3: Route every attached stage through the host

**Files:** `internal/environment/attached.go`, `internal/runner/plan.go`, `internal/runner/run.go`, `internal/runner/dual.go`, `internal/executor/group_session_integration_test.go`.

**Interfaces:** Probes, preparation, and case actor startup all call `StartOn`; result environment records each configured host.

- [x] Write an end-to-end test proving the chosen hosts receive writer and reader operations, and mismatch blocks before writes.
- [x] Run the test and confirm failure on the current local-only path.
- [x] Route all attached helper startups through `StartOn` and preserve the host through preparation and resources.
- [x] Run focused tests and confirm they pass.

### Task 4: Cluster config, docs, and verification

**Files:** `configs/local/16-tikv.yaml`, `configs/local/16-tikv-cross-node.yaml`, `docs/p01-p04-usage.md`, `docs/16-tikv-overwrite-visibility.md`.

- [x] Document the host and remote helper fields, and create a 16→17 config whose plan blocks while the two mounts differ.
- [x] Run `go test ./...`, `go test -race ./...`, and `go vet ./...`.
- [x] Build and perform live `plan` on 16→17; validate execution on a same-filesystem pair if remote helper deployment is available.
- [x] Record concrete output and any environmental limitation.

## Execution record

- Added a cross-host namespace after the real 17→18 run exposed different numeric UIDs for `sunjj`. Go `os.OpenRoot` needs directory read permission, so the final namespace uses `0755` directories and `0644` generated files. The private local namespace is unchanged.
- A 16→17 `plan` returned `BLOCKED` for different DingoFS filesystem sources. The committed YAML was then updated at the user's request to 17 writer and 18 reader; its `plan` returned `READY`.
- A real 17→18 run reached the content check and returned `FAIL` because the reader immediately observed version 1 after the writer closed version 2. Report: `/tmp/dingofs-test-17-18-results/595772a7d63f7a79670dae957633f329/report.json`.
- Final `go test ./...`, `go test -race ./...`, and `go vet ./...` passed. The static helper at the controller and nodes 16/17/18 has SHA-256 `322d25b97738619e43f2da144f88f836cf669b04f5dd30c1db3b4401b73a14ce`.
