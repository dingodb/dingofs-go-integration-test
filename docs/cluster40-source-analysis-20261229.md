# 40-dingofs 跨端旧读与缓存路径定位

2026 年 12 月 29 日，承接[夜间三轮全量和五轮专项](cluster40-overnight-20261229.md)。本次 10:09:04 至 10:57:17 完成 121 项次定向对照，各段计时合计 46 分 57 秒，释放 148/148 个挂载，确认环境空闲。最值得优先处理的是 **写端完成覆盖后，另一个挂载重新打开同一个文件，一次完整读取拼出了两个版本**。对照仅改变临时挂载参数，未修改公共配置、在役程序或产品仓库。正式结果沿用原判定。

## 1. 覆盖重开可稳定复现混合内容

写端先发布 4 MiB 的 0x35。读端打开后先读 64 KiB 并保留句柄，写端把同一路径完整覆盖为 4 MiB 的 0xca。读端关闭旧句柄，重新打开后按 64 KiB 分段读到 EOF。重开校验期间写端没有再修改文件。这验证的是发布后重开可见性，不能由此推断单次 read 系统调用的原子性，或持久化介质发生损坏。

| 重开前的旧句柄操作 | 夜间 8 次重开 | 本次默认配置 3 次重开 | 单独设置 keep_cache=false 两次 |
|---|---|---|---|
| 只预读 64 KiB，`data.overwrite_reopen_visibility` | 8 次混合 | 3 次混合 | 2 次完整新版 |
| 还通过旧句柄读完整文件，`data.write_during_read_consistency` | 8 次完整旧版 | 3 次完整旧版 | 2 次完整新版 |

**已确认缺陷 YFXM31-45442** 对应表中第二行。写端覆盖并关闭后，读端通过旧句柄读完文件，关闭并重新打开仍读到完整旧版。[用例](../internal/cases/definitions/data/write_during_read_consistency.yaml)仅将旧句柄的内容记为诊断信息，失败发生在新句柄的 `verify-v2/reopen-content` 检查。第一行的混读作为关联现象单独复测。

[夜间摘要复核](generated/cluster40-source-20261229-prior.csv)使用原用例已有的内容分类和 SHA-256。[本次重开记录](generated/cluster40-source-20261229-reopen.csv)按 instance ID → 读端用例目录 inode → payload inode → 第二次 open 的 fh 关联 FUSE 操作，在同一挂载内核对 release 和读取范围。表中空的最小读取偏移表示未记录到返回正字节数的 FUSE read。

- 11 次混合读取的全文摘要均与 **[0, 131072) 为旧版，[131072, 4194304) 为新版** 的预期拼接内容相同。新版本报告还从原始字节直接统计出一次版本切换。对应的旧版字节数为 131,072，新版为 4,063,232。
- 以 `97d46d73` 为例，混合读取的重开句柄 46 保留页缓存，31 次 FUSE read 的最小偏移为 131,072。另一个用例的重开句柄 33 同样保留页缓存，没有正长度 FUSE read，用户态读回完整旧版。两项关掉保留后均从偏移 0 发起读取，内容正确。预读请求 64 KiB 与实际缓存范围 128 KiB 有区别。
- 本次 3 个默认和 2 个关闭保留的读端进程日志都确认开启 `FUSE_CAP_AUTO_INVAL_DATA`。产品历史文档 `docs/issues/multi_client_ inconsistency.md` 提到的强制启用 `FUSE_CAP_WRITEBACK_CACHE` 在当前集群版本的 `src/client/fuse/fuse_op.cc:103–104` 已注释。不能照搬那份历史分析。

**优先排查打开时的页缓存失效时机。** `src/client/fuse/fuse_op.cc:611–621` 将客户端返回的 keep_cache 传给内核。`src/client/vfs/metasystem/mds/metasystem.cc:787–815` 命中本地 inode 时先发起 AsyncOpen，随即根据本地 mtime 与内核 mtime 记录决定是否清除缓存。这个判断可能早于远端新属性到达。旧前缀、同区间缺少 FUSE 读请求和单参数对照都支持该方向。还没有直接采集这两个 mtime 在判断当刻的值，无法断定唯一根因。

建议在复现时记录同一 inode 的旧 mtime、内核记录、异步 Open 完成时间及结果版本。若产品要求跨端关闭后首次重开必见新版，应在向内核返回允许复用缓存前验证版本，或在无法确认时禁用该次复用。需同时覆盖不变文件、同长度覆盖、缩短、重命名以及本地未刷写数据。全局关闭 keep_cache 的性能及语义影响尚未评估。

