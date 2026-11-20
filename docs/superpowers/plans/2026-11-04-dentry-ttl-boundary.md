# Dentry TTL Boundary Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在默认配置不变的条件下修复 dentry 零 TTL 和恰好到期的缓存读取语义。

**Architecture:** Get/ListFile 各取一次当前 TTL，零值直接返回未命中，正值用严格未到期判断；保留秒级计时和现有 Shards。测试使用项目现有 friend peer 模式控制条目时间戳。

**Tech Stack:** C++17、GTest、真实 DentryCache 及其依赖，项目 CI 构建环境。

**Spec:** [已确认的设计](../specs/2026-11-04-dentry-ttl-boundary-design.md)。

## Global Constraints

- 不改默认配置、inode 缓存策略、FUSE TTL、框架 10 秒断言或用例负载。
- 在独立产品 worktree 操作，保留原 main 的所有未提交改动。
- 只改产品 `dentry_cache.cc`、测试访问声明和一个缓存测试文件。
- 不将本修补描述为跨客户端端到端 10 秒一致性的完整解决方案。

## Review Focus

- TTL=0，包括条目时间戳因时钟回退暂时位于未来时，两个读取接口均未命中。
- 恰好到期在 Get 与 ListFile 中一致过期。
- 正 TTL 内仍可命中，目录不会作为文件列出，过期项被过滤。
- Put 更新同名绑定时刷新条目；默认值和清理路径不被顺带修改。
- 测试只控制时间输入，读取、锁、映射和过滤均使用真实实现；构建不替换生产依赖行为。

## Task 1: 回归与最小修补

**Files:** 产品 worktree 的 `src/client/vfs/metasystem/mds/dentry_cache.h`、`dentry_cache.cc`、`test/unit/client/vfs/metasystem/test_dentry_cache.cc`。

- [x] 建立真实依赖的可编译缓存测试环境，记录工具链和基线。
- [x] 先添加零 TTL、精确到期、仍新鲜/过滤、同名刷新回归。peer 仅设置时间戳，边界采样需跨秒检测。
- [x] 运行新测试，确认旧实现因零 TTL 和到期边界返回缓存而失败。
- [x] 实施读取时零值分支和严格未到期判断；不改其他缓存机制。
- [x] 运行目标测试及可用客户端完整测试；进行一次独立只读审查，修复阻断项。

## Task 2: 验证与交付

- [x] 若工具链支持完整客户端，构建独立候选二进制，在专用客户端上对照边界相关场景；不替换共享业务组件。
- [x] 保存补丁、测试输出与构建信息；明确哪些验证实际完成及其限制。
- [x] 核对原产品 main 状态和原有未提交文件哈希未改变。

## 收尾核对（2026-11-06）

完整 `test_client` 已于 11 月 4 日运行：532 PASS，包含新增 4 项 TTL 回归；独立审查无阻断项。11 月 5 日在固定工具链中完成独立候选构建及 12 项默认配置元数据复验：4 PASS / 8 FAIL；未替换共享客户端。构建来源、现场报告、清理和参数证据见 [TTL 验证记录](../../40-dentry-ttl-20261104-validation.md) 及 [现场版本对照](../../40-consistency-20261105-validation.md)。原先准备的 14 项本地包未执行，实际验证由后续独立批次完成。

恢复后重新核对原 main 分支、HEAD、完整状态和 17 个已有修改文件哈希，以及本工作树的三个补丁文件、补丁哈希和完整单测 XML，均与保存值一致。证据见 [恢复核对](../../40-dentry-ttl-20261104-reports/recovery-preservation-check-20261106.json)。本计划执行完毕，默认参数下端到端 10 秒契约未因本计划结束而视为通过。
