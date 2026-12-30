# 元数据回归落地记录

2026-12-30 · [评审快照](metadata-review-20261230.md) · [逐项结果与耗时](metadata-rollout-20261230.csv) · [改名与删除逐轮记录](metadata-race-20261230.csv)

**9 个基础场景在 40 环境连续三轮通过，已并入 [regular](../../configs/runs/regular.yaml)。** 交换写端后复现同一源文件改名与删除双成功。缺陷专项还发现扩展属性错误写入，并复现归档恢复后硬链接 mtime 异常。79 DingoStore 单 MDS 重启后目录持久化验证通过。

后续进展见 [16-tikv 并发实测、条件属性写入和跨父目录移动分析](metadata-atomic-20261230.md)。本页保留 40 环境执行时的矩阵和结果。

## 日常回归

[文件套件](../../configs/suites/filesystem/file.yaml)新增两个可单独调用的子集。日常只追加 `metadata-regression`，保留全量回归的原始用例 ID、客户端数量和配置。9 项均使用无数据缓存、关闭 stage 的原配置，保持单独执行策略。故障、长稳和双写端专项没有加入日常。原日常中的硬链接和 tar 恢复仍正常执行并计入结果。

| 拓扑 | 用例 | 判定依据 |
|---|---|---|
| 单端 | `fs.cross_parent_lifecycle`、`fs.directory_failure_integrity`、`fs.failed_operations_preserve_state`、`xattr.lifecycle_matrix` | 跨目录移动、失败后的目录和文件完整性、属性创建更新删除 |
| 双端 | `data.symlink_semantics` | 软链接本身、跟随目标和直接查询的对象身份、内容 |
| 三端 | `metadata.readdir_stat_manifest_consistency`、`metadata.rename_overwrite_identity`、`metadata.unlink_recreate_identity`、`metadata.permission_change_visibility` | 目录清单和属性一致，覆盖与重建后对象正确，权限变更可见 |

40 的严格计划对比确认原 95 个场景 ID 及配置全部保留。日常从 62 个用例、95 个场景增至 71 个用例、104 个场景，仍为 27 批、42 次初始挂载。按 namespace、attr、meta-cache 三模块统计，从 16 个用例、22 个场景增至 25 个用例、31 个场景。其他环境按实际能力单独预演。

全量仍是 445 个场景、453 个计划项，必测仍是 430 个场景、438 个计划项。逐项对照发现 5 个用例的 6 个执行项更新了定义或契约摘要，场景 ID、配置、隔离和必测归类均未改变。已同步 [release 矩阵摘要](../../configs/runs/release.yaml)，未调整 Jenkins 任务。全量与发布矩阵只作离线验证。

## 40 集群实测

客户端 `main-1c98d6ee1`，MDS `main-1c98d6e`，种子 1。下表时间包含等待环境锁和挂载回收，CSV 中的任务耗时不含排队。用 RunID 可在执行机的 `output/runs/<RunID>/` 查看原始报告、步骤和客户端事件。初始提案使用独立执行目录 `output/executions/2026-12-30/`。

| 批次 | RunID | 结果 | 用时 | 挂载回收 |
|---|---|---|---|---|
| [初始提案](metadata-review-20261230.yaml)，增强前 | `0e2fea0ff59f5322f3a29297914a1291` | 9/9 | 2m49s | 已释放 |
| 基础 1 | `01ea340eeebe605493275169fe63a22d` | 9/9 | 4m32s | 6/6 |
| 基础 2 | `91f9e8259f672e24aaebaf18d58cfd54` | 9/9 | 3m02s | 6/6 |
| 基础 3 | `e48bce022dc15b7babd919c948555dee` | 9/9 | 3m05s | 6/6 |
| 缺陷专项 | `128db2f0af27df1831a3b88e67fbc2be` | 6/8 | 5m49s | 6/6 |
| 扩展属性独立复测 | `c18d76d325ed0ddfefc189c07dcc2ce5` | 0/1 | 2m18s | 1/1 |
| 日常合并 | `f24575027294fac585f4acf4aac50549` | 100/104 | 24m20s | 46/46 |
| 互换双写端 | `7b2c43c4b404e967f38a487b91f97060` | 0/1 | 43s | 3/3 |
| 跨端万文件清单 | `505844366ca980066f7dbd58dd0a8892` | 1/1 | 3m23s | 2/2 |
| 扩展属性键名取证 | `e9220058921cc0ef397c76105fa13baa` | 0/1 | 37s | 1/1 |
| 跨父目录移动独立复测 | `4eb8acad6825ae933a1f0682749c0997` | 0/1 | 1m09s | 3/3 |

