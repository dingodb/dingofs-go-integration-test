# 双端与三端缓存覆盖策略与测试计划

**先看[缓存计划表](generated/cache-coverage.md)。日常目标覆盖 46 项，完整矩阵覆盖 20 条用例、101 个场景。** 保留一条写端无缓存、仅读端使用远程组的覆盖写对照。PR 先用两条分层缓存用例补齐现有冒烟的空白。

以下为 40-dingofs-DingoStore 环境的离线计划数。各档基线见 [Run 清单](../configs/runs/README.md)。缓存补测结果单列，不参与现有发布结论。

实测见 [12 月 22 日 cluster40 报告](cache-validation-20261222.md)。完整矩阵中 96 项通过，5 项目录树改名失败，单独复测全部再现。

## 用 Run 选择组合

Test Plan 统一用 [Run 文件](../configs/runs/cache/)表达。Go Runner 从各档 Run 的 `selections` 直接读取源套件并选出目标，再扣除基线已选中的必测场景。直接预览[完整的 101 个组合](../configs/runs/cache/all.yaml)或单档补测时，无需生成配置。新增用例的操作示例见[缓存补测 Run](../configs/runs/cache/README.md)。

## 先看增加多少

每行只选一份基线和一份补测。PR 以现有 smoke 为参照，日常以 regular 为参照。full 和 release 分别计算缺口，当前两份补测相同。下表的“目标内已有”按场景 ID 去重，合计执行项则保留原有独立会话和重复执行。挂载数是分两次独立执行时的初始挂载估算，未计用例中的重挂。

| 用途 | 现有基线 | 目标内已有 | 单独追加 | 合计执行项 | 预计初始挂载 |
|---|---|---:|---|---:|---:|
| PR 快检 | [smoke](../configs/runs/smoke.yaml) | 6 / 8 | [pr.yaml](../configs/runs/cache/pr.yaml) 2 项 | 16 → 18 | 10 → 12 |
| 日常回归 | [regular](../configs/runs/regular.yaml) | 10 / 46 | [daily.yaml](../configs/runs/cache/daily.yaml) 36 项 | 81 → 117 | 35 → 45 |
| 全量审计 | [full](../configs/runs/full.yaml) | 22 / 101 | [full.yaml](../configs/runs/cache/full.yaml) 79 项 | 398 → 477 | 277 → 304 |
| 发布前补测 | [release](../configs/runs/release.yaml) | 22 / 101 | [release.yaml](../configs/runs/cache/release.yaml) 79 项 | 383 → 462 | 261 → 288 |

