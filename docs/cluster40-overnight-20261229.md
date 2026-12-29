# 40-dingofs 夜间全量回归与并发干扰验证

后续的[源码定位与 121 项次集群对照](cluster40-source-analysis-20261229.md)确认了覆盖重开时的混合版本读取，并补充了归档时间戳的切片写入顺序。本文保留夜间原始判定。

2026 年 12 月 28 日至 29 日，北京时间。**三轮完整全量均执行完毕，仍未达到全绿。** 两种已注入的假成功都被拦截。框架的种子传输、磁盘水位首次采样和分层缓存等待异常已修复并实测。三轮均通过 343 项，均失败 27 项，均无法判定 5 项，另有 8 项结果发生变化。剩余 8 项仅观察、7 项能力阻塞。

[逐项问题与复测结果](generated/cluster40-20261229-issues.csv)覆盖 40 个执行项、36 个用例 ID。按来源、套件、用例、配置及场景 ID 关联记录，保留重复来源和原始失败。清单按 25 项八次均失败、7 项间歇失败、6 项前提未稳定满足、2 项已修复排序。可按 `serial_failures` 筛选串行仍会复现的项目。[完整矩阵](generated/cluster40-20261229-matrix.csv)和[所有未通过记录](generated/cluster40-20261229-nonpass.csv)分别保留每轮结论和对应错误。

## 全量计时

| 完整轮与构建 | 开始 | 结束 | 用时 | 通过 | 失败 | 无法判定 | 观察 | 阻塞 |
|---|---|---|---:|---:|---:|---:|---:|---:|
| round2 · v2 | 12-28 20:36:51 | 12-28 23:51:13 | 3:14:22 | 346 | 31 | 6 | 8 | 7 |
| round3 · v2 | 12-28 23:51:17 | 12-29 03:09:33 | 3:18:16 | 347 | 31 | 5 | 8 | 7 |
| round4 · v4 | 12-29 04:49:44 | 12-29 08:02:05 | 3:12:21 | 346 | 31 | 6 | 8 | 7 |

三个完整轮累计 **9:44:59**，平均约 **3:15:00**。按每轮 full.start 至 full.end 的墙钟时间统计，包含四队列间的切换。首个中断轮、专项、干扰实验、编译和恢复耗时均另计。[分阶段起止时间与编号](generated/cluster40-20261229-timing.csv)和[1,173 条实际执行耗时](generated/cluster40-20261229-executions.csv)可核对。并行执行的单例耗时不能直接加总。另附[中断轮已启动的 136 项](generated/cluster40-20261229-interrupted.csv)。

每轮按 `configs/runs/full.yaml` 的 398 项清单执行，含 390 个唯一场景。383 项必测对应 375 个唯一场景。客户端 117 项、文件 77 项、联合 21 项、专项 183 项。每轮实际执行 391 项，包含观察项。三个完整轮逐项核对原报告，均无执行器 ERROR、未决项、取消或跳过。每轮 28 份底层报告，峰值 4 组，373 个客户端窗口，18 个缓存会话，47 对同挂载并行窗口重叠。三轮合计 973/973 个挂载已释放，各阶段前后环境锁均为空闲。

## 失败集合稳定性

| 专项与构建 | 开始 | 结束 | 用时 | 项数 | 通过 | 失败 | 无法判定 | 峰值组 / 用例 | 挂载释放 |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| reproA · v3 | 12-29 03:09:35 | 12-29 03:34:55 | 0:25:20 | 39 | 4 | 29 | 6 | 2 / 1 | 55/55 |
| reproB · v4 | 12-29 04:24:43 | 12-29 04:49:41 | 0:24:58 | 39 | 2 | 31 | 6 | 2 / 1 | 55/55 |
| reproC · v4 | 12-29 08:02:16 | 12-29 08:26:27 | 0:24:11 | 40 | 4 | 30 | 6 | 2 / 1 | 58/58 |
| reproD · v4 | 12-29 08:26:27 | 12-29 08:53:22 | 0:26:55 | 40 | 6 | 28 | 6 | 1 / 1 | 58/58 |
| reproE · v4 | 12-29 08:53:26 | 12-29 09:20:22 | 0:26:56 | 40 | 4 | 30 | 6 | 1 / 1 | 58/58 |

