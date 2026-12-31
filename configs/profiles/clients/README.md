# 如何选择客户端预设

[Profile 与拓扑](../README.md) · [选择诊断入口](#选择诊断入口) · [核对实际参数](#从-suite-找到实际参数)

每个预设描述一个客户端的启动参数。日常加用例时，先从[环境组合](../README.md#选择环境组合)选出需要的组合，把组合名写入 Suite 的 `matrix[].profiles`。需要改变某个客户端的缓存行为时，再查下表。

| 要验证什么 | 参数文件 |
| --- | --- |
| 关闭重开时对照直接 I/O 与缓存路径 | [cto.yaml](cto.yaml) |
| 互换直接和缓冲路径，验证区间修改 | [range-io.yaml](range-io.yaml) |
| 基础读写、本地读缓存、写回及重启恢复 | [local.yaml](local.yaml) |
| 借用环境已有的缓存组 `shared`，验证分层缓存、填充和写回 | [remote-shared.yaml](remote-shared.yaml) |
| 使用本批次申请的独立缓存组 `subject`，验证读写、重挂和成员中断 | [remote-isolated.yaml](remote-isolated.yaml) |
| 对照 FUSE 和 VFS 缓存，定位跨客户端的元数据可见性问题 | [metadata.yaml](metadata.yaml) |
| 每次只调整读端的一个元数据缓存参数 | [reader-metadata.yaml](reader-metadata.yaml) |

[远程组合矩阵](#远程组合矩阵) · [本地组合矩阵](#本地组合矩阵) · [元数据组合矩阵](#元数据组合矩阵) · [读写路径与证据](#读写路径与证据) · [从 Suite 找到实际参数](#从-suite-找到实际参数)

## 专项参数如何配对

| 目标 | 预设与对照方式 |
|---|---|
| [关闭重开](../topologies/cto.yaml) | 用 `cto-direct` 做直接 I/O 基线，对照 `local-read-cache`。先区分同一挂载上的独立进程与两套独立客户端 |
| [区间读写](../topologies/range-io.yaml) | `range-direct` 与 `range-buffered` 只改变 FUSE 直接 I/O 开关。区间操作用两端直接，路径互换用一端直接一端缓冲，共享映射用两端缓冲 |
| [读端目录项](reader-metadata.yaml) | `plain-entry-zero` 和 `plain-dentry-zero` 分别关闭 FUSE entry 和 VFS dentry 缓存。共享远程组对照使用 `remote-entry-zero` 和 `remote-dentry-zero` |
| [读端属性](reader-metadata.yaml) | `plain-attr-zero` 和 `plain-inode-zero` 分别将 FUSE 属性与 VFS inode 属性缓存时间设为零 |

读端单参数对照选 [metadata.yaml](../../suites/consistency/metadata.yaml) 的 `diagnostics`。保留控制组，按[试验步骤](../../../docs/scenario-design/README.md#读端缓存对照试验)检查实际参数和采样时间。

## 选择诊断入口

| 目标 | 配置文件和 Suite | 验证范围 |
| --- | --- | --- |
| 分层读与覆盖写 | [layered.yaml](../../suites/cache/layered.yaml) | 本地冷读、热读、清理后再读、覆盖后的版本 |
| 只改变一个元数据开关 | [consistency/metadata.yaml](../../suites/consistency/metadata.yaml) 的 `metadata-single` | 一个默认读端和五个变体，每组执行相同的三条 Case |
| 区分节点命中和回源 | [cache/fill-policy.yaml](../../suites/cache/fill-policy.yaml) 的 `node-read` | 单成员独立组的首次读取与复读 |
| 远端写回重启恢复 | [recovery/cache-restart.yaml](../../suites/recovery/cache-restart.yaml) 的 `writeback-recovery` | 待上传、已上传两个阶段各独立申请一次缓存成员 |

在仓库根目录执行以下命令可预览六组元数据对照。其他诊断请同时替换配置文件和 Suite 名。`--dry-run` 只展开计划。用 `suites find --case ID` 核对常规计划是否已选取相同组合。

```bash
./bin/dingofs-test-runner plan --dry-run --strict-coverage \
  --config configs/suites/consistency/metadata.yaml \
  --suite metadata-single --environment configs/environments/40-dingofs.yaml
```

按预设查正式 Suite 和 Case，见[自动生成的覆盖矩阵](../../../docs/generated/suite-coverage.md#客户端预设与-case-覆盖矩阵)。修改参数或 Case 后执行 `go run ./cmd/dingofs-test-runner-suite-doc`，加 `--check` 可检查文档是否同步。

## 远程组合矩阵

先选本地磁盘的用途，再按 `fill_group_cache` 和 `vfs_data_writeback` 查找行。最后根据缓存组归属选列。两个文件采用相同的章节编号，`enable_stage` 均为 `true`。

| YAML 分组 | `cache_store` | `enable_cache` | 本地磁盘的用途 |
| --- | --- | --- | --- |
| （一）分层缓存 | `disk` | `true` | 开启数据读缓存和写入暂存能力 |
| （二）仅本地暂存 | `disk` | `false` | 关闭本地数据读缓存，保留暂存能力，具体写入位置看用例 |
| （三）仅远程组 | `none` | `false` | 不使用本地缓存盘，仍可使用远程暂存 |

例如，要在已有缓存组上验证**本地暂存、关闭写入填充、开启写回**，查（二）2.2 的共享组列。独立组对应的空格表示该参数库尚未定义此预设。产品是否支持、Case 是否适用和实测是否通过，需要分别核实。

| 分组与编号 | 填充 | 写回 | 共享组 `shared` | 独立组 `subject` |
| --- | --- | --- | --- | --- |
| （一）1.1 | 开 | 关 | `local-and-remote-cache` | — |
| （一）1.2 | 开 | 开 | — | — |
| （一）2.1 | 关 | 关 | — | — |
| （一）2.2 | 关 | 开 | — | — |
| （二）1.1 | 开 | 关 | `local-stage-shared-remote-fill-on-write` | `local-stage-remote-fill-on-write` |
| （二）1.2 | 开 | 开 | `local-stage-shared-remote-writeback-fill-on` | — |
| （二）2.1 | 关 | 关 | `local-stage-shared-remote-fill-on-read` | `local-stage-remote-fill-on-read` |
| （二）2.2 | 关 | 开 | `local-stage-shared-remote-writeback-fill-off` | — |
| （三）1.1 | 开 | 关 | `shared-remote-fill-on-write` | `remote-fill-on-write` |
| （三）1.2 | 开 | 开 | `shared-remote-writeback-fill-on` | `remote-writeback` |
| （三）2.1 | 关 | 关 | `shared-remote-fill-on-read` | `remote-fill-on-read` |
| （三）2.2 | 关 | 开 | `shared-remote-writeback-fill-off` | — |

- **填充**控制写入时是否主动填充远程读缓存。关闭后仍可以读远程组。`fill-on-read` 表示按需填充，首次读取是否回源取决于缓存节点当时的状态。
- **写回**决定符合后缀策略的文件能否先暂存、再异步上传。两组中的写回预设均指定 `vfs_data_writeback_suffix: ''`，允许无扩展名的测试文件进入写回路径。
- **资源归属**决定谁管理缓存成员。共享组由环境提供。独立组由环境组合的 `resources.cache.subject` 声明，成员中断等动作还需要相应授权。

### 空缺组合评估

三个本地模式分别搭配两种填充、两种写回和两种缓存组，共有 24 个位置。现有共享组定义了 9 个，独立组定义了 5 个。下表说明另外 10 个位置为何暂未加入。空缺只说明当前测试范围，不能据此推断产品支持情况。

| 组合 | 空缺数 | 决定和理由 |
| --- | ---: | --- |
| （一）1.1 独立组 | 1 | 共享组已有分层读验证。需要同时观察节点或中断成员时，再增加独立组的分层用例。现有[联合用例](../../../internal/config/joint_normal.go)要求仅远程组。 |
| （一）2.1 两种组 | 2 | 保留为后续冷读对照。关闭写时填充会改变首读预期，现有分层用例明确检查写时填充，不能直接复用。 |
| （一）1.2、2.2 两种组 | 4 | 需分别验证本地暂存、读缓存和上传后的状态。当前[分层路径匹配](../../../internal/applicability/cache_read_profile.go)要求关闭写回，已有本地暂存写回用例要求关闭本地读缓存。 |
| （二）1.2、2.2 独立组 | 2 | 共享组已验证本地暂存写回。增加独立组的价值在于区分客户端上传与节点上传，现有成员恢复用例要求远端暂存。 |
| （三）2.2 独立组 | 1 | 共享组已覆盖关闭填充的远端写回。独立组先用开启填充的预设核对上传前后重启。若需比较填充对重放的影响，可按相同的[远端写回约束](../../../internal/config/joint_normal.go)增加对照。 |

## 本地组合矩阵

[local.yaml](local.yaml) 全部使用 `cache_group: ''`，不连接分布式缓存。此处的“暂存”列是 `enable_stage` 开关。`no-cache` 保留该开关，同时设置 `cache_store: none`。它不会关闭操作系统页缓存或全部元数据缓存。

| 客户端预设 | 本地读缓存 | 暂存 | 写回 | 用途 |
| --- | --- | --- | --- | --- |
| `no-cache` | 关 | 开 | 关 | 基础读写，核对缓存计数 |
| `no-cache-stage-off` | 关 | 关 | 关 | fdatasync 崩溃边界及文件工具回归 |
| `strict-rename-reader` | 关 | 关 | 关 | 严格改名读端，关闭跨路径元数据复用 |
| `local-read-cache` | 开 | 开 | 关 | 连续直接读取，核对本地加载 |
| `local-read-cache-stage-off` | 开 | 关 | 关 | 关闭暂存，检查跨端重开可见性 |
| `local-selective-writeback` | 开 | 开 | 仅匹配后缀 | 全局关闭，`.txt:.yaml` 暂存，`.dat` 透写。用 `single.local-writeback.selected-suffixes` 选测 |
| `local-writeback` | 开 | 开 | 开 | 显式空后缀，验证无扩展名文件写回 |
| `local-writeback-default-suffix` | 开 | 开 | 开 | 沿用默认后缀策略，需核实具体文件是否匹配 |
| `local-writeback-rate-limited` | 开 | 开 | 开 | 限制写入带宽，检查旧暂存数据是否覆盖新版本 |
| `local-writeback-backlog` | 开 | 开 | 开 | 额外限制分片和上传并发，验证重启后暂存重放 |
| `local-writeback-history` | 开 | 开 | 开 | 关闭预取和 FUSE 元数据缓存，使用缓冲读写 |

## 元数据组合矩阵

[metadata.yaml](metadata.yaml) 的每个预设都包含数据缓存参数。下表列出额外关闭的元数据缓存项。FUSE 三项指属性、目录项和 `readdir` 缓存，VFS 两项指目录项和 inode 属性缓存。

| 关闭的缓存项 | （一）关闭数据读缓存及暂存 | （二）本地写回 | （三）共享远程组 |
| --- | --- | --- | --- |
| VFS 目录项 | `vfs-dentry-off` | `local-writeback-vfs-dentry-off` | — |
| VFS inode 属性 | `vfs-inode-attr-off` | `local-writeback-vfs-inode-attr-off` | — |
| FUSE 三项 | `fuse-metadata-off` | `local-writeback-fuse-off` | `shared-remote-fuse-off` |
| VFS 两项 | — | `local-writeback-vfs-off` | `shared-remote-vfs-off` |
| FUSE 三项和 VFS 两项 | — | `local-writeback-fuse-vfs-off` | `shared-remote-fuse-vfs-off` |
| FUSE 属性 | — | `local-writeback-fuse-attr-off` | — |
| FUSE 目录项 | — | `local-writeback-fuse-entry-off` | — |
| FUSE 目录读取 | — | `local-writeback-fuse-readdir-off` | — |
| FUSE 三项和 VFS inode 属性 | — | `local-writeback-fuse-inode-off` | `shared-remote-fuse-inode-off` |
| FUSE 三项和 VFS 目录项 | — | — | `shared-remote-fuse-dentry-off` |

[跨端一致性套件](../../suites/consistency/namespace.yaml) 使用第一组预设。默认读端 `no-cache` 的 `cache_store / enable_stage` 是 `none / true`，三个变体均为 `disk / false`。直接比较它们只能说明组合有差异。要定位某个 TTL 的影响，需固定其他生效参数。

[元数据诊断套件](../../suites/consistency/metadata.yaml) 的 `metadata-cache` 使用后两组预设，只替换 `client2`。本地写回对照使用 `local-writeback-default-suffix`，共享远程组对照使用 `shared-remote-fill-on-write`。例如，比较 `shared-remote-fuse-off` 和 `shared-remote-fuse-inode-off`，可在关闭相同 FUSE 缓存的条件下观察 VFS inode 属性缓存的影响。

[单变量对照](../../suites/consistency/metadata.yaml) 的 `metadata-single` 固定 `client1` 为 `local-writeback-default-suffix`。`client2` 从相同预设开始，每次只将 VFS 目录项、VFS inode 属性、FUSE 属性、FUSE 目录项或 FUSE 目录读取中的一项置零或关闭。六组均在发布 10 秒后检查创建、覆盖、截断、改名及原先不存在的路径。对照前查看实际 `client.conf`，如果基础配置已关掉目标开关，该组就没有有效差异。结果只能说明这个检查时点的可见性。

## 读写路径与证据

**看配置确定可用能力，看 Case 确定预期，看运行指标判断实际路径。** 下图以当前用例为例，箭头表示要核实的数据流。确认命中前先区分预热读与测量读，并核对数据内容和长度。

### 关闭写回

```text
写入新数据 ──→ 对象存储
            ├─ fill=true  ──→ 异步填充远程缓存
            └─ fill=false ──→ 写入时不主动填充远程缓存

读取请求 ──→ 本地数据读缓存（已启用且命中时返回）
         └─→ 分布式缓存组（已连接且请求走远程路径时）
             ├─ 节点命中 ──→ 返回数据
             └─ 节点未命中 ──→ 可能从对象存储获取数据后返回
```

- [本地暂存能力已开启、填充已开启](../../../internal/cases/definitions/cache/local_stage_remote_fill_true_cto_read.yaml) 的专项要求远程填充字节增加，本地暂存和读缓存写入字节都不增加。
- [远程缓存读取](../../../internal/cases/definitions/cache/remote_read.yaml) 先预热再测量。[关闭写入填充的连续读取](../../../internal/cases/definitions/cache/remote_read_fill_false.yaml) 检查两次直接读取时的客户端命中。客户端从远程组取得数据时，节点仍可能回源。判定节点自身命中或回源，需要节点侧指标。
- [分层缓存的多代可见性测试](../../suites/consistency/visibility.yaml) 在 `cache-consistency` 中使用 `three-layered`。读到正确版本能证明该次可见性检查通过，区分本地命中和远程命中还需各层的读取证据。
- [分层路径用例](../../../internal/cases/definitions/cache/layered_read.yaml) 检查对象写入和远程填充。预期首次直接读走远程，复读走本地。首读允许一次与本地填充等长的对象预取，复读要求零 GET，详见[分层缓存专项](../../../docs/cluster40-layered-cache-20261229.md)。连续确认暂存为空后，仅清理自管客户端本地缓存，核对参数已恢复，再检查远程读取和覆盖后的新版本。各阶段的客户端证据在 `joint_phases`，清理结果在 `cache_clear`。
- [节点读用例](../../../internal/cases/definitions/cache/joint_remote_node_read.yaml) 选择关闭写时填充的独立组。首次读要求节点未命中、对象 GET 成功且字节数覆盖载荷。复读要求节点命中且没有新 GET。`node_reads` 记录节点进程身份、静默期、读前读后样本和增量。节点缺少指标、计数回退或进程变化时，结果为 `INCONCLUSIVE`。

### 开启写回且文件符合后缀策略

```text
写入 ──┬─ 本地暂存路径 ──→ 客户端异步上传 ──→ 对象存储
       └─ 远程暂存路径 ──→ 缓存节点异步上传 ──→ 对象存储
```

| 组合 | 写入阶段检查 | 后续检查 |
| --- | --- | --- |
| （二）1.2、2.2 共享组 | 本地暂存字节增加，远程填充和远程暂存写入字节不增加 | 先检查本地读取，等待暂存排空并清理自管客户端缓存后再检查远程读取。[填充开](../../../internal/cases/definitions/cache/local_stage_remote_fill_true_writeback_read.yaml)和[填充关](../../../internal/cases/definitions/cache/local_stage_remote_fill_false_writeback_read.yaml)的本地读取次数不同 |
| （三）1.2、2.2 共享组 | 两种填充设置都检查远程暂存写入，本地暂存字节不增加 | [连续直接读](../../../internal/cases/definitions/cache/remote_writeback_read.yaml)检查远程路径和内容 |
| （三）1.2 独立组 | 检查写入远程暂存 | [远端写回联测](../../../internal/cases/definitions/cache/joint_remote_writeback_flush.yaml)另外核实后端上传完成及重新挂载后的内容 |

写入暂存、读端可见、后端上传完成是三个独立的检查点。缺少上传证据时，即使读取内容正确，也无法判定后端持久化完成。

#### 写回重启恢复

`writeback-recovery` 仅操作独立组中本批次拥有的 `member1`。实际执行需要 `--allow-process-fault`。每例先核实客户端远程暂存，重启后检查同一成员的新进程，再重挂客户端并直接读两次。`server_flush` 保留故障前后原始采样，两个进程的累计计数分别计算。

| 故障窗口 | 中断前要求 | 重启后要求 |
| --- | --- | --- |
| [待上传](../../../internal/cases/definitions/cache/joint_remote_writeback_pending_restart.yaml) | 已观察到暂存块，成功上传字节和请求数仍与写前相同 | 新进程成功上传覆盖完整载荷，暂存和可观测队列清空 |
| [已上传](../../../internal/cases/definitions/cache/joint_remote_writeback_flushed_restart.yaml) | 两次确认上传完成、暂存排空，中断前再复核 | 重挂之前确认新进程无重复上传、无积压 |

采样与中断之间存在时间差。若上传过快而未观察到待上传阶段，跳过本次中断并报告 `INCONCLUSIVE`。版本缺少可验证的上传指标或无法确认重放时，同样不能判为通过。后端持久性证据来自成功上传计数和重挂后的完整读回，未单独绕开缓存读取对象存储。

### 关闭重开可见性

CTO（Close-to-Open）关注写端关闭后，另一客户端重新打开文件能看到哪个版本。部分缓存路径用例名称里的 `cto` 沿用“关闭写回”的命名习惯。判断实际可见性要看用例规定的时点。

[关闭重开套件](../../suites/consistency/close-to-open.yaml) 同时选择写回和非写回组合。[跨端可见性用例](../../../internal/cases/definitions/data/close_to_open_visibility.yaml) 要求写端 `fsync` 并成功关闭后，读端立即首次打开文件，核对内容、长度、大小和修改时间。不能等待普通一致性窗口，也不能用重试覆盖首次读取结果。

## 从 Suite 找到实际参数

以 [关闭后重开测试](../../suites/consistency/close-to-open.yaml) 为例。文件通过 `profile_files` 加载客户端预设。`close-to-open` 使用其中的 `local.yaml` 与 `remote-shared.yaml`，通过 `environment_profiles_file` 引入[双客户端矩阵](../topologies/dual-client.yaml)。矩阵为写端 `client1` 和读端 `client2` 指定启动参数。

| 环境组合名，用于 `matrix[].profiles` 或 `--environment-profile` | 两端的预设名，用于 `clients.<角色>.profile` 或 `--client-profile` |
| --- | --- |
| `dual.no-cache.stage-on` | `no-cache` |
| `dual.local-read.stage-off` | `local-read-cache-stage-off` |
| `dual.shared-remote.fill-on-write` | `shared-remote-fill-on-write` |
| `dual.local-writeback.default-suffix` | `local-writeback-default-suffix` |
| `dual.layered-cache` | `local-and-remote-cache` |

例如只想在已有远程组上验证关闭后重开的可见性，可以在仓库根目录离线查看这一项。

```bash
./bin/dingofs-test-runner plan --dry-run \
  --config configs/suites/consistency/close-to-open.yaml \
  --environment configs/environments/40-dingofs.yaml \
  --suite close-to-open --case data.close_to_open_visibility \
  --environment-profile dual.shared-remote.fill-on-write
```

旧配置可查阅[文件和预设名迁移表](../README.md#客户端预设迁移)。
