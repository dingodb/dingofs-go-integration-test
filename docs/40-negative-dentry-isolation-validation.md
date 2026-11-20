# 40 集群删除可见性延迟：元数据缓存参数隔离（2026-10-10）

三组各运行两次，六次均 PASS。仅关闭读端 VFS inode 属性 TTL 后，删除在首次观察约 2 ms 即可见；仅关闭 dentry TTL 后约 1.02 秒可见；仅关闭 FUSE 元数据缓存仍需约 9.08–9.84 秒。结果支持将此前约 9.2 秒的延迟缩小到 VFS 元数据缓存相关路径，其中 inode 属性缓存是本场景最有效的单参数对照。

## 配置与结果

使用 [专用配置](../configs/.legacy/40-negative-dentry-isolation.yaml)，在 `10.220.32.40` 以 `dingofs` 用户运行 `meta.negative_dentry_rename_publish`。文件系统 `dingofs-main-auto`，MDS `10.220.32.42:26900`，客户端为 `/home/dingofs/.dingo/components/dingo-client/main/dingo-client`。沿用上轮测试程序，SHA-256 为 `294c7fb5c32ff45956b2fc1927018d327417e49ea60a40face432f9bb6b10b11`。

数据量、seed、用例步骤、写端参数均保持一致。每次使用两个新建独立 Managed 挂载，64 KiB 确定性数据，10 秒 `bounded-convergence` 窗口，不使用远程缓存组。未更改已有业务客户端或服务端配置。

| 读端配置 | FUSE attr/entry TTL / readdir | VFS dentry / inode TTL | 第一轮发布 / 删除 | 第二轮发布 / 删除 | 两轮结果 |
| --- | --- | --- | --- | --- | --- |
| 仅关闭 dentry TTL | 1 / 1 / true | 0 / 10 | 21.878 ms / 1.022907 s | 22.695 ms / 1.022212 s | PASS / PASS |
| 仅关闭 inode 属性 TTL | 1 / 1 / true | 10 / 0 | 24.263 ms / 1.992 ms | 24.829 ms / 2.166 ms | PASS / PASS |
| 仅关闭 FUSE 元数据缓存 | 0 / 0 / false | 10 / 10 | 31.246 ms / 9.083895 s | 30.116 ms / 9.844044 s | PASS / PASS |

两轮发布检查均首次观察通过。dentry-off 删除检查均第 11 次通过；inode-off 均首次通过；FUSE-off 分别第 89 次、第 97 次通过。所有用例均通过 15 项必要检查并完整校验 65,536 字节。

第一轮 RunID `aefb8ae8fbda5e9b241ac7af0b69930f`：[报告](40-negative-dentry-isolation-report.json)。第二轮 RunID `379c7b337f7dbd322db8973a35f9377c`：[重复报告](40-negative-dentry-isolation-repeat-report.json)。远端原件位于 `/home/dingofs/dingofs-test/results/<RunID>/report.json`。配置副本为 `/home/dingofs/dingofs-test/negative-publish-294c7fb5/isolation.yaml`。

## 实际参数与清理

[两轮启动参数及挂载证据](40-negative-dentry-isolation-evidence.json)由每组 writer/reader 的 `*-observed.json` 与资源日志提取；参数范围为启动日志观察。两轮对应组的实际参数相同。写端均为 FUSE `1/1/true`、VFS `10/10`；读端仅按表中所示改变目标参数。所有角色数据缓存均为 disk、enable_cache=false、enable_stage=false、cache_group 为空、vfs_data_writeback=false。

三组预检均 READY；六个组均 Closed，PrepareCount/CloseCount 各为 1，无执行或清理错误。资源日志确认各组两端都是同一文件系统的独立 fuse.dingofs 挂载。全部十二个专用客户端 PID 已不存在，系统挂载表中六个 Session 均无挂载残留。

## 判断与边界

与 [默认缓存基线](40-negative-dentry-publish-validation.md) 两次删除约 9.20/9.26 秒相比，inode TTL=0 的单参数对照可重复地将本场景删除可见性降至首次观察约 2 ms。仅关闭 FUSE 层不足以消除长延迟；仅关闭 dentry TTL 也有明显改善，但仍约 1 秒。

这些是配置干预下的实验结果，不能直接等同于已确定某个源码缺陷。`Exists` 检查执行的是 `Lstat`，同时涉及路径和属性查询；缓存之间可能存在交互，不能把 dentry-off 剩余约 1 秒精确归因于某个 FUSE 字段。第二轮 FUSE-off 的 9.844 秒已接近 10 秒上限，不构成稳定性余量保证。

只读检查本地参考源码时，`MDSMetaSystem::Lookup` 会在 inode 属性不新鲜时请求 MDS，`GetAttr` 也检查属性 TTL。这与实验现象相容，但尚未确认该本地源码提交与被测 main 二进制完全对应，因此仅作为后续代码追踪线索。下一步可核对客户端构建版本，再追踪跨客户端删除时 inode 属性缓存的失效及刷新路径。

本次未运行完整 close-to-open 契约，也未修改生产缓存配置或实现代码；不覆盖跨节点、并发删除、故障恢复，不能认定关闭 inode TTL 是全局最优生产配置。