A、B 取前两轮完整全量中曾失败或无法判定的 39 项。第三轮新增 `data.held_alias_rename`，C 起复测全部 40 项，含已修复的两项水位。A 至 C 沿用套件并发限制。D 起显式关闭组间和用例间并行，保留用例内部的并发操作、真实角色和故障前提。核对计划中的场景 ID、用例契约、配置、路由、声明种子以及实际并发峰值。缩小选择范围后重新分组，资源隔离可更严格，配置绝对路径和组 ID 可能改变派生载荷。串行对照用于区分跨用例并行影响，无法单独排除缓存残留或集群背景活动。

各格依次为 **失败 / 无法判定 / 通过**，按同一组 40 项统计。专项明细见[逐次结果、错误和耗时](generated/cluster40-20261229-retests.csv)及[轮次汇总](generated/cluster40-20261229-waves.csv)。

| 问题分类 | 项数 | 最终全量 | reproD | reproE |
|---|---:|---:|---:|---:|
| 元数据更新后内容 | 2 | 2 / 0 / 0 | 2 / 0 / 0 | 2 / 0 / 0 |
| 分层读路径 | 7 | 7 / 0 / 0 | 7 / 0 / 0 | 7 / 0 / 0 |
| 归档时间戳 | 1 | 1 / 0 / 0 | 1 / 0 / 0 | 1 / 0 / 0 |
| 待回放前置条件 | 3 | 0 / 3 / 0 | 0 / 3 / 0 | 0 / 3 / 0 |
| 权限测试身份 | 3 | 0 / 3 / 0 | 0 / 3 / 0 | 0 / 3 / 0 |
| 监控首次采样 | 2 | 0 / 0 / 2 | 0 / 0 / 2 | 0 / 0 / 2 |
| 目录统计增量 | 1 | 0 / 0 / 1 | 0 / 0 / 1 | 1 / 0 / 0 |
| 覆盖改名后旧读 | 6 | 6 / 0 / 0 | 6 / 0 / 0 | 6 / 0 / 0 |
| 跨端内容与句柄 | 9 | 9 / 0 / 0 | 8 / 0 / 1 | 8 / 0 / 1 |
| 跨端目录与路径可见性 | 6 | 6 / 0 / 0 | 4 / 0 / 2 | 5 / 0 / 1 |

**优先排查 25 个八次均失败的执行项。** 三轮完整全量加五轮专项，这批问题每次都复现。它们包括 6 项覆盖改名、6 项内容与句柄、4 项目录和路径、2 项元数据变更后内容、6 项分层读取、1 项归档时间戳。建议客户端团队先查这 18 项跨端可见性与句柄问题，缓存团队确认 6 项联合读路径的产品承诺，元数据团队跟进历史时间覆盖和间歇性目录统计。八次失败代表当前断言下可稳定复现，仍需按各自承诺确认产品缺陷。

五轮专项共执行 198 项次，墙钟合计 2:08:20，释放 284/284 个挂载。两轮串行分别失败 28 和 30 项，其中 28 项两轮都失败。第三轮完整全量 31 个失败项里，除 `data.held_alias_rename`、`meta.cross_parent_replace_read`、`meta.cross_parent_subtree` 外，其余 28 项都在两轮串行中失败。`data.held_alias_rename` 的那次全量失败没有与任何其他用例窗口重叠。两项磁盘水位在修复后的一轮完整全量和五轮专项中各通过 6 次。

### 跨目录改名的额外交替对照

`meta.cross_parent_subtree` 在 A、B、C 都失败，在 D、E 都通过。为检验调度影响，09:22:48 至 09:43:25 追加 8 轮，每轮 5 项。按原调度、串行、串行、原调度、串行、原调度、原调度、串行的顺序执行。各角色的主机、客户端构建、工作负载种子、前序用例及同组执行顺序一致，释放 64/64 个挂载。详见[窗口、耗时、运行编号和原始错误](generated/cluster40-20261229-cross.csv)，其中 cross 开头的记录对应这 8 轮，另附 A 至 E 对应批次作对照。