三轮各 29 步、68 项检查，报告审计共确认 27 次通过、18 次挂载全部回收。单轮 9 项任务耗时合计约 89–90 秒。

**日常合并结果为 FAIL。** 审计确认 104 个场景均已执行，新增 9/9、原有 91/95 通过。实际执行 27 批，在 180 分钟预算内。42 次初始挂载加上用例内两次客户端重启周期，共 46 次就绪，全部释放。新增项任务耗时合计 88.154 秒，因批次并行，未以该值推算墙钟增量。未另跑旧版 95 项的计时基线。资源回收以本轮审计为准，历史文件清理有停机后文件变化的保留提示，未额外删除历史数据。

### 日常原有场景的失败证据

| 原有用例 | 本轮证据 |
|---|---|
| `meta.cross_parent_subtree` | 改名成功，约 10 秒后预热端仍能 stat 旧目录和旧子文件，按旧路径读取 4096 字节成功。冷端对旧路径返回 ENOENT，目标校验通过。见[历史调度对照](../cluster40-overnight-20261229.md)。暂关联 [YFXM31-45440](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45440)，同根因待确认 |
| `data.write_during_read_consistency` | 读端通过新句柄重读时长度为 4194304，首字节预期 0xca、实际 0x35。关联 [YFXM31-45442](../cluster40-source-analysis-20261229.md) |
| `metadata.tar_backup_restore` | 读端 hardlink 的 mtime 为 1798603097 秒，预期 1700000000 秒 |
| `data.overwrite_reopen_visibility` | 长度同样正确，首字节同样为 0x35，预期 0xca。保留[部分预读场景](../cluster40-reopen-bug-20261229.md)的独立记录，同一首字节偏差无法证明整文件内容或根因相同 |

跨父目录移动独立复测仍失败。预热端列出 left 时仍包含 tree，旧目录及子文件 stat 返回成功，按原路径读取 4096 字节成功。冷端再次通过。无需与新增九项同批运行也能触发。复测入口为文件套件的 `--suite regression --case meta.cross_parent_subtree`。

## 缺陷追踪与断言

### P0 · 改名和删除双成功，已复现

已确认关联 [YFXM31-45444](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45444) 【功能测试】【mds】多客户端并发 rename 与 unlink 同一源文件，两个操作均返回成功。同一缺陷覆盖 [MC-03 改名与删除竞争](../cluster40-rename-unlink-20261230.md) 和 [MC-01 双端删除竞争](metadata-atomic-20261230.md)，分别保留复现及验收记录。

[历史记录](../cluster40-ttl-review-20261229.md)中同源单次改名与删除最多只能有一个成功。先用 node40 改名、node41 删除，8 轮控制端请求区间均重叠，均为删除成功、改名 ENOENT。保持版本、种子、配置和第三端不变，改为 node41 改名、node40 删除，**第 1 轮双成功，立即停止竞争**。后面七轮未执行，不用于估计复现率。

| 层次 | 证据 |
|---|---|
| 测试助手 | 实例 `36b06ba480c3d1d30cccca44682d2b52`。client1 第 58 个事件对 src-0 改名至 dst-0，client2 第 42 个事件删除同一 src-0，均返回 errno=0。两次控制端请求重叠 4,907,536 ns，详见[逐轮记录](metadata-race-20261230.csv) |
| 三端视图 | 三端均查不到 src-0，均能列出 dst-0。目标 inode 仍是 1130086867121405112，三端各读到原始 4096 字节并通过内容比较 |
| 删除端 RPC | 客户端诊断日志中 UnLink 请求 ID 为 `1798603441889461962`，fs_id 10078，parent 1129154481261027813，name 为 src-0。响应为 ENOT_FOUND，提示该目录项不存在。原始证据在本轮 `client-diagnostics.json.gz` 和三个 `*-events.json` |
| 客户端处理 | DingoFS `1c98d6ee1` 的 `src/client/vfs/metasystem/mds/rpc.h:215–216` 把 ENOT_FOUND 转为 Status::NotExist，`mds_client.cc:945–950` 返回该失败状态，`metasystem.cc:1292–1296` 中 MDSMetaSystem::Unlink 遇到 IsNotExist() 返回 Status::OK() |

这条链路能解释用户看到的删除成功。当前日志未捕获改名 RPC ID，不能推断两次服务端提交成功。建议客户端区分首次请求未找到和已确认原请求成功后的重试，复测双向角色时要求仅一方成功、另一方 ENOENT，继续验证冷端和预热端终态。