## 2. 分层参数对照

每列为一次 11 项串行实测，使用相同的主机角色、派生数据种子、用例定义、契约和操作规模。每个批次峰值均为 1 组、1 用例，保留用例内部并发。仅参数对照改变挂载设置。P 为通过，F 为断言失败，I 为证据不足。

| 用例 | base1 | page1 | fuse1 | vfs1 | meta1 | mix2 | all1 | all2 |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| data.write_during_read_consistency | F | P | P | P | F | P | P | P |
| data.overwrite_reopen_visibility | F | P | P | P | P | P | P | P |
| data.truncate_open_fd_visibility | F | F | F | P | P | P | P | P |
| meta.cross_parent_subtree | F | F | F | P | P | P | P | P |
| meta.parallel_create_unlink | F | F | F | P | P | P | P | P |
| meta.parallel_rename | F | F | F | F | P | P | P | P |
| meta.cross_parent_replace_read | F | F | F | P | P | P | P | P |
| data.overwrite_read_race | F | P | P | F | P | P | P | P |
| data.shrink_read_race | F | F | P | F | P | P | P | P |
| data.replace_held_updates | F | F | P | F | P | P | P | P |
| data.recreate_held_updates | F | F | P | F | P | P | P | P |
| 通过数 | 0 | 3 | 6 | 6 | 10 | 11 | 11 | 11 |

| 列名 | 相对默认配置的变化 |
|---|---|
| base1 | 基线。保留页缓存，FUSE 属性与目录项各 1 秒，允许目录读取缓存，VFS inode、dentry 及 chunk 各 10 秒 |
| page1 | 仅 `fuse_enable_keep_cache=false` |
| fuse1 | `fuse_attr_cache_timeout_s=0`、`fuse_entry_cache_timeout_s=0`、`fuse_enable_readdir_cache=false` |
| vfs1 | `vfs_meta_inode_attr_ttl_s=0`、`vfs_meta_dentry_cache_ttl_s=0` |
| meta1 | fuse1 和 vfs1 |
| mix2 | meta1 和 page1 |
| all1、all2 | mix2 再设置 `vfs_meta_chunk_fresh_time_s=0` |

完整组合 all1 和 all2 各通过 11/11。保留 chunk 新鲜期的 mix2 也有一次 11/11，现有样本没有证明必须改变 chunk 配置。单独关闭页缓存保留只通过 3/11，两个覆盖重开用例另在 page2 再次通过，原句柄截断在 page1、page2 都失败。FUSE 与 VFS 两个单层实验各通过 6/11，但通过项不同。两者一起调整的 meta1 通过 10/11，仍有一个重开用例读到完整旧版。

上述结果说明这些失败对缓存配置敏感。对照没有改变正式基线，不应据此把原有 FAIL 转成 PASS。若要承诺跨端立即可见，需要明确分别对首次打开、旧句柄和目录查询提供什么保证，再决定由产品落实失效策略还是为不同契约建立独立验收配置。只测试全关缓存会遗漏本次稳定复现的混合读取。

