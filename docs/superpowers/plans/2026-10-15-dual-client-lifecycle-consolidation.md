# Dual Client Lifecycle Consolidation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** 将 40 Managed 的四个重挂载/恢复 Scenario 归入双客户端配置文件，同时保持每个 Scenario 独立的 Prepare/Restart/Close，并提供按配置及执行目的选择的 Suite。

**Architecture:** 以客户端角色配置作为文件和命名的主线；相同 Profile 的普通与重启用例分别占独立 Scenario。Suite 引用同文件多个 Scenario，提供普通、重启、完整和 baseline/writeback 入口；不改 Runner、Profile、case 定义或历史报告。

**Tech Stack:** Go 配置加载器、YAML v2、现有 `internal/config` 测试与 Markdown。

**Spec:** 用户在本会话确认的方案；背景见 `docs/superpowers/specs/2026-10-15-environment-mode-case-matrix-design.md`，该历史设计保留原始决策。

## Global Constraints

- 保留 36 个不同 case ID、全部 13 个 `cache.*` 定义和现有四个重挂载用例的 Profile、端口、收敛条件及 case 顺序。
- 四个重启/重挂载用例仍各占独立 Scenario；不并入普通 Scenario 的 cases 清单。
- `dual-client-regular-all` 选择原九组；`dual-client-restart-all` 选择四组；`dual-client-all` 选择全部十三组并更新覆盖版本至 `40-dual-client-all-v2`。
- `dual-baseline-all` 选择普通 baseline、chunk boundary、remount；`dual-writeback-all` 选择普通 writeback、restart recovery、remote persistence。
- 原 `40-lifecycle-modes.yaml` 删除；旧报告保留原路径和身份，不回写 JSON。
- `.git` 为空，不是有效仓库；在授权工作区实施，无提交或 worktree。

## Review Focus

- 原 `dual-client-all` 的九组顺序和选择范围变化：测试同时断言新十三组顺序和普通九组的兼容入口。
- 同配置的不同 Scenario 必须各有独立 Group ID 和 Required，不能因 Profile 相同而合并生命周期。
- 四个重挂载 Scenario 的端口与所有普通 Scenario 保持唯一。
- 当前文档不得把旧 `lifecycle-all` 报告解释为新的 `dual-client-restart-all` 报告。
- YAML 文件级 `run.timeout` 统一为 120m；远程 plan 应确认全部入口可选，聚合实跑需要区分既有功能失败。

---

### Task 1: 固定新选择语义的失败测试

**Files:** Modify `internal/config/mode_matrix_suite_test.go`, `internal/config/suite_migration_test.go`.

- [x] 将生命周期测试目标改为 `40-dual-client-modes.yaml`，新 Scenario ID 为 `dual-baseline-chunk-boundary`、`dual-baseline-remount`、`dual-writeback-restart-recovery`、`dual-writeback-remote-persistence`，断言原 Profile/端口/用例与独立 Required。
- [x] 断言 `dual-client-regular-all` 九组、`dual-client-restart-all` 四组、`dual-client-all` 十三组、`dual-baseline-all` 三组、`dual-writeback-all` 三组的精确顺序与覆盖版本；断言旧生命周期 YAML 不再存在，40 Suite 文件恰有两个。
- [x] 将源→目标映射指向新 Scenario 名；运行 `go test ./internal/config -run 'TestForty' -count=1`，确认因新入口未实现而失败。

### Task 2: 移动 YAML 定义并删除旧文件

**Files:** Modify `configs/suites/40-dual-client-modes.yaml`; Delete `configs/suites/40-lifecycle-modes.yaml`.

- [x] 将四个定义以新 Scenario ID 原样移入双客户端文件，保留端口、Profile、契约和 case；为四个单入口提供新覆盖版本 `40-<scenario-id>-v1`。
- [x] 新增五个聚合 Suite，`dual-client-all` 更新为十三组与 `40-dual-client-all-v2`；文件级 timeout 保持 120m。
- [x] 删除旧 YAML；运行 `go test ./internal/config -count=1`，确认选择清单、端口、case 目录与源映射测试通过。

### Task 3: 更新当前文档并验证

**Files:** Modify `README.md`, `docs/40-suite-migration.md`, `docs/40-mode-matrix-20261015-validation.md`.

- [x] 更新当前入口、命令和新的 Suite 范围；把 2026-10-15 报告明确标作调整前历史报告，不修改 JSON。
- [x] 运行 `go test ./... -count=1`，并在 40 节点执行新双客户端文件的五个聚合入口 `plan`，检查 READY 数、配置和端口。
- [x] 运行新的 `dual-client-restart-all` 与 `dual-client-all` 集群验收，归档报告并记录已知失败；确认所有 Group 的 Prepare/Close、重挂载 Group 的 Restart 次数与无测试挂载残留。
