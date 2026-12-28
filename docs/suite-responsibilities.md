# Suite 职责与单文件迁移评审

2026-12-22 · 本地 v4 配置 · 仅核对离线计划

> 以下评审记录保留当时的统计。2026-12-28 起，全量和发布必测改用 [28 项 CTO 矩阵和 3 项缓存过期检查](full-regression.md#一致性检查)。当前重复来源与严格专项补测范围见[覆盖表](generated/coverage-matrix.html)和[补测策略](cache-coverage-strategy.md)。

**新建套件优先使用单 Suite 文件。已有套件先按测试目的选入口，保留独立的资源、授权和执行边界。** [缓存成员](../configs/suites/cache/member.yaml)和[三个客户端缓存专项](../configs/suites/cache/README.md)使用单 Suite 文件。发布验收范围保持不变。

[缓存矩阵 Run](../configs/runs/cache/README.md) 可单独预览，按[覆盖策略](cache-coverage-strategy.md)补齐全量基线之外的 18 个基础可见性场景、7 个分层关闭重开场景和 30 个文件 I/O 场景。

## 新成员从哪里开始

| 你希望证明什么 | 首选入口 | 选择依据 |
|---|---|---|
| 不同缓存模式下，写端操作后读端看到正确的数据 | [cross-client-visibility](../configs/suites/consistency/visibility.yaml) | 同一套语义断言配多种配置。在 `cases` 清单追加一个 ID 会被所有 `cases: all` 行选中 |
| 顺序写、随机读写、块大小、空洞、追加、目录树和 fdatasync | [cache-file-io](../configs/suites/data/read-write.yaml) | 按需要两个还是三个独立客户端选择矩阵行 |
| 关闭后重新打开能读到正确内容 | [consistency](../configs/suites/consistency/close-to-open.yaml) 的 `close-to-open` | 7 个用例 × 5 种缓存模式，Full 选择其中 4 种，遵循当前 10 秒最终一致性观察契约 |
| 请求命中哪一级缓存、刷新后有没有旧数据 | [缓存专项指南](../configs/suites/cache/README.md) | 单端路径选 `cache-read-path`，双端刷新选 `cache-refresh`，清理本地后远端回读选 `cache-layered-read` |
| 客户端重启或中断后数据是否持久 | [recovery](../configs/suites/recovery/writeback.yaml) | 常规重启、限速积压、已同步崩溃恢复、未同步观察对应四种不同目标 |
| 用例要独立创建和回收临时缓存组 | [distributed-cache/integration](../configs/suites/cache/fill-policy.yaml) | 生命周期含客户端和缓存成员。只操作缓存成员可用 [member](../configs/suites/cache/member.yaml) |
| 只调整每日、冒烟或发布范围 | [Run 清单](../configs/runs/README.md) | 复用已有入口，先核对会选中哪些配置与权限 |

新增用例时，先读[新成员指南](matrix-quickstart.md)。要复用已有 Case，先用 `./bin/dingofs-test-runner suites find --case data.overwrite_visibility` 看当前入口。仅切换已有缓存配置时，用 `--environment-profile` 筛选，或在目标 Suite 的矩阵中增加配对。

## 评审结论

[正式索引](generated/suite-index.md)包含 42 份源文件、67 个 Suite、13 个常规 Run、5 个缓存矩阵 Run 和 7 个开发自测 Run。[开发自测](../configs/runs/selftest/)提供 5 档选择和 2 份 40 环境组合。各源 Suite 独立展开共 235 个组、646 个任务，含子集的重复选择。

- 同机和 16-TiKV 的运行范围由 Run 组合。客户端角色、参数和缓存资源由 [Profile](../configs/profiles/topologies/) 定义。
- 验证目标决定源文件。查 [缓存机制](../configs/suites/cache/README.md)、[一致性](../configs/suites/topics.md#怎么选一致性测试)、[恢复](../configs/suites/recovery/)或[管理](../configs/suites/management/)。
- Case 与 Profile 的适用关系由源 Suite 声明。汇总矩阵只引用来源，Run 可选其中一部分。CTO 的 35 项中，Full 和 Release 基线各选 28 项，按 Profile 分为 4 批，另外 7 项由缓存回归补齐。Full 共 47 批，Release 共 43 批，初始挂载仍为 282 和 266 次。

### 为什么不合并重复场景

`full` 的 401 个执行项对应 377 个场景。356 个场景仅选一次，18 个选两次，3 个选三次。逐一按 `scenario_id` 对照，21 个多来源场景共贡献 24 次额外选择。

| 同时选中该场景的入口 | 场景数 | 额外选择 |
|---|---:|---:|
| 一致性 cache-consistency、cache-smoke | 9 | 9 |
| 一致性 close-to-open、cache-consistency、cache-smoke | 3 | 6 |
| 分布式缓存联测 integration、smoke | 4 | 4 |
| 一致性 integration、smoke | 2 | 2 |
| 一致性 cache-consistency、metadata-cache | 2 | 2 |
| 一致性 integration、close-to-open | 1 | 1 |

[会话复核工具](scenario-analysis.md#复核多套件重复选择)按执行会话检查后，16 项涉及隔离要求，8 项所在批次允许并发，完整会话合并候选为 0。保留各次独立执行。同一个场景被选中两次，不能直接据此复用另一次执行的证据。

### 哪些缓存模式进入了回归

以下是 [cross-client-visibility](../configs/suites/consistency/visibility.yaml) 与 40 环境的 `full` 和 `release` 的交集。两份清单没有直接选择该文件中的 cross-client-visibility 入口。对照其他入口的场景 ID 后，两份清单都选中其中 8 项，另外 18 项未进入这两份清单。

| 用例 | 无缓存 | 本地读 | 本地写回 | 共享远程 | 本地和远程 | 仅读端接远程 |
|---|---|---|---|---|---|---|
| 覆盖写 | 独立 | 必测 | 独立 | 独立 | 独立 | 必测 |
| 截断 | 必测 | 独立 | 独立 | 独立 | 独立 | — |
| 立即删除重建 | 独立 | 必测 | 必测 | 必测 | 独立 | — |
| 改名 | 必测 | 独立 | 独立 | 独立 | 独立 | — |
| fsync | 必测 | 独立 | 独立 | 独立 | 独立 | — |

“必测”表示同场景已进入发布计划，“独立”表示本套件已选而两份计划均未选，“—”表示本套件未选。**本地和远程叠加的这 5 个场景都没有进入发布必测。** 其他分层缓存专项仍在运行清单中，它们验证的行为可能不同。这 5 项现在由独立的缓存补测覆盖。表格不代表测试通过或请求实际命中缓存。

### 客户端缓存专项拆分

[regular](../configs/runs/regular.yaml) 使用单端读路径。[full](../configs/runs/full.yaml) 按原顺序选择单端读路径、分层回读、双端刷新。旧 CLI 命令按 Suite 名映射到当前文件。常规索引和覆盖矩阵都只统计新文件。

在早期客户端缓存拆分阶段，regular 保留 75 个任务和 89 个静态排除组合，full 保留 400 个任务和 44 批，release 保留 385 个任务和 40 批。逐项核对场景 ID、定义与契约摘要、顺序、路由、角色绑定、初始挂载、超时与并发设置。除输入来源、Suite 名、生成的组名和相应摘要外未发现差异。发布摘要包含来源路径，因此在核对后将[旧发布清单](../internal/regression/releasehistory/9ac41a7bded877a673586e79f49277159205d45075e441543164197b8f112b7b.yaml)归档并更新了[当前摘要](../configs/runs/release.yaml)。兼容路径只用于选择旧配置或比较计划，发布校验仍按真实清单计算。

### 早期迁移实验

在独立工作副本中逐项改变配置，每项均从同一基线开始。挂载列为计划估算的初始挂载次数。只有缓存成员迁移应用于工作区。

| 变更 | full 执行项 / 场景 | 批次 / 挂载 | 原 release 校验 | 结论 |
|---|---|---|---|---|
| 当时的基线 | 400 / 376 | 44 / 282 | 通过 | 作为对照 |
| member.yaml 原地改为单 Suite | 400 / 376 | 44 / 282 | 通过 | 已迁移，保留路径及 `name: integration` |
| 把 close-to-open 拆到同目录独立文件，按原位置引用 | 400 / 376 | 44 / 282 | 摘要不匹配 | 场景和契约顺序一致，文件路径变更会影响发布摘要 |
| full 不再选择一致性 smoke、cache-smoke 及缓存联测 smoke | 382 / 376 | 41 / 268 | 摘要不匹配 | 会失去 18 次独立执行，未采用 |

缓存成员保留 `profiles: all` 的原有选择语义，当前唯一配置是 `members`。8 个 Case 由同一组编排，每例独立准备缓存成员，无客户端挂载。采用新文件后 `full` 和 `release` 的输入及成员批次摘要变化，发布矩阵摘要不变。历史续跑仍需保留原配置。

拆分 CTO 前先逐项核对引用、环境组合、并发设置和旧命令兼容，再按[发布清单复核流程](regression-quality.md)评审路径变化。即使更名后的数量相同，也需要检查任务身份、顺序、执行契约与资源权限。该次实验未修改 `release.yaml`。

## 逐入口职责

下表为本次快照，列名“项”指独立入口在参考环境下的计划执行项数，包含观察项和能力缺口。Run 栏表示清单引用了该入口，清单可能只选其中部分配置。当前规模和资源约束以[自动生成的索引](generated/suite-index.md)为准。

### [filesystem/existing-mounts.yaml](../configs/suites/filesystem/existing-mounts.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `integration` | 58 | client/integration | 保留 | 跨机已有挂载验收。保留跨用户权限与独立子目录检查。 |
| `quick` | 6 | — | 保留 | 借用双端挂载快速核对 6 项可见性。与 integration 的角色要求不同。 |
| `smoke` | 2 | — | 保留子集 | 单挂载可用性和覆盖写。只用于快速反馈。 |

### [客户端缓存专项](../configs/suites/cache/README.md)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| [cache-refresh](../configs/suites/cache/invalidation.yaml) | 16 | full、release | 已独立 | 双端缓存刷新、路径隔离和读端换代，要求能观察缓存路径。 |
| [cache-read-path](../configs/suites/cache/read-path.yaml) | 33 | full、regular、release | 已独立 | 单客户端缓存路径。122 个候选中有 89 个不适用，保留适用性筛选与必测配置。 |
| [cache-layered-read](../configs/suites/cache/layered.yaml) | 1 | full、release | 已独立 | 验证本地命中、清理和远程回读，须独立缓存目录。 |

### [consistency/](../configs/suites/consistency/)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| [`cache-consistency`](../configs/suites/consistency/visibility.yaml) | 37 | cache/consistency、full、release | 保留 | 带缓存的跨端内容和元数据对照。按 Case 固定不同组合，避免全部相乘。 |
| [`cache-smoke`](../configs/suites/consistency/visibility.yaml) | 12 | full、regular、release、smoke | 保留子集 | 12 项均来自 cache-consistency。供 smoke、regular 快速验证，保留独立会话。 |
| [`close-to-open`](../configs/suites/consistency/close-to-open.yaml) | 35 | full、release 各选 28 项 | 已拆分 | 7 个用例共用 5 种配置，分层缓存的 7 项由缓存补测计划选取。 |
| [`integration`](../configs/suites/consistency/namespace.yaml) | 26 | full、regular、release | 建议改名 | 建议 baseline-visibility。基础跨端可见性及读端缓存参数对照，按原 4 种配置选测。 |
| [`metadata-cache`](../configs/suites/consistency/metadata.yaml) | 13 | full、release | 保留 | 远程缓存与三端写回的元数据参数对照。与 metadata-single 没有相同场景。 |
| [`metadata-single`](../configs/suites/consistency/metadata.yaml) | 18 | full、release | 建议改名 | 建议 metadata-single-factor。双端读侧逐项改变参数，single 指单变量。 |
| [`multi-reader`](../configs/suites/consistency/multi-reader.yaml) | 1 | full、regular、release | 保留 | 一写两读，验证两个读端收敛。三客户端是行为前提。 |
| [`regression`](../configs/suites/consistency/visibility.yaml) | 1 | regular | 保留子集 | regular 只补共享远程配置下的目录树改名。新增完整覆盖放入 cache-consistency。 |
| [`smoke`](../configs/suites/consistency/namespace.yaml) | 2 | full、release、smoke | 保留子集 | 无缓存双端改名与 fsync，是 integration 的两项子集。 |

### [data/read-write.yaml](../configs/suites/data/read-write.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `cache-file-io` | 40 | — | 已独立 | 7 × 5 个双端加 1 × 5 个三端场景。通过矩阵 Run 选测，各档见[缓存计划表](generated/cache-coverage.md)。 |

### [consistency/visibility.yaml](../configs/suites/consistency/visibility.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `cross-client-visibility` | 26 | — | 已独立 | 通用跨端语义对照，5 × 5 + 1。缓存命中、回放和重开分别由专项验证。 |

### [recovery/](../configs/suites/recovery/)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| [`diagnostics`](../configs/suites/recovery/crash-diagnostics.yaml) | 8 | fault/diagnostics、full | 保留 | 仅观察 close 或未同步写在进程中断后的结果。不能计为持久性通过。 |
| [`fault`](../configs/suites/recovery/client-crash.yaml) | 5 | fault/worker-process-fault、full、fault/process-fault、release | 保留 | 同步成功后崩溃恢复，明确验证数据持久性。按节点本地路由执行。 |
| [`integration`](../configs/suites/recovery/writeback.yaml) | 3 | cache/consistency、full、release | 建议改名 | 建议 writeback-restart。验证正常重启后的写回重放、旧块处理和远端持久性。 |
| [`writeback-limited`](../configs/suites/recovery/writeback.yaml) | 2 | cache/observation、full、release | 保留 | 限速或积压下重启。与常规写回复用 2 个 Case，但场景交集为零。 |

### [runs/selftest/](../configs/runs/selftest/)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `full` | 19 | — | 保留 | 同机 19 项上限。不能用它代替跨机 full Run。 |
| `quick` | 6 | — | 保留子集 | 同机双端 6 项常用可见性检查，包含在 standard 中。 |
| `recovery` | 1 | — | 保留子集 | 同机重挂持久性单项，复用 full 的一个场景。 |
| `smoke` | 2 | — | 保留子集 | 同机单端两项基本读写，复用 full 的两个场景。 |
| `standard` | 16 | — | 保留子集 | 同机 16 项常用测试，有独立超时。新增普适行为先选功能套件。 |

### [client/integration.yaml](../configs/runs/client/integration.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `integration` | 32 | client/integration | 保留 | 16 环境动态挂载与临时缓存，补齐已有挂载不提供的能力，含成员中断。 |
| `smoke` | 1 | — | 保留子集 | 单独检查 16 环境动态挂载后的无缓存读取。 |

### [cache/capacity.yaml](../configs/suites/cache/capacity.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `integration` | 4 | full、release | 保留 | 多目录、容量及比例，常规目录即可验证。 |
| `privileged-integration` | 2 | cache/capacity、full、release | 优先拆文件 | 建议 disk-watermark。5% 与 10% 水位需要本地专用磁盘和额外权限。 |

### [cache/](../configs/suites/cache/)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| [`bounded-capacity`](../configs/suites/cache/eviction.yaml) | 1 | full、release | 保留 | 小容量下的缓存循环，独立资源布局有别于成员磁盘水位。 |
| [`fault`](../configs/suites/cache/fallback.yaml) | 2 | fault/worker-process-fault、full、fault/process-fault、release | 保留 | 临时组成员不可用时的客户端读和覆盖写，需进程操作授权。 |
| [`integration`](../configs/suites/cache/fill-policy.yaml) | 10 | full、release | 建议改名 | 建议 isolated-cache-io。验证临时缓存组与客户端的读写、填充和重挂。 |
| [`isolated-clients`](../configs/suites/cache/fill-policy.yaml) | 7 | full、release | 保留 | 在隔离缓存组复测客户端路径。即便复用同一 Case，资源归属仍不同。 |
| [`node-read`](../configs/suites/cache/fill-policy.yaml) | 1 | full、release | 保留 | 读取指定缓存节点，核对节点侧证据。 |
| [`peer-cache`](../configs/suites/cache/isolation.yaml) | 4 | full、release | 保留 | 远程组隔离、节点复用、路径隔离和交接。 |
| [`smoke`](../configs/suites/cache/fill-policy.yaml) | 4 | full、release | 保留子集 | 临时缓存组的 4 项快检，全部包含在同文件 integration 中。 |
| [`writeback-recovery`](../configs/suites/recovery/cache-restart.yaml) | 2 | full、release | 保留 | 成员中断前已刷出和待刷出的写回恢复，区别于客户端重启。 |

### [cache/member.yaml](../configs/suites/cache/member.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `integration` | 8 | full、release | 已原地迁移 | 缓存成员生命周期，无客户端挂载。保留入口名 integration 和原有停机授权。 |

### [filesystem/file.yaml](../configs/suites/filesystem/file.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `integration` | 26 | full、release | 建议改名 | 建议 filesystem-basics。按文件、链接、元数据等主要断言新增用例。 |
| `metadata-boundaries` | 4 | full、release | 保留 | 名称字节边界、符号链接失败、打开句柄与目录访问边界。 |
| `metadata-p0` | 9 | full、release | 建议改名 | 建议 metadata-lifecycle-permissions。覆盖目录生命周期、权限和删除竞争，P0 只表达优先级。 |
| `namespace-integrity` | 3 | full、release | 保留 | 失败改名、跨父目录子树和被拒绝修改后的完整性。 |
| `namespace-parallel` | 7 | full、release | 保留 | 三端并行创建、改名和路径复用，使用独立并发与超时设置。 |
| `namespace-races` | 2 | full、release | 保留 | 三端排他创建和改名删除竞争。与 namespace-parallel 没有相同 Case，且使用轻量客户端。 |
| `regression` | 2 | regular | 保留子集 | regular 补测读写并发和 tar 恢复，各来自 integration 与 tools。 |

### [management/](../configs/suites/management/)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `accounting` | 3 | full、release | 保留 | [目录统计](../configs/suites/management/dirstat.yaml)独立验收。 |
| `integration` | 11 | full、release 按能力选择 | 已拆分 | 子目录 4 项、配额 5 项、预热和回收站各 1 项。配额能力缺口见下。 |

### [filesystem/publication.yaml](../configs/suites/filesystem/publication.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `integration` | 20 | full、release | 建议改名 | 建议 publication-basics。错误码、同名重建、清单首读、目录树及时间戳。 |

### [application/tools.yaml](../configs/suites/application/tools.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `tools` | 3 | full、release | 已是单 Suite | rsync 和 tar 为独立工具依赖，不应成为基础 I/O 前提。 |

### [consistency/concurrent.yaml](../configs/suites/consistency/concurrent.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `continuous` | 1 | full、release | 保留 | 连续截断追加的可见性采样，保留专项运行边界。 |

### [consistency/publication.yaml](../configs/suites/consistency/publication.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `joint-publication` | 13 | full、release | 保留 | 联合发布、热替换和三端重叠写，保留按用例配置的组合。 |

### [consistency/metadata-isolation.yaml](../configs/suites/consistency/metadata-isolation.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `remote-metadata` | 1 | cache/observation、full、release | 保留 | 临时组下元数据验证，便于缓存观察专项单独选取。 |

### [data/concurrent-io.yaml](../configs/suites/data/concurrent-io.yaml)

| 入口 | 项 | Run | 决定 | 新增用例时如何判断 |
|---|---:|---|---|---|
| `data-transitions` | 47 | full、release | 保留 | 截断后重写、别名、目录换代等状态变化，涉及双端和三端操作。 |

## 核对边界

- 逐项对照 53 份 Suite 预览与 11 份 Run 预览。61 份输出逐字节一致。其余为 member、full、release，仅套件说明、配置输入与选择摘要变化。`plan diff` 未发现执行项、顺序、调度和排除项改变。
- 其中 49 个 Suite 在直接使用参考环境时可预览。4 个直接入口在迁移前后都有前置条件限制。恢复的 `fault`、`diagnostics` 需要节点本地进程控制，分别用 `fault/worker-process-fault`、`fault/diagnostics` 的离线路由核对。管理的两条入口需要显式文件系统控制权限，授权参数下离线预览 `accounting` 可选 3 项，`integration` 仍受 4–8 KiB 配额与整数 GiB 工具能力不匹配影响。full 将 5 个配额场景、1 个预热场景和 1 个回收站场景列为能力缺口，均未进入 release。
- 复现重复选择与独立套件覆盖分析见[场景分析命令](scenario-analysis.md#核对单套件与回归计划的交集)。此次未挂载客户端、注入故障或执行真实集群测试。
