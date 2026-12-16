# JuiceFS 自动化测试方法与 DingoFS 落地方案

**先把 go-auto 已有的独立内容校验扩展到万文件清单和写回恢复。** 针对“两端一起读错也能通过”的风险，在写入前计算每个文件、每一代、每个区间的期望内容。再根据文件状态生成操作序列，把缩减后能稳定复现的失败样本加入日常回归。恢复测试用同一套期望值验收产品已承诺的版本。

适用于本工作区的 DingoFSTest。调研基线为 2026-12-16 获取的 [JuiceFS 社区版提交 5229f65272](https://github.com/juicedata/juicefs/commit/5229f65272684a3b297e33491dd07ff367c4e1aa)。下文把源码中的配置、本地复验和建议分别列出。未运行 JuiceFS 全套 CI，未连接 DingoFS 集群。

[执行命令](#运行试点) · [15 场景基线](../configs/experiments/juicefs/baseline.yaml) · [6 场景日常增量](../configs/experiments/juicefs/supplement.yaml) · [分组与对照](../configs/experiments/juicefs/pilot.yaml) · [清单反例](../examples/juicefs-testing/manifest_linux_test.go) · [操作序列原型](../examples/juicefs-testing/history_linux_test.go)

首次排查可选 15 场景基线。若已运行日常 75 个场景，追加 6 个场景就能覆盖这份基线，合计 81 个不同场景。需要中断缓存成员的 2 个场景另走隔离环境。本次新增的配置和代码均为可选试点，原发布清单保持不变。

## 一、为什么先改判定

本次重新构建 Runner 并离线核对了 40 环境。已有 **136 个用例、1,334 个检查项**，日常 75 个场景，全量 250 个场景，发布必测 235 个场景。用例、环境组合、证据审计和失败复测都有现成入口。下一笔投入最有价值的衡量方式，是原来会漏掉的错误现在能否被检出。

| 证据 | 观察 | 对测试设计的影响 |
| --- | --- | --- |
| [40 集群 12 月 15 日夜间归档](../output/cluster40-overnight-20261215-194032-5qrY/README.md) | 250 个去重场景中，227 通过、5 失败、3 证据不足、7 阻塞、8 仅观察。失败涉及重开读旧版、改名后旧路径可访问和归档恢复 mtime | 先沿用原组合，增加同配置对照。归档数据仅用于选题，不能替代当前候选版本实测 |
| 重跑[仓库已有探针](assessment-2026-12-16/semantics_test.go.txt) | 在本地万文件夹具中让 `manifest/f-05432` 的首字节从 `a5` 变为 `a4`。两端摘要相同，[原用例](../internal/cases/metadata_manifest.go)记录 `PASS` | 当前检查能回答“两端是否一致”。再用写入意图分别核对两端，才能回答“存下来的内容是否正确” |
| 同一探针的人为短读与迟到采样 | 改名覆盖期间模拟成功返回 7 字节，最终完整，用例通过。另一次用起点在 30 秒前的成功读取，逻辑窗口仍记 10 秒 | [现行契约](../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml)验证最终状态。过程完整性、首次可见时间和严格时限需独立验证 |

后两项是本地注入的反例。它们揭示检查范围，不能用来认定集群发生数据损坏。历史结果和复验方法另见[评审记录](assessment-2026-12-16/README.md)。

## 二、JuiceFS 怎样发现固定脚本容易漏掉的问题

### 同一类缺陷，在两个层次寻找

**在元数据接口下验证模型。** JuiceFS 用 Go 的 rapid 维护目录项、inode、权限和数据切片等状态。例如同一次 rename，模型和真实元数据引擎各运行一次，先比 errno，再用 `Check` 遍历目录树检查状态。操作报错与预期一致时，仍能发现树被错误修改。[模型与 rename](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/pkg/meta/random_test.go#L1249-L1296) · [目录树检查](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/pkg/meta/random_test.go#L1515-L1578) · [TestFSOps](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/pkg/meta/random_test.go#L2238-L2251)

[随机单测任务](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/unit-random-tests.yml#L73-L89)给 Redis、SQLite 分配 10,000 次检查，TiKV 分配 1,500 次，传入 `steps=200`、随机种子，失败时打印失败样本。这些数字是配置预算。每个后端的成本不同，实际完成量还要看执行记录。go-auto 可以先把小模型放在测试进程，直接验证 POSIX 操作。需要精确定位 MDS 内部事务时，再把已缩减的序列下沉到产品单测。

**在挂载接口做差分。** [Hypothesis 状态机](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/hypo/fs.py#L21-L62)用已有文件、目录、ACL、扩展属性作为后续操作的输入。默认在本地目录和 JuiceFS 挂载中执行对应操作，比较返回结果。[错误和路径归一化](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/hypo/fs.py#L97-L117)与[按文件类型选择 stat 字段](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/hypo/common.py#L142-L148)可避免比较两个系统的绝对路径或 inode 数值。[运行配置](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/hypo/fs.py#L710-L744)启用了样本复用和缩减，PR 配置为 100 个示例、每例最多 50 步，定时配置为 1,000 个示例、每例最多 200 步。[fsrand](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/fsrand.yml#L1-L26)按相关文件变更或周计划等触发，并非每次 PR 都运行。

**一个值得复用的真实案例。** [Issue 7315](https://github.com/juicedata/juicefs/issues/7315)记录了生成器在目录改名后仍使用旧子路径的问题。两边都返回 ENOENT 时，差分可能通过，后续操作却没有再访问目标文件。[固定回归](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/hypo/fs_test.py#L7-L52)验证了子路径更新、相似前缀不受影响以及失败改名保持原状态。给 DingoFS 的启发是单独测试生成器，统计命中活文件的操作、预期错误和实际状态转换，避免用请求数代替覆盖。

### 各类任务怎样分工

| 目标 | JuiceFS 公开代码中可核实的做法 | DingoFS 可执行的取舍 |
| --- | --- | --- |
| 尽早发现回归 | [单测矩阵](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/unittests.yml#L46-L53)分元数据核心、外部引擎、一般包、CLI、FDB 和 Go SDK。[挂载集成矩阵](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/integrationtests.yml#L37-L61)在 PR 和 push 选 Redis、MySQL、TiKV，定时或手动扩到 9 种 | 框架变更先跑离线反例。客户端变更按风险选真实挂载和缓存组合，重型任务分时运行 |
| 系统调用与数据边界 | [pjdfstest](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/pjdfstest.yml#L117-L144)关闭回收站后运行。[LTP 文件系统](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/ltpfs.yml#L65-L88)及[系统调用](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/ltpsyscalls.yml#L113-L127)有筛选清单。[集成测试](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/integrationtests.yml#L118-L168)运行锁测试和 fsx，fsracer 步骤关闭 | 用临时卷固定工具版本、内核、权限、挂载选项和排除项。先跑 rename、link、unlink、truncate、权限及 fsx。记录实际通过、跳过、异常和原因，避免把工具总数当作产品覆盖 |
| 高并发与热点 | [random-test](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/random-test.yml#L94-L119)按操作权重、线程数、Zipf 分布和热点变化施压 | 随机压测用于发现卡住、资源增长、请求重试放大。并行放少量有独立内容期望的文件，报告尾延迟和错读分开统计 |
| 缓存路径 | [缓存阈值对照](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/cache.sh#L158-L190)固定 4 MiB 文件，改变 8 MiB 和 1 MiB 阈值，检查暂存计数和文件。[改名覆盖](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/cache.sh#L752-L815)预热目标并保留旧句柄，改名后再按路径核对 | 同样的数据分冷、热、失效后读。路径证据看目标块或请求，结果看独立字节。两项各自判定 |
| 依赖异常 | [Chaos Mesh 矩阵](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/chaos.yml#L32-L42)覆盖 MinIO、Redis 与 JuiceFS 侧资源压力或延迟。[MinIO 延迟校验器](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/chaos/verifier.yaml#L66-L112)分开统计 I/O 失败、短读和成功错读 | 故障前准备可识别数据，故障中同时统计可用性和成功读内容。目标请求零命中或零有效读取时，不能证明正确性 |
| 版本与恢复 | [跨版本测试](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/version_compatible_hypo.yml#L34-L46)传入新旧二进制。[跨引擎导入导出](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/dump_load_cross_meta.yml#L33-L51)选取具体引擎对 | 按产品支持范围，先跑旧写新读、混部可见性、升级后重挂。回退只覆盖允许的组合。用内容、硬链接关系、ACL 和 xattr 验收 |
| 测试自身有效性 | [覆盖率汇总](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/coverage-report.yml#L95-L121)区分单测、集成和合并结果。[变异测试](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/mutate-test.yml#L184-L204)改变被测实现，检验断言能否识别 | 保留代码覆盖率。给关键用例额外准备已知错误，逐个确认哪个检查会失败、能否定位到具体版本 |
| 性能回归 | [性能任务](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/perf-test.yml#L215-L231)对比新旧版本，[脚本](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/perf/mdtest_fio.sh#L109-L198)覆盖 mdtest、fio。[官方评估指南](https://juicefs.com/docs/zh/community/performance_evaluation_guide/)从应用负载、资源和数据规模出发 | 区分元数据、数据路径和实际应用。冷热缓存分组，正确性失败的轮次保留并标记，暂停该轮性能结论 |

有三处配置尤其值得在移植时复核。[fsrand 的样本库上传下载关闭](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/fsrand.yml#L111-L154)，随机执行允许失败后再查日志中的断言字符串。[性能比较](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/perf-test.yml#L228-L231)忽略比较程序退出码。[版本兼容测试](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/workflows/version_compatible_hypo.yml#L117-L130)把特定超时码转为成功。建议 go-auto 对探索作业和发布必测分别定义完成条件，保留原始退出码、完整性、有效样本量、失败输入与清理结论。

## 三、优先落地的三个改动

### 1. 万文件同时检查数据正确性与双端一致性

现成的 [payload.Fill](../internal/payload/payload.go) 能按种子、对象名、代号和偏移再生字节。[BuildManifest](../internal/drivers/posix/manifest_linux.go) 的现有摘要还含 inode 和时间，适合在同一文件系统的两端比较。把这份摘要拆出可预测部分，保留原检查。

1. 在 [metadata_manifest.go](../internal/cases/metadata_manifest.go) 写入前，按相对路径排序，为每个文件记录路径、类型、长度、预期内容 SHA-256。路径与类型使用长度前缀，数值编码固定字节序。文件名参与载荷生成时沿用当前含目录前缀的名称，清单记录则两端都相对根目录。检查每次实际写入字节数。
2. 在原来的一次遍历中复用已算出的文件摘要，再累计一份逻辑摘要。每 256 项保留一个分段摘要，10,000 项共 40 段。失败时先定位分段，在释放现场前细查该段。额外读取属于诊断，保留首轮摘要。
3. [协议别名](../internal/executor/protocol.go)与 [Supervisor](../internal/executor/supervisor_linux.go#L883-L906)同步检查版本、记录数、摘要格式和分段数。旧 Helper 缺字段不能冒充强校验成功。新版本必须同时满足下列三个等式，并核对文件数、类型和长度。

```text
写端逻辑摘要 = 写入前的期望摘要
读端逻辑摘要 = 写入前的期望摘要
写端完整元数据摘要 = 读端完整元数据摘要
```

4. 将三项检查写进[用例契约](../internal/cases/definitions/metadata/cross_client_manifest_10k.yaml)，在报告中保留出错角色、相对路径、期望代号和首个差异偏移。对同内容测试保留原载荷。对其他新用例按主种子、稳定场景标识、逻辑对象、代号和区间派生数据，重跑沿用原值。跨 Profile 的单变量对照使用同一份输入。

**验收建议**　正常样本通过。翻转 1 bit、旧版本、等长文件互换、截短四类坏样本分别得到明确的内容失败。单端漏项应被定位，缺摘要应得到证据不足。正式接入后，用相同的万文件注入将第一节原来的 `PASS` 变成可定位的失败。此次只提供原型，未修改原用例判定。

### 2. 用短操作序列覆盖跨步骤错误

先在本地做大量便宜的组合，再用少量可解释的序列进入双端。模型保留三个关系，分别是路径指向哪个逻辑对象、对象有哪些字节区间、打开的句柄绑定哪个对象。模型从操作意图推导结果，不能拿被测端的读回值填充期望。

| 步骤 | 模型期望与可发现的问题 |
| --- | --- |
| 创建 8 KiB 的 A，保持读句柄 H。向 A 的 4095 偏移写 32 字节 | 覆盖区间为 `[4095, 4127)`，两侧字节原样保留。检查偏移错一位、跨边界覆盖及短写 |
| 将 A 截到 4095，再扩到 4097 | 前缀不变，新增两字节为零。检查截断后旧数据重新出现 |
| 创建同长度但内容不同的 B，执行 rename(B,A) | 本地同挂载下，H 仍指向原 A，新开 A 是原 B，旧名字 B 消失。用同长度区分身份错误与长度错误 |
| 删除路径 A，在原路径创建内容为 C 的新文件 | 新开 A 应读 C，H 仍对应第一次打开的对象。删除与重建之间保留一次明确的 ENOENT 检查 |

上表是扩展示例。随附原型从 4 KiB 起步，已支持 6 种动作、每条最多 32 步，比较本地真实 POSIX 驱动与内存字节模型。[Go fuzz](https://go.dev/doc/security/fuzz/)负责改变输入、缩减失败并保存样本。它只在本地临时目录运行，不能验证跨机器缓存传播。

**进入 Runner 的方式**　先把缩减后的序列固化为普通回归。能用现有动作表达的按[简写约定](../internal/cases/README.md)编写。需要动态循环、持有句柄或多对象状态时，新增专用 Go 流程，复用 [BoundaryClient、HeldFileClient、MetadataClient](../internal/cases/catalog.go#L40-L73) 与[注册和契约机制](../internal/cases/registry.go)。执行前保存版本化轨迹，至少包含操作顺序、角色、逻辑对象、代号、偏移、长度、同步边界与预期结果。失败保留构建、Profile、原轨迹、首次失败、缩减轨迹。缩减时每次重置目录并核实仍是同一断言失败，不能用缺文件的报错代替原来的错读。

**双端判定要改变**　读端只在明确定义的发布点核验，避免把每个操作都变成 10 秒等待。保留[现有 10 秒最终状态](../internal/config/load.go#L775-L792)，另记最后一次发布返回、实际采样开始与结束。新旧句柄、目录枚举、路径查询分别取证。若要验收严格的 close-to-open，必须独立检查发布后首次 open，之前不要 stat 或重试预热。若规格承诺 rename 替换期间目标连续存在且读到完整版本，再单列并发检查，排除缺名、混代和未发布版本。多段原地覆盖写不能直接套用该约束。多个写者的重叠操作先定允许的结果集合，未确定顺序时不拿单机串行结果作唯一答案。

### 3. 恢复测试先证明触发，再证明数据

[JuiceFS PR 7400](https://github.com/juicedata/juicefs/pull/7400)给出了很好的实验设计。[写端](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/command/crash_writer.py#L37-L74)在文件同步、关闭、父目录同步成功后，把路径、长度和内容摘要写入挂载外的清单，并同步清单。[崩溃流程](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/command/crash_consistency.sh#L98-L163)分别覆盖普通模式和写回模式。后者用上传延迟制造积压，检查有待上传块，终止目标挂载进程，复用缓存重启，等待排空、运行 fsck，再从空缓存重读。[验证器](https://github.com/juicedata/juicefs/blob/5229f65272684a3b297e33491dd07ff367c4e1aa/.github/scripts/command/crash_verify.py#L21-L56)区分丢失、截短和内容错误，并拒绝空清单。

**本地复验**　在临时目录直接运行该提交的两个 Python 脚本，写 8 个 4 KiB 文件，正常校验退出 0。分别删除、截短和翻转三个不同文件后，同一轮识别各 1 个错误并退出 1。清单置空也退出 1。这里只验证脚本判定，未触发挂载崩溃。即使完整脚本通过，进程退出且本地盘保留的结果也不能外推到主机掉电、写回盘损毁或多副本同时丢失。

go-auto 的[恢复证据](../internal/evidence/recovery.go)已经追踪进程身份、待上传块交接和排空。[重启前重写](../internal/runner/remount.go#L160-L185)使用原内容，适合验证积压重放，但路径错误指回旧版时内容仍可能相同。建议保留现有用例，另加一条不同代号的恢复用例。

| 阶段 | 需要记录和判定的事实 |
| --- | --- |
| 写入与确认 | 先同步 V1，独立读端确认。写入有不同块标记的 V2。按 DingoFS 版本和配置确认数据与目录项承诺，记录每个写入、同步、关闭结果。控制端在被测挂载之外持久化确认清单 |
| 选择故障点 | 分开测试已同步持久化与积压重放。若同步会排空，禁止把“同步完成且仍积压”设为必经状态。仅 close 或结果未知的写入按规格单列。未确认覆盖可能影响已确认范围，第一版用互不覆盖的文件隔离歧义 |
| 验证命中 | 同一目标块从写入前不存在，到停止前出现、旧进程退出后仍在、新进程接管上传。记录客户端或成员身份及缓存目录，普通停止与崩溃分别统计。错过窗口时保留 `INCONCLUSIVE`，限速组通过无法替代原配置 |
| 恢复与冷读 | 验证新进程、原缓存接管、目标块上传和队列排空。独立读端使用新挂载、新缓存，结合目标对象请求证据确认实际数据来源。按确认清单核对代号、内容、长度、EOF 和目录项，记录资源回收。只有具备受支持的只读检查接口时才追加对象引用检查 |

如进一步做故障专项，先选一个依赖和一种扰动，例如独立测试环境中的对象读延迟。同步保留无扰动对照、目标请求实际受扰证据、超时数、短读数、成功错读数和解除后的恢复耗时。失败、证据不足与能力阻塞分别报告，任何已证实的违约不能因补测成功被覆盖。

## 运行试点

### 先在本地检验测试本身

在仓库根目录用 Linux、Go 1.24 或以上版本运行。`juicefs_pilot` 构建标签使实验与日常测试分开。以下命令无需 FUSE 或集群，首次构建需要项目已有的 Go 依赖。若本机已安装仓库工具链但 PATH 中没有 Go，先执行 `export PATH="$PWD/.tools/go1.24.13/bin:$PATH"`。

```bash
go test -buildvcs=false -tags=juicefs_pilot -count=1 -v ./examples/juicefs-testing
go test -buildvcs=false -tags=juicefs_pilot -run='^$' -parallel=2 \
  -fuzz='^FuzzFileHistory$' -fuzztime=20s ./examples/juicefs-testing
go test -buildvcs=false -tags=juicefs_pilot -count=1 -v \
  -run='^FuzzFileHistory$/^0db140fa605cd308$' ./examples/juicefs-testing
```

- **清单反例** 使用同一本地目录的两个视图和真实清单构建器，选万文件中的两个名称。正常样本首差偏移为 `-1,-1`。翻转 1 bit 和旧代为 `0,-1`，等长互换为 `0,0`，截短为 `63,-1`。五组的两端摘要都相等。反例测试通过表示检测到了预期差异。
- **缩减与重放** 在临时副本里让本应写到偏移 4096 的请求实际从 4095 开始写。Go 将失败缩成[单字节输入 C](../examples/juicefs-testing/testdata/fuzz/FuzzFileHistory/0db140fa605cd308)。第 1 步 pwrite 就在偏移 4095 出现差异，期望长度 4128，实际 4127。原输入在错误副本重放失败，恢复后通过。这里只保留样本，错误实现没有写入项目。最后一条命令可单独回归。
- **本次本地运行** 正常样本与四个反例、三个固定序列和一条缩减输入全部通过。最后一轮 20 秒预算的 fuzz 报告 2,805 次执行，未发现新失败。执行次数随机器和语料缓存变化，不能解释为 2,805 个不同场景。

### 再离线确认要跑哪些场景

下面只做配置校验和计划展开。两份清单均复用现有用例，不会自动启用上述模型或修改发布范围。

```bash
work=$(mktemp -d)
runner="$work/runner"
env40=configs/environments/40-dingostore.yaml
baseline=configs/experiments/juicefs/baseline.yaml
extra=configs/experiments/juicefs/supplement.yaml
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" validate --run-file "$baseline" --environment "$env40"
"$runner" plan --summary --strict-coverage --run-file "$baseline" --environment "$env40"
"$runner" plan --summary --strict-coverage --run-file "$extra" --environment "$env40"
"$runner" plan --dry-run --strict-coverage --run-file "$baseline" --environment "$env40" > "$work/baseline.json"
"$runner" plan --dry-run --strict-coverage --config configs/suites/managed/distributed-cache/integration.yaml \
  --suite writeback-recovery --environment "$env40" > "$work/fault.json"
```

本次基线离线展开为 **13 个用例、15 个场景、8 个批次，必选缺失 0**。另有 2 个故障场景独立规划。下表按 `scenario_id` 与历史首轮结果对照，只说明风险覆盖。

| 入口 | 场景 | 首先看什么 |
| --- | ---: | --- |
| `pilot.yaml / visibility` | 7 | 覆盖历史 5 个失败组合。新增 `dual.no-cache.stage-off` 下直接关闭重开的对照，另保留并发改名最终状态检查 |
| `pilot.yaml / integrity` | 4 | 万文件、64 MiB chunk 边界、截断扩展补零、稀疏写。当前万文件结果按原有两端一致性解释 |
| `pilot.yaml / recovery` | 3 | 原配置与积压配置下的重放，加一条排空后新缓存重挂。覆盖历史 1 个证据不足组合 |
| [client/cache.yaml](../configs/suites/managed/client/cache.yaml) 的 `local-remote-cache` | 1 | 分层缓存冷读、热读、清理后重读。覆盖历史 1 个证据不足组合 |
| 单独的 [distributed-cache/integration.yaml](../configs/suites/managed/distributed-cache/integration.yaml) 的 `writeback-recovery` | 2 | 等待上传与上传已完成两种中断时机，覆盖剩余 1 个证据不足组合。需要独占缓存成员和故障授权 |

[日常增量](../configs/experiments/juicefs/supplement.yaml)有 6 个场景、5 个批次，包含同配置直接重开、万文件清单、3 个恢复组合和分层缓存。已逐项核对其场景 ID 集合等于基线减去 [regular](../configs/runs/regular.yaml)。以后变更用例或配置时，重新生成三份严格离线计划，只对 `Items` 中 `Applicability=PENDING_PROBE` 的记录做集合运算，排除未选中的候选项。

现场执行前确认 [Managed 环境与锁](../configs/environments/README.md)、两个独立客户端、tar、已有 shared 缓存组及独立本地缓存目录。基线会写测试数据、清理自管客户端的本地读缓存并重挂载。准备好专用测试环境后，沿用上面的变量执行下列命令。已有日常结果时，将 `"$baseline"` 换成 `"$extra"` 并另取运行名称。故障组另按[隔离与授权要求](../configs/runs/README.md)安排，禁止作用于共享成员。

```bash
"$runner" run --strict-coverage --run-file "$baseline" --environment "$env40" \
  --run-name juicefs-methods-baseline --keep-report
```

普通运行验收要求退出码 0、`suite_complete=true`、所选场景全部通过且回收确认。将本轮 `report.json` 路径赋给 `report` 后，用 `"$runner" audit --report "$report"` 复核。试点只用于发现和复现问题。发布仍按 [v3 必测规则](regression-quality.md)核对发布任务与回收，复测结果和首轮分开保留。

### 现场先做的三个对照

1. **覆盖写重开**。同一构建、数据、配置和 10 秒窗口，用[同一流程的两个分支](../internal/cases/held_fd_semantics.go#L85-L174)改变覆盖后是否读取旧句柄。单独筛选两例，新会话交替运行 A/B 和 B/A，避免批次复用及顺序干扰。记录实际重开时刻，必要时增加等时等待但不读旧句柄的对照，排除多一次读取引入的时间差。若仅旧句柄分支失败，再看新 open 时内核是否实际发起 FUSE 读、读取的 inode 与内容代号。
2. **改名后旧路径仍可读**。保留原 10 秒检查。另起诊断实例，分别先查旧路径和先列目录，记录逐请求时间、errno、inode 和内容。对照读端目录项 TTL 时先比最终生效配置，现有 [vfs-dentry-off](../configs/profiles/clients/metadata.yaml#L11-L20) 与 [no-cache](../configs/profiles/clients/local.yaml#L9-L17) 还存在存储方式和 stage 差异，不能直接把差异归因到 TTL。
3. **写回与分层缓存**。原配置不变，另用积压组提高重放命中率。记录停止前、退出后和重启后目标块集合。分层读在无业务对照期间先测背景流量，计数受预取或其他客户端干扰时，改用请求级证据或隔离客户端。归档 mtime 另行固定 tar 输入和时间精度，对比设置时间与关闭的先后关系。

## 四、四周实施与验收建议

以下按一名测试开发主推、客户端和存储研发配合估算。先交付可离线验证的改动，第二阶段再占用集群。

| 时间与负责人 | 交付 | 退出条件 |
| --- | --- | --- |
| 第 1 周，测试框架 | 正式万文件逻辑摘要、分段定位、Helper 校验、四类反例与正常对照 | 四类内容破坏 4/4 检出，正常对照无误报，缺证据不能通过。原万文件探针能定位 `f-05432` |
| 第 2 周，客户端测试 | 运行 15 场景基线，优先做旧句柄和改名对照。将本地缩减序列接到一条单端和一条双端 Runner 用例 | 原 5 个失败组合分别有复现记录、环境与版本差异、原始轨迹和对照结果。对稳定缺陷用同一输入验证修复前失败、修复后通过 |
| 第 3 周，缓存与存储研发 | 区分版本的写回恢复、冷读证明、隔离成员中断 | 每个承诺路径都能回答确认了什么、是否触发、由谁接管、冷读得到了什么。三类历史证据缺口逐项验证，未命中保留原因 |
| 第 4 周，测试与发布 | 接入 CI 分层、历史回放、性能基线和稳定性报告 | 同一快照至少三轮评估首轮通过率、结果混合率、证据不足率和资源回收。稳定样例经评审加入正式清单，按流程重算矩阵摘要 |

**建议的 CI 节奏**

- **每次合入** 跑 `python3 tools/check_regression_quality.py`、固定语料和与改动相关的失败样例。客户端变更选对应小组。优先让可复现的错误阻断合入。
- **夜间** 执行已有 regular 和按变更补齐的专项。本地 fuzz 按时间预算运行，保留新失败样本。不要把试点 15 项整套重复叠加在已有任务上，按场景标识核对差集。故障专项单独调度。
- **每周或候选发布** 在隔离环境运行 POSIX 筛选集、升级兼容、故障恢复及多客户端混合负载。起步可用 4 小时热点切换压测，每分钟做一次独立校验，观察 p99、重试、暂存积压、RSS、FD 和卸载耗时。稳定后延长到 24 小时，记录停止负载后的回落曲线。
- **性能对照** 固定机器、内核、元数据与对象后端、并发、数据集和缓存状态。先用 mdtest 观察小文件创建、stat、删除，用 fio 覆盖 4 KiB 随机和 1 MiB 顺序，再测实际的 tar 恢复或训练数据读取。新旧版本交替至少 5 对，分冷、热报告吞吐、IOPS、p99、错误数、对象请求和写回排空时间。同步完成与客户端接收完成分开计时。先用同版本重复运行估计噪声，超过噪声且越过业务预算再判性能回退。

**建议持续跟踪四项指标**。反例检出率按正确拒绝的反例数除以注入数。重放命中率按有完整目标块交接证据的次数除以计划重放次数。成功错读单独计数，任何一次都需调查。首轮通过率按经核实的首轮通过数除以计划场景数，补测单列。使用[现有多轮分析工具](../tools/analyze_regression_stability.py)核对可比性和回收。有效样本为零时标记证据不足。
