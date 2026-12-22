# 分布式文件系统测试方案调研
 
串联阅读：[JuiceFS 自动化 CI 详解](./juicefs-ci.md) · [工作流逐步清单](./juicefs-ci-steps.md)

适用于多客户端共享命名空间的文件系统。重点考虑 FUSE、元数据服务、数据存储和可选缓存。本文基于源码与公开资料，未运行集群测试。配套 [测试用例清单](./dfs-cases.csv) 有 59 条候选用例，P0 为适用时的发布必测项，P1 为专项回归，P2 为环境扩展。无相应功能的用例标为不适用并说明原因。

## 核心结论

建议先建设随机操作生成器、独立数据校验器和故障注入器。让同一组可重放的操作在正常、并发和故障条件下执行，能直接对比故障前后的差异。最值得优先投入的三类实验是随机差分、多客户端一致性和故障恢复后的冷端数据校验。

| 维度 | 核心问题 | 建议证据 |
|---|---|---|
| 功能正确性 | 接口是否符合声明 | 返回值、errno、跳过原因 |
| 数据正确性 | 是否丢写、串写、错误覆盖 | 字节差异、版本和摘要 |
| 分布式一致性 | 多端是否看到允许的状态 | 操作历史和同步屏障 |
| 故障恢复 | 服务何时恢复、数据有无丢失 | 故障时间线、恢复清单 |
| 缓存正确性 | 是否读旧或丢失暂存数据 | 陈旧时长、回源量、写回积压 |
| 性能与扩展性 | 增加节点能带来多少收益 | 吞吐、尾延迟、扩展效率 |
| 稳定性 | 长时间运行是否泄漏资源 | 内存、句柄和队列趋势 |
| 兼容性与运维 | 升级迁移后能否继续读写 | 版本矩阵和恢复验证 |

## 一、JuiceFS 值得复用的部分

