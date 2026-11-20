# Inode Attribute Invalidation Implementation Plan

> Execute inline with superpowers:executing-plans; use one complete patch review and verify all stated outcomes.

**Goal:** 截断缩小后首次普通读取遵守新长度，随后继续元数据失效诊断。

**Spec:** ../specs/2026-11-05-inode-attribute-invalidation-design.md

**Architecture:** 保留同步 Open 与默认 TTL；在丢弃旧数据缓存的 Open 回复前，只失效内核 inode 属性。

**Tech Stack:** C++、真实 libfuse、固定 Eureka 工具链、Go 现场测试器。

## Constraints

产品原 main、上一候选源码与共享客户端不修改；新源码在 /tmp 副本，远端使用已有隔离构建目录。通知不包含页缓存失效，避免写回路径阻塞。

- [x] 核对读日志与 libfuse 语义；恢复后的控制三轮6 PASS/3 FAIL（3次缩小FAIL），初次MDS41故障9INCONCLUSIVE保留。
- [x] 实现 attributes-only 通知及失败清理；真实FUSE协议3 PASS。
- [x] 截断候选536客户端+16升级+3协议测试全部PASS；候选85c8d8a9构建完成。
- [x] 截断候选三轮9 PASS，严格CTO8 PASS；FUSE补丁审查Critical/Important0，回调级错误清理专项覆盖列为Minor。
- [x] 对 rename/delete 验证目录快照根因，修复并复验：最终3 PASS/9 FAIL；另一个跨层寿命根因转入独立计划。
- [x] 归档补丁、构建、运行与清理证据，保留初始环境故障及所有失败。

Namespace 第一层：过期目录快照重新准入导致Lookup未访问MDS，真实RPC RED1FAIL。修复按观测源时间计龄及快照先后序，完整539客户端PASS。审查发现取下一页失败也会覆盖LastFetchTime而保留旧列表，失败后回读旧页的RED已确认并修复，最终541客户端+16升级+3协议PASS。现场最终截断9/9、CTO8/8，元数据3/12；元数据尚未全部修复。
