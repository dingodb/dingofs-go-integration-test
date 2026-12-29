# 缓存机制专项补测方案

2026-12-29 · 前两阶段已完成。对照 `auto/dingofs-integration-test/testcases/client_test_cases/verify_client/cache/` 下全部 19 份 YAML，结合当前工作区、[迁移清单](../client-test-migration/cases.csv)和 40 环境的离线计划。前两阶段均已在 40 环境定向实跑。

**已新增 7 条用例，增强 1 条写时填充用例。** 第一阶段覆盖同端热缓存变更，第二阶段覆盖本地和独占远程缓存过期及重新填充。下一步是 014 的双目录实际分布。原 19 条按迁移建议分为 10 条复用、7 条补强、2 条新增。补强项中需要连续执行新步骤的场景也独立报告。

## 实施前的覆盖边界

| 参考目录 | 数量 | 当前能证明什么 | 建议 |
|---|---:|---|---|
| mode | 11 | [read-path](../../configs/suites/cache/read-path.yaml) 的 10 个机制 Case 匹配 11 个 Profile 组合，远程写回复用同一个 Case | 保留组合，重点加强 010 的首次读取与填充量，其他模式补齐关键计数和多块样本 |
| consistency | 5 | [invalidation](../../configs/suites/cache/invalidation.yaml) 的 16 项验证跨客户端刷新、复用与路径隔离。[本地连续读](../../internal/cases/definitions/cache/local_disk_read.yaml)在热读后结束 | 补同一个客户端读热、修改、立即重开直读的 5 项 |
| expiry | 2 | [cache-expiry](../../configs/suites/consistency/cache-expiry.yaml) 查 Inode、Dentry 和 Chunk 可见性。[eviction](../../configs/suites/cache/eviction.yaml) 查容量压力。分层清本地后走远端 | 补纯本地和隔离远端数据块的过期、回源、回填、再命中 |
| disk_distribution | 1 | [capacity / integration](../../configs/suites/cache/capacity.yaml) 4 项均无客户端挂载。[实现](../../internal/cases/cache_disk_topology.go)检查目录配置、比例和可选状态 | 补单成员、双目录、真实写入后的占用增量分布 |

[cache/all](../../configs/runs/cache/all.yaml) 选择通用可见性、关闭重开和文件 I/O 对照。建议独立编排机制专项，避免用通用矩阵的组合数衡量机制覆盖。离线展开 read-path 的 33 项中，22 项是 `fs.smoke` 和 `data.overwrite`，其余 11 项才是模式专项。

## 第一阶段 · P1 本地热缓存 5 项

### 同一挂载的热缓存变更

[专项 Suite](../../configs/suites/cache/local-invalidation.yaml) 使用 `single.local-read.stage-on`，显式核对实际挂载为本地磁盘读缓存、开启 stage、关闭写回、远程组为空。5 个 Case 共用[一个 Go 工作流](../../internal/cases/local_hot.go)，每项单独报告。下表编号省略 `TC-CLIENT-CACHE-CONSISTENCY-`，ID 统一加 `cache.` 前缀。

| 编号 | ID | 输入与操作 | 首次重开必须满足 |
|---|---|---|---|
| 001 | local_hot_overwrite | 8 MiB v1 等长覆盖为 v2，各块内容不同 | 长度不变，所有字节属于 v2，排除按长度误判 |
| 002 | local_hot_append | 6 MiB v1 追加 2 MiB | 原前缀逐字节保留，新增尾部准确，EOF 在 8 MiB |
| 003 | local_hot_truncate | 8 MiB 缩至 3 MiB | 精确保留原前缀，大小为 3 MiB，在新 EOF 读取无旧尾 |
| 004 | local_hot_unlink_recreate | 删除 6 MiB 文件，确认 ENOENT，原名重建 4 MiB v2 | 原名只读到 v2，旧尾部不可见 |
| 005 | local_hot_rename_recreate | 6 MiB 的 A 改名为 B，确认 A 消失、B 保留 v1，再重建 A 为 4 MiB v2 | A 读 v2，再读 B 仍为 v1，校验两条路径互不污染 |

1. 每项用独立路径和可重放的种子生成版本。写入并关闭 v1 后直接读两次。第一读校验对象 GET 和本地填充，第二读证明本地加载覆盖目标数据，两次远程读取均为零。保留每个阶段的内容、长度和计数快照。
2. 保持同一进程、挂载和缓存目录，变更前不清缓存。修改成功关闭后立即重新打开直读，不等待 TTL，不用重试或第二次成功覆盖首次结果。追加、截短允许复用未变部分，无需强制整个文件重新回源。
3. 再读验证稳定性，区分读到旧数据和缓存路径异常。增加反例测试，至少覆盖预热未命中、首读旧版但复读正确、前缀正确而旧尾残留、两路径串读。

### 40 环境验收记录

