# 客户端测试场景迁移方案

[文档中心](../README.md) · 客户端迁移设计与阶段记录。旧路径以同级 `auto/dingofs-integration-test` 仓库为前提。当前测试范围见[客户端回归](../../configs/runs/client/README.md)。

**2026-12-29 更新**　[全项目复审](review.md) · [232 个旧入口逐项结论](review.csv) · [40 集群验证](validation-40.md)。以下是初始方案，原建议和历史实测保留供追溯。

**建议第一批迁 9 个旧入口，按 6 个主题实施。第一项做目录树发布，分别从参与修改的客户端和从未访问过旧路径的客户端验证。** 这能直接追查已有的改名后旧路径仍可见问题。同步保留现有 10 秒最终一致性回归。

[逐项清单（CSV，232 行）](cases.csv) · [客户端缓存对照套件](../../configs/suites/consistency/visibility.yaml) · [当前 Go 用例目录](../generated/case-catalog.md)

从功能、数据一致性和元数据一致性三个目标规划新用例时，参见[测试场景总体设计](../scenario-design/README.md)。[场景表](../scenario-design/scenarios.csv)的“旧P0来源”列可按本清单的完整 ID 反查。

[首批开发进度](../scenario-design/README.md#首批开发进度)记录了目录发布、同名树替换、清单首读、目录时间和两个新设计用例的实际判据。下文保留筛选时的分类和旧入口数量。

## 如何取舍

范围为 [旧项目 client_test_cases](../../../auto/dingofs-integration-test/testcases/client_test_cases/) 在 `v5.2-sx@0b6204d` 的工作树。2026-12-16 按[原发现器](../../../auto/dingofs-integration-test/src/test_runner/case_discovery.py#L301)和[过滤配置](../../../auto/dingofs-integration-test/conf/case_filter.yaml)核对，未限制运行等级。排除全部隐藏目录和隐藏文件、`common/` 公共片段及备份后，选中 232 个独立 YAML，含 8 个 smoke、159 个 regression、65 个 nightly。

先看现有 Go **能否在相同的先后顺序、缓存状态和角色下检出同一个错误**。再按历史失败、静默数据损坏风险、判定是否明确、需要的工程和环境成本排序。下表计数单位都是旧入口，同一处理方案可承接多行。

| 建议 | 旧入口 | 决策 |
|---|---:|---|
| P0 首批 | 9 | 6 条补强、3 条新增。先做可重现的反例，按下表逐项交付 |
| P1 随后迁移 | 83 | 52 条补强、31 条新增。按 8 组共用检查和客户端配置，优先利用已有 Helper |
| P2 按条件排期 | 48 | 17 条补强、31 条新增。等专用资源、模型或版本需求明确后再做 |
| 复用 | 38 | 核心风险已有 Go 用例。核对参数、时序和实测证据后再决定旧入口能否退出 |
| 保留专项 | 41 | 继续由原工具或专用环境执行，按发布范围取结果 |
| 不单迁 | 13 | 相同步骤归并，判定器负例改成单测，无法验证标题所述行为的脚本不照搬 |

**合计 140 个候选来源，其中 75 个补强、65 个新增。** “补强”表示已有接近的流程，必要时用独立 Case 保留更强的检查。“新增”表示需引入新的被测行为或判定模型。两类都可以合并多个来源。CSV 可按优先级、工作分组或旧 ID 筛选。Go 参照只指向已注册用例，试验列给出可离线预演的组合。

| 原目录 | P0 | P1 | P2 | 复用 | 保留专项 | 不单迁 | 合计 |
|---|---:|---:|---:|---:|---:|---:|---:|
| `dfs_scenarios/consistency` | 9 | 75 | 26 | 16 | 2 | 2 | 130 |
| `dfs_scenarios/durability` | 0 | 0 | 0 | 2 | 0 | 0 | 2 |
| `dfs_scenarios/workloads` | 0 | 0 | 5 | 4 | 8 | 7 | 24 |
| `verify_client` | 0 | 8 | 15 | 12 | 9 | 0 | 44 |
| `client_io` | 0 | 0 | 2 | 0 | 22 | 0 | 24 |
| `smoke` | 0 | 0 | 0 | 4 | 0 | 4 | 8 |
| **合计** | **9** | **83** | **48** | **38** | **41** | **13** | **232** |

## P0 先交付什么

40 集群 12 月 15 日夜间报告（本机归档 `output/cluster40-overnight-20261215-194032-5qrY/README.md`）有 3 个改名后旧路径可见、1 个覆盖写后重开读旧版、1 个 tar 恢复后硬链接 mtime 偏差。前三个主题针对路径和旧句柄，目录时间回设用于缩小时间戳问题的排查范围。保留这 5 个原失败组合及首次结果，不预设它们与新场景的根因相同。

表内纯数字为 `TC-CLIENT-DFS-SCENARIO-` 后的编号，完整 ID 和路径见 CSV。成本按本次需要扩展的能力估计。

| 顺序与来源 | 现有 Go 边界 | 本批交付与验收 | 成本 |
|---|---|---|---|
| 1 · 目录树发布 [060][cold]、[061][hot]、[072][remote-tree] | [目录树改名](../../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml)把三个文件移到新名，双端检查 10 秒终态 | 060 由第二端修改临时树、第三端冷读。061 由修改端立即检查旧根，单列原 1 秒要求。072 本地读缓存和共享远端同时开启，预热 48 个旧文件，移走旧树后用同名新树替换。核对路径全集与每个文件摘要 | 中高 |
| 2 · 并发改名 [005][rename]、[018][replace] | [现有并发用例](../../internal/cases/definitions/metadata/rename_overwrite_atomicity.yaml)记录窗口内缺失或内容异常，最终检查末版 | 合用 200 轮、每版 1 MiB 的流程。证明读与替换循环重叠，目标路径始终可打开，每次读取都能对应到当时合法的完整版本。注入一次 ENOENT、短读、混合或未知代，即使最后恢复也应在严格检查中失败 | 中 |
| 3 · [100 小文件预热后改名][warm] | [现有三端实现](../../internal/cases/normal_publish_cases.go#L110)把预热和持有旧 FD 分给两个读端，默认 4 KiB | 还原双端、1 字节、同一读端列目录并预热打开 16 次，持有旧 FD。写端同步临时文件、改名并同步父目录。新开允许短时旧值或缺失，须在 10 秒内读到新版，旧 FD 须继续读旧版 | 中高 |
| 4 · [037 大清单首读][manifest] | [万文件清单](../../internal/cases/metadata_manifest.go)比较两端扫描结果，两端共同读错可能一致 | 由创建计划独立算出预期，写端把清单写到 DFS。两个读端先遍历并各自在本地生成清单，再分别首次读取 DFS 清单。等长尾部补零、短读、两端相同错字节都须检出，记录首处偏移 | 高 |
| 5 · [044 目录时间回设][mtime] | [rsync 增量](../../internal/cases/definitions/metadata/rsync_incremental.yaml)和 [tar 恢复](../../internal/cases/definitions/metadata/tar_backup_restore.yaml)在发布后检查读端清单 | 单端构造两个子文件，固定源目录为旧 mtime，执行 `rsync -a`，返回后立即 stat 目录并与源值比较。延迟再查只用于定位，首次时间错误仍保留。另留 tar 硬链接回归 | 中 |
| 6 · [CONS-DATA-01 重叠定位写][overlap] | [data.disjoint_pwrite](../../internal/cases/definitions/data/disjoint_pwrite.yaml)的八段互不重叠 | 两个写端按旧八阶段计划执行两轮，第三端独立验证。32 KiB 文件按 4 KiB 对齐，每次写应返回 4096。两个并发写入的完整版本各做一个合法样本，块内拼接、未知代和先后倒置用作反例 | 高 |

### 第一项的实现范围

1. 先复用[目录树创建和核验](../../internal/cases/directory_tree_rename.go)，增加第二端仅能在本次临时树内变更的操作。先做 060、061 两个变体，保持创建计划和修改内容相同。带外通知发布完成，记录改名前谁访问过哪个路径。
2. 冷端首次检查旧根应不存在。修改端分别记录旧根最后可见、新根首次可见、两者同时可见及旧根首次消失的时刻。按[旧执行器](../../../auto/dingofs-integration-test/src/client_test/mixins/dfs_scenario_ops.py#L7742)分辨读端开始观察和写端改名返回两个起点。迟到样本无法证明更早时限。加入“旧根持续可见超过 1 秒、10 秒时已消失”和“新树同名文件混入旧内容”两个反例。
3. 再补 072。复用 [local-and-remote-cache](../../configs/profiles/clients/remote-shared.yaml) 组成双端，证明旧树已热。两次改名间可有空档，第二次完成才检查同名新树。本项与单次 rename 覆盖目标的连续可读要求分别验收。

### 两个容易误判的地方

- **时间窗口。** [Go 配置](../../internal/config/load.go#L805)固定多端为 `final-consistency` 和 10 秒。离线把窗口改成 1 秒会被拒绝。另设独立步骤记录立即首读、窗口内采样和旧例时限，保留现有最终检查。需要静默等待的对照单独执行，避免预热改变结果。严格规则先在试验套件验收，是否进入发布必测取决于版本承诺。
- **并发历史。** 参考[旧有界模型](../../../auto/dingofs-integration-test/src/client_test/history/range_model.py#L124)。由控制端记录调用和返回顺序，A 已返回后才调用 B 则 A 必须在先。并发覆盖同块可保留多个合法终态。使用[现有共享写](../../internal/drivers/posix/boundary_linux.go#L78)时要注意循环补写和额外同步会改变证据。另记单次系统调用返回值、偏移、版本、种子与阶段。没有重叠、事件缺失或搜索超预算时标为证据不足。

## 可以先复用的 10 个配置组合

[一致性对照套件](../../configs/suites/consistency/visibility.yaml)只引用已注册的 5 个 Case 和现有客户端参数。用 40 环境执行 `validate` 和严格离线预演，选中 10 项，4 批，预计初始挂载 8 次。按 `scenario_id` 和 Case、Profile 配对分别核对，与 [full](../../configs/runs/full.yaml) 均无重复。这 10 项是 P1 的功能对照，已在 CSV 标注，未计成额外的旧入口。

| 双端配置 | 复用的检查 | 仍需补的差异 |
|---|---|---|
| `dual.no-cache.stage-on` | 覆盖写 | 旧例显式开启 FUSE direct I/O、关闭 keep_cache 和预取，另有 4 MiB 双读预热 |
| `dual.local-read.stage-on` | 覆盖写、缩短、删除重建 | 正式跨端本地读组合关闭 stage。试验恢复原开关，待取旧块命中和失效证据 |
| `dual.shared-remote.fill-on-write` | 缩短、删除重建 | 写读端共用远端组，需核对组绑定、预热与目标读取路径 |
| `dual.local-writeback.all-suffixes` | 缩短、删除重建、fsync 后持有 FD、扩展补零 | 需证明本次写入进入 stage，补旧版原地覆盖后 fsync、精确尺寸与尾部校验 |

例如，旧[缓存失效流程](../../../auto/dingofs-integration-test/src/client_test/mixins/dfs_scenario_ops.py#L8924)删除后直接重建，[Go 分段检查](../../internal/cases/definitions/data/unlink_recreate_visibility.yaml)先等待对端确认旧路径消失。这两种顺序能发现不同问题。现有组合只验证分段路径，仍要补无等待版本。相同原则适用于旧例轮询至收敛和 Go 到期采样。

在仓库根目录使用按当前源码构建的 Runner 离线复核。命令不探测集群。

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/consistency/visibility.yaml
env_file=configs/environments/40-dingofs.yaml
"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --dry-run --strict-coverage --config "$config" \
  --environment "$env_file" --suite cache-baseline
```

## P1 按共用能力排期

| 工作分组 | 旧入口 | 实施顺序与接入位置 |
|---|---:|---|
| 单端缓存与写入策略 | 8 | 先在 [单端缓存读路径](../../configs/suites/cache/read-path.yaml) 复用直接读和本地命中证据，覆盖追加、覆盖、截断、改名后同名重建、删除重建。再做过期回源与重新命中、透写重挂、后缀选择 |
| 双端失效与冷热首读 | 26 | 用上面的配置做对照。复用[一致性套件](../../configs/suites/consistency/namespace.yaml)的角色配置，先补单步与无等待重建，再做同一路径四阶段变更、三端冷热首次读取与重挂 |
| 句柄与写入顺序 | 10 | 先补改名后旧 FD 继续写、同步并从对端核验。再做 B 创建、A 截断重写、B 重新追加，以及写中读采样和原地覆盖后 fsync。当前[交接实现](../../internal/cases/definitions/data/two_writer_truncate_append.yaml)由接手端同时重写和追加 |
| 目录竞争与枚举 | 13 | 先把两个同名创建入口合成排他创建和 mkdir 竞争，每类恰有一个成功，其他返回 EEXIST。再扩展同目标改名、删除重建、分页扫描，分别核对并发窗口和稳定清单 |
| 并发历史与串行状态机 | 5 | 在重叠写试点后扩展到单文件、双路径和写回变体。[写回截断读](../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/history/dfs_writeback_pwrite_truncate_read_history.yaml)按同步关闭后重新打开的结果判定。另用固定种子生成 80 步串行操作，验证顺序行为 |
| 权限与映射回归 | 4 | 先做真实非特权读端允许→拒绝→恢复，补 0600、0640 文件和 0700 目录。核实 UID、GID、组和映射能力，保留原 0640、0700 缺陷回归 |
| 属性与对象身份 | 11 | 在[基本操作套件](../../configs/suites/filesystem/file.yaml)补身份变化前后的 mode、时间、xattr、摘要、链接关系。同一轮验证同一对象，覆盖重建及改名覆盖时的旧属性残留 |
| 路径与 POSIX | 6 | NAME_MAX、PATH_MAX、Unicode 原始字节与重挂。扩展 Helper 测 O_DIRECT 与缓冲双向读写、fallocate 打洞和共享映射 msync |

**后缀写回需要先确认目标版本语义。** [旧 WRITE-003](../../../auto/dingofs-integration-test/testcases/client_test_cases/verify_client/write_mode/write_back_suffix.yaml)设全局写回为 false，后缀为 `.txt:.yaml`，实际只写 `.dat`、`.txt`，未要求匹配文件的本地 stage 增长。[当前加载器](../../internal/config/load.go#L498)拒绝这组参数，临时配置验证返回 2。保留原参数作为兼容性问题。待明确开关优先级，再对匹配与不匹配文件分别验证真实路径和冷读数据，不能把开关改成 true 就算替代。

## P2 何时值得做

| 工作分组 | 旧入口 | 启动条件 |
|---|---:|---|
| 缓存多端组合 | 12 | 首读与冷热路径能取证后，再扩展 50 代、跨块、尺寸转换和不同缓存下的元数据组合 |
| 挂载与进程边界 | 6 | 能把预期的挂载失败与环境准备失败分开，独立核实错误原因、进程退出和无残留。区分不存在的缓存组和仍有离线成员的组 |
| 缓存盘与成员观测 | 9 | 有客户端独占磁盘夹具和隔离成员。现有[节点水位](../../internal/cases/definitions/cache_node/free_space_threshold_10pct.yaml)检查缓存成员，客户端低空间还要证明回源、恢复与持久化。配置容量 1:2 另补真实 I/O 分布 |
| 目录属性与多身份 | 8 | 身份夹具能区分用户、组和权限来源后再做目录属性、sticky bit、组写、三端映射及重挂。涉及身份策略变更的版本提前 |
| 三端负载与接口边界 | 8 | 有多写端隔离、挂载根隔离或映射子进程后再做。活动映射截断的 SIGBUS 探测单列能力观察，特殊文件名使用受限操作，保留[通用安全校验](../../internal/drivers/posix/root_linux.go#L17) |
| 文件与应用工作流 | 5 | 有对应业务需求时补边界大文件重挂、cp -a、数字属主保留、构建索引发布及多层 tar 解包 |

## 哪些不再逐文件迁移

- **复用 38 个。** 百层路径、5000 项分页、稀疏文件、不重叠写、基础 close-to-open、单端缓存模式、rsync 与 tar 都有可用入口。同步前后崩溃复用 [recovery](../../configs/suites/recovery/writeback.yaml)，未同步写只观察。复用不代表旧配置或所有检查已等价，CSV 记录了需要复核的差异。
- **41 个留专项。** 22 个 fio 参数负载、10 个压力或工具工作流、9 个客户端专项。Go 的 [I/O 尺寸矩阵](../../internal/cases/definitions/io/block_size_integrity_matrix.yaml)改变文件长度，fio 的 `bs` 控制请求大小，两者分开保留。QoS、LRU、2random、多盘失效、basic/args 启动、同挂载点平滑升级继续使用对应环境。若版本涉及升级或淘汰策略，发布时直接要求该专项的结果。
- **13 个不单迁。** 4 个重复冒烟，4 个命令组合，3 个数据集包装，1 个共用并发变更步骤的参数变体，1 个要求同身份校验失败的反例。最后一项转为校验器自测。保留原始文件，不影响旧入口执行。

迁移时尤其要看工具实际操作。[中断恢复](../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/workloads/dataset_import/dfs_dataset_import_interrupted_resume.yaml)在两个根目录分别运行 rsync、rclone，没有中断和原地重试。[旧增量同步](../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/workloads/dataset_import/dfs_rsync_incremental_dataset_sync.yaml)虽两次使用同名目录，[执行器](../../../auto/dingofs-integration-test/src/client_test/mixins/dfs_scenario_ops.py#L667)每次先清空目标。增量用 [metadata.rsync_incremental](../../internal/cases/definitions/metadata/rsync_incremental.yaml) 对照。真正的断点恢复需要另测同一目标上确有部分数据、进程中断、恢复及最终清单。

## 一项迁移何时算完成

1. 用 CSV 的旧 ID 记录目标 Case、Profile、读写角色、操作顺序、缓存初态、确认点及允许结果。已有动作能表达的按 [v2 Case 和 v4 Suite 约定](../../internal/cases/README.md#新增用例的接入约定)编排。需要新系统调用、跨端写权限或持有句柄时，同步补 Helper、用例注册、证据及清理测试。
2. 准备正常样本、单一错误样本、关键证据缺失样本。验证能识别错误，即使随后读取恢复正常也保留首个偏差。先在独立套件验证，按同构建、后端、拓扑和初态做新旧配对实测。确认实际路径、判断及资源清理一致，未对齐的继续双跑。
3. 短且稳定的已知缺陷回归再纳入日常，重负载和能力探测单列。调整正式范围时复核[发布矩阵与检查契约](../regression-quality.md#审核发布范围)，区分失败、证据不足、仅观察和能力不支持。满足原承诺后才标记旧入口已替代。

**本次验证范围。** 旧发现器筛选出 232 条，CSV 的 ID、路径逐项唯一，全部 Go 参照已与编译目录核对。[离线质量检查](../../tools/check_regression_quality.py)通过，当前注册 136 个 Case、1,334 个必检项。40 环境离线计划为日常 75、全量 250、发布必测 235 个去重场景。它们覆盖整个 Go 项目，不能与本目录的 232 个旧入口相除计算迁移率。本次仅增加清单、方案及独立试验配置，没有变更正式回归、连接集群或判定旧用例退役。旧源码和历史报告链接依赖本机工作区。

[cold]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/metadata_consistency/dfs_directory_rename_publish_manifest.yaml
[hot]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/metadata_consistency/dfs_directory_rename_publish_manifest_strict_stale_dentry.yaml
[remote-tree]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/cache_consistency/remote_cache/dfs_remote_cache_rename_tree_invalidation_multiclient.yaml
[rename]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/file_operation_consistency/dfs_rename_atomicity_multiclient.yaml
[replace]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/file_operation_consistency/dfs_rename_overwrite_atomicity_multiclient.yaml
[warm]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/cache_consistency/writeback/dfs_writeback_small_file_warmup_rename_stale_open_multiclient.yaml
[manifest]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/data_visibility/dfs_cross_client_manifest_read_consistency_multiclient.yaml
[mtime]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/metadata_consistency/dfs_directory_mtime_roundtrip.yaml
[overlap]: ../../../auto/dingofs-integration-test/testcases/client_test_cases/dfs_scenarios/consistency/history/dfs_overlapping_pwrite_history_no_cache.yaml
