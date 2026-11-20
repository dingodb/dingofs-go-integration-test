# 截断长度与目录快照失效修补（2026-11-05）

本轮按用户“继续处理”先修复截断缩小后的旧长度，再继续 rename/delete 诊断。独立源码位于 `/tmp/dingofs-invalidation-20261105-t6he0led/worktree`，父版本为上一轮 CTO 候选 `a933ddfd...`。未替换共享客户端或修改默认缓存参数。

## 截断修补

访问日志证实：截断后的重新打开已要求丢弃数据缓存，客户端在偏移 1048576 的 read 仅返回 1 字节；框架仍读到旧的 4 MiB 长度，尾部全零。新版本在该 Open 回复前发送 FUSE attributes-only invalidation（offset=-1），让内核刷新属性；保留原 keep_cache 决策、正常缓存、direct_io 与 mmap 行为。通知失败会释放尚未返回的句柄并回复错误。

真实 libfuse custom I/O 测试捕获 INIT 和失效通知协议，检查 inode、offset=-1、length=0、传输失败和缺少 session。该通知不请求页缓存失效，避免引入页写回等待。独立审查未发现 Critical/Important；回调层 notification-before-reply 与 release-on-failure 的独立覆盖仍列为 Minor。

| 验证 | 已确认结果 |
| --- | --- |
| 控制首次启动 | MDS41 心跳超时，9 INCONCLUSIVE，历史清理超时保留 |
| 控制恢复后重试 | 三轮 6 PASS / 3 FAIL，三次截断缩小均失败 |
| 截断候选 | 相同三轮 9 PASS |
| 严格 CTO 回归 | 8 PASS |
| 完整客户端单测 | 536 PASS |
| 既有 FUSE 升级测试 | 16 PASS |
| 新 FUSE 协议测试 | 3 PASS |
| 元数据对照 | 截断候选 12 FAIL，未宣称 rename/delete 已解决 |

截断候选 SHA256 为 `85c8d8a91744622b3dd539d81308f7a57520a8af7aa8f233947f3265cfc4d825`。控制为同一工具链的父版本 `a933ddfd7b8695a73c02735e7f472df829c80f677cc30f4969ede74994e4866b`。所有现场用例保留 10 秒判定和默认 TTL。

## 目录快照修补进度

真实 RPC 回归已复现：一个超过 dentry TTL 的目录快照被再次读取后，旧实现重新以“现在”为时间写入 dentry，后续 Lookup 从缓存错误返回成功，未访问已经返回 NotFound 的 MDS。

修补让缓存保留源观测时间：ReadDir 使用目录批次的 LastFetchTimeNs，预热使用本次 RPC 开始时间，延迟的旧快照不能覆盖更新的绑定。保留原秒级 TTL 过期边界，纳秒观测序用于同秒快照排序，不降低默认 TTL。此阶段完整客户端 539 PASS。

审查进一步指出，下一页 Fetch 在 RPC 前更新 LastFetchTimeNs，失败后却保留旧批次，仍可能使旧快照重新变新。新增回归已 RED：失败取下一页后回读旧页，时间被错误更新。现已将时间发布移到成功替换批次之后，并增加同秒相差 1ns 的顺序测试；复审 Critical/Important 为 0。最终完整客户端 541 项单测通过，16 项既有 FUSE 升级和 3 项协议测试也通过。最终二进制 SHA256 为 `8c413e54bf1b9a3bd329fc0a03bc7bce0b4aea1a3214b5d237e0b3a2ede2f80b`；现场复验结果：元数据 3 PASS / 9 FAIL，截断三轮 9 PASS，严格 CTO 四种缓存模式 8 PASS。保留 10 秒窗口和默认 TTL，不将单测通过等同于元数据问题已全部解决。

## 环境及保留记录

初次控制组中客户端到 `10.220.32.41:26900` 的 Heartbeat 多次连接超时，helper 握手超时，框架隔离三组并记录一个停止超时。随后审计已确认进程、挂载、端口和活跃身份为空，HTTP /vars 恢复 200，使用新的 suite/run ID 重试并保留初始结果。用户确认该服务应在线，故本轮只读排查，没有操作共享 MDS 服务。

构建使用此前固定 Eureka 镜像摘要、Debug `-g1 -O0` 与真实 SDK。Git 元数据不可用时版本字符串可能为 detached/unknown，来源以输入和源码哈希、补丁及二进制 SHA256 为准。本阶段共 76 个实例，其中初始环境故障 9 INCONCLUSIVE，恢复后实际执行 67 个。有效运行的 21 个组关闭，初始 3 个隔离组历史记录保留；43 个受跟踪客户端身份均已退出，最终自有进程、挂载与测试端口为空，共享三个挂载保留。完整补丁、源码清单、单测 XML、现场报告与清理审计见 [证据目录](40-invalidation-20261105-reports/)，汇总见 [结果 CSV](40-invalidation-20261105-results.csv)。

后续诊断确认另一处寿命叠加：下层缓存即将到期时，FUSE 回复仍授予完整 1 秒缓存，导致部分 rename/delete 在 10 秒契约外才收敛。下一阶段将传递属性和名字绑定各自的源到期时间，在回包时裁剪剩余有效期。
