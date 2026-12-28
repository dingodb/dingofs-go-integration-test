# DingoFS 周末普通回归与耗时分析

> 本文记录合并前的 370 项普通回归。合并后（`6f20259`）普通回归为 361 项，本文数据仅适用于原测试范围。原始日志和快照保留在本地，仓库未收录 `output/` 目录。

2026 年 12 月 25 日至 28 日，40-dingofs，时间均为北京时间。原始证据保存在 [本轮快照](output/weekend-20261225/)。

## 结论

**普通回归已达到两小时左右。** 40 集群周一完成三轮相同 370 项验证。两轮优化分别用时 2 小时 03 分 03 秒、1 小时 58 分 14 秒，平均 2 小时 00 分 38 秒。最后一轮比当日基线缩短 27 分 51 秒，约 19.1%。每种排法各测一次，尚不能保证每轮在 120 分钟内结束。完整 Full 含 37 项未授权任务，其耗时未验证。

| 实测与终态证据 | 端到端 | 已执行 | 通过 | 失败 | 证据不足 | 挂载 / 释放 |
|---|---:|---:|---:|---:|---:|---:|
| [10:12 基线](output/weekend-20261225/monday/round-2/finished.json) | 2:26:04 | 370 | 351 | 14 | 5 | 270 / 270 |
| [12:38 调整节点与分组](output/weekend-20261225/monday/round-3/finished.json) | 2:03:03 | 370 | 349 | 16 | 5 | 270 / 270 |
| [14:42 再调整启动顺序](output/weekend-20261225/monday/round-4/finished.json) | 1:58:14 | 370 | 351 | 14 | 5 | 270 / 270 |

三轮的程序摘要、完整矩阵摘要和来源集合相同，逐项核对了套件、组、配置、场景、定义和断言契约。共 21 个阶段的回收后状态均为 ready，专用路由没有未核实的回收。三轮均有断言失败，耗时仅代表当前版本在本次失败分布下的真实回归时间。修复产品问题后需重新测量完整通过路径。

## 失败复核结论

按来源逐一匹配后，349 项三轮都通过，13 项三轮都失败，5 项三轮都证据不足，另有 3 项结果波动。最后一轮的 14 项失败由 7 项分层缓存、5 项重命名、1 项重开读旧版本和 1 项归档时间戳组成。[串行对照原始记录](output/weekend-20261225/monday/reader-controls/finished.json)共 18 项，通过 5 项、失败 13 项。追加 3 次预取参数对照，均到达目标观测点且最终仍失败。所有复测在普通回归计时之外，未用来覆盖第一次结果。最后检查[环境状态](output/weekend-20261225/monday/final-state.json)为 ready，锁未持有。

**优先排查分层缓存和目录项失效，这两类占最后一轮 12/14 个失败。**

| 类别 | 证据和复测 | 判断及下一步 |
|---|---|---|
| 分层缓存，7 项持续失败 | 6 项远端读取 65536 字节时块读取也增加 65536，meta.swap_layered 为 4096 字节。3 次额外对照见下方 | 已在 cache.layered_read 上定位到预取产生额外回源。另 6 项指标签名相同，逐个验证后再归为同一缺陷 |
| 重命名，4 项持续失败、3 项波动 | 原始串行参数下单文件、批量和两种目录树均失败。仅关闭 FUSE entry 后 1/4 通过，仅把读端 VFS dentry TTL 调为零后 4/4 通过 | 优先排查读端 VFS 旧目录项与同一 inode 属性刷新。单项各一次的参数对照不证明修复，三端路径仍需分别核验 |
| data.write_during_read_consistency | 串行基线、FUSE 属性超时为零、VFS inode TTL 为零均读到完整 V1。重开成功、4 MiB 长度正确 | 单独改变任一属性超时未消除现象。后续核查新句柄打开后采用的数据版本、文件切片与缓存失效时点 |
| metadata.tar_backup_restore | 三轮及三种串行参数均在归档清单核验失败，硬链接 mtime 应为 1700000000，实际接近恢复时刻 | 需跟踪硬链接创建和恢复时间属性的调用顺序，并核对同一 inode 的最终属性。尚无法区分归档工具与客户端的责任 |
| 权限前置条件，3 项证据不足 | access_revocation、denied_mutations、directory_access_cycle 在读端看到本用户为文件属主 | 缺少独立非属主身份，无法验证预期的拒绝语义。未做账号或映射变更 |
| 写回窗口，2 项证据不足 | stale_stage_no_replay 和 restart_recovery 在检查时目标暂存块已清空 | 未观察到旧块回放所需的前提。未注入故障制造窗口，不能判为通过 |

波动项按三轮的顺序为 meta.batch_namespace_visibility 通过、失败、失败，meta.parallel_rename 失败、失败、通过，meta.cross_parent_replace_read 通过、失败、通过。第三项失败时 from/item-0 应消失但仍能读取 4096 字节。节点顺序与调度均有变化，现有样本不足以单独归因。持续失败的四项重命名场景是单文件旧名、两种缓存模式下的目录树，以及跨父目录子树。

### 分层缓存的预取对照

同一临时客户端配置、同一节点 node41、每次重新挂载，保持 cache.layered_read 断言不变。正式回归使用默认预取值 1。[客户端日志摘录](output/weekend-20261225/monday/prefetch/block-sample.txt)显示 15:44:20.006 写入的 65536 字节块在 15:44:22.086 发生同一块的 async_get_block，位于冷读观测区间 15:44:22.079 至 15:44:22.092 内。该样本可以排除无关块流量导致的误判。

| 临时客户端预取块数 | 冷读远端字节 | 冷读对象 GET 字节 | 第一个失败步骤 |
|---|---:|---:|---|
| [0，第一次](output/weekend-20261225/monday/prefetch/test-0-prefetch-0-summary.json) | 65536 | 0 | warm，复读仍走远端，本地读取为零 |
| [1，默认值](output/weekend-20261225/monday/prefetch/test-1-prefetch-1-summary.json) | 65536 | 65536 | cold，命中远端时仍回源 |
| [0，第二次](output/weekend-20261225/monday/prefetch/test-2-prefetch-0-summary.json) | 65536 | 0 | warm，同第一次 |

与客户端提交 1c98d6ee1 的代码一致。file_reader.cc 第 841 行在启用缓存和预取时提交任务，prefetch_manager.cc 把当前块包含在内，tier_cache.cc 第 183 行优先进入本地预取，local_cache.cc 和 retriever.cc 在本地缺块时触发对象读取。建议客户端排查远端命中与本地预取是否能复用同一份数据，同时满足不重复回源和复读本地命中。单纯关闭预取会让失败转移到下一步，没有改动正式配置或断言。

### 重命名的实测时间线

[读端日志摘录](output/weekend-20261225/monday/reader-controls/lookup-sample.txt)确认生效的 FUSE entry 为 1 秒、VFS dentry 和 inode 属性均为 10 秒。16:41:37.305 枚举原目录，16:41:47.651 查询新名，16:41:47.725 查询旧名仍返回相同 inode，16:41:47.746 直接删除的路径已返回 NotExist。旧名查询距枚举 10.420 秒，恰好仍处于按整秒计算的第 10 秒。结合下文源码与串行对照，最可能的触发条件是路径缓存的有效期边界与新名查询后的属性刷新。缺少服务端逐请求追踪，无法证明每个旧名查询都没有到达 MDS。

## 如何复现

在 go-auto 根目录运行。控制机的 PATH 需要可用的 dingo 和 ssh。下面使用本机已有的 40 集群凭据目录。只跑第二行可生成离线计划，最后一行会在独立目录重新核验后执行。

```bash
export DINGOFS_CREDENTIALS_DIR="$PWD/configs/environments/credentials/cluster40"
python3 tools/ordinary40.py --optimized
python3 tools/ordinary40.py --optimized --execute
```