四档补测各有一份 Run，复用已有用例和客户端参数。每份只包含对应基线缺少的场景。单独运行 `cache/all` 会执行全部 101 项，分为 7 批双端和 5 批三端，预计初始挂载 29 次。它与基线有意重叠，适合独立验证缓存矩阵。已有 full 与 release 的 24 次额外选择涉及隔离或并发约束，详见[会话评审](suite-responsibilities.md#为什么不合并重复场景)。

## 怎样选配置和用例

一条场景由具体行为和配置共同决定。先看下表选行为，再从[双端配置](../configs/profiles/topologies/dual-client.yaml)查看两端分别使用的[本地](../configs/profiles/clients/local.yaml)或[远程](../configs/profiles/clients/remote-shared.yaml)参数。

| 配置 | 关键条件 | 主要风险 |
|---|---|---|
| `dual.no-cache.stage-on` | 不启用本地数据读缓存、远程组和写回，保留 stage 开关 | 确认基础语义，作为比较基准 |
| `dual.local-read.stage-off` | 本地磁盘读缓存，关闭 stage 和写回 | 读端留下旧块、旧长度 |
| `dual.local-writeback.all-suffixes` | 本地磁盘读缓存和写回，显式配置空后缀 | 无扩展名文件也符合写回后缀条件 |
| `dual.local-writeback.default-suffix` | 同样开启写回，保留默认后缀策略 | 保持原关闭重开套件的配置，单独统计 |
| `dual.shared-remote.fill-on-write` | 两端接入 shared，允许写时填充，无本地数据读缓存 | 远程旧内容与更新传播 |
| `dual.layered-cache` | 本地读缓存与 shared 同时启用，关闭写回 | 两级缓存中的旧版本和失效顺序 |
| `dual.writer-no-cache.reader-shared-remote` | 写端无缓存，读端接入 shared | 写端不接入共享组时的读端可见性 |

**写回是写入策略。关闭重开（CTO）是一组操作和观察时机。** 所以可以在写回配置下验证关闭重开。上表的两种写回配置采用不同后缀策略，不能互相抵扣。仅看到写回开关开启，无法断定某次写入实际经过写回路径。

### 基础功能

复用 [cross-client-visibility](../configs/suites/consistency/visibility.yaml) 的 5 条用例。日常起覆盖无缓存、本地读、本地写回（空后缀）、共享远程、分层缓存五列。另保留一条非对称覆盖写，共 26 项。

| 行为 | 预期与选取理由 |
|---|---|
| [覆盖写](../internal/cases/definitions/data/overwrite_visibility.yaml) | 验证旧版本被完整替换。非对称读端容易暴露对写端填充的隐含依赖 |
| [截断缩小](../internal/cases/definitions/data/truncate_visibility.yaml) | 核对内容、长度和文件末尾，避免旧尾部残留 |
| [删除后立即同名重建](../internal/cases/definitions/data/unlink_recreate_immediate.yaml) | 不等旧名消失就重建。读端需要得到同名文件的新内容 |
| [改名](../internal/cases/definitions/metadata/rename_visibility.yaml) | 检查新旧路径、目录项和属性是否一致 |
| [fsync 后保持句柄打开](../internal/cases/definitions/data/fsync_visibility.yaml) | 同步返回后读端应看到完整数据，避免把可见性误归因于关闭文件 |

这五项是跨配置的最小功能集。权限、配额、工具兼容、成员中断等仍按[各自的资源与断言](suite-responsibilities.md#逐入口职责)选测。当前没有把 236 条用例全部乘以缓存配置。

### 文件 I/O 与目录树

核对[文件 I/O 对照](../configs/suites/data/read-write.yaml)时，按场景 ID 查找全量基线中已有的任务。8 个用例各对照 5 种配置，40 项中已有 10 项，另补 30 项。没有额外复制用例实现。前 7 个用例使用与基础可见性相同的双端对称配置，最后一项需要 3 个独立挂载。

| 用例 | 数据与预期 | 首次进入缓存目标 |
|---|---|---|
| [四种写入模式](../internal/cases/definitions/io/random_sequential_pattern_matrix.yaml) | 顺序、逆序、随机和重叠写，读端逐文件核对 4 MiB 长度和 SHA-256 | 日常 |
| [追加](../internal/cases/definitions/data/append_visibility.yaml) | 读端核对原前缀与新增尾部 | 日常 |
| [稀疏文件](../internal/cases/definitions/data/sparse_seek_write.yaml) | 定位到 64 MiB，检查空洞、尾部、EOF 和整文件摘要 | 日常 |
| [文件大小](../internal/cases/definitions/io/block_size_integrity_matrix.yaml) | 4 KiB、128 KiB、4 MiB、16 MiB、64 MiB 五档分别验证长度与内容 | 全量 |
| [扩展补零](../internal/cases/definitions/data/truncate_extend_zero_fill.yaml) | 从 1 MiB 扩展到 8 MiB，核对前缀和新增区域的每个零字节 | 全量 |
| [并发定位写与随机读](../internal/cases/definitions/data/disjoint_pwrite.yaml) | 两端写入互不重叠的区段。校验整文件后，按 seed 打乱顺序，用 ReadAt 逐段核对 8 个 4 KiB 区段。不能据此判断冷缓存命中率 | 全量 |
| [目录树改名](../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml) | 检查旧路径消失、新树结构和三个文件的内容 | 全量 |
| [fdatasync 与替换](../internal/cases/definitions/data/fdatasync_replace.yaml) | 保持写端打开时从另一端读取，改名替换后三端独立核对 inode、4097 字节内容和临时名消失 | 全量 |

三端使用 `triple.no-cache.stage-off`、`triple.local-read.stage-off`、`triple.local-writeback.all-suffixes`、`triple.shared-remote.fill-on-write` 和 `triple.layered-cache`。无缓存对照在三端关闭 stage，双端沿用已有 stage-on。不同角色数、参数或后缀策略要分别看待，不能把差异全部归因于一种缓存开关。

### 关闭重开

[关闭重开源 Suite](../configs/suites/consistency/close-to-open.yaml) 为 7 条用例选择无缓存、本地读、共享远程、本地写回（默认后缀）和分层缓存五种配置，共 35 项。Full 和 Release 基线各覆盖其中 4 项首次创建，缓存补测计划从同一来源选出剩余 31 项。

- 日常选 [fsync 并关闭后重新打开](../internal/cases/definitions/data/close_to_open_visibility.yaml) 作为代表，在五列验证内容、大小和 mtime。
- 全量和发布前再检查覆盖写、缩小、扩展、追加、跨块定位写以及关闭旧句柄后重新打开。
- 严格专项在写端成功关闭后立即检查。全量和发布的 [CTO 矩阵](../configs/suites/consistency/cto-matrix.yaml)按挂载及缓存配置决定检查时机，延迟检查只能证明到期后的可见性。

### 各档如何组合

| 场景 | PR | 日常 | 全量与发布前 |
|---|---|---|---|
| 基础可见性 | 无缓存改名和 fsync、非对称覆盖写、分层覆盖写，共 4 项 | 26 项 | 26 项 |
| 关闭重开 | 代表用例覆盖本地读、共享远程、默认后缀写回和分层，共 4 项 | 代表用例 × 5 种配置 | 7 条用例 × 5 种配置 |
| 文件 I/O | 不选 | 3 × 5 项 | 7 × 5 项双端和 1 × 5 项三端 |
| 合计目标 | 8 | 46 | 101 |

PR 新增的两项共用分层缓存配置，分别检查覆盖写和关闭重开。日常新增 22 个基础组合、1 个分层关闭重开组合和 13 个文件 I/O 组合。全量与发布前新增 [18 个基础组合](suite-responsibilities.md#哪些缓存模式进入了回归)、31 个严格关闭重开组合和 30 个文件 I/O 组合。按真实场景 ID 对照各自的基线，补测没有重复选择。

## 哪些检查留给专项

| 要判断的问题 | 复用入口 | 需要核对的证据 |
|---|---|---|
| 读取是否命中本地或远程，清理后有没有回到远程 | [单端读路径](../configs/suites/cache/read-path.yaml)和[分层回读](../configs/suites/cache/layered.yaml) | 路径计数、填充、清理前后读回，以及用例规定的命中证据 |
| 读端是否刷新、跨目录或节点是否串数据 | [双端缓存刷新](../configs/suites/cache/invalidation.yaml) | 版本变化、路径隔离、缓存命中及回源情况 |
| 写回积压或重启后是否重放旧数据 | [writeback.yaml](../configs/suites/recovery/writeback.yaml) 的 `integration` 和 `writeback-limited` | 暂存、重放、重启与读回结果 |
| 同步后进程中断是否丢数据 | [进程故障计划](../configs/runs/fault/worker-process-fault.yaml) | 独立资源、进程控制、重新挂载和持久性证据。未同步观察单列在 [diagnostics](../configs/runs/fault/diagnostics.yaml) |

基础功能和专项可以复用同一份 Profile。必须观察缓存计数、清理缓存、重启进程时，单独维护对应断言和资源生命周期。四档补测均不主动清缓存、不注入故障。

## 离线验证

在仓库根目录使用已构建的本版 Runner。以下命令只展开计划，不连接集群。

```bash
# 汇总四档计划，增加 --details 可逐条查看“已有”和“补测”。
python3 tools/check_cache_coverage.py

# 单独预览日常补测。换成 pr.yaml、full.yaml 或 release.yaml 可看其他档。
./bin/dingofs-test-runner plan --summary --strict-coverage \
  --run-file configs/runs/cache/daily.yaml \
  --environment configs/environments/40-dingofs.yaml
```

摘要表中的 `B` 表示基线已选，`+` 表示本次补测。`plan`、`validate` 和 `run` 共用 Go 选测逻辑。[核对工具](../tools/check_cache_coverage.py)负责跨档汇总和覆盖表导出。

PR 和日常补测实际挂载双端。全量、发布前和完整矩阵需要三端。各档需可用的 shared 组和独立工作目录。原有 regular 等基线另有自己的资源要求。建议先收集补测耗时、重试、失败和资源回收证据，再决定是否接入 CI 或调整[发布清单](regression-quality.md)。这些成本估算不能代替实际测量。
