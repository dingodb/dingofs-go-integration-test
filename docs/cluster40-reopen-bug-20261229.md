# DingoFS 覆盖写关闭后，另一挂载立即重开读到旧前缀和新后缀

**建议按高优先级客户端数据一致性缺陷跟踪。** 40-dingofs 集群版本 `main-1c98d6ee1 [local]`，用例 [data.overwrite_reopen_visibility](../internal/cases/definitions/data/overwrite_reopen_visibility.yaml)。默认页缓存保留策略下 11/11 复现。

## 复现

两台主机挂载同一文件系统，使用 [dual.no-cache.stage-off](../configs/profiles/topologies/dual-client.yaml#L5)。[客户端配置](../configs/profiles/clients/local.yaml#L20)关闭本地数据缓存、暂存及写回，不接入远程缓存组。读端仍保留内核页缓存，FUSE 属性和目录项超时各 1 秒，VFS inode、dentry、chunk 新鲜期各 10 秒。见[实际进程参数](generated/cluster40-source-20261229-flags.csv)。

1. A 写入 4 MiB 的 0x35 并关闭。
2. B 打开文件，读取并核对前 64 KiB，保留句柄。
3. A 在同一路径覆盖为 4 MiB 的 0xca，成功关闭。此后不再写入。
4. B 关闭旧句柄，立即重开同一路径，通过新句柄从偏移 0 按 64 KiB 分段读到 EOF。

**预期**　按用例的立即重开要求，全文为 0xca。即使产品允许短时间返回完整旧版本，也应单独评估新旧内容拼接风险。

**实际**　长度正确。前 131072 字节为 0x35，余下 4063232 字节为 0xca。11 次全文摘要相同。读端完成重开的步骤比写端完成覆盖的步骤晚 2.948–3.692 毫秒。应用层关闭均成功，写端没有单独调用 fsync。本实验无法判定单次 read 的快照语义或后端持久化损坏。

## 证据和定位

- [13 次调用顺序与摘要](generated/cluster40-reopen-order-20261229.csv)覆盖 11 次基线与两次单参数对照。三个带 FUSE 跟踪的基线中，新句柄均保留页缓存，返回数据的 FUSE read 最小偏移为 131072，与旧前缀精确吻合。见[FUSE 记录](generated/cluster40-source-20261229-reopen.csv)。
- 单独设置 `fuse_enable_keep_cache=false` 后，2/2 重开从偏移 0 发起 FUSE 读取，均得到完整新版。
- [已确认缺陷 YFXM31-45442](cluster40-source-analysis-20261229.md) 对应 `data.write_during_read_consistency`。写端覆盖并关闭后，读端用旧句柄读完再重开，默认配置下 11/11 读到完整旧版。本文的部分预读混读与该缺陷关联跟踪，是否同一根因仍待验证。
- 核对集群提交的 `src/client/fuse/fuse_op.cc:611–623` 和 `src/client/vfs/metasystem/mds/metasystem.cc:791–815`。命中本地 inode 时，客户端先提交异步 Open，再依据本地 mtime 与记录的内核 mtime 决定是否清除页缓存。若远端版本尚未返回，旧页可能被保留，未缓存范围随后读到新版。需采集决定时的两个 mtime、远端版本和异步完成时序，才能确认具体原因。
- 验证修复时保留默认参数，同时覆盖部分预读、完整预读、未预读、未修改文件、等长覆盖和缩短。分开记录首次重开及过期后重开，不能用后一次正确读取替代第一次结果。
