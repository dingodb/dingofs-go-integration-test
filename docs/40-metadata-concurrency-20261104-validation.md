# 元数据缓存归因与受控并发验收（2026-11-04）

**当前元数据失败的主要原因已定位到 reader 的 VFS 元数据缓存命中路径；现有组内受控并发、独占屏障和显式分配资源后的双环境隔离通过本轮验收。** 默认参数仍未满足测试声明的 10 秒收敛契约，原始失败继续保留。本轮没有修改框架、产品、用例实现或项目运行预设。

## 元数据实验

对六项用例分别使用默认 reader、仅将 dentry TTL 设为 0、仅将 inode 属性 TTL 设为 0，各以新建 Managed 双客户端重复两轮，共 36 次执行。六项包括上轮五项失败，以及跨次结果变化的 create-publish。

writer 始终使用当前 `cache-mode-no-cache`。两个实验 reader Profile 从同一个 Profile 复制，只增加目标 TTL 字段，保持 `cache_store=none`、`enable_cache=false`、`enable_stage=true`、无缓存组、writeback=false。FUSE attr/entry TTL 均为 1 秒，readdir 缓存开启。seed 为 1，jobs/group_jobs 为 1，负载与 `bounded-convergence / 10s` 保持原样。

12 个客户端的启动实测参数已逐组核对：writer 完全一致，reader 除目标 TTL 外，其余数据缓存和元数据参数一致。[实测参数证据](40-metadata-concurrency-20261104-reports/metadata-runtime-check.json) 排除了旧实验中不同数据缓存 Profile 的混杂因素。

| Reader 参数 | 两轮结果 | 各用例观测阶段 elapsed 的最大值 |
| --- | --- | ---: |
| 默认 dentry=10 / inode=10 | 1 PASS / 11 FAIL | 10.233319s |
| 仅 dentry TTL=0，inode=10 | 12 PASS | 1.210632s |
| 仅 inode 属性 TTL=0，dentry=10 | 12 PASS | 1.199118s |

上表时间取各用例各阶段实际观察的最大 elapsed，不是包含启动与清理的整例运行时长。

| 用例 | 默认第一轮 / 第二轮 | dentry=0 两轮 | inode=0 两轮 |
| --- | --- | --- | --- |
| `meta.rename_visibility` | FAIL / FAIL | PASS / PASS | PASS / PASS |
| `meta.negative_dentry_create_publish` | FAIL / PASS | PASS / PASS | PASS / PASS |
| `meta.negative_dentry_rename_publish` | FAIL / FAIL | PASS / PASS | PASS / PASS |
| `meta.rename_recreate_old_visibility` | FAIL / FAIL | PASS / PASS | PASS / PASS |
| `meta.batch_namespace_visibility` | FAIL / FAIL | PASS / PASS | PASS / PASS |
| `meta.directory_tree_rename_visibility` | FAIL / FAIL | PASS / PASS | PASS / PASS |

create-publish 默认第二轮的最长阶段耗时约 9.108466 秒，第一轮则在删除可见性阶段超过 10 秒。这与此前该用例在 PASS/FAIL 之间变化相容，单次通过不能视为问题已经修复。[36 行实验矩阵](40-metadata-20261104-results.csv) 保留每次结果、阶段耗时、检查量、RunID 与 InstanceID。

六组均 Closed，没有执行或清理错误；元数据实验退出码为 1，原因是功能断言失败。

## 对应版本的源码证据

客户端实际版本为 `main, ci/cd build-main:f018b8dc2 + relwithdebinfo`，其二进制 SHA256 在本轮开始和结束均为 `eae964d831cca2aa75edbf3a894e33c8895dcd1e831eb9fdfa8f7c2fa1c8dab2`。

源码核对使用该版本标识对应的完整提交 `f018b8dc2f5c25f078d18ed21d179840edc708cf`。本地 DingoFS 工作区 HEAD 为另一提交，因此通过 `git show <commit>:<path>` 读取固定版本，没有用当前 HEAD 替代。[源码摘录与文件哈希](40-metadata-concurrency-20261104-reports/source-evidence.json) 记录了：

