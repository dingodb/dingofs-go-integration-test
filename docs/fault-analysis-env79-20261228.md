# env79 其他 12 条失败定位

[2026 年 12 月 28 日 Jenkins #108](http://172.30.14.128:8080/job/dingofs-cicd/job/05-fault-test/108/artifact/evidence/report.md) 使用 Go 集成测试版本 `1d964cd`。对照旧项目固定快照 `0b6204d`、DingoFS 源码 `c00590ef4` 和历史日志。下表省略 TC-FAULT-。所有 12 条保留 FAIL。判断按首先需要处理的问题分组，同一场景可能同时暴露产品可用性和测试设计问题。

## 1 条有明确产品代码证据

**MDS-002**。第 65 轮，两个客户端分别对同一源名执行 rename 和 unlink，两端都记录成功，源名消失，目标存在。每轮只建一次源名。[竞争逻辑](../internal/fault/external/workflow_io.py#L598)按两个独立成功标记判断。#108 中重启动作在北京时间 18:16:58.678 结束，竞争步骤 18:17:41.016 才开始。历史无故障对照 JGJI3K7FS437LKCCDO7MWVPG75 也在第 16 轮复现。

[客户端 Unlink](https://github.com/dingodb/dingofs/blob/c00590ef4d1f2d0fa193fdebe457b56d3a1eda83/src/client/vfs/metasystem/mds/metasystem.cc#L1292-L1302) 将 MDS 的 IsNotExist 直接转为 OK。如果 rename 抢先移走源名，随后 unlink 的 ENOENT 就可能被吞掉。该分支能解释现场，尚无该轮逐请求回包。应区分同一请求的已提交重试与首次删除不存在的名字。保留单胜者断言，按产品缺陷跟进。

## 4 条应先修正测试实现

| 用例 | #108 现场 | 对照结果与建议 |
|---|---|---|
| CONSISTENCY-003 | 全缓存停用，覆盖后读到 4 MiB 完整旧值，整个步骤 1.164 秒 | 恢复覆盖写的 10 秒收敛观察 |
| EXTERNAL-CHAOS-002 | 双缓存异常，覆盖后读到 1 MiB 完整旧值，整个步骤 1.655 秒 | 同上 |
| EXTERNAL-CHAOS-005 | 单向分区恢复后读到 512 KiB 完整旧值，整个步骤 1.272 秒 | 同上 |
| EXTERNAL-CHAOS-010 | MDS 滚动重启，fs2 读取 current.bin 返回 EIO | 按已有参数仅重试瞬时读错误，单次读取最多 60 秒，间隔 50 毫秒。部分文件或混合内容仍立即失败 |

旧项目 `src/client_test/mixins/dfs_scenario_ops.py` 中，`_step_dfs_cross_client_cache_invalidation` 将 truncate_convergence_seconds 也用于 overwrite。当前[覆盖检查](../internal/fault/external/workflow_io.py#L535)只读一次。前三条的旧数据观测真实存在，不能据此判定 10 秒后仍失败。历史 #29、#44 记录过 keep_cache=true 且重开后没有 FUSE read，符合内核页缓存复用现象。#108 缺少同次完整访问轨迹。建议记录首次旧读和收敛耗时，严格 CTO 另按挂载契约验收，不接受未知内容。

010 的参数来自 [工作流快照](../internal/fault/external/workflows.json)，旧项目 `_step_dfs_rename_atomicity` 对读操作使用 read_retry_timeout 和 read_retry_interval。[当前读循环](../internal/fault/external/workflow_io.py#L750)直接调用 read_bytes。控制器等待滚动结束的耗时不能代替读端重试时间。此次 EIO 仍值得追查，无法据此认定业务持续不可用 60 秒。不能把只读重试用于写入、删除或改名。

## 6 条疑似产品可用性问题，分开看业务断言

MDS 停止服务时可返回 [ESERVICE_STOPPED](https://github.com/dingodb/dingofs/blob/c00590ef4d1f2d0fa193fdebe457b56d3a1eda83/src/mds/service/mds_service.cc#L65-L80)，[协议错误码 10029](https://github.com/dingodb/dingofs-proto/blob/2fac3ff39799628d70b8e21944e083690a2aa7cb/dingofs/error.proto#L54)。对应版本 [RPC 重试列表](https://github.com/dingodb/dingofs/blob/c00590ef4d1f2d0fa193fdebe457b56d3a1eda83/src/client/vfs/metasystem/mds/rpc.h#L412-L423) 和 [切换分支](https://github.com/dingodb/dingofs/blob/c00590ef4d1f2d0fa193fdebe457b56d3a1eda83/src/client/vfs/metasystem/mds/mds_client.h#L374-L401) 没有专门处理该状态。它可经 Internal 映射为 [EIO](https://github.com/dingodb/dingofs/blob/c00590ef4d1f2d0fa193fdebe457b56d3a1eda83/src/common/status.h#L162-L168)。六条及上面的 010 都有对应错误记录。相邻日志无法证明每一笔失败请求的因果关系。能否接受瞬时 EIO 仍取决于可用性承诺。

| 用例 | 实际失败位置 | 判定及测试设计问题 |
|---|---|---|
| CONSISTENCY-011 | fs1 对 target.pending 执行 rename 返回 EIO，有 rename Internal 10029 | 发布本身失败，负目录项失效尚未验证。旧版发布一次，当前在重启窗口循环发布，后续覆盖失败会混入该场景 |
| CONSISTENCY-012 | 第 129 轮 unlink 返回后，源路径 stat 报 EIO，fs1 有 lookup 10029 | 删除后的核验受阻。旧版有 30 秒 settle_timeout，当前只查一次。应用只读轮询区分确实不存在、仍存在和暂时查不到，不能将 EIO 当 ENOENT |
| CONSISTENCY-013 | 第 112 轮改名后读取目标报 EIO，fs1 多次 lookup 10029 | 未观察到 create 返回 EEXIST 或 rename 返回 ENOENT。当前还把原串行工作负载改为并行，建议分开记录变更结果和核验失败 |
| MDS-003 | fs2 访问 rename/target.bin 报 EIO，双端有 lookup 10029 | 读取可用性问题。没有读到半文件或混合内容的证据。原场景未配置 010 的重试窗口 |
| MDS-004 | fs1 扫描第 10 号目录项时 stat 报 EIO，双端有 lookup 10029 | 旧版 fs1 准备、fs2 遍历并读内容。当前两端都扫描，仅检查名称和尺寸。此次由额外的 fs1 扫描触发，无法判定 fs2 目录一致性，需恢复角色和内容检查 |
| INTEGRITY-013 | 第 95 轮删除 y 返回 EIO，写端 18:05:47.063 和 .064 两次 lookup y 报 10029，均落在该操作时间内 | 可能在查找阶段即失败，不能认定 unlink 已提交，也没有硬链接损坏证据。应核对该次请求与最终 inode 状态 |

## 1 条证据不足

**EXTERNAL-CHAOS-036**。截断到 256 KiB 后返回 1 MiB。#105、#106、#108 的整个 s13 分别仅用 1.626、1.297、7.223 秒，包含预热、覆盖和截断。三次都未用满 10 秒。[截断检查](../internal/fault/external/workflow_io.py#L541)仅在读取到与紧邻截断前版本逐字节相同的内容时继续等待。更早的完整初始版和其他等长内容都会提前失败，错误只打印长度。旧版对初始版和覆盖版都记录为旧内容。需要补录首次不一致内容的摘要、版本匹配结果和时间，再区分旧版回退与混合数据。不可仅按长度认定数据损坏或放行。

## 核验范围

对 #108 归档的读端函数做了本地模拟。覆盖后首次返回旧版、第二次可返回新版时，三个场景均未发起第二次覆盖读取。010 首次 EIO 即退出。036 分别返回更早的完整版本和等长未知数据，错误文本相同。模拟仅验证断言行为，无法推断现场第二次读取是否一定成功。分析未重跑集群故障、未修改产品和用例断言。