| 执行项 | 原调度失败次数 | 串行失败次数 | 实际观察 |
|---|---:|---:|---|
| meta.cross_parent_subtree | 3/4 | 4/4 | 原调度中有两次和权限用例窗口重叠，均失败。另两次未重叠，一次通过、一次失败 |
| meta.cross_parent_replace_read | 2/4 | 3/4 | 八次均无其他用例窗口重叠 |
| meta.parallel_create_unlink | 4/4 | 4/4 | 删除后旧路径仍可读 |
| meta.parallel_rename | 4/4 | 4/4 | 两端都能看到应消失的旧名 |
| metadata.denied_mutations | 0/4 | 0/4 | 八次均因读端身份无法判定 |

例如 `crossS1` 的热端 10 秒后仍列出 left/tree，对 left/tree/item 还能读取 4,096 B。另一项替换后也能从旧路径 from/item-0 读取 4,096 B。两种跨目录失败均可在单组、单用例时复现。当前样本无法判定并发对发生概率的影响。

## 并发干扰如何验证

用同一个 64 KiB 远程直读用例做了四次真实挂载实验。反例仅编译进独立诊断程序，正式全量使用原断言。详见[干扰注入明细](generated/cluster40-20261229-gate.csv)。

| 操作 | VFS 与远程各自增量 | 初步判定 | 最终判定 |
|---|---:|---|---|
| 原路径基线 | 65,536 B | PASS | PASS |
| 同目录换成内容、长度完全相同的另一个文件 | 65,536 B | PASS | INCONCLUSIVE，读取路径无法归属 |
| 计量窗口内并发直读另一个文件 | 131,072 B | INCONCLUSIVE | INCONCLUSIVE，超过本例请求量 |
| 撤掉注入，恢复原路径 | 65,536 B | PASS | PASS |

基线和恢复实验的客户端对象存储 GET 增量为零。第一次反例说明仅看计数和内容仍会误判。现在校验目标路径、直读句柄和操作记录，并把 VFS、缓存、回源等增量与本例请求量核对。不同实例使用按组和用例派生的独立载荷。敏感步骤在同挂载互斥，跨组还核验资源租约。实现见 [read_attribution.go](../internal/evidence/read_attribution.go)、[isolation.go](../internal/evidence/isolation.go) 和 [read_meter.go](../internal/cachepath/read_meter.go)。

并行实测 `da0967a3` 的读取套件 33/33 通过，用时 5 分 57.173 秒，峰值 3 组。观察到 11 对同挂载 `fs.smoke` 和 `data.overwrite` 的用例窗口重叠。核对完整轮时按每份运行报告检查调度、窗口时间、实例与工作负载种子。同挂载重叠的均为允许并行的不同实例，未发现互斥用例重叠。重叠数按窗口对统计，不能代表系统调用次数。无客户端的缓存节点测试单列。详见[全量隔离与回收统计](generated/cluster40-20261229-isolation.csv)。

上述实测覆盖了同内容错路径和额外并发读两种假成功，以及本次运行的资源重叠。无法据此证明任意外部流量、调度或计数抵消都不会造成误判。

## 修复与回归