[执行入口](tools/ordinary40.py)将当前二进制、清单和独立的环境副本保存在 output/ordinary40-*。只调整快照，节点使用原启动路径，控制机使用本地 dingo。round-1 用于离线分组核对，round-2 存放实际报告和 CSV。未通过时优化入口返回非零，检查 finished.json 区分完成但未全过和运行中断。输入矩阵变化后须复核调度范围。正式全量和发布入口未替换。

## 周五中断与周一恢复

**周末未达到两小时目标。** [周五首轮](output/weekend-20261225/round-1.log)前三段 244 项，227 通过、12 失败、5 证据不足。第四段仅 2 项启动，均在回收时出错，该段另 19 项受阻，后三段 105 项未启动。合计 246 项进入执行，124 项未执行。约 57 分钟后中断，不能当作 370 项耗时。第一轮中断让依赖完整轮次标记的后续诊断和优化轮全部退出。周末的定时复核未带来新的完整轮次。

- 直接原因是临时缓存的列表查询经 node40 成功，回收命令在控制机运行时无权执行远端的 /home/dingofs/pkg/dingo。两个客户端卸载成功，但两个临时成员遗留，框架按预期隔离。详见[回收前状态](output/weekend-20261225/round-1/joint.final)。
- 周一核对原 Run ID、进程、挂载、端口、组名、成员 ID 和所有权。两份台账的私有副本仅将控制机 CLI 指向本机已安装的 dingo，使用框架 cache recover 收尾。全局列表前后仅差这两个本轮成员，借用组三个成员在线。目录回收且既有卷存在后，按原 Run ID 完成环境核验。原始失败报告未改动。
- [周一实测](output/weekend-20261225/monday/round-2.log)使用原构建。控制机 CLI 为 3.1 b216c94，节点启动器为 3.1 0f07381，按执行主机区分。Full 摘要与 407 项来源、隔离及断言完全一致。把 21 项临时缓存放到首段。两项曾中断的任务在新一轮均通过并完成独立回收。额外增加的控制机 CLI 可执行性检查已通过 cachegroup 包测试，未替换正在运行的快照。
- 上层目录仍为只读，汇总文档保存在项目根目录。

## 验收口径

本次仅授权普通回归。按 Full 中的来源、配置和用例逐项核对共 407 项。其中 25 项所在批次需要进程故障权限，10 项所在批次需要管理权限（含 7 项能力缺口），2 项需要磁盘夹具，合计排除 37 项。普通回归目标为 **370 项**，不传任何特殊授权。临时缓存和测试客户端仅使用框架按所有权管理的资源。已有卷只做查询与普通测试目录内的数据操作。各轮的执行、未执行、失败和回收情况分开报告。

目标为同一构建、同一普通回归矩阵至少两次完整运行，各轮端到端约 120 分钟。计时从首次环境准入检查开始，到末轮报告与资源回收核对完毕。单独列出构建、事前离线校验、复测。未执行、提前失败或清理不确定的轮次不能用作达标证据。普通回归即使达到目标，也不能据此推断包含受限任务的完整 Full 耗时。

## 本次落地

- Run 选择测试范围，Group 负责客户端资源的准备、复用和回收，Case 通过独立实例目录隔离数据。新用例可声明 `isolation: shared`、`exclusive`、`fresh`。未完成版本审核的用例默认组内独占，缓存指标、故障域等保护仍然生效。
- 删除正式配置中的数字并发额度。环境可选配置 `integration.concurrency`，框架执行时限制资源。允许并行的普通用例默认每组最多同时执行两项。不同来源的显式限制冲突时采用较低值。机器报告保留旧字段。
- 重新构建并核对 Smoke、Regular、Full、Release 及两份缓存矩阵。Full 保留 240 个用例、383 个场景、407 个来源任务和 282 次预计初始挂载。写回恢复的三个单项组原上限为 2，现在按独占策略显示 1。其余 48 个批次上限不变。Full 矩阵摘要为 `ed83501ef36689781e59133e2d1430852a965dc564e0394f9ee51beb8f5bd020`。
- 12 月 22 日的 400 项历史回归为 225 分 47 秒，含 15 项失败、7 项受阻和 3 项证据不足。此次范围不同，不将两者直接相减作为收益。
- [普通回归实验入口](tools/ordinary40.py) 按来源与资源需求分为七段。最终分配依次为临时缓存 21、客户端 203、文件和元数据 64、关闭重开与缓存启动 32、发布一致性 35、独占应用与连续写 4、专用资源 11。关闭重开将四个配置放到同一调度器中。普通组在同一个锁下按真实资源互斥，最多四组，临时缓存最多两组。用例内部断言、数据量、观察窗口和独占约束保持不变。阶段内采用统一超时预算 240 分钟，最后一段沿用原清单超时。实验入口与正式 Full 分离。
- 周五曾把查询交给 node40，周一已改成控制机执行查询与回收。两次均关闭快照中远端历史资源的自动清理。第二轮冒烟和大范围实验在独立临时目录短时复用三台测试节点的 SSH 连接，环境锁通道独立。与调度调整合并验证，单一优化的作用尚需对照。

## 时间节省在哪里

各列均为实际墙钟时间，单位为分和秒。阶段内包含环境申请、挂载、用例、卸载和报告。阶段外的就绪核查与结果核销也计入整轮。阶段间移动了 8 项工作，比较收益以整轮为准。

| 阶段 | 基线 | 优化 | 最终 | 实施变化 |
|---|---:|---:|---:|---|
| 临时缓存 | 22:05 | 23:11 | 23:17 | 21 项单独运行，保留两个独立槽位 |
| 客户端 | 51:03 | 39:10 | 38:17 | 203 项，先调度两个各有 50 次发布窗口的长用例，独占写回组放在末尾 |
| 文件与目录 | 14:11 | 12:37 | 12:27 | 60 项增至 64 项，合入 4 项独立缓存目录检查 |
| 关闭重开与缓存启动 | 04:37 | 11:00 | 07:21 | 28 项增至 32 项，合入 4 项独立成员启动检查 |
| 发布一致性 | 14:19 | 10:26 | 10:30 | 35 项，保留独立种子 20261216 |
| 独占应用与连续写 | 03:10 | 02:18 | 02:17 | 4 项，保持独占 |
| 专用路由 | 36:01 | 23:36 | 23:23 | 19 项减至 11 项，移出的 8 项在上面两段逐项核销 |
| 其他核验 | 00:38 | 00:45 | 00:42 | 以上时长与端到端之差，秒数经四舍五入 |

- 周五从 launch-intent 到 ready 的中位数为 node40 27.78 秒、node41 6.80 秒、node42 3.55 秒。五个适配阶段改为 node41、node42 优先，三端追加 node40。全局替换会改变 9 批场景标识，已排除。临时缓存和专用路由维持原主机顺序，清单里的专用缓存节点不变。
- 关闭重开阶段第一次混排时，4 个客户端组在 0 秒启动，缓存组在 215、433 秒启动。最终排法让两个共用缓存池的组在 0、213 秒依次启动，另 3 个客户端组在 0 秒启动，最后一个在 212 秒启动。两个缓存组没有重叠，阶段缩短 219 秒。多项优化同时存在，整轮差值不能全部归于单一调整。
- 全程使用同一测试程序、断言和一致性观察窗口。原始回归不包含后续的串行诊断或临时预取对照。若要把 120 分钟改为硬上限，需重复验证同一最终排法，并给启动时延及缓存成员离线等待预留余量。

## 自动化验证

已通过 Go 的 config、cli、runner、cases、regression、matrixrun、suiteindex 包测试，另有 executor 的固定与动态资源并发、会话复用、同组并发 4 项测试，以及 Python 普通范围与 40 快速调度 20 项测试。对本次修改涉及的 6 个 Go 包执行 go vet 通过。周一复跑 cachegroup、config、runner 包测试及 cachegroup 的 go vet 通过。增加启动前检查后重新构建，优化入口已离线核对与最后一轮调度一致。三轮集群计时使用加入检查前的同一冻结构建。

