# writeback 重挂载后 `.owner` 读取 EIO：日志与源码定位

排查时间：2026-10-12。两次失败分别为 RunID `9961aa82e058a8ef184e11d872769837`（普通写入标记）和 `42982bd083ccb2c9bb2c05c70cbfa9cc`（标记 `fsync` 后关闭）。第二次的[测试报告](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-writeback-remount-fsync-marker-report.json)显示 rename 覆盖和 fsync 跨客户端可见性均通过，`data.remount_persistence` 在新 helper 校验 `.owner` 时返回 `EIO`。

## 直接证据

| 运行 | `.owner` inode | 新客户端请求但对象存储缺失的块 | 旧 writer 本地 stage |
| --- | ---: | --- | --- |
| 第一次 | `1129101704703823064` | `blocks/10537/10537400/10537400207_0_32` | `c0785f0d09c133a839c8b72466e9ffeb-writer/cache/.../stage/10000/blocks/10537/10537400/10537400207_0_32` |
| 第二次 | `1128160522750447618` | `blocks/10538/10538000/10538000208_0_32` | `46b421835e1fec9044a662b8694970b7-writer/cache/.../stage/10000/blocks/10538/10538000/10538000208_0_32` |

第二次旧 writer 的 `writer-before-events.json` 中，`.owner` 的 `write_sync` 返回 `Bytes=32, Errno=0`。对应的本地 stage 文件在旧 writer 停止后仍存在。新 writer 日志 `dingo-client.info.log.20261012-140251.2417055` 第 529–574 行反复记录 `AsyncGetObject fail`、`object not found 8/8`，最后 `file_reader` 对 inode `1128160522750447618` 的 `[0-32)` 请求报 `IoError: data block read failed: NotFound`。第一次新 writer 日志 `dingo-client.info.log.20261012-135241.2411147` 第 520–545 行有相同链条，只有块号不同。

第二次旧 writer 的 `cache_dir` 为 `.../46b421835e1fec9044a662b8694970b7-writer/cache`；重启后新 writer 使用 `.../46b421835e1fec9044a662b8694970b7-r1-writer/cache`。旧 stage 文件没有被新客户端加载。已部署客户端版本为 `main-f018b8dc2`；本地源码检出的 HEAD 为 `fe4384a0b4`，下述相关文件在两者之间没有差异。

## 代码路径

1. `src/client/vfs/data/slice/slice_writer.cc` 的 `SubmitBlockUpload()` 在 `vfs_data_writeback=true` 时设置 `req.write_back=true`；`src/client/vfs/blockstore/block_store_impl.cc` 把它转为 `PutOption.stage=true`。
2. `src/blockcache/tier/tier_cache.cc` 的 `TierCache::Put()` 在本地 stage 成功后直接返回；`src/blockcache/block/local_cache.cc` 的 `LocalCache::Put()` 将块写入 stage 并加入后台 uploader 队列。因此 `fsync` 调用的 writer flush 可以在对象存储上传完成前成功返回。此处的 `fsync` 成功语义是本地 stage 完成，不能据此断言远端对象已持久化。
3. `src/blockcache/block/uploader.cc` 的 `Uploader::Shutdown()` 设置 `running_=false` 并 `queue_.clear()`，不会等待队列里的所有 stage 块上传；stage 文件留在原缓存目录。`src/blockcache/store/disk_cache_loader.cc` 能在启动时扫描**当前缓存目录**的 stage 文件并重新入队。
4. 测试框架 `internal/environment/session.go` 重启时将 SessionID 改为 `-r1`；`internal/executor/control_linux.go` 以 SessionID 和角色创建新的工作目录与 `cache_dir`。新客户端因此没有加载旧目录的待上传块。元数据已引用该块，而新客户端又没有本地副本，最终从对象存储读取失败并返回 `EIO`。

## 结论与处理方向

可以定位的直接原因是：**writeback 已确认到旧客户端本地 stage、尚未上传的块，在测试框架切换到新缓存目录后失去可达性**。这解释了两次复现及“payload 可读、`.owner` 不可读”的差异。它不能单独证明对象存储自身丢失已成功上传的数据，也不能据此认定 DingoFS 的 `fsync` 语义实现错误。

已在 `40-dingostore-v13` 将测试目标拆开：验证“客户端重启后恢复本地待上传 stage”时，安全复用该 writer 的缓存目录并观察 stage 清零；验证“远端持久性”时，先确认 stage 排空，再切换到全新缓存目录。两项均在 40 集群[实测通过](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-writeback-split-v13-validation.md)。此前 `data.remount_persistence` 在 writeback 配置下混合了这两个目标，`v12` 失败报告仍保留为负例。两个旧失败实例及其 stage 文件继续保留，避免破坏历史故障材料。