复现时使用 [40 环境](../../configs/environments/40-dingofs.yaml) 的临时副本，只将 `environment.integration.client.hosts` 顺序改为 `[node41, node40, node42]`。保留 dev 主机顺序、原有部署引用及 node40 锁。临时文件放在原清单同目录并使用 `.tmp` 后缀，以免被枚举为公共环境。先预演确认环境 ID 及锁来源相同，再运行 `--suite metadata-risk --case meta.rename_unlink_race`，结束后移除临时副本。

### 扩展属性操作错误成功，需优先修复

已确认关联 [YFXM31-45446](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45446)。见 [条件写入失败复现报告及源码分析](../cluster40-16-xattr-20261230.md)。

在 `xattr.namespace_mutation_matrix` 中，先分别对两个新文件写入 `user.alpha=a`、`user.middle=b` 和 `user.omega=c`。两次尝试均写入 `unexpected`。首次专项在第一个错误返回处失败。独立复测改为分别取证，即使 errno 错误也继续读取属性集合及原值。最后一次复测增加键名明细，确认额外键为 user.missing。

| 操作 | 预期 | 复测 |
|---|---|---|
| 已有 user.middle，XATTR_CREATE | EEXIST (17)，原值 b 不变 | 返回 0，原值从 1 字节变为 10 字节，首字节由 0x62 变为 0x75 |
| 缺失 user.missing，XATTR_REPLACE | ENODATA (61)，键集合不变 | 返回 0，实际多出 user.missing，三个原有键的值仍正确 |

[Supervisor](../../internal/executor/supervisor_linux.go) 和 [Helper](../../internal/executor/helper_linux.go) 传递 flags，[POSIX 驱动](../../internal/drivers/posix/link_xattr_linux.go) 调用 syscall.Setxattr。本机同驱动对照测试 `TestRootXattrFlagsPreserveOriginalState` 通过。DingoFS 源码版本 `1c98d6ee1` 的 `src/client/vfs/vfs_impl.cc` 第 870–884 行传入 flags，`src/client/vfs/metasystem/mds/metasystem.cc` 第 1539–1545 行的 MDSMetaSystem::SetXattr 未使用对应参数，向 mds_client_ 调用 SetXAttr 时未传入该标志。请优先检查此路径和服务端条件写入。修复验收应同时满足两个错误码、精确键集合和全部原值，保留正向创建和替换检查。

### 归档恢复 mtime 再次失败