1. **大种子传输。** 12 月 28 日 19:56:35 至 20:35:39 的 `round1` 在文件队列中断。136 项已启动，其中 126 PASS、9 FAIL、1 ERROR。该队列余下 58 项未执行，后两队列未启动。原 `io_pattern_write` 把无符号种子 `16509069718181499045` 放入有符号 Offset，在发送前被拒绝。v2 改用完整 [Seed 字段](../internal/executor/supervisor_linux.go)，[协议](../internal/executor/protocol.go) 升到 28，构建号 r26，拒绝新旧 helper 混用。[测试](../internal/executor/io_matrix_integration_test.go)覆盖零、高位和最大值。保留原配置路径及原种子另跑两轮，`59a821e7`、`418a1f86` 的块大小矩阵每轮校验 88,215,552 B，随机顺序矩阵每轮 20,971,520 B，两项均通过。
2. **磁盘水位过早取样。** 5% 在前两轮完整全量都失败，10% 在第二轮完整全量失败。初值 0 可能早于第一次后台采样。DingoFS 的 `src/cache/local/disk_cache_manager.cc:95,116,280–331` 先初始化，约每秒检查一次。v3 [水位断言](../internal/cases/cache_disk_threshold.go)给首次置位最多三个启动周期，再隔一周期复核，回落即失败。同步核验实际水位、停止缓存和 stage 日志。专项 A 的 5% 与 B 的 10% 均捕获 0 → 1 → 1，日志分别显示 95.22/90.00、90.22/90.00，stage 分别为 Y、N。
3. **没有填充信号时误报执行异常。** 关闭预取的诊断中曾出现 3 FAIL、1 ERROR、2 BLOCKED。v4 [waitPeerDiskFill](../internal/cases/peer_cache.go) 最多等待 15 秒，期间只采计数。若计数未增长，仍执行一次带内容和路径检查的热读。取消、采样错误和计数器重置继续生效。重跑 `4f425bae` 后六项均执行到真实断言，均未命中本地缓存。
4. **离线配套。** 调整集成测试的预期载荷、挂载和生存期模拟，修正测试超时及写入内容验证。最终快照的 Go 全包测试、executor/cachegroup/cases/evidence/runner 定向竞态测试及 `tools/check_regression_quality.py` 均通过。门禁核对 240 个用例、2,028 个检查项并执行 15 个具名反例。离线通过只说明框架检查通过。

第一次中断和关闭预取诊断分别触发隔离。核对控制器已退出、挂载 5/5 和 3/3 已释放、相关缓存会话已关闭，并在三台主机检查对应进程、挂载及端口后，仅按本次运行号 `a478617a…`、`fa3b33ba…` 恢复。原始异常和阻塞记录保留在本地。未修改在役客户端、MDS 或公共集群配置。

## 剩余问题定位

以下源文件位置均按集群构建对应的 DingoFS 提交 `1c98d6ee1` 核对。观察到的违反断言行为、推测的实现原因、待确认的产品承诺分开处理。

### 1. 跨端发布、目录视图及文件句柄

