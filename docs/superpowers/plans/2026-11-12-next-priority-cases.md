# 下一批优先用例 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在当前 Go 集成测试框架中分批交付三项已有正式覆盖、两项客户端崩溃恢复、两项 MDS 故障、两项 POSIX smoke 和一项本地 stage 故障用例。

**Architecture:** 继续使用嵌入式 Case Definition、显式 Registration、能力匹配和 Runner 生命周期策略。新增故障能力分别放入客户端、MDS 和本地 stage 的受限控制接口，POSIX 工具使用结构化专用 runner，不开放通用 shell。

**Tech Stack:** Go、嵌入式 YAML、现有 POSIX helper/executor、Managed environment、JUnit/JSON/Markdown report。

**Spec:** `docs/superpowers/specs/2026-11-12-next-priority-cases-design.md`

## Global Constraints

- 故障目标必须强身份核对且为框架显式拥有的资源。
- 故障用例生命周期独占，状态不明时隔离并保留证据。
- 内容错误首次出现即失败；不得用重试掩盖。
- POSIX 工具固定 seed、超时并保存完整结构化证据。
- 本地验证通过不等于真实 DingoFS 环境验收通过。

## Review Focus

- 故障控制误命中非测试进程：在控制器测试中验证身份不匹配时拒绝执行。
- 故障发生后重启或恢复失败：在 Runner 测试中验证组被隔离且不继续派发。
- reader 观察到版本倒退：在单调性 oracle 测试中验证 `new -> old` 立即失败。
- POSIX 工具超时或日志过大：验证进程组终止、日志截断且原始路径保留。
- stage 丢失时 fsync 边界不清：验证必须先取得 fsync 成功证据再注入故障。

---

### Task 1: 将三个已有 Case 接入正式 Suite

**Files:**
- Modify: `configs/suites/managed/cache-client-lifecycle.yaml`
- Modify: `configs/suites/managed/cross-client-consistency.yaml`
- Modify: `configs/environments/40-dingostore.yaml`
- Test: `internal/cli/cases_test.go`
- Regenerate: `docs/generated/suite-coverage.md`

**Interfaces:**
- Consumes: 已注册的三个 Case 及 cache-member/client role 能力。
- Produces: `cache-member-outage-all` 与正式三客户端 Group/Suite 入口。

- [ ] **Step 1:** 写失败测试，断言正式 Suite 选择两个 member-outage Case，且三客户端环境缺少 `reader2` 时明确校验失败。
- [ ] **Step 2:** 运行 `go test ./internal/cli -run 'Test.*(MemberOutage|MultiReader)' -count=1`，确认失败原因是正式配置尚未选择。
- [ ] **Step 3:** 增加两个独立 cache Group 和 Suite；在环境中声明第三个专用客户端槽位后增加 multi-reader Group。
- [ ] **Step 4:** 运行相关测试与 `go run ./cmd/dingofs-test-runner cases validate`。
- [ ] **Step 5:** 运行 `go run ./cmd/dingofs-test-runner-suite-doc` 并校验三个 Case 均为“已选择”。
- [ ] **Step 6:** 提交 `test: add outage and multi-reader cases to managed suites`。

### Task 2: 写入中崩溃恢复

**Files:**
- Create: `internal/cases/definitions/data/write_in_progress_crash_recovery.yaml`
- Create: `internal/cases/write_in_progress_crash.go`
- Create: `internal/cases/write_in_progress_crash_test.go`
- Modify: `internal/cases/catalog.go`
- Modify: `internal/runner/concurrency_policy.go`
- Modify: `configs/suites/managed/crash-boundaries.yaml`

**Interfaces:**
- Consumes: `client.crash`、writer 未完成写协议、pidfd 身份确认及 fresh reader。
- Produces: `WriteInProgressCrashRecovery(context.Context, *CaseContext) error`。