`metadata.tar_backup_restore` 在读端清单的 hardlink 项失败，期望 1700000000 秒，专项实际为 1798601745 秒。沿用历史问题 YFXM31-45439。保留固定期望及[历史设置时间顺序对照](../cluster40-overnight-20261229.md#L125-L133)。回归时同时核对两个硬链接及独立读端，区分通过文件描述符设置时间、先同步以及关闭后按路径设置时间的行为。本次未重跑三种顺序的独立实验。

### 通过的专项检查

- `fs.rename_nonempty_integrity` 增加文件覆盖目录、目录覆盖文件、目录移入自身三类冲突，分别检查 EISDIR、ENOTDIR、EINVAL，并复查两侧目录集合、inode 和内容。
- `data.hardlink_inode_coherence` 验证同一 inode 的两个名字之间改名后双名仍在且 nlink 为 2，驱动保留两条路径的跟踪记录。
- `metadata.ctime_cross_client` 跨过一秒时间粒度后修改权限，读取时要求原 inode、新权限和严格增大的 ctime。
- `meta.parallel_create_unlink`、`meta.parallel_rename` 各执行八轮。它们覆盖热点目录的并发正确性，不能据此推导高并发吞吐上限。

## 79 DingoStore 目录持久化

本次仅授权 `TC-FAULT-DUR-DIR-01`，使用 `--workflow-go` 的[目录持久化工作流](../../internal/fault/external/workflow_io.py)。默认历史执行器未切换。

1. 首次运行 `VR2IXLRYAB2X73BHWQZUBXYZB7` 在 S01 遇到客户端端口占用，未执行故障注入。临时清单仅替换测试客户端端口为 11179、11198、11136，保持环境锁和正式清单不变，保留原有客户端。
2. 重新预检后，`5KSUUE4M6BQ2Q6U3I7P3YUVA42` 通过 8/8 步。先创建并同步 source 和 removed，同步父目录后创建并同步 retained，改名 source 为 final、删除 removed，再同步父目录。仅重启单个 MDS 实例一次。
3. MDS 恢复后独立挂载核对目录精确包含 final、retained，两文件内容正确，source、removed 均返回 ENOENT。清理与卸载成功，WorkflowReleased 为 true，复查无待处理或未恢复记录。结果仅覆盖该同步边界和一次定向重启。
4. [本地反例](../../internal/fault/external/workflow_business_test.go)验证多余目录项、丢失保留文件、内容损坏和查询返回 EIO 均会失败。

证据在执行机 `output/metadata-20261230/fault/5KSUUE4M6BQ2Q6U3I7P3YUVA42/` 下的 `report.html`、`fault.json`、`chaos-events.jsonl`。后续运行前单独确认端口可用性、故障窗口和授权。

## 复测入口

从仓库根目录执行。40 的基础集需要三台客户端。缺陷专项还要求两个可共同写入的客户端和 tar。保留失败报告，按 RunID 分开审计。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
env40=configs/environments/40-dingofs.yaml
files=configs/suites/filesystem/file.yaml
"$runner" plan --dry-run --environment "$env40" --run-file configs/runs/regular.yaml --strict-coverage
"$runner" run --environment "$env40" --config "$files" --suite metadata-regression --keep-report
"$runner" run --environment "$env40" --config "$files" --suite metadata-risk --strict-coverage --keep-report
"$runner" run --environment "$env40" --run-file configs/runs/regular.yaml --strict-coverage --keep-report
```

复测单项可在缺陷专项命令中去掉 `--strict-coverage` 并加 `--case xattr.namespace_mutation_matrix`。审计使用 `"$runner" audit --report "output/runs/$run_id/report.json"`，其中 run_id 为对应运行编号。故障专项下列命令只做预检。

```bash
"$runner" fault precheck --workflow-go --environment configs/environments/dedicated/79-dingostore.yaml --case TC-FAULT-DUR-DIR-01
```

## 规模、并发与长稳分开验收

大目录以目录项数量分级。深目录的移动、遍历和路径限制归功能与边界验证，增加深度和树宽后可单列规模测试。热点目录归并发一致性，持续增加客户端数和操作速率后再测性能。长稳应另外记录持续时间、资源增长和失败轮次。

40 环境上，日常的 `meta.deep_path_functionality` 已通过 100 层目录建树、移动、清理和重建验证。单独运行既有 `metadata.cross_client_manifest_10k`，两端各核对 10000 项，独立预期、分段摘要、内容和跨端元数据摘要均通过。复测命令如下。

```bash
"$runner" run --environment "$env40" --config "$files" --suite integration --case metadata.cross_client_manifest_10k --keep-report
```

[分级大目录测试](../../tests/metadata_scale_real_linux_test.go)默认关闭。专用卷须在同一测试机提供两个独立的 DingoFS 挂载，来源和根路径一致，设备号不同。该入口不申请 Runner 集群锁，也不负责挂载，运行前独占测试卷并确认容量、inode 配额及清理窗口。下例使用已经设置好的两个挂载路径。

```bash
export DINGOFS_SCALE_A="${DINGOFS_SCALE_A:?请设置写端挂载根路径}"
export DINGOFS_SCALE_B="${DINGOFS_SCALE_B:?请设置读端挂载根路径}"
DINGOFS_SCALE_FILES=10000 go test -buildvcs=false -tags realenv ./tests -run '^TestMetadataScale$' -count=1 -timeout 36h -v
```

每次显式选择 10000、100000 或 1000000，按 257 项分页逐名排除缺失、重复和越界，双端抽查 33 个文件的类型、大小及 inode。设置 `DINGOFS_SCALE_DURATION=24h` 后逐轮新建、核对、清理，达到指定时长后在轮次边界停止。超时应另留末轮清理时间。出现错误即停，保留日志中的实例名供核查。

[本地测试](../../tests/metadata_scale_linux_test.go)默认跑 513 和 10000 个文件。本次另用临时 Go overlay 将同一测试的数量换成 10 万和 100 万。两个本地目录句柄各自枚举到 390 页和 3892 页，所有检查及回收均通过。百万文件单轮创建约 32 秒，清理约 55 秒。原始日志为 `output/metadata-20261230/local-large.log`。这些是本机文件系统上的测试程序验证。控制机没有上述双挂载，DingoFS 上 10 万、100 万和 24 小时长稳仍待专用资源实测。


## 工程自检

- `python tools/check_regression_quality.py` 通过，285 个用例、2425 个注册检查项，29 个具名反例测试。
- 已按源码包分批执行 Go 测试及 go vet。直接执行 `go test ./...` 会扫描本机 output 下的历史 Go 副本，存在混合包和缺失嵌入文件，同时 executor 的真实助手测试超过默认十分钟。保留历史产物，源码包复核命令如下。

```bash
go test -buildvcs=false -timeout 35m . ./internal/... ./cmd/... ./tests/... ./tools/... ./configs/...
go vet -buildvcs=false . ./internal/... ./cmd/... ./tests/... ./tools/... ./configs/...
```
