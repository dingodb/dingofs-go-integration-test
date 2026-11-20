# Unified Environment Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 在已有集群上统一升级服务端、缓存和客户端，再使用已有或动态挂载运行测试。
**Architecture:** preparation 包实现受限 JSON 工具协议与证据；config 绑定环境；runner 先准备环境再接入客户端；CLI 提供显式入口。
**Tech Stack:** Go 1.24、现有 YAML v3、标准库。
**Spec:** docs/superpowers/specs/2026-11-09-unified-environment-design.md

## Global Constraints

不创建/回收集群、不真实升级、不隐式升级；旧格式保持兼容；本轮保持本机 Managed 和跨节点 Attached，不虚称远端进程所有权能力。

## Review Focus

- 外部环境不能因旧引用不存在而无法覆盖。
- 配置/选择错误发生在升级之前。
- 部分升级失败仍保存实际状态，不运行测试。
- 客户端磁盘版本不可冒充运行版本。
- 超时取消不能留下本地适配器子进程。

### Task 1: 统一准备协议
Files: internal/preparation/{preparation.go,preparation_test.go}
Interface: Spec.Validate(), Execute(ctx, Spec, upgrade bool) (Evidence,error), Inspect(ctx,Spec).
- [x] 写假适配器测试覆盖默认只 inspect、统一升级、失败后二次探测、清单/身份/版本校验、超时。
- [x] 运行确认失败，实施最小协议，运行包测试。

### Task 2: 环境绑定
Files: internal/config/{unified.go,load.go,environment_file.go,environment_file_test.go}, internal/environment/spec.go
Interface: LoadSelectionEnvironmentFile(path,group,suite,environmentPath), ValidateFile(path,environmentPath), ListFile(path).
- [x] 写外部环境覆盖与绑定测试，确认失败。
- [x] 实现角色绑定、Group mode、统一 preparation 配置与来源，保留旧入口。
- [x] 运行 config 测试。

### Task 3: 执行与 CLI
Files: internal/runner/{run.go,plan.go,preparation_test.go}, internal/report/model.go, internal/cli/{cli.go,environment_test.go}
- [x] 写 --upgrade 默认关闭、升级失败报告、离线校验、单端 --case 测试，确认失败。
- [x] 接入准备阶段、报告证据、plan 只读探测和 CLI 校验。
- [x] 运行 runner、cli、report 测试。

### Task 4: 示例与验收
Files: examples/*, README.md, docs/environment-yaml-configuration.md
- [x] 提供工具协议、无升级和升级命令、Attached/Managed 通用示例。
- [x] 全量 go test ./...、go vet ./...、构建与离线 CLI 验证。
- [x] 独立审查修复并记录最终结果。当前无 Git 元数据，不提交。

最终验证：构建（-buildvcs=false）、go vet、离线示例校验、独立审查通过。go test ./... 除两项既有 posix loopback API 测试被沙箱 socket 权限阻断外，其余包通过；不能宣称全量绿色。未进行现场升级。
