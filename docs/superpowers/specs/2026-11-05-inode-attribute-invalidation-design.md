# 截断长度与命名空间可见性后续修正

用户要求继续处理上一轮残留问题。先处理截断缩小读取旧长度，再继续 rename/delete；保留默认缓存参数、10 秒窗口与共享部署。工作基于 CTO 候选 a933ddfd 的隔离源码副本。

当前证据：普通读取返回旧的 4 MiB 长度，内容为截断后保留的 1 MiB+1 加零尾部；客户端 stat 已返回新长度。同步 Open 与 chunk 失效已通过 536 项单测和严格 CTO 8 项，但没有使内核属性缓存立即过期。

方案：当 Open 要求丢弃旧数据缓存时，在回复 Open 前通过现有 FUSE 会话发送 attributes-only inode invalidation（offset=-1）。由后续内核属性刷新获取新长度，原 keep_cache 决策继续处理页缓存。固定 libfuse 文档明确支持负 offset 只失效属性；不会触发脏页 writeback。暂不采用 direct_io 或缩短 TTL，以保留正常缓存及 mmap 行为。

通知失败不可返回虚假成功；需要释放新句柄并回复错误。会话生命周期仍由既有 worker-drain/DestroySession 顺序保护。单测使用真实 libfuse custom I/O 捕获通知协议，核对 inode、offset=-1、长度0和通知错误，现场严格验证通知位于首次读取前并不引起死锁。

使用同构建 a933ddfd 控制，重复缩小、扩展补零、截断重写追加；修补后执行同样回归、严格 CTO 和完整客户端/FUSE 测试。最后通过元数据复验继续定位旧路径失效，不能仅从截断通过推导 namespace 已修复。所有失败、参数快照与资源清理必须保留。

## Namespace 子阶段：快照源时间

真实 RPC 回归已复现：从过期目录快照流出的旧名字会因 Put 写入当前时间而重新命中 dentry，Lookup 甚至不再访问已返回 NotFound 的 MDS。先修复这个已证实缺陷：缓存按源观测时间计龄，ReadDir 用 LastFetchTimeNs，预热用请求开始时间；保留原秒级 TTL 判定，加纳秒观测序以防旧快照覆盖较新绑定。既有三参 Put 保留默认当前观测时间，不改变 TTL0 和原精确到期语义。

该子阶段不声称保证所有 namespace 10 秒；完成同源对照后，若仍有链路预算问题，继续区分 FUSE 与 VFS 缓存剩余有效期，不用降低默认值掩盖。