## 双端实测

两轮均在同一组内执行 `meta.rename_visibility` 与 `data.fsync_visibility`，两个实例 ID 不同。每轮准备和回收各一次，2 个客户端挂载和释放均成功，重启 0 次，峰值 2，锁恢复 ready。

| 报告 | 结果 | 整轮耗时 | 客户端准备 | 两个用例实际重叠 |
|---|---|---:|---:|---:|
| [12 月 25 日 19 时 45 分](output/runs/1a3d8d8c93730db6af48e4e7ea85f4ea/report.json) | 2/2 通过 | 85.23 秒 | 35.36 秒 | 14.38 秒 |
| [12 月 25 日 19 时 47 分](output/runs/8595245b226af66f287772e5d0033e41/report.json) | 2/2 通过 | 75.39 秒 | 30.10 秒 | 13.57 秒 |

[第一阶段在线预检](output/weekend-20261225/clients-preflight.json) 验证了 129 个 READY 项，另有 89 个静态不适用组合。预检本身不计入通过数。

## 失败与根因记录

| 现象和证据 | 原因与影响 | 处置和复核 |
|---|---|---|
| 控制机默认 SSH 登录未通过 | 40-dingofs 的环境声明与本机已有集群认证目录名称不同 | 通过框架提供的凭据目录选项使用原已配置的同地址、同账号凭据，在线检查通过 |
| [首次冒烟](output/runs/9656e7635fa76641db2a2030941f12bf/report.json) 两项 BLOCKED，卷查询失败 | 控制机无权访问环境指定的 dingo 程序。失败发生在客户端启动前，未执行产品断言 | 核查 node40、41 无本轮进程、挂载及运行目录。node40 的同路径命令能查询到既有卷。改用远端查询 |
| [第二次尝试](output/runs/0a57ce4e07b0baedcefe5520e70c8ada/report.json) 两项 BLOCKED | 前次卷查询异常使环境进入待核验状态，属于同一问题的后续保护 | 按前次 Run ID 提交核验记录，恢复后两轮冒烟均通过。未删除锁文件 |
| CLI 测试拒绝测试目录 | 测试工作区复制了运行时生成的 .adapted 目录，复制后权限与安全校验不符 | 测试夹具排除该运行时目录，保留生产目录权限检查。对应测试已通过 |

### 首轮重命名失败的证据与复核方法

在 dual.no-cache.stage-on 下，三个用例均在写端操作完成后的 10 秒边界失败，符合[已知问题](configs/ci/cluster40-known-issues.yaml)中 rename-old-path 的现象，仍计为失败。这里的 no-cache 指数据缓存，读端元数据缓存需单独核对。

- 单文件在约 10.017 秒时枚举只见 new，旧路径查询仍成功，大小 65,536 字节。失败发生在确认旧名消失的步骤，尚未进入重新创建旧名的步骤。
- 批量操作在约 10.096 秒时，16 对新旧名分别返回相同的 inode，每对 nlink 为 1。对另外 16 个已删除的路径，读端返回 ENOENT。随后目录枚举只展示 16 个新名。差异集中在改名前的名称，单纯按删除失败排查会遗漏这一点。
- 目录树在约 10.042 秒时父目录只列出 new-tree，旧树 6 个路径仍可查询，其中 3 个文件仍可读，3 个目录仍可枚举。只验证父目录列表会误判为通过。

上述调用先后发生，尚不足以确定是 FUSE、VFS 还是元数据服务返回了旧结果。对照复测使用[既有 diagnostics 套件](configs/suites/consistency/metadata.yaml)，串行执行 18 项。固定写端，读端依次使用基线、FUSE entry 超时为零、VFS dentry TTL 为零，另测重新打开与归档的属性参数。组内只变一个读端参数。串行基线若复现，说明并发并非该现象的必要条件。仅参数切换后通过仍需结合客户端请求及 MDS 返回核验，单次通过不能证明已修复。

### 重命名旧名残留的源码线索

客户端报告版本为 `main-1c98d6ee1 [local]`。已核对同级 dingofs 仓库的提交 `1c98d6ee1`。以下引用以该提交为准。运行时可能存在本地构建差异，缺少逐次 MDS 请求记录，暂按高优先级假设处理。

1. 批量用例的读端在相对 10.885 秒时枚举原目录，21.162 秒查 new-00，21.216 秒查 original-00。两次路径查询相隔约 54 毫秒，查询旧名距基线枚举约 10.33 秒。
2. `src/client/vfs/metasystem/mds/metasystem.cc` 第 1242 行附近的 ReadDir 会缓存小文件的目录项，默认阈值为 4 MiB。`src/common/options/client.cc` 中目录项和 inode 属性默认有效期均为 10 秒。`src/utils/time.h` 的 Timestamp 按整秒取值，`dentry_cache.cc` 第 55 行用小于等于判断，实际经过 10 至 11 秒的部分时刻仍可能返回旧名映射。
3. `metasystem.cc` 第 547 行附近的 Lookup 先查目录项及其 inode。属性仍新鲜时可以跳过向 MDS 查询路径。`inode_cache.cc` 第 34 行的 PutIf 在版本未增长时也更新刷新时间，第 148 行的属性有效期判断用严格大于。先查新名可能使同一 inode 的属性重新生效，随后旧名沿用尚未过期的目录项。仅删除的路径没有对应的新名来刷新属性，符合现场差异。
4. 串行复测结果见上文。建议继续核对旧名 Lookup 是否绕过 MDS、目录项失效精度以及 inode 刷新与名称有效性的关系。正式用例继续使用原 10 秒窗口。

### 首轮文件阶段

| Case | 最早异常及证据 | 原因判断和验证 |
|---|---|---|
| data.write_during_read_consistency | verify-v2 的 reopen-content 失败。重开成功且长度均为 4 MiB，持有的句柄与新句柄均读出完整 V1，摘要一致 | 直接原因是新句柄未见 V2，与 reopen-old-content 特征一致。对照读端 FUSE 属性与 VFS inode TTL，仍需区分属性刷新与数据失效 |
| meta.parallel_rename | final 的 peer 检查发现 left-0 本应消失，Stat 成功且能读出 4096 字节 | 三端并行改名的旧名残留。与双端现象相似，但不在相同已知问题规则内，需要独立核验 |
| cache.layered_read | cold-content 核对 65536 字节通过，cold-path 失败。远端读增量 65536、命中 2、未命中 0、本地读 0，同时块读取计数增加 65536 字节 | [JointRead 判定](internal/cachepath/joint.go)要求对象 GET 增量为零。框架读取的是 [block_read 计数](internal/cachepath/object.go)，客户端源码 src/common/blockaccess/block_accesser.cc 第 196、228、258 行涵盖 Get、AsyncGet、Range。已定位失败条件，单凭累计值无法判断是相同请求重复回源、预读还是后台流量。复测应按块 ID 对齐客户端和缓存节点日志，保留原判定 |
| data.writeback_stale_stage_no_replay | new-version 中 V2 发布成功，此时已无可追踪的暂存 V1 块 | [证据判定](internal/cases/stale_stage.go)要求新版本发布时仍存在旧块。该窗口未形成，结果为 INCONCLUSIVE，不能证明旧块回放，也不能证明没有回放。普通复测不主动中断客户端 |
| metadata.access_revocation | grant 步骤检出读端 UID 1003 与该端看到的文件所有者 UID 1003 相同，写端 UID 1005 | 身份映射使读用户本身就是属主，无法验证非属主撤权，结果为 INCONCLUSIVE。需已有的独立非属主身份才能判定。本轮不修改用户、组或映射 |

## 大范围实测

<!-- results-start -->
统计时间为 2026-12-28T16:55:29+08:00。

