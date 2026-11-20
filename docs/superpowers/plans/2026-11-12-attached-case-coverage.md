# 16 TiKV Attached Case Coverage Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将当前 16 TiKV 已有挂载能够运行的全部 Case 纳入 Attached Suite，并提供统一执行入口。

**Architecture:** 使用实际加载后的单客户端与双客户端 Attached Group，加 `applicability.Missing` 动态计算候选集合；配置按拓扑与语义领域组织，测试保证当前与未来候选不会漏选。

**Tech Stack:** Go、YAML、现有 config/cases/applicability 包、Suite 文档生成器。

**Spec:** `docs/superpowers/specs/2026-11-12-attached-case-coverage-design.md`

## Global Constraints

- 不启动、停止、重挂载或修改已有客户端。
- 不把需要 Managed、缓存控制、文件系统管理或第三客户端的 Case 加入 Attached。
- 保留现有快捷 Suite 和两种可见性拓扑。
- 不执行真实集群测试。

**Ruling:** Case 注册表同时存在仅支持 `bounded-convergence` 与仅支持 `close-to-open` 的文件操作；将其拆为两个 Group，避免用一个契约弱化或拒绝另一类 Case。

**Final review ruling:** `metadata.cross_client_manifest_10k` 的一万个文件使默认 15 秒清理预算存在实际超时风险；将 16 Attached 环境清理预算提高为 5 分钟，并用配置测试锁定。

## Review Focus

- 新增 Case 无额外能力但角色适配时，覆盖测试应提示加入。
- 要求 `reader2` 或生命周期能力的 Case 不应被误判为候选。
- 每个配置 Case 必须对其所在 Group 真正适用。
- `tikv-attached-all` 不应漏 Group 或重复 Group。
- 原有 `tikv-local` 和跨节点快捷入口仍保持可用。

---

### Task 1: 锁定 Attached 覆盖规则

**Files:**
- Create: `internal/config/attached_coverage_test.go`

**Interfaces:**
- Consumes: `cases.Catalog()`, `applicability.Missing`, `loadFormalGroup`, `loadFormalSuite`
- Produces: Attached 候选完整性、已选 Case 适用性及统一 Suite 顺序的回归约束

- [x] 写测试：计算候选集合并断言当前配置无遗漏、无不适用 Case，且 `tikv-attached-all` 包含预期 Group。
- [x] 运行定向测试，确认因候选遗漏和 Suite 不存在而失败。

### Task 2: 扩充 Attached 配置

**Files:**
- Modify: `configs/suites/attached/16-tikv.yaml`

**Interfaces:**
- Consumes: Task 1 的候选与分组约束
- Produces: 领域 Group、扩展快捷 Suite、`tikv-attached-all`

- [x] 将全部候选 Case 按设计分配到 Group，每个至少出现一次。
- [x] 运行 Task 1 测试并修正所有漏选或能力错误，直到通过。
- [x] 运行 `internal/config` 回归。

### Task 3: 更新覆盖文档并完成验证

**Files:**
- Modify: `docs/generated/suite-coverage.md`
- Modify: `docs/superpowers/plans/2026-11-12-attached-case-coverage.md`

**Interfaces:**
- Consumes: 最终 YAML 与文档生成器
- Produces: 可审阅的覆盖清单及验证记录

- [x] 重新生成 Suite 覆盖文档并执行 `--check`。
- [x] 离线 validate 所有新旧 Suite。
- [x] 运行完整 `go test ./...`，记录结果。
- [x] 独立复核候选边界、分组和未支持能力。

## Verification Record

- RED：`TestAttached16SelectsEveryRunnableCase` 因 `tikv-attached-all` 和新增 Group 不存在失败；GREEN 后确认 57 个候选全部选入且无能力缺口。
- RED：大目录清理预算测试观测到 15 秒；GREEN 后 16 Attached 环境使用 5 分钟清理预算。
- `go test -buildvcs=false ./internal/config -count=1`：通过。
- Suite 覆盖文档生成后 `--check`：通过。
- CLI `validate`：`VALID (configuration only; environment not probed)`。
- `go vet`（config/applicability/cases）：通过。
- `go test -buildvcs=false ./...`：通过；executor 145.324 秒。
- 独立复核：无 Critical/Important；清理预算风险已按 Important 修复。

Final: minor (deferred): 覆盖测试尚未断言 YAML 中不存在 `tikv-attached-all` 之外的额外 Group；当前 9 个 Group 无遗漏，未来新增 Group 时可增强集合断言。

Final: minor (deferred): 候选计算依赖角色缺失间接排除 NoClients；当前所有 NoClients Case 都有缓存能力且结果正确，未来出现无 capability 的 NoClients Case 时应显式限定 SingleClient/WriterReader。

