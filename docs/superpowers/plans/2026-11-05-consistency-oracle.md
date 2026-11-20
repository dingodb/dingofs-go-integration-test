# 一致性判定与严格 CTO Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 完成用户确认的前三项审查问题。

**Architecture:** 共享收敛状态机，保持现有 handler 与账本契约；新增严格 CTO 覆盖写用例及独立套件。

**Tech Stack:** Go 1.24，go.yaml.in/yaml/v3 v3.0.5，现有 POSIX helper。

**Spec:** `docs/superpowers/specs/2026-11-05-consistency-oracle-design.md`

## Global Constraints

- 首次收敛最大 10 秒，成功后额外稳定观察 200 ms。
- close-to-open 首轮必须正确；回退/非法内容为 FAIL。
- 不修改原有 bounded 套件参数，不扩大到产品修复及第 4–6 项审查问题。
- 当前 Git 元数据不可用；修改前快照与验证日志保存于 /tmp，直接修改授权工作区。

## Review Focus

- 不同轮的属性与内容不能拼成成功；Task 2 反例覆盖。
- 稳定观察不能掩盖首次正确结果已超时；Task 2 时限测试覆盖。
- 错误分类必须保持传输 ERROR、目标断言 FAIL；Task 2 Runner 测试覆盖。
- close-only 阶段不能隐含 fsync；Task 3 操作边界跟踪覆盖。
- 原有临时陈旧数据仍需被正确识别为已知旧版本；Task 2 正负对照覆盖。

## Task 1: 独立元数据大小判定

Files: `internal/cases/close_to_open.go`, `close_to_open_test.go`, 对应场景 YAML。

Interfaces: consumes existing CaseContext/Checks; produces independent writer-size and reader-size checks.

- [x] 添加两端 stat 同错、读端错误及成功对照，运行定向测试观察 RED。
- [x] 检查 writer.Size == len(payload)，reader.Size == len(payload)，更新 YAML 必要检查。
- [x] 定向测试及场景契约测试通过。

## Task 2: 收敛、合法内容及稳定观察

Files: `internal/cases/visibility.go`（新建）、收敛 handler 及测试、`internal/runner/run.go` 和分类测试。

Interfaces: consumes existing per-round observations; produces ConsistencyError and shared visibility progress; waitContent accepts explicitly allowed prior content.

- [x] 添加未知内容、内容/删除回退、不同轮内容/属性、首轮/时限和错误分类反例并观察 RED。
- [x] 实现共享稳定状态机，迁移现有收敛循环；截断缩小与扩展改为同轮文件观察。
- [x] 为覆盖写/截断/rename 等阶段传递已知合法历史状态，保持证据。
- [x] 运行场景和 Runner 测试，修正夹具中依赖读取次数而非写入阶段的陈旧数据模拟。

## Task 3: 严格 CTO 覆盖写与独立套件

Files: 新场景 handler/YAML/test，registry/policy，`configs/suites/40-strict-cto.yaml`，配置消费测试和使用文档。

Interfaces: consumes Task 1/2 file observations; produces `data.close_to_open_overwrite_visibility` (close-to-open only) and `strict-cto-all` suite.

- [x] 添加场景注册、预热后首轮陈旧失败、close-only/fsync+close 跟踪及真实配置加载反例并观察 RED。
- [x] 实现 1 MiB v1/v2/v3 场景；每次使用同一路径，独立 reader 验证内容及属性。
- [x] 添加四种缓存配置的严格套件及显式独占调度策略，更新生成目录和使用文档。
- [x] 运行全量测试、vet、相关 race、场景定义校验及套件 describe；独立审查核心修改，作者核查 single-dir/chunk 收尾。

## Execution ledger

Pre-flight: Tasks 1/2 共享 CTO handler 与检查定义；先完成大小修复，再接入稳定观察。Task 3 使用 Task 2 的文件观察接口，case ID 和 required keys 同步注册与文档生成。

Baseline: `go test ./internal/cases ./internal/config ./internal/runner -count=1` 通过；使用 /tmp/dingofs-test-gopath/pkg/mod 离线依赖。

Task 1: complete。`go-auto-consistency-size-red.log` 记录 both-stat-wrong 原始漏报；对应 green 输出通过。原 CTO 必需检查为 7 项。

Task 2: complete。核心反例、namespace、single-dir、chunk、发布状态均记录 RED→GREEN；Runner 保留 FAIL/ERROR 分类。独立审查指出两项 Important：写入前缀/空态遗漏，以及 truncate 被错误放行空态，均用发布操作校验器及正反例修复。自查还修复 rename 历史 map 缺失值隐式放行 nil，并补 RED→GREEN。提前发现批量内容错误时保留路径与摘要，相关普通和 race 定向测试通过。

Task 3: complete。37 个定义有效；四组严格 CTO 共 8 项正确展开。完整普通测试 12 包通过，两个未修改的 POSIX HTTP 测试受沙箱 socket 禁令失败；vet、生成目录检查通过。相关 race 定向复验通过，未声称完整 cases race 全量通过。CLI plan 因环境客户端执行权限而 BLOCKED，未执行真实集群操作。

Evidence: `docs/2026-11-05-consistency-oracle-validation.md` 与 `/tmp/go-auto-consistency-fix-n941bbvm/`。没有 Git 提交（元数据不可用）；修改直接保留在用户授权工作区。