### 同一来源跨轮核对

| 轮次 | 分组 | 分钟 | 距 120 分钟 | 已登记 | 执行标记 | 通过 |
|---|---|---:|---:|---:|---:|---:|
|round-2|分组基线|146.07|+26.07|370|370|351|
|round-3|优化|123.06|+3.06|370|370|349|
|round-4|优化并优先启动缓存|118.23|-1.77|370|370|351|

下表仅列出至少一轮未通过的来源。负时间差表示用时短于目标，仍需结合未执行项和失败步骤判读。

| Case | Profile | 套件及来源 |monday/round-2|monday/round-3|monday/round-4|
|---|---|---|---|---|---|
|metadata.tar_backup_restore|dual.no-cache.stage-off|tools · suites/application/tools.yaml|FAIL|FAIL|FAIL|
|cache.layered_path_isolation|dual.layered-cache|cache-refresh · suites/cache/invalidation.yaml|FAIL|FAIL|FAIL|
|cache.layered_peer_handoff|dual.layered-cache|cache-refresh · suites/cache/invalidation.yaml|FAIL|FAIL|FAIL|
|cache.refresh_layered_cycles|dual.layered-cache|cache-refresh · suites/cache/invalidation.yaml|FAIL|FAIL|FAIL|
|cache.refresh_layered_recreate|dual.layered-cache|cache-refresh · suites/cache/invalidation.yaml|FAIL|FAIL|FAIL|
|cache.refresh_layered_replace|dual.layered-cache|cache-refresh · suites/cache/invalidation.yaml|FAIL|FAIL|FAIL|
|cache.layered_read|single.layered-cache|cache-layered-read · suites/cache/layered.yaml|FAIL|FAIL|FAIL|
|meta.batch_namespace_visibility|dual.no-cache.stage-on|integration · suites/consistency/namespace.yaml|PASS|FAIL|FAIL|
|meta.directory_tree_rename_visibility|dual.no-cache.stage-on|integration · suites/consistency/namespace.yaml|FAIL|FAIL|FAIL|
|meta.rename_recreate_old_visibility|dual.no-cache.stage-on|integration · suites/consistency/namespace.yaml|FAIL|FAIL|FAIL|
|meta.swap_layered|dual.layered-cache|joint-publication · suites/consistency/publication.yaml|FAIL|FAIL|FAIL|
|meta.directory_tree_rename_visibility|dual.shared-remote.fill-on-write|cache-consistency · suites/consistency/visibility.yaml|FAIL|FAIL|FAIL|
|metadata.directory_access_cycle|dual.no-cache.stage-off|metadata-boundaries · suites/filesystem/attribute.yaml|INCONCLUSIVE|INCONCLUSIVE|INCONCLUSIVE|
|data.write_during_read_consistency|dual.no-cache.stage-off|integration · suites/filesystem/file.yaml|FAIL|FAIL|FAIL|
|metadata.denied_mutations|dual.no-cache.stage-off|namespace-integrity · suites/filesystem/namespace.yaml|INCONCLUSIVE|INCONCLUSIVE|INCONCLUSIVE|
|meta.cross_parent_subtree|triple.no-cache.stage-off|namespace-integrity · suites/filesystem/namespace.yaml|FAIL|FAIL|FAIL|
|meta.cross_parent_replace_read|triple.no-cache.stage-off|namespace-parallel · suites/filesystem/namespace.yaml|PASS|FAIL|PASS|
|meta.parallel_rename|triple.no-cache.stage-off|namespace-parallel · suites/filesystem/namespace.yaml|FAIL|FAIL|PASS|
|metadata.access_revocation|dual.no-cache.stage-off|metadata-p0 · suites/filesystem/permission.yaml|INCONCLUSIVE|INCONCLUSIVE|INCONCLUSIVE|
|data.writeback_restart_recovery|dual.local-writeback.all-suffixes|integration · suites/recovery/writeback.yaml|INCONCLUSIVE|INCONCLUSIVE|INCONCLUSIVE|
|data.writeback_stale_stage_no_replay|triple.local-writeback.all-suffixes|integration · suites/recovery/writeback.yaml|INCONCLUSIVE|INCONCLUSIVE|INCONCLUSIVE|

### monday/round-2 · 分组基线

端到端 146.07 分钟，阶段记录合计 370 项，执行标记 370 项，通过 351 项。需对照失败步骤和回收证据判定是否可比。

| 阶段 | 计划 | 执行标记 | 分钟 | 结果 |
|---|---:|---:|---:|---|
|[joint](output/weekend-20261225/monday/round-2/joint.csv)|21|21|22.08|PASS 21|
|[clients](output/weekend-20261225/monday/round-2/clients.csv)|203|203|51.05|FAIL 4，PASS 199|
|[files](output/weekend-20261225/monday/round-2/files.csv)|60|60|14.18|FAIL 8，INCONCLUSIVE 5，PASS 47|
|[cto](output/weekend-20261225/monday/round-2/cto.csv)|28|28|4.62|PASS 28|
|[publication](output/weekend-20261225/monday/round-2/publication.csv)|35|35|14.32|FAIL 1，PASS 34|
|[barriers](output/weekend-20261225/monday/round-2/barriers.csv)|4|4|3.17|FAIL 1，PASS 3|
|[special](output/weekend-20261225/monday/round-2/special.csv)|19|19|36.02|PASS 19|

已完成 Run 的 Group 平均并发按首组启动至末组结束的区间计算，包含准备和回收。复用任务指同一客户端会话内首项之后的任务。准备和回收为各会话累计工时，存在重叠。

| Run | 组数 | 平均并发 | 峰值 | 仅一组运行的分钟数 | 挂载 / 释放 | 复用任务 | 准备和回收累计分钟 | 最长 Group |
|---|---:|---:|---:|---:|---:|---:|---:|---|
|integration|2|1.00|1|5.59|0 / 0|0|0.00|integration--capacity · 171.3 秒|
|cto|4|3.88|4|0.06|8 / 8|24|1.86|close-to-open--dual.shared-remote.fill-on-write · 262.6 秒|
|integration|1|1.00|1|2.67|4 / 4|1|0.34|integration--subdir-scope · 160.2 秒|
|joint|21|1.91|2|2.02|26 / 26|0|9.60|isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity · 179.8 秒|
|files|33|3.17|4|2.87|81 / 81|27|11.58|cache-refresh--dual.shared-remote.fill-on-write · 227.1 秒|
|node-startup|1|1.00|1|3.42|0 / 0|0|0.00|node-startup--members-startup-dingo-args · 205.4 秒|
|bounded-capacity|1|1.00|1|3.47|1 / 1|0|0.49|bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle · 208.3 秒|
|integration|1|1.00|1|2.07|3 / 3|1|0.41|integration--subdir-nested · 124.4 秒|
|remote-metadata|1|1.00|1|2.73|2 / 2|0|0.50|remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix · 163.7 秒|
|peer-cache|4|1.00|1|9.35|8 / 8|0|1.74|peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff · 145.6 秒|
|publication|19|1.87|4|8.41|39 / 39|16|8.43|joint-publication--triple.no-cache.stage-off · 228.4 秒|
|node-read|1|1.00|1|2.06|1 / 1|0|0.50|node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read · 123.5 秒|
|node-startup|1|1.00|1|3.36|0 / 0|0|0.00|node-startup--members-startup-dingo-mixed · 201.9 秒|
|clients|44|2.45|4|24.03|93 / 93|159|18.39|data-transitions--triple.no-cache.stage-off · 833.7 秒|
|barriers|2|1.00|1|2.91|4 / 4|2|0.71|tools--dual.no-cache.stage-off · 93.0 秒|

已记录的用例中耗时最长的五项如下。并行窗口重叠，不能相加。