不能把置零理解为立即清空所有缓存。`src/utils/time.h:53` 取整秒，`src/client/vfs/metasystem/mds/inode_cache.cc:148` 用严格大于判断新鲜度，而 `dentry_cache.cc:54–55` 和 `chunk.cc:805–807` 在等于过期秒数时仍可命中。Dentry 命中还受 inode 属性新鲜度约束，见 `metasystem.cc:547–563`。读块缓存仅为多条读取路径之一。框架 [NewCacheBoundary](../internal/cases/observation_contract.go#L65) 在专门的缓存到期场景已经对目录项和读块加一秒。普通最终一致性、文件句柄、首次重开和原子性仍各按原契约执行，没有通过延长等待改变结论。

### 后续复核：原句柄截断与 inode TTL

`data.truncate_open_fd_visibility` 的旧契约要求立即可见。[当时的 FUSE 记录](generated/cluster40-truncate-held-20261229.csv)显示写端已将同一 inode 截断至 3 字节，读端在 TTL 内仍返回 8 字节。按确认的语义，TTL 内允许看到旧值，此前失败归为测试判定过早。历史数据保留原结果。

修正后的[用例](../internal/cases/definitions/data/truncate_open_fd_visibility.yaml)使用读端 `vfs_meta_inode_attr_ttl_s`。写端截断成功后开始计时，期间保留原句柄，不提前读、不重开。到期只读一次并执行一次 `fstat`，分别检查内容为 `abc` 和长度为 3。根据集群提交 `1c98d6ee1` 的 `src/client/vfs/metasystem/mds/inode_cache.cc:147–150`，当前时间等于过期时间时 inode 属性已经过期。

[40 集群专项复测](generated/cluster40-truncate-inode-ttl-20261229.csv)中，读端 TTL 为 10 秒的两轮均通过。另一次只把读端 inode TTL 设为 0，立即检查也通过。三轮均以客户端启动参数为准，6 个挂载全部释放。本次仅复测原句柄截断，不改变覆盖后重开混读等其他场景的判定。

## 3. 其他稳定失败

后续[14 项跨端可见性复核](cluster40-ttl-review-20261229.md)按失败步骤拆分了历史结果。尤其是 `meta.rename_unlink_race`，8 次中有 7 次失败于终态可见性，另 1 次改名和删除都返回成功。已从客户端日志确认后者的 MDS 删除请求返回了 `ENOT_FOUND`，需单独跟踪客户端返回值。

[逐项映射](generated/cluster40-source-20261229-summary.csv)对应上轮 40 个执行项，保留正式结果。25 个稳定失败中有 18 个跨端可见性或句柄项目，本次在改变配置后逐项验证。6 个分层读项目与 1 个归档项目沿用此前的独立实验，追加源码和日志复核。

**覆盖改名 6 项。** rename 轮只调整 FUSE 和 VFS 元数据参数，保留 keep_cache 和原来各自的数据缓存策略。无缓存、本地读、本地回写、共享远端、隔离远端和严格模式各执行一次，6/6 通过。上轮稳定失败的阶段是发布边界的最终版本校验。建议在同一个热路径上同时记录旧名与新名的 parent、inode、Lookup 来源和失效时间，区分与上一节同 inode 等长覆盖的情形。

**元数据矩阵 2 项。** 两个读端原本已将 VFS inode TTL 设为 0。[用例等待规则](../internal/cases/observation_contract.go#L98)在覆盖与截断后使用 inode TTL，因而在此配置下立即检查，FUSE 属性与目录项仍可各保留 1 秒。原失败是覆盖后内容不符。各次只调整读端参数，得到以下结果。

| 读端变化 | 共享远端 | 本地回写 |
|---|---|---|
| metapage，仅关闭 keep_cache | 覆盖通过，截断 stat 失败 | 覆盖通过，截断 stat 失败 |
| metaattr，仅把 FUSE 属性缓存时间设为 0 | 通过 | 通过 |
| metaentry，仅把 FUSE 目录项缓存时间设为 0 | 通过 | 通过 |
| metafuse，同时关闭 FUSE 两个超时和目录读取缓存 | 通过 | 通过 |

每格仅一次。两条单参数路径都可以促使内核重新获取元数据，无法判定其中一条是唯一原因。这两项同时考察了内核缓存和 VFS，不能单凭当前配置名归因为 VFS inode TTL 失效。建议保留立即读取的端到端要求，另将 FUSE 缓存条件写入 VFS 专项结果。

**其余三个稳定失败与两个间歇项。** remainbase 沿用原配置，remain 在对应客户端配置上应用 all2 的七个参数。两轮均串行。删除与打开竞态、改名与删除竞态、回写改名保留句柄三项从失败变为通过。硬链接改名 `data.held_alias_rename` 两轮均通过，本次没有复现，仍保留上轮结论。`meta.swap_layered` 两轮都在 warm/first 失败，同一读取窗口远端 4,096 B、本地命中 0 B、对象 GET 4,096 B、本地填充 4,096 B。此处后续校验没有执行。该签名与下述六项相近，未对它单独关闭预取。

**分层缓存 6 项。** [先前六项预取开关对照](generated/cluster40-20261229-layer-control.csv)记录了旧断言下的失败。[专项复测](cluster40-layered-cache-20261229.md)使用新断言，另行记录。更正此前的源码引用，集群提交中客户端 `src/client/vfs/blockstore/block_store_impl.cc` 使用 `blockcache`。在 `src/blockcache/tier/tier_cache.cc:145–185`，远端 Get 成功后直接返回，预取优先走本地层。`src/client/vfs/components/prefetch_manager.cc:112–131` 的预取包含当前块。`src/blockcache/block/local_cache.cc:169–178` 和 `src/blockcache/block/retriever.cc:105–148` 说明预取可以另行访问对象存储并填充本地。额外回源仍值得做性能评估。

**历史时间戳 1 项。** `metadata.tar_backup_restore` 解压后未保留历史 mtime，关联已知缺陷 YFXM31-45439。[两次实验的操作时间线](generated/cluster40-source-20261229-mtime.csv)与[最终 stat](generated/cluster40-20261229-mtime.csv)显示，未先同步时两次 setattr 分别早于 write_slice 18 ms 和 12 ms。同步后再设置的两次立即查询仍错误，后续查询正确。关闭后再设置始终正确。

- 客户端 `src/client/vfs/vfs_impl.cc:320–333` 和 `src/client/vfs/metasystem/mds/metasystem.cc:1439–1467` 在改长度时先刷写，仅改 mtime 时不经过同样的前置刷写。`chunk.cc:354–359` 记录最后写入时间，`metasystem.cc:1971–1980` 在存在最后写入长度时将其与返回的 mtime 取最大值。这可以解释显式设置历史时间后立即读回错误。
- MDS `src/mds/filesystem/store_operation.cc:1353` 写入指定时间，但其后执行的 `UpsertChunkOperation:1543–1549` 在更新 chunk 时会把 mtime 提至至少本次操作时间。文件长度已有保障时，客户端 `metasystem.cc:1703–1708` 会跳过额外的 FlushFile。因此上轮列出的 MDS FlushFile 是候选路径，现有证据更支持先查延后到达的切片写入。还需 MDS 事务日志确认提交顺序。
- 建议为显式设置历史时间建立与此前写入的顺序保证，修正客户端合并旧写入时间的规则，并验证真正后发的并发写仍能正常推进时间。两次试验都在独立普通文件上复现，无需 tar 或硬链接。

**间歇性目录统计。** 版本差异涉及 Rename 中的元数据处理，但 `src/mds/filesystem/filesystem.cc:2394–2410` 对跨父目录操作仍分别派发源减与目标加。`src/mds/statistics/dir_stat_manager.cc:34–62,145–189,244–305` 含异步入队、查询时合并未落盘增量、缺失时按扫描值建档和压缩增量。对照源目录严格扫描为空而维护值有 1 个文件的证据，应按同一目录 inode 关联派发、入队、扫描切点、flush 和 compact。当前证据不足以区分丢增量和重复计数。

## 4. 复核与交付

- 引用产品源码均按 DingoFS 产品仓库 中的集群提交 `1c98d6ee1` 取行号。本地 `main` 为 `c00590ef4`，领先 15 个提交。对照两版源码，关键的 FUSE open、TTL 判定、分层 Get 和预取分支仍在。未部署本地 HEAD，不能把集群实测当成本地 HEAD 的回归结果。
- 测试框架基于夜间快照 v4。v5 运行程序仅增强 [混合版本证据](../internal/cases/held_fd_semantics.go)、[测试](../internal/cases/held_fd_semantics_test.go)和[报告详情](../internal/report/portal/app.js)。按字节记录两个版本的独占字节数、首个偏移、共同字节数及切换次数。两个版本相同的位置不推断归属。对照试验没有改变通过条件。已在浏览器打开 v5 真实失败详情核验展示。
- [执行明细](generated/cluster40-source-20261229-results.csv)包含状态、原因、耗时、种子、实例 ID 和运行 ID。[客户端实际参数](generated/cluster40-source-20261229-flags.csv)来自按本次进程 PID 核对的启动日志。[执行时间和资源回收](generated/cluster40-source-20261229-times.csv)按批次入口计时。各组的场景 ID 可能因配置变化不同，按用例、角色、参数和种子复核。
- 离线核验通过 Go 全包、cases 和 report 测试、定向竞态测试、前端语法检查和质量门禁。第一次全包执行中，3 个本地测试受外部 SSH 目录文件变量影响。已修复[模拟发布测试](../internal/cli/development_test.go)与[两项配置测试](../internal/config/coordination_test.go)的环境隔离，带相同外部变量重复 3 次和全包回归均通过。实际登录逻辑未改。测试使用 5cf5713 加本任务文件的独立快照，未纳入共享工作区的其他并行开发改动。原始报告及筛选后的挂载日志保留在本机 `output/overnight40-20261228/` 下的 `srcdiag*`、`srcreplay*`、`source-evidence/` 目录。
