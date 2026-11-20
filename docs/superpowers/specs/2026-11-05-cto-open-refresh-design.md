# 预热后覆盖的 close-to-open 修正

用户在现场验收后要求继续，按已说明的优先顺序定位并修复重新打开的缓存刷新。保持默认 TTL、FUSE 缓存配置、测试首轮判定与共享部署不变。

已有证据：四种模式的新建通过，预热后 v2 覆盖均读到 v1。MDSMetaSystem::Open 在缓存命中时发起 AsyncOpen 后返回，用旧 inode mtime 决定 keep_cache；刷新和首次读之间缺少完成屏障。

方案选择：在既有 DoOpen 路径完成远端元数据与 chunk 刷新后再返回 Open，并依据刷新后的 inode 决定 keep_cache。与全局关闭缓存相比，此方案保留配置；与后台刷新后通知相比，它直接约束首次读取的先后关系。代价为每次打开增加远端请求时延。用户要求继续修复，此处将具体实现作为工程判断，不重复请求授权。

先仅修正 Open 刷新顺序，保留已有同步路径的错误清理。若同构建现场试验表明 VFS reader buffer 仍旧，再根据该单变量试验补充失效传播。旧 fd、并发待提交写入、MDS 故障时不得返回虚假成功，需要回归和审查。

使用独立 /tmp 源码副本；产品原 main 与先前 TTL 证据不修改。以先前 TTL-only 候选为同源控制，固定 Debug -g1 -O0 与镜像摘要，对照严格 CTO 8 项；增补缓存命中且刷新失败的回归，跑完整 test_client，并执行核心数据回归。现场仅使用本轮独立客户端，结束审计进程、挂载、端口与共享二进制。

本任务不承诺一并修复 rename/delete 的全部 10 秒失败；额外现象继续保留。

审查后的边界补充：DoOpen 成功返回的 chunk 预取可能不完整。非 O_TRUNC 打开会删除 inode 对应的 warmup 只读 chunk 缓存，并将共享 ChunkSet 的读取完成标记失效，再合并远端返回的 chunks；保留 staged/committing 切片和 flush checkpoint。真实 RPC 回归已在同步刷新版本上证明遗漏 chunk 仍返回旧版本，修补后需通过。
