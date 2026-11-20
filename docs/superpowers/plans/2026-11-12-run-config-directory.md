# Run Config Directory Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将正式 Run 编排集中到 `configs/runs/` 并保持所有命令和测试有效。

**Architecture:** Run YAML 继续引用既有 Suite/Group，仅移动文件并调整相对路径。测试和文档统一使用新入口，旧路径删除。

**Tech Stack:** YAML、Go tests、Markdown

**Spec:** `docs/superpowers/specs/2026-11-12-run-config-directory-design.md`

## Global Constraints

- 不改变 Run 文件 schema 和运行行为。
- 不复制 Suite/Group 定义。
- 不保留旧路径副本。

## Review Focus

- 新目录下 Suite 引用的相对路径必须仍可解析。
- 所有仓库内旧路径引用必须清零。
- 普通与故障 Run 都必须通过离线 validate。

---

### Task 1: 迁移 Run 配置并更新引用

**Files:**
- Create: `configs/runs/README.md`
- Create: `configs/runs/regular.yaml`
- Create: `configs/runs/process-fault.yaml`
- Delete: `examples/regular-run.yaml`
- Delete: `examples/process-fault-run.yaml`
- Modify: `internal/config/run_file_test.go`
- Modify: `internal/runner/run_file_test.go`
- Modify: `internal/cli/run_file_test.go`
- Modify: `configs/suites/README.md`
- Modify: `docs/multi-suite-runs.md`

**Interfaces:**
- Consumes: `LoadRunFile(path, environment)` 的既有相对路径解析规则。
- Produces: `configs/runs/*.yaml` 正式编排入口。

- [ ] 创建新目录配置并删除旧入口。
- [ ] 更新测试和文档中的所有路径。
- [ ] 运行相关 Go 测试，预期 PASS。
- [ ] 构建 CLI 并离线 validate 两份 Run，预期均输出 VALID。
- [ ] 搜索旧路径，预期无结果。