- `metasystem.cc:539`：Lookup 先查 dentry，再取 inode；仅在 inode 缺失或属性过期时向 MDS 回查 parent/name，缓存命中且属性新鲜时可直接返回。
- `metasystem.cc:1655`：Rename 完成后删除的是当前客户端的旧、新 dentry，并更新其本地目录迭代状态。
- `metasystem.cc:1244`：ReadDir 可将返回的目录项放入 dentry 缓存。
- `dentry_cache.cc:46`：命中使用秒级时间戳，判断条件包含 `now <= last_fresh + TTL`；TTL=0 仍可能在当前秒内命中。
- `inode_cache.cc:147`：属性新鲜度使用 `last_refresh + TTL > now`，TTL=0 会使通常时钟条件下的属性新鲜度判断失败，从而触发 Lookup 回查。

源码与单变量实验共同支持：旧名字绑定与新鲜 inode 命中时，独立 reader 可以继续从本地缓存报告旧路径存在。当前默认 TTL、FUSE 缓存及观察时序与 10 秒边界相互作用，导致该契约下的失败和边界变化。两种单字段干预均使全部六例在两轮内通过，将主要定位范围缩小到 reader 的 VFS 元数据缓存有效性路径。

本轮没有把约 1 秒残余时延精确分摊给某个 FUSE 字段，也没有验证 TTL=0 对生产性能的影响。保留当前默认参数回归与 10 秒断言。若产品目标是默认配置下满足该契约，修复入口是客户端名字绑定有效性校验或跨客户端缓存失效语义；两份 TTL=0 Profile 仅作为诊断输入归档。

## 并发与环境隔离

使用同一 `cache-mode-local-disk-cache-cto` Profile 和三个既有用例，先运行 jobs=1 对照，再运行两次独立 CLI 的 jobs=2 对照。前两项 `fs.smoke`、`data.overwrite` 的策略为 NamespaceOnly，第三项 `cache.local_disk_read` 为 ObserveExclusive。A 使用 seed=1，B 使用 seed=2，检验各自期望内容，所有用例负载保持原样。

首轮两个 CLI 均 PASS，资源进程区间重叠约 3.123 秒，但 A 已停止后 B 才记录 Ready。因此这轮只证明了组内并发和客户端启动期间的资源共存，未作为双方 Ready 后同时执行的依据。

补充验收通过一个一次性测试进程运行两个独立 Engine，使用既有 `DriverFactory` 包装真实 DingoFS 驱动；双方实际 Ready 后同步放行，各运行原三项。框架调度、真实客户端、helper、检查器及清理路径保持原样。[屏障源码](40-metadata-concurrency-20261104-reports/ready-barrier.go.txt) 只用于本次验收编排，编译临时目录已移除；[放行证据](40-metadata-concurrency-20261104-reports/ready-barrier-evidence.json) 保留双方 Ready 时间和结果。

| 运行 | seed | jobs / PeakJobs | 前两用例运行区间重叠 | 三例结果 |
| --- | ---: | --- | ---: | --- |
| 串行对照 | 1 | 1 / 1 | 无 | 全 PASS |
| 首轮 CLI A | 1 | 2 / 2 | 142.185ms | 全 PASS |
| 首轮 CLI B | 2 | 2 / 2 | 163.388ms | 全 PASS |
| Ready 同步 Engine A | 1 | 2 / 2 | 108.448ms | 全 PASS |
| Ready 同步 Engine B | 2 | 2 / 2 | 242.027ms | 全 PASS |

每轮第三项的排队时间均不早于前两项结束，独占观测没有越过组内屏障。五轮的检查键、通过状态和 VerifiedBytes 与串行对照一致，三例分别校验 65536、131072、131072 字节。

同步补验中，两套环境的 Ready 区间重叠约 2.691 秒；结合资源日志前后边界与用例时长，可推导双方 `cache.local_disk_read` 的运行区间至少重叠 **2.135946 秒**，两项均 PASS。这证明了本轮独立客户端上的观测域隔离。同步两组具有不同的 PID/启动标识、活动 MountID、缓存统计 epoch、挂载路径、缓存目录和 API 端口 `12663/12664`；各 RunID 和全部 InstanceID 也不同。