- **覆盖改名。** `meta.rename_overwrite_atomicity` 的写端完成 200 次替换，读端仍读到此前的完整版本。首个中断轮中，按 1 MiB 全文摘要反查，local-read 为第 188 版，no-cache.stage-on 为第 199 版。此处失败在[发布边界最终版本校验](../internal/cases/rename_overwrite_atomicity.go#L222)，这些样本没有证明读到了撕裂内容。另有远端缓存和严格模式的同类失败。
- **目录和路径。** `meta.parallel_create_unlink` 中，对应当消失的 left-0，stat 成功，仍能读取 4,096 B。这里的 stat=0 是 [errno 为 0](../internal/cases/namespace_mutations.go#L48)。跨父目录替换后在旧路径 from/item-0 也能读取 4,096 B。完整轮 round2 的 `meta.cross_parent_subtree` 在约定 10 秒后热端失败、冷端通过。`meta.unlink_open_race` 写端通过、读端失败。`meta.rename_unlink_race` 并发操作组合合法，最终状态检查失败。入口见 [namespace_parallel.go](../internal/cases/namespace_parallel.go) 和 [namespace_mutations.go](../internal/cases/namespace_mutations.go)。
- **内容及句柄。** `data.truncate_open_fd_visibility` 预期 3 B、实读 8 B。覆盖重开出现 4 MiB 等长但首字节不同。round4 的覆盖竞态重开首字节预期 0x31、实读 0x1d，替换后保留句柄更新预期 0x10、实读 0x28，重建后更新预期 0xc0、实读 0xef。round2 的覆盖、缩短竞态和删除重建保留句柄用例中，参与端失败、独立观察端通过。两个关闭特定 VFS 缓存的 `meta.remote_metadata_matrix` 组合均出现 4,096 B 等长内容不符。应区分原句柄语义与新句柄首读。入口见 [held_fd_semantics.go](../internal/cases/held_fd_semantics.go)、[generation_matrix.go](../internal/cases/generation_matrix.go) 和 [normal_publish_cases.go](../internal/cases/normal_publish_cases.go)。
- **新增的硬链接改名失败。** round4 的 `data.held_alias_rename` 在 `4044e4a1` 下，三端都读到 8,192 B 的 survivor，预读端 client2 对已删除的 object-0 执行 stat 仍成功，client1 与 client3 均返回 ENOENT。同轮 `data.shrink_read_race` 参与端重开读到 4,096 B，第三端读到预期的 1,057 B。核查 [data_transitions.go](../internal/cases/data_transitions.go#L126) 的逐端校验和实测操作序列。
- **延迟对照。** 另取 15 项，保留原判定。其中 13 项数据或路径初判失败，约 2 秒后 7 项符合，约 12 秒后 13 项均符合。另 1 项初判通过、1 项为目录统计。见[逐项时间与版本](generated/cluster40-20261229-delay.csv)。追加读取本身也可能触发刷新。该实验支持可见性滞后，无法唯一归因到某层缓存，也没有把首次失败改成通过。

产品源码 `src/client/fuse/fuse_op.cc:156`、`src/client/vfs/client_session.cc:594` 和 `src/common/options/client.cc:47,76–80` 涉及 FUSE 入口缓存和 VFS dentry/inode 缓存，默认时间分别可达 1 秒和 10 秒。关闭数据缓存仍可能保留元数据缓存。建议首先在相同版本追踪写端发布、读端内核查找、VFS 元数据版本和失效通知。严格首次重开与等待 10 秒的最终一致性需分开验收。

### 2. 分层缓存读路径

后续已处理这 6 项的冷读断言，见[专项复测和块级核对](cluster40-layered-cache-20261229.md)。下表和全量统计保留当时的原始结果。

[六项预取对照](generated/cluster40-20261229-layer-control.csv)使用实际客户端启动参数区分两组。首次仅改模板的试验运行时仍为 1，按默认组记录。显式设置 `integration.client.conf.vfs_prefetch_blocks=0` 后再次核实进程日志。

| 配置与读取 | 单次 VFS | 远端命中流量 | 本地命中 | 客户端对象 GET | 本地填充 |
|---|---:|---:|---:|---:|---:|
| 默认 1，冷读 | 65,536 | 65,536 | 0 | 65,536 | 65,536 |
| 关闭 0，冷读 | 65,536 | 65,536 | 0 | 0 | 0 |
| 关闭 0，热读 | 65,536 | 65,536 | 0 | 0 | 0 |

单位均为字节。默认组远端 miss 为 0，同时有同一对象的异步 GET。关闭预取消除了客户端回源，但热读仍访问远端。源码 `src/client/vfs/data/reader/file_reader.cc:840–846`、`src/client/vfs/components/prefetch_manager.cc:112–131`、`src/blockcache/tier/tier_cache.cc:145–185`、`src/blockcache/block/retriever.cc:105–148` 显示预取覆盖当前块，本地填充可走存储读取。应确认远端命中后是否承诺无需再次回源即可填充本地。夜间执行时按冷读零回源和热读本地命中判定。`meta.swap_layered` 另有预热阶段波动，未纳入这六项参数对照。

### 3. 目录统计和归档时间

- **改名后的源目录统计。** [断言](../internal/cases/control_semantics.go#L310)在修复操作前验证源、目标双边。round2 和 round3 在 10 秒内各得到 29 组样本，两边同时报 1 个文件、1,024 B。独立诊断 `2da96b44` 对源目录严格遍历得到 0 个文件、目录自身 1 个、0 B，约 22 秒时维护统计仍为 1 个文件、1,024 B。优先核查 MDS 跨目录 rename 的源侧扣减、异步增量合并及落盘顺序，位置在 `src/mds/filesystem/filesystem.cc:2394–2404` 与 `src/mds/statistics/dir_stat_manager.cc:34–64,145,244`。
- **归档恢复 mtime。** [本地源文件](../tools/rsync_incremental.py#L74)指定 1700000000 秒，经 tar 解包恢复后得到 1798465271 秒。round2 写端 inode `1127993396981953500` 于 21:41:11.649 写入 16 B，.658 的 setattr(mtime) 返回 OK 但时间已为 1798465271649059967 ns，.924 flush 完成，.930 创建硬链接时为 1798465271921210355 ns。优先核查客户端 `src/client/vfs/metasystem/mds/metasystem.cc:1980` 对最后写入时间取最大值，以及 MDS `src/mds/filesystem/store_operation.cc:1984` 刷盘时再取当前时间。相同文件中 link 路径主要更新 ctime、链接数及父目录。

[独立 mtime 最小对照](generated/cluster40-20261229-mtime.csv)中，另建三个无硬链接的普通文件，每个写入相同的 16 B，再以不同顺序设置同一历史时间。三种顺序在本机文件系统均通过。两轮真实挂载得到相同结果，且原 tar 清单依旧失败。

| 操作顺序 | 设置后立即查 | 关闭并完成设置后查 | 三组操作结束后再查 |
|---|---|---|---|
| write → futime → close | 不符 | 不符 | 不符 |
| write → fsync → futime → close | 不符 | 不符 | 符合 |
| write → close → utime | 符合 | 符合 | 符合 |

这里的 futime 代表 Python 的 `os.utime(fd, ns=...)`。每次比较纳秒值，初次查询分别用 fstat 或 stat，后续均用路径 stat。由此可以在无 tar、无硬链接和无并发邻居的情况下复现。设置时间与关闭的先后顺序会改变结果，具体修改点仍需结合客户端和 MDS 链路核实。

### 4. 环境和前置条件

- **权限三项。** 默认远端登录身份与文件所有者相同，拒绝访问的前提不成立。使用已有的不同非 root 账号，写读分别采用 UID 1003 和 1006，临时使用校验过摘要的同一客户端。访问撤销、拒绝变更、目录权限切换在 `026578a0` 和 `db5b3983` 均 3/3 通过，耗时 3:43.910 和 3:36.097，每轮释放 6/6 挂载。临时程序已移除。正式矩阵仍保留原判定，建议配置稳定的独立读端身份。
- **回写三项。** 普通后缀下两项本地回写在交接前可能已经上传，远端重启用例也可能在故障前没有待回放数据。未触发目标条件的轮次均保留 INCONCLUSIVE。同名限速和积压配置在三轮完整全量均通过，不能替代原配置。见 [stale_stage.go](../internal/cases/stale_stage.go)、[remount.go](../internal/runner/remount.go) 和 [joint_diagnostics.go](../internal/cases/joint_diagnostics.go)。
- **能力与观察。** 5 项 quota、1 项 warmup、1 项 trash 在当前环境未具备执行条件。配额命令只接受整 GiB，测试需 KiB 级限额。预热缺少结构化完成计数，回收站只能按小时桶恢复。8 项观察来自两个崩溃诊断各四个配置。两类均未计入 PASS。

## 复核范围和原始资料

- 真实环境为 `40-dingofs`，使用该环境配置的测试文件系统和 MDS。客户端和缓存构建为 `main-1c98d6ee1`，MDS 报告 `main-1c98d6e`。框架从 `5cf5713` 加本任务文件单独构建，排除共享工作区中并行开发的其他故障场景等改动。v2 跑两轮完整全量，包含最终三项修复的 v4 跑一轮完整全量，另有多轮专项。结果不代表 v4 已连续通过三轮全量。
- 本次用 [cluster40_fast.py](../tools/cluster40_fast.py) 核验并拆分清单。矩阵 SHA-256 为 `43ab4ade205a47d9880adc3e6ab350ebaa359387e17269c3728e6b95aadf75f5`。v4 runner SHA-256 为 `6a30ed8f46d18210471e386403f94d8ca6ebc829dac92181db556e402c1b4322`。工作负载种子按十进制文本读取，避免表格软件丢失 64 位精度。
- 本机原始目录为 `output/overnight40-20261228/`。完整轮在 `src/output/full-matrix/roundN/`。按执行明细的 run_id、instance_id 查找 `output/runs/<run_id>/<instance_id>-result.json` 和对应各端事件。专项回归可从 `output/regressions/<id>/report.json` 的 attempts 定位子报告。复测位于各 `repro*/ordinary` 和 `repro*/worker` 目录。原始目录还保留 `source.v4.sha256`、`verified.log`、`prefetch0/worker/flags.log`、`noprefetch3/worker/flags.log`、`tar-access.log`、`recover1.log` 和 `recover2.log`。这些原始资料仅保留在本机。
