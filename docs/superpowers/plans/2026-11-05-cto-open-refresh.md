# CTO Open Refresh Implementation Plan

> Execute inline with superpowers:executing-plans; review the complete patch once before completion.

**Goal:** 首次重新打开读取到已发布版本，不降低缓存 TTL。

**Architecture:** 复用 DoOpen 完成刷新屏障及错误清理，再决定缓存保留。

**Tech Stack:** DingoFS C++、固定 Eureka 镜像、Go 验收器。

**Spec:** ../specs/2026-11-05-cto-open-refresh-design.md

## Constraints and review

隔离源码，默认缓存参数不变；控制与候选基于同一 TTL-only 源码和构建参数。关注并发 fd、dirty chunk、旧异步 Close、RPC 失败清理和读缓冲失效。

- [x] 复制独立源码并记录前态；启动同源控制严格 CTO 8 项。
- [x] 补 cached Open 刷新失败不能返回成功的测试，运行观察 RED（返回成功并遗留句柄）。
- [x] 单独修正刷新完成顺序，目标 GREEN，完整 test_client 533 PASS。
- [x] 同步刷新候选严格 CTO 8 PASS；遗漏 chunk 的真实 RPC 回归 RED 后补失效；最终候选目标 4 PASS、完整 536 PASS、严格 CTO 8 PASS。
- [x] 同步刷新核心数据回归 3 PASS/2 个既有截断 FAIL；完整补丁经审查与一次修正后 Critical/Important 均为 0；最终二进制回归继续。
- [x] 归档源码补丁、构建与现场证据，46 实例完整，16 组关闭、32 客户端身份不活跃；共享二进制与原挂载不变；截断缩小及元数据 8 FAIL 保留。

Ruling: 采用与之前 TTL-only 候选相同 Debug 构建，控制与同步刷新候选只差 Open 完成屏障。控制 4 PASS/4 FAIL；同步刷新 8 PASS。

Ruling: 单次完整补丁审查指出 Open 预取有上限，保留旧句柄时未预取 chunk 的完成标记可能继续命中。扩充真实 Open RPC 单测，覆盖成功刷新、待提交写入/回滚检查点和已有句柄；先观察断言 RED，再补失效，最终候选重新验收。

最终源码目标回归 4 PASS；完整 test_client 536 PASS，24.038 秒。候选 SHA256 a933ddfd7b8695a73c02735e7f472df829c80f677cc30f4969ede74994e4866b。远端实际编译两文件哈希与本地补丁一致。原产品 17 个前态文件哈希全部保持。

最终现场：CTO 8 PASS；核心数据 4 PASS/1 FAIL；元数据两轮 4 PASS/8 FAIL。总体一致性未全部通过，详见 docs/40-cto-open-20261105-validation.md。
