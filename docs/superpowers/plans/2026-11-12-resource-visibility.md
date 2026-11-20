# Resource Visibility Implementation Plan

**Goal:** 将已确认方案的资源可见性阶段落实为只读策略摘要。
**Architecture:** 从解析后的 GroupSpec 投影到共享报告类型，plan 候选和运行 Group 使用同一函数。摘要与实际资源证据分离。
**Tech Stack:** Go、现有 JSON/Markdown 报告。
**Spec:** docs/resource-usage.md，依据本轮用户确认的复核结论。

## Constraints
不修改配置格式、资源选择、能力授权、隔离策略和清理逻辑。保留历史报告兼容。当前目录不是 Git 仓库，不提交。

## Tasks
- [x] 在 report 定义可选 ResourcePolicy，runner 实现只读投影。
- [x] 接入 plan 候选和客户端/纯缓存 Group；Markdown 使用保存的策略。
- [x] 验证借用不卸载、动态文件系统失败保留、配置不变与历史报告不补造策略。
- [x] 更新用户说明。

配置默认值与格式迁移不在本阶段引入；必须先有确定规则，不能自动改变测试目标。