取样自 [JuiceFS 4d73f9c3](https://github.com/juicedata/juicefs/tree/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows)。工作流定义说明有相应测试设计，不能证明每次提交都运行或通过。

| 测试问题 | 源码证据与做法 | 移植建议 |
|---|---|---|
| 基础系统调用是否兼容 | [pjdfstest](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml)、[LTP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml)、[xattr](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml) | 建立接口支持表，区分预期差异、环境跳过与真实回归。额外筛选 [xfstests](https://github.com/kdave/xfstests) 的通用用例，隔离需要裸设备的测试 |
| 复杂操作序列是否出错 | [fs.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/fs.py) 默认对 /tmp/fsrand 和 /tmp/jfs/fsrand 执行相同操作并比较结果。[fsrand](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml) 包含 Redis、MySQL、TiKV 矩阵，样例库上传和下载均已禁用 | 参考 [Hypothesis 状态机](https://hypothesis.readthedocs.io/en/latest/stateful.html)，保留最短失败序列、种子及初始树。先确认参考目录真实文件系统类型，归一化根路径、时间精度和 inode 编号，保留硬链接等价关系 |
| 文件级与接口级逻辑 | [文件操作](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/file.py)、[S3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/s3.py)、[同步](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/sync.py)、[版本兼容](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml) | 按接口各自建模，避免把 POSIX 原子改名强加给对象接口 |
| 依赖变慢时表现 | [混沌配置](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/workflow.yaml) 为 MinIO 和 Redis 定义网络限速、延迟、I/O 延迟和 CPU、内存压力。[编排](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml) 还检查挂载 Pod 和升级 | 将故障命中证据、业务返回值、恢复后冷读放在同一时间线上。另补主从切换、隔离旧主与提交后丢响应 |
| 元数据可否恢复 | [跨引擎导入导出](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml) 覆盖二进制及 JSON，[变更回放](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml) 检查日志恢复路径 | 同时验证实际对象可读性。元数据导入成功仍可能引用缺失对象 |
| 新版本是否变慢 | [性能工作流](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml) 对比新旧版本，[脚本](https://github.com/juicedata/juicefs/tree/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/perf) 包含 mdtest、fio 和 AI 负载，当前矩阵只选 mdtest_fio | 比较命令带有 `|| true`，单凭该步骤退出状态无法拦截退化。建议把采集失败、基准波动、确认退化分开处理 |

## 二、补齐分布式语义

[JuiceFS 社区版缓存说明](https://juicefs.com/docs/community/guide/cache/) 描述默认 close-to-open、open-cache 放宽一致性以及写回路径。其他系统应先核对自己的契约。以下为建议验证设计。

1. **可见性**。A、B 分属不同主机，B 先读旧版本并关闭。A 原地等长覆盖，检查写入字节数和关闭结果，通过独立协调服务通知 B 重新打开。分别记录新打开、旧 fd、路径 stat 的结果。再单独测试同名重建，隔离目录项缓存影响。放宽缓存模式统计陈旧时长，按明确约定判定。
2. **持久性**。写入内容包含运行号、文件号、版本、偏移及可重建载荷。独立日志记录调用、返回、同步点和摘要。分别终止应用、挂载进程、客户端节点，区分暂存盘保留和丢失。恢复后由无旧缓存的 C 核对内容与目录。只对该故障模型下承诺持久的版本要求零丢失，保留后续合法覆盖或删除记录。异步写回单列远端落地时间。
3. **并发性**。从独占创建、原子替换、冲突锁开始，用外部屏障控制交错。对有线性一致承诺的小范围操作，可用 [Porcupine](https://github.com/anishathalye/porcupine) 检查历史。跨目录改名涉及多个键，需要联合建模。避免用未校准的跨机时钟推断先后。超时操作可能已经提交，保留未知状态并查询最终结果。
4. **故障恢复**。参考 [CephFS 测试目录](https://github.com/ceph/ceph/tree/main/qa/tasks/cephfs) 中的 test_client_recovery、test_failover、test_damage、test_data_scan，以及 [Teuthology](https://docs.ceph.com/projects/teuthology/en/latest/README.html) 的集群编排。参考 [Lustre 测试指南](https://wiki.lustre.org/TestingLustreCode) 区分常规功能和恢复专项。利用 [Chaos Mesh](https://chaos-mesh.org/docs/simulate-network-chaos-on-kubernetes/) 对指定链路定向注入，保留无故障对照组。
5. **崩溃窗口**。借鉴 [CrashMonkey](https://www.usenix.org/conference/vault19/presentation/mohan) 的短序列枚举思想。对写临时文件、同步、改名、同步父目录分别在调用前后中断。分布式系统额外覆盖数据已上传但元数据未提交、元数据已提交但响应未返回。精确命中需要测试钩子或代理并以日志确认。仅随机杀进程难以证明覆盖这些窗口。

## 三、最小可执行实验

用独立测试卷、两台独立挂载的主机 A/B 和一个冷读验证端 C。C 可在清除测试缓存并重新挂载后复用主机。故障测试只在隔离环境进行。先记录版本、拓扑、复制策略、挂载参数、缓存容量、内核和数据集种子。每个场景先无故障运行，再只改变一个变量。

| 阶段 | 操作 | 输出 |
|---|---|---|
| 基线 | 创建已知清单，启动读写与独立探针 | 初始树、摘要、正常延迟 |
| 注入 | 在指定同步点触发故障，持续读写 | 故障确实命中的日志、操作历史、错误和重试 |
| 恢复 | 撤销故障，持续探测直至达到事先约定的稳定窗口 | 从故障开始到业务恢复的时长，另记撤销故障后的追赶时间 |
| 核验 | 停写，等待约定收敛条件，C 逐项重读 | 缺失、多余、内容不符、权限不符、未决操作和未释放资源 |

首轮建议跑 CSV 中 DFS-02、03、05、12、13、14、21、29、30、31、32、33、37、44、45，覆盖差分、边界、跨端、崩溃、后端和性能。对无主架构将切主换为对应的服务副本失效。没有命中故障、日志丢失或校验器超时均标为结果不确定。

## 四、性能实验与发布判定

从 [JuiceFS 性能指南](https://juicefs.com/docs/zh/community/performance_evaluation_guide/) 的快速基线开始。用 [fio](https://fio.readthedocs.io/en/latest/fio_doc.html) 测单机 I/O，用 [IOR 和 mdtest](https://github.com/hpc/ior) 测多节点数据和元数据，用 [MLPerf Storage](https://github.com/mlcommons/storage) 设计训练与检查点场景。

- 起始矩阵建议为 1、2、4、8 客户端，4 KiB 随机与 1 MiB 顺序，读、写、混合分跑，目录共享与独立分跑。先单维扫描，发现拐点再交叉。节点不足时单机多进程单列。
- 分离冷读、热读、跨节点读。采用新数据集或独立冷缓存，用存储端字节数和缓存计数验证。direct I/O 不能证明已绕过所有分布式缓存。写吞吐同时报告应用返回和后台排空两个时间点。
- 相同机器交替运行基线与候选版本，建议每组至少 5 次作为初筛。比较各轮中位数与离散度，单轮全局 P99 由合并直方图得到。保留超时和错误数，不能只报成功请求。同步收集客户端 CPU、网络、元数据事务延迟、对象请求量、缓存命中和积压。
- 若单机快、多机不扩展，分别改用独立目录和独立文件排查热点，再看后端饱和度。若写入快但排空慢，测量积压增长。若只在热读提升，分别报告缓存收益和冷端成本。
- 每次提交执行短差分、核心语义及历史失败样例。夜间跑多端、长随机序列与单故障。发布前跑适用 P0、迁移恢复、混合版本、性能对照和 24 至 72 小时长稳。时长为建议起点。
- 已确认的静默损坏、违反持久性承诺、越权或违反已声明原子性应阻断发布。性能阈值按历史波动和业务 SLO 设定，基准缺失时先建立基线。每次失败保留可复现序列、配置和原始指标。

## 五、JuiceFS 工作流索引与工具选型

以下文件均位于前述固定版本的 [工作流目录](https://github.com/juicedata/juicefs/tree/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows)，可按测试目标查找。

| 测试目标 | 工作流文件 |
|---|---|
| 单元、随机单元与集成 | `unittests.yml`、`unit-random-tests.yml`、`integrationtests.yml` |
| POSIX、Linux 文件系统与系统调用 | `pjdfstest.yml`、`ltpfs.yml`、`ltpsyscalls.yml` |
| 随机操作与差分 | `random-test.yml`、`fsrand.yml` |
| 混沌与缓存 | `chaos.yml`、`cache.yml` |
| 性能与存储负载 | `perf-test.yml`、`vdbench.yml` |
| 元数据备份、迁移与日志回放 | `dump_load.yml`、`dump_load_cross_meta.yml`、`changelog_replay.yml` |
| 版本与平台兼容 | `version_compatible_hypo.yml`、`wintest.yml` |
| 扩展属性与权限 | `xattr.yml`、`permission-check.yaml` |
| 网关与 SDK | `gateway-random.yml`、`sdktest.yml`、`pysdk.yml` |
| 变异测试 | `mutate-test.yml` |

| 用途 | 优先引入 | 后续扩展 |
|---|---|---|
| 接口与数据正确性 | pjdfstest、LTP、xfstests、fsx、Hypothesis | 变异测试 |
| 并发与故障 | fsstress、Chaos Mesh（Kubernetes 环境） | Porcupine、崩溃窗口枚举 |
| 数据与元数据性能 | fio、mdtest、IOR | Vdbench、Filebench、IOzone、fs_mark |
| 业务与观测 | Prometheus、独立数据校验器 | Grafana、MLPerf Storage |

### 随机差分示例

在参考目录和被测挂载点内分别执行以下相对路径操作。每一步都记录返回值、错误码和状态差异。

```text
mkdir a
create a/file1
write a/file1 offset=0 size=4096
truncate a/file1 size=1024
link a/file1 a/file2
rename a/file2 a/file3
unlink a/file1
write a/file3 offset=8192 size=4096
read a/file3
stat a/file3
```

若所有操作成功，最终文件长度应为 12288 字节，前 1024 字节保留原数据，区间 [1024, 8192) 读零，末尾 4096 字节为第二次写入内容，硬链接数为 1。失败时缩减操作序列，并将最小复现加入固定回归集。

| 场景 | 序列数建议 | 每条最大步数建议 |
|---|---:|---:|
| 提交前快速检查 | 100 | 50 |
| 每日回归 | 1,000 | 500 |
| 深度随机测试 | 10,000 | 1,000 |
| 长稳测试 | 按时间预算持续生成 | 动态调整 |

## 六、DingoFS 专项测试设计

以下按多客户端、元数据服务、数据存储和可选分布式缓存设计。执行前对照实际架构和接口承诺确认适用性。涉及故障和破坏性操作的场景仅在隔离测试环境执行。

### 多客户端与数据校验

| A 端操作 | B 端操作 | 验证重点 |
|---|---|---|
| 写入并关闭 | 重新打开读取 | 文件版本与可见时间 |
| 删除文件 | 按路径打开 | 路径失效时间 |
| 原子替换 | 反复打开并读完 | 每次只读到完整的允许版本 |
| 独占创建 | 同时独占创建 | 无故障时仅一方成功 |
| 写入文件前半段 | 写入后半段 | 按并发写承诺核对两个区间 |
| 截断后重新扩展 | 同步后重新打开 | 长度正确，扩展区读零 |
| 持有排它锁 | 获取冲突锁 | 互斥及异常退出后的锁释放 |
| 修改权限 | 非特权用户重新打开 | 权限生效时间 |
| 删除后同名重建 | 用原有句柄读写 | 旧句柄不污染新文件 |
| 原地等长覆盖 | 从已预热客户端重新读取 | 缓存陈旧时长 |

数据块记录运行号、文件 ID、块号、偏移、版本、客户端 ID、载荷及校验和。预期内容由独立种子和操作历史生成，保存在被测卷之外。发现差异时报告第一个异常偏移、预期版本、实际版本及关联操作。对部分写入按照实际返回字节数更新模型。

### 故障注入矩阵

| 故障对象 | 注入方式 | 重点验证 |
|---|---|---|
| 客户端 | 应用退出、挂载进程退出、节点重启、内存不足 | 挂载恢复、持久化边界和请求阻塞 |
| 元数据服务 | 主节点退出、旧主隔离、请求超时 | 切换、冲突提交、重试幂等 |
| 缓存 | 节点退出、限额盘满、缓存副本损坏 | 回源、降级和校验 |
| 对象存储 | 超时、503、上传中断、响应丢失 | 重试放大、完整性及未决请求 |
| 网络 | 延迟 100 ms 至 1 s、丢包 1% 至 30%、单向隔离 | 尾延迟、租约和恢复后收敛 |
| 磁盘 | 空间不足、I/O 延迟 | 错误传播、队列积压和排空时间 |

先完成健康基线和预期清单，再注入单一故障。持续记录业务结果，确认故障命中后撤销，最后用独立冷客户端复核全量数据。网络参数是逐级加压的候选范围，按环境承载能力调整。

### 分布式缓存专项

- 对比冷读、本地热读和跨客户端预热，联合检查命中率、回源字节和读取摘要。
- 在持续读写期间分别扩容、缩容、移除缓存节点。观察负载分布、重新预热时间及后端请求峰值。
- 模拟热点文件和大量缓存同时失效，测量单节点压力与回源放大倍数。
- 在空间耗尽或缓存块损坏时验证淘汰、校验、重新获取和显式报错路径。
- 分开测试原地覆盖与删除后同名重建，检查数据缓存、目录项和旧句柄。

### 元数据规模建议

| 场景 | 候选规模 |
|---|---|
| 单目录文件数 | 10 万、100 万、1,000 万 |
| 目录深度 | 10、50、100 层，控制总路径长度 |
| 并发创建和删除 | 1 至 256 并发 |
| 客户端数 | 1、2、4、8、16 |
| 文件总数 | 100 万、1,000 万、1 亿 |
| 热点目录 | 80% 请求访问同一目录 |
| 长稳 | 24 至 72 小时 |

## 七、性能参数与回归示例

| 变量 | 候选值 |
|---|---|
| 客户端数 | 1、2、4、8、16、32 |
| 文件大小 | 4 KiB、64 KiB、1 MiB、128 MiB、1 GiB、10 GiB |
| I/O 大小 | 4 KiB、16 KiB、128 KiB、1 MiB、4 MiB |
| 并发数 | 1、4、16、64、128、256 |
| 访问模式 | 顺序读写、随机读写 |
| 读写比例 | 100:0、70:30、50:50、30:70、0:100 |
| 缓存 | 冷、热、禁用、分布式缓存 |
| 同步 | 普通写、批量 fsync、每次 fsync |
| 共享方式 | 共享或独立文件、共享或独立目录 |

优先从第四节的小矩阵开始。各轮记录 P50、P95、P99、P99.9、最大延迟、错误与超时，结合 CPU、内存、网络重传、元数据延迟、对象请求量、缓存命中率和写回积压定位瓶颈。

扩展效率为 `E(n) = T(n) / (n × T(1)) × 100%`。例如单客户端吞吐 1 GB/s，8 客户端总吞吐 6 GB/s，扩展效率为 75%。比较时固定后端规模并说明每端负载。

下表仅演示新旧版本的对比计算，所有数字均为示例。

| 指标 | 基线 | 候选 | 变化 |
|---|---:|---:|---:|
| 顺序读 | 2,000 MB/s | 2,200 MB/s | +10% |
| 顺序写 | 1,500 MB/s | 1,200 MB/s | -20% |
| 随机读 | 100,000 IOPS | 105,000 IOPS | +5% |
| 文件创建 | 30,000 ops/s | 24,000 ops/s | -20% |
| P99 延迟 | 10 ms | 18 ms | +80% |

示例中顺序写和文件创建吞吐下降，尾延迟上升。应分别复测，避免读吞吐改善掩盖其他指标退化。

## 八、自动化调度与建设顺序

建议由提交或发布事件触发调度，分开运行功能、性能与故障任务。各任务使用统一运行号关联配置、操作历史、校验结果和监控指标。汇总后与历史基线比较，输出发布结论及证据链接。

| 周期 | 任务 | 建议时间预算 |
|---|---|---|
| 每次提交 | 单元、基础功能、短随机、已知缺陷复现 | 10 至 30 分钟 |
| 每日 | POSIX、随机差分、多客户端一致性 | 2 至 6 小时 |
| 每周 | 混沌、性能回归、大规模元数据 | 12 至 24 小时 |
| 发布前 | 适用 P0、故障恢复、升级兼容 | 1 至 3 天 |
| 持续运行 | 长稳、资源泄漏、随机异常 | 7 至 30 天 |

1. **基础正确性**。接入 pjdfstest、fsx、LTP，建设 Hypothesis 随机差分和独立数据校验器。
2. **多端与故障**。建立独立挂载、同步屏障和故障注入机制，同时采集 fio、mdtest 和 IOR 基线。
3. **专项回归**。完善分布式缓存、性能历史对比、元数据备份恢复与版本兼容。
4. **深度验证**。加入大规模长稳、AI 业务回放、操作历史检查与崩溃窗口枚举。

建设阶段表示工具接入顺序。版本发布时仍按[用例清单](./dfs-cases.csv)逐项检查适用的 P0。所有规模、时间和阈值均需根据实际资源和业务目标校准。