- [ ] **Step 1:** 写 oracle 单测：恢复内容只能为空或为已确认帧边界上的确定性前缀；错字节、洞外非零、超长内容均失败。
- [ ] **Step 2:** 运行新增用例测试并确认因 handler 未实现而失败。
- [ ] **Step 3:** 实现未关闭写流、取得已发送帧台账、SIGKILL、复用 writer 缓存恢复及 fresh reader 单次验证。
- [ ] **Step 4:** 注册 Case、能力和生命周期独占策略，并加入 crash Suite 的独立 Group。
- [ ] **Step 5:** 运行 `go test ./internal/cases ./internal/runner -count=1` 与 Case/Suite 校验。
- [ ] **Step 6:** 提交 `test: add in-progress write crash recovery`。

### Task 3: 持续 reader 重启单调性

**Files:**
- Create: `internal/cases/definitions/data/continuous_reader_restart_monotonicity.yaml`
- Create: `internal/cases/continuous_reader_restart.go`
- Create: `internal/cases/continuous_reader_restart_test.go`
- Modify: `internal/runner/concurrency_policy.go`
- Modify: `configs/suites/managed/crash-boundaries.yaml`

**Interfaces:**
- Consumes: background reader event stream、writer crash/restart、确定性 generation。
- Produces: `ContinuousReaderRestartMonotonicity(context.Context, *CaseContext) error` 和 generation 单调性 oracle。

- [ ] **Step 1:** 写事件序列测试，覆盖 old-only、old→new、new→old、未知摘要、读取错误和时间戳乱序。
- [ ] **Step 2:** 运行测试确认 oracle 尚不存在。
- [ ] **Step 3:** 实现持续 reader、故障意图时间点、恢复发布和稳定窗口；`new -> old` 或未知内容立即失败。
- [ ] **Step 4:** 注册为生命周期独占 Case 并加入独立 Group。
- [ ] **Step 5:** 运行相关测试、race 测试和 catalog/Suite 校验。
- [ ] **Step 6:** 提交 `test: verify reader monotonicity across client restart`。

### Task 4: 安全的 MDS 故障控制能力

**Files:**
- Create: `internal/environment/mds_fault.go`
- Create: `internal/environment/mds_fault_test.go`
- Modify: `internal/config/environment.go`
- Modify: `internal/config/environment_test.go`
- Modify: `internal/runner/control_authorization.go`

**Interfaces:**
- Produces: 受限 `MDSFaultController.RestartOwned(ctx, targetID) (FaultEvidence, error)`；目标由环境显式声明并强身份核对。

- [ ] **Step 1:** 写配置和授权失败测试：未知 target、身份不符、启动时间变化、非 Managed 环境全部拒绝。
- [ ] **Step 2:** 运行测试确认缺少 MDS fault 类型和能力。
- [ ] **Step 3:** 实现只支持显式 target 的 stop/start/health-wait 控制器和结构化证据。
- [ ] **Step 4:** 运行 `go test ./internal/config ./internal/environment ./internal/runner -count=1`。
- [ ] **Step 5:** 提交 `feat: add owned MDS restart capability`。

### Task 5: MDS 重启幂等性与大目录 manifest

**Files:**
- Create: `internal/cases/definitions/metadata/mds_restart_create_rename_idempotency.yaml`
- Create: `internal/cases/definitions/metadata/mds_restart_large_dir_manifest.yaml`
- Create: `internal/cases/mds_restart.go`
- Create: `internal/cases/mds_restart_test.go`
- Modify: `internal/cases/catalog.go`
- Modify: `internal/runner/concurrency_policy.go`
- Create: `configs/suites/managed/mds-faults.yaml`

**Interfaces:**
- Consumes: Task 4 的 `MDSFaultController`、现有 namespace 和 paged readdir helper。
- Produces: 两个生命周期独占 Case。

- [ ] **Step 1:** 写失败测试，钉住 create/rename 重试后的唯一 inode/唯一名字，以及大目录无遗漏、无重复、无幽灵项。
- [ ] **Step 2:** 运行测试确认两个 handler 未实现。
- [ ] **Step 3:** 实现确定性 manifest、故障屏障、恢复后的精确集合与 inode identity 校验。
- [ ] **Step 4:** 注册能力、独占策略和专用 Suite。
- [ ] **Step 5:** 运行相关单测与 Case/Suite 校验。
- [ ] **Step 6:** 提交 `test: add MDS restart consistency cases`。

