# 40 集群跨客户端 rename 后旧路径仍可 stat

## 现象

`40-dingostore-v14` 的 `consistency-baseline` 运行中，writer 的访问日志记录 `2026-10-12 15:32:18.336` 将 `old` 改为 `new` 并返回 `OK`。reader 此后目录列表均为 `[new]`，新路径内容和属性正确，但报告中 88 轮旧路径 `stat` 一直返回存在，直到 10.011 秒窗口结束仍未收敛。[运行报告](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-close-to-open-v14-report.json)记录了每轮观察；reader 访问日志中的旧路径 `lookup: OK` 从 15:32:19.449 持续到 15:32:27.717，约每秒出现一次。该组的两个 Managed 客户端均正常停止，无清理错误。

reader 本次启动日志实际参数为 FUSE 属性和目录项 TTL 各 1 秒、VFS dentry 与 inode 属性 TTL 各 10 秒。`cache_store=disk`、`enable_cache=false`、`enable_stage=false` 只关闭了数据缓存，未关闭元数据缓存。旧[元数据缓存隔离实验](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-metadata-cache-isolation-validation.md)已证明：仅关闭 FUSE 缓存仍失败；FUSE 和两项 VFS TTL 全关闭后通过。

## 单变量对照

使用同一个 `meta.rename_visibility` 场景、同一文件系统和独立 Managed 双客户端，只调整 reader 的一项 VFS TTL。两次 FUSE TTL 均为 0、readdir 缓存关闭；writer 配置不变。

两次 reader 启动日志分别确认实际值为 `dentry=0/inode=10` 与 `dentry=10/inode=0`，FUSE 属性及目录项 TTL 均为 0；不是仅依据临时 YAML 推断配置已生效。

| Reader VFS dentry TTL | Reader VFS inode 属性 TTL | 结果 | 旧路径消失时间 |
| --- | --- | --- | --- |
| 0 秒 | 10 秒 | [PASS](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-rename-dentry-off-inode-on-report.json) | 第 9 轮，约 0.955 秒 |
| 10 秒 | 0 秒 | [PASS](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-rename-dentry-on-inode-off-report.json) | 首轮，约 0.026 秒 |

这两次组状态均为 `Closed`，没有执行或清理错误。结合此前“两项均为 10 秒时失败、两项均为 0 秒时通过”的对照，复现条件是 reader 的 dentry 和 inode 属性缓存**同时**允许旧绑定进入 `Lookup` 快路径。

## 源码路径与判断

DingoFS [MDSMetaSystem::Lookup](/mnt/disk3/sun-ai/dingofs/src/client/vfs/metasystem/mds/metasystem.cc:539) 先查 dentry 缓存，命中后取 inode 缓存；只有 inode 缺失或属性不新鲜才调用 MDS `Lookup`。写端 [Rename](/mnt/disk3/sun-ai/dingofs/src/client/vfs/metasystem/mds/metasystem.cc:1655) 只清理本客户端的旧、新 dentry，独立 reader 没有相应的失效通知。[DentryCache::Get](/mnt/disk3/sun-ai/dingofs/src/client/vfs/metasystem/mds/dentry_cache.cc:47) 使用秒级时间戳和 `<= last_fresh + TTL` 判断命中；[Inode::IsAttrFresh](/mnt/disk3/sun-ai/dingofs/src/client/vfs/metasystem/mds/inode_cache.cc:147) 用 inode 属性 TTL 判断新鲜度。因此配置为 10 秒时，旧绑定可覆盖本测试的 10 秒收敛窗口；即使 dentry TTL 为 0，秒级且含等号的判定也可能在当前秒内短暂命中，与 0.955 秒对照结果一致。

**结论：**框架按 YAML 契约正确报告失败；这是当前客户端配置和缓存机制下可重复的跨客户端旧路径可见性。保留 `consistency-baseline` 的 10 秒严格断言，不通过放宽窗口或关闭缓存使该基线变绿。关闭元数据缓存的专门组继续提供排除缓存影响的对照。后续若要修产品，需要在 DingoFS 客户端侧确定跨客户端失效、缓存校验或 TTL 语义的目标，再单独修改与验证。

## 当前模式矩阵复核（2026-10-16）

[当前 `dual-client-all` 报告](40-current-mode-matrix-20261016-reports/suite-dual-client-all.json)的 `dual-baseline` 使用 `cache-mode-no-cache` 作为 writer 和 reader Profile。该 Profile 的 `cache_store=none`、`enable_cache=false` 只约束数据缓存，没有设置 FUSE 或 VFS 元数据缓存参数。运行时 `reader-observed.json` 中实际值为：FUSE 属性 TTL 1 秒、目录项 TTL 1 秒、readdir 缓存开启、VFS dentry TTL 10 秒、inode 属性 TTL 10 秒。报告的 `effective_profiles` 中，这些元数据字段也均未被 Profile 覆盖。

本轮 `meta.rename_visibility` 的最后一次观察在改名后约 10.012 秒：目录列表已经是 `[new]`，新路径内容正确，旧路径 `stat` 仍返回存在。`dual-baseline` 还有 5 个命名空间用例因旧路径或删除路径持续可见而 FAIL；同组数据读写用例通过。三个元数据隔离场景中的 `meta.negative_dentry_rename_publish` 均 PASS，它们的读端实测参数分别为 `dentry=0/inode=10`、`dentry=10/inode=0`、以及 FUSE 属性/目录项 TTL 均为 0 且 readdir 缓存关闭。三个隔离场景还使用了不同的数据缓存 Profile，因此只能作为元数据缓存影响的支持证据；上文针对 `meta.rename_visibility` 的单变量实验提供更直接的因果对照。

本轮再次确认：`cache-mode-no-cache` 不是“关闭所有缓存”；`dual-baseline` 的 10 秒严格断言会暴露默认元数据 TTL 下的跨客户端旧路径可见性。此处不修改基线配置或延长收敛窗口。若要求默认配置在 10 秒内收敛，修复点属于 DingoFS 客户端的跨客户端元数据失效或缓存校验机制；该客户端源码不在本项目中。

## 对应构建版本的复验（2026-11-04）

[当前版本复验](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-metadata-concurrency-20261104-validation.md) 将核对源码固定到客户端版本标识对应的 `f018b8dc2f5c25f078d18ed21d179840edc708cf`，避免使用本地另一提交的 HEAD。六项元数据场景分别在默认、仅 reader dentry TTL=0、仅 reader inode 属性 TTL=0 下运行两轮，FUSE 和数据缓存参数保持一致，启动实测也只发现目标字段变化。

默认两轮为 1 PASS / 11 FAIL；两个单变量配置合计 24 次全部 PASS，阶段观测 elapsed 的最大值分别约 1.211 秒、1.199 秒。create-publish 默认第一轮失败、第二轮约 9.108 秒通过，再次显示 10 秒契约边界附近的跨次变化。版本匹配的 Lookup 缓存快路径、当前客户端 Rename 失效行为与这些结果相互支持；默认参数回归和原始失败保持不变。