- data.generation_invalidation_matrix / triple.layered-cache · 559.2 秒
- data.generation_invalidation_matrix / triple.local-writeback.default-suffix · 558.3 秒
- metadata.cross_client_manifest_10k / dual.no-cache.stage-off · 180.3 秒
- cache_node.member_list / members-startup-dingo-args · 117.4 秒
- data.manifest_first_read / triple.no-cache.stage-off · 114.6 秒

**异常首个步骤**（过程记录，最终结果以各阶段报告为准）

- [metadata.access_revocation / dual.no-cache.stage-off](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/a6544facd0346a5baacb9888ce626eb6-result.json) · INCONCLUSIVE · grant · 需核对步骤日志与客户端证据
- [meta.cross_parent_subtree / triple.no-cache.stage-off](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/98f4e333e41832a5297790a888ff5790-result.json) · FAIL · publish · hot 期望 true，实际 false
- [metadata.denied_mutations / dual.no-cache.stage-off](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/2f1ca6c163cdecee87ca544420c340a8-result.json) · INCONCLUSIVE · identity · 需核对步骤日志与客户端证据
- [metadata.directory_access_cycle / dual.no-cache.stage-off](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/33e859eb43ad7780069e2078985dd43d-result.json) · INCONCLUSIVE · grant · 需核对步骤日志与客户端证据
- [meta.parallel_rename / triple.no-cache.stage-off](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/3ac8cb7ad650678e121384546aa53ea3-result.json) · FAIL · final · peer 期望 true，实际 false
- [cache.layered_read / single.layered-cache](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/e2cbbe440ffc57dad23dbba911c39740-result.json) · FAIL · cold · 远端读取 65536，本地读取 0，块读取 65536 字节
- [cache.refresh_layered_recreate / dual.layered-cache](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/b30f142c100422e7ff7cebb931244bb0-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [cache.layered_path_isolation / dual.layered-cache](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/24e1e1f69d22a8bcda0db3c9f6a01aff-result.json) · FAIL · left-first · 见原报告 期望 true，实际 false
- [cache.layered_peer_handoff / dual.layered-cache](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/87539134876e71b1dae171ee08bbb616-result.json) · FAIL · b-before · 见原报告 期望 true，实际 false
- [cache.refresh_layered_cycles / dual.layered-cache](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/d0a8615dc8f8d59d96c1bd8e5ead68bc-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [cache.refresh_layered_replace / dual.layered-cache](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/489704daa5c321652b71eff4326d826a-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [data.writeback_stale_stage_no_replay / triple.local-writeback.all-suffixes](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/c1ba66a396523d66dc9cf49034788424-result.json) · INCONCLUSIVE · new-version · V2 发布后未观察到仍在暂存的 V1 块，无法验证旧块回放
- [data.writeback_restart_recovery / dual.local-writeback.all-suffixes](output/weekend-20261225/monday/round-2/output/runs/611bd64240285c8bbd002a3278f0d5bb/c7910c463a4865b6b2411a649d770d41-result.json) · INCONCLUSIVE · 待核验 · 需核对步骤日志与客户端证据
- [meta.swap_layered / dual.layered-cache](output/weekend-20261225/monday/round-2/output/runs/b3835243d99360890a993651abd67852/afe1d4c4385d4427be2ccfff3d747391-result.json) · FAIL · warm · 见原报告 期望 true，实际 false
- [data.write_during_read_consistency / dual.no-cache.stage-off](output/weekend-20261225/monday/round-2/output/runs/df8b481af70e30154616b347b876cacd/07d231c75723bf1307b137b25e22fa64-result.json) · FAIL · verify-v2 · reopen-content 期望 4194304 bytes, offset=0 byte=0xca，实际 4194304 bytes, offset=0 byte=0x35
- [meta.rename_recreate_old_visibility / dual.no-cache.stage-on](output/weekend-20261225/monday/round-2/output/runs/df8b481af70e30154616b347b876cacd/254219d28aeace40c84c51b186e034ad-result.json) · FAIL · verify-rename · 10.01 秒后旧路径仍存在，errno 0
- [meta.directory_tree_rename_visibility / dual.no-cache.stage-on](output/weekend-20261225/monday/round-2/output/runs/df8b481af70e30154616b347b876cacd/b9e64e9dba0ef0b4badab77ad48a657f-result.json) · FAIL · verify-rename · 10.05 秒后路径差异 still-present × 6，still-readable × 3，readdir-still-present × 3
- [meta.directory_tree_rename_visibility / dual.shared-remote.fill-on-write](output/weekend-20261225/monday/round-2/output/runs/df8b481af70e30154616b347b876cacd/8e9dfd6c0a25cb15921c6c200c1be78a-result.json) · FAIL · verify-rename · 10.04 秒后路径差异 still-present × 6，still-readable × 3，readdir-still-present × 3
- [metadata.tar_backup_restore / dual.no-cache.stage-off](output/weekend-20261225/monday/round-2/output/runs/ff3cd4d607f76c696af27f50475fc74a/1e6e52f01fa428011d4c6e559cd417fc-result.json) · FAIL · verify · archive-manifest 期望 true，实际 false

### monday/round-3 · 优化

端到端 123.06 分钟，阶段记录合计 370 项，执行标记 370 项，通过 349 项。需对照失败步骤和回收证据判定是否可比。

| 阶段 | 计划 | 执行标记 | 分钟 | 结果 |
|---|---:|---:|---:|---|
|[joint](output/weekend-20261225/monday/round-3/joint.csv)|21|21|23.18|PASS 21|
|[clients](output/weekend-20261225/monday/round-3/clients.csv)|203|203|39.17|FAIL 5，PASS 198|
|[files](output/weekend-20261225/monday/round-3/files.csv)|64|64|12.62|FAIL 9，INCONCLUSIVE 5，PASS 50|
|[cto](output/weekend-20261225/monday/round-3/cto.csv)|32|32|11.00|PASS 32|
|[publication](output/weekend-20261225/monday/round-3/publication.csv)|35|35|10.43|FAIL 1，PASS 34|
|[barriers](output/weekend-20261225/monday/round-3/barriers.csv)|4|4|2.30|FAIL 1，PASS 3|
|[special](output/weekend-20261225/monday/round-3/special.csv)|11|11|23.60|PASS 11|

已完成 Run 的 Group 平均并发按首组启动至末组结束的区间计算，包含准备和回收。复用任务指同一客户端会话内首项之后的任务。准备和回收为各会话累计工时，存在重叠。

| Run | 组数 | 平均并发 | 峰值 | 仅一组运行的分钟数 | 挂载 / 释放 | 复用任务 | 准备和回收累计分钟 | 最长 Group |
|---|---:|---:|---:|---:|---:|---:|---:|---|
|cto|6|2.03|4|7.05|8 / 8|24|0.88|close-to-open--dual.local-read.stage-off · 224.4 秒|
|bounded-capacity|1|1.00|1|3.46|1 / 1|0|0.51|bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle · 207.6 秒|
|peer-cache|4|1.00|1|9.62|8 / 8|0|1.78|peer-cache--dual.isolated-remote.fill-on-write--cache.remote_path_isolation · 160.0 秒|
|files|35|3.44|4|1.47|81 / 81|27|8.06|namespace-parallel--triple.no-cache.stage-off · 201.8 秒|
|publication|19|1.86|4|5.94|39 / 39|16|3.43|joint-publication--triple.no-cache.stage-off · 220.3 秒|
|clients|44|2.79|4|14.67|93 / 93|159|10.00|data-transitions--triple.no-cache.stage-off · 850.5 秒|
|joint|21|1.92|2|1.90|26 / 26|0|9.28|isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity · 200.9 秒|
|integration|1|1.00|1|1.99|3 / 3|1|0.39|integration--subdir-nested · 119.1 秒|
|remote-metadata|1|1.00|1|2.72|2 / 2|0|0.56|remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix · 163.4 秒|
|barriers|2|1.00|1|2.12|4 / 4|2|0.25|tools--dual.no-cache.stage-off · 65.3 秒|
|integration|1|1.00|1|2.87|4 / 4|1|0.63|integration--subdir-scope · 172.0 秒|
|node-read|1|1.00|1|2.06|1 / 1|0|0.45|node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read · 123.3 秒|

已记录的用例中耗时最长的五项如下。并行窗口重叠，不能相加。

- data.generation_invalidation_matrix / triple.layered-cache · 564.3 秒
- data.generation_invalidation_matrix / triple.local-writeback.default-suffix · 550.6 秒
- metadata.cross_client_manifest_10k / dual.no-cache.stage-off · 134.4 秒
- cache_node.member_list / members-startup-dingo-mixed · 122.6 秒
- cache_node.member_list / members-startup-dingo-args · 120.8 秒

**异常首个步骤**（过程记录，最终结果以各阶段报告为准）

- [metadata.access_revocation / dual.no-cache.stage-off](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/9d430b522dbc4910ec06fc6b1dcd90b1-result.json) · INCONCLUSIVE · grant · 需核对步骤日志与客户端证据
- [meta.cross_parent_subtree / triple.no-cache.stage-off](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/c6035cdebba5fd08b14c9fdfb28c6e1b-result.json) · FAIL · publish · hot 期望 true，实际 false
- [metadata.denied_mutations / dual.no-cache.stage-off](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/607d88ef0b5ea74fed2115caec8f0e16-result.json) · INCONCLUSIVE · identity · 需核对步骤日志与客户端证据
- [metadata.directory_access_cycle / dual.no-cache.stage-off](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/e49f4d6ed2afdd1a0bbbb3e4916ed8ff-result.json) · INCONCLUSIVE · grant · 需核对步骤日志与客户端证据
- [meta.parallel_rename / triple.no-cache.stage-off](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/73fed9237cb8a7bd513dd67510607cfc-result.json) · FAIL · final · owner 期望 true，实际 false
- [meta.cross_parent_replace_read / triple.no-cache.stage-off](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/cc4b2006532e8d50e1a7e9e7d7803391-result.json) · FAIL · final · peer 期望 true，实际 false
- [cache.layered_read / single.layered-cache](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/75a84dcbc638d2767794cc4aae84d5fa-result.json) · FAIL · cold · 远端读取 65536，本地读取 0，块读取 65536 字节
- [cache.refresh_layered_recreate / dual.layered-cache](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/1aac936741de4b4710a5ed2360505494-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [cache.layered_path_isolation / dual.layered-cache](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/2e42ca7e9672c4a6c22cabc5371fbb53-result.json) · FAIL · left-first · 见原报告 期望 true，实际 false
- [cache.layered_peer_handoff / dual.layered-cache](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/5a11121fd88682d88c1114beb49f758f-result.json) · FAIL · b-before · 见原报告 期望 true，实际 false
- [cache.refresh_layered_cycles / dual.layered-cache](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/b611511d1e6043efe5fbac910a650f40-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [cache.refresh_layered_replace / dual.layered-cache](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/2ca972ff9f93b4cf267bcc3184ee4514-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [data.writeback_stale_stage_no_replay / triple.local-writeback.all-suffixes](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/af451e8a124da5e4deffe2c3c9e1ccfc-result.json) · INCONCLUSIVE · new-version · V2 发布后未观察到仍在暂存的 V1 块，无法验证旧块回放
- [data.writeback_restart_recovery / dual.local-writeback.all-suffixes](output/weekend-20261225/monday/round-3/output/runs/49f46f1c053f894153b0437d3dec05e9/5001e54747016250014e5dcf0a363ae2-result.json) · INCONCLUSIVE · 待核验 · 需核对步骤日志与客户端证据
- [meta.swap_layered / dual.layered-cache](output/weekend-20261225/monday/round-3/output/runs/57fade9b91fcbfd4c52be61c772767dd/7d71ccedf5013110b51634e1d5f74626-result.json) · FAIL · warm · 见原报告 期望 true，实际 false
- [data.write_during_read_consistency / dual.no-cache.stage-off](output/weekend-20261225/monday/round-3/output/runs/63d496901cf36fc5ac31eb57ff7b9b5d/6f589b7d843e346d19258965cb5f7759-result.json) · FAIL · verify-v2 · reopen-content 期望 4194304 bytes, offset=0 byte=0xca，实际 4194304 bytes, offset=0 byte=0x35
- [meta.rename_recreate_old_visibility / dual.no-cache.stage-on](output/weekend-20261225/monday/round-3/output/runs/63d496901cf36fc5ac31eb57ff7b9b5d/91066579af1f590ca6b4dd55909cab74-result.json) · FAIL · verify-rename · 10.02 秒后旧路径仍存在，errno 0
- [meta.batch_namespace_visibility / dual.no-cache.stage-on](output/weekend-20261225/monday/round-3/output/runs/63d496901cf36fc5ac31eb57ff7b9b5d/5b45e62dbd17e7a92302ffa9df696d7a-result.json) · FAIL · verify-mutate · 10.13 秒后路径差异 still-present × 16
- [meta.directory_tree_rename_visibility / dual.no-cache.stage-on](output/weekend-20261225/monday/round-3/output/runs/63d496901cf36fc5ac31eb57ff7b9b5d/792bfb27c84b5016de9a14be6d16cfb0-result.json) · FAIL · verify-rename · 10.05 秒后路径差异 still-present × 6，still-readable × 3，readdir-still-present × 3
- [meta.directory_tree_rename_visibility / dual.shared-remote.fill-on-write](output/weekend-20261225/monday/round-3/output/runs/63d496901cf36fc5ac31eb57ff7b9b5d/9619efb01596032c97313c1c407603f6-result.json) · FAIL · verify-rename · 10.05 秒后路径差异 still-present × 6，still-readable × 3，readdir-still-present × 3
- [metadata.tar_backup_restore / dual.no-cache.stage-off](output/weekend-20261225/monday/round-3/output/runs/9fccaffd4f082218d686a06c32f44c4c/cb863ec84993005a004fa68c7e2765f6-result.json) · FAIL · verify · archive-manifest 期望 true，实际 false

### monday/round-4 · 优化并优先启动缓存

端到端 118.23 分钟，阶段记录合计 370 项，执行标记 370 项，通过 351 项。需对照失败步骤和回收证据判定是否可比。

| 阶段 | 计划 | 执行标记 | 分钟 | 结果 |
|---|---:|---:|---:|---|
|[joint](output/weekend-20261225/monday/round-4/joint.csv)|21|21|23.28|PASS 21|
|[clients](output/weekend-20261225/monday/round-4/clients.csv)|203|203|38.28|FAIL 5，PASS 198|
|[files](output/weekend-20261225/monday/round-4/files.csv)|64|64|12.45|FAIL 7，INCONCLUSIVE 5，PASS 52|
|[cto](output/weekend-20261225/monday/round-4/cto.csv)|32|32|7.35|PASS 32|
|[publication](output/weekend-20261225/monday/round-4/publication.csv)|35|35|10.50|FAIL 1，PASS 34|
|[barriers](output/weekend-20261225/monday/round-4/barriers.csv)|4|4|2.28|FAIL 1，PASS 3|
|[special](output/weekend-20261225/monday/round-4/special.csv)|11|11|23.38|PASS 11|

已完成 Run 的 Group 平均并发按首组启动至末组结束的区间计算，包含准备和回收。复用任务指同一客户端会话内首项之后的任务。准备和回收为各会话累计工时，存在重叠。

| Run | 组数 | 平均并发 | 峰值 | 仅一组运行的分钟数 | 挂载 / 释放 | 复用任务 | 准备和回收累计分钟 | 最长 Group |
|---|---:|---:|---:|---:|---:|---:|---:|---|
|integration|1|1.00|1|3.14|4 / 4|1|0.59|integration--subdir-scope · 188.3 秒|
|files|35|3.43|4|1.41|81 / 81|27|7.44|namespace-parallel--triple.no-cache.stage-off · 203.3 秒|
|joint|21|1.91|2|2.10|26 / 26|0|9.49|isolated-clients--dual.isolated-remote.cto--meta.remote_cache_rename_overwrite_atomicity · 184.0 秒|
|node-read|1|1.00|1|1.93|1 / 1|0|0.42|node-read--single.isolated-remote.fill-on-read--cache.joint_remote_node_read · 115.8 秒|
|cto|6|3.01|4|0.10|8 / 8|24|0.59|close-to-open--dual.shared-remote.fill-on-write · 218.9 秒|
|barriers|2|1.00|1|2.11|4 / 4|2|0.22|tools--dual.no-cache.stage-off · 65.4 秒|
|remote-metadata|1|1.00|1|2.66|2 / 2|0|0.57|remote-metadata--dual.isolated-remote.fill-on-write--meta.remote_metadata_matrix · 159.7 秒|
|clients|44|2.77|4|14.57|93 / 93|159|9.38|data-transitions--triple.no-cache.stage-off · 837.1 秒|
|integration|1|1.00|1|2.12|3 / 3|1|0.36|integration--subdir-nested · 127.3 秒|
|publication|19|1.87|4|6.00|39 / 39|16|3.54|joint-publication--triple.no-cache.stage-off · 215.4 秒|
|peer-cache|4|1.00|1|9.35|8 / 8|0|1.70|peer-cache--dual.isolated-remote.fill-on-write--cache.remote_peer_handoff · 151.6 秒|
|bounded-capacity|1|1.00|1|3.28|1 / 1|0|0.38|bounded-capacity--single.isolated-remote.capacity-2mib--cache.joint_remote_capacity_cycle · 196.6 秒|

已记录的用例中耗时最长的五项如下。并行窗口重叠，不能相加。

- data.generation_invalidation_matrix / triple.layered-cache · 545.9 秒
- data.generation_invalidation_matrix / triple.local-writeback.default-suffix · 544.4 秒
- metadata.cross_client_manifest_10k / dual.no-cache.stage-off · 135.2 秒
- cache_node.member_list / members-startup-dingo-mixed · 125.0 秒
- cache_node.member_list / members-startup-dingo-args · 122.4 秒

**异常首个步骤**（过程记录，最终结果以各阶段报告为准）

- [metadata.access_revocation / dual.no-cache.stage-off](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/c781d67679f3d880d74e4d5acd7d2b55-result.json) · INCONCLUSIVE · grant · 需核对步骤日志与客户端证据
- [meta.cross_parent_subtree / triple.no-cache.stage-off](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/b444ebe3960c5ac1204827d074086fa8-result.json) · FAIL · publish · hot 期望 true，实际 false
- [metadata.denied_mutations / dual.no-cache.stage-off](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/9d9ab57ac81f84ee35b8401b6c5dd6c0-result.json) · INCONCLUSIVE · identity · 需核对步骤日志与客户端证据
- [metadata.directory_access_cycle / dual.no-cache.stage-off](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/e40faac33b781ada9022157895ab6dbc-result.json) · INCONCLUSIVE · grant · 需核对步骤日志与客户端证据
- [cache.layered_read / single.layered-cache](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/5a063fc2c646165e2e6f4c79e25e1802-result.json) · FAIL · cold · 远端读取 65536，本地读取 0，块读取 65536 字节
- [cache.refresh_layered_recreate / dual.layered-cache](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/f825edce01070deeb518a46c6d1d04c1-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [cache.layered_path_isolation / dual.layered-cache](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/c7a61308accee03cb041b63ff1609c25-result.json) · FAIL · left-first · 见原报告 期望 true，实际 false
- [cache.layered_peer_handoff / dual.layered-cache](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/c5f0898f61c8124f351221c877ebc62a-result.json) · FAIL · b-before · 见原报告 期望 true，实际 false
- [cache.refresh_layered_cycles / dual.layered-cache](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/7fc3ae5cdee3afdb80e5327fc390f8b3-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [cache.refresh_layered_replace / dual.layered-cache](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/8c1aae1a7a657c93772a828b1dd3e4eb-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [data.writeback_stale_stage_no_replay / triple.local-writeback.all-suffixes](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/c5091c6b600076f20a32e1581160fc92-result.json) · INCONCLUSIVE · new-version · V2 发布后未观察到仍在暂存的 V1 块，无法验证旧块回放
- [data.writeback_restart_recovery / dual.local-writeback.all-suffixes](output/weekend-20261225/monday/round-4/output/runs/0c752589e7c1cf2e5aa8c9e30b6774e6/129c93e942379347705f16d99a7fcfa0-result.json) · INCONCLUSIVE · 待核验 · 需核对步骤日志与客户端证据
- [metadata.tar_backup_restore / dual.no-cache.stage-off](output/weekend-20261225/monday/round-4/output/runs/8a38b4f97ca2b12bde878611be1faffd/ced8e1db32c908193ad7f3f3dde14c78-result.json) · FAIL · verify · archive-manifest 期望 true，实际 false
- [data.write_during_read_consistency / dual.no-cache.stage-off](output/weekend-20261225/monday/round-4/output/runs/8d1d414f4644c88077a06d14122a92d5/776dfb442337c8c11b5c2900d5424147-result.json) · FAIL · verify-v2 · reopen-content 期望 4194304 bytes, offset=0 byte=0xca，实际 4194304 bytes, offset=0 byte=0x35
- [meta.rename_recreate_old_visibility / dual.no-cache.stage-on](output/weekend-20261225/monday/round-4/output/runs/8d1d414f4644c88077a06d14122a92d5/5583f98f788a6a323db327429d6f70f9-result.json) · FAIL · verify-rename · 10.01 秒后旧路径仍存在，errno 0
- [meta.batch_namespace_visibility / dual.no-cache.stage-on](output/weekend-20261225/monday/round-4/output/runs/8d1d414f4644c88077a06d14122a92d5/227c016b97367f4a15a246f7724b9fea-result.json) · FAIL · verify-mutate · 10.12 秒后路径差异 still-present × 16
- [meta.directory_tree_rename_visibility / dual.no-cache.stage-on](output/weekend-20261225/monday/round-4/output/runs/8d1d414f4644c88077a06d14122a92d5/1f82ceb0c01fab7d9847afd5149d350a-result.json) · FAIL · verify-rename · 10.05 秒后路径差异 still-present × 6，still-readable × 3，readdir-still-present × 3
- [meta.directory_tree_rename_visibility / dual.shared-remote.fill-on-write](output/weekend-20261225/monday/round-4/output/runs/8d1d414f4644c88077a06d14122a92d5/4e5f560c778753fda15405f9f6569302-result.json) · FAIL · verify-rename · 10.05 秒后路径差异 still-present × 6，still-readable × 3，readdir-still-present × 3
- [meta.swap_layered / dual.layered-cache](output/weekend-20261225/monday/round-4/output/runs/9d1f5efb98a5ffe5d18387e729e784e8/ba0d100dae9f2b36cac3b220616ab431-result.json) · FAIL · warm · 见原报告 期望 true，实际 false

### round-1 · 初始分组

该轮已中断，不能用于整轮计时验收。

| 阶段 | 计划 | 执行标记 | 分钟 | 结果 |
|---|---:|---:|---:|---|
|[clients](output/weekend-20261225/round-1/clients.csv)|129|129|31.68|FAIL 3，PASS 126|
|[files](output/weekend-20261225/round-1/files.csv)|87|87|18.62|FAIL 9，INCONCLUSIVE 5，PASS 73|
|[cto](output/weekend-20261225/round-1/cto.csv)|28|28|4.83|PASS 28|
|joint|21|—|—|当时回收失败，整轮中断|
|publication|35|—|—|未启动|
|barriers|51|—|—|未启动|
|special|19|—|—|未启动|

已完成 Run 的 Group 平均并发按首组启动至末组结束的区间计算，包含准备和回收。复用任务指同一客户端会话内首项之后的任务。准备和回收为各会话累计工时，存在重叠。

| Run | 组数 | 平均并发 | 峰值 | 仅一组运行的分钟数 | 挂载 / 释放 | 复用任务 | 准备和回收累计分钟 | 最长 Group |
|---|---:|---:|---:|---:|---:|---:|---:|---|
|clients|38|2.87|4|11.38|78 / 78|91|22.24|integration--dual.no-cache.stage-on · 650.9 秒|
|cto|4|3.73|4|0.22|8 / 8|24|1.70|close-to-open--dual.shared-remote.fill-on-write · 277.1 秒|
|files|36|3.28|4|3.06|87 / 87|51|14.56|integration--dual.no-cache.stage-off · 561.4 秒|

已记录的用例中耗时最长的五项如下。并行窗口重叠，不能相加。

- data.generation_invalidation_matrix / triple.layered-cache · 559.1 秒
- data.generation_invalidation_matrix / triple.local-writeback.default-suffix · 554.6 秒
- metadata.cross_client_manifest_10k / dual.no-cache.stage-off · 172.6 秒
- data.chunk_boundary_partial_overwrite / dual.no-cache.stage-on · 125.7 秒
- meta.readdir_pagination_large_dir / dual.no-cache.stage-on · 92.2 秒

**异常首个步骤**（过程记录，最终结果以各阶段报告为准）

- [meta.rename_recreate_old_visibility / dual.no-cache.stage-on](output/weekend-20261225/round-1/output/runs/3ab97717afbbfa1821eab5f0a4f935e3/466c7513e196d8faa530c3dc96d13ee5-result.json) · FAIL · verify-rename · 10.02 秒后旧路径仍存在，errno 0
- [meta.batch_namespace_visibility / dual.no-cache.stage-on](output/weekend-20261225/round-1/output/runs/3ab97717afbbfa1821eab5f0a4f935e3/685e38f33e1607e9a4e093163eab497d-result.json) · FAIL · verify-mutate · 10.10 秒后路径差异 still-present × 16
- [meta.directory_tree_rename_visibility / dual.no-cache.stage-on](output/weekend-20261225/round-1/output/runs/3ab97717afbbfa1821eab5f0a4f935e3/fce595168210f16d791fb69a5f77c3be-result.json) · FAIL · verify-rename · 10.04 秒后路径差异 still-present × 6，still-readable × 3，readdir-still-present × 3
- [data.write_during_read_consistency / dual.no-cache.stage-off](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/6e90ff9cf464c768cac13492a84652d9-result.json) · FAIL · verify-v2 · reopen-content 期望 4194304 bytes, offset=0 byte=0xca，实际 4194304 bytes, offset=0 byte=0x35
- [metadata.access_revocation / dual.no-cache.stage-off](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/24ed6d6b044ba846a3371e9df7c9ac49-result.json) · INCONCLUSIVE · grant · 需核对步骤日志与客户端证据
- [meta.cross_parent_subtree / triple.no-cache.stage-off](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/46ea5df31da1c7f41e0a5a5020cf8a96-result.json) · FAIL · publish · hot 期望 true，实际 false
- [metadata.denied_mutations / dual.no-cache.stage-off](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/dcf9907f3243578cbfaae68bf442d1dc-result.json) · INCONCLUSIVE · identity · 需核对步骤日志与客户端证据
- [metadata.directory_access_cycle / dual.no-cache.stage-off](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/4985aed199d9bb9cd3a53f8eb4708e7a-result.json) · INCONCLUSIVE · grant · 需核对步骤日志与客户端证据
- [meta.parallel_rename / triple.no-cache.stage-off](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/8a487474e6d5d53fc38700734f421da2-result.json) · FAIL · final · peer 期望 true，实际 false
- [cache.layered_read / single.layered-cache](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/524755d24bef1bafb382406192dc772f-result.json) · FAIL · cold · 远端读取 65536，本地读取 0，块读取 65536 字节
- [cache.refresh_layered_recreate / dual.layered-cache](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/24a4b5ccf3685550c964c2bc3217abb3-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [cache.layered_path_isolation / dual.layered-cache](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/80c25beeff48e4d011b257edbb4b165c-result.json) · FAIL · left-first · 见原报告 期望 true，实际 false
- [cache.layered_peer_handoff / dual.layered-cache](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/4b2dd144c9666455aa9ee90564e2fa09-result.json) · FAIL · b-before · 见原报告 期望 true，实际 false
- [cache.refresh_layered_cycles / dual.layered-cache](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/62bc9099f4d39f8ec938022035df2033-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [cache.refresh_layered_replace / dual.layered-cache](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/f1b33267cd5b577cc3c9911a442a859a-result.json) · FAIL · v1-first · 见原报告 期望 true，实际 false
- [data.writeback_stale_stage_no_replay / triple.local-writeback.all-suffixes](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/0ea9dd36e337029e9066ee7814a3ffd1-result.json) · INCONCLUSIVE · new-version · V2 发布后未观察到仍在暂存的 V1 块，无法验证旧块回放
- [data.writeback_restart_recovery / dual.local-writeback.all-suffixes](output/weekend-20261225/round-1/output/runs/64a62e48f333e56fa393a0fefb69bb61/cb17abacc59985381edd1d009bb74604-result.json) · INCONCLUSIVE · 待核验 · 需核对步骤日志与客户端证据

### 串行读端对照

独立于两轮普通回归计时。详见[实测记录](output/weekend-20261225/monday/reader-controls/finished.json)。

| Case | Profile | 结果 |
|---|---|---|
|meta.rename_recreate_old_visibility|dual.no-cache.stage-on|FAIL|
|meta.batch_namespace_visibility|dual.no-cache.stage-on|FAIL|
|meta.directory_tree_rename_visibility|dual.no-cache.stage-on|FAIL|
|meta.rename_recreate_old_visibility|dual.no-cache.on-entry-zero|FAIL|
|meta.batch_namespace_visibility|dual.no-cache.on-entry-zero|PASS|
|meta.directory_tree_rename_visibility|dual.no-cache.on-entry-zero|FAIL|
|meta.rename_recreate_old_visibility|dual.no-cache.on-dentry-zero|PASS|
|meta.batch_namespace_visibility|dual.no-cache.on-dentry-zero|PASS|
|meta.directory_tree_rename_visibility|dual.no-cache.on-dentry-zero|PASS|
|meta.directory_tree_rename_visibility|dual.shared-remote.fill-on-write|FAIL|
|meta.directory_tree_rename_visibility|dual.shared-remote.fill-entry-zero|FAIL|
|meta.directory_tree_rename_visibility|dual.shared-remote.fill-dentry-zero|PASS|
|data.write_during_read_consistency|dual.no-cache.stage-off|FAIL|
|metadata.tar_backup_restore|dual.no-cache.stage-off|FAIL|
|data.write_during_read_consistency|dual.no-cache.off-attr-zero|FAIL|
|metadata.tar_backup_restore|dual.no-cache.off-attr-zero|FAIL|
|data.write_during_read_consistency|dual.no-cache.off-inode-zero|FAIL|
|metadata.tar_backup_restore|dual.no-cache.off-inode-zero|FAIL|

<!-- results-end -->

## 复核方法

使用 `python3 tools/ordinary40_report.py` 刷新实测部分。只有同一轮所有阶段均核对完、来源完全一致、回收确认且 370 项全部执行，才可用作完整普通回归计时。错误、证据不足和未执行分别报告。周一输出保存在 [monday](output/weekend-20261225/monday/)，其中 round-1 为离线计划，round-2 起为真实运行。原始周五日志保留在上一级。不可把受限的 37 项计入完成数。
