# First Consistency Expansion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Make strict coverage and visibility contracts real, then add 40-cluster metadata rename and 4 MiB truncate visibility cases.

**Architecture:** Keep the Go scenario and GroupSession model. Add a reviewed required matrix inside the existing environment YAML, carry an explicit visibility contract through runner to cases, and extend the supervised helper with only the typed POSIX calls the two cases need.

**Tech Stack:** Go 1.24, Linux, YAML v3, existing JSON helper protocol.

**Spec:** `docs/superpowers/specs/2026-09-24-first-consistency-expansion-design.md`

## Global Constraints

- No Git repository exists in this workspace; record verification here and do not initialize or publish one.
- Ordinary `go test ./...` must not contact the cluster.
- The helper owns all target filesystem I/O; the controller keeps expected data and reports outside the mount.
- Existing Attached and Managed use cases retain their default 10-second bounded convergence behavior.

## Review Focus

- A missing required group/case must never lead to exit code 0.
- `--group` must audit only the chosen group's requirements.
- First-read stale content must fail close-to-open while brief staleness remains allowed for bounded convergence.
- Rename/truncate may modify only files created in this instance; cleanup must follow renamed names.
- A 4 MiB read must complete through 64 KiB frames without truncation or false PASS.

---

### Task 1: Strict matrix and visible contract

**Files:** `internal/config/load.go`, `internal/config/load_test.go`, `internal/environment/spec.go`, `internal/runner/plan.go`, `internal/runner/run.go`, `internal/runner/plan_test.go`, `internal/report/model.go`, `configs/local/*.yaml`, `examples/local-managed.yaml`.

**Interfaces:** Produce `Config.Required map[string][]string`, `Config.CoverageVersion`, `GroupSpec.ConsistencyContract`; `Plan` and `Run` expose missing requirements.

- [x] Write failing config and runner tests: omitted required ID yields coverage failure, selected group filters other requirements, invalid contract is rejected, valid contract survives to report.
- [x] Run focused tests and confirm failures are caused by missing behavior.
- [x] Implement YAML parsing, validation, selection filtering, plan/report coverage rows and version provenance; update shipped YAML.
- [x] Run focused tests and full `go test -count=1 ./...`.

### Task 2: Consistency observations and close-to-open

**Files:** `internal/cases/cross_client.go`, `internal/cases/remote_cache_visibility.go`, `internal/cases/catalog.go`, `internal/cases/cross_client_test.go`, `internal/runner/dual.go`, `internal/report/model.go`.

**Interfaces:** Produce `CaseContext.ConsistencyContract` and per-observation evidence attached to `CaseResult`.

- [x] Write a failing test where the first v2 read is stale: bounded convergence passes, close-to-open fails, and the observed stale digest appears in the report.
- [x] Run it and confirm RED for contract behavior.
- [x] Implement one-read contract handling and observation recording in shared visibility helpers; thread contract and evidence through runner.
- [x] Run focused tests and full `go test -count=1 ./...`.

### Task 3: Typed metadata operations and rename case

**Files:** `internal/drivers/posix/root_linux.go`, `internal/drivers/posix/root_linux_test.go`, `internal/executor/protocol.go`, `internal/executor/helper_linux.go`, `internal/executor/supervisor_linux.go`, `internal/executor/protocol_test.go`, `internal/cases/metadata.go`, `internal/cases/metadata_test.go`, `internal/cases/catalog.go`, `internal/config/load.go`, `internal/runner/run.go`.

**Interfaces:** Produce typed `Stat`, `ReadDir`, `Rename` methods for `Supervisor` and `meta.rename_visibility` with Required checks.

- [x] Write failing POSIX/helper tests for stat, listing, rename ownership transfer and replacement rejection; write a failing scenario test with stale metadata.
- [x] Run focused tests and confirm RED for absent operations/case.
- [x] Implement safe single-name operations, protocol responses and the scenario; route dual-client cases by catalog metadata rather than a growing ID chain.
- [x] Run focused tests and full `go test -count=1 ./...`.

### Task 4: Truncate and larger read

**Files:** `internal/drivers/posix/root_linux.go`, `internal/executor/{protocol,helper_linux,supervisor_linux}.go`, `internal/executor/protocol_test.go`, `internal/cases/truncate.go`, `internal/cases/truncate_test.go`, `internal/cases/catalog.go`, `internal/config/load.go`, `configs/local/40-dingostore.yaml`.

**Interfaces:** Produce typed `Truncate` method and `data.truncate_visibility` over 4 MiB initial data and 1 MiB + 1 byte remainder.

- [x] Write failing helper/scenario tests for truncation, unowned file refusal, 4 MiB read and stale/extra trailing data.
- [x] Run focused tests and confirm RED for missing behavior.
- [x] Implement operation, bounded 8 MiB high-level read and scenario; add the case to the 40 matrix.
- [x] Run focused tests and full `go test -count=1 ./...`.

### Task 5: Documentation and acceptance

**Files:** `README.md`, `internal/cases/README.md`, `docs/environment-yaml-configuration.md`, `docs/p01-p04-usage.md`, `docs/40-first-consistency-expansion-validation.md`.

- [x] Document each new case's goal, preconditions, steps and checks, plus strict versus selected coverage and both consistency contracts.
- [x] Run `go test -race -count=1 ./...`, `go vet ./...`, `go build -buildvcs=false ./...`, and check YAML `plan`/report behavior with a fresh binary.
- [x] If 40 cluster access works, run `plan` and the selected new cases, preserve reports and resource cleanup evidence; record any environmental block precisely.
- [x] Read the spec and plan requirement by requirement, record results and remaining limits in this file.

## 验证结果与未决项（2026-09-24）

- 首批实现、配置与说明已完成；普通测试、race 测试、vet 和构建通过。
- 40 集群新增组 `plan` 两项 READY；三次实跑均为 `meta.rename_visibility` FAIL、`data.truncate_visibility` PASS。最终二进制含代码审查后修正的原子 no-replace 改名与权限参照。完整证据见 [验收记录](../../40-first-consistency-expansion-validation.md)。
- `meta.rename_visibility` 的旧路径 `stat` 在当前 Profile 下连续 10 秒仍返回存在，而目录清单和新路径均正确；这是真实观察，原因尚未隔离到配置、客户端或服务端。
- 只验收新增组，没有宣称整个 40 集群六组矩阵通过；16 集群此次未运行。
