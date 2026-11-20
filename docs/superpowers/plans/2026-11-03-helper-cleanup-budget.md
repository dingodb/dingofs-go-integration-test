# Dual Helper Cleanup Budget Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** 修复普通双客户端 helper 的清理预算耗尽问题，恢复 1000 文件用例后的连续执行。

**Architecture:** 将现有 `LifecycleSpec.WithDefaults().CleanupTimeout` 从 `executeGroupCase` 传入 `runDualCase`；reader、writer 分别从后台上下文获得有界关闭预算。沿用错误合并、证据保留、强制终止和会话隔离，不新增配置或资源层。

**Tech Stack:** Go、现有 executor 真实 helper 测试夹具、40 环境 Managed 客户端。

**Spec:** 用户本轮确认的最小修复与验收顺序；问题证据见 [常规回归基线报告](../../40-regular-baseline-20261103-validation.md)。

## Global Constraints

- 保持 1000 文件负载、全部用例定义、Profile、seed 1、jobs/group_jobs 1 和双客户端 10 秒一致性窗口。
- 原始失败报告保留；功能断言失败按真实结果记录，不因框架修复改为通过。
- 范围限普通双端正常关闭与 reader 启动失败时的 writer 回收；重挂载、单端、调度与底层协议不改。
- 工作目录没有 Git 元数据；原地实施，修改前快照和完整源码哈希保存于 `/tmp/go-auto-helper-cleanup-20261103-nuzrley4/`。

## Review Focus

- 配置预算必须实际传到关闭调用，不能只将 5 秒改成另一个常量。
- reader 耗尽预算或终止等待后，writer 仍能获得独立预算；超时保持隔离和证据。
- 用例上下文取消后仍尝试有界清理。
- reader 握手失败时，已启动的 writer 使用同一配置预算回收。
- 正常关闭后实例命名空间消失、后续用例启动；真实客户端与 helper 最终退出。

## Task 1: 复现并修复清理预算

**Files:** 修改 `internal/runner/dual.go`、`internal/runner/group_case.go`、`internal/runner/scenario_metadata_test.go`；在 executor 测试夹具中加入一次性关闭延迟和 reader 握手失败注入，新增 `internal/executor/helper_cleanup_integration_test.go`。

**Interfaces:** `runDualCase` 末尾增加 `cleanupTimeout time.Duration`，调用方传入 `g.Lifecycle.WithDefaults().CleanupTimeout`；不修改 `executor.StartSpec` 或协议。

- [x] 先运行全部现有测试，记录基线。
- [x] 添加真实 runner/supervisor/helper 集成回归：配置预算 7 秒、writer 关闭延迟 6 秒时正常关闭并继续下一项；reader 握手失败后的 writer 同样完成回收。
- [x] 添加配置预算 2 秒、reader 延迟 3 秒的回归：清理错误必须保留、后续项不启动，writer 用新预算成功关闭并保留 payload；另验证两端各延迟 1.2 秒在各自 2 秒预算内均能完成。
- [x] 以 reader 开始关闭为屏障取消用例上下文，验证双端清理继续完成。
- [x] 执行新增测试，观察旧实现因固定/共享预算产生预期失败，再实施最小代码修改。
- [x] 执行全套测试、`go vet ./...` 及相关 runner/executor race 测试；保存修改前后 diff，进行一次独立只读审查。

## Task 2: 40 环境验收

**Files:** 仅新增本轮验证报告、结果矩阵和原始证据；执行副本放在独立远端工作目录，使用专用端口。

**Interfaces:** 使用 Task 1 编译后的同一测试程序；加载现有 `40-dual-client-modes.yaml` 的完整 `dual-client-regular-all` 选择。

- [x] 核对程序与配置哈希、端口空闲、借用缓存成员和原有挂载快照。
- [x] 定向运行 `meta.single_dir_create_visibility` 及紧随其后的 `meta.deep_path_functionality`，要求两项执行、关闭完成且资源回收。
- [x] 执行原始完整双客户端 31 项；验收所有选中项实际启动，无清理错误，全部组 Closed，功能失败如实记录。
- [x] 按 PID/启动标识、helper、挂载及端口复核回收，并核对原有挂载未变。
- [x] 归档报告、事件、资源日志与对照矩阵，报告剩余失败；本轮不扩展为缓存归因或并发改造。