重叠计算复核方式：同组排队时间与运行时长可确定前两项的相对运行区间。跨环境对缓存用例，设资源 Ready 时间为 R、Stopped 时间为 S，报告排队时长为 q、执行时长为 d；实际开始不晚于 S−d、结束不早于 R+q+d。因此两个区间 `[S−d, R+q+d]` 的交集给出保守重叠下界。[核对事实](40-metadata-concurrency-20261104-reports/verification.json) 保存原始纳秒值，[15 行并发矩阵](40-concurrency-20261104-results.csv) 保存每项策略与时间。

这些结果验证的是用例运行生命周期重叠，不等同于同一文件上操作的并发正确性，也不作为总回归加速比证据。

## 框架设计判断与边界

现有设计在本轮范围内合理：每例独立命名空间和 helper；仅已审核的两项开放组内并发；共享观测采用组内屏障；不同 Engine 由调用方显式分配工作目录、客户端、缓存和端口。应继续保持这套保守策略。

- `jobs` 支持 1–4，目前仅 `fs.smoke` v1 和 `data.overwrite` v1 被审核为可并行；双客户端一致性用例仍独占组内时段。
- `group_jobs` 当前只支持 1。本轮负向配置在执行前以退出码 2 拒绝 `group_jobs=2`，证据见 [校验结果](40-metadata-concurrency-20261104-reports/group-jobs2-rejection.json)。同步补验是外部并行调用两个 Engine，没有启用套件内部跨组并发。
- 本轮覆盖同节点、两个独立 Managed 客户端环境的健康并发。没有新增跨进程自动资源仲裁，没有验收跨节点、故障注入、崩溃恢复或共享远程缓存组的全局指标隔离。

本轮归因与验收未发现需要新增框架机制的问题。扩大并发名单时应逐例审核共享指标、生命周期操作和资源耗用；当前元数据失败的下一修复入口在产品客户端缓存语义。

## 完整性与资源回收

共完成 51 次用例执行：元数据 36 次、串行及初轮并发 9 次、同步补验 6 次。11 组均 Closed，无顶层、组或清理错误；51 个 InstanceID 均唯一，87 个 helper 最终 close 事件均成功。17 个客户端 PID/启动标识全部退出，本轮目录无活动客户端、helper 或 FUSE 挂载，17 个专用端口全部释放；原有三个挂载逐项未变。失败数据及诊断文件保留，不宣称工作目录或全部测试数据被删除。

本轮记录的 220 个实现、用例与项目配置文件哈希未变，复用上一轮通过完整测试及相关 race 检查的程序，SHA256 为 `cc69d31446ffdd5d9b93112799f85e9eb2121f890cfa8acacba170fa6e3a0cc8`。没有为这些执行副本重复修改框架或运行预设。[最终资源审计](40-metadata-concurrency-20261104-reports/final-cleanup-audit.json) 与 [输入清单](40-metadata-concurrency-20261104-reports/manifest.json) 已归档。

## 原始报告

| 批次 | RunID | 报告 |
| --- | --- | --- |
| 元数据 36 次 | `6c289010337f63842ff16c5971351441` | [JSON](40-metadata-concurrency-20261104-reports/metadata-single-variable-report.json) |
| jobs=1 | `3510b5705a28b3f39e6d3276ca11b010` | [JSON](40-metadata-concurrency-20261104-reports/concurrency-jobs1-report.json) |
| 首轮 CLI A | `f7ce2075693d52bd37e4adaf3303c02f` | [JSON](40-metadata-concurrency-20261104-reports/concurrency-jobs2-a-report.json) |
| 首轮 CLI B | `7230498b8010583b7a13577f64748e3d` | [JSON](40-metadata-concurrency-20261104-reports/concurrency-jobs2-b-report.json) |
| 同步 Engine A | `2ff0c580191f553e7e97b78f80d7f2c2` | [JSON](40-metadata-concurrency-20261104-reports/concurrency-barrier-a-report.json) |
| 同步 Engine B | `cd561aedd37d99dc00930734a4bb00b4` | [JSON](40-metadata-concurrency-20261104-reports/concurrency-barrier-b-report.json) |

远端完整目录：`/home/dingofs/dingofs-test/metadata-concurrency-20261104-ycvgb2cu/`；本地完整输入、固定版本源码快照、证据压缩包与核对脚本：`/tmp/go-auto-metadata-concurrency-20261104-ycvgb2cu/`。历史基线及首轮证据保持原样。