2026-12-29，客户端 `main-1c98d6ee1`。运行 `97d29b592f81ae79cde1dd5e4c897231` 的 5 项均通过，耗时 81.486 秒。报告审计复核了 5 项通过结论，确认资源已回收。首次运行只包含这 5 个本地读场景。按最终 Profile 复测的运行 `d5ebcf9b6b55c7cf1f359dc522bdb921` 也通过全部 5 项，耗时 77.722 秒。按[复跑说明](../../configs/suites/cache/README.md#同端热缓存一致性)指定 Profile 可限定相同范围。

| 操作 | 变更前本地加载 | 变更后首次直读的本地加载 | 该次对象 GET | 复读本地加载 |
|---|---:|---:|---:|---:|
| 等长覆盖 | 8192 | 0 | 8256 | 8192 |
| 追加 | 6144 | 6144 | 2048 | 8192 |
| 截短 | 8192 | 3072 | 0 | 3072 |
| 删除重建 | 6144 | 0 | 4160 | 4096 |
| 改名后原名重建 | 6144 | 0 | 4160 | 4096 |

表中数值均为 KiB，取自各 Case 的 `joint_phases`。变更前热读、变更后复读均无对象 GET，所有读阶段远程加载为零。改名后的新路径在重建前后都读到原版 6 MiB。对象 GET 统计窗口内的实际传输量，可大于用户读请求，表中数据仅供诊断。内容仍按预期字节和 EOF 精确校验。

## 第二阶段 · 数据块过期与写时填充

[过期专项](../../configs/suites/cache/expiry.yaml)按拓扑分别执行 012 和 013。两项进入 Full 和 Release，日常回归不增加动态参数变更。010 继续沿用 [fill-policy](../../configs/suites/cache/fill-policy.yaml) 的 integration 和 smoke 入口。

| 旧编号 | Go Case | 关键判据 |
|---|---|---|
| 012 | `cache.local_expire_refill` | 同一受管挂载写入 8 MiB，冷读填充、热读命中。过期后首次直读必须回源并重新填充，末次直读全部本地命中，四次读均无远程加载 |
| 010 | `cache.joint_remote_fill_write_read` | 单成员写入 16 MiB，首次直读前只采指标，不预读。30 秒内成员磁盘占用增量须超过 10 MiB。首读和复读在客户端及成员均命中、无未命中，成员 GET 请求和字节均为零 |
| 013 | `cache.joint_remote_expire_refill` | 先验证 010 的写填充与首读。独占成员过期后必须未命中并回源，读取字节覆盖原载荷，占用从零重新增长超过 10 MiB，末次复读命中且无 GET |

[过期控制](../../internal/cachepath/expiry.go)先读取原值，将 `cache_expire_s` 和 `cache_cleanup_expire_interval_ms` 分别改为 1 秒和 10 毫秒并回读。轮询占用从正数降至零，最长 60 秒。正常完成、采样失败或取消都会尝试恢复并回读两项原值。恢复失败不能通过。只操作专属客户端的回环接口或当前会话启动的唯一成员 `member1`，后者每次请求前检查进程身份。禁止清理共享组。该专项验证动态缩短过期时间，固定 TTL 自然到期仍需独立慢测。

[工作流](../../internal/cases/cache_expiry.go)每个读阶段只触发一次直读，逐阶段校验内容、长度、EOF 和计数。每次成员读取均有静默窗口。报告[复核](../../internal/evidence/cache_expiry.go)按成员自身的采样时间校验填充发生在首读前，重新填充发生在过期后的冷读之后。共享组 [cache.remote_read](../../internal/cases/definitions/cache/remote_read.yaml)保留轻量命中检查，未对共享组总量做本次写入归因。

多块回填有独立的 `refetch` 判据。一次 16 MiB 直读会触发多次磁盘查询，首轮调试中同时记录到 6 次未命中、1 次命中和 16 MiB 加 64 KiB 回源。因此允许回填过程中出现命中，仍强制要求成员未命中次数和 GET 次数增加、回源字节覆盖载荷、错误为零。原有 `cold` 判据仍要求零命中。

### 40 环境定向验收

```bash
./bin/dingofs-test-runner run --environment configs/environments/40-dingofs.yaml --config configs/suites/cache/expiry.yaml --strict-coverage
./bin/dingofs-test-runner run --environment configs/environments/40-dingofs.yaml --config configs/suites/cache/fill-policy.yaml --suite integration --case cache.joint_remote_fill_write_read
```

两份报告均已通过 `audit`，资源回收已确认。
- 过期专项 `96b1fdad2bf3010098b9342d61bb5989`。本地四次读取的对象 GET 依次为 8256、0、8256、0 KiB，磁盘占用从 8 MiB 降到 0。远程成员三次读取的 GET 次数为 0、6、0，磁盘占用采样依次为 0 → 0 → 16 → 0 → 16 MiB。
- 写时填充 `8814f81b74031ab1dafc3ed2ac1267ec`。成员占用采样依次为 0 → 0 → 16 MiB，首次直读与复读的成员 GET 次数为 0、0。两轮合计核验 112 MiB 读取内容。以上数值只代表本次版本和环境。

## 第三阶段建议 · 双目录分布

### 014 · cache.joint_remote_multi_dir_distribution

1. 使用单个隔离成员、两个独立目录和仅远程写填充客户端。**先统一容量单位。** [拓扑](../../configs/profiles/topologies/cache-capacity.yaml)标注 10/20 KiB，[渲染代码](../../internal/cachegroup/node_linux.go)直接拼接 `CapacityBytes` 到 `path:size`。相邻 DingoFS 仓库提交 `1c98d6ee1` 的 `src/blockcache/store/disk_cache.cc` 中，`ParseDiskOptions` 按 MiB 解析，10240/20480 对应 10/20 GiB。建议显式声明单位，兼容旧配置，核验目标版本运行时两个目录的容量与索引。避免将字节数直接传作 MiB。
2. 记录空闲基线，写入 96 个独立的 4 MiB 文件，共 384 MiB。核验对象 PUT、远程填充及无本地缓存写入、无 stage。复用 [DiskUsageSnapshot](../../internal/cachegroup/usage.go)，在同一成员、进程和目录索引上算增量。等待异步填充完成并稳定后再判定，最长 120 秒。回读前固定分布快照，避免读时填充干扰。
3. 两目录增量都应为正，总增量至少 64 MiB。输出每目录增量、总量、占比和期望值 1/3、2/3。至少直读首、中、末三个文件，核验远程路径和内容摘要。比例与填充总量分别报告。
4. **参考容差会放过均分。** 原仓库 `src/client_test/mixins/cache_usage_ops.py` 比较占比绝对偏差，0.30 表示 30 个百分点。50% 与 33.3% 只差 16.7 个百分点。建议保留原口径作对照，试跑先按 ±12 个百分点观察，增加 1∶1、权重反转、单目录零落盘反例。跨多个种子和新成员验证波动，再确定样本数与发布阈值。样本不足时不宣称比例通过。

## 模式对照与共同验收

编号省略 `TC-CLIENT-CACHE-`。下表均已有对应配置，沿用 [read-path](../../configs/suites/cache/read-path.yaml) 中的 Case。复用表示主体路径已有实现，数据规模和计数断言仍有差异。

| 编号 | Go Case（省略 cache.） | 复核重点 |
|---|---|---|
| 001 | no_cache_read | PUT、GET 与本地、远程旁路计数 |
| 002、003 | local_disk_read、local_disk_writeback_read | 透写验证 PUT、首读 GET 和填充，写回验证本地 stage，两者都核对热读 GET |
| 004、006 | local_stage_remote_fill_false_cto_read、local_stage_remote_fill_true_cto_read | 写端 PUT 与远端填充开关，首读和复读无客户端 GET |
| 005、007 | local_stage_remote_fill_false_writeback_read、local_stage_remote_fill_true_writeback_read | 本地暂存，分别一次和两次本地读，清理后切远端。007 补异步上传 PUT 证据 |
| 008 | remote_read_fill_false | 写端 PUT 且无本地和远程填充，首次读允许成员回源，客户端无 GET |
| 009、011 | remote_writeback_read | 两种 fill 设置均要求远程 stage，核对客户端未直连对象存储 |
| 010 | remote_read、joint_remote_fill_write_read | 写后首次读之前禁止预热，量化占用增长 |

- **规模**。参考 mode 和 expiry 多用 50 MiB，Go 单端模式通常为 64 KiB，[参数校验](../../internal/cases/cache_parameters.go)限制现有相关 Case 单文件至多 16 MiB。保留轻量基线，用 8/16 MiB 先验证多块路径并记录实际块大小。若要等量复现 50 MiB，需验证分段直读、传输及证据大小后单独支持，多个小文件不能代替单文件边界。
- **证据**。复用 [cachepath](../../internal/cachepath/) 和 [验收复核](../../internal/evidence/)，每阶段绑定进程、挂载、路径、时间窗及原始计数。只重采指标，不重放首次 I/O。内容错误、可归因的路径错误判失败。计数缺失、进程变化或背景流量导致无法归因时标记 INCONCLUSIVE。恢复与回收失败单独报告并阻止通过。
- **预取**。参考本地热读有 GET 不超过 4 MiB 的容差，直接套用到小文件会掩盖整文件回源。优先在可控预取条件下验证热读零 GET。默认预取下有额外流量时，按阶段和块证据解释，参见[分层缓存复测](../cluster40-layered-cache-20261229.md)。
- **接入**。第一阶段 5 条本地热缓存变更已进入 regular，第二阶段两条过期用例进入 full 和 release。多目录比例校准后再评估发布门槛。

## 参考目录外的后续优先项

- [预热](../../configs/suites/management/warmup.yaml)完成后，直接测目标文件的首次命中，另选未预热文件作冷读对照。避免在观测前用内容校验提前读热。
- [成员离线](../../configs/suites/cache/fallback.yaml)期间，补充实际回退来源，恢复后核对首次重新填充及复读命中。继续使用现有故障入口。
- 在已有双端刷新中先扩本地和分层的追加、非对齐截短，核对读端旧尾块和新 EOF。另测固定 TTL 自然过期，记录最后访问时刻和过期扫描窗口，避免轮询读刷新热度。