### Task 6: 受限 POSIX fsx/fsstress smoke runner

**Files:**
- Create: `internal/posixsuite/runner.go`
- Create: `internal/posixsuite/runner_test.go`
- Create: `internal/cases/definitions/posix/fsx_smoke.yaml`
- Create: `internal/cases/definitions/posix/fsstress_smoke.yaml`
- Create: `internal/cases/posix_smoke.go`
- Create: `internal/cases/posix_smoke_test.go`
- Modify: `internal/cases/catalog.go`
- Create: `configs/suites/managed/posix-smoke.yaml`

**Interfaces:**
- Produces: `posixsuite.Run(ctx, ToolSpec) (Evidence, error)`；`ToolSpec` 仅允许枚举工具、固定参数模型、绝对工作目录和有界超时。

- [ ] **Step 1:** 写 runner 测试，覆盖固定 seed、工具缺失、非零退出、超时进程组终止、日志截断和证据字段。
- [ ] **Step 2:** 运行测试确认 runner 不存在。
- [ ] **Step 3:** 实现 fsx/fsstress 白名单命令构造及有界采集，不接受任意 shell 字符串。
- [ ] **Step 4:** 增加两个 Definition、handler、注册项和专用 smoke Suite。
- [ ] **Step 5:** 使用 fake tools 运行包测试，再运行完整 catalog/Suite 校验。
- [ ] **Step 6:** 提交 `test: add bounded fsx and fsstress smoke cases`。

### Task 7: fsync 后本地 stage 路径丢失

**Files:**
- Create: `internal/cases/definitions/cache/local_stage_loss_after_fsync.yaml`
- Create: `internal/cases/local_stage_fault.go`
- Create: `internal/cases/local_stage_fault_test.go`
- Modify: `internal/runner/control_authorization.go`
- Modify: `internal/runner/concurrency_policy.go`
- Create: `configs/suites/managed/local-stage-faults.yaml`

**Interfaces:**
- Produces: 仅能隔离/恢复当前 Group 所有 stage 路径的控制能力，以及 `LocalStageLossAfterFsync` handler。

- [ ] **Step 1:** 写安全测试，验证路径不在当前 Group 所有目录、fsync 证据缺失或恢复动作失败时拒绝注入并隔离。
- [ ] **Step 2:** 运行测试确认 stage fault 能力不存在。
- [ ] **Step 3:** 实现可恢复的目录隔离、fsync 成功屏障、fresh reader 内容验证和现场保留。
- [ ] **Step 4:** 注册 Case、能力、独占策略及专用 Suite。
- [ ] **Step 5:** 运行相关测试与 Case/Suite 校验。
- [ ] **Step 6:** 提交 `test: add post-fsync local stage loss recovery`。

### Task 8: 全量验证与现场验收入口

**Files:**
- Modify: `docs/suite-selection.md`
- Regenerate: `docs/generated/suite-coverage.md`
- Create: `docs/next-priority-cases-acceptance.md`

**Interfaces:**
- Consumes: Tasks 1–7 的正式 Suite。
- Produces: 可复现的本地验证和专用环境验收命令，不包含环境凭据。

- [ ] **Step 1:** 运行 `gofmt`、`go test ./... -count=1` 和相关 `go test -race`。
- [ ] **Step 2:** 运行 Case Definition、配置和 Suite 文档校验，确认 10 个目标 Case 均进入预期入口。
- [ ] **Step 3:** 记录真实环境前置条件、运行命令、退出码语义、证据目录和失败保留策略。
- [ ] **Step 4:** 在专用环境逐 Suite 验收；未执行的 Suite 明确标为“框架接入，未现场验收”。
- [ ] **Step 5:** 提交 `docs: add acceptance guide for priority cases`。
